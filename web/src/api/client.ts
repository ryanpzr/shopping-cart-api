import createClient from 'openapi-fetch';
import type { paths } from './schema';

// Same-origin: nginx (Docker) and the Vite dev server both proxy /api to the backend.
export const api = createClient<paths>({ baseUrl: '/api/v1' });
