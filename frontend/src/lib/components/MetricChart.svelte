<script lang="ts">
	import { untrack } from 'svelte';
	import uPlot from 'uplot';
	import 'uplot/dist/uPlot.min.css';
	import type {
		MetricChartFormat,
		MetricChartSeries,
		MetricChartType
	} from '#lib/components/metric-chart.js';
	import { theme } from '#lib';
	import { HKT_TIMEZONE, formatHktAxisTicks, formatHktDateTime } from '#lib/utils/time.js';
	import { formatBytes, formatMs, formatPercent, formatRate } from '#lib/utils/format.js';

	interface Props {
		timestamps: number[];
		series: MetricChartSeries[];
		format?: MetricChartFormat;
		chartType?: MetricChartType;
		height?: number;
		yScale?: 'zero' | 'auto';
		yMax?: number | null;
		liveWindowSeconds?: number | null;
		compact?: boolean;
		hiddenSeries?: ReadonlySet<string>;
	}

	let {
		timestamps,
		series,
		format = 'percent',
		chartType = 'line',
		height = 300,
		yScale = 'zero',
		yMax = null,
		liveWindowSeconds = null,
		compact = false,
		hiddenSeries
	}: Props = $props();

	let containerEl = $state<HTMLDivElement | null>(null);
	let plot = $state<uPlot | null>(null);
	let hoverIdx = $state<number | null>(null);
	let hoverLeft = $state(0);
	let hoverTop = $state(0);
	let containerWidth = $state(0);
	// Data already handed to the current plot instance. Tracked outside of the
	// reactive graph so the data effect can skip the redundant setData() that
	// would otherwise follow every instance creation.
	let appliedTimestamps: number[] | null = null;
	let appliedSeries: MetricChartSeries[] | null = null;

	function formatValue(val: number | null | undefined): string {
		if (val === null || val === undefined || Number.isNaN(val)) return '—';
		if (format === 'percent') return formatPercent(val);
		if (format === 'bytes') return formatBytes(val);
		if (format === 'rate') return formatRate(val);
		if (format === 'ms') return formatMs(val);
		if (format === 'temp') return `${val.toFixed(1)} °C`;
		return val.toFixed(2);
	}

	function formatAxisTick(val: number): string {
		if (format === 'percent') return `${Math.round(val)}%`;
		if (format === 'bytes') return formatBytes(val);
		if (format === 'rate') return formatRate(val);
		if (format === 'ms') return formatMs(val);
		if (format === 'temp') return `${Math.round(val)}°`;
		return val.toFixed(1);
	}

	function formatTimestamp(sec: number): string {
		return formatHktDateTime(sec, { seconds: true });
	}

	function withAlpha(color: string, alpha: number): string {
		const hex = color.trim();
		if (/^#[0-9a-f]{6}$/i.test(hex)) {
			const r = parseInt(hex.slice(1, 3), 16);
			const g = parseInt(hex.slice(3, 5), 16);
			const b = parseInt(hex.slice(5, 7), 16);
			return `rgba(${r}, ${g}, ${b}, ${alpha})`;
		}
		return color;
	}

	// The plot instance is only rebuilt when this signature changes. Live data
	// (values, labels, timestamps) is deliberately excluded so frequent snapshot
	// updates go through plot.setData() instead of destroy()/new uPlot().
	const structure = $derived.by(() =>
		[
			theme.isDark ? 'dark' : 'light',
			height,
			format,
			chartType,
			yScale,
			yMax ?? '',
			liveWindowSeconds ?? '',
			compact ? '1' : '0',
			series.map((s) => `${s.color}|${s.fill ?? ''}`).join(',')
		].join('~')
	);

	$effect(() => {
		const el = containerEl;
		void structure;
		if (!el) return;

		const isDark = theme.isDark;
		const gridColor = isDark ? 'rgba(255, 255, 255, 0.06)' : 'rgba(55, 53, 47, 0.07)';
		const textColor = isDark ? 'rgba(255, 255, 255, 0.54)' : 'rgba(55, 53, 47, 0.58)';
		const cursorColor = isDark ? 'rgba(255, 255, 255, 0.22)' : 'rgba(55, 53, 47, 0.22)';
		const axisFont = compact
			? "10px 'Barlow', 'Schibsted Grotesk', sans-serif"
			: "11px 'Barlow', 'Schibsted Grotesk', sans-serif";

		const width = Math.max(120, Math.floor(el.clientWidth));
		containerWidth = width;

		const {
			series: seriesList,
			timestamps: initialTimestamps,
			hidden: initialHidden
		} = untrack(() => ({
			series,
			timestamps,
			hidden: hiddenSeries
		}));
		const initialData: uPlot.AlignedData = [initialTimestamps, ...seriesList.map((s) => s.values)];

		const isBar = chartType === 'bar';
		const barPaths = isBar
			? uPlot.paths.bars?.({
					size: [0.65, 22, 1],
					gap: 1,
					radius: 0.15
				})
			: undefined;

		const uSeries: uPlot.Series[] = [
			{},
			...seriesList.map((s) => ({
				show: !(initialHidden?.has(s.label) ?? false),
				stroke: s.color,
				width: isBar ? 1 : 1.75,
				fill: isBar ? withAlpha(s.color, seriesList.length > 1 ? 0.55 : 0.78) : s.fill,
				paths: barPaths,
				spanGaps: !isBar,
				points: {
					show: false
				}
			}))
		];

		const opts: uPlot.Options = {
			width,
			height,
			padding: compact ? [6, 8, 0, 0] : [12, 12, 0, 0],
			tzDate: (ts) => uPlot.tzDate(new Date(ts * 1e3), HKT_TIMEZONE),
			legend: { show: false },
			cursor: {
				drag: { x: false, y: false },
				points: isBar
					? { show: false }
					: {
							size: 6,
							width: 1.5
						},
				x: true,
				y: false
			},
			scales: {
				x: {
					time: true,
					range: (_u, min, max) => {
						if (liveWindowSeconds && liveWindowSeconds > 0 && Number.isFinite(max)) {
							return [max - liveWindowSeconds, max];
						}
						return [min, max];
					}
				},
				y: {
					auto: true,
					range: (_u, min, max) => {
						if (format === 'percent') {
							const top = yScale === 'zero' ? Math.max(100, max) : Math.max(10, max * 1.15);
							const bot = yScale === 'zero' ? 0 : Math.max(0, min * 0.85);
							return [bot, Math.min(100, Math.max(top, bot + 1))];
						}
						if (yScale === 'zero' && yMax && yMax > 0) {
							return [0, Math.max(yMax, max * 1.05)];
						}
						const bot = yScale === 'zero' ? 0 : Math.max(0, min * 0.9);
						const top = max <= bot ? bot + 1 : max * 1.15;
						return [bot, top];
					}
				}
			},
			axes: [
				{
					font: axisFont,
					stroke: textColor,
					grid: { show: true, stroke: gridColor, width: 1 },
					ticks: { show: true, stroke: gridColor, width: 1, size: 4 },
					values: (u, ticks) => {
						const span = (u.scales.x.max ?? 0) - (u.scales.x.min ?? 0);
						return formatHktAxisTicks(ticks, span);
					}
				},
				{
					font: axisFont,
					stroke: textColor,
					size: compact ? 36 : format === 'rate' || format === 'bytes' || format === 'ms' ? 68 : 48,
					grid: { show: true, stroke: gridColor, width: 1 },
					ticks: { show: false },
					values: (_u, ticks) => ticks.map((v) => formatAxisTick(v))
				}
			],
			series: uSeries,
			hooks: {
				setCursor: [
					(u) => {
						const idx = u.cursor.idx;
						const len = u.data[0]?.length ?? 0;
						if (idx === null || idx === undefined || idx < 0 || idx >= len) {
							hoverIdx = null;
							return;
						}
						hoverIdx = idx;
						hoverLeft = (u.cursor.left ?? 0) + u.bbox.left / devicePixelRatio;
						hoverTop = Math.max(
							4,
							Math.min(height - (compact ? 58 : 90), (u.cursor.top ?? 20) + 12)
						);
					}
				],
				drawAxes: [
					(u) => {
						const cx = u.root.querySelector<HTMLElement>('.u-cursor-x');
						if (cx) cx.style.borderRightColor = cursorColor;
					}
				]
			}
		};

		const instance = new uPlot(opts, initialData, el);
		plot = instance;
		appliedTimestamps = initialTimestamps;
		appliedSeries = seriesList;
		syncCursorPoints(instance, seriesList, initialHidden);

		const ro = new ResizeObserver((entries) => {
			for (const entry of entries) {
				const w = Math.max(120, Math.floor(entry.contentRect.width));
				if (w !== containerWidth) {
					containerWidth = w;
					instance.setSize({ width: w, height });
				}
			}
		});
		ro.observe(el);

		return () => {
			plot = null;
			hoverIdx = null;
			ro.disconnect();
			instance.destroy();
		};
	});

	// Data-only updates: no instance churn, hover state stays intact.
	$effect(() => {
		const instance = plot;
		if (!instance) return;
		if (timestamps === appliedTimestamps && series === appliedSeries) return;
		appliedTimestamps = timestamps;
		appliedSeries = series;
		const data: uPlot.AlignedData = [timestamps, ...series.map((s) => s.values)];
		instance.setData(data);
	});

	function syncCursorPoints(
		instance: uPlot,
		seriesList: MetricChartSeries[],
		hidden: ReadonlySet<string> | undefined
	) {
		const pts = instance.root.querySelectorAll<HTMLElement>('.u-cursor-pt');
		for (let i = 0; i < seriesList.length; i++) {
			const pt = pts[i];
			if (!pt) continue;
			const isHidden = hidden?.has(seriesList[i].label) ?? false;
			pt.style.visibility = isHidden ? 'hidden' : '';
		}
	}

	// Series visibility toggles via uPlot.setSeries (no instance rebuild).
	$effect(() => {
		const instance = plot;
		const hidden = hiddenSeries;
		if (!instance) return;
		for (let i = 0; i < series.length; i++) {
			const shouldShow = !(hidden?.has(series[i].label) ?? false);
			const currentShow = instance.series[i + 1]?.show ?? true;
			if (currentShow !== shouldShow) {
				instance.setSeries(i + 1, { show: shouldShow });
			}
		}
		syncCursorPoints(instance, series, hidden);
	});

	const tooltipAlignRight = $derived(hoverLeft > containerWidth * 0.62);
