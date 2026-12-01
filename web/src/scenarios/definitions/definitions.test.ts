import { readdirSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { scenarios } from '.';

const specDir = fileURLToPath(new URL('../../../../sdd/specs', import.meta.url));
const spec = [
  readFileSync(`${specDir}/business-rules.md`, 'utf8'),
  ...readdirSync(`${specDir}/modules`).map((f) => readFileSync(`${specDir}/modules/${f}`, 'utf8')),
].join('\n');

// Cheap structural checks that run without an API (the behavior is covered by live.test.ts).
describe('scenario definitions', () => {
  it('has unique scenario ids', () => {
    const ids = scenarios.map((s) => s.id);
    expect(new Set(ids).size).toBe(ids.length);
  });

  for (const sc of scenarios) {
    describe(sc.id, () => {
      it('has unique step ids and a narrative for every step', () => {
        const ids = sc.steps.map((s) => s.id);
        expect(new Set(ids).size).toBe(ids.length);
        for (const step of sc.steps) expect(step.narrative.length, step.id).toBeGreaterThan(10);
      });

      it('names rules like BR-XXX-000 that exist in the business rules spec', () => {
        for (const step of sc.steps) {
          if (!step.rule) continue;
          expect(step.rule, step.id).toMatch(/^BR-[A-Z]+(-[A-Z]+)*-\d{3}$/);
          expect(spec, `${step.rule} is not defined in business-rules.md`).toContain(
            `**${step.rule} —`,
          );
        }
      });
    });
  }
});
