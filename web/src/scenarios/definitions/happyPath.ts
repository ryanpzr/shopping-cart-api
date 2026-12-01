import type { Scenario } from '../types';
import { createProduct, register } from './helpers';

export const happyPath: Scenario = {
  id: 'happy-path',
  title: 'Happy path: sell, add to cart, check out',
  summary:
    'A seller lists a product, a buyer finds it, fills the cart and checks out; stock drops.',
  steps: [
    {
      id: 'seller-product',
      title: 'A seller lists a product',
      narrative:
        'Any client can sell. The price is validated in cents (two decimals at most) and the discount is applied to get the sale price.',
      rule: 'BR-PROD-003',
      async run(ctx) {
        ctx.vars.seller = await register(ctx, 'seller');
        const p = await createProduct(ctx, ctx.vars.seller.token, {
          price: 25.5,
          quantity: 5,
          discount_percentage: 10,
        });
        ctx.vars.productId = p.id;
        ctx.vars.title = p.title;
        ctx.expect('the product has an id', typeof p.id, 'number');
      },
    },
    {
      id: 'buyer-search',
      title: 'A buyer finds it in the public catalog',
      narrative: 'Listing is public (no token) and supports search, filters and pagination.',
      rule: 'BR-PROD-001',
      async run(ctx) {
        ctx.vars.buyer = await register(ctx, 'buyer');
        const res = await ctx.http('GET', `/products?search=${encodeURIComponent(ctx.vars.title)}`);
        ctx.expect('200 OK', res.status, 200);
        ctx.expect(
          'the new product is listed',
          JSON.stringify(res.body).includes(ctx.vars.title),
          true,
        );
      },
    },
    {
      id: 'add-to-cart',
      title: 'Add 2 units to the cart',
      narrative:
        'The cart snapshots the sale price when the item is added: 25.50 with 10% off is 22.95 per unit.',
      rule: 'BR-CART-002',
      async run(ctx) {
        const add = await ctx.http('POST', '/carts/me/items', {
          token: ctx.vars.buyer.token,
          body: { product_id: ctx.vars.productId, quantity: 2 },
        });
        ctx.expect('item added (200)', add.status, 200);
        const cart = await ctx.http('GET', '/carts/me', { token: ctx.vars.buyer.token });
        ctx.expect('cart total is 2 x 22.95', cart.body?.total, 45.9);
      },
    },
    {
      id: 'checkout',
      title: 'Check out',
      narrative:
        'One transaction locks the cart and the products, re-validates every item, decrements the stock, creates a pending order and closes the cart.',
      rule: 'BR-CART-005',
      async run(ctx) {
        const res = await ctx.http('POST', '/carts/me/checkout', { token: ctx.vars.buyer.token });
        ctx.expect('order placed (201)', res.status, 201);
        ctx.vars.orderId = res.body?.id;
        ctx.expect('the order has an id', typeof res.body?.id, 'number');
      },
    },
    {
      id: 'stock-and-order',
      title: 'Stock dropped and the order is listed',
      narrative:
        'The stock went from 5 to 3 and the buyer sees the pending order in their history.',
      rule: 'BR-ORDER-001',
      async run(ctx) {
        const product = await ctx.http('GET', `/products/${ctx.vars.productId}`);
        ctx.expect('stock 5 -> 3', product.body?.quantity, 3);
        const orders = await ctx.http('GET', '/orders/me', { token: ctx.vars.buyer.token });
        ctx.expect('200 OK', orders.status, 200);
        const ids = (orders.body?.data ?? []).map((o: { id: number }) => o.id);
        ctx.expect('the order is in the history', ids.includes(ctx.vars.orderId), true);
      },
    },
  ],
};
