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

  /** The Tags this ApiClient created, so that later steps can map a Tag value to its server-minted Key. */
  private readonly createdTags = new Map<string, { key: string; value: string }>();

  /** Creates a Tag in the given Scope and returns its Key (server-minted, so none is chosen here). */
  async createTag(scope: 'expense' | 'revenue', value: string): Promise<string> {
    const response = await this.send('PUT', `${env.tagApiUrl}/api/tags`, { key: '', value, scope });
    const key = (await response.json()).key as string;
    expect(key, `tag-api minted no Key for the ${scope} Tag "${value}"`).toBeTruthy();
    this.createdTags.set(`${scope}:${value}`, { key, value });
    return key;
  }

  /** The Key of a Tag this ApiClient created in the given Scope; fails when the Scenario never created it. */
  tagKey(scope: 'expense' | 'revenue', value: string): string {
    const tag = this.createdTags.get(`${scope}:${value}`);
    expect(tag, `no ${scope} Tag "${value}" was created in this Scenario`).toBeDefined();
    return tag!.key;
  }

  /** The current day as budget-api expects a Budget date (DD/MM/YYYY, local time, like the shell's date pickers). */
  budgetToday(): string {
    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');
    return `${pad(now.getDate())}/${pad(now.getMonth() + 1)}/${now.getFullYear()}`;
  }

  /** budget-api's tag reference ({tagKey, tagValue}) for Tag Keys created by this ApiClient. */
  private budgetTags(tagKeys: string[]): { tagKey: string; tagValue: string }[] {
    const valueByKey = new Map([...this.createdTags.values()].map((tag) => [tag.key, tag.value]));
    return tagKeys.map((tagKey) => ({ tagKey, tagValue: valueByKey.get(tagKey) ?? '' }));
  }

  /** Creates a Budget Expense (dated today unless given) and returns its id; the POST itself answers no body. */
  async createExpense(expense: {
    date?: string;
    amount: string;
    note: string;
    tagKeys: string[];
  }): Promise<string> {
    const date = expense.date ?? this.budgetToday();
    await this.send('POST', `${env.budgetApiUrl}/api/budget/expense`, {
      id: '',
      date,
      amount: expense.amount,
      note: expense.note,
      tags: this.budgetTags(expense.tagKeys),
    });
    const [, month, year] = date.split('/');
    const response = await this.send('PUT', `${env.budgetApiUrl}/api/budget/expense`, {
      month: String(Number(month)),
      year,
      searchTagList: [],
    });
    const spent = (await response.json()) as {
      dailyBudgetExpenseRepresentationList: { budgetExpenseRepresentationList: { id: string; note: string }[] }[];
    };
    const created = spent.dailyBudgetExpenseRepresentationList
      .flatMap((day) => day.budgetExpenseRepresentationList)
      .find((candidate) => candidate.note === expense.note);
    expect(created, `the created expense noted "${expense.note}" was not found`).toBeDefined();
    return created!.id;
  }

  /** Deletes a Budget Expense by id. */
  async deleteExpense(id: string): Promise<void> {
    await this.send('DELETE', `${env.budgetApiUrl}/api/budget/expense/${id}`);
  }

  /** Creates a Revenue (dated today unless given) and returns its id; the POST itself answers no body. */
  async createRevenue(revenue: {
    date?: string;
    amount: string;
    note: string;
    tagKeys: string[];
  }): Promise<string> {
    const date = revenue.date ?? this.budgetToday();
    await this.send('POST', `${env.budgetApiUrl}/api/budget/revenue`, {
      id: '',
      date,
      amount: revenue.amount,
      note: revenue.note,
      tags: this.budgetTags(revenue.tagKeys),
    });
    const response = await this.send('GET', `${env.budgetApiUrl}/api/budget/revenue?q=year=${date.split('/')[2]}`);
    const list = (await response.json()) as { revenues: { id: string; note: string }[] };
    const created = list.revenues.find((candidate) => candidate.note === revenue.note);
    expect(created, `the created revenue noted "${revenue.note}" was not found`).toBeDefined();
    return created!.id;
  }
}
