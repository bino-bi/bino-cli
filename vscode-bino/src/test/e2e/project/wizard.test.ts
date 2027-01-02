import * as assert from 'assert';
import * as cp from 'child_process';
import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';
import { buildScaffoldPayload } from '../../../wizard/wizardPanel';
import { MappingRow } from '../../../wizard/wizardTypes';
import { binoBin, needBino } from '../helpers';

const report = `apiVersion: bino.bi/v1alpha1
kind: LayoutPage
metadata: { name: page }
spec: { children: [{ kind: Table, spec: { dataset: sales } }] }
---
apiVersion: bino.bi/v1alpha1
kind: ReportArtefact
metadata: { name: report }
spec: { filename: report.pdf, title: Sales }
`;

suite('e2e: DataSource wizard', () => {
    test('the mapping of the form passes lint and gives the German numbers of the file', function () {
        needBino(this);
        const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'bino-wizard-'));
        const bino = (args: string[], input = '') => cp.execFileSync(binoBin!, args, { cwd: dir, input, encoding: 'utf8' });
        try {
            fs.writeFileSync(path.join(dir, 'bino.toml'), 'report-id = "t"\n');
            fs.writeFileSync(path.join(dir, 'report.yaml'), report);
            fs.writeFileSync(path.join(dir, 'sales.csv'),
                'Region;Version;Umsatz\nNord;Ist;1.000,50\nNord;Ist;20\nNord;Plan;1.100\nSüd;Plan;50,25\n');

            const empty = { constant: '', onlyColumn: '', onlyValue: '', format: '' };
            const rows: MappingRow[] = [
                { target: 'category', kind: 'source', source: 'Region', ...empty },
                { target: 'ac1', kind: 'source', source: 'Umsatz', ...empty, onlyColumn: 'Version', onlyValue: 'Ist' },
                { target: 'pl1', kind: 'source', source: 'Umsatz', ...empty, onlyColumn: 'Version', onlyValue: 'Plan' },
            ];
            const payload = buildScaffoldPayload({
                source: { kind: 'file', format: 'csv', absPath: path.join(dir, 'sales.csv'), fileName: 'sales.csv', locale: 'de' },
                dataSourceName: 'sales_src', dataSetName: 'sales', createDataSet: true, castMode: 'ambiguous', columns: [], rows,
            });
            const written = JSON.parse(bino(['lsp-helper', 'scaffold', dir, '--payload-file', '-'], JSON.stringify(payload)));
            assert.deepStrictEqual([written.ok, written.error, written.warnings], [true, undefined, undefined]);

            bino(['lint', '--work-dir', dir, '--fail-on-warnings']);
            const got = JSON.parse(bino(['lsp-helper', 'rows', dir, 'sales'])).rows;
            assert.deepStrictEqual(got.map((r: Record<string, unknown>) => [r.category, r.categoryIndex, r.ac1, r.pl1]),
                [['Nord', 1, 1020.5, 1100], ['Süd', 2, null, 50.25]]);
        } finally {
            fs.rmSync(dir, { recursive: true, force: true });
        }
    });
});
