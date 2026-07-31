import {request, GET, POST, PATCH, PUT, DELETE} from './fetch.ts';

// Mock the global fetch
const mockFetch = vi.fn().mockResolvedValue(new Response());
vi.stubGlobal('fetch', mockFetch);

beforeEach(() => {
  mockFetch.mockClear();
});

test('request sends GET by default', async () => {
  await request('/api/test');
  expect(mockFetch).toHaveBeenCalledWith('/api/test', expect.objectContaining({method: 'GET'}));
});

test('request sends JSON body for object data', async () => {
  const data = {key: 'value'};
  await request('/api/test', {method: 'POST', data});
  expect(mockFetch).toHaveBeenCalledWith('/api/test', expect.objectContaining({
    method: 'POST',
    body: JSON.stringify(data),
  }));
});

test('request sends JSON body for array data', async () => {
  const data = [1, 2, 3];
  await request('/api/test', {method: 'POST', data});
  expect(mockFetch).toHaveBeenCalledWith('/api/test', expect.objectContaining({
    method: 'POST',
    body: JSON.stringify(data),
  }));
});

test('request passes FormData as body', async () => {
  const data = new FormData();
  data.append('file', 'content');
  await request('/api/test', {method: 'POST', data});
  expect(mockFetch).toHaveBeenCalledWith('/api/test', expect.objectContaining({
    method: 'POST',
    body: data,
  }));
});

test('request passes URLSearchParams as body', async () => {
  const data = new URLSearchParams();
  data.append('key', 'value');
  await request('/api/test', {method: 'POST', data});
  expect(mockFetch).toHaveBeenCalledWith('/api/test', expect.objectContaining({
    method: 'POST',
    body: data,
  }));
});

test('request has no body when no data', async () => {
  await request('/api/test');
  expect(mockFetch).toHaveBeenCalledWith('/api/test', expect.objectContaining({
    method: 'GET',
  }));
  expect(mockFetch.mock.calls[0][1].body).toBeUndefined();
});

test('HTTP method helpers propagate correct method', async () => {
  await GET('/a');
  expect(mockFetch).toHaveBeenLastCalledWith('/a', expect.objectContaining({method: 'GET'}));

  await POST('/b');
  expect(mockFetch).toHaveBeenLastCalledWith('/b', expect.objectContaining({method: 'POST'}));

  await PATCH('/c');
  expect(mockFetch).toHaveBeenLastCalledWith('/c', expect.objectContaining({method: 'PATCH'}));

  await PUT('/d');
  expect(mockFetch).toHaveBeenLastCalledWith('/d', expect.objectContaining({method: 'PUT'}));

  await DELETE('/e');
  expect(mockFetch).toHaveBeenLastCalledWith('/e', expect.objectContaining({method: 'DELETE'}));
});
