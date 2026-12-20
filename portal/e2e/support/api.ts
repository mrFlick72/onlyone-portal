import { expect, type APIRequestContext, type APIResponse } from '@playwright/test';

type Method = 'GET' | 'POST' | 'PUT' | 'DELETE';

/**
 * Arranges the data a Scenario needs up front by calling the backend APIs as the E2E Account.
 * Add one method per backend call a Section needs; each goes through `send`, which authenticates and asserts a 2xx.
 */
export class ApiClient {
  constructor(
    private readonly request: APIRequestContext,
    private readonly token: string,
  ) {}

  protected async send(method: Method, url: string, data?: unknown): Promise<APIResponse> {
    const response = await this.request.fetch(url, {
      method,
      data,
      headers: { Authorization: `Bearer ${this.token}` },
    });
    expect(response.ok(), `${method} ${url} answered ${response.status()}: ${await response.text()}`).toBe(true);
    return response;
  }
}
