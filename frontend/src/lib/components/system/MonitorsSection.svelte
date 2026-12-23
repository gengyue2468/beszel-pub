<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { Reload } from 'svelte-radix';
	import { SkeletonBox } from 'skullet/svelte';
	import MetricChart from '#lib/components/MetricChart.svelte';
	import type { MetricChartType } from '#lib/components/metric-chart.js';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import type { TabItem } from '#lib/ui/tabs/tabs-motion.js';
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
	<div class="rounded-md border border-line-subtle bg-surface-secondary/25 px-3 pt-2 pb-2.5">
		<div class="mb-2 flex items-center justify-end border-b border-line-subtle">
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
			<div class="flex h-44 flex-col items-center justify-center gap-2 text-center text-xs">
				<span class="text-ink-muted">{error}</span>
				<button
					type="button"
					onclick={onRetry}
					class="inline-flex items-center gap-1.5 rounded border border-line px-2 py-0.5 text-xs text-ink-secondary hover:bg-surface-hover hover:text-ink"
				>
					<Reload class="size-3" />
					{t('common.retry')}
				</button>
			</div>
		{:else if loading && chart.timestamps.length === 0}
			<SkeletonBox width="100%" height="240px" radius="4px" />
			<div
				class="mt-2.5 flex items-center justify-between gap-2 border-t border-line-subtle px-1 pt-2"
			>
				<div class="flex items-center gap-3">
					<SkeletonBox width="72px" height="12px" radius="3px" />
					<SkeletonBox width="84px" height="12px" radius="3px" />
				</div>
				<SkeletonBox width="60px" height="18px" radius="4px" />
			</div>
		{:else if chart.timestamps.length > 0 && chart.series.length > 0}
			<div class="transition-opacity duration-150 {loading ? 'opacity-60' : 'opacity-100'}">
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
				<span class="shrink-0 font-num whitespace-nowrap tabular-nums">
					{t('common.samples', { count: chart.timestamps.length })}
				</span>
				<div
					role="group"
					aria-label={t('system.chartStyle')}
					class="inline-flex shrink-0 items-center rounded border border-line-subtle bg-surface p-0.5"
				>
					<button
						type="button"
						onclick={() => (chartType = 'line')}
						aria-pressed={chartType === 'line'}
						class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {chartType ===
						'line'
							? 'bg-accent-soft font-medium text-accent'
							: 'text-ink-muted hover:text-ink'}"
					>
						{t('system.chartLine')}
					</button>
					<button
						type="button"
						onclick={() => (chartType = 'bar')}
						aria-pressed={chartType === 'bar'}
						class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {chartType ===
						'bar'
							? 'bg-accent-soft font-medium text-accent'
							: 'text-ink-muted hover:text-ink'}"
					>
						{t('system.chartBar')}
					</button>
				</div>
			</ChartLegend>

			{#if summaries.length > 0}
				<div
					class="mt-2 flex flex-wrap items-center gap-x-5 gap-y-1.5 border-t border-line-subtle px-1 pt-2 text-[11px]"
				>
					{#each summaries as item (item.label)}
						<div class="inline-flex flex-wrap items-center gap-x-2.5 gap-y-0.5">
							{#if summaries.length > 1}
								<span class="inline-flex items-center gap-1.5 text-ink-muted">
									<span
										class="inline-block h-2 w-0.5 shrink-0 rounded-full"
										style="background-color: {item.color};"
									></span>
									<span class="max-w-36 truncate">{item.label}</span>
								</span>
							{/if}
							<span class="inline-flex items-center gap-2.5 font-num tabular-nums">
								<span class="text-ink-muted">
									{t('system.statMin')}
									<span class="font-medium text-ink">{formatMs(item.min)}</span>
								</span>
								<span class="text-ink-muted">
									{t('system.statAvg')}
									<span class="font-medium text-ink">{formatMs(item.avg)}</span>
								</span>
								<span class="text-ink-muted">
									{t('system.statMax')}
									<span class="font-medium text-ink">{formatMs(item.max)}</span>
								</span>
							</span>
						</div>
					{/each}
				</div>
			{/if}
		{:else}
			<div class="flex h-44 items-center justify-center text-xs text-ink-muted">
				{t('system.noHistory')}
			</div>
		{/if}
	</div>

	<div class="overflow-hidden rounded-md border border-line-subtle">
		<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
			<table class="w-full border-collapse text-xs">
				<thead>
					<tr class="border-b border-line-subtle text-[11px] text-ink-muted">
						<th class="px-3.5 py-2 text-left font-medium whitespace-nowrap">
							{t('common.target')}
						</th>
						<th class="px-2.5 py-2 text-left font-medium whitespace-nowrap">
							{t('common.protocol')}
						</th>
						<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
							{t('common.latency')}
						</th>
						<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
							{selectedRange === '1m'
								? t('common.oneHourAvg')
								: t('monitors.rangeAvg', { range: rangeLabel })}
						</th>
						<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
							{selectedRange === '1m'
								? t('common.oneHourMinMax')
								: t('monitors.rangeMinMax', { range: rangeLabel })}
						</th>
						<th class="px-3.5 py-2 text-right font-medium whitespace-nowrap">
							{selectedRange === '1m'
								? t('common.oneHourLoss')
								: t('monitors.rangeLoss', { range: rangeLabel })}
						</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-line-subtle">
					{#each node.monitors as mon (mon.id)}
						{@const win =
							selectedRange === '1m' ? null : (windowStatsByMonitor.get(mon.id) ?? null)}
						{@const avgVal = win ? win.avgMs : mon.averageResponseMs1h}
						{@const minVal = win ? win.minMs : mon.minimumResponseMs1h}
						{@const maxVal = win ? win.maxMs : mon.maximumResponseMs1h}
						{@const lossVal = win ? win.lossPct : mon.packetLossPercent1h}
						<tr class="hover:bg-surface-secondary">
							<td class="px-3.5 py-2 font-medium whitespace-nowrap text-ink">
								<a
									href={`/monitors/${encodeURIComponent(mon.target || mon.id)}`}
									class="whitespace-nowrap hover:underline"
								>
									{mon.target || mon.id}
								</a>
							</td>
							<td
								class="px-2.5 py-2 font-mono text-[11px] whitespace-nowrap text-ink-muted uppercase"
							>
								<Tooltip
									text={mon.intervalSeconds
										? t('monitors.intervalTooltip', { seconds: mon.intervalSeconds })
										: ''}
									side="top"
								>
									{#snippet trigger({ props })}
										<span {...props}>
											{mon.protocol ?? '—'}{#if mon.port}:{mon.port}{/if}
										</span>
									{/snippet}
								</Tooltip>
							</td>
							<td class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink tabular-nums">
								{formatMs(mon.responseMs)}
							</td>
							<td
								class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
							>
								{formatMs(avgVal)}
							</td>
							<td
								class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
							>
								{formatMs(minVal)} / {formatMs(maxVal)}
							</td>
							<td class="px-3.5 py-2 text-right font-num whitespace-nowrap tabular-nums">
								<span
									class="inline-flex rounded-sm px-1.5 py-0.5 {lossVal && lossVal > 0
										? 'bg-status-warn-bg text-status-warn'
										: 'text-ink-secondary'}"
								>
									{formatPercent(lossVal)}
								</span>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</div>
</SystemSection>
