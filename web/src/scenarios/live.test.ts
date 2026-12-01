import { describe, expect, it } from 'vitest';
import { scenarios } from './definitions';
import { createHttp } from './http';
import { newRunState, runScenario } from './runner';

// End-to-end: runs every scenario against a real API (docker compose). Skipped unless
// LIVE_API_URL is set, e.g. LIVE_API_URL=http://localhost:8080/api/v1 npm run test:live
const apiUrl = process.env.LIVE_API_URL;
// Scenarios that need the activity-log profile run only when LIVE_ACTIVITY=1.
const withActivity = process.env.LIVE_ACTIVITY === '1';

describe.skipIf(!apiUrl)('scenarios against the live API', () => {
  for (const scenario of scenarios) {
    it.skipIf(scenario.requires === 'activity-log' && !withActivity)(
      scenario.title,
      { timeout: 90_000 },
      async () => {
        const results = await runScenario(scenario, createHttp(apiUrl), newRunState());
        for (const step of scenario.steps) {
          const r = results[step.id];
          const failed = r?.checks.filter((c) => !c.ok) ?? [];
          expect(r?.error, `${step.id}: ${r?.error}`).toBeUndefined();
          expect(failed, `${step.id}: ${JSON.stringify(failed)}`).toEqual([]);
          expect(r?.status, step.id).toBe('pass');
        }
      },
    );
  }
});
