<script lang="ts">
	import type { ComponentProps } from 'svelte';
	import type MetricChartComponent from './MetricChart.svelte';
	import { loadMetricChart, type MetricChartComponentType } from './lazy-metric-chart.js';

	let chartProps: ComponentProps<typeof MetricChartComponent> = $props();
	let Chart = $state<MetricChartComponentType | null>(null);

	void loadMetricChart().then((component) => {
		if (component) Chart = component;
	});
</script>

{#if Chart}
	<Chart {...chartProps} />
{:else}
	<div class="chart-canvas" aria-hidden="true" style="height: {chartProps.height ?? 300}px;"></div>
{/if}
