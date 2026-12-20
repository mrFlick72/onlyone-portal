import { expect, test } from '@playwright/test';
import { assertTokenUserName, decodeJwtPayload } from './token';

function jwt(payload: object): string {
  const encode = (value: object) => Buffer.from(JSON.stringify(value)).toString('base64url');
  return `${encode({ alg: 'none', typ: 'JWT' })}.${encode(payload)}.signature`;
}

test('decodes the payload of a JWT', () => {
  expect(decodeJwtPayload(jwt({ user_name: 'alice', scope: 'openid' }))).toEqual({
    user_name: 'alice',
    scope: 'openid',
  });
});

test('rejects a value that is not a JWT', () => {
  expect(() => decodeJwtPayload('not-a-jwt')).toThrow('ACCESS_TOKEN is not a JWT');
});

test('accepts a token whose user_name equals the E2E Account', () => {
  expect(() => assertTokenUserName(jwt({ user_name: 'alice' }), 'alice')).not.toThrow();
});

test('rejects a token whose user_name differs from the E2E Account', () => {
  expect(() => assertTokenUserName(jwt({ user_name: 'Alice' }), 'alice')).toThrow(
    'Token user_name "Alice" does not match E2E_USERNAME "alice": the Purge would target the wrong user',
  );
});

test('rejects a token without a user_name claim', () => {
  expect(() => assertTokenUserName(jwt({ sub: 'alice' }), 'alice')).toThrow(
    'Token user_name "undefined" does not match E2E_USERNAME "alice": the Purge would target the wrong user',
  );
});
