import * as assert from 'assert';
import * as vm from 'vm';
import { mappingOf } from '../wizard/mapping';
import { getWizardHtml } from '../wizard/wizardHtml';
import { buildScaffoldPayload } from '../wizard/wizardPanel';
import { CreateRequest, MappingRow } from '../wizard/wizardTypes';

function row(target: string, more: Partial<MappingRow>): MappingRow {
    return { target, kind: 'source', source: '', constant: '', onlyColumn: '', onlyValue: '', format: '', ...more };
}

const request: CreateRequest = {
    source: { kind: 'file', format: 'csv', absPath: '/data/sales.csv', fileName: 'sales.csv', locale: 'de' },
    dataSourceName: 'sales_src', dataSetName: 'sales', createDataSet: true, castMode: 'ambiguous', columns: [],
};

suite('wizard mapping', () => {
    test('the rows of the form become a mapping', () => {
        assert.deepStrictEqual(mappingOf([
            row('category', { source: 'Region' }),
            row('date', { source: 'Tag', format: '%d.%m.%Y' }),
            row('operation', { kind: 'const', constant: '+' }),
            row('ac1', { source: 'Umsatz', onlyColumn: 'Version', onlyValue: 'Ist' }),
            row('pl1', { source: 'Umsatz', onlyColumn: 'Version', onlyValue: 'Plan' }),
        ]), {
            mapping: {
                category: 'Region',
                date: { column: 'Tag', format: '%d.%m.%Y' },
                operation: { value: '+' },
                ac1: { column: 'Umsatz', where: { Version: 'Ist' } },
                pl1: { column: 'Umsatz', where: { Version: 'Plan' } },
            },
            open: [],
        });
    });

    test('what is not picked yet is named and not written', () => {
        assert.deepStrictEqual(mappingOf([
            row('ac1', { source: 'Umsatz' }),
            row('ac1', { source: 'Umsatz' }),
            row('pl1', { source: 'Umsatz', onlyColumn: 'Version' }),
            row('category', {}),
            row('setname', { kind: 'const' }),
            row(' ', { source: 'Umsatz' }),
        ]), {
            mapping: { ac1: 'Umsatz' },
            open: ['ac1 is there twice', 'pl1 needs the value of Version', 'category needs a source column', 'setname needs a text', 'a column has no name'],
        });
    });

    test('the payload has the mapping, or the columns of the SQL form', () => {
        const rows = [row('ac1', { source: 'Umsatz' })];
        assert.deepStrictEqual(buildScaffoldPayload({ ...request, rows }), {
            dataSource: { name: 'sales_src', type: 'csv', path: '/data/sales.csv', locale: 'de' },
            dataSet: { name: 'sales', mapping: { ac1: 'Umsatz' } },
        });
        const columns = [{ name: 'Umsatz', alias: 'ac1' }];
        assert.deepStrictEqual(buildScaffoldPayload({ ...request, columns }).dataSet, {
            name: 'sales', pretty: true, castMode: 'ambiguous', sql: '', columns,
        });
    });

    test('the script of the page parses', () => {
        const script = /<script nonce="[^"]*">([\s\S]*)<\/script>/.exec(getWizardHtml())?.[1];
        assert.ok(script);
        assert.doesNotThrow(() => new vm.Script(script));
    });

    test('create needs a column of the DataSet, in both modes', () => {
        const create = /  function create\(\) \{[\s\S]*?\n  \}/.exec(getWizardHtml())?.[0];
        assert.ok(create);
        for (const [columns, rows, checked, done] of [
            ['[]', 'undefined', true, false], ['[]', '[]', true, false], ['[]', 'undefined', false, true],
            ['[{}]', 'undefined', true, true], ['[]', '[{}]', true, true],
        ] as const) {
            const result = vm.runInNewContext(`(() => {
                let error = '', sent = false;
                const state = { source: {}, dataSourceName: 'src', dataSetName: 'set' }, vscode = { postMessage: () => { sent = true; } };
                const $ = () => ({ checked: ${checked}, value: '' }), showError = text => { error = text; };
                const readSourceOptions = () => {}, mappedColumns = () => ${columns}, mappingRows = () => ${rows};
                ${create}
                create();
                return sent ? 'sent' : error;
            })()`);
            assert.strictEqual(result, done ? 'sent' : 'Map at least one column, or switch "Create matching DataSet" off.', `${columns} ${rows} ${checked}`);
        }
    });
});