</script>

<div class="relative w-full select-none" style="height: {height}px;">
	<div bind:this={containerEl} class="h-full w-full"></div>

	{#if hoverIdx !== null && timestamps[hoverIdx] !== undefined}
		<div
			class="pointer-events-none absolute z-20 rounded-md border border-line bg-surface-elevated/95 text-xs text-ink backdrop-blur-xs {compact
				? 'min-w-32 px-2 py-1.5'
				: 'min-w-44 px-2.5 py-2'}"
			style="top: {hoverTop}px; {tooltipAlignRight
				? `right: ${Math.max(8, containerWidth - hoverLeft + 12)}px;`
				: `left: ${hoverLeft + 12}px;`} box-shadow: var(--shadow-popover);"
		>
			<p class="mb-1.5 font-num text-[11px] text-ink-muted tabular-nums">
				{formatTimestamp(timestamps[hoverIdx])}
			</p>
			<div class="space-y-1">
				{#each series as s, i (i)}
					{#if !hiddenSeries?.has(s.label)}
						<div class="flex items-center justify-between gap-3">
							<span class="inline-flex items-center gap-1.5 text-[11px] text-ink-secondary">
								<span
									class="inline-block h-0.5 w-3 shrink-0 rounded-full"
									style="background-color: {s.color};"
								></span>
								<span>{s.label}</span>
							</span>
							<span class="font-num text-[11px] font-medium text-ink tabular-nums">
								{s.formatPoint ? s.formatPoint(hoverIdx) : formatValue(s.values[hoverIdx])}
							</span>
						</div>
					{/if}
				{/each}
			</div>
		</div>
	{/if}
</div>
