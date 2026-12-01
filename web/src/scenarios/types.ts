export interface Res {
  status: number;
  // The API answers JSON; scenarios read fields they know, so the body is deliberately loose.
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  body: any;
  ms: number;
}

export interface RequestOptions {
  token?: string;
  body?: unknown;
}

export type Http = (method: string, path: string, opts?: RequestOptions) => Promise<Res>;

export interface CallRecord {
  n: number;
  method: string;
  path: string;
  token?: string;
  requestBody?: unknown;
  status: number;
  responseBody: unknown;
  ms: number;
}

export interface Check {
  label: string;
  expected: unknown;
  actual: unknown;
  ok: boolean;
}

export interface Ctx {
  http: Http;
  /** State shared by the steps of one scenario run (tokens, ids...). */
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  vars: Record<string, any>;
  /** Unique per run, so scenarios never collide with data from a previous run. */
  uid: string;
  /** A new unique token on every call, so a step that creates data can be re-run. */
  fresh: () => string;
  expect: (label: string, actual: unknown, expected: unknown) => void;
}

export interface Step {
  id: string;
  title: string;
  /** What the step does and why it matters, in one or two sentences. */
  narrative: string;
  /** Business rule proven by the step, e.g. BR-CART-005. */
  rule?: string;
  run: (ctx: Ctx) => Promise<void>;
}

export interface Scenario {
  id: string;
  title: string;
  summary: string;
  /** Optional infrastructure the scenario needs, shown in the UI and used to skip it in CI. */
  requires?: 'activity-log';
  steps: Step[];
}

export interface StepResult {
  status: 'pass' | 'fail' | 'error';
  checks: Check[];
  calls: CallRecord[];
  error?: string;
}
