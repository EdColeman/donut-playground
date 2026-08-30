import { test, expect } from '@playwright/test';

test('homepage loads and HTMX interactions work', async ({ page }) => {
  await page.goto('/');
  
  // Check title and initial content
  await expect(page).toHaveTitle(/NOTAM Explorer/);
  await expect(page.locator('text=NOTAM Explorer')).toBeVisible();
  await expect(page.locator('#result')).toContainText('Interaction result will appear here');

  // Test HTMX GET
  await page.click('button:has-text("Click me")');
  await expect(page.locator('#result')).toContainText('Hello from AWS Lambda + HTMX');

  // Test HTMX POST for NOTAM
  await page.click('button:has-text("Load Sample NOTAM")');
  await expect(page.locator('#result')).toContainText('03-165');
  await expect(page.locator('#result')).toContainText('RUNWAY 09R/27L');
});

test('static assets are served', async ({ page }) => {
  await page.goto('/');
  const response = await page.request.get('/public/styles.css');
  expect(response.ok()).toBeTruthy();
});