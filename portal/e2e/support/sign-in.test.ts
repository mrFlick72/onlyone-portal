import { expect, test } from '@playwright/test';
import { isSignedInLocation } from './sign-in';

const shell = 'https://qa.onlyone-portal.com';

test('is signed in on the shell origin, off /callback', () => {
  expect(isSignedInLocation(`${shell}/`, shell)).toBe(true);
  expect(isSignedInLocation(`${shell}/plan/index`, shell)).toBe(true);
});

test('is not signed in while still on /callback', () => {
  expect(isSignedInLocation(`${shell}/callback?code=abc`, shell)).toBe(false);
});

test('is not signed in on the identity provider or a blank page', () => {
  expect(isSignedInLocation('https://api.vauthenticator.com/login', shell)).toBe(false);
  expect(isSignedInLocation('about:blank', shell)).toBe(false);
});
