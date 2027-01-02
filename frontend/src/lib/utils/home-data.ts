import type { BeszelNetworkMonitor, BeszelNode } from '#lib/api/beszel.js';
import type { TabItem } from '#lib/components/tabs.js';
import { t } from '#lib/stores/i18n.svelte.js';
import { extractOsFamily } from '#lib/utils/navigation.js';

export interface HomeKpiData {
	totalServers: number;
	onlineServers: number;
	avgCpuPercent: number | null;
	avgMemoryPercent: number | null;
	avgDiskPercent: number | null;
	memoryUsedBytes: number | null;
	memoryTotalBytes: number | null;
	diskUsedBytes: number | null;
	diskTotalBytes: number | null;
	swapUsedBytes: number | null;
	swapTotalBytes: number | null;
	totalTxBytesPerSec: number | null;
	totalRxBytesPerSec: number | null;
	totalDiskReadBytesPerSec: number | null;
	totalDiskWriteBytesPerSec: number | null;
	totalTxBytes: number | null;
	totalRxBytes: number | null;
}

export interface RankingEntry {
	nodeId: string;
	nodeName: string;
	osFamily: string;
	value: number;
}

export interface RankingCardData {
	id: 'cpu' | 'memory' | 'disk' | 'network';
	title: string;
	unit: 'percent' | 'rate';
	entries: RankingEntry[];
}

export interface MonitorRow {
	nodeId: string;
	nodeName: string;
	monitor: BeszelNetworkMonitor;
}

export interface TagOption {
	id: string;
	label: string;
	count: number;
}

function nodeName(node: BeszelNode): string {
	return node.name?.trim() || node.id;
}

function nodeTotalRate(node: BeszelNode): number | null {
	const tx = node.network?.txBytesPerSecond;
	const rx = node.network?.rxBytesPerSecond;
	if (tx === null || tx === undefined) {
		return rx === null || rx === undefined ? null : rx;
	}
	return tx + (rx ?? 0);
}

export function buildOsTabItems(nodes: BeszelNode[]): TabItem[] {
	const buckets = new Map<string, { label: string; count: number }>();
	for (const node of nodes) {
		const rawLabel = extractOsFamily(node.os);
		const key = rawLabel.toLowerCase();
		const entry = buckets.get(key);
		if (entry) {
			if (!/[A-Z]/.test(entry.label) && /[A-Z]/.test(rawLabel)) {
				entry.label = rawLabel;
			}
			entry.count++;
		} else {
			buckets.set(key, { label: rawLabel, count: 1 });
		}
	}

	const keys = [...buckets.keys()].sort((a, b) => {
		if (a === 'other') return 1;
		if (b === 'other') return -1;
		return a.localeCompare(b);
	});

	return [
		{ id: '__all__', label: t('home.allServers'), count: nodes.length },
		...keys.map((key) => {
			const entry = buckets.get(key)!;
			return { id: key, label: entry.label, count: entry.count };
		})
	];
}

export function buildTagOptions(nodes: BeszelNode[]): TagOption[] {
	const counts = new Map<string, number>();
	for (const node of nodes) {
		const seen = new Set<string>();
		for (const raw of node.tags ?? []) {
			const tag = raw.trim();
			if (!tag || seen.has(tag)) continue;
			seen.add(tag);
			counts.set(tag, (counts.get(tag) ?? 0) + 1);
		}
	}
	return [...counts.entries()]
		.map(([id, count]) => ({ id, label: id, count }))
		.sort((a, b) =>
			a.label.localeCompare(b.label, undefined, { numeric: true, sensitivity: 'base' })
		);
}

