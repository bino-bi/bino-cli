import * as vscode from 'vscode';
import * as path from 'path';
import { WorkspaceIndexer, LSPEditDiagnostic, LSPEditResult, LSPCreateResult } from './indexer';

/**
 * How an applied edit reached disk/buffer.
 * - `workspaceEdit`: the target manifest was open in a TextDocument, so the edit
 *   merged through a `vscode.WorkspaceEdit` (one undo step, dirty-state honored,
 *   the LSP re-diagnoses from the resulting didChange).
 * - `write`: the manifest was closed, so it was written atomically and the
 *   watcher re-indexes it.
 */
export type EditApplied = 'workspaceEdit' | 'write';

/** Outcome of an authoring mutation. */
export type EditResult =
    | { ok: true; applied: EditApplied }
    | { ok: false; diagnostics: LSPEditDiagnostic[]; error?: string; conflict?: true };

/** Outcome of a manifest creation: the written file path, or a rejection. */
export type CreateResult =
    | { ok: true; file: string; action: string }
    | { ok: false; diagnostics: LSPEditDiagnostic[]; error?: string };

/** A request to create a new manifest of any kind from a spec object. */
export interface CreateRequest {
    /** The manifest kind, e.g. Table, DataSet, ReportArtefact. */
    kind: string;
    /** metadata.name for the new manifest (must be unique within its kind). */
    name: string;
    /** The spec object for the kind (see bino://schema/{kind} for its shape). */
    spec: Record<string, unknown>;
    /** Optional metadata.description. */
    description?: string;
    /** Output path relative to the project root; auto-placed when omitted. */
    file?: string;
}

/** A dotted-path edit request (set existing or auto-vivify nested maps). */
export interface EditRequest {
    /** Absolute path to the manifest file. */
    file: string;
    /** 1-based document ordinal within a multi-document file (default 1). */
    position?: number;
    /** Dotted-path patch map, e.g. { "spec.title": "Q3" }. */
    patch: Record<string, unknown>;
}

/** A removal request (one or more dotted paths within a single document). */
export interface RemoveRequest {
    file: string;
    position?: number;
    /** Dotted paths to delete, e.g. ["spec.title", "spec.columns[1]"]. */
    paths: string[];
}

/**
 * An append request: grow the sequence at `path` by one element. A missing
 * sequence (and its intermediate maps) is created, so appending to an absent
 * array yields a one-element sequence. This is the only mutation that grows a
 * sequence past its end - an operation the set-only edit op cannot express.
 */
export interface AppendRequest {
    file: string;
    position?: number;
    /** Dotted path of the sequence to append to, e.g. "spec.children". */
    path: string;
    /** The element to append (scalar, object, or array). */
    value: unknown;
}

/**
 * A reorder request: move the element at index `from` of the sequence at
 * `path` to index `to` (both 0-based, `to` is the index after the move).
 */
export interface ReorderRequest {
    file: string;
    position?: number;
    /** Dotted path of the sequence, e.g. "spec.children". */
    path: string;
    from: number;
    to: number;
}

/**
 * The single extension-side authoring client every Design surface mutates
 * manifests through. It computes the rewritten manifest via the one Go fidelity
 * engine (`bino lsp-helper edit`, which preserves comments and key order) and
 * applies it coherently with open buffers and the LSP:
 *
 * - file OPEN in a TextDocument -> whole-range `vscode.WorkspaceEdit` with the
 *   engine's `full` text (one undo step, no "file changed on disk" prompt);
 * - file CLOSED -> atomic write via the helper, picked up by the watcher.
 *
 * It also owns manifest creation (`create`), so every Design surface - the
 * Add-element palette included - reaches disk through this one client and the
 * Go engine, never a second TS YAML transform or a shelled-out terminal.
 *
 * Both paths refuse an edit the engine rejects (schema diagnostics) and surface
 * the diagnostic instead of writing.
 */
export class AuthoringClient {
    constructor(private readonly indexer: WorkspaceIndexer) { }

    /** Apply a dotted-path patch to a manifest document. */
    async edit(req: EditRequest): Promise<EditResult> {
        return this.apply(req.file, req.position, { op: 'edit', patch: req.patch });
    }

    /** Remove one or more dotted paths from a manifest document. */
    async remove(req: RemoveRequest): Promise<EditResult> {
        return this.apply(req.file, req.position, { op: 'remove', paths: req.paths });
    }

    /** Append an element to the sequence at a dotted path (creating it if absent). */
    async append(req: AppendRequest): Promise<EditResult> {
        return this.apply(req.file, req.position, { op: 'append', path: req.path, value: req.value });
    }

    /** Move one element within the sequence at a dotted path. */
    async reorder(req: ReorderRequest): Promise<EditResult> {
        return this.apply(req.file, req.position, { op: 'reorder', path: req.path, from: req.from, to: req.to });
    }

