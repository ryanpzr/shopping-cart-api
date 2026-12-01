import { decodeJwt } from '../scenarios/jwt';
import type { CallRecord } from '../scenarios/types';

function tokenOf(call: CallRecord): string | undefined {
  const body = call.responseBody as { token?: unknown } | null;
  if (body && typeof body === 'object' && typeof body.token === 'string') return body.token;
  return call.token;
}

/** The decoded payload of the first JWT seen in the calls (issued by the API or sent by us). */
export function JwtView({ calls }: { calls: CallRecord[] }) {
  const token = calls.map(tokenOf).find((t): t is string => !!t);
  const payload = token ? decodeJwt(token) : null;
  if (!payload) return null;

  const exp = typeof payload.exp === 'number' ? new Date(payload.exp * 1000).toISOString() : null;
  return (
    <section className="mt-4">
      <h3 className="mb-1 text-xs font-semibold uppercase tracking-wide text-slate-500">
        JWT payload (decoded)
      </h3>
      <pre className="overflow-auto rounded bg-slate-100 p-3 text-xs dark:bg-slate-900">
        {JSON.stringify(payload, null, 2)}
      </pre>
      {exp && <p className="mt-1 text-xs text-slate-500">expires {exp}</p>}
    </section>
  );
}
