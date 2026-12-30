<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { MetricChartSeries } from '#lib/components/charts/metric-chart.js';

	interface Props {
		series: MetricChartSeries[];
		hidden?: ReadonlySet<string>;
		onToggle?: (label: string) => void;
		children?: Snippet;
	}

	let { series, hidden, onToggle, children }: Props = $props();

	const interactive = $derived(Boolean(onToggle) && series.length > 1);
</script>

<div class="chart-legend">
	<div class="chart-legend__series">
		{#each series as s (s.label)}
			{@const isHidden = hidden?.has(s.label) ?? false}
			{#if interactive}
				<button
					type="button"
					class="chart-legend__toggle"
					class:is-hidden={isHidden}
					onclick={() => onToggle?.(s.label)}
					aria-pressed={!isHidden}
				>
					<span class="chart-legend__swatch" style="background:{s.color}"></span>
					{s.label}
				</button>
			{:else}
				<span class="chart-legend__item">
					<span class="chart-legend__swatch" style="background:{s.color}"></span>
					{s.label}
				</span>
			{/if}
		{/each}
	</div>
	<div class="chart-legend__controls">
		{@render children?.()}
	</div>
</div>
