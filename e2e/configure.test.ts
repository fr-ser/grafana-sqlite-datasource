import { expect, Page, test } from '@playwright/test';
import { login } from './helpers';

/** Adds a SQLite data source with the path and runs "Save & test" */
async function addDataSource(page: Page, path: string) {
  // /datasources/new works on v7/v8; v12 redirects it to /connections/datasources/new
  await page.goto('/datasources/new');
  // v7/v8.1: category list with plugin items; v8.5/v12: one button per datasource type with an aria-label;
  // v13: cards whose heading is a plain button with the plugin name
  await page
    .locator(
      "div.add-data-source-item[aria-label='Data source plugin item SQLite'], " +
        "button[aria-label='Add data source SQLite'], button[aria-label='Add new data source SQLite']"
    )
    .or(page.locator("[data-testid='data-testid Card heading'] button", { hasText: /^SQLite$/ }))
    .first()
    .click();

  await page.getByPlaceholder('/path/to/the/database.db').fill(path);
  await page.getByRole('button', { name: /save (&|and) test/i }).click();
}

test.describe('configure', () => {
  test.beforeEach(async ({ page }) => {
    await login(page.request);
  });

  test('configures the plugin', async ({ page }) => {
    await addDataSource(page, '/app/data.db');

    await expect(page.getByText('Data source is working')).toBeVisible();
  });

  test('reports a path of the block list of the plugin configuration', async ({ page }) => {
    // block_list of grafana_config/grafana.ini
    await addDataSource(page, '/app/secret.db');

    await expect(page.getByText(/path contains blocked term/)).toBeVisible();
  });
});
