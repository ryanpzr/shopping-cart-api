import { describe, expect, it } from 'vitest';
import { scenarios } from '.';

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

      it('names rules like BR-XXX-000', () => {
        for (const step of sc.steps) {
          if (step.rule) expect(step.rule, step.id).toMatch(/^BR-[A-Z]+-\d{3}$/);
        }
      });
    });
  }
});
