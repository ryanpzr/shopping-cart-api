import { useMemo, useRef, useState } from 'react';
import { scenarios } from './scenarios/definitions';
import { createHttp } from './scenarios/http';
import { newRunState, runScenario, runStep, type RunState } from './scenarios/runner';
import type { StepResult } from './scenarios/types';
import { HttpInspector } from './ui/HttpInspector';
import { ScenarioList, type Selection } from './ui/ScenarioList';

const scenarioById = (id: string) => scenarios.find((s) => s.id === id)!;

type Tab = 'scenarios' | 'reference';
type Results = Record<string, Record<string, StepResult>>;

export function App() {
  const [tab, setTab] = useState<Tab>('scenarios');
  const [results, setResults] = useState<Results>({});
  const [selected, setSelected] = useState<Selection | null>(null);
  const [busy, setBusy] = useState(false);

  const http = useMemo(() => createHttp(), []);
  // Each scenario keeps its own run state (tokens, ids) so Reset only affects that scenario.
  const states = useRef<Record<string, RunState>>({});
  const stateOf = (id: string) => (states.current[id] ??= newRunState());

  async function withBusy(work: () => Promise<void>) {
    setBusy(true);
    try {
      await work();
    } finally {
      setBusy(false);
    }
  }

  function record(scenarioId: string, stepId: string, result: StepResult) {
    setResults((r) => ({ ...r, [scenarioId]: { ...r[scenarioId], [stepId]: result } }));
    setSelected({ scenarioId, stepId });
  }

  function runOne(scenarioId: string, stepId: string) {
    const steps = scenarioById(scenarioId).steps;
    const idx = steps.findIndex((s) => s.id === stepId);
    if (idx < 0) return;
    const step = steps[idx];
    // Re-running a step rebuilds the state the later steps depend on, so their results are stale.
    const stale = new Set(steps.slice(idx + 1).map((s) => s.id));
    setResults((r) => ({
      ...r,
      [scenarioId]: Object.fromEntries(
        Object.entries(r[scenarioId] ?? {}).filter(([id]) => !stale.has(id)),
      ),
    }));
    void withBusy(async () =>
      record(scenarioId, stepId, await runStep(step, http, stateOf(scenarioId))),
    );
  }

  function runAll(scenarioId: string) {
    reset(scenarioId);
    void withBusy(async () => {
      await runScenario(scenarioById(scenarioId), http, stateOf(scenarioId), (stepId, result) =>
        record(scenarioId, stepId, result),
      );
    });
  }

  function reset(scenarioId: string) {
    delete states.current[scenarioId];
    setResults((r) => ({ ...r, [scenarioId]: {} }));
    setSelected((s) => (s?.scenarioId === scenarioId ? null : s));
  }

  const shown = selected ? results[selected.scenarioId]?.[selected.stepId] : undefined;
  const shownStep = selected
    ? scenarioById(selected.scenarioId).steps.find((s) => s.id === selected.stepId)
    : undefined;

  return (
    <div className="flex h-screen flex-col">
      <header className="flex items-center gap-6 border-b border-slate-200 px-6 py-3 dark:border-slate-800">
        <h1 className="text-lg font-semibold">Shopping Cart API — live demo</h1>
        <nav className="flex gap-1 text-sm">
          {(['scenarios', 'reference'] as const).map((t) => (
            <button
              key={t}
              onClick={() => setTab(t)}
              className={`rounded px-3 py-1 ${
                tab === t
                  ? 'bg-slate-900 text-white dark:bg-slate-100 dark:text-slate-900'
                  : 'hover:bg-slate-200 dark:hover:bg-slate-800'
              }`}
            >
              {t === 'scenarios' ? 'Scenarios' : 'API reference'}
            </button>
          ))}
        </nav>
      </header>

      {tab === 'scenarios' ? (
        <main className="grid min-h-0 flex-1 grid-cols-1 md:grid-cols-2">
          <section className="overflow-auto p-6" aria-label="Scenarios">
            <ScenarioList
              scenarios={scenarios}
              results={results}
              selected={selected}
              busy={busy}
              onSelect={setSelected}
              onRunStep={runOne}
              onRunAll={runAll}
              onReset={reset}
            />
          </section>
          <section
            className="overflow-auto border-l border-slate-200 p-6 dark:border-slate-800"
            aria-label="HTTP inspector"
          >
            <HttpInspector step={shownStep} result={shown} />
          </section>
        </main>
      ) : (
        <iframe title="API reference" src="/docs.html" className="min-h-0 flex-1 border-0" />
      )}
    </div>
  );
}
