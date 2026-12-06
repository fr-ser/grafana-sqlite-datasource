import { render } from '@testing-library/react';
import React from 'react';

import { ConfigEditor } from './ConfigEditor';

describe('ConfigEditor', () => {
  it('sets all default values of a new data source in a single update', () => {
    const onOptionsChange = jest.fn();
    const options = { jsonData: { path: '/data.db' }, secureJsonFields: {} };

    render(<ConfigEditor options={options as any} onOptionsChange={onOptionsChange} />);

    expect(onOptionsChange).toHaveBeenCalledTimes(1);
    expect(onOptionsChange).toHaveBeenCalledWith({
      ...options,
      jsonData: { path: '/data.db', pathPrefix: 'file:', attachLimit: 0, pathOptions: '_pragma=query_only(1)' },
    });
  });

  it('keeps the values of an existing data source', () => {
    const onOptionsChange = jest.fn();
    const options = {
      jsonData: { path: '/data.db', pathPrefix: '', attachLimit: 1, pathOptions: '' },
      secureJsonFields: {},
    };

    render(<ConfigEditor options={options as any} onOptionsChange={onOptionsChange} />);

    expect(onOptionsChange).not.toHaveBeenCalled();
  });
});
