import { http } from './http.js';

export type BeszelNodeStatus = 'up' | 'down' | 'paused' | 'pending' | 'unknown';

export interface BeszelNetworkInterface {
	txBytesPerSecond: number | null;
	rxBytesPerSecond: number | null;
	txBytesTotal: number | null;
	rxBytesTotal: number | null;
	errorsSent?: number | null;
	errorsReceived?: number | null;
	discardsSent?: number | null;
	discardsReceived?: number | null;
}

export interface BeszelNetwork {
	sampledAt: string | null;
	txBytesPerSecond: number | null;
	rxBytesPerSecond: number | null;
	interfaces: Record<string, BeszelNetworkInterface>;
}

export interface BeszelNetworkMonitor {
	id: string;
	name?: string | null;
	target: string | null;
	protocol: 'icmp' | 'tcp' | 'http' | 'dns' | null;
	port: number | null;
	ipVersion?: number | null;
	statusCodes?: string | null;
	intervalSeconds: number | null;
	enabled: boolean;
	responseMs: number | null;
	averageResponseMs1h: number | null;
	minimumResponseMs1h: number | null;
	maximumResponseMs1h: number | null;
	packetLossPercent1h: number | null;
	updatedAt: string | null;
}

export interface BeszelCpuBreakdown {
	userPercent: number | null;
	systemPercent: number | null;
	iowaitPercent: number | null;
	stealPercent: number | null;
	idlePercent: number | null;
	irqPercent: number | null;
	softirqPercent: number | null;
	nicePercent: number | null;
}

export interface BeszelDiskIo {
	readBytesPerSecond: number | null;
	writeBytesPerSecond: number | null;
	readBytesTotal: number | null;
	writeBytesTotal: number | null;
	readTimePercent: number | null;
	writeTimePercent: number | null;
	utilizationPercent: number | null;
	readAwaitMs: number | null;
	writeAwaitMs: number | null;
	queueDepth: number | null;
}

export interface BeszelFilesystem {
	name: string;
	usedBytes: number | null;
	totalBytes: number | null;
	inodesUsed?: number | null;
	inodesTotal?: number | null;
}

export interface BeszelSwapIo {
	inBytesPerSecond: number | null;
	outBytesPerSecond: number | null;
}

export interface BeszelTcpConnections {
	established: number | null;
	timeWait: number | null;
	total: number | null;
}

export interface BeszelPveStatus {
	configured: boolean;
	totalGuests: number | null;
	runningGuests: number | null;
}

export interface BeszelContainerStatus {
	running: number | null;
	issues: number | null;
}

export interface BeszelGpuData {
	name: string | null;
	usagePercent: number | null;
	memoryUsedBytes: number | null;
	memoryTotalBytes: number | null;
	powerWatts: number | null;
	temperatureCelsius: number | null;
}

export interface BeszelBatteryData {
	percent: number | null;
	state: number | null;
}

export interface BeszelNode {
	id: string;
	name: string | null;
	tags?: string[] | null;
	status: BeszelNodeStatus;
	updatedAt: string | null;
	lastSeenAt?: string | null;
	os: string | null;
	kernel: string | null;
	arch: string | null;
	cpuModel: string | null;
	cores: number | null;
	threads: number | null;
	sockets: number | null;
	cpuPercent: number | null;
	cpuCorePercents: (number | null)[] | null;
	cpuBreakdown: BeszelCpuBreakdown | null;
	memoryPercent: number | null;
	diskPercent: number | null;
	swapPercent?: number | null;
	inodesPercent?: number | null;
	memoryUsedBytes: number | null;
	memoryTotalBytes: number | null;
	memoryBuffCacheBytes?: number | null;
	diskUsedBytes: number | null;
	diskTotalBytes: number | null;
	inodesUsed?: number | null;
	inodesTotal?: number | null;
	swapUsedBytes: number | null;
	swapTotalBytes: number | null;
	swapIo?: BeszelSwapIo | null;
	diskIo: BeszelDiskIo | null;
	tcpConnections?: BeszelTcpConnections | null;
	filesystems: BeszelFilesystem[] | null;
	temperaturesCelsius: Record<string, number | null> | null;
	gpus?: Record<string, BeszelGpuData> | null;
	battery?: BeszelBatteryData | null;
	uptimeSeconds: number | null;
	loadAverage: [number, number, number] | null;
	agentVersion: string | null;
	network: BeszelNetwork;
	monitors: BeszelNetworkMonitor[];
	pve?: BeszelPveStatus | null;
	containers?: BeszelContainerStatus | null;
}

export interface BeszelSnapshot {
	generatedAt: string;
	nodes: BeszelNode[];
}

export interface BeszelSnapshotEvent extends BeszelSnapshot {
	version: number;
}

export type BeszelNestedOp = [string[]] | [string[], unknown];

export interface BeszelNodePatch {
	id: string;
	fields: Record<string, unknown>;
	unset: string[];
	nested?: BeszelNestedOp[];
}

export interface BeszelPatchEvent {
	baseVersion: number;
	version: number;
	generatedAt: string;
	upsert: BeszelNodePatch[];
	removed: string[];
	order?: string[];
}

