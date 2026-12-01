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
