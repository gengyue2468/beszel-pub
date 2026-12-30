import type {
	BeszelMonitorStatsPoint,
	BeszelMonitorStatsResponse,
	BeszelNode,
	BeszelStatsPoint,
	BeszelStatsType
} from '#lib/api/beszel.js';
import { chartColors, chartFill } from '#lib/components/charts/chart-colors.js';
import type { MetricChartFormat, MetricChartSeries } from '#lib/components/charts/metric-chart.js';
import type { TabItem } from '#lib/components/tabs.js';
import { t } from '#lib/stores/i18n.svelte.js';
import { formatBytes, formatCount, formatMs, formatPercent } from './format.js';

export type ChartMetricId =
	'cpu' | 'memory' | 'disk' | 'network' | 'diskio' | 'load' | 'temp' | 'gpu' | 'tcp';

export type ChartRangeId = 'live' | BeszelStatsType;

export type YScaleMode = 'zero' | 'auto';

export interface CoreHistorySample {
	ts: number;
	cores: Array<number | null>;
}

export const MONITOR_RANGE_TABS: Array<{ id: BeszelStatsType; label: string }> = [
	{ id: '1m', label: '1h' },
	{ id: '10m', label: '12h' },
	{ id: '20m', label: '24h' },
	{ id: '120m', label: '1w' },
	{ id: '480m', label: '30d' }
];

export const VALID_MONITOR_RANGES = new Set<string>(MONITOR_RANGE_TABS.map((r) => r.id));

export function buildRangeTabs(): Array<{ id: ChartRangeId; label: string }> {
	return [{ id: 'live', label: t('system.rangeLive') }, ...MONITOR_RANGE_TABS];
}

export const VALID_RANGES = new Set<string>(['live', '1m', '10m', '20m', '120m', '480m']);

export function nodeToStatsPoint(node: BeszelNode, createdAt: string): BeszelStatsPoint {
	return {
		createdAt,
		cpuPercent: node.cpuPercent,
		cpuCorePercents: node.cpuCorePercents ? [...node.cpuCorePercents] : null,
		memoryPercent: node.memoryPercent,
		memoryUsedBytes: node.memoryUsedBytes,
		memoryTotalBytes: node.memoryTotalBytes,
		memoryBuffCacheBytes: node.memoryBuffCacheBytes ?? null,
		diskPercent: node.diskPercent,
		diskUsedBytes: node.diskUsedBytes,
		diskTotalBytes: node.diskTotalBytes,
		inodesUsed: node.inodesUsed ?? null,
		inodesTotal: node.inodesTotal ?? null,
		swapUsedBytes: node.swapUsedBytes,
		swapTotalBytes: node.swapTotalBytes,
		swapIo: node.swapIo ?? null,
		loadAverage: node.loadAverage,
		network: node.network,
		diskIo: node.diskIo,
		tcpConnections: node.tcpConnections ?? null,
		temperaturesCelsius: node.temperaturesCelsius,
		gpus: node.gpus ?? null,
		battery: node.battery ?? null
	};
}

export interface ChartHistory {
	points: BeszelStatsPoint[];
	tempKeys: string[];
	gpuKeys: string[];
	hasSwapHistory: boolean;
	hasDiskHistory: boolean;
	hasInodeHistory: boolean;
	hasDiskIoHistory: boolean;
	hasLoadHistory: boolean;
	hasTcpHistory: boolean;
	fallbackSwapTotal: number | null;
}

export interface ChartConfig {
	format: MetricChartFormat;
	yMax?: number | null;
	series: MetricChartSeries[];
}

export interface MonitorChart {
	timestamps: number[];
	series: MetricChartSeries[];
}

