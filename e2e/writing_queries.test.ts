import { test } from '@playwright/test';
import { GRAFANA_URL, login, logHTMLOnFailure } from './helpers';

// v7-v12 label the explore table container with "Explore Table"; v13 renders it as a "Table" panel
function exploreTableCell(text: string): string {
  const containers = `//div[contains(@aria-label, 'Explore Table')] | //section[@data-testid='data-testid Panel header Table']`;
  return `xpath=(${containers})//*[text()[contains(., "${text}")]]`;
}

test.describe('writing queries', () => {
  test.beforeEach(async ({ page }) => {
    await login(page);
    await page.goto(`${GRAFANA_URL}/explore`);
    // :not(.rename-box) excludes the Monaco rename widget present on v8
    await page.locator('.monaco-editor:not(.rename-box)').waitFor({ timeout: 5_000 });
  });

  test('runs an updated query', async ({ page }) => {
    // the .inputarea element is an invisible accessibility element belonging to the monaco code editor
    await page.locator('.inputarea').click();
    await page.keyboard.press('Control+a');
    await page.keyboard.type('SELECT 12345678987654321');
    // v12 renamed .explore-toolbar to a nav with aria-label
    await page.locator('.explore-toolbar, nav[aria-label="Explore toolbar"]').click();

    // check that the query was executed with the new input
    await page.locator(exploreTableCell('12345678987654321')).first().waitFor({ timeout: 5_000 });

    await logHTMLOnFailure(page);
  });

  test('converts the new code editor to the legacy code editor', async ({ page }) => {
    // the .inputarea element is an invisible accessibility element belonging to the monaco code editor
    await page.locator('.inputarea').click();
    await page.keyboard.press('Control+a');
    await page.keyboard.type('SELECT 12121992');
    await page.locator(`xpath=//input[contains(@role, 'use-legacy-editor-switch')]//..//label`).click();
    await page
      .locator(`xpath=//textarea[contains(@role, 'query-editor-input')][text()[contains(., "12121992")]]`)
      .waitFor({ timeout: 5_000 });

    // the legacy editor runs the query on blur (not on every key stroke)
    const legacyEditor = page.locator('[role="query-editor-input"]');
    await legacyEditor.fill('SELECT 231992');
    await legacyEditor.blur();

    // check that the query was executed with the new input
    await page.locator(exploreTableCell('231992')).first().waitFor({ timeout: 5_000 });

    await logHTMLOnFailure(page);
  });
});
