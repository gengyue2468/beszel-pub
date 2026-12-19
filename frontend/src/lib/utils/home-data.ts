import type { BeszelNetworkMonitor, BeszelNode } from '#lib/api/beszel.js';
import type { NavIconKind } from '#lib/components/icons.js';
import type { TabItem } from '#lib/ui/tabs/tabs-motion.js';
import { t } from '#lib/stores/i18n.svelte.js';
import { extractOsFamily } from '#lib/utils/navigation.js';

export interface HomeKpiData {
	totalServers: number;
	onlineServers: number;
	totalCores: number;
	totalThreads: number;
	avgCpuPercent: number | null;
	avgMemoryPercent: number | null;
	avgDiskPercent: number | null;
	memoryUsedBytes: number;
	memoryTotalBytes: number;
	diskUsedBytes: number;
	diskTotalBytes: number;
	swapUsedBytes: number;
	swapTotalBytes: number;
	totalTxBytesPerSec: number;
	totalRxBytesPerSec: number;
	totalDiskReadBytesPerSec: number;
	totalDiskWriteBytesPerSec: number;
	totalTxBytes: number;
	totalRxBytes: number;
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
	icon: NavIconKind;
	unit: 'percent' | 'rate';
	entries: RankingEntry[];
}

export interface MonitorRow {
	nodeId: string;
	nodeName: string;
	monitor: BeszelNetworkMonitor;
}

export const SAMPLE_HOME_KPI: HomeKpiData = {
	totalServers: 12,
	onlineServers: 12,
	totalCores: 32,
	totalThreads: 48,
	avgCpuPercent: 18.4,
	avgMemoryPercent: 46.2,
	avgDiskPercent: 31.5,
	memoryUsedBytes: 24 * 1024 ** 3,
	memoryTotalBytes: 64 * 1024 ** 3,
	diskUsedBytes: 180 * 1024 ** 3,
	diskTotalBytes: 600 * 1024 ** 3,
	swapUsedBytes: 2.4 * 1024 ** 3,
	swapTotalBytes: 16 * 1024 ** 3,
	totalTxBytesPerSec: 4.2 * 1024 ** 2,
	totalRxBytesPerSec: 8.6 * 1024 ** 2,
	totalDiskReadBytesPerSec: 18.4 * 1024 ** 2,
	totalDiskWriteBytesPerSec: 6.2 * 1024 ** 2,
	totalTxBytes: 12.4 * 1024 ** 4,
	totalRxBytes: 18.7 * 1024 ** 4
};

export const SAMPLE_HOME_RANKINGS: RankingCardData[] = [
	{
		id: 'cpu',
		title: 'Top CPU',
		icon: 'chart',
		unit: 'percent',
		entries: [
			{ nodeId: 's1', nodeName: 'ap-east-hkg-0', osFamily: 'Debian', value: 42.5 },
			{ nodeId: 's2', nodeName: 'eu-central-fra-0', osFamily: 'Debian', value: 28.1 },
			{ nodeId: 's3', nodeName: 'us-west-sjc-0', osFamily: 'Ubuntu', value: 19.4 }
		]
	},
	{
		id: 'memory',
		title: 'Top Memory',
		icon: 'layers',
		unit: 'percent',
		entries: [
			{ nodeId: 's1', nodeName: 'ap-east-hkg-0', osFamily: 'Debian', value: 68.2 },
			{ nodeId: 's2', nodeName: 'eu-central-fra-0', osFamily: 'Debian', value: 54.0 },
			{ nodeId: 's3', nodeName: 'us-west-sjc-0', osFamily: 'Ubuntu', value: 41.3 }
		]
	},
	{
		id: 'disk',
		title: 'Top Disk',
		icon: 'server',
		unit: 'percent',
		entries: [
			{ nodeId: 's1', nodeName: 'ap-east-hkg-0', osFamily: 'Debian', value: 51.0 },
			{ nodeId: 's2', nodeName: 'eu-central-fra-0', osFamily: 'Debian', value: 37.5 },
			{ nodeId: 's3', nodeName: 'us-west-sjc-0', osFamily: 'Ubuntu', value: 29.8 }
		]
	},
	{
		id: 'network',
		title: 'Top Network',
		icon: 'network',
		unit: 'rate',
		entries: [
			{ nodeId: 's1', nodeName: 'ap-east-hkg-0', osFamily: 'Debian', value: 3.4 * 1024 ** 2 },
			{ nodeId: 's2', nodeName: 'eu-central-fra-0', osFamily: 'Debian', value: 1.9 * 1024 ** 2 },
			{ nodeId: 's3', nodeName: 'us-west-sjc-0', osFamily: 'Ubuntu', value: 840 * 1024 }
		]
	}
];

