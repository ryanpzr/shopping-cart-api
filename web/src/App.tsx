import { useState } from 'react';

type Tab = 'scenarios' | 'reference';

export function App() {
  const [tab, setTab] = useState<Tab>('scenarios');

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
            <p className="text-slate-500">Scenarios will appear here.</p>
          </section>
          <section
            className="overflow-auto border-l border-slate-200 p-6 dark:border-slate-800"
            aria-label="HTTP inspector"
          >
            <p className="text-slate-500">Run a step to inspect the request and response.</p>
          </section>
        </main>
      ) : (
        <iframe title="API reference" src="/docs.html" className="min-h-0 flex-1 border-0" />
      )}
    </div>
  );
}
