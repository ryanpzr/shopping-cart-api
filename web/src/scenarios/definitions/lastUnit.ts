import type { Scenario } from '../types';
import { createProduct, register } from './helpers';

const BUYERS = 5;

export const lastUnit: Scenario = {
  id: 'last-unit',
  title: 'Race for the last unit',
  summary: 'Five buyers check out at the same time for a product with one unit left.',
  steps: [
    {
      id: 'setup',
      title: 'A product with 1 unit and 5 buyers with it in their carts',
      narrative:
        'Every buyer can add the item, because the stock is only reserved at checkout. All five carts now hold the same last unit.',
      rule: 'BR-CART-002',
      async run(ctx) {
        ctx.vars.seller = await register(ctx, 'seller');
        const p = await createProduct(ctx, ctx.vars.seller.token, { quantity: 1 });
        ctx.vars.productId = p.id;
        ctx.vars.buyers = [];
        for (let i = 1; i <= BUYERS; i++) {
          const buyer = await register(ctx, `racer${i}`);
          await ctx.http('GET', '/carts/me', { token: buyer.token });
          const add = await ctx.http('POST', '/carts/me/items', {
            token: buyer.token,
            body: { product_id: p.id, quantity: 1 },
          });
          ctx.expect(`racer ${i} added the item (200)`, add.status, 200);
          ctx.vars.buyers.push(buyer);
        }
      },
    },
    {
      id: 'race',
      title: 'All five check out at once',
      narrative:
        'The requests are sent in parallel. Checkout locks the product row (SELECT ... FOR UPDATE), so the database serializes them: exactly one wins and the others are told the stock is gone.',
      rule: 'BR-CART-005',
      async run(ctx) {
        const results = await Promise.all(
          ctx.vars.buyers.map((b: { token: string }) =>
            ctx.http('POST', '/carts/me/checkout', { token: b.token }),
          ),
        );
        const codes = results.map((r) => r.status);
        ctx.expect('exactly one 201', codes.filter((c) => c === 201).length, 1);
        ctx.expect('the other four get 409', codes.filter((c) => c === 409).length, BUYERS - 1);
      },
    },
    {
      id: 'stock',
      title: 'The stock is exactly zero, never negative',
      narrative: 'No overselling: one unit existed and one order was placed.',
      rule: 'BR-CART-005',
      async run(ctx) {
        const res = await ctx.http('GET', `/products/${ctx.vars.productId}`);
        ctx.expect('stock is 0', res.body?.quantity, 0);
      },
    },
  ],
};
