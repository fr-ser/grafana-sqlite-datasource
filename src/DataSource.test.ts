import { setTemplateSrv } from '@grafana/runtime';

import { DataSource } from './DataSource';

/** A data source whose queries to the backend return the response */
function dataSourceWithResponse(response: object) {
  const ds = new DataSource({} as any);
  const queryMock = jest.fn((request: any) => ({ toPromise: async () => response }));
  ds.query = queryMock as any;
  return { ds, queryMock };
}

describe('DataSource', () => {
  it('replaces the variables of the raw query text without changing the query', () => {
    const replaceMock = jest.fn(() => 'SELECT 1');
    setTemplateSrv({ replace: replaceMock } as any);
    const ds = new DataSource({} as any);
    const query = { refId: 'A', rawQueryText: 'SELECT $var', queryText: 'old', timeColumns: [] };
    const scopedVars = { var: { text: '1', value: '1' } };

    const result = ds.applyTemplateVariables(query, scopedVars);

    expect(replaceMock).toHaveBeenCalledWith('SELECT $var', scopedVars);
    expect(result).toStrictEqual({ ...query, queryText: 'SELECT 1' });
    expect(query.queryText).toBe('old');
  });

  describe('query variables', () => {
    it('returns the values of a single column as texts', async () => {
      const { ds } = dataSourceWithResponse({ data: [{ fields: [{ name: 'value', values: [1, 2] }] }] });

      expect(await ds.metricFindQuery("SELECT 'my-query'")).toStrictEqual([{ text: 1 }, { text: 2 }]);
    });

    it('returns the texts and values of the columns __text and __value', async () => {
      const { ds } = dataSourceWithResponse({
        data: [
          {
            fields: [
              { name: '__value', values: [1, 2] },
              { name: '__text', values: ['a', 'b'] },
            ],
          },
        ],
      });

      expect(await ds.metricFindQuery("SELECT 'my-query'")).toStrictEqual([
        { value: 1, text: 'a' },
        { value: 2, text: 'b' },
      ]);
    });

    it('supports the field values of Grafana < 10 (vectors)', async () => {
      const { ds } = dataSourceWithResponse({
        data: [{ fields: [{ name: 'value', values: { toArray: () => [1, 2] } }] }],
      });

      expect(await ds.metricFindQuery("SELECT 'my-query'")).toStrictEqual([{ text: 1 }, { text: 2 }]);
    });

    it('returns no values for a response without data', async () => {
      const { ds } = dataSourceWithResponse({ data: [] });

      expect(await ds.metricFindQuery("SELECT 'my-query'")).toStrictEqual([]);
    });

    it('passes the time range and scoped variables to the query', async () => {
      const { ds, queryMock } = dataSourceWithResponse({ data: [] });
      const range = { from: 'from', to: 'to', raw: {} };
      const scopedVars = { var: { text: 'a', value: 'a' } };

      await ds.metricFindQuery("SELECT 'my-query'", { range, scopedVars });

      expect(queryMock.mock.calls[0][0].range).toBe(range);
      expect(queryMock.mock.calls[0][0].scopedVars).toBe(scopedVars);
    });

    it('throws for 2 columns if __text or __value is missing', async () => {
      const { ds } = dataSourceWithResponse({
        data: [
          {
            fields: [
              { name: 'value', values: [1, 2] },
              { name: 'text', values: ['a', 'b'] },
            ],
          },
        ],
      });

      await expect(ds.metricFindQuery("SELECT 'my-query'")).rejects.toThrow(
        'No columns named "__text" and "__value" were found'
      );
    });

    it('throws for more than 2 columns', async () => {
      const { ds } = dataSourceWithResponse({
        data: [
          {
            fields: [
              { name: 'value', values: [1, 2] },
              { name: 'name', values: ['a', 'b'] },
              { name: 'label', values: ['c', 'd'] },
            ],
          },
        ],
      });

      await expect(ds.metricFindQuery("SELECT 'my-query'")).rejects.toThrow('Received more than two (3) fields');
    });

    it('throws for a server error', async () => {
      const { ds } = dataSourceWithResponse({ error: { message: 'test error' } });

      await expect(ds.metricFindQuery("SELECT 'my-query'")).rejects.toThrow('test error');
    });
  });
});
