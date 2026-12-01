import createClient from 'openapi-fetch';
import type { paths } from './schema';

// Same-origin: nginx (Docker) and the Vite dev server both proxy /api to the backend.
// The base URL and fetch are injectable so scenarios can be tested outside a browser.
export function createApi(baseUrl = '/api/v1', fetch?: typeof globalThis.fetch) {
  return createClient<paths>({ baseUrl, fetch });
}

export const api = createApi();
