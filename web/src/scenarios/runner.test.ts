import { describe, expect, it } from 'vitest';
import { createHttp } from './http';
import { newRunState, runScenario, runStep } from './runner';
import type { Scenario, Step } from './types';

function fakeFetch(
  handler: (req: { method: string; url: string; body?: string }) => [number, unknown],
) {
  return (async (url: string, init?: RequestInit) => {
    const [status, body] = handler({
      method: init?.method ?? 'GET',
      url,
      body: init?.body as string | undefined,
    });
    return new Response(body === null ? '' : JSON.stringify(body), { status });
  }) as unknown as typeof fetch;
}

describe('createHttp', () => {
  it('sends JSON and the bearer token, and parses the answer', async () => {
    let seen: { headers?: HeadersInit; body?: string } = {};
    const f = (async (_url: string, init?: RequestInit) => {
      seen = { headers: init?.headers, body: init?.body as string };
      return new Response('{"ok":true}', { status: 201 });
    }) as unknown as typeof fetch;
    const res = await createHttp('http://x/api/v1', f)('POST', '/things', {
      token: 'abc',
      body: { a: 1 },
    });
    expect(res.status).toBe(201);
    expect(res.body).toEqual({ ok: true });
    expect(seen.headers).toMatchObject({
      Authorization: 'Bearer abc',
      'Content-Type': 'application/json',
    });
    expect(seen.body).toBe('{"a":1}');
  });

  it('keeps a non-JSON body as text and an empty body as null', async () => {
    const html = createHttp(
      'http://x',
      (async () => new Response('<h1>502</h1>', { status: 502 })) as unknown as typeof fetch,
    );
    expect((await html('GET', '/')).body).toBe('<h1>502</h1>');
    const empty = createHttp(
      'http://x',
      (async () => new Response('', { status: 200 })) as unknown as typeof fetch,
    );
    expect((await empty('GET', '/')).body).toBeNull();
  });
});

describe('runStep', () => {
  const http = createHttp(
    'http://x',
    fakeFetch(() => [200, { n: 1 }]),
  );

  it('records the calls and passes when every check holds', async () => {
    const step: Step = {
      id: 's',
      title: 's',
      narrative: '',
      async run(ctx) {
        const res = await ctx.http('GET', '/a', { token: 't' });
        ctx.expect('status', res.status, 200);
      },
    };
    const r = await runStep(step, http, newRunState());
    expect(r.status).toBe('pass');
    expect(r.calls).toHaveLength(1);
    expect(r.calls[0]).toMatchObject({ n: 1, method: 'GET', path: '/a', token: 't', status: 200 });
  });

  it('fails when a check does not hold, and keeps all checks', async () => {
    const step: Step = {
      id: 's',
      title: 's',
      narrative: '',
      async run(ctx) {
        ctx.expect('first', 1, 2);
        ctx.expect('second', 1, 1);
      },
    };
    const r = await runStep(step, http, newRunState());
    expect(r.status).toBe('fail');
    expect(r.checks.map((c) => c.ok)).toEqual([false, true]);
  });

  it('reports a thrown error as an error result', async () => {
    const step: Step = {
      id: 's',
      title: 's',
      narrative: '',
      async run() {
        throw new Error('boom');
      },
    };
    const r = await runStep(step, http, newRunState());
    expect(r).toMatchObject({ status: 'error', error: 'boom' });
  });
});

describe('runScenario', () => {
  it('shares vars between steps and stops at the first step that does not pass', async () => {
    const http = createHttp(
      'http://x',
      fakeFetch(() => [200, {}]),
    );
    const scenario: Scenario = {
      id: 'sc',
      title: 'sc',
      summary: '',
      steps: [
        { id: 'a', title: 'a', narrative: '', run: async (ctx) => void (ctx.vars.x = 7) },
        {
          id: 'b',
          title: 'b',
          narrative: '',
          run: async (ctx) => ctx.expect('x carried', ctx.vars.x, 8),
        },
        { id: 'c', title: 'c', narrative: '', run: async (ctx) => ctx.expect('never', 1, 1) },
      ],
    };
    const order: string[] = [];
    const results = await runScenario(scenario, http, newRunState(), (id) => order.push(id));
    expect(order).toEqual(['a', 'b']);
    expect(results.a.status).toBe('pass');
    expect(results.b.status).toBe('fail');
    expect(results.c).toBeUndefined();
  });

  it('gives a new value on every fresh() call, so a step can be re-run', async () => {
    const emails = new Set<string>();
    const http = createHttp('http://x', (async (_url: string, init?: RequestInit) => {
      const email = JSON.parse(init?.body as string).email as string;
      const taken = emails.has(email);
      emails.add(email);
      return new Response('{}', { status: taken ? 409 : 201 });
    }) as unknown as typeof fetch);
    const step: Step = {
      id: 'register',
      title: 'register',
      narrative: '',
      async run(ctx) {
        const res = await ctx.http('POST', '/auth/register', {
          body: { email: `a-${ctx.fresh()}@demo.test` },
        });
        ctx.expect('created', res.status, 201);
      },
    };
    const state = newRunState();
    expect((await runStep(step, http, state)).status).toBe('pass');
    expect((await runStep(step, http, state)).status).toBe('pass');
  });

  it('gives each run its own uid', () => {
    expect(newRunState().uid).not.toBe(newRunState().uid);
  });
});
