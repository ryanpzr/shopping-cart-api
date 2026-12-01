import { describe, expect, it, vi } from 'vitest';
import { createApi } from './client';

describe('createApi', () => {
  it('calls the versioned API path and parses the JSON response', async () => {
    const fetchMock = vi.fn(
      async (_req: Request) =>
        new Response(JSON.stringify({ items: [], page: 1 }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
    );
    const api = createApi('http://localhost/api/v1', fetchMock as typeof fetch);

    const { data, response } = await api.GET('/products', {});

    expect(response.status).toBe(200);
    expect(data).toEqual({ items: [], page: 1 });
    expect(fetchMock).toHaveBeenCalledOnce();
    const req = fetchMock.mock.calls[0][0];
    expect(req.method).toBe('GET');
    expect(new URL(req.url).pathname).toBe('/api/v1/products');
  });
});
