<script lang="ts">
	import MetricChart from '#lib/components/MetricChart.svelte';
	import type { MetricChartSeries } from '#lib/components/metric-chart.js';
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

	const gridColsClass = $derived.by(() => {
		if (coreCount <= 1) return 'grid-cols-1';
		if (coreCount <= 4) return 'grid-cols-1 sm:grid-cols-2';
		return 'grid-cols-1 sm:grid-cols-2 lg:grid-cols-4';
	});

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
			let latest: number | null = null;
			const values = samples.map((s) => {
				const v = s.cores[idx] ?? null;
				if (v !== null && !Number.isNaN(v)) latest = v;
				return v;
			});
			result.push({
				idx,
				latest,
				series: [
					{
						label: `C${idx}`,
						color: '#529cca',
						fill: 'rgba(82, 156, 202, 0.14)',
						values
					}
				]
			});
		}
		return result;
	});
</script>

<div
	class="grid {gridColsClass} gap-2 {coreCount > 16
		? 'sidebar-scroll max-h-[540px] overflow-y-auto pr-0.5'
		: ''}"
>
	{#each coreCharts as core (core.idx)}
		<div class="min-w-0 overflow-hidden rounded border border-line-subtle bg-surface/80">
			<div class="flex items-center justify-between px-2.5 pt-1.5 pb-0.5 text-[11px] leading-none">
				<span class="font-num text-ink-muted">C{core.idx}</span>
				<span class="font-num font-medium text-ink tabular-nums">
					{formatPercent(core.latest)}
				</span>
			</div>
			<div class="px-1 pb-1">
				<MetricChart
					{timestamps}
					series={core.series}
					format="percent"
					height={tileChartHeight}
					{yScale}
					{liveWindowSeconds}
					{compact}
				/>
			</div>
		</div>
	{/each}
</div>
