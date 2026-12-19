<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { MetricChartSeries } from '#lib/components/metric-chart.js';

	interface Props {
		series: MetricChartSeries[];
		hidden?: ReadonlySet<string>;
		onToggle?: (label: string) => void;
		children?: Snippet;
	}

	let { series, hidden, onToggle, children }: Props = $props();

	const interactive = $derived(Boolean(onToggle) && series.length > 1);
</script>

<div
	class="mt-2.5 flex flex-wrap items-center justify-between gap-2 border-t border-line-subtle px-1 pt-2 text-[11px] text-ink-muted"
>
	<div class="flex flex-wrap items-center gap-3.5">
		{#each series as s (s.label)}
			{@const isHidden = hidden?.has(s.label) ?? false}
			{#if interactive}
				<button
					type="button"
					onclick={() => onToggle?.(s.label)}
					aria-pressed={!isHidden}
					class="-mx-1.5 inline-flex cursor-pointer items-center gap-1.5 rounded px-1.5 py-0.5 transition-[background-color,color,opacity] hover:bg-surface-hover hover:text-ink {isHidden
						? 'line-through opacity-40 hover:opacity-65'
						: ''}"
				>
					<span class="inline-block h-0.5 w-3 rounded-full" style="background-color: {s.color};"
					></span>
					{s.label}
				</button>
			{:else}
				<span class="inline-flex items-center gap-1.5">
					<span class="inline-block h-0.5 w-3 rounded-full" style="background-color: {s.color};"
					></span>
					{s.label}
				</span>
			{/if}
		{/each}
	</div>
	<div class="flex flex-wrap items-center gap-x-3 gap-y-1.5">
		{@render children?.()}
	</div>
</div>
