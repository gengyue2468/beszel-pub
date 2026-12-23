<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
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
								color: '#529cca',
								fill: 'rgba(82, 156, 202, 0.14)',
								values: samples.map((s) => s.cores[idx] ?? null)
							}
						]
					: []
			});
		}
		return result;
	});
</script>

<div
	bind:this={gridEl}
	class="grid {gridColsClass} gap-2 {virtualize
		? 'sidebar-scroll max-h-[540px] overflow-y-auto pr-0.5'
		: ''}"
>
	{#each coreCharts as core (core.idx)}
		{@const isVisible = !virtualize || visibleCores.has(core.idx)}
		<div
			data-core-idx={core.idx}
			class="min-w-0 overflow-hidden rounded border border-line-subtle bg-surface/80"
		>
			<div class="flex items-center justify-between px-2.5 pt-1.5 pb-0.5 text-[11px] leading-none">
				<span class="font-num text-ink-muted">C{core.idx}</span>
				<span class="font-num font-medium text-ink tabular-nums">
					{formatPercent(core.latest)}
				</span>
			</div>
			<div class="px-1 pb-1">
				{#if isVisible && core.series.length > 0}
					<MetricChart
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
