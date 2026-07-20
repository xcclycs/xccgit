import {request, GET, POST, PATCH, PUT, DELETE} from './fetch.ts';

// Mock global fetch
const mockFetch = vi.fn();
vi.stubGlobal('fetch', mockFetch);

beforeEach(() => {
  mockFetch.mockReset();
});

describe('request', () => {
  test('makes GET request with default options', async () => {
    mockFetch.mockResolvedValue(new Response());
    await request('https://example.com/api');
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({
        method: 'GET',
      })
    );
  });

  test('makes POST request with JSON body', async () => {
    mockFetch.mockResolvedValue(new Response());
    const data = {key: 'value', number: 42};
    await request('https://example.com/api', {method: 'POST', data});
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(data),
      })
    );
  });

  test('makes POST request with array data', async () => {
    mockFetch.mockResolvedValue(new Response());
    const data = [{id: 1}, {id: 2}];
    await request('https://example.com/api', {method: 'POST', data});
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(data),
      })
    );
  });

  test('makes request with FormData', async () => {
    mockFetch.mockResolvedValue(new Response());
    const formData = new FormData();
    formData.append('file', 'content');
    await request('https://example.com/api', {method: 'POST', data: formData});
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({
        method: 'POST',
        body: formData,
      })
    );
  });

  test('makes request with URLSearchParams', async () => {
    mockFetch.mockResolvedValue(new Response());
    const params = new URLSearchParams();
    params.append('key', 'value');
    await request('https://example.com/api', {method: 'POST', data: params});
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({
        method: 'POST',
        body: params,
      })
    );
  });

  test('preserves custom headers', async () => {
    mockFetch.mockResolvedValue(new Response());
    await request('https://example.com/api', {
      headers: {'X-Custom-Header': 'custom-value'},
    });
    // Check that headers were passed (they will be converted to Headers object)
    const callArgs = mockFetch.mock.calls[0][1];
    expect(callArgs.headers).toBeDefined();
  });

  test('passes through additional fetch options', async () => {
    mockFetch.mockResolvedValue(new Response());
    await request('https://example.com/api', {
      method: 'POST',
      credentials: 'include',
      mode: 'cors',
    });
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({
        method: 'POST',
        credentials: 'include',
        mode: 'cors',
      })
    );
  });

  test('handles null data', async () => {
    mockFetch.mockResolvedValue(new Response());
    await request('https://example.com/api', {method: 'POST', data: null});
    const callArgs = mockFetch.mock.calls[0][1];
    expect(callArgs.body).toBeUndefined();
  });

  test('handles undefined data', async () => {
    mockFetch.mockResolvedValue(new Response());
    await request('https://example.com/api', {method: 'POST'});
    const callArgs = mockFetch.mock.calls[0][1];
    expect(callArgs.body).toBeUndefined();
  });
});

describe('HTTP method helpers', () => {
  test('GET helper calls request with GET method', async () => {
    mockFetch.mockResolvedValue(new Response());
    await GET('https://example.com/api');
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({method: 'GET'})
    );
  });

  test('POST helper calls request with POST method', async () => {
    mockFetch.mockResolvedValue(new Response());
    await POST('https://example.com/api');
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({method: 'POST'})
    );
  });

  test('PATCH helper calls request with PATCH method', async () => {
    mockFetch.mockResolvedValue(new Response());
    await PATCH('https://example.com/api');
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({method: 'PATCH'})
    );
  });

  test('PUT helper calls request with PUT method', async () => {
    mockFetch.mockResolvedValue(new Response());
    await PUT('https://example.com/api');
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({method: 'PUT'})
    );
  });

  test('DELETE helper calls request with DELETE method', async () => {
    mockFetch.mockResolvedValue(new Response());
    await DELETE('https://example.com/api');
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({method: 'DELETE'})
    );
  });

  test('POST helper passes data option', async () => {
    mockFetch.mockResolvedValue(new Response());
    const data = {key: 'value'};
    await POST('https://example.com/api', {data});
    expect(mockFetch).toHaveBeenCalledWith(
      'https://example.com/api',
      expect.objectContaining({
        method: 'POST',
        body: JSON.stringify(data),
      })
    );
  });
});