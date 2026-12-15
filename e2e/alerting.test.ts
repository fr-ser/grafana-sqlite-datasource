import { APIRequestContext, expect, test } from '@playwright/test';
import { isUnifiedAlertingEnabled, login } from './helpers';

// The alerts of the "Alert Test" dashboard (grafana_config/dashboards/alert.json): the queries filter with
// $__from and $__to, which the backend replaces (alerts are evaluated without the frontend).
const alerts = [
  {
    name: 'without data in the time range',
    panelId: 2,
    query: `WITH base(time, value) AS (VALUES (11111, 2), (33333, 4))
      SELECT * FROM base WHERE time > $__from / 1000 AND time <= $__to / 1000`,
    legacyState: 'no_data',
    legacyConditionEvals: 'false = false',
    // the value of the condition: null without data
    condition: null,
  },
  {
    name: 'with data in the time range',
    panelId: 3,
    query: `WITH base(time, value) AS (VALUES (11111, 2), (cast(strftime('%s', 'now', '-5 minutes') as integer), 4))
      SELECT * FROM base WHERE time > $__from / 1000 AND time <= $__to / 1000`,
    legacyState: 'pending',
    legacyConditionEvals: 'true = true',
    // the value of the condition: 1 if the alert fires
    condition: 1,
  },
];

/**
 * Evaluates an alert rule with the query (the last value above 1) as the rule editor of unified alerting does
 * and returns the value of the condition
 */
async function evaluateAlertRule(request: APIRequestContext, queryText: string) {
  const datasource = await (await request.get('/api/datasources/name/sqlite')).json();
  const query = { queryText, rawQueryText: queryText, queryType: 'time series', timeColumns: ['time'] };
  const response = await request.post('/api/v1/eval', {
    data: {
      data: [
        { refId: 'A', datasourceUid: datasource.uid, relativeTimeRange: { from: 48 * 3600, to: 0 }, model: query },
        { refId: 'B', datasourceUid: '__expr__', model: { type: 'reduce', expression: 'A', reducer: 'last' } },
        { refId: 'C', datasourceUid: '__expr__', model: { type: 'math', expression: '$B > 1' } },
      ],
      condition: 'C',
    },
  });
  expect(response.ok(), await response.text()).toBe(true);
  const { results } = await response.json();
  expect(results.A.error).toBeUndefined();
  return results.C.frames[0].data.values[0][0];
}

test.describe('legacy alerting', () => {
  test.beforeEach(async ({ page }) => {
    await login(page.request);
    test.skip(await isUnifiedAlertingEnabled(page.request), 'legacy alerting is disabled');
  });

  for (const alert of alerts) {
    test(`tests the alert rule ${alert.name}`, async ({ page }) => {
      await page.goto(`/d/y7EuI6m7z/alert-test?tab=alert&editPanel=${alert.panelId}`);
      await page.getByRole('button', { name: 'Test rule' }).click();

      const result = page.locator('.json-formatter-row').first();
      await expect(result).toContainText(`state:"${alert.legacyState}"`);
      await expect(result).toContainText(`conditionEvals:"${alert.legacyConditionEvals}"`);
    });
  }
});

test.describe('unified alerting', () => {
  test.beforeEach(async ({ request }) => {
    await login(request);
    test.skip(!(await isUnifiedAlertingEnabled(request)), 'unified alerting is disabled');
  });

  for (const alert of alerts) {
    test(`evaluates an alert rule ${alert.name}`, async ({ request }) => {
      expect(await evaluateAlertRule(request, alert.query)).toBe(alert.condition);
    });
  }
});
