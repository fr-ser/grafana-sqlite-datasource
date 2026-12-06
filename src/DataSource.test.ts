import { setTemplateSrv } from '@grafana/runtime';

import { TemplateSrvMock } from './test/template_srv';
import { DataSource } from './DataSource';
import { FieldType, MutableDataFrame } from '@grafana/data';

describe('DataSource', () => {
  beforeEach(() => {
    setTemplateSrv(new TemplateSrvMock({}));
  });
  describe('variable replacing', () => {
    it('uses the template service for replacing variables', () => {
      const ds = new DataSource({} as any);
      const mockReplace = jest.fn((input: string) => 'mock response');
      ds.templateSrv.replace = mockReplace;

      const result = ds.applyTemplateVariables(
        {
          rawQueryText: 'SELECT 1',
          queryText: '',
        } as any,
        {
          __interval: { text: '2m', value: '2m' },
          __interval_ms: { text: '120000', value: 120000 },
        }
      );

      expect(mockReplace.mock.calls[0][0]).toBe('SELECT 1');
      expect(result.queryText).toBe('mock response');
    });

    it('does not change the query it receives', () => {
      const ds = new DataSource({} as any);
      ds.templateSrv.replace = jest.fn(() => 'replaced');
      const query = { refId: 'A', rawQueryText: 'SELECT $var', queryText: 'SELECT $var', timeColumns: [] };

      const result = ds.applyTemplateVariables(query, {});

      expect(result).toStrictEqual({ ...query, queryText: 'replaced' });
      expect(query.queryText).toBe('SELECT $var');
    });
  });

  describe('query variables', () => {
    it('returns the result of a query for a single column', async () => {
      const ds = new DataSource({} as any);
      const mockResponse = {
        data: [
          new MutableDataFrame({
            fields: [{ name: 'value', type: FieldType.number, values: [1, 2] }],
          }),
        ],
      };
      ds.query = jest.fn(() => ({ toPromise: async () => mockResponse })) as any;

      const result = await ds.metricFindQuery("SELECT 'my-query'", { variable: { datasource: 'sqlite' } });

      expect(result).toStrictEqual([{ text: 1 }, { text: 2 }]);
    });

    it('returns the result of a query for a text and values', async () => {
      const ds = new DataSource({} as any);
      const mockResponse = {
        data: [
          new MutableDataFrame({
            fields: [
              { name: '__value', type: FieldType.number, values: [1, 2] },
              { name: '__text', type: FieldType.number, values: ['a', 'b'] },
            ],
          }),
        ],
      };
      ds.query = jest.fn(() => ({ toPromise: async () => mockResponse })) as any;

      const result = await ds.metricFindQuery("SELECT 'my-query'", { variable: { datasource: 'sqlite' } });

      expect(result).toStrictEqual([
        { value: 1, text: 'a' },
        { value: 2, text: 'b' },
      ]);
    });

    it('throws for 2 columns if __text or __value is missing', async () => {
      const ds = new DataSource({} as any);
      const mockResponse = {
        data: [
          new MutableDataFrame({
            fields: [
              { name: 'value', type: FieldType.number, values: [1, 2] },
              { name: 'text', type: FieldType.number, values: ['a', 'b'] },
            ],
          }),
        ],
      };
      ds.query = jest.fn(() => ({ toPromise: async () => mockResponse })) as any;

      try {
        await ds.metricFindQuery("SELECT 'my-query'", { variable: { datasource: 'sqlite' } });
        fail('did not receive an error');
      } catch (error) {
        const errorMessage = (error as Error).toString();
        expect(errorMessage).toContain('No columns named "__text" and "__value" were found');
      }
    });

    it('throws for multiple columns', async () => {
      const ds = new DataSource({} as any);
      const mockResponse = {
        data: [
          new MutableDataFrame({
            fields: [
              { name: 'value', type: FieldType.number, values: [1, 2] },
              { name: 'name', type: FieldType.number, values: ['a', 'b'] },
              { name: 'label', type: FieldType.number, values: ['c', 'd'] },
            ],
          }),
        ],
      };
      ds.query = jest.fn(() => ({ toPromise: async () => mockResponse })) as any;

      try {
        await ds.metricFindQuery("SELECT 'my-query'", { variable: { datasource: 'sqlite' } });
        fail('did not receive an error');
      } catch (error) {
        const errorMessage = (error as Error).toString();
        expect(errorMessage).toContain('Received more than two (3) fields');
      }
    });

    it('passes the time range and scoped variables to the query', async () => {
      const ds = new DataSource({} as any);
      const mockResponse = { data: [{ fields: [{ name: 'value', values: [1] }] }] };
      const queryMock = jest.fn((request: any) => ({ toPromise: async () => mockResponse }));
      ds.query = queryMock as any;
      const range = { from: 'from', to: 'to', raw: {} };
      const scopedVars = { var: { text: 'a', value: 'a' } };

      await ds.metricFindQuery("SELECT 'my-query'", { range, scopedVars });

      expect(queryMock.mock.calls[0][0].range).toBe(range);
      expect(queryMock.mock.calls[0][0].scopedVars).toBe(scopedVars);
    });

    it('supports field values as plain arrays', async () => {
      const ds = new DataSource({} as any);
      const mockResponse = {
        data: [
          {
            fields: [
              { name: '__value', values: [1, 2] },
              { name: '__text', values: ['a', 'b'] },
            ],
          },
        ],
      };
      ds.query = jest.fn(() => ({ toPromise: async () => mockResponse })) as any;

      const result = await ds.metricFindQuery("SELECT 'my-query'");

      expect(result).toStrictEqual([
        { value: 1, text: 'a' },
        { value: 2, text: 'b' },
      ]);
    });

    it('returns no values for a response without data', async () => {
      const ds = new DataSource({} as any);
      ds.query = jest.fn(() => ({ toPromise: async () => ({ data: [] }) })) as any;

      expect(await ds.metricFindQuery("SELECT 'my-query'")).toStrictEqual([]);
    });

    it('throws for a server error', async () => {
      const ds = new DataSource({} as any);
      const mockResponse = {
        error: { message: 'test error' },
      };
      ds.query = jest.fn(() => ({ toPromise: async () => mockResponse })) as any;

      try {
        await ds.metricFindQuery("SELECT 'my-query'", { variable: { datasource: 'sqlite' } });
        fail('did not receive an error');
      } catch (error) {
        const errorMessage = (error as Error).toString();
        expect(errorMessage).toContain('test error');
      }
    });
  });
});
