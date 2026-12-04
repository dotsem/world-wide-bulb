import { test, expect, type Page, type BrowserContext } from '@playwright/test';
import { randomInt } from 'node:crypto';
import { CLIENT_IP_HEADER } from '../../playwright.fullstack.config';

const OFF_LABEL = 'Turn on lightbulb';
const ON_LABEL = 'Turn off lightbulb';

const bulb = (page: Page) => page.locator('button[aria-label$="lightbulb"]');
const flipped = (label: string) => (label === OFF_LABEL ? ON_LABEL : OFF_LABEL);

// why: a fresh IP per visitor keeps the per-IP rate limiters from spanning tests
async function newVisitor(context: BrowserContext) {
	const ip = `10.${randomInt(256)}.${randomInt(256)}.${randomInt(1, 255)}`;
	await context.setExtraHTTPHeaders({ [CLIENT_IP_HEADER]: ip });
	await context.addInitScript(() => localStorage.setItem('wwb_seen_intro', 'true'));
}

// why: the prerendered markup always says off, so read the label only once the server state has landed
async function open(page: Page) {
	const stateResponse = page.waitForResponse((res) => res.url().endsWith('/api/v1/state'));
	await page.goto('/');
	const { state } = await (await stateResponse).json();
	const label = state ? ON_LABEL : OFF_LABEL;
	await expect(bulb(page)).toHaveAttribute('aria-label', label);
	return label;
}

test.beforeEach(async ({ context }) => {
	await newVisitor(context);
});

// why: the server rejects any toggle within 1s of the previous one, from any visitor
test.afterEach(async ({ page }) => {
	await page.waitForTimeout(1200);
});

test('renders the bulb state the server reports', async ({ page }) => {
	await open(page);
});

test('persists a toggle across a reload', async ({ page }) => {
	const before = await open(page);

	await bulb(page).click();
	await expect(bulb(page)).toHaveAttribute('aria-label', flipped(before));

	await page.reload();
	await expect(bulb(page)).toHaveAttribute('aria-label', flipped(before));
});

test('broadcasts a toggle to other visitors over websocket', async ({ page, browser }) => {
	const otherContext = await browser.newContext();
	await newVisitor(otherContext);
	const other = await otherContext.newPage();
	const socket = other.waitForEvent('websocket');
	await open(other);
	await socket;

	const before = await open(page);
	await expect(bulb(other)).toHaveAttribute('aria-label', before);

	await bulb(page).click();
	await expect(bulb(other)).toHaveAttribute('aria-label', flipped(before));

	await otherContext.close();
});

test('shows a submitted reason on the history page', async ({ page }) => {
	const reason = `fullstack smoke ${Date.now()}`;
	await open(page);
	await bulb(page).click();

	const dialog = page.locator('div[role="dialog"]');
	await dialog.locator('input').fill(reason);
	await dialog.locator('button[type="submit"]').click();
	await expect(dialog).toHaveCount(0);

	await page.goto('/history');
	await expect(page.getByText(reason)).toBeVisible();
});

test('restores the server-side cooldown after a reload', async ({ page }) => {
	await open(page);
	await bulb(page).click();
	await page.reload();

	const notice = page.locator('div[role="status"]');
	await expect(notice).toContainText('Cooldown active:');
	await expect(bulb(page)).toHaveAttribute('aria-disabled', 'true');
});
