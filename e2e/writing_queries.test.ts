import { expect, Page, test } from '@playwright/test';
import { login } from './helpers';

/** Replaces the query of the (monaco) code editor */
async function typeQuery(page: Page, queryText: string) {
  // the .inputarea element is an invisible accessibility element belonging to the monaco code editor
  await page.locator('.inputarea').click();
  await page.keyboard.press('Control+a');
  await page.keyboard.type(queryText);
}

/**
 * The result table of Explore (v7-v12 label it "Explore Table", v13 renders it as a "Table" panel).
 * The queries name their column, as the header of an unnamed column is the expression (the value itself).
 */
function resultTable(page: Page) {
  return page.locator(`[aria-label='Explore Table'], section[data-testid='data-testid Panel header Table']`);
}

test.describe('writing queries', () => {
  test.beforeEach(async ({ page }) => {
    await login(page.request);
    await page.goto('/explore');
    // :not(.rename-box) excludes the Monaco rename widget present on v8
    await page.locator('.monaco-editor:not(.rename-box)').waitFor();
  });

  test('runs an updated query', async ({ page }) => {
    await typeQuery(page, "SELECT 'updated query' AS value");
    // the code editor runs the query on blur (v12 renamed .explore-toolbar to a nav with aria-label)
    await page.locator('.explore-toolbar, nav[aria-label="Explore toolbar"]').click();

    await expect(resultTable(page).getByText('updated query')).toBeVisible();
  });

  test('converts the new code editor to the legacy code editor', async ({ page }) => {
    await typeQuery(page, "SELECT 'new editor' AS value");
    await page.locator(`xpath=//input[contains(@role, 'use-legacy-editor-switch')]//..//label`).click();
    const legacyEditor = page.locator('[role="query-editor-input"]');
    await expect(legacyEditor).toHaveValue("SELECT 'new editor' AS value");

    // the legacy editor runs the query on blur (not on every key stroke)
    await legacyEditor.fill("SELECT 'legacy editor' AS value");
    await legacyEditor.blur();

    await expect(resultTable(page).getByText('legacy editor')).toBeVisible();
  });

  test('shows the error of a query', async ({ page }) => {
    await typeQuery(page, 'SELECT * FROM not_existing_table');
    await page.locator('.explore-toolbar, nav[aria-label="Explore toolbar"]').click();

    await expect(page.getByText('no such table: not_existing_table').first()).toBeVisible();
  });
});
