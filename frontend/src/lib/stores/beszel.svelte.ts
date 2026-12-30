import { apiBase, extractErrorCode, isCancelError, isHttpError } from '#lib/api/http.js';
import {
	applyBeszelPatch,
	fetchBeszelSnapshot,
	type BeszelNode,
	type BeszelPatchEvent,
	type BeszelSnapshot,
	type BeszelSnapshotEvent
} from '#lib/api/beszel.js';

const isBrowser = typeof window !== 'undefined';
const HIDDEN_PAUSE_DELAY_MS = 30_000;
const ERROR_PROBE_COOLDOWN_MS = 5_000;
const SNAPSHOT_CACHE_KEY = 'beszel:snapshot';
const SNAPSHOT_CACHE_MAX_AGE_MS = 6 * 60 * 60 * 1000;
const SNAPSHOT_CACHE_WRITE_INTERVAL_MS = 30_000;
const SNAPSHOT_CACHE_IDLE_TIMEOUT_MS = 2_000;

interface EarlyStream {
	url: string;
	es: EventSource;
	buffer: Array<{ type: string; data: string }>;
	buffering: boolean;
}

function takeEarlyStream(url: string): EarlyStream | null {
	const w = window as unknown as { __beszelEarly?: EarlyStream };
	const early = w.__beszelEarly;
	w.__beszelEarly = undefined;
	if (!early) return null;
	if (early.url !== url || early.es.readyState === EventSource.CLOSED) {
		early.buffering = false;
		early.es.close();
		return null;
	}
	return early;
}

function readCachedSnapshot(): BeszelSnapshot | null {
	try {
		const raw = localStorage.getItem(SNAPSHOT_CACHE_KEY);
		if (!raw) return null;
		const snap = JSON.parse(raw) as BeszelSnapshot;
		if (!snap || !Array.isArray(snap.nodes) || snap.nodes.length === 0) return null;
		const age = Date.now() - new Date(snap.generatedAt).getTime();
		if (!Number.isFinite(age) || age > SNAPSHOT_CACHE_MAX_AGE_MS) return null;
		return snap;
	} catch {
		return null;
	}
}

function formatApiMessage(err: unknown): string {
	if (isHttpError(err)) {
		const data = err.data as { error?: string; message?: string } | undefined;
		if (typeof data?.error === 'string' && data.error) return data.error;
		if (typeof data?.message === 'string' && data.message) return data.message;
		if (err.status === 503) return 'Beszel configuration is missing or invalid';
		if (err.status === 502) return 'Beszel data is unavailable';
		if (err.message) return err.message;
	}
	if (err instanceof Error && err.message) return err.message;
	return 'Beszel data is unavailable';
}

class BeszelStore {
	snapshot = $state<BeszelSnapshot | null>(null);
	loading = $state(true);
	errorMessage = $state<string | null>(null);
	errorCode = $state<string | null>(null);
	connected = $state(false);
	lastUpdatedAt = $state<string | null>(null);

	error = $derived<string | null>(
		this.errorMessage
			? this.errorCode
				? `[${this.errorCode}] ${this.errorMessage}`
				: this.errorMessage
			: null
	);

	nodes = $derived<BeszelNode[]>(this.snapshot?.nodes ?? []);
	nodeById = $derived.by(() => new Map<string, BeszelNode>(this.nodes.map((n) => [n.id, n])));

	private version: number | null = null;
	private eventSource: EventSource | null = null;
	private fallback: AbortController | null = null;
	private resyncAt = 0;
	private lastProbeAt = 0;
	private hiddenTimer: ReturnType<typeof setTimeout> | null = null;
	private lastCacheWriteAt = 0;
	private cacheDirty = false;
	private cacheTimer: ReturnType<typeof setTimeout> | null = null;
	private cacheIdleCancel: (() => void) | null = null;

	constructor() {
		if (!isBrowser) return;
		// Paint last-known data immediately; the live stream replaces it within a
		// round trip, so the layout matches and nothing shifts.
		const cached = readCachedSnapshot();
		if (cached) {
			this.snapshot = cached;
			this.lastUpdatedAt = cached.generatedAt;
			this.loading = false;
		}
	}

	private writeCachedSnapshot() {
		if (!this.cacheDirty || !this.snapshot) return;
		this.cacheDirty = false;
		this.lastCacheWriteAt = Date.now();
		try {
			localStorage.setItem(SNAPSHOT_CACHE_KEY, JSON.stringify(this.snapshot));
		} catch {
			// Quota or privacy mode: caching is best-effort.
		}
	}

	private queueCacheSnapshotWrite() {
		if (!isBrowser || this.cacheIdleCancel !== null) return;
		const write = () => {
			this.cacheIdleCancel = null;
			this.writeCachedSnapshot();
		};
		if (typeof window.requestIdleCallback === 'function') {
			const id = window.requestIdleCallback(write, {
				timeout: SNAPSHOT_CACHE_IDLE_TIMEOUT_MS
			});
			this.cacheIdleCancel = () => window.cancelIdleCallback(id);
		} else {
			const id = window.setTimeout(write, 0);
			this.cacheIdleCancel = () => window.clearTimeout(id);
		}
	}

	private scheduleCacheSnapshot() {
		if (!isBrowser) return;
		this.cacheDirty = true;
		if (this.cacheTimer !== null || this.cacheIdleCancel !== null) return;
		const wait = Math.max(
			0,
			SNAPSHOT_CACHE_WRITE_INTERVAL_MS - (Date.now() - this.lastCacheWriteAt)
		);
		if (wait === 0) {
			this.queueCacheSnapshotWrite();
			return;
		}
		this.cacheTimer = setTimeout(() => {
			this.cacheTimer = null;
			if (!this.cacheDirty || !this.snapshot) return;
			this.queueCacheSnapshotWrite();
		}, wait);
	}

