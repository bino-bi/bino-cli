import { MappingRow } from './wizardTypes';

/** Builds the mapping of a DataSet from the rows of the form. open says what the
 *  author still has to pick: a target without it is left out, never filled with a
 *  guess, because a wrong plan column gives a wrong variance. */
export function mappingOf(rows: MappingRow[]): { mapping: Record<string, unknown>; open: string[] } {
    const mapping: Record<string, unknown> = {};
    const open: string[] = [];
    for (const row of rows) {
        const target = row.target.trim();
        const value = row.kind === 'const' ? row.constant.trim() : row.source;
        if (!target) {
            open.push('a column has no name');
        } else if (target in mapping) {
            open.push(`${target} is there twice`);
        } else if (!value) {
            open.push(row.kind === 'const' ? `${target} needs a text` : `${target} needs a source column`);
        } else if (row.kind === 'const') {
            mapping[target] = { value };
        } else if (row.onlyColumn && !row.onlyValue) {
            open.push(`${target} needs the value of ${row.onlyColumn}`);
        } else if (row.onlyColumn) {
            mapping[target] = { column: value, where: { [row.onlyColumn]: row.onlyValue } };
        } else if (row.format.trim()) {
            mapping[target] = { column: value, format: row.format.trim() };
        } else {
            mapping[target] = value;
        }
    }
    return { mapping, open };
}
