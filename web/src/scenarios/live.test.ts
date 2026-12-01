import { describe, expect, it } from 'vitest';
import { scenarios } from './definitions';
import { createHttp } from './http';
import { newRunState, runScenario } from './runner';

// End-to-end: runs every scenario against a real API (docker compose). Skipped unless
// API_URL is set, e.g. API_URL=http://localhost:8080/api/v1 npm test
const apiUrl = process.env.API_URL;

describe.skipIf(!apiUrl)('scenarios against the live API', () => {
  for (const scenario of scenarios) {
    it(scenario.title, async () => {
      const results = await runScenario(scenario, createHttp(apiUrl), newRunState());
      for (const step of scenario.steps) {
        const r = results[step.id];
        const failed = r?.checks.filter((c) => !c.ok) ?? [];
        expect(r?.error, `${step.id}: ${r?.error}`).toBeUndefined();
        expect(failed, `${step.id}: ${JSON.stringify(failed)}`).toEqual([]);
        expect(r?.status, step.id).toBe('pass');
      }
    });
  }
});
