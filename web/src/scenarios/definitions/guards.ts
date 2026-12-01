import type { Scenario } from '../types';
import { createProduct, register } from './helpers';

export const guards: Scenario = {
  id: 'guards',
  title: 'Business guards',
  summary:
    'The API refuses what the rules forbid: own product, over stock, bad prices, wrong role.',
  steps: [
    {
      id: 'setup',
      title: 'Set up a seller, a product with 2 units, and a buyer',
      narrative:
        'Fresh accounts and a product with a small stock, so the next steps can break the rules.',
      async run(ctx) {
        ctx.vars.seller = await register(ctx, 'seller');
        ctx.vars.buyer = await register(ctx, 'buyer');
        const p = await createProduct(ctx, ctx.vars.seller.token, { quantity: 2 });
        ctx.vars.productId = p.id;
      },
    },
    {
      id: 'own-product',
      title: 'The seller tries to buy their own product',
      narrative: 'Self-purchase is forbidden, which would allow fake sales.',
      rule: 'BR-CART-002',
      async run(ctx) {
        const res = await ctx.http('POST', '/carts/me/items', {
          token: ctx.vars.seller.token,
          body: { product_id: ctx.vars.productId, quantity: 1 },
        });
        ctx.expect('403 Forbidden', res.status, 403);
      },
    },
    {
      id: 'over-stock',
      title: 'The buyer asks for more than the stock',
      narrative: 'The cart refuses a quantity above the available stock (2 units here).',
      rule: 'BR-CART-002',
      async run(ctx) {
        const res = await ctx.http('POST', '/carts/me/items', {
          token: ctx.vars.buyer.token,
          body: { product_id: ctx.vars.productId, quantity: 3 },
        });
        ctx.expect('409 Conflict', res.status, 409);
      },
    },
    {
      id: 'bad-price',
      title: 'Create products with invalid prices',
      narrative:
        'Prices are money.Money (integer cents): three decimals, zero and negative values are rejected with 400, never rounded silently.',
      rule: 'BR-PROD-003',
      async run(ctx) {
        const base = { title: `Bad ${ctx.fresh()}`, quantity: 1 };
        const t = ctx.vars.seller.token;
        const three = await ctx.http('POST', '/products', {
          token: t,
          body: { ...base, price: 10.999 },
        });
        ctx.expect('3 decimals: 400', three.status, 400);
        const zero = await ctx.http('POST', '/products', { token: t, body: { ...base, price: 0 } });
        ctx.expect('zero: 400', zero.status, 400);
        const negative = await ctx.http('POST', '/products', {
          token: t,
          body: { ...base, price: -5 },
        });
        ctx.expect('negative: 400', negative.status, 400);
      },
    },
    {
      id: 'admin-route',
      title: 'A client calls an admin route',
      narrative:
        'Authentication says who you are; the role says what you can do. No token is 401, a client token is 403.',
      rule: 'BR-ADMIN-001',
      async run(ctx) {
        const anon = await ctx.http('GET', '/admin/users');
        ctx.expect('no token: 401', anon.status, 401);
        const client = await ctx.http('GET', '/admin/users', { token: ctx.vars.buyer.token });
        ctx.expect('client token: 403', client.status, 403);
      },
    },
  ],
};