export function buildChartHistory(
	node: BeszelNode | null,
	points: BeszelStatsPoint[]
): ChartHistory {
	const tempKeys = new Set<string>();
	const gpuKeys = new Set<string>();
	for (const point of points) {
		if (point.temperaturesCelsius) {
			for (const [key, value] of Object.entries(point.temperaturesCelsius)) {
				if (value !== null) tempKeys.add(key);
			}
		}
		if (point.gpus) {
			for (const [key, gpu] of Object.entries(point.gpus)) {
				if (
					gpu.usagePercent !== null ||
					(gpu.memoryUsedBytes !== null &&
						gpu.memoryTotalBytes !== null &&
						gpu.memoryTotalBytes > 0)
				) {
					gpuKeys.add(key);
				}
			}
		}
	}

	const fallbackSwapTotal =
		node?.swapTotalBytes && node.swapTotalBytes > 0 ? node.swapTotalBytes : null;

	return {
		points,
		tempKeys: [...tempKeys].sort(),
		gpuKeys: [...gpuKeys].sort(),
		fallbackSwapTotal,
		hasSwapHistory:
			fallbackSwapTotal !== null ||
			points.some(
				(point) =>
					(point.swapTotalBytes !== null && point.swapTotalBytes > 0) ||
					(point.swapUsedBytes !== null && point.swapUsedBytes > 0)
			),
		hasDiskHistory: points.some((point) => point.diskPercent !== null),
		hasInodeHistory: points.some(
			(point) =>
				point.inodesUsed !== null &&
				point.inodesUsed !== undefined &&
				point.inodesTotal !== null &&
				point.inodesTotal !== undefined &&
				point.inodesTotal > 0
		),
		hasDiskIoHistory: points.some(
			(point) =>
				point.diskIo !== null &&
				(point.diskIo.readBytesPerSecond !== null || point.diskIo.writeBytesPerSecond !== null)
		),
		hasTcpHistory: points.some(
			(point) =>
				point.tcpConnections &&
				(point.tcpConnections.established !== null || point.tcpConnections.timeWait !== null)
		),
		hasLoadHistory: points.some((point) => point.loadAverage !== null)
	};
}

export function buildMetricTabs(history: ChartHistory): TabItem[] {
	const tabs: TabItem[] = [
		{ id: 'cpu', label: t('system.cpu') },
		{ id: 'memory', label: t('system.memory') }
	];
	if (history.hasDiskHistory || history.hasInodeHistory) {
		tabs.push({ id: 'disk', label: t('system.disk') });
	}
	tabs.push({ id: 'network', label: t('system.network') });
	if (history.hasDiskIoHistory) tabs.push({ id: 'diskio', label: t('system.diskIo') });
	if (history.hasLoadHistory) tabs.push({ id: 'load', label: t('system.load') });
	if (history.hasTcpHistory) tabs.push({ id: 'tcp', label: t('system.tcpConnections') });
	if (history.tempKeys.length > 0) tabs.push({ id: 'temp', label: t('system.temp') });
	if (history.gpuKeys.length > 0) tabs.push({ id: 'gpu', label: t('system.gpu') });
	return tabs;
}

