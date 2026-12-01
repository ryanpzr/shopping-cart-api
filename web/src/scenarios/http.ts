import type { Http, Res } from './types';

const TIMEOUT_MS = 15_000;

/** A fetch-based client for the API. The base URL and fetch are injectable for tests. */
export function createHttp(baseUrl = '/api/v1', fetchImpl: typeof fetch = fetch): Http {
  return async (method, path, opts = {}) => {
    const headers: Record<string, string> = {};
    if (opts.body !== undefined) headers['Content-Type'] = 'application/json';
    if (opts.token) headers['Authorization'] = `Bearer ${opts.token}`;

    const started = performance.now();
    const response = await fetchImpl(`${baseUrl}${path}`, {
      signal: AbortSignal.timeout(TIMEOUT_MS),
      method,
      headers,
      body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
    });
    const text = await response.text();
    const ms = Math.round(performance.now() - started);

    let body: unknown = null;
    if (text) {
      try {
        body = JSON.parse(text);
      } catch {
        body = text;
      }
    }
    return { status: response.status, body, ms } as Res;
  };
}
