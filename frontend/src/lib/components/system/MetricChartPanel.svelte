<script lang="ts">
	import { Reload } from 'svelte-radix';
	import { Skeleton } from 'skullet/svelte';
	import Tabs from '#lib/components/Tabs.svelte';
	import MetricChart from '#lib/components/MetricChart.svelte';
	import type { TabItem } from '#lib/components/tabs-motion.js';
	import ChartLegend from './ChartLegend.svelte';
	import { t } from '#lib';
	import type { ChartConfig, YScaleMode } from '#lib/utils/system-detail.js';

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
		onYScaleChange
	}: Props = $props();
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
							{height}
							{yScale}
							yMax={chartConfig.yMax ?? null}
						/>
					{:else if !initialLoading}
						<div class="flex h-full items-center justify-center text-xs text-ink-muted">
							{t('system.noHistory')}
						</div>
					{:else}
						<div class="skullet-block h-full w-full rounded"></div>
					{/if}
				</div>
			</Skeleton>

			<ChartLegend series={chartConfig.series}>
				<span class="font-num tabular-nums">
					{t('common.samples', { count: sampleCount })}
				</span>
				<div
					role="group"
					aria-label={t('system.yAxisScale')}
					class="inline-flex items-center rounded border border-line-subtle bg-surface p-0.5"
				>
					<button
						type="button"
						onclick={() => onYScaleChange('zero')}
						aria-pressed={yScale === 'zero'}
						class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none transition-colors {yScale ===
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
						class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none transition-colors {yScale ===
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