export function computeHomeKpi(nodes: BeszelNode[]): HomeKpiData {
	let onlineServers = 0;
	let cpuSum = 0;
	let cpuCount = 0;
	let memSum = 0;
	let memCount = 0;
	let diskSum = 0;
	let diskCount = 0;
	let memoryUsedBytes: number | null = null;
	let memoryTotalBytes: number | null = null;
	let diskUsedBytes: number | null = null;
	let diskTotalBytes: number | null = null;
	let swapUsedBytes: number | null = null;
	let swapTotalBytes: number | null = null;
	let totalTxBytesPerSec: number | null = null;
	let totalRxBytesPerSec: number | null = null;
	let totalDiskReadBytesPerSec: number | null = null;
	let totalDiskWriteBytesPerSec: number | null = null;
	let totalTxBytes: number | null = null;
	let totalRxBytes: number | null = null;

	for (const node of nodes) {
		if (node.network?.interfaces) {
			for (const iface of Object.values(node.network.interfaces)) {
				if (iface.txBytesTotal != null) totalTxBytes = (totalTxBytes ?? 0) + iface.txBytesTotal;
				if (iface.rxBytesTotal != null) totalRxBytes = (totalRxBytes ?? 0) + iface.rxBytesTotal;
			}
		}

		if (node.status === 'up') {
			onlineServers++;
			if (node.cpuPercent !== null) {
				cpuSum += node.cpuPercent;
				cpuCount++;
			}
			if (node.memoryPercent !== null) {
				memSum += node.memoryPercent;
				memCount++;
			}
			if (node.diskPercent !== null) {
				diskSum += node.diskPercent;
				diskCount++;
			}
			if (node.memoryUsedBytes != null && node.memoryTotalBytes != null) {
				memoryUsedBytes = (memoryUsedBytes ?? 0) + node.memoryUsedBytes;
				memoryTotalBytes = (memoryTotalBytes ?? 0) + node.memoryTotalBytes;
			}
			if (node.diskUsedBytes != null && node.diskTotalBytes != null) {
				diskUsedBytes = (diskUsedBytes ?? 0) + node.diskUsedBytes;
				diskTotalBytes = (diskTotalBytes ?? 0) + node.diskTotalBytes;
			}
			if (node.swapUsedBytes != null && node.swapTotalBytes != null) {
				swapUsedBytes = (swapUsedBytes ?? 0) + node.swapUsedBytes;
				swapTotalBytes = (swapTotalBytes ?? 0) + node.swapTotalBytes;
			}
			if (node.network?.txBytesPerSecond !== null && node.network?.txBytesPerSecond !== undefined) {
				totalTxBytesPerSec = (totalTxBytesPerSec ?? 0) + node.network.txBytesPerSecond;
			}
			if (node.network?.rxBytesPerSecond !== null && node.network?.rxBytesPerSecond !== undefined) {
				totalRxBytesPerSec = (totalRxBytesPerSec ?? 0) + node.network.rxBytesPerSecond;
			}
			if (
				node.diskIo?.readBytesPerSecond !== null &&
				node.diskIo?.readBytesPerSecond !== undefined
			) {
				totalDiskReadBytesPerSec = (totalDiskReadBytesPerSec ?? 0) + node.diskIo.readBytesPerSecond;
			}
			if (
				node.diskIo?.writeBytesPerSecond !== null &&
				node.diskIo?.writeBytesPerSecond !== undefined
			) {
				totalDiskWriteBytesPerSec =
					(totalDiskWriteBytesPerSec ?? 0) + node.diskIo.writeBytesPerSecond;
			}
		}
	}

	return {
		totalServers: nodes.length,
		onlineServers,
		avgCpuPercent: cpuCount > 0 ? cpuSum / cpuCount : null,
		avgMemoryPercent: memCount > 0 ? memSum / memCount : null,
		avgDiskPercent: diskCount > 0 ? diskSum / diskCount : null,
		memoryUsedBytes,
		memoryTotalBytes,
		diskUsedBytes,
		diskTotalBytes,
		swapUsedBytes,
		swapTotalBytes,
		totalTxBytesPerSec,
		totalRxBytesPerSec,
		totalDiskReadBytesPerSec,
		totalDiskWriteBytesPerSec,
		totalTxBytes,
		totalRxBytes
	};
}

export function computeHomeRankings(nodes: BeszelNode[], limit = 5): RankingCardData[] {
	const online = nodes.filter((n) => n.status === 'up');

	const topBy = (extractor: (n: BeszelNode) => number | null): RankingEntry[] =>
		online
			.map((n) => {
				const value = extractor(n);
				if (value === null) return null;
				return {
					nodeId: n.id,
					nodeName: nodeName(n),
					osFamily: extractOsFamily(n.os),
					value
				};
			})
			.filter((e): e is RankingEntry => e !== null)
			.sort((a, b) => b.value - a.value)
			.slice(0, limit);

	return [
		{
			id: 'cpu',
			title: t('home.topCpu'),
			unit: 'percent',
			entries: topBy((n) => n.cpuPercent)
		},
		{
			id: 'memory',
			title: t('home.topMemory'),
			unit: 'percent',
			entries: topBy((n) => n.memoryPercent)
		},
		{
			id: 'disk',
			title: t('home.topDisk'),
			unit: 'percent',
			entries: topBy((n) => n.diskPercent)
		},
		{
			id: 'network',
			title: t('home.topNetwork'),
			unit: 'rate',
			entries: topBy(nodeTotalRate)
		}
	];
}

export function collectMonitorRows(nodes: BeszelNode[]): MonitorRow[] {
	const rows: MonitorRow[] = [];
	for (const node of nodes) {
		if (!node.monitors || node.monitors.length === 0) continue;
		const name = nodeName(node);
		for (const monitor of node.monitors) {
			rows.push({ nodeId: node.id, nodeName: name, monitor });
		}
	}
	return rows;
}