	private flushCachedSnapshot() {
		if (this.cacheTimer !== null) {
			clearTimeout(this.cacheTimer);
			this.cacheTimer = null;
		}
		this.cacheIdleCancel?.();
		this.cacheIdleCancel = null;
		this.writeCachedSnapshot();
	}

	init() {
		if (!isBrowser) return () => {};
		this.connect();

		const onPageHide = () => this.flushCachedSnapshot();
		const onVisibilityChange = () => {
			if (document.hidden) {
				this.flushCachedSnapshot();
				if (this.hiddenTimer === null) {
					this.hiddenTimer = setTimeout(() => {
						this.hiddenTimer = null;
						if (document.hidden) {
							this.disconnect();
						}
					}, HIDDEN_PAUSE_DELAY_MS);
				}
			} else {
				if (this.hiddenTimer !== null) {
					clearTimeout(this.hiddenTimer);
					this.hiddenTimer = null;
				}
				if (!this.eventSource) {
					this.connect();
				}
			}
		};

		document.addEventListener('visibilitychange', onVisibilityChange);
		window.addEventListener('pagehide', onPageHide);
		return () => {
			document.removeEventListener('visibilitychange', onVisibilityChange);
			window.removeEventListener('pagehide', onPageHide);
			if (this.hiddenTimer !== null) {
				clearTimeout(this.hiddenTimer);
				this.hiddenTimer = null;
			}
			this.flushCachedSnapshot();
			this.disconnect();
		};
	}

	retry() {
		this.disconnect();
		this.loading = this.snapshot === null;
		this.clearError();
		this.connect();
	}

	private clearError() {
		this.errorMessage = null;
		this.errorCode = null;
	}

	private async refreshSnapshot(controller: AbortController) {
		try {
			const snap = await fetchBeszelSnapshot(controller.signal);
			if (controller.signal.aborted || this.fallback !== controller) return;
			this.snapshot = snap;
			this.lastUpdatedAt = snap.generatedAt;
			this.clearError();
			this.loading = false;
			this.scheduleCacheSnapshot();
		} catch (err) {
			if (controller.signal.aborted || this.fallback !== controller || isCancelError(err)) return;
			this.errorCode = extractErrorCode(err) ?? 'ERR_UPSTREAM';
			this.errorMessage = formatApiMessage(err);
			this.loading = false;
		}
	}

	private resync() {
		const now = Date.now();
		if (now - this.resyncAt < 3000) return;
		this.resyncAt = now;
		this.retry();
	}

	private connect() {
		if (!isBrowser || this.eventSource) return;

		const streamUrl = `${apiBase}/events`;
		const early = takeEarlyStream(streamUrl);
		const es = early?.es ?? new EventSource(streamUrl);
		this.eventSource = es;

		const onSnapshot = (data: string) => {
			try {
				const payload = JSON.parse(data) as BeszelSnapshotEvent;
				this.cancelFallback();
				this.version = payload.version;
				this.snapshot = {
					generatedAt: payload.generatedAt,
					nodes: Array.isArray(payload.nodes) ? payload.nodes : []
				};
				this.lastUpdatedAt = payload.generatedAt;
				this.loading = false;
				this.clearError();
				this.connected = true;
				this.scheduleCacheSnapshot();
			} catch {
				this.errorCode = 'ERR_INVALID_PAYLOAD';
				this.errorMessage = 'Invalid Beszel snapshot payload';
				this.loading = false;
			}
		};

		const onPatch = (data: string) => {
			try {
				const patch = JSON.parse(data) as BeszelPatchEvent;
				if (!this.snapshot || this.version === null || patch.baseVersion !== this.version) {
					this.resync();
					return;
				}
				this.snapshot = applyBeszelPatch(this.snapshot, patch);
				this.version = patch.version;
				this.lastUpdatedAt = patch.generatedAt;
				this.clearError();
				this.connected = true;
				this.scheduleCacheSnapshot();
			} catch {
				this.resync();
			}
		};

		const onUnavailable = (data: string) => {
			this.connected = false;
			this.loading = false;
			try {
				const payload = JSON.parse(data) as {
					status?: number;
					code?: string;
					message?: string;
				};
				this.errorCode = extractErrorCode(payload) ?? '502 / UPSTREAM_UNAVAILABLE';
				this.errorMessage = payload.message || 'Beszel data is unavailable';
			} catch {
				this.errorCode = '502 / UPSTREAM_UNAVAILABLE';
				this.errorMessage = 'Beszel data is unavailable';
			}
		};

		const handlers: Record<string, (data: string) => void> = {
			snapshot: onSnapshot,
			patch: onPatch,
			unavailable: onUnavailable
		};
		for (const [type, handler] of Object.entries(handlers)) {
			es.addEventListener(type, (event) => handler((event as MessageEvent<string>).data));
		}
		if (early) {
			for (const item of early.buffer) handlers[item.type]?.(item.data);
			early.buffer.length = 0;
			early.buffering = false;
		}

		es.onerror = () => {
			this.connected = false;
			const now = Date.now();
			if (
				!this.fallback &&
				(this.snapshot === null || now - this.lastProbeAt >= ERROR_PROBE_COOLDOWN_MS)
			) {
				this.lastProbeAt = now;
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
