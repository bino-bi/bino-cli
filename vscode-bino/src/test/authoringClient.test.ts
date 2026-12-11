import * as assert from 'assert';
import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';
import * as vscode from 'vscode';
import { AuthoringClient } from '../authoringClient';
import { WorkspaceIndexer } from '../indexer';

suite('AuthoringClient', () => {
    test('reorder sends op reorder with path, from and to to the edit helper', async () => {
        const payloads: Record<string, unknown>[] = [];
        const indexer = {
            editManifest: async (payload: Record<string, unknown>) => {
                payloads.push(payload);
                return { ok: true, diagnostics: [], version: 'test' };
            },
        } as unknown as WorkspaceIndexer;
        const file = path.resolve('not-open', 'pages.yaml');

        const result = await new AuthoringClient(indexer).reorder({ file, position: 2, path: 'spec.children', from: 3, to: 0 });

        assert.deepStrictEqual(result, { ok: true, applied: 'write' });
        assert.deepStrictEqual(payloads, [{ file, position: 2, op: 'reorder', path: 'spec.children', from: 3, to: 0, mode: 'write' }]);
    });

    test('reorder returns the helper error and writes nothing', async () => {
        const indexer = {
            editManifest: async () => ({ ok: false, diagnostics: [], error: 'reorder spec.children: index 9 out of range', version: 'test' }),
        } as unknown as WorkspaceIndexer;

        const result = await new AuthoringClient(indexer).reorder({ file: path.resolve('x.yaml'), path: 'spec.children', from: 9, to: 0 });

        assert.deepStrictEqual(result, { ok: false, diagnostics: [], error: 'reorder spec.children: index 9 out of range' });
    });

    suite('open document changed during the compute', () => {
        const original = 'kind: Text\nspec:\n  title: old\n  color: rot\n';
        let doc: vscode.TextDocument;

        setup(async () => {
            const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'bino-authoring-'));
            const file = path.join(dir, 'text.yaml');
            fs.writeFileSync(file, original);
            doc = await vscode.workspace.openTextDocument(vscode.Uri.file(file));
        });

        teardown(async () => {
            await vscode.commands.executeCommand('workbench.action.closeAllEditors');
        });

        /** Replace one string in the buffer, like the user typing. */
        async function type(from: string, to: string): Promise<void> {
            const at = doc.getText().indexOf(from);
            assert.ok(at >= 0, `${from} not in buffer`);
            const edit = new vscode.WorkspaceEdit();
            edit.replace(doc.uri, new vscode.Range(doc.positionAt(at), doc.positionAt(at + from.length)), to);
            assert.ok(await vscode.workspace.applyEdit(edit));
        }

        /**
         * A helper that sets the title on the text it was given, and before it
         * answers runs `during` for the given call number (1-based).
         */
        function slowHelper(during: Map<number, () => Promise<void>>): { indexer: WorkspaceIndexer; calls: () => number } {
            let calls = 0;
            const indexer = {
                editManifest: async (payload: Record<string, unknown>) => {
                    calls++;
                    await during.get(calls)?.();
                    const full = String(payload.content).replace(/title: \w+/, 'title: new');
                    return { ok: true, diagnostics: [], version: 'test', full };
                },
            } as unknown as WorkspaceIndexer;
            return { indexer, calls: () => calls };
        }

        test('a field set is recomputed on the new text and keeps the typing', async () => {
            const helper = slowHelper(new Map([[1, () => type('rot', 'neu')]]));

            const result = await new AuthoringClient(helper.indexer).edit({ file: doc.uri.fsPath, patch: { 'spec.title': 'new' } });

            assert.deepStrictEqual(result, { ok: true, applied: 'workspaceEdit' });
            assert.strictEqual(helper.calls(), 2);
            assert.strictEqual(doc.getText(), 'kind: Text\nspec:\n  title: new\n  color: neu\n');
        });

        test('a field set that loses the race twice returns a conflict and keeps the typing', async () => {
            const helper = slowHelper(new Map([[1, () => type('rot', 'neu')], [2, () => type('neu', 'blau')]]));

            const result = await new AuthoringClient(helper.indexer).edit({ file: doc.uri.fsPath, patch: { 'spec.title': 'new' } });

            assert.strictEqual(result.ok, false);
            assert.strictEqual(!result.ok && result.conflict, true);
            assert.strictEqual(doc.getText(), 'kind: Text\nspec:\n  title: old\n  color: blau\n');
        });

        test('a remove is not retried: it returns a conflict and keeps the typing', async () => {
            const helper = slowHelper(new Map([[1, () => type('rot', 'neu')]]));

            const result = await new AuthoringClient(helper.indexer).remove({ file: doc.uri.fsPath, paths: ['spec.title'] });

            assert.strictEqual(!result.ok && result.conflict, true);
            assert.strictEqual(helper.calls(), 1);
            assert.strictEqual(doc.getText(), 'kind: Text\nspec:\n  title: old\n  color: neu\n');
        });

        test('without a concurrent change the edit applies as one undo step', async () => {
            await vscode.window.showTextDocument(doc);
            const helper = slowHelper(new Map());

            const result = await new AuthoringClient(helper.indexer).edit({ file: doc.uri.fsPath, patch: { 'spec.title': 'new' } });

            assert.deepStrictEqual(result, { ok: true, applied: 'workspaceEdit' });
            assert.strictEqual(helper.calls(), 1);
            assert.strictEqual(doc.getText(), 'kind: Text\nspec:\n  title: new\n  color: rot\n');
            await vscode.commands.executeCommand('undo');
            assert.strictEqual(doc.getText(), original);
        });
    });
});
