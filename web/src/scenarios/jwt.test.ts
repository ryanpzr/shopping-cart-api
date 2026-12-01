import { describe, expect, it } from 'vitest';
import { decodeJwt } from './jwt';

function b64url(value: unknown) {
  return Buffer.from(JSON.stringify(value)).toString('base64url');
}

describe('decodeJwt', () => {
  it('decodes the payload and tolerates garbage', () => {
    expect(decodeJwt(`h.${b64url({ user_id: 3, role: 'client' })}.s`)).toEqual({
      user_id: 3,
      role: 'client',
    });
    expect(decodeJwt('not-a-jwt')).toBeNull();
    expect(decodeJwt('a.%%%.c')).toBeNull();
  });

  it('handles base64url characters and UTF-8', () => {
    const payload = { name: 'José ??>>', email: 'á~~~?@x.test' };
    const part = b64url(payload);
    expect(part).toMatch(/[-_]/);
    expect(decodeJwt(`h.${part}.s`)).toEqual(payload);
  });
});
