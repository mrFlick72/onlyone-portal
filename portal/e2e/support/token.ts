/** Decodes (without verifying) the payload of the shell's access token. */
export function decodeJwtPayload(token: string): Record<string, unknown> {
  const parts = token.split('.');
  if (parts.length !== 3) {
    throw new Error('ACCESS_TOKEN is not a JWT');
  }
  return JSON.parse(Buffer.from(parts[1], 'base64url').toString('utf8'));
}

/**
 * Every API stores data under the token's `user_name` claim, while the Purge targets E2E_USERNAME: if they differ,
 * the Purge would delete nothing the Scenario sees.
 */
export function assertTokenUserName(token: string, expectedUserName: string): void {
  const userName = decodeJwtPayload(token).user_name;
  if (userName !== expectedUserName) {
    throw new Error(
      `Token user_name "${userName}" does not match E2E_USERNAME "${expectedUserName}": the Purge would target the wrong user`,
    );
  }
}

/**
 * The only order in which the suite purges: first prove the signed-in token belongs to E2E_USERNAME, then purge.
 * A mistyped or foreign E2E_USERNAME therefore fails the Scenario before any data is deleted.
 */
export function purgeAfterIdentityCheck(token: string, expectedUserName: string, purge: () => void): void {
  assertTokenUserName(token, expectedUserName);
  purge();
}
