import { restApi } from '#lib/api/rest.ts';
import { wsClient } from '#lib/api/ws.svelte.ts';
import { toast } from '#lib/state/toast.svelte.ts';

export class BulbState {
	isOn = $state(false);
	cooldownUntil = $state<number | null>(null);
	remainingMs = $state(0);
	viewers = $state(1);
	private timer?: ReturnType<typeof setInterval>;
	private serverState = false;

	constructor() {
		wsClient.onStateChange((msg) => {
			this.serverState = msg.state;
			this.isOn = msg.state;
			if (this.remainingMs < 1000) {
				this.setCooldown(1000);
			}
		});
		wsClient.onViewerCount((msg) => {
			this.viewers = msg.count;
		});
	}

	remainingSeconds = $derived(Math.ceil(this.remainingMs / 1000));
	isCooldownActive = $derived(this.remainingMs > 0);

	setCooldown(ms: number) {
		if (this.timer) {
			clearInterval(this.timer);
			this.timer = undefined;
		}

		if (ms <= 0) {
			this.cooldownUntil = null;
			this.remainingMs = 0;
			return;
		}

		const target = Date.now() + ms;
		this.cooldownUntil = target;
		this.remainingMs = ms;

		this.timer = setInterval(() => {
			const left = target - Date.now();
			if (left <= 0) {
				this.remainingMs = 0;
				this.cooldownUntil = null;
				if (this.timer) {
					clearInterval(this.timer);
					this.timer = undefined;
				}
			} else {
				this.remainingMs = left;
			}
		}, 100);
	}

	async init() {
		const res = await restApi.state();
		this.serverState = res.state;
		this.isOn = res.state;
		if (res.viewers !== undefined) {
			this.viewers = res.viewers;
		}
		this.setCooldown(res.cooldown_ms);
		if (res.turnstile_site_key) {
			restApi.verifyInBackground(res.turnstile_site_key);
		}
	}

	lastToggleId = $state<string | null>(null);
	lastActionState = $state<boolean | null>(null);
	showReasonPrompt = $state(false);
	cooldownPulseKey = $state(0);

	triggerCooldownPulse = () => {
		this.cooldownPulseKey += 1;
	};

	toggle = async () => {
		if (this.isCooldownActive) {
			this.triggerCooldownPulse();
			return;
		}

		const prevState = this.isOn;
		this.isOn = !prevState;

		try {
			const res = await restApi.toggle();
			this.serverState = res.state;
			this.isOn = res.state;
			this.lastToggleId = res.id;
			this.lastActionState = res.state;
			this.showReasonPrompt = true;
			this.setCooldown(res.cooldown_ms);
		} catch (err: unknown) {
			this.isOn = this.serverState;
			const error = err as { message?: string; cooldown_ms?: number } | undefined;
			if (error?.cooldown_ms) {
				this.setCooldown(error.cooldown_ms);
			}
			toast.error(error?.message || 'Failed to toggle bulb');
		}
	};

	submitReason = async (reason: string) => {
		if (!this.lastToggleId) return;
		try {
			await restApi.postReason(this.lastToggleId, reason);
			this.showReasonPrompt = false;
			this.lastToggleId = null;
			this.lastActionState = null;
		} catch (err: unknown) {
			const message = err instanceof Error ? err.message : 'Failed to submit reason';
			toast.error(message);
		}
	};

	dismissReason = () => {
		this.showReasonPrompt = false;
		this.lastToggleId = null;
		this.lastActionState = null;
	};
}

export const bulbState = new BulbState();
// why: this module also loads during prerender, where a relative fetch has no origin
if (typeof window !== 'undefined') bulbState.init();
