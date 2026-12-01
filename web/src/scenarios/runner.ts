import type { CallRecord, Check, Ctx, Http, Scenario, Step, StepResult } from './types';

export interface RunState {
  vars: Ctx['vars'];
  uid: string;
  seq: number;
}

export function newRunState(): RunState {
  const uid = `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
  return { vars: {}, uid, seq: 0 };
}

/** Runs one step, recording every HTTP call and every check it makes. */
export async function runStep(step: Step, http: Http, state: RunState): Promise<StepResult> {
  const calls: CallRecord[] = [];
  const checks: Check[] = [];

  const recording: Http = async (method, path, opts) => {
    const res = await http(method, path, opts);
    calls.push({
      n: calls.length + 1,
      method,
      path,
      token: opts?.token,
      requestBody: opts?.body,
      status: res.status,
      responseBody: res.body,
      ms: res.ms,
    });
    return res;
  };

  const ctx: Ctx = {
    http: recording,
    vars: state.vars,
    uid: state.uid,
    fresh: () => `${state.uid}-${++state.seq}`,
    expect(label, actual, expected) {
      checks.push({ label, expected, actual, ok: Object.is(actual, expected) });
    },
  };

  try {
    await step.run(ctx);
  } catch (e) {
    return { status: 'error', checks, calls, error: e instanceof Error ? e.message : String(e) };
  }
  return { status: checks.every((c) => c.ok) ? 'pass' : 'fail', checks, calls };
}

/** Runs the steps in order and stops at the first one that does not pass. */
export async function runScenario(
  scenario: Scenario,
  http: Http,
  state: RunState,
  onResult?: (stepId: string, result: StepResult) => void,
): Promise<Record<string, StepResult>> {
  const results: Record<string, StepResult> = {};
  for (const step of scenario.steps) {
    const result = await runStep(step, http, state);
    results[step.id] = result;
    onResult?.(step.id, result);
    if (result.status !== 'pass') break;
  }
  return results;
}
