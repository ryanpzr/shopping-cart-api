import type { components } from '../../api/schema';
import type { Ctx } from '../types';

// Response shapes come from the generated OpenAPI types, so a contract change breaks tsc.
type AuthResponse = components['schemas']['AuthResponse'];

export const PASSWORD = 'Demo-pass-1!';

export interface Account {
  id: number;
  email: string;
  token: string;
}

/** Registers a fresh client. Emails carry the run id so scenarios can be repeated freely. */
export async function register(ctx: Ctx, label: string): Promise<Account> {
  const email = `${label}-${ctx.fresh()}@demo.test`;
  const res = await ctx.http('POST', '/auth/register', {
    body: { name: `Demo ${label}`, email, password: PASSWORD },
  });
  ctx.expect(`${label} registered (201)`, res.status, 201);
  const body = res.body as AuthResponse | null;
  return { id: body?.user?.id as number, email, token: body?.token as string };
}

export interface NewProduct {
  title?: string;
  price?: number;
  quantity?: number;
  discount_percentage?: number;
}

export async function createProduct(ctx: Ctx, token: string, p: NewProduct = {}) {
  const title = p.title ?? `Demo lamp ${ctx.fresh()}`;
  const res = await ctx.http('POST', '/products', {
    token,
    body: {
      title,
      description: 'Created by the guided demo',
      price: p.price ?? 25.5,
      quantity: p.quantity ?? 5,
      discount_percentage: p.discount_percentage ?? 0,
    },
  });
  ctx.expect('product created (201)', res.status, 201);
  return { id: res.body?.id as number, title, res };
}

export const DEMO_ADMIN = { email: 'demo-admin@example.com', password: 'Demo-admin-pass1!' };

/** Logs in as the demo admin, which the compose demo-seed job creates. */
export async function loginAdmin(ctx: Ctx): Promise<string> {
  const res = await ctx.http('POST', '/auth/login', { body: DEMO_ADMIN });
  ctx.expect('demo admin logged in (docker compose up runs demo-seed)', res.status, 200);
  ctx.expect('the user is an admin', res.body?.user?.role, 'admin');
  return res.body?.token as string;
}

/** Puts units of a product in the buyer cart (expects 200). */
export async function addToCart(ctx: Ctx, token: string, productId: number, quantity = 1) {
  // The active cart is created on first read, so open it before adding items.
  await ctx.http('GET', '/carts/me', { token });
  const add = await ctx.http('POST', '/carts/me/items', {
    token,
    body: { product_id: productId, quantity },
  });
  ctx.expect('item added (200)', add.status, 200);
  return add;
}

/** Checks out the buyer active cart (expects 201). Returns the order id. */
export async function checkout(ctx: Ctx, token: string) {
  const res = await ctx.http('POST', '/carts/me/checkout', { token });
  ctx.expect('order placed (201)', res.status, 201);
  return res.body?.id as number;
}

/** Adds the units to the cart and checks out. Returns the order id. */
export async function buy(ctx: Ctx, token: string, productId: number, quantity = 1) {
  await addToCart(ctx, token, productId, quantity);
  return checkout(ctx, token);
}

/** Polls until check returns a truthy value or the time is up. Returns the last value. */
export async function waitFor<T>(
  check: () => Promise<T>,
  done: (value: T) => boolean,
  { timeoutMs = 60_000, intervalMs = 1_500 } = {},
): Promise<{ value: T; ms: number }> {
  const started = Date.now();
  let value = await check();
  while (!done(value) && Date.now() - started < timeoutMs) {
    await new Promise((resolve) => setTimeout(resolve, intervalMs));
    value = await check();
  }
  return { value, ms: Date.now() - started };
}
