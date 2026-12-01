import { expect, test } from '@playwright/test';
import { scenarios } from '../src/scenarios/definitions';

// E2E_SCENARIOS=activity-log runs only the scenarios that need the activity-log profile;
// by default everything else runs.
const onlyActivity = process.env.E2E_SCENARIOS === 'activity-log';

for (const scenario of scenarios) {
  const needsActivity = scenario.requires === 'activity-log';
  if (needsActivity !== onlyActivity) continue;

  test(`${scenario.title}: Run all passes every step`, async ({ page }) => {
    await page.goto('/');
    const section = page.getByRole('region', { name: scenario.title, exact: true });
    await section.getByRole('button', { name: 'Run all' }).click();
    const total = scenario.steps.length;
    await expect(section.getByText(`${total}/${total} steps passed`)).toBeVisible({
      timeout: 100_000,
    });
    // The inspector shows the last step that ran.
    const last = scenario.steps[scenario.steps.length - 1];
    await expect(page.getByRole('region', { name: 'HTTP inspector' })).toContainText(last.title);
  });
}

// The Redoc bundle comes from a CDN (docs.html), so this is the one test that needs the internet.
test('the API reference page renders the OpenAPI spec', async ({ page }) => {
  test.skip(onlyActivity, 'only needed once');
  await page.goto('/');
  await page.getByRole('button', { name: 'API reference' }).click();
  await expect(
    page.frameLocator('iframe[title="API reference"]').getByText('Shopping Cart API').first(),
  ).toBeVisible({
    timeout: 30_000,
  });
});
