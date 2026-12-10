<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { MetricChartSeries } from '#lib/components/metric-chart.js';

	interface Props {
		series: MetricChartSeries[];
		children?: Snippet;
	}

	let { series, children }: Props = $props();
</script>

<div
	class="mt-2.5 flex flex-wrap items-center justify-between gap-2 border-t border-line-subtle px-1 pt-2 text-[11px] text-ink-muted"
>
	<div class="flex flex-wrap items-center gap-3.5">
		{#each series as s (s.label)}
			<span class="inline-flex items-center gap-1.5">
				<span class="inline-block h-0.5 w-3 rounded-full" style="background-color: {s.color};"
				></span>
				{s.label}
			</span>
		{/each}
	</div>
	<div class="flex items-center gap-3">
		{@render children?.()}
	</div>
</div>
