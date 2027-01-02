// Shared types for the DataSource/DataSet wizard webview and its host.

export type FileFormat = 'csv' | 'excel' | 'parquet';
export type DbType = 'postgres_query' | 'mysql_query' | 'gateway';

export interface FileSource {
    kind: 'file';
    format: FileFormat;
    absPath: string;
    fileName: string;
    // CSV options
    delimiter?: string;
    header?: boolean;
    skipRows?: number;
    /** 'de' reads 1.234,56 and 31.12.2025. */
    locale?: string;
    // Excel
    sheet?: string;
    sheets?: string[];
}

export interface DbConnection {
    host: string;
    port: number;
    database: string;
    schema?: string;
    user: string;
    secret: string;
}

export interface DbSource {
    kind: 'database';
    dbType: DbType;
    connection: DbConnection;
    query: string;
    /** Data gateway name, for dbType 'gateway'. Its URL and token come from the environment or bino.toml. */
    gateway?: string;
}

export type SourceConfig = FileSource | DbSource;

export interface ProbeColumn {
    name: string;
    type: string;
}

export interface DetectedCSV {
    delimiter?: string;
    hasHeader?: boolean;
    skipRows?: number;
}

export interface IntrospectResult {
    columns: ProbeColumn[];
    sheets?: string[];
    sampleRows: Record<string, any>[];
    truncated: boolean;
    detectedCsv?: DetectedCSV;
    /** The different values of a column that has only a few. */
    values?: Record<string, string[]>;
    error?: string;
}

/** A generated output column for the DataSet SELECT - a mapped source column,
 *  a constant, or a raw expression (the schema-driven mapper builds these). */
export interface MappedColumn {
    /** Source column to read from. Omitted for constant/expression columns. */
    name?: string;
    /** Dataset column name (the output alias), e.g. "ac1", "category", "_region". */
    alias: string;
    /** Introspected source type (informational; decides if a cast is redundant). */
    type?: string;
    /** Cast type to apply to a source column. */
    targetType?: string;
    /** Raw SQL expression emitted verbatim (constant or expression columns). */
    expr?: string;
}

/** A target of the mapping that the author has filled in the form. */
export interface MappingRow {
    target: string;
    kind: 'source' | 'const';
    source: string;
    constant: string;
    /** For a slot: only the rows with onlyValue in onlyColumn count. */
    onlyColumn: string;
    onlyValue: string;
    /** For date: the form of a text date. */
    format: string;
}

/** A standard dataset column (mirrors dataset.StandardColumn in Go). */
export interface StandardColumn {
    name: string;
    kind: 'number' | 'string';
    group: string;
    /** Partner column that must accompany this one (e.g. category <-> categoryIndex). */
    pair?: string;
}

// --- Host -> webview messages ---
export type HostMessage =
    | { type: 'init'; source: SourceConfig; dataSourceName: string; dataSetName: string; secrets: string[]; sampleRowLimit: number; datasetSchema: StandardColumn[]; canMap: boolean }
    | { type: 'introspectResult'; result: IntrospectResult }
    | { type: 'sql'; sql: string; open?: string[] }
    | { type: 'datasetPreview'; columns: ProbeColumn[]; rows: Record<string, any>[]; truncated: boolean; warnings?: string[]; error?: string }
    | { type: 'busy'; busy: boolean }
    | { type: 'created'; files: { path: string }[]; error?: string };

// --- Webview -> host messages ---
// With rows the DataSet gets a mapping, without them SQL.
export type WebviewMessage =
    | { type: 'introspect'; source: SourceConfig }
    | { type: 'generateSql'; source: SourceConfig; dataSourceName: string; columns: MappedColumn[]; castMode: string; rows?: MappingRow[] }
    | { type: 'previewDataset'; source: SourceConfig; dataSourceName: string; sql: string; rows?: MappingRow[] }
    | { type: 'create'; payload: CreateRequest };

/** What the webview sends on Create; the host expands it into a scaffold payload. */
export interface CreateRequest {
    source: SourceConfig;
    dataSourceName: string;
    dataSetName: string;
    createDataSet: boolean;
    castMode: string;
    columns: MappedColumn[];
    /** User-edited DataSet SQL; when set, scaffolding writes it verbatim. */
    sql?: string;
    rows?: MappingRow[];
}
