export type MetricChartFormat = 'percent' | 'bytes' | 'rate' | 'ms' | 'number' | 'temp' | 'count';

export type MetricChartType = 'line' | 'bar';

export interface MetricChartSeries {
	label: string;
	color: string;
	fill?: string;
	values: Array<number | null>;
	/** Optional custom tooltip formatter for a given data index (e.g. "2.1 GiB (53.5%)"). */
	formatPoint?: (idx: number) => string;
}
