import type { components } from '../../api/schema';
import type { Scenario } from '../types';
import { PASSWORD, createProduct, loginAdmin, register, waitFor } from './helpers';

// Shapes from the generated OpenAPI types, so a contract change breaks tsc.
type Entry = components['schemas']['ActivityLogEntry'];
type Log = components['schemas']['ActivityLogResponse'];

const ARRIVAL_TIMEOUT_MS = 60_000;

export const activityLog: Scenario = {
  id: 'activity-log',
  title: 'Activity log (outbox, Debezium, Kafka, MongoDB)',
  summary:
    'Actions are recorded asynchronously through a transactional outbox and CDC, and read back by an admin.',
  requires: 'activity-log',
  steps: [
    {
      id: 'actions',
      title: 'A user logs in and lists a product',
      narrative:
        'Each action writes an event to the outbox table in the same database transaction as the action itself, so an event exists if and only if the action committed.',
      rule: 'BR-ADMIN-006',
      async run(ctx) {
        ctx.vars.actor = await register(ctx, 'actor');
        ctx.vars.admin = await loginAdmin(ctx);
        const login = await ctx.http('POST', '/auth/login', {
          body: { email: ctx.vars.actor.email, password: PASSWORD },
        });
        ctx.expect('login: 200', login.status, 200);
        const p = await createProduct(ctx, ctx.vars.actor.token);
        ctx.vars.productId = p.id;
      },
    },
    {
      id: 'eventually',
      title: 'The admin reads the history, which arrives eventually',
      narrative:
        'Debezium streams the outbox rows from the Postgres WAL to Kafka, a Go consumer writes them to MongoDB, and the API reads them from there. The request is repeated until both events show up; the time it took is in the checks.',
      rule: 'BR-ADMIN-006',
      async run(ctx) {
        const read = () =>
          ctx.http('GET', `/admin/users/${ctx.vars.actor.id}/activity?limit=100`, {
            token: ctx.vars.admin,
          });
        const { value: res, ms } = await waitFor(
          read,
          (r) => r.status !== 200 || ((r.body as Log).total ?? 0) >= 2,
          { timeoutMs: ARRIVAL_TIMEOUT_MS },
        );
        ctx.expect(
          'the activity log answers 200 (start it with: docker compose --profile activity-log up)',
          res.status,
          200,
        );
        ctx.expect('both events arrived', res.body?.total, 2);
        const types = ((res.body?.data ?? []) as Entry[]).map((e) => e.event_type).sort();
        ctx.expect('login and product_created', types.join(','), 'login,product_created');
        ctx.expect(
          `arrived in ${(ms / 1000).toFixed(1)} s (under ${ARRIVAL_TIMEOUT_MS / 1000} s)`,
          ms < ARRIVAL_TIMEOUT_MS,
          true,
        );
      },
    },
    {
      id: 'filter',
      title: 'Filter by event type',
      narrative:
        'The history can be filtered, and each entry carries the metadata of the action (here, the id of the product).',
      rule: 'BR-ADMIN-006',
      async run(ctx) {
        const res = await ctx.http(
          'GET',
          `/admin/users/${ctx.vars.actor.id}/activity?event_type=product_created`,
          { token: ctx.vars.admin },
        );
        ctx.expect('200 OK', res.status, 200);
        ctx.expect('one product_created event', res.body?.total, 1);
        ctx.expect(
          'it points at the product',
          (res.body?.data as Entry[] | undefined)?.[0]?.metadata?.product_id,
          ctx.vars.productId,
        );
        const bad = await ctx.http(
          'GET',
          `/admin/users/${ctx.vars.actor.id}/activity?event_type=nope`,
          { token: ctx.vars.admin },
        );
        ctx.expect('unknown event type: 400', bad.status, 400);
      },
    },
    {
      id: 'isolation',
      title: 'Each user only has their own events',
      narrative:
        'The log is keyed by the actor. Another user logs in and gets exactly one event of their own, while the first user still has exactly two; and a client cannot read any history.',
      rule: 'BR-ADMIN-006',
      async run(ctx) {
        const other = await register(ctx, 'bystander');
        const login = await ctx.http('POST', '/auth/login', {
          body: { email: other.email, password: PASSWORD },
        });
        ctx.expect('bystander login: 200', login.status, 200);
        const readOther = () =>
          ctx.http('GET', `/admin/users/${other.id}/activity`, { token: ctx.vars.admin });
        const { value: res } = await waitFor(
          readOther,
          (r) => r.status !== 200 || ((r.body as Log).total ?? 0) >= 1,
          { timeoutMs: ARRIVAL_TIMEOUT_MS },
        );
        ctx.expect('200 OK', res.status, 200);
        ctx.expect('the bystander has exactly one event', (res.body as Log).total, 1);
        const actor = await ctx.http('GET', `/admin/users/${ctx.vars.actor.id}/activity`, {
          token: ctx.vars.admin,
        });
        ctx.expect('the first user still has exactly two', (actor.body as Log).total, 2);
        const client = await ctx.http('GET', `/admin/users/${ctx.vars.actor.id}/activity`, {
          token: ctx.vars.actor.token,
        });
        ctx.expect('a client is refused: 403', client.status, 403);
      },
    },
  ],
};
