import { DataSourceInstanceSettings, DataFrame, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';
import { MyDataSourceOptions, SQLiteQuery } from './types';

/**
 * The values of a field are a plain array since Grafana 10 (where toArray is deprecated)
 * and a Vector with toArray before.
 */
function valuesToArray(values: any): any[] {
  return Array.isArray(values) ? values : values.toArray();
}

export class DataSource extends DataSourceWithBackend<SQLiteQuery, MyDataSourceOptions> {
  templateSrv;

  constructor(instanceSettings: DataSourceInstanceSettings<MyDataSourceOptions>) {
    super(instanceSettings);

    this.templateSrv = getTemplateSrv();
    this.annotations = {};
  }

  applyTemplateVariables(query: SQLiteQuery, scopedVars: ScopedVars): SQLiteQuery {
    // a new query object, the query of the panel must not be changed
    return { ...query, queryText: this.templateSrv.replace(query.rawQueryText, scopedVars) };
  }

  async metricFindQuery(query: string, options?: any) {
    if (!query) {
      return [];
    }
    const response = await this.query({
      // the time range of the dashboard (for $__from and $__to in the query)
      range: options?.range,
      scopedVars: options?.scopedVars ?? {},
      targets: [
        {
          refId: 'metricFindQuery',
          rawQueryText: query,
          queryText: query,
          timeColumns: [],
        },
      ],
    } as any).toPromise();

    if (response === undefined) {
      throw new Error('Received no response at all');
    } else if (response.error) {
      throw new Error(response.error.message);
    }

    const data = response.data[0] as DataFrame | undefined;
    if (data === undefined || data.fields.length === 0) {
      return [];
    } else if (data.fields.length === 1) {
      return valuesToArray(data.fields[0].values).map((text) => ({ text }));
    } else if (data.fields.length === 2) {
      const textIndex = data.fields.findIndex((x) => x.name === '__text');
      const valueIndex = data.fields.findIndex((x) => x.name === '__value');
      if (textIndex === -1 || valueIndex === -1) {
        throw new Error(
          `No columns named "__text" and "__value" were found. Columns: ${data.fields.map((x) => x.name).join(',')}`
        );
      }

      const valueArray = valuesToArray(data.fields[valueIndex].values);
      return valuesToArray(data.fields[textIndex].values).map((text, index) => ({ text, value: valueArray[index] }));
    } else {
      throw new Error(
        `Received more than two (${data.fields.length}) fields: ${data.fields.map((x) => x.name).join(',')}`
      );
    }
  }
}
