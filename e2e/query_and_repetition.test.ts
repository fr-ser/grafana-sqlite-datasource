import { expect, Page, test } from '@playwright/test';
import { login, panel } from './helpers';

const dashboardUrl = '/d/jng4Dei7k/query-variables-and-repetition';

/** The stat panels repeated for the selected cities (titled "$cities" before Grafana 12, then by the city) */
function cityPanels(page: Page) {
  return panel(page, '$cities').or(
    page.locator(
      `section[data-testid^="data-testid Panel header "]:not([data-testid$="Time Series With Query Variable"])`
    )
  );
}

test.describe('query variables and repetition', () => {
  test.beforeEach(async ({ page }) => {
    await login(page.request);
  });

  test('shows a panel and a series per selected city', async ({ page }) => {
    await page.goto(dashboardUrl);

    // the title and the query result ('$cities' with the scoped variable) of each repeated panel is the city
    await expect
      .poll(async () => (await cityPanels(page).allInnerTexts()).sort())
      .toEqual(['London\nLondon', 'New York\nNew York', 'Washington\nWashington']);
    // the time series query with ${cities:singlequote} returns a series per city
    for (const city of ['London', 'New York', 'Washington']) {
      await expect(page.getByText(`temperature ${city}`)).toBeVisible();
    }

    // the options of the variable are the result of its query
    await page
      .locator(
        `[aria-label*="Variable Value DropDown value link text"], [data-testid*="Variable Value DropDown value link text"]`
      )
      .first()
      .click();
    // v12 and later list "Selected (n)" as an additional option
    await expect(
      page.locator(
        `[aria-label*="Variable Value DropDown option text"], [data-testid*="Variable Value DropDown option text"]`
      )
    ).toContainText(['London', 'New York', 'Washington']);
  });

  test('only queries the selected cities', async ({ page }) => {
    await page.goto(`${dashboardUrl}?var-cities=London&var-cities=Washington`);

    await expect(cityPanels(page)).toHaveCount(2);
    await expect(page.getByText('temperature London')).toBeVisible();
    await expect(page.getByText('temperature Washington')).toBeVisible();
    await expect(page.getByText('temperature New York')).toHaveCount(0);
  });

  test('shows the annotations of the annotation query', async ({ page }) => {
    await page.goto(dashboardUrl);

    // Grafana 12 and later / Grafana 7 and 8 (Flot graph)
    const markers = page.locator(`[data-testid="data-testid annotation-marker"], .events_line > div`);
    await expect(markers).toHaveCount(3);
    await markers.first().hover({ force: true });
    await expect(page.getByText('annotation London')).toBeVisible();
  });
});
