import axios from 'axios';
import { apiBase } from '#lib/api/http.js';
import {
	applyBeszelPatch,
	fetchBeszelSnapshot,
	type BeszelNode,
	type BeszelPatchEvent,
	type BeszelSnapshot,
	type BeszelSnapshotEvent
} from '#lib/api/beszel.js';

const isBrowser = typeof window !== 'undefined';

function formatApiError(err: unknown): string {
	if (axios.isAxiosError(err)) {
		const data = err.response?.data as { error?: string; message?: string } | undefined;
		if (typeof data?.error === 'string' && data.error) return data.error;
		if (typeof data?.message === 'string' && data.message) return data.message;
		if (err.response?.status === 503) return 'Beszel configuration is missing or invalid';
		if (err.response?.status === 502) return 'Beszel data is unavailable';
		if (err.message) return err.message;
	}
	if (err instanceof Error && err.message) return err.message;
	return 'Beszel data is unavailable';
}

class BeszelStore {
	snapshot = $state<BeszelSnapshot | null>(null);
	loading = $state(true);
	error = $state<string | null>(null);
	connected = $state(false);
	lastUpdatedAt = $state<string | null>(null);

	nodes = $derived<BeszelNode[]>(this.snapshot?.nodes ?? []);
	nodeById = $derived.by(() => new Map<string, BeszelNode>(this.nodes.map((n) => [n.id, n])));

	private version: number | null = null;
	private eventSource: EventSource | null = null;
	private fallback: AbortController | null = null;
	private resyncAt = 0;

	init() {
		if (!isBrowser) return () => {};
		this.connect();
		return () => {
			this.disconnect();
		};
	}

	retry() {
		this.disconnect();
		this.loading = this.snapshot === null;
		this.error = null;
		this.connect();
	}

	private async refreshSnapshot(controller: AbortController) {
		try {
			const snap = await fetchBeszelSnapshot(controller.signal);
			if (controller.signal.aborted || this.fallback !== controller) return;
			this.snapshot = snap;
			this.lastUpdatedAt = snap.generatedAt;
			this.error = null;
			this.loading = false;
		} catch (err) {
			if (controller.signal.aborted || this.fallback !== controller) return;
			this.error = formatApiError(err);
			this.loading = false;
		}
	}

	/**
	 * The REST snapshot endpoint doesn't expose a version, so a version-mismatched
	 * patch can never be reconciled by refreshing it. Reconnect the stream instead
	 * (throttled, to avoid a reconnect storm while patches keep arriving).
	 */
	private resync() {
		const now = Date.now();
		if (now - this.resyncAt < 3000) return;
		this.resyncAt = now;
		this.retry();
	}

	private connect() {
		if (!isBrowser || this.eventSource) return;

		const es = new EventSource(`${apiBase}/beszel/events`);
		this.eventSource = es;

		es.addEventListener('snapshot', (event) => {
			try {
				const payload = JSON.parse((event as MessageEvent<string>).data) as BeszelSnapshotEvent;
				this.cancelFallback();
				this.version = payload.version;
				this.snapshot = {
					generatedAt: payload.generatedAt,
					nodes: Array.isArray(payload.nodes) ? payload.nodes : []
				};
				this.lastUpdatedAt = payload.generatedAt;
				this.loading = false;
				this.error = null;
				this.connected = true;
			} catch {
				this.error = 'Invalid Beszel snapshot payload';
				this.loading = false;
			}
		});

		es.addEventListener('patch', (event) => {
			try {
				const patch = JSON.parse((event as MessageEvent<string>).data) as BeszelPatchEvent;
				if (!this.snapshot || this.version === null || patch.baseVersion !== this.version) {
					this.resync();
					return;
				}
				this.snapshot = applyBeszelPatch(this.snapshot, patch);
				this.version = patch.version;
				this.lastUpdatedAt = patch.generatedAt;
				this.error = null;
				this.connected = true;
			} catch {
				this.resync();
			}
		});

		es.addEventListener('unavailable', (event) => {
			this.connected = false;
			this.loading = false;
			try {
				const payload = JSON.parse((event as MessageEvent<string>).data) as { message?: string };
				this.error = payload.message || 'Beszel data is unavailable';
			} catch {
				this.error = 'Beszel data is unavailable';
			}
		});

		es.onerror = () => {
			this.connected = false;
			if (this.snapshot === null && !this.fallback) {
				const controller = new AbortController();
				this.fallback = controller;
				void this.refreshSnapshot(controller).finally(() => {
					if (this.fallback === controller) this.fallback = null;
				});
			}
		};
	}

	private disconnect() {
		this.cancelFallback();
		if (this.eventSource) {
			this.eventSource.close();
			this.eventSource = null;
		}
		this.connected = false;
		this.version = null;
	}

	private cancelFallback() {
		this.fallback?.abort();
		this.fallback = null;
	}
}

export const beszelStore = new BeszelStore();
