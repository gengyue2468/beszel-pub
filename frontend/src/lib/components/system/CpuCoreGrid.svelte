<script lang="ts">
	import { chartColors, chartFill } from '#lib/components/charts/chart-colors.js';
	import { SvelteSet } from 'svelte/reactivity';
	import LazyMetricChart from '#lib/components/charts/LazyMetricChart.svelte';
	import type { MetricChartSeries } from '#lib/components/charts/metric-chart.js';
	import { formatPercent } from '#lib/utils/format.js';
	import type { CoreHistorySample, YScaleMode } from '#lib/utils/system-detail.js';

	interface Props {
		samples: CoreHistorySample[];
		coreCount: number;
		height?: number;
		yScale?: YScaleMode;
		liveWindowSeconds?: number | null;
	}

	let {
		samples,
		coreCount,
		height = 320,
		yScale = 'zero',
		liveWindowSeconds = null
	}: Props = $props();

	let gridEl = $state<HTMLDivElement | null>(null);
	const visibleCores = new SvelteSet<number>();
	const virtualize = $derived(coreCount > 16);

	$effect(() => {
		const root = gridEl;
		const enabled = virtualize;
		void coreCount;
		if (!enabled || !root || typeof IntersectionObserver === 'undefined') {
			visibleCores.clear();
			return;
		}

		// Seed the first 16 cores immediately so the initial viewport paints without flash.
		for (let i = 0; i < Math.min(16, coreCount); i++) {
			visibleCores.add(i);
		}

		const io = new IntersectionObserver(
			(entries) => {
				for (const entry of entries) {
					const attr = (entry.target as HTMLElement).dataset.coreIdx;
					if (attr === undefined) continue;
					const idx = Number(attr);
					if (!Number.isInteger(idx)) continue;
					if (entry.isIntersecting) {
						visibleCores.add(idx);
					} else {
						visibleCores.delete(idx);
					}
				}
			},
			{ root, rootMargin: '120px 0px' }
		);

		const tiles = root.querySelectorAll<HTMLElement>('[data-core-idx]');
		for (const tile of tiles) io.observe(tile);

		return () => io.disconnect();
	});

	const dataCols = $derived(coreCount <= 1 ? '1' : coreCount <= 4 ? '2' : '4');

	const tileChartHeight = $derived.by(() => {
		if (coreCount <= 2) return Math.max(180, height - 30);
		if (coreCount <= 4) return 160;
		if (coreCount <= 8) return 140;
		return 120;
	});

	const compact = $derived(coreCount > 1);
	const timestamps = $derived(samples.map((s) => s.ts));

	const coreCharts = $derived.by<
		Array<{ idx: number; latest: number | null; series: MetricChartSeries[] }>
	>(() => {
		const result: Array<{ idx: number; latest: number | null; series: MetricChartSeries[] }> = [];
		for (let idx = 0; idx < coreCount; idx++) {
			const isActive = !virtualize || visibleCores.has(idx);
			let latest: number | null = null;
			for (let sIdx = samples.length - 1; sIdx >= 0; sIdx--) {
				const v = samples[sIdx].cores[idx] ?? null;
				if (v !== null && !Number.isNaN(v)) {
					latest = v;
					break;
				}
			}
			result.push({
				idx,
				latest,
				series: isActive
					? [
							{
								label: `C${idx}`,
								color: chartColors.rust,
								fill: chartFill(chartColors.rust, 0.14),
								values: samples.map((s) => s.cores[idx] ?? null)
							}
						]
					: []
			});
		}
		return result;
	});
</script>

<div bind:this={gridEl} class="core-chart-grid" class:is-virtual={virtualize} data-cols={dataCols}>
	{#each coreCharts as core (core.idx)}
		{@const isVisible = !virtualize || visibleCores.has(core.idx)}
		<div data-core-idx={core.idx} class="core-chart-tile">
			<div class="core-chart-tile__header">
				<span class="core-chart-tile__label">C{core.idx}</span>
				<span class="core-chart-tile__value">{formatPercent(core.latest)}</span>
			</div>
			<div class="core-chart-tile__body">
				{#if isVisible && core.series.length > 0}
					<LazyMetricChart
						{timestamps}
						series={core.series}
						format="percent"
						height={tileChartHeight}
						{yScale}
						{liveWindowSeconds}
						{compact}
					/>
				{:else}
					<div style="height: {tileChartHeight}px;"></div>
				{/if}
			</div>
		</div>
	{/each}
</div>
