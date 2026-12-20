import { expect, type APIRequestContext, type APIResponse } from '@playwright/test';
import { env } from './env';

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

  /** The current day as the Plan API expects it (YYYY-MM-DD, local time, like the shell's date pickers). */
  private today(): string {
    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
  }

  /** Creates a Plan and returns its id. */
  async createPlan(title: string, date: string = this.today()): Promise<string> {
    const response = await this.send('POST', `${env.planApiUrl}/api/plan`, { title, date });
    return (await response.json()).id as string;
  }

  /** Adds a Todo (its content is `title`, dated today) to a Plan. */
  async addTodo(planId: string, title: string): Promise<void> {
    await this.send('PUT', `${env.planApiUrl}/api/plan/${planId}/todo`, { content: title, date: this.today() });
  }

  /** The id of the E2E Account's Plan with this title. */
  async planIdByTitle(title: string): Promise<string> {
    const response = await this.send('GET', `${env.planApiUrl}/api/plan`);
    const plans = (await response.json()) as { id: string; title: string }[];
    const plan = plans.find((candidate) => candidate.title === title);
    expect(plan, `no Plan titled "${title}" among ${plans.map((p) => p.title).join(', ')}`).toBeDefined();
    return plan!.id;
  }

  /** Creates a Tag in the given Scope (Key is server-minted, so none is chosen here). */
  async createTag(scope: 'expense' | 'revenue', value: string): Promise<void> {
    await this.send('PUT', `${env.tagApiUrl}/api/tags`, { key: '', value, scope });
  }
}