export const SAMPLE_HOME_NODES: BeszelNode[] = [
	{
		id: 'sample-1',
		name: 'ap-east-hkg-0',
		status: 'up',
		updatedAt: null,
		os: 'Debian 12',
		kernel: '6.1.0',
		arch: 'amd64',
		cpuModel: 'AMD EPYC',
		cores: 4,
		threads: 4,
		sockets: 1,
		cpuPercent: 18.4,
		cpuCorePercents: null,
		cpuBreakdown: null,
		memoryPercent: 48.2,
		diskPercent: 32.0,
		memoryUsedBytes: 2 * 1024 ** 3,
		memoryTotalBytes: 4 * 1024 ** 3,
		diskUsedBytes: 16 * 1024 ** 3,
		diskTotalBytes: 50 * 1024 ** 3,
		swapUsedBytes: null,
		swapTotalBytes: null,
		diskIo: null,
		filesystems: null,
		temperaturesCelsius: null,
		uptimeSeconds: 864000,
		loadAverage: [0.42, 0.38, 0.35],
		agentVersion: '0.11.0',
		network: {
			sampledAt: null,
			txBytesPerSecond: 1024 * 512,
			rxBytesPerSecond: 1024 * 1024,
			interfaces: {}
		},
		monitors: []
	},
	{
		id: 'sample-2',
		name: 'eu-central-fra-0',
		status: 'up',
		updatedAt: null,
		os: 'Debian 12',
		kernel: '6.1.0',
		arch: 'amd64',
		cpuModel: 'AMD EPYC',
		cores: 2,
		threads: 2,
		sockets: 1,
		cpuPercent: 11.2,
		cpuCorePercents: null,
		cpuBreakdown: null,
		memoryPercent: 36.5,
		diskPercent: 24.0,
		memoryUsedBytes: 1.5 * 1024 ** 3,
		memoryTotalBytes: 4 * 1024 ** 3,
		diskUsedBytes: 12 * 1024 ** 3,
		diskTotalBytes: 50 * 1024 ** 3,
		swapUsedBytes: null,
		swapTotalBytes: null,
		diskIo: null,
		filesystems: null,
		temperaturesCelsius: null,
		uptimeSeconds: 1728000,
		loadAverage: [0.18, 0.21, 0.2],
		agentVersion: '0.11.0',
		network: {
			sampledAt: null,
			txBytesPerSecond: 1024 * 128,
			rxBytesPerSecond: 1024 * 256,
			interfaces: {}
		},
		monitors: []
	}
];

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

export function computeHomeKpi(nodes: BeszelNode[]): HomeKpiData {
	let onlineServers = 0;
	let totalCores = 0;
	let totalThreads = 0;
	let cpuSum = 0;
	let cpuCount = 0;
	let memSum = 0;
	let memCount = 0;
	let diskSum = 0;
	let diskCount = 0;
	let memoryUsedBytes = 0;
	let memoryTotalBytes = 0;
	let diskUsedBytes = 0;
	let diskTotalBytes = 0;
	let swapUsedBytes = 0;
	let swapTotalBytes = 0;
	let totalTxBytesPerSec = 0;
	let totalRxBytesPerSec = 0;
	let totalDiskReadBytesPerSec = 0;
	let totalDiskWriteBytesPerSec = 0;
	let totalTxBytes = 0;
	let totalRxBytes = 0;

	for (const node of nodes) {
		if (node.cores !== null) totalCores += node.cores;
		if (node.threads !== null) totalThreads += node.threads;
		if (node.diskUsedBytes !== null) diskUsedBytes += node.diskUsedBytes;
		if (node.diskTotalBytes !== null) diskTotalBytes += node.diskTotalBytes;
		if (node.swapUsedBytes !== null) swapUsedBytes += node.swapUsedBytes;
		if (node.swapTotalBytes !== null) swapTotalBytes += node.swapTotalBytes;
		if (node.network?.interfaces) {
			for (const iface of Object.values(node.network.interfaces)) {
				if (iface.txBytesTotal !== null) totalTxBytes += iface.txBytesTotal;
				if (iface.rxBytesTotal !== null) totalRxBytes += iface.rxBytesTotal;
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
			if (node.memoryUsedBytes !== null) memoryUsedBytes += node.memoryUsedBytes;
			if (node.memoryTotalBytes !== null) memoryTotalBytes += node.memoryTotalBytes;
			if (node.network?.txBytesPerSecond !== null && node.network?.txBytesPerSecond !== undefined) {
				totalTxBytesPerSec += node.network.txBytesPerSecond;
			}
			if (node.network?.rxBytesPerSecond !== null && node.network?.rxBytesPerSecond !== undefined) {
				totalRxBytesPerSec += node.network.rxBytesPerSecond;
			}
			if (
				node.diskIo?.readBytesPerSecond !== null &&
				node.diskIo?.readBytesPerSecond !== undefined
			) {
				totalDiskReadBytesPerSec += node.diskIo.readBytesPerSecond;
			}
			if (
				node.diskIo?.writeBytesPerSecond !== null &&
				node.diskIo?.writeBytesPerSecond !== undefined
			) {
				totalDiskWriteBytesPerSec += node.diskIo.writeBytesPerSecond;
			}
		}
	}

	return {
		totalServers: nodes.length,
		onlineServers,
		totalCores,
		totalThreads,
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
			icon: 'chart',
			unit: 'percent',
			entries: topBy((n) => n.cpuPercent)
		},
		{
			id: 'memory',
			title: t('home.topMemory'),
			icon: 'layers',
			unit: 'percent',
			entries: topBy((n) => n.memoryPercent)
		},
		{
			id: 'disk',
			title: t('home.topDisk'),
			icon: 'server',
			unit: 'percent',
			entries: topBy((n) => n.diskPercent)
		},
		{
			id: 'network',
			title: t('home.topNetwork'),
			icon: 'network',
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