export type BeszelStatsType = '1m' | '10m' | '20m' | '120m' | '480m';

export interface BeszelStatsPoint {
	createdAt: string;
	cpuPercent: number | null;
	cpuCorePercents?: (number | null)[] | null;
	memoryPercent: number | null;
	memoryUsedBytes: number | null;
	memoryTotalBytes: number | null;
	memoryBuffCacheBytes?: number | null;
	diskPercent: number | null;
	diskUsedBytes: number | null;
	diskTotalBytes: number | null;
	inodesUsed?: number | null;
	inodesTotal?: number | null;
	swapUsedBytes: number | null;
	swapTotalBytes: number | null;
	swapIo?: BeszelSwapIo | null;
	loadAverage: [number, number, number] | null;
	network: BeszelNetwork;
	diskIo: BeszelDiskIo | null;
	tcpConnections?: BeszelTcpConnections | null;
	temperaturesCelsius: Record<string, number | null> | null;
	gpus?: Record<string, BeszelGpuData> | null;
	battery?: BeszelBatteryData | null;
}

export interface BeszelSystemStatsResponse {
	systemId: string;
	type: BeszelStatsType;
	generatedAt: string;
	points: BeszelStatsPoint[];
}

export interface BeszelMonitorStatsPoint {
	createdAt: string;
	monitorId: string;
	avgMs: number | null;
	minMs: number | null;
	maxMs: number | null;
	lossPercent: number | null;
}

export interface BeszelMonitorStatsResponse {
	systemId: string;
	type: BeszelStatsType;
	generatedAt: string;
	points: BeszelMonitorStatsPoint[];
}

export function fetchBeszelSnapshot(signal?: AbortSignal): Promise<BeszelSnapshot> {
	return http.get<BeszelSnapshot>('/snapshot', { signal });
}

export function fetchBeszelSystemStats(
	systemId: string,
	type: BeszelStatsType = '1m',
	limit = 60,
	signal?: AbortSignal
): Promise<BeszelSystemStatsResponse> {
	return http.get<BeszelSystemStatsResponse>(`/systems/${encodeURIComponent(systemId)}/stats`, {
		params: { type, limit },
		signal
	});
}

export function fetchBeszelMonitorStats(
	systemId: string,
	type: BeszelStatsType = '1m',
	limit = 240,
	signal?: AbortSignal
): Promise<BeszelMonitorStatsResponse> {
	return http.get<BeszelMonitorStatsResponse>(
		`/systems/${encodeURIComponent(systemId)}/monitors/stats`,
		{ params: { type, limit }, signal }
	);
}

function isPlainObject(value: unknown): value is Record<string, unknown> {
	return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function applyNestedOp(target: Record<string, unknown>, op: BeszelNestedOp): void {
	const [path] = op;
	if (!Array.isArray(path) || path.length === 0) return;

	let cursor: Record<string, unknown> = target;
	for (let i = 0; i < path.length - 1; i++) {
		const segment = path[i];
		if (segment === '__proto__' || segment === 'constructor' || segment === 'prototype') return;
		const existing = cursor[segment];
		const next = isPlainObject(existing) ? { ...existing } : {};
		cursor[segment] = next;
		cursor = next;
	}

	const leaf = path[path.length - 1];
	if (leaf === '__proto__' || leaf === 'constructor' || leaf === 'prototype') return;
	if (op.length === 1) {
		delete cursor[leaf];
	} else {
		cursor[leaf] = op[1];
	}
}

export function applyBeszelPatch(
	previous: BeszelSnapshot,
	patch: BeszelPatchEvent
): BeszelSnapshot {
	const removedSet = new Set(patch.removed);
	const byId = new Map<string, BeszelNode>();
	const defaultOrder: string[] = [];

	for (const node of previous.nodes) {
		if (removedSet.has(node.id)) continue;
		byId.set(node.id, node);
		defaultOrder.push(node.id);
	}

	for (const item of patch.upsert) {
		const existing = byId.get(item.id);
		const next: Record<string, unknown> = existing
			? { ...(existing as unknown as Record<string, unknown>) }
			: { id: item.id };

		for (const key of item.unset) {
			if (key === '__proto__' || key === 'constructor' || key === 'prototype') continue;
			delete next[key];
		}

		for (const [key, value] of Object.entries(item.fields)) {
			if (key === '__proto__' || key === 'constructor' || key === 'prototype') continue;
			next[key] = value;
		}

		if (item.nested) {
			for (const op of item.nested) {
				applyNestedOp(next, op);
			}
		}

		byId.set(item.id, next as unknown as BeszelNode);
		if (!existing) {
			defaultOrder.push(item.id);
		}
	}

	const finalOrder = patch.order ?? defaultOrder;
	const nodes: BeszelNode[] = [];
	const seen = new Set<string>();
	for (const id of finalOrder) {
		const node = byId.get(id);
		if (node && !seen.has(id)) {
			nodes.push(node);
			seen.add(id);
		}
	}
	for (const [id, node] of byId) {
		if (!seen.has(id)) {
			nodes.push(node);
		}
	}

	return {
		generatedAt: patch.generatedAt,
		nodes
	};
}