export function buildChartConfig(
	metric: ChartMetricId,
	node: BeszelNode | null,
	history: ChartHistory
): ChartConfig {
	const { points, tempKeys, gpuKeys, fallbackSwapTotal } = history;

	switch (metric) {
		case 'memory': {
			const memLegend =
				node && node.memoryUsedBytes !== null && node.memoryTotalBytes !== null
					? t('system.legendWithTotals', {
							label: t('system.memory'),
							used: formatBytes(node.memoryUsedBytes),
							total: formatBytes(node.memoryTotalBytes)
						})
					: t('system.memory');
			const series: MetricChartSeries[] = [
				{
					label: memLegend,
					color: chartColors.sage,
					fill: chartFill(chartColors.sage, 0.14),
					values: points.map((point) => point.memoryPercent),
					formatPoint: (idx) => {
						const point = points[idx];
						if (!point) return '—';
						if (point.memoryUsedBytes !== null && point.memoryPercent !== null) {
							return `${formatBytes(point.memoryUsedBytes)} / ${formatPercent(point.memoryPercent)}`;
						}
						return formatPercent(point.memoryPercent);
					}
				}
			];
			if (history.hasSwapHistory) {
				const swapLegend =
					node && node.swapTotalBytes !== null && node.swapTotalBytes > 0
						? t('system.legendWithTotals', {
								label: t('system.swap'),
								used: formatBytes(node.swapUsedBytes ?? 0),
								total: formatBytes(node.swapTotalBytes)
							})
						: t('system.swap');
				series.push({
					label: swapLegend,
					color: chartColors.ochre,
					fill: chartFill(chartColors.ochre, 0.08),
					values: points.map((point) => {
						const total =
							point.swapTotalBytes && point.swapTotalBytes > 0
								? point.swapTotalBytes
								: fallbackSwapTotal;
						if (!total) return null;
						return Math.max(0, Math.min(100, ((point.swapUsedBytes ?? 0) / total) * 100));
					}),
					formatPoint: (idx) => {
						const point = points[idx];
						if (!point) return '—';
						const total =
							point.swapTotalBytes && point.swapTotalBytes > 0
								? point.swapTotalBytes
								: fallbackSwapTotal;
						const used = point.swapUsedBytes ?? 0;
						if (total) {
							return `${formatBytes(used)} / ${formatPercent((used / total) * 100)}`;
						}
						return formatBytes(used);
					}
				});
			}
			return { format: 'percent', series };
		}
		case 'disk': {
			const diskLegend =
				node && node.diskUsedBytes !== null && node.diskTotalBytes !== null
					? t('system.legendWithTotals', {
							label: t('system.disk'),
							used: formatBytes(node.diskUsedBytes),
							total: formatBytes(node.diskTotalBytes)
						})
					: t('system.disk');
			const series: MetricChartSeries[] = [
				{
					label: diskLegend,
					color: chartColors.ochre,
					fill: chartFill(chartColors.ochre, 0.14),
					values: points.map((point) => point.diskPercent),
					formatPoint: (idx) => {
						const point = points[idx];
						if (!point) return '—';
						if (point.diskUsedBytes !== null && point.diskPercent !== null) {
							return `${formatBytes(point.diskUsedBytes)} / ${formatPercent(point.diskPercent)}`;
						}
						return formatPercent(point.diskPercent);
					}
				}
			];
			if (history.hasInodeHistory) {
				series.push({
					label: t('system.inodes'),
					color: chartColors.sage,
					values: points.map((point) => {
						if (
							point.inodesUsed === null ||
							point.inodesUsed === undefined ||
							point.inodesTotal === null ||
							point.inodesTotal === undefined ||
							point.inodesTotal <= 0
						) {
							return null;
						}
						return Math.max(0, Math.min(100, (point.inodesUsed / point.inodesTotal) * 100));
					}),
					formatPoint: (idx) => {
						const point = points[idx];
						if (!point || point.inodesUsed === null || point.inodesUsed === undefined) return '—';
						if (!point.inodesTotal || point.inodesTotal <= 0) return formatCount(point.inodesUsed);
						return `${formatCount(point.inodesUsed)} / ${formatCount(point.inodesTotal)} (${formatPercent((point.inodesUsed / point.inodesTotal) * 100)})`;
					}
				});
			}
			return {
				format: 'percent',
				series
			};
		}
		case 'network':
			return {
				format: 'rate',
				series: [
					{
						label: t('system.seriesRxDown'),
						color: chartColors.rust,
						fill: chartFill(chartColors.rust, 0.12),
						values: points.map((point) => point.network.rxBytesPerSecond)
					},
					{
						label: t('system.seriesTxUp'),
						color: chartColors.sage,
						fill: chartFill(chartColors.sage, 0.1),
						values: points.map((point) => point.network.txBytesPerSecond)
					}
				]
			};
		case 'diskio':
			return {
				format: 'rate',
				series: [
					{
						label: t('system.seriesRead'),
						color: chartColors.rust,
						fill: chartFill(chartColors.rust, 0.12),
						values: points.map((point) => point.diskIo?.readBytesPerSecond ?? null)
					},
					{
						label: t('system.seriesWrite'),
						color: chartColors.ochre,
						fill: chartFill(chartColors.ochre, 0.1),
						values: points.map((point) => point.diskIo?.writeBytesPerSecond ?? null)
					}
				]
			};
		case 'load':
			return {
				format: 'number',
				series: [
					{
						label: '1m',
						color: chartColors.rust,
						values: points.map((point) => point.loadAverage?.[0] ?? null)
					},
					{
						label: '5m',
						color: chartColors.sage,
						values: points.map((point) => point.loadAverage?.[1] ?? null)
					},
					{
						label: '15m',
						color: chartColors.ochre,
						values: points.map((point) => point.loadAverage?.[2] ?? null)
					}
				]
			};
		case 'tcp':
			return {
				format: 'count',
				series: [
					{
						label: t('system.tcpEstablished'),
						color: chartColors.slate,
						fill: chartFill(chartColors.slate, 0.12),
						values: points.map((point) => point.tcpConnections?.established ?? null)
					},
					{
						label: t('system.tcpTimeWait'),
						color: chartColors.ochre,
						values: points.map((point) => point.tcpConnections?.timeWait ?? null)
					},
					{
						label: t('system.tcpTotal'),
						color: chartColors.olive,
						values: points.map((point) => point.tcpConnections?.total ?? null)
					}
				]
			};
		case 'temp': {
			const palette = [
				chartColors.brick,
				chartColors.ochre,
				chartColors.rust,
				chartColors.sage,
				chartColors.plum
			];
			return {
				format: 'temp',
				series: tempKeys.slice(0, 5).map((key, idx) => ({
					label: key,
					color: palette[idx % palette.length],
					values: points.map((point) => point.temperaturesCelsius?.[key] ?? null)
				}))
			};
		}
		case 'gpu': {
			const utilPalette = [
				chartColors.plum,
				chartColors.rust,
				chartColors.sage,
				chartColors.ochre,
				chartColors.brick
			];
			const vramPalette = [
				chartColors.sage,
				chartColors.ochre,
				chartColors.clay,
				chartColors.rust,
				chartColors.olive
			];
			const series: MetricChartSeries[] = [];
			gpuKeys.slice(0, 4).forEach((key, idx) => {
				const name =
					node?.gpus?.[key]?.name ??
					points.find((p) => p.gpus?.[key]?.name)?.gpus?.[key]?.name ??
					`GPU ${key}`;
				const utilValues = points.map((point) => point.gpus?.[key]?.usagePercent ?? null);
				if (utilValues.some((v) => v !== null)) {
					series.push({
						label: name,
						color: utilPalette[idx % utilPalette.length],
						fill: gpuKeys.length === 1 ? chartFill(chartColors.plum, 0.14) : undefined,
						values: utilValues
					});
				}
				const vramValues = points.map((point) => {
					const g = point.gpus?.[key];
					if (!g || g.memoryUsedBytes === null || !g.memoryTotalBytes || g.memoryTotalBytes <= 0) {
						return null;
					}
					return Math.max(0, Math.min(100, (g.memoryUsedBytes / g.memoryTotalBytes) * 100));
				});
				if (vramValues.some((v) => v !== null)) {
					series.push({
						label: `${name} / ${t('system.vram')}`,
						color: vramPalette[idx % vramPalette.length],
						values: vramValues,
						formatPoint: (pIdx) => {
							const g = points[pIdx]?.gpus?.[key];
							const pct = vramValues[pIdx];
							if (pct === null || !g) return '—';
							return `${formatBytes(g.memoryUsedBytes)} / ${formatBytes(g.memoryTotalBytes)} (${formatPercent(pct)})`;
						}
					});
				}
			});
			return {
				format: 'percent',
				series
			};
		}
		default:
			return {
				format: 'percent',
				series: [
					{
						label: t('system.cpu'),
						color: chartColors.rust,
						fill: chartFill(chartColors.rust, 0.14),
						values: points.map((point) => point.cpuPercent)
					}
				]
			};
	}
}

