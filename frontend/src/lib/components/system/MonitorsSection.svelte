<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import MetricChart from '#lib/components/MetricChart.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import type { MetricChartType } from '#lib/components/metric-chart.js';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import type { TabItem } from '#lib/ui/tabs/tabs.js';
	import ChartLegend from './ChartLegend.svelte';
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelMonitorStatsPoint, type BeszelNode, type BeszelStatsType } from '#lib';
	import { formatMs, formatPercent } from '#lib/utils/format.js';
	import {
		computeSeriesSummaries,
		type MonitorChart,
		type YScaleMode
	} from '#lib/utils/system-detail.js';

	interface Props {
		node: BeszelNode;
		chart: MonitorChart;
		statsPoints?: BeszelMonitorStatsPoint[];
		rangeTabs: TabItem[];
		selectedRange: BeszelStatsType;
		onRangeChange: (next: BeszelStatsType) => void;
		loading: boolean;
		error: string | null;
		onRetry: () => void;
		yScale: YScaleMode;
	}

	let {
		node,
		chart,
		statsPoints = [],
		rangeTabs,
		selectedRange,
		onRangeChange,
		loading,
		error,
		onRetry,
		yScale
	}: Props = $props();

	const nodeId = $derived(node.id);
	const hiddenSeries = new SvelteSet<string>();
	let chartType = $state<MetricChartType>('line');

	$effect(() => {
		void nodeId;
		hiddenSeries.clear();
	});

	function toggleSeries(label: string) {
		if (hiddenSeries.has(label)) {
			hiddenSeries.delete(label);
			return;
		}
		const visibleCount = chart.series.filter((s) => !hiddenSeries.has(s.label)).length;
		if (visibleCount <= 1) {
			hiddenSeries.clear();
			return;
		}
		hiddenSeries.add(label);
	}

	const rangeLabel = $derived(rangeTabs.find((tab) => tab.id === selectedRange)?.label ?? '1h');

	interface WindowMonitorStats {
		avgMs: number | null;
		minMs: number | null;
		maxMs: number | null;
		lossPct: number | null;
	}

	const windowStatsByMonitor = $derived.by(() => {
		const map = new Map<string, WindowMonitorStats>();
		if (statsPoints.length === 0) return map;

		const buckets = new Map<string, BeszelMonitorStatsPoint[]>();
		for (const pt of statsPoints) {
			const list = buckets.get(pt.monitorId);
			if (list) list.push(pt);
			else buckets.set(pt.monitorId, [pt]);
		}

		for (const [monId, list] of buckets) {
			let sumAvg = 0;
			let countAvg = 0;
			let minVal = Infinity;
			let maxVal = -Infinity;
			let sumLoss = 0;
			let countLoss = 0;

			for (const pt of list) {
				const avg = pt.avgMs ?? pt.minMs;
				if (avg !== null && !Number.isNaN(avg)) {
					sumAvg += avg;
					countAvg++;
				}
				const lo = pt.minMs ?? pt.avgMs;
				if (lo !== null && !Number.isNaN(lo) && lo < minVal) minVal = lo;
				const hi = pt.maxMs ?? pt.avgMs;
				if (hi !== null && !Number.isNaN(hi) && hi > maxVal) maxVal = hi;
				if (pt.lossPercent !== null && !Number.isNaN(pt.lossPercent)) {
					sumLoss += pt.lossPercent;
					countLoss++;
				}
			}

			map.set(monId, {
				avgMs: countAvg > 0 ? sumAvg / countAvg : null,
				minMs: minVal !== Infinity ? minVal : null,
				maxMs: maxVal !== -Infinity ? maxVal : null,
				lossPct: countLoss > 0 ? sumLoss / countLoss : null
			});
		}
		return map;
	});

	const summaries = $derived(computeSeriesSummaries(chart.series, hiddenSeries));
</script>

