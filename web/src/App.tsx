import { useMemo, useRef, useState } from 'react';
import { scenarios } from './scenarios/definitions';
import { createHttp } from './scenarios/http';
import { newRunState, runStep, type RunState } from './scenarios/runner';
import type { StepResult } from './scenarios/types';
import { HttpInspector } from './ui/HttpInspector';
import { ScenarioList, type Selection } from './ui/ScenarioList';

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

  async function execute(scenarioId: string, stepIds: string[]) {
    const scenario = scenarios.find((s) => s.id === scenarioId)!;
    setBusy(true);
    try {
      for (const stepId of stepIds) {
        const step = scenario.steps.find((s) => s.id === stepId)!;
        const result = await runStep(step, http, stateOf(scenarioId));
        setResults((r) => ({ ...r, [scenarioId]: { ...r[scenarioId], [stepId]: result } }));
        setSelected({ scenarioId, stepId });
        if (result.status !== 'pass') break;
      }
    } finally {
      setBusy(false);
    }
  }

  function reset(scenarioId: string) {
    delete states.current[scenarioId];
    setResults((r) => ({ ...r, [scenarioId]: {} }));
    setSelected((s) => (s?.scenarioId === scenarioId ? null : s));
  }

  const shown = selected ? results[selected.scenarioId]?.[selected.stepId] : undefined;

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
              onRunStep={(sc, step) => execute(sc, [step])}
              onRunAll={(sc) => {
                reset(sc);
                const ids = scenarios.find((s) => s.id === sc)!.steps.map((s) => s.id);
                void execute(sc, ids);
              }}
              onReset={reset}
            />
          </section>
          <section
            className="overflow-auto border-l border-slate-200 p-6 dark:border-slate-800"
            aria-label="HTTP inspector"
          >
            <HttpInspector result={shown} />
          </section>
        </main>
      ) : (
        <iframe title="API reference" src="/docs.html" className="min-h-0 flex-1 border-0" />
      )}
    </div>
  );
}
