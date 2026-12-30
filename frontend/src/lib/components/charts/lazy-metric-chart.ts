import type { Component, ComponentProps } from 'svelte';
import type MetricChartComponent from './MetricChart.svelte';

export type MetricChartComponentType = Component<ComponentProps<typeof MetricChartComponent>>;

let pending: Promise<MetricChartComponentType | null> | null = null;

export function loadMetricChart(): Promise<MetricChartComponentType | null> {
	if (!pending) {
		pending = import('./MetricChart.svelte')
			.then((module) => module.default)
			.catch(() => {
				pending = null;
				return null;
			});
	}
	return pending;
}

// Start fetching uPlot as soon as the detail-page chunk loads, without blocking render.
void loadMetricChart();
