import * as ui from '@grafana/ui';
import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import React from 'react';

import { QueryEditor } from './QueryEditor';
import { defaultQuery } from './types';

// based on examples from the grafana repo
// https://github.com/grafana/grafana/blob/467e375fe6c3de0309a69664b32301e22c0f5f7e/public/app/plugins/datasource/cloudwatch/components/MetricsQueryEditor/MetricsQueryEditor.test.tsx#L18
jest.mock('@grafana/ui', () => ({
  ...jest.requireActual<typeof ui>('@grafana/ui'),
  CodeEditor: function CodeEditor({ value }: { value: string }) {
    return <pre>{value}</pre>;
  },
}));

describe('QueryEditor', () => {
  let onChangeMock: jest.Mock;
  let onRunQueryMock: jest.Mock;
  let queryEditor: React.ReactElement;

  beforeEach(() => {
    onChangeMock = jest.fn();
    onRunQueryMock = jest.fn();
    queryEditor = (
      <QueryEditor onChange={onChangeMock} onRunQuery={onRunQueryMock} query={null as any} datasource={null as any} />
    );
  });

  it('allows editing the queryType', async () => {
    const { findByRole } = render(queryEditor);
    const queryTypeContainer = await findByRole('query-type-container');

    fireEvent.focus(queryTypeContainer.querySelector('input') as HTMLInputElement);
    fireEvent.keyDown(queryTypeContainer.querySelector('input') as HTMLInputElement, { key: 'Down', code: 'Down' });
    fireEvent.click(await screen.findByText('Time series'));

    expect(onRunQueryMock).toHaveBeenCalled();
    expect(onChangeMock).toHaveBeenLastCalledWith({
      ...defaultQuery,
      queryType: 'time series',
    });
  });

  it('allows adding time columns', async () => {
    const { findByRole } = render(queryEditor);

    const selector = await findByRole('time-column-selector');
    const selectorInput = selector.querySelector('input') as HTMLInputElement;

    await userEvent.type(selectorInput, 'test_column', { delay: 1 });
    await userEvent.keyboard('{enter}');

    expect(onRunQueryMock).toHaveBeenCalled();
    expect(onChangeMock).toHaveBeenLastCalledWith({
      ...defaultQuery,
      timeColumns: ['time', 'ts', 'test_column'],
    });
  });

  it('allows removing time columns', async () => {
    const { findByText } = render(queryEditor);

    const timeTag = await findByText('time', { selector: "div[role='time-column-selector'] span" });
    await userEvent.click(timeTag.parentElement!.querySelector('svg') as SVGElement);

    expect(onRunQueryMock).toHaveBeenCalled();
    expect(onChangeMock).toHaveBeenLastCalledWith({
      ...defaultQuery,
      timeColumns: ['ts'],
    });
  });

  it('stores the default values of a new query without running it', () => {
    render(queryEditor);

    expect(onChangeMock).toHaveBeenCalledTimes(1);
    expect(onChangeMock).toHaveBeenCalledWith(defaultQuery);
    expect(onRunQueryMock).not.toHaveBeenCalled();
  });

  it('does not change the query of the props', () => {
    const query = { refId: 'A', rawQueryText: 'SELECT 1' };
    render(
      <QueryEditor onChange={onChangeMock} onRunQuery={onRunQueryMock} query={query as any} datasource={null as any} />
    );

    expect(query).toStrictEqual({ refId: 'A', rawQueryText: 'SELECT 1' });
    expect(onChangeMock).toHaveBeenCalledWith({ ...defaultQuery, refId: 'A', rawQueryText: 'SELECT 1' });
  });

  it('does not store the defaults of a complete query', () => {
    render(
      <QueryEditor
        onChange={onChangeMock}
        onRunQuery={onRunQueryMock}
        query={{ ...defaultQuery, refId: 'A' } as any}
        datasource={null as any}
      />
    );

    expect(onChangeMock).not.toHaveBeenCalled();
  });

  it('runs the query of the legacy editor on blur, not on every key stroke', async () => {
    const { findByRole } = render(
      <QueryEditor
        onChange={onChangeMock}
        onRunQuery={onRunQueryMock}
        query={{ ...defaultQuery, refId: 'A', rawQueryText: '' } as any}
        datasource={null as any}
      />
    );
    await userEvent.click(await findByRole('use-legacy-editor-switch'));

    const textArea = await findByRole('query-editor-input');
    fireEvent.change(textArea, { target: { value: 'SELECT 1' } });
    fireEvent.change(textArea, { target: { value: 'SELECT 12' } });

    expect(onChangeMock).toHaveBeenLastCalledWith({
      ...defaultQuery,
      refId: 'A',
      rawQueryText: 'SELECT 12',
      queryText: 'SELECT 12',
    });
    expect(onRunQueryMock).not.toHaveBeenCalled();

    fireEvent.blur(textArea);
    expect(onRunQueryMock).toHaveBeenCalledTimes(1);
  });
});