    /**
     * Create a new manifest of any kind. The Go create path builds the
     * apiVersion/kind/metadata/spec envelope, validates it against the schema,
     * and writes it atomically - auto-placing the file by project convention
     * unless `file` is given. On a schema failure (or duplicate name) nothing is
     * written and the diagnostics/error are returned for the caller to surface.
     */
    async create(req: CreateRequest): Promise<CreateResult> {
        let result: LSPCreateResult;
        try {
            result = await this.indexer.createManifest({
                kind: req.kind,
                name: req.name,
                spec: req.spec,
                ...(req.description ? { description: req.description } : {}),
                ...(req.file ? { file: req.file } : {}),
            });
        } catch (err) {
            return { ok: false, diagnostics: [], error: err instanceof Error ? err.message : String(err) };
        }
        if (result.error) {
            return { ok: false, diagnostics: result.diagnostics ?? [], error: result.error };
        }
        if (result.diagnostics && result.diagnostics.length > 0) {
            return { ok: false, diagnostics: result.diagnostics };
        }
        if (!result.ok || !result.file) {
            return { ok: false, diagnostics: [], error: 'create failed' };
        }
        return { ok: true, file: result.file, action: result.action ?? 'created' };
    }

    /**
     * Compute the rewritten manifest for a mutation and apply it through the
     * open buffer (WorkspaceEdit) or an atomic write, gated on diagnostics.
     */
    private async apply(
        file: string,
        position: number | undefined,
        opPayload: Record<string, unknown>
    ): Promise<EditResult> {
        const abs = path.isAbsolute(file) ? file : path.resolve(file);
        const open = vscode.workspace.textDocuments.find(d => d.uri.fsPath === abs);
        const base = { file: abs, position: position ?? 1, ...opPayload };

        if (open) {
            // Open buffer: compute the rewritten file from the LIVE buffer text
            // (honoring unsaved/dirty edits, not stale disk), then merge via
            // WorkspaceEdit so undo is one step and the editor's dirty-state is
            // preserved. The result replaces the whole buffer, so it is applied
            // only if the buffer is still the text the engine computed from;
            // otherwise typing done during the compute would be lost.
            // A field set gives the same result on any text, so it is recomputed
            // once on the new text. Index-based ops (remove, append, reorder)
            // could hit a different element after a change, so they stop.
            const attempts = opPayload.op === 'edit' ? 2 : 1;
            for (let i = 0; i < attempts && !open.isClosed; i++) {
                const version = open.version;
                const text = open.getText();
                const result = await this.computeOrFail({ ...base, content: text, mode: 'compute' });
                if (!result.ok) { return result; }
                const full = result.value.full;
                if (full === undefined) {
                    return { ok: false, diagnostics: [], error: 'compute returned no content' };
                }
                if (open.isClosed || open.version !== version) { continue; }
                const fullRange = new vscode.Range(
                    open.positionAt(0),
                    open.positionAt(text.length)
                );
                const edit = new vscode.WorkspaceEdit();
                edit.replace(open.uri, fullRange, full);
                const applied = await vscode.workspace.applyEdit(edit);
                if (applied) { return { ok: true, applied: 'workspaceEdit' }; }
                // VS Code refuses the edit when the buffer changed after the check.
                if (open.version === version) {
                    return { ok: false, diagnostics: [], error: 'workspace edit was not applied' };
                }
            }
            return {
                ok: false,
                diagnostics: [],
                error: 'the document changed while the edit was computed, nothing was written; try again',
                conflict: true,
            };
        }

        // Closed file: the helper validates and writes atomically only if valid;
        // the watcher re-indexes within ~0.6s with no manual ping.
        const result = await this.computeOrFail({ ...base, mode: 'write' });
        if (!result.ok) { return result; }
        return { ok: true, applied: 'write' };
    }

    /**
     * Run the edit helper and split its result into a failure (error or
     * diagnostics - nothing was written) or the raw success payload.
     */
    private async computeOrFail(
        payload: Record<string, unknown>
    ): Promise<{ ok: true; value: LSPEditResult } | { ok: false; diagnostics: LSPEditDiagnostic[]; error?: string }> {
        let result: LSPEditResult;
        try {
            result = await this.indexer.editManifest(payload);
        } catch (err) {
            return { ok: false, diagnostics: [], error: err instanceof Error ? err.message : String(err) };
        }
        if (result.error) {
            return { ok: false, diagnostics: result.diagnostics ?? [], error: result.error };
        }
        if (result.diagnostics && result.diagnostics.length > 0) {
            return { ok: false, diagnostics: result.diagnostics };
        }
        if (!result.ok) {
            return { ok: false, diagnostics: [], error: 'edit failed' };
        }
        return { ok: true, value: result };
    }
}

/** Render edit diagnostics into a single human-readable message for the GUI. */
export function formatEditDiagnostics(result: { diagnostics: LSPEditDiagnostic[]; error?: string }): string {
    if (result.diagnostics.length > 0) {
        return result.diagnostics.map(d => d.message).join('; ');
    }
    return result.error ?? 'The edit was rejected.';
}
