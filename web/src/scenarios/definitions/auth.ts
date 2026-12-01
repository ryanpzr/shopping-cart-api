import type { Scenario } from '../types';
import { PASSWORD } from './helpers';

export const auth: Scenario = {
  id: 'auth',
  title: 'Auth and JWT',
  summary: 'Register, log in, reject bad credentials and duplicate emails, read the own profile.',
  steps: [
    {
      id: 'register',
      title: 'Register a client',
      narrative:
        'A new account is created with the default role (client) and a JWT comes back right away. The password is stored as a bcrypt hash and never returned.',
      rule: 'BR-AUTH-001',
      async run(ctx) {
        const email = `auth-${ctx.fresh()}@demo.test`;
        const res = await ctx.http('POST', '/auth/register', {
          body: { name: 'Demo Auth', email, password: PASSWORD },
        });
        ctx.expect('201 Created', res.status, 201);
        ctx.expect('default role is client', res.body?.user?.role, 'client');
        ctx.expect('a token is returned', typeof res.body?.token, 'string');
        ctx.expect(
          'the password hash is not exposed',
          'password_hash' in (res.body?.user ?? {}),
          false,
        );
        ctx.vars.email = email;
      },
    },
    {
      id: 'duplicate',
      title: 'Register the same email again',
      narrative:
        'Uniqueness is enforced by the database UNIQUE constraint, so two concurrent registrations cannot both succeed. The API answers 409.',
      rule: 'BR-AUTH-001',
      async run(ctx) {
        const res = await ctx.http('POST', '/auth/register', {
          body: { name: 'Someone else', email: ctx.vars.email, password: PASSWORD },
        });
        ctx.expect('409 Conflict', res.status, 409);
      },
    },
    {
      id: 'login',
      title: 'Log in',
      narrative:
        'Valid credentials return a JWT whose payload carries user_id, role, email and the expiry (see the decoded token on the right).',
      rule: 'BR-AUTH-002',
      async run(ctx) {
        const res = await ctx.http('POST', '/auth/login', {
          body: { email: ctx.vars.email, password: PASSWORD },
        });
        ctx.expect('200 OK', res.status, 200);
        ctx.expect('a token is returned', typeof res.body?.token, 'string');
        ctx.vars.token = res.body?.token;
      },
    },
    {
      id: 'wrong-password',
      title: 'Log in with a wrong password',
      narrative:
        'The answer is the same 401 whether the email or the password is wrong, so the endpoint does not reveal which emails exist.',
      rule: 'BR-AUTH-002',
      async run(ctx) {
        const wrong = await ctx.http('POST', '/auth/login', {
          body: { email: ctx.vars.email, password: 'not-the-password' },
        });
        ctx.expect('wrong password: 401', wrong.status, 401);
        const unknown = await ctx.http('POST', '/auth/login', {
          body: { email: `nobody-${ctx.fresh()}@demo.test`, password: PASSWORD },
        });
        ctx.expect('unknown email: 401', unknown.status, 401);
        ctx.expect('the error has a message', typeof wrong.body?.error, 'string');
        ctx.expect('same error message', unknown.body?.error, wrong.body?.error);
      },
    },
    {
      id: 'me',
      title: 'Read the own profile',
      narrative:
        'Protected routes need the Bearer token. Without it the middleware answers 401; with it, the profile of the token owner comes back.',
      rule: 'BR-USER-001',
      async run(ctx) {
        const anon = await ctx.http('GET', '/users/me');
        ctx.expect('no token: 401', anon.status, 401);
        const me = await ctx.http('GET', '/users/me', { token: ctx.vars.token });
        ctx.expect('with token: 200', me.status, 200);
        ctx.expect('it is the logged user', me.body?.email, ctx.vars.email);
      },
    },
  ],
};
