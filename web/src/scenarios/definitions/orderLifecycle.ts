import type { Scenario } from '../types';
import { buy, createProduct, loginAdmin, register } from './helpers';

export const orderLifecycle: Scenario = {
  id: 'order-lifecycle',
  title: 'Order lifecycle',
  summary: 'Cancelling returns the stock; the admin moves an order forward, never backwards.',
  steps: [
    {
      id: 'setup',
      title: 'Buy 2 of 5 units',
      narrative: 'Checkout creates a pending order and takes the units from the stock (5 -> 3).',
      rule: 'BR-CART-005',
      async run(ctx) {
        ctx.vars.seller = await register(ctx, 'seller');
        ctx.vars.buyer = await register(ctx, 'buyer');
        ctx.vars.admin = await loginAdmin(ctx);
        const p = await createProduct(ctx, ctx.vars.seller.token, { quantity: 5 });
        ctx.vars.productId = p.id;
        ctx.vars.orderId = await buy(ctx, ctx.vars.buyer.token, p.id, 2);
        const res = await ctx.http('GET', `/products/${p.id}`);
        ctx.expect('stock 5 -> 3', res.body?.quantity, 3);
      },
    },
    {
      id: 'cancel',
      title: 'The buyer cancels the pending order',
      narrative:
        'Cancelling a pending order returns its units to the stock in the same transaction.',
      rule: 'BR-ORDER-003',
      async run(ctx) {
        const res = await ctx.http('PATCH', `/orders/${ctx.vars.orderId}/cancel`, {
          token: ctx.vars.buyer.token,
        });
        ctx.expect('200 OK', res.status, 200);
        ctx.expect('status is cancelled', res.body?.status, 'cancelled');
        const product = await ctx.http('GET', `/products/${ctx.vars.productId}`);
        ctx.expect('stock is back to 5', product.body?.quantity, 5);
      },
    },
    {
      id: 'cancel-again',
      title: 'Cancel it again',
      narrative: 'A cancelled order is final: cancelling twice would return the stock twice.',
      rule: 'BR-ORDER-003',
      async run(ctx) {
        const res = await ctx.http('PATCH', `/orders/${ctx.vars.orderId}/cancel`, {
          token: ctx.vars.buyer.token,
        });
        ctx.expect('409 Conflict', res.status, 409);
        const product = await ctx.http('GET', `/products/${ctx.vars.productId}`);
        ctx.expect('stock is still 5', product.body?.quantity, 5);
      },
    },
    {
      id: 'status-flow',
      title: 'The admin moves a new order through the statuses',
      narrative:
        'Statuses only go forward one step at a time (pending, paid, shipped, delivered): skipping a step, going back or repeating the same status is a 409.',
      rule: 'BR-ADMIN-ORDER-001',
      async run(ctx) {
        const orderId = await buy(ctx, ctx.vars.buyer.token, ctx.vars.productId, 1);
        ctx.vars.paidOrderId = orderId;
        const set = (status: string) =>
          ctx.http('PATCH', `/admin/orders/${orderId}/status`, {
            token: ctx.vars.admin,
            body: { status },
          });
        ctx.expect('pending -> shipped (skips a step): 409', (await set('shipped')).status, 409);
        const paid = await set('paid');
        ctx.expect('pending -> paid: 200', paid.status, 200);
        ctx.expect('status is paid', paid.body?.status, 'paid');
        ctx.expect('paid -> pending (backwards): 409', (await set('pending')).status, 409);
        ctx.expect('paid -> paid (same status): 409', (await set('paid')).status, 409);
      },
    },
    {
      id: 'cancel-paid',
      title: 'The buyer tries to cancel a paid order',
      narrative: 'Only pending orders can be cancelled by the buyer.',
      rule: 'BR-ORDER-003',
      async run(ctx) {
        const res = await ctx.http('PATCH', `/orders/${ctx.vars.paidOrderId}/cancel`, {
          token: ctx.vars.buyer.token,
        });
        ctx.expect('409 Conflict', res.status, 409);
      },
    },
  ],
};
