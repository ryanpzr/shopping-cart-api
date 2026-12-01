// The OpenAPI contract lives at the repository root; the SPA serves a copy at /openapi.yaml
// (used by the API reference page). Docker builds from the repo root, local runs from web/.
import { copyFileSync, existsSync, mkdirSync } from 'node:fs';

const candidates = ['../openapi.yaml', './openapi.yaml'];
const src = candidates.find((p) => existsSync(p));
if (!src) throw new Error('openapi.yaml not found');
mkdirSync('public', { recursive: true });
copyFileSync(src, 'public/openapi.yaml');
