<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { Reload } from 'svelte-radix';
	import { Skeleton } from 'skullet/svelte';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import MetricChart from '#lib/components/MetricChart.svelte';
	import type { MetricChartType } from '#lib/components/metric-chart.js';
	import type { TabItem } from '#lib/ui/tabs/tabs-motion.js';
	import ChartLegend from './ChartLegend.svelte';
	import CpuCoreGrid from './CpuCoreGrid.svelte';
	import { appState, appStore, t } from '#lib';
	import type { ChartConfig, CoreHistorySample, YScaleMode } from '#lib/utils/system-detail.js';

	interface Props {
		metricTabs: TabItem[];
		activeMetric: string;
		onMetricChange: (id: string) => void;
		rangeTabs: TabItem[];
		selectedRange: string;
		onRangeChange: (id: string) => void;
		chartConfig: ChartConfig;
		timestamps: number[];
		sampleCount: number;
		loading: boolean;
		initialLoading: boolean;
		error: string | null;
		onRetry: () => void;
		height: number;
		yScale: YScaleMode;
		onYScaleChange: (scale: YScaleMode) => void;
		liveWindowSeconds?: number | null;
		coreSamples?: CoreHistorySample[];
		coreCount?: number;
	}

	let {
		metricTabs,
		activeMetric,
		onMetricChange,
		rangeTabs,
		selectedRange,
		onRangeChange,
		chartConfig,
		timestamps,
		sampleCount,
		loading,
		initialLoading,
		error,
		onRetry,
		height,
		yScale,
		onYScaleChange,
		liveWindowSeconds = null,
		coreSamples = [],
		coreCount = 0
	}: Props = $props();

	const cpuViewMode = $derived(appState.state.cpuViewMode);
	const canShowCoreGrid = $derived(
		activeMetric === 'cpu' && coreCount > 0 && coreSamples.length > 0
	);
	const showingCoreGrid = $derived(canShowCoreGrid && cpuViewMode === 'cores');
	let chartType = $state<MetricChartType>('line');

	const hiddenSeries = new SvelteSet<string>();

	$effect(() => {
		void activeMetric;
		hiddenSeries.clear();
	});

	function toggleSeries(label: string) {
		if (hiddenSeries.has(label)) {
			hiddenSeries.delete(label);
			return;
		}
		const visibleCount = chartConfig.series.filter((s) => !hiddenSeries.has(s.label)).length;
		if (visibleCount <= 1) {
			hiddenSeries.clear();
			return;
		}
		hiddenSeries.add(label);
	}
</script>

<section class="space-y-3" aria-label={t('system.historicalCharts')}>
	<div
		class="flex flex-col gap-1.5 border-b border-line-subtle sm:flex-row sm:items-center sm:justify-between sm:gap-4"
	>
		<Tabs
			items={metricTabs}
			value={activeMetric}
			onChange={onMetricChange}
			ariaLabel={t('system.metricChartView')}
			bordered={false}
		/>

		<Tabs
			items={rangeTabs}
			value={selectedRange}
			onChange={onRangeChange}
			ariaLabel={t('system.timeRange')}
			bordered={false}
			compact
		/>
	</div>

	<div class="rounded-md border border-line-subtle bg-surface-secondary/25 px-3 pt-3 pb-2.5">
		{#if error}
			<div class="flex h-72 flex-col items-center justify-center gap-2.5 text-center">
				<p class="text-xs text-status-error">{error}</p>
				<button
					type="button"
					onclick={onRetry}
					class="inline-flex items-center gap-1.5 rounded border border-line px-2.5 py-1 text-xs text-ink-secondary hover:bg-surface-hover hover:text-ink"
				>
					<Reload class="size-3" />
					{t('common.retry')}
				</button>
			</div>
		{:else}
			<Skeleton id="system-chart" loading={initialLoading} label={t('system.loadingChart')}>
				{#if showingCoreGrid}
					<CpuCoreGrid samples={coreSamples} {coreCount} {height} {yScale} {liveWindowSeconds} />
				{:else}
					<div
						class="relative w-full overflow-hidden transition-opacity duration-150 {loading
							? 'opacity-60'
							: 'opacity-100'}"
						style="height: {height}px;"
					>
						{#if timestamps.length > 0}
							<MetricChart
								{timestamps}
								series={chartConfig.series}
								format={chartConfig.format}
								{chartType}
								{height}
								{yScale}
								yMax={chartConfig.yMax ?? null}
								{liveWindowSeconds}
								{hiddenSeries}
							/>
						{:else if !initialLoading}
							<div class="flex h-full items-center justify-center text-xs text-ink-muted">
								{t('system.noHistory')}
							</div>
						{:else}
							<div class="skullet-block h-full w-full rounded"></div>
						{/if}
					</div>
				{/if}
			</Skeleton>

			<ChartLegend series={chartConfig.series} hidden={hiddenSeries} onToggle={toggleSeries}>
				<span class="shrink-0 font-num whitespace-nowrap tabular-nums">
					{t('common.samples', { count: sampleCount })}
				</span>
				{#if canShowCoreGrid}
					<div
						role="group"
						aria-label={t('system.cpuDetails')}
						class="inline-flex shrink-0 items-center rounded border border-line-subtle bg-surface p-0.5"
					>
						<button
							type="button"
							onclick={() => appStore.getState().setCpuViewMode('overall')}
							aria-pressed={cpuViewMode === 'overall'}
							class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {cpuViewMode ===
							'overall'
								? 'bg-accent-soft font-medium text-accent'
								: 'text-ink-muted hover:text-ink'}"
						>
							{t('system.cpuOverall')}
						</button>
						<button
							type="button"
							onclick={() => appStore.getState().setCpuViewMode('cores')}
							aria-pressed={cpuViewMode === 'cores'}
							class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {cpuViewMode ===
							'cores'
								? 'bg-accent-soft font-medium text-accent'
								: 'text-ink-muted hover:text-ink'}"
						>
							{t('system.cpuPerCore')}
						</button>
					</div>
				{/if}
				{#if !showingCoreGrid}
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
				{/if}
				<div
					role="group"
					aria-label={t('system.yAxisScale')}
					class="inline-flex shrink-0 items-center rounded border border-line-subtle bg-surface p-0.5"
				>
					<button
						type="button"
						onclick={() => onYScaleChange('zero')}
						aria-pressed={yScale === 'zero'}
						class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {yScale ===
						'zero'
							? 'bg-accent-soft font-medium text-accent'
							: 'text-ink-muted hover:text-ink'}"
					>
						{t('system.zeroBased')}
					</button>
					<button
						type="button"
						onclick={() => onYScaleChange('auto')}
						aria-pressed={yScale === 'auto'}
						class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {yScale ===
						'auto'
							? 'bg-accent-soft font-medium text-accent'
							: 'text-ink-muted hover:text-ink'}"
					>
						{t('system.auto')}
					</button>
				</div>
			</ChartLegend>
		{/if}
	</div>
</section>