export function buildMonitorChart(
	node: BeszelNode | null,
	response: BeszelMonitorStatsResponse | null
): MonitorChart {
	const rawPoints = response?.points ?? [];
	if (!node || rawPoints.length === 0) {
		return { timestamps: [], series: [] };
	}

	const timestamps = new Set<number>();
	const byMonitor = new Map<string, Map<number, BeszelMonitorStatsPoint>>();
	for (const point of rawPoints) {
		const ts = Math.floor(Date.parse(point.createdAt) / 1000);
		if (!Number.isFinite(ts)) continue;
		timestamps.add(ts);
		let bucket = byMonitor.get(point.monitorId);
		if (!bucket) {
			bucket = new Map<number, BeszelMonitorStatsPoint>();
			byMonitor.set(point.monitorId, bucket);
		}
		bucket.set(ts, point);
	}

	const timestampList = [...timestamps].sort((a, b) => a - b);
	const palette = [
		chartColors.rust,
		chartColors.sage,
		chartColors.ochre,
		chartColors.brick,
		chartColors.plum,
		chartColors.slate
	];
	const series: MetricChartSeries[] = [];

	node.monitors.forEach((monitor, idx) => {
		const bucket = byMonitor.get(monitor.id);
		if (!bucket || bucket.size === 0) return;
		const color = palette[idx % palette.length];
		const alignedPoints = timestampList.map((ts) => bucket.get(ts) ?? null);
		const label = monitor.name || monitor.target || monitor.id;
		series.push({
			label,
			color,
			values: alignedPoints.map((point) => point?.avgMs ?? point?.minMs ?? null),
			formatPoint: (idx) => {
				const point = alignedPoints[idx];
				if (!point) return '—';
				const main = formatMs(point.avgMs ?? point.minMs);
				if (point.lossPercent !== null && point.lossPercent > 0) {
					return `${main} (${t('system.pointLoss', { value: formatPercent(point.lossPercent) })})`;
				}
				return main;
			}
		});
	});

	return { timestamps: timestampList, series };
}

