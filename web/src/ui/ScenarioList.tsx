import type { Scenario, StepResult } from '../scenarios/types';
import { RuleBadge } from './RuleBadge';

export interface Selection {
  scenarioId: string;
  stepId: string;
}

interface Props {
  scenarios: Scenario[];
  results: Record<string, Record<string, StepResult>>;
  selected: Selection | null;
  busy: boolean;
  onSelect: (s: Selection) => void;
  onRunStep: (scenarioId: string, stepId: string) => void;
  onRunAll: (scenarioId: string) => void;
  onReset: (scenarioId: string) => void;
}

const ICON = { pass: '✓', fail: '✗', error: '!' } as const;
const ICON_COLOR = {
  pass: 'text-emerald-600',
  fail: 'text-red-600',
  error: 'text-red-600',
} as const;

export function ScenarioList({
  scenarios,
  results,
  selected,
  busy,
  onSelect,
  onRunStep,
  onRunAll,
  onReset,
}: Props) {
  return (
    <div className="space-y-6">
      {scenarios.map((sc, i) => {
        const res = results[sc.id] ?? {};
        const passed = sc.steps.filter((s) => res[s.id]?.status === 'pass').length;
        return (
          <section key={sc.id} aria-label={sc.title}>
            <header className="mb-2">
              <h2 className="text-base font-semibold">
                {i + 1}. {sc.title}
              </h2>
              <p className="text-sm text-slate-500">{sc.summary}</p>
              <div className="mt-2 flex items-center gap-2 text-sm">
                <button
                  disabled={busy}
                  onClick={() => onRunAll(sc.id)}
                  className="rounded bg-slate-900 px-3 py-1 text-white disabled:opacity-50 dark:bg-slate-100 dark:text-slate-900"
                >
                  Run all
                </button>
                <button
                  disabled={busy}
                  onClick={() => onReset(sc.id)}
                  className="rounded border border-slate-300 px-3 py-1 disabled:opacity-50 dark:border-slate-700"
                >
                  Reset
                </button>
                <span className="text-slate-500">
                  {passed}/{sc.steps.length} steps passed
                </span>
              </div>
            </header>
            <ol className="space-y-2">
              {sc.steps.map((step) => {
                const r = res[step.id];
                const isSel = selected?.scenarioId === sc.id && selected.stepId === step.id;
                return (
                  <li
                    key={step.id}
                    className={`rounded border p-3 ${
                      isSel
                        ? 'border-indigo-400 dark:border-indigo-500'
                        : 'border-slate-200 dark:border-slate-800'
                    }`}
                  >
                    <div className="flex items-start gap-2">
                      <span
                        aria-label={r ? r.status : 'not run'}
                        className={`w-4 font-bold ${r ? ICON_COLOR[r.status] : 'text-slate-400'}`}
                      >
                        {r ? ICON[r.status] : '•'}
                      </span>
                      <button
                        onClick={() => onSelect({ scenarioId: sc.id, stepId: step.id })}
                        className="flex-1 text-left"
                      >
                        <span className="font-medium">{step.title}</span>{' '}
                        {step.rule && <RuleBadge rule={step.rule} />}
                        <span className="mt-1 block text-sm text-slate-500">{step.narrative}</span>
                      </button>
                      <button
                        disabled={busy}
                        onClick={() => onRunStep(sc.id, step.id)}
                        className="rounded border border-slate-300 px-2 py-0.5 text-xs disabled:opacity-50 dark:border-slate-700"
                      >
                        Run step
                      </button>
                    </div>
                    {r && (
                      <ul className="ml-6 mt-2 space-y-0.5 text-xs">
                        {r.checks.map((c, k) => (
                          <li key={k} className={c.ok ? 'text-emerald-700' : 'text-red-700'}>
                            {c.ok ? '✓' : '✗'} {c.label}
                            {!c.ok && (
                              <span className="font-mono">
                                {' '}
                                (expected {JSON.stringify(c.expected)}, got{' '}
                                {JSON.stringify(c.actual)})
                              </span>
                            )}
                          </li>
                        ))}
                      </ul>
                    )}
                  </li>
                );
              })}
            </ol>
          </section>
        );
      })}
    </div>
  );
}