<SystemSection id="monitors" title={t('monitors.title')}>
	<div class="chart-panel">
		<div class="monitor-range-row">
			<Tabs
				items={rangeTabs}
				value={selectedRange}
				onChange={(id) => onRangeChange(id as BeszelStatsType)}
				ariaLabel={t('system.timeRange')}
				bordered={false}
				compact
			/>
		</div>

		{#if error && chart.timestamps.length === 0}
			<div class="chart-error">
				<span>{error}</span>
				<button type="button" class="p-button is-small" onclick={onRetry}>
					{t('common.retry')}
				</button>
			</div>
		{:else if loading && chart.timestamps.length === 0}
			<div class="chart-empty"><LoadingIndicator label={t('system.loadingChart')} /></div>
		{:else if chart.timestamps.length > 0 && chart.series.length > 0}
			<div class="chart-body {loading ? 'is-loading' : ''}">
				<MetricChart
					timestamps={chart.timestamps}
					series={chart.series}
					format="ms"
					{chartType}
					height={240}
					{yScale}
					{hiddenSeries}
				/>
			</div>
			<ChartLegend series={chart.series} hidden={hiddenSeries} onToggle={toggleSeries}>
				{#if loading}
					<LoadingIndicator label={t('system.loadingChart')} />
				{:else}
					<span class="chart-meta">{t('common.samples', { count: chart.timestamps.length })}</span>
				{/if}
				<div class="segmented" role="group" aria-label={t('system.chartStyle')}>
					<button
						type="button"
						class="segmented__btn"
						aria-pressed={chartType === 'line'}
						onclick={() => (chartType = 'line')}
					>
						{t('system.chartLine')}
					</button>
					<button
						type="button"
						class="segmented__btn"
						aria-pressed={chartType === 'bar'}
						onclick={() => (chartType = 'bar')}
					>
						{t('system.chartBar')}
					</button>
				</div>
			</ChartLegend>

			{#if summaries.length > 0}
				<div class="chart-summaries">
					{#each summaries as item (item.label)}
						<div class="chart-summary">
							{#if summaries.length > 1}
								<span class="chart-summary__name">
									<span class="chart-legend__swatch" style="background-color: {item.color};"></span>
									<span
										style="max-width:9rem;overflow:hidden;text-overflow:ellipsis;white-space:nowrap"
									>
										{item.label}
									</span>
								</span>
							{/if}
							<span class="chart-summary__stats">
								<span class="chart-summary__stat">
									{t('system.statMin')}
									<span class="chart-summary__value">{formatMs(item.min)}</span>
								</span>
								<span class="chart-summary__stat">
									{t('system.statAvg')}
									<span class="chart-summary__value">{formatMs(item.avg)}</span>
								</span>
								<span class="chart-summary__stat">
									{t('system.statMax')}
									<span class="chart-summary__value">{formatMs(item.max)}</span>
								</span>
							</span>
						</div>
					{/each}
				</div>
			{/if}
		{:else}
			<div class="chart-empty">{t('system.noHistory')}</div>
		{/if}
	</div>

	<div class="card card--flush">
		<div class="table-wrap">
			<table class="data-table">
				<thead>
					<tr>
						<th scope="col">{t('common.target')}</th>
						<th scope="col">{t('common.protocol')}</th>
						<th scope="col" class="is-right">{t('common.latency')}</th>
						<th scope="col" class="is-right">
							{selectedRange === '1m'
								? t('common.oneHourAvg')
								: t('monitors.rangeAvg', { range: rangeLabel })}
						</th>
						<th scope="col" class="is-right">
							{selectedRange === '1m'
								? t('common.oneHourMinMax')
								: t('monitors.rangeMinMax', { range: rangeLabel })}
						</th>
						<th scope="col" class="is-right">
							{selectedRange === '1m'
								? t('common.oneHourLoss')
								: t('monitors.rangeLoss', { range: rangeLabel })}
						</th>
					</tr>
				</thead>
				<tbody>
					{#each node.monitors as mon (mon.id)}
						{@const win =
							selectedRange === '1m' ? null : (windowStatsByMonitor.get(mon.id) ?? null)}
						{@const avgVal = win ? win.avgMs : mon.averageResponseMs1h}
						{@const minVal = win ? win.minMs : mon.minimumResponseMs1h}
						{@const maxVal = win ? win.maxMs : mon.maximumResponseMs1h}
						{@const lossVal = win ? win.lossPct : mon.packetLossPercent1h}
						<tr>
							<td>
								<a
									href={`/monitors/${encodeURIComponent(mon.target || mon.id)}`}
									class="link-strong"
								>
									{mon.target || mon.id}
								</a>
							</td>
							<td>
								<span
									class="mono-muted"
									title={mon.intervalSeconds
										? t('monitors.intervalTooltip', { seconds: mon.intervalSeconds })
										: undefined}
								>
									{mon.protocol ?? '—'}{#if mon.port}:{mon.port}{/if}
								</span>
							</td>
							<td class="is-right font-num">{formatMs(mon.responseMs)}</td>
							<td class="is-right font-num u-muted">{formatMs(avgVal)}</td>
							<td class="is-right font-num u-muted">{formatMs(minVal)} / {formatMs(maxVal)}</td>
							<td class="is-right font-num">
								{#if lossVal && lossVal > 0}
									<span class="p-badge tone-warn">{formatPercent(lossVal)}</span>
								{:else}
									<span class="u-muted">{formatPercent(lossVal)}</span>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</div>
</SystemSection>
