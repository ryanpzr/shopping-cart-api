import type { CallRecord, Step, StepResult } from '../scenarios/types';
import { JwtView } from './JwtView';
import { RuleBadge } from './RuleBadge';

function statusColor(status: number) {
  if (status >= 500) return 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-200';
  if (status >= 400) return 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-200';
  return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200';
}

function Json({ value }: { value: unknown }) {
  const text = typeof value === 'string' ? value : JSON.stringify(value, null, 2);
  return (
    <pre className="max-h-64 overflow-auto rounded bg-slate-100 p-3 text-xs dark:bg-slate-900">
      {text}
    </pre>
  );
}

function Call({ call }: { call: CallRecord }) {
  return (
    <article className="mb-4 rounded border border-slate-200 p-3 dark:border-slate-800">
      <header className="flex flex-wrap items-center gap-2 font-mono text-sm">
        <span className="font-semibold">{call.method}</span>
        <span className="break-all">/api/v1{call.path}</span>
        <span className={`rounded px-1.5 py-0.5 text-xs ${statusColor(call.status)}`}>
          {call.status}
        </span>
        <span className="text-xs text-slate-500">{call.ms} ms</span>
        {call.token && <span className="text-xs text-slate-500">Bearer token</span>}
      </header>
      {call.requestBody !== undefined && (
        <>
          <h4 className="mb-1 mt-3 text-xs font-semibold uppercase text-slate-500">Request</h4>
          <Json value={call.requestBody} />
        </>
      )}
      <h4 className="mb-1 mt-3 text-xs font-semibold uppercase text-slate-500">Response</h4>
      <Json value={call.responseBody} />
    </article>
  );
}

export function HttpInspector({ step, result }: { step?: Step; result?: StepResult }) {
  if (!step || !result) {
    return <p className="text-slate-500">Run a step to inspect the request and response.</p>;
  }
  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <h3 className="font-semibold">{step.title}</h3>
        {step.rule && (
          <>
            <span className="text-xs text-slate-500">rule proven:</span>
            <RuleBadge rule={step.rule} />
          </>
        )}
      </div>
      {result.error && (
        <p className="mb-3 rounded bg-red-100 p-3 text-sm text-red-800 dark:bg-red-950 dark:text-red-200">
          {result.error}
        </p>
      )}
      {result.calls.map((c) => (
        <Call key={c.n} call={c} />
      ))}
      <JwtView calls={result.calls} />
    </div>
  );
}
