import { APIRequestContext, expect, Locator, Page } from '@playwright/test';

/**
 * Logs in with the login API: the session cookie is shared by the page and its request context.
 * Faster than the login form and the same in all Grafana versions.
 */
export async function login(request: APIRequestContext): Promise<void> {
  const response = await request.post('/login', { data: { user: 'admin', password: 'admin123' } });
  expect(response.ok(), await response.text()).toBe(true);
}

/** Whether Grafana evaluates alerts with unified alerting (Grafana 8.5 and later) instead of legacy (panel) alerting */
export async function isUnifiedAlertingEnabled(request: APIRequestContext): Promise<boolean> {
  const settings = await (await request.get('/api/frontend/settings')).json();
  return settings.unifiedAlertingEnabled === true;
}

/** The panel of a dashboard with the title */
export function panel(page: Page, title: string): Locator {
  return page.locator(
    // Grafana 7 / Grafana 8 / Grafana 12 and later
    `[aria-label="Panel container title ${title}"], [aria-label="${title} panel"], ` +
      `section[data-testid="data-testid Panel header ${title}"]`
  );
}
