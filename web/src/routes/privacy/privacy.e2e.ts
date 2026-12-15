import { test, expect } from '@playwright/test';

test.describe('Privacy statement', () => {
	test('says so when the instance publishes no statement', async ({ page }) => {
		await page.goto('/privacy');

		await expect(page.getByRole('heading', { level: 1, name: 'Privacy Statement' })).toBeVisible();
		await expect(page.getByText('has not published a privacy statement')).toBeVisible();
	});

	test('intro dialog link bypasses the client router so the server can redirect', async ({
		page
	}) => {
		await page.goto('/');

		const link = page.getByRole('link', { name: 'Privacy statement' });
		await expect(link).toHaveAttribute('href', '/privacy');
		await expect(link).toHaveAttribute('data-sveltekit-reload', '');
	});
});
