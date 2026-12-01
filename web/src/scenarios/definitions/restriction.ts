import type { Ctx, Res, Scenario } from '../types';
import { PASSWORD, addToCart, checkout, createProduct, loginAdmin, register } from './helpers';

interface Config {
  id: string;
  title: string;
  summary: string;
  /** What the admin does to the seller. */
  applyTitle: string;
  applyNarrative: string;
  rule: string;
  apply: (ctx: Ctx) => Promise<Res>;
  expectedStatus: string;
  /** How the restriction is lifted. */
  liftTitle: string;
  liftNarrative: string;
}

/**
 * A banned user and a user in timeout are handled the same way by the API: they lose access
 * at once (even with a token issued before) and their products become unavailable until the
 * restriction ends. The two scenarios only differ in how the admin applies it.
 */
function restrictionScenario(c: Config): Scenario {
  const productUrl = (ctx: Ctx) => `/products/${ctx.vars.productId}`;
  return {
    id: c.id,
    title: c.title,
    summary: c.summary,
    steps: [
      {
        id: 'setup',
        title: 'A seller with a product, and a buyer with it in the cart',
        narrative:
          'Everything is normal: the seller has access and the product is public. The buyer has the product in the cart but has not checked out yet.',
        rule: 'BR-PROD-002',
        async run(ctx) {
          ctx.vars.seller = await register(ctx, 'seller');
          ctx.vars.buyer = await register(ctx, 'buyer');
          ctx.vars.admin = await loginAdmin(ctx);
          const p = await createProduct(ctx, ctx.vars.seller.token, { quantity: 5 });
          ctx.vars.productId = p.id;
          ctx.vars.productTitle = p.title;
          await addToCart(ctx, ctx.vars.buyer.token, p.id);
          const read = await ctx.http('GET', productUrl(ctx));
          ctx.expect('the product is public (200)', read.status, 200);
          ctx.expect('it is in the listing', await listed(ctx), true);
        },
      },
      {
        id: 'apply',
        title: c.applyTitle,
        narrative: c.applyNarrative,
        rule: c.rule,
        async run(ctx) {
          const res = await c.apply(ctx);
          ctx.expect('200 OK', res.status, 200);
          ctx.expect(`status is ${c.expectedStatus}`, res.body?.status, c.expectedStatus);
        },
      },
      {
        id: 'access-lost',
        title: 'The seller loses access, even with the old token',
        narrative:
          'The auth middleware checks the user on every request, so a token issued before the restriction stops working immediately. Logging in again is refused too.',
        rule: 'BR-AUTH-003',
        async run(ctx) {
          const me = await ctx.http('GET', '/users/me', { token: ctx.vars.seller.token });
          ctx.expect('the old token is refused: 403', me.status, 403);
          const login = await ctx.http('POST', '/auth/login', {
            body: { email: ctx.vars.seller.email, password: PASSWORD },
          });
          ctx.expect('a new login is refused: 403', login.status, 403);
        },
      },
      {
        id: 'products-gone',
        title: 'Their products become unavailable',
        narrative:
          'Availability is derived from the seller status, so no data changes: the product disappears from reads and carts, and a buyer who already had it in the cart cannot check out.',
        rule: 'BR-PROD-002',
        async run(ctx) {
          const read = await ctx.http('GET', productUrl(ctx));
          ctx.expect('product read: 404', read.status, 404);
          ctx.expect('not in the listing anymore', await listed(ctx), false);
          const other = await register(ctx, 'newcomer');
          const add = await ctx.http('POST', '/carts/me/items', {
            token: other.token,
            body: { product_id: ctx.vars.productId, quantity: 1 },
          });
          ctx.expect('nobody can add it to a cart: 404', add.status, 404);
          const out = await ctx.http('POST', '/carts/me/checkout', {
            token: ctx.vars.buyer.token,
          });
          ctx.expect('the buyer who had it in the cart cannot check out: 409', out.status, 409);
        },
      },
      {
        id: 'lift',
        title: c.liftTitle,
        narrative: c.liftNarrative,
        rule: 'BR-ADMIN-005',
        async run(ctx) {
          const lift = await ctx.http('PATCH', `/admin/users/${ctx.vars.seller.id}/unban`, {
            token: ctx.vars.admin,
          });
          ctx.expect('200 OK', lift.status, 200);
          ctx.expect('status is active', lift.body?.status, 'active');
          const me = await ctx.http('GET', '/users/me', { token: ctx.vars.seller.token });
          ctx.expect('the old token works again: 200', me.status, 200);
          const read = await ctx.http('GET', productUrl(ctx));
          ctx.expect('the product is back: 200', read.status, 200);
          await checkout(ctx, ctx.vars.buyer.token);
          const stock = await ctx.http('GET', productUrl(ctx));
          ctx.expect('the sale went through: stock 5 -> 4', stock.body?.quantity, 4);
        },
      },
    ],
  };
}

/** Is the scenario product in the public listing? Searches by its unique title. */
async function listed(ctx: Ctx) {
  const res = await ctx.http(
    'GET',
    `/products?search=${encodeURIComponent(ctx.vars.productTitle)}`,
  );
  ctx.expect('listing answers 200', res.status, 200);
  return (res.body?.data ?? []).some((p: { id: number }) => p.id === ctx.vars.productId);
}

export const bannedSeller = restrictionScenario({
  id: 'banned-seller',
  title: 'Banned seller',
  summary: 'An admin bans a seller: access and products vanish, and return on unban.',
  applyTitle: 'The admin bans the seller',
  applyNarrative: 'Only admins can ban. The status becomes banned until an admin lifts it.',
  rule: 'BR-ADMIN-003',
  apply: (ctx) =>
    ctx.http('PATCH', `/admin/users/${ctx.vars.seller.id}/ban`, { token: ctx.vars.admin }),
  expectedStatus: 'banned',
  liftTitle: 'The admin lifts the ban',
  liftNarrative:
    'Unban restores access and the products without a new login and without touching the products: the old token works again and the buyer can finally check out.',
});

export const timeoutSeller = restrictionScenario({
  id: 'timeout-seller',
  title: 'Seller in timeout',
  summary: 'A timeout works like a ban that ends by itself after the given hours.',
  applyTitle: 'The admin puts the seller in timeout for 1 hour',
  applyNarrative:
    'A timeout stores timeout_until. Access is blocked while it is in the future, and comes back by itself afterwards.',
  rule: 'BR-ADMIN-004',
  apply: (ctx) =>
    ctx.http('PATCH', `/admin/users/${ctx.vars.seller.id}/timeout`, {
      token: ctx.vars.admin,
      body: { duration_hours: 1 },
    }),
  expectedStatus: 'timeout',
  liftTitle: 'The admin removes the timeout early',
  liftNarrative:
    'The same unban endpoint also clears timeout_until, so the restriction ends before the hour is up: the old token works again, the products come back and the buyer can check out.',
});
