<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import Tabs from '#lib/components/Tabs.svelte';
	import LazyMetricChart from '#lib/components/charts/LazyMetricChart.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import type { MetricChartType } from '#lib/components/charts/metric-chart.js';
	import type { TabItem } from '#lib/components/tabs.js';
	import SystemSection from './SystemSection.svelte';
	import ChartLegend from '#lib/components/charts/ChartLegend.svelte';
	import CpuCoreGrid from './CpuCoreGrid.svelte';
	import { appState, appStore, t } from '#lib';
	import {
		formatBytes,
		formatCount,
		formatMs,
		formatPercent,
		formatRate
	} from '#lib/utils/format.js';
	import {
		computeSeriesSummaries,
		type ChartConfig,
		type CoreHistorySample,
		type YScaleMode
	} from '#lib/utils/system-detail.js';

	interface Props {
		metricTabs: TabItem[];
		activeMetric: string;
		onMetricChange: (id: string) => void;
		rangeTabs: TabItem[];
		selectedRange: string;
		onRangeChange: (id: string) => void;
		chartConfig: ChartConfig;
		timestamps: number[];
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

	const summaries = $derived(
		showingCoreGrid ? [] : computeSeriesSummaries(chartConfig.series, hiddenSeries)
	);

	function formatSummaryVal(val: number): string {
		if (chartConfig.format === 'percent') return formatPercent(val);
		if (chartConfig.format === 'bytes') return formatBytes(val);
		if (chartConfig.format === 'rate') return formatRate(val);
		if (chartConfig.format === 'ms') return formatMs(val);
		if (chartConfig.format === 'temp') return `${val.toFixed(1)} °C`;
		if (chartConfig.format === 'count') return formatCount(val);
		return val.toFixed(2);
	}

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

<SystemSection title={t('system.historicalCharts')} ariaLabel={t('system.historicalCharts')}>
	<div class="chart-layout">
		<div class="chart-tabs">
			<div class="chart-tabs__metrics">
				<Tabs
					items={metricTabs}
					value={activeMetric}
					onChange={onMetricChange}
					ariaLabel={t('system.metricChartView')}
				/>
			</div>

			<div class="chart-tabs__range">
				<Tabs
					items={rangeTabs}
					value={selectedRange}
					onChange={onRangeChange}
					ariaLabel={t('system.timeRange')}
				/>
			</div>
		</div>

		<div class="chart-panel">
			{#if error}
				<div class="chart-error">
					<p>{error}</p>
					<button type="button" onclick={onRetry}>{t('common.retry')}</button>
				</div>
			{:else if showingCoreGrid}
				<CpuCoreGrid samples={coreSamples} {coreCount} {height} {yScale} {liveWindowSeconds} />
			{:else}
				<div class="chart-body {loading ? 'is-loading' : ''}" style="height: {height}px;">
					{#if timestamps.length > 0}
						<LazyMetricChart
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
					{:else if initialLoading}
						<div class="chart-empty"><LoadingIndicator label={t('system.loadingChart')} /></div>
					{:else}
						<div class="chart-empty">{t('system.noHistory')}</div>
					{/if}
				</div>
			{/if}

			{#if !initialLoading && !error}
				<ChartLegend series={chartConfig.series} hidden={hiddenSeries} onToggle={toggleSeries}>
					{#if loading}
						<LoadingIndicator label={t('system.loadingChart')} />
					{/if}
					{#if canShowCoreGrid}
						<div class="segmented" role="group" aria-label={t('system.cpuDetails')}>
							<button
								type="button"
								class="segmented__btn"
								aria-pressed={cpuViewMode === 'overall'}
								onclick={() => appStore.getState().setCpuViewMode('overall')}
							>
								{t('system.cpuOverall')}
							</button>
							<button
								type="button"
								class="segmented__btn"
								aria-pressed={cpuViewMode === 'cores'}
								onclick={() => appStore.getState().setCpuViewMode('cores')}
							>
								{t('system.cpuPerCore')}
							</button>
						</div>
					{/if}
					{#if !showingCoreGrid}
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
					{/if}
					<div class="segmented" role="group" aria-label={t('system.yAxisScale')}>
						<button
							type="button"
							class="segmented__btn"
							aria-pressed={yScale === 'zero'}
							onclick={() => onYScaleChange('zero')}
						>
							{t('system.zeroBased')}
						</button>
						<button
							type="button"
							class="segmented__btn"
							aria-pressed={yScale === 'auto'}
							onclick={() => onYScaleChange('auto')}
						>
							{t('system.auto')}
						</button>
					</div>
				</ChartLegend>

				{#if summaries.length > 0 && !showingCoreGrid}
					<div class="chart-summaries">
						{#each summaries as item (item.label)}
							<div class="chart-summary">
								{#if summaries.length > 1}
									<span class="chart-summary__name">
										<span class="chart-legend__swatch" style="background-color: {item.color};"
										></span>
										<span>{item.label}</span>
									</span>
								{/if}
								<span class="chart-summary__stats">
									<span class="chart-summary__stat">
										{t('system.statMin')}
										<span class="chart-summary__value">{formatSummaryVal(item.min)}</span>
									</span>
									<span class="chart-summary__stat">
										{t('system.statAvg')}
										<span class="chart-summary__value">{formatSummaryVal(item.avg)}</span>
									</span>
									<span class="chart-summary__stat">
										{t('system.statMax')}
										<span class="chart-summary__value">{formatSummaryVal(item.max)}</span>
									</span>
								</span>
							</div>
						{/each}
					</div>
				{/if}
			{/if}
		</div>
	</div>
</SystemSection>