export function summarizeCpu(node: BeszelNode | null): string {
	if (!node) return '';
	const coresInfo =
		node.cores && node.threads
			? `${node.cores}C/${node.threads}T`
			: node.cores
				? `${node.cores}C`
				: '';
	const sockets = node.sockets && node.sockets > 1 ? `${node.sockets}x ` : '';
	if (node.cpuModel) {
		return `${sockets}${node.cpuModel}${coresInfo ? ` (${coresInfo})` : ''}`;
	}
	return coresInfo ? `${sockets}${coresInfo}` : '';
}

export function swapPercent(node: BeszelNode | null): number | null {
	if (!node) return null;
	if (
		node.swapPercent !== null &&
		node.swapPercent !== undefined &&
		Number.isFinite(node.swapPercent)
	) {
		return Math.max(0, Math.min(100, node.swapPercent));
	}
	if (!node.swapTotalBytes || node.swapTotalBytes <= 0) return null;
	const used = node.swapUsedBytes ?? 0;
	return Math.max(0, Math.min(100, (used / node.swapTotalBytes) * 100));
}

export function fsPercent(used: number | null, total: number | null): number | null {
	if (used === null || total === null || total <= 0) return null;
	return (used / total) * 100;
}

export interface SeriesSummary {
	label: string;
	color: string;
	min: number;
	avg: number;
	max: number;
}

export function computeSeriesSummaries(
	series: MetricChartSeries[],
	hidden?: ReadonlySet<string>
): SeriesSummary[] {
	const out: SeriesSummary[] = [];
	for (const s of series) {
		if (hidden?.has(s.label)) continue;
		let min = Infinity;
		let max = -Infinity;
		let sum = 0;
		let count = 0;
		for (const v of s.values) {
			if (v === null || Number.isNaN(v)) continue;
			if (v < min) min = v;
			if (v > max) max = v;
			sum += v;
			count++;
		}
		if (count > 0) {
			out.push({ label: s.label, color: s.color, min, avg: sum / count, max });
		}
	}
	return out;
}
