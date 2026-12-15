import { expect, test } from '@playwright/test';
import { login, panel } from './helpers';

test.describe('graph and variables', () => {
  test.beforeEach(async ({ page }) => {
    await login(page.request);
  });

  test('shows the sine wave aggregated with the interval variable', async ({ page }) => {
    await page.goto('/d/U6rjzWDMz/sine-wave-example');

    // the legend shows the series of the query ($__unixEpochGroupSeconds with the textbox variable $intervalS)
    await expect(panel(page, 'Sine Wave With Variable').getByText('avg(value)')).toBeVisible();
    // the maximum of the sine wave, formatted as "1.00" or "1.000" depending on the version
    await expect(panel(page, 'Aggregations').getByText(/^1\.0+$/)).toBeVisible();
  });
});
