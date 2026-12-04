import { test } from '@playwright/test';
import { GRAFANA_URL, login, logHTMLOnFailure } from './helpers';

test.describe('configure', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
  });

  test('configures the plugin', async ({ page }) => {
    // /datasources/new works on v7/v8; v12 redirects it to /connections/datasources/new
    await page.goto(`${GRAFANA_URL}/datasources/new`);
    // v7/v8.1: category list with plugin items; v8.5/v12: one button per datasource type with an aria-label;
    // v13: cards whose heading is a plain button with the plugin name
    const sqliteItem = page
      .locator(
        "div.add-data-source-item[aria-label='Data source plugin item SQLite'], " +
          "button[aria-label='Add data source SQLite'], button[aria-label='Add new data source SQLite']"
      )
      .or(page.locator("[data-testid='data-testid Card heading'] button", { hasText: /^SQLite$/ }));
    await sqliteItem.first().waitFor({ timeout: 5_000 });
    await sqliteItem.first().click();

    await page.locator("input[placeholder='/path/to/the/database.db']").waitFor({ timeout: 5_000 });
    await page.locator("input[placeholder='/path/to/the/database.db']").fill('/app/data.db');

    await page.locator(`xpath=//*[text()[contains(translate(., "TS", "ts"), "save & test")]]`).click();

    await page.locator(`xpath=//*[text()[contains(., "Data source is working")]]`).waitFor({ timeout: 5_000 });

    await logHTMLOnFailure(page);
  });
});
