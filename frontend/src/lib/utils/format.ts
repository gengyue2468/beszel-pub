import type { BeszelNodeStatus } from '#lib/api/beszel.js';
import { t } from '#lib/stores/i18n.svelte.js';

export function formatPercent(value: number | null | undefined): string {
	if (value === null || value === undefined || Number.isNaN(value)) return '—';
	if (value === 0) return '0%';
	if (value >= 10) return `${value.toFixed(1)}%`;
	return `${value.toFixed(1)}%`;
}

export function formatPercentNum(value: number | null | undefined): string {
	if (value === null || value === undefined || Number.isNaN(value)) return '—';
	return value.toFixed(1);
}

export function formatBytes(bytes: number | null | undefined): string {
	if (bytes === null || bytes === undefined || Number.isNaN(bytes) || bytes < 0) return '—';
	if (bytes === 0) return '0 B';
	const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'];
	const exp = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
	const val = bytes / Math.pow(1024, exp);
	if (exp === 0) return `${Math.round(val)} B`;
	return `${val >= 100 ? val.toFixed(0) : val >= 10 ? val.toFixed(1) : val.toFixed(2)} ${units[exp]}`;
}

export function formatRate(bytesPerSec: number | null | undefined): string {
	if (bytesPerSec === null || bytesPerSec === undefined || Number.isNaN(bytesPerSec)) return '—';
	if (bytesPerSec < 0) return '—';
	if (bytesPerSec === 0) return '0 B/s';
	const units = ['B/s', 'KB/s', 'MB/s', 'GB/s', 'TB/s'];
	const exp = Math.min(Math.floor(Math.log(bytesPerSec) / Math.log(1024)), units.length - 1);
	const val = bytesPerSec / Math.pow(1024, exp);
	if (exp === 0) return `${Math.round(val)} B/s`;
	return `${val >= 100 ? val.toFixed(0) : val >= 10 ? val.toFixed(1) : val.toFixed(2)} ${units[exp]}`;
}

export function formatRateParts(bytesPerSec: number | null | undefined): {
	num: string;
	unit: string;
} | null {
	if (
		bytesPerSec === null ||
		bytesPerSec === undefined ||
		Number.isNaN(bytesPerSec) ||
		bytesPerSec < 0
	) {
		return null;
	}
	if (bytesPerSec === 0) return { num: '0', unit: 'B/s' };
	const units = ['B/s', 'KB/s', 'MB/s', 'GB/s', 'TB/s'];
	const exp = Math.min(Math.floor(Math.log(bytesPerSec) / Math.log(1024)), units.length - 1);
	const val = bytesPerSec / Math.pow(1024, exp);
	const num =
		exp === 0
			? String(Math.round(val))
			: val >= 100
				? val.toFixed(0)
				: val >= 10
					? val.toFixed(1)
					: val.toFixed(2);
	return { num, unit: units[exp] };
}

export function formatUptime(seconds: number | null | undefined): string {
	if (seconds === null || seconds === undefined || Number.isNaN(seconds) || seconds < 0) {
		return '—';
	}
	const days = Math.floor(seconds / 86400);
	const hours = Math.floor((seconds % 86400) / 3600);
	const mins = Math.floor((seconds % 3600) / 60);
	if (days > 0) return `${days}d ${hours}h`;
	if (hours > 0) return `${hours}h ${mins}m`;
	return `${mins}m`;
}

export function formatLoad(load: [number, number, number] | null | undefined): string {
	if (!load) return '—';
	return load[0].toFixed(2);
}

export function formatLoadTooltip(load: [number, number, number] | null | undefined): string {
	if (!load) return '';
	return `1m ${load[0].toFixed(2)} / 5m ${load[1].toFixed(2)} / 15m ${load[2].toFixed(2)}`;
}

export function formatMs(ms: number | null | undefined): string {
	if (ms === null || ms === undefined || Number.isNaN(ms)) return '—';
	if (ms < 10) return `${ms.toFixed(2)} ms`;
	if (ms < 100) return `${ms.toFixed(1)} ms`;
	return `${Math.round(ms)} ms`;
}

export function formatCount(value: number | null | undefined): string {
	if (value === null || value === undefined || Number.isNaN(value)) return '—';
	return Math.round(value).toLocaleString('en-US');
}

export type BadgeTone = 'default' | 'accent' | 'ok' | 'warn' | 'error';

export function badgeToneClass(tone: BadgeTone): string {
	return `p-badge tone-${tone}`;
}

export function usageBadgeTone(percent: number | null | undefined): BadgeTone {
	if (percent === null || percent === undefined || Number.isNaN(percent)) {
		return 'default';
	}
	if (percent >= 85) return 'error';
	if (percent >= 65) return 'warn';
	return 'default';
}

export function usageBadgeClass(percent: number | null | undefined): string {
	return badgeToneClass(usageBadgeTone(percent));
}

export function statusBadgeTone(status: BeszelNodeStatus): BadgeTone {
	switch (status) {
		case 'up':
			return 'ok';
		case 'down':
			return 'error';
		case 'paused':
		case 'pending':
			return 'warn';
		default:
			return 'default';
	}
}

export function statusBadgeClass(status: BeszelNodeStatus): string {
	return badgeToneClass(statusBadgeTone(status));
}

export function statusLabel(status: BeszelNodeStatus): string {
	switch (status) {
		case 'up':
			return t('status.up');
		case 'down':
			return t('status.down');
		case 'paused':
			return t('status.paused');
		case 'pending':
			return t('status.pending');
		default:
			return t('status.unknown');
	}
}
