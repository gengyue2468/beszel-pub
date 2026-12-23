<script lang="ts">
	import { SvelteSet } from 'svelte/reactivity';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { SkeletonBox } from 'skullet/svelte';
	import { MagnifyingGlass, Reload } from 'svelte-radix';
	import MetricChart from '#lib/components/MetricChart.svelte';
	import type { MetricChartSeries, MetricChartType } from '#lib/components/metric-chart.js';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import ChartLegend from '#lib/components/system/ChartLegend.svelte';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import {
		appState,
		appStore,
		beszelStore,
		fetchBeszelMonitorStats,
		formatError,
		isCancelError,
		siteConfig,
		t,
		type BeszelMonitorStatsPoint,
		type BeszelStatsType
	} from '#lib';
	import { formatMs, formatPercent } from '#lib/utils/format.js';
	import { collectMonitorRows, type MonitorRow } from '#lib/utils/home-data.js';
	import {
		MONITOR_RANGE_TABS,
		VALID_MONITOR_RANGES,
		computeSeriesSummaries,
		type MonitorChart,
		type YScaleMode
	} from '#lib/utils/system-detail.js';
	import { fadeTransition } from '#lib/utils/ui.js';

	const MAX_COMPARISON_NODES = 12;
	const PALETTE = [
		'#529cca',
		'#4dab9a',
		'#ffa344',
		'#ff7369',
		'#9a6dd7',
		'#e255a1',
		'#6cb0d6',
		'#cb912f'
	];

	const monitorParam = $derived((page.params.monitor ?? '').trim());

	let search = $state('');
	const query = $derived(search.trim() || monitorParam);

	function clearFilter() {
		search = '';
		if (monitorParam) void goto('/monitors');
	}

	const allRows = $derived(collectMonitorRows(beszelStore.nodes));

	const rows = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return allRows;
		return allRows.filter((row) =>
			[
				row.nodeName,
				row.nodeId,
				row.monitor.target ?? '',
				row.monitor.id,
				row.monitor.protocol ?? ''
			]
				.join(' ')
				.toLowerCase()
				.includes(q)
		);
	});

	// When a specific monitor target route is active (and the user isn't typing a free-text search),
	// collect all server-monitor pairs targeting it for the multi-node latency comparison chart.
	const comparisonRows = $derived.by<MonitorRow[]>(() => {
		if (!monitorParam || search.trim()) return [];
		const targetKey = monitorParam.toLowerCase();
		const exact = allRows.filter(
			(r) => (r.monitor.target || r.monitor.id).toLowerCase() === targetKey
		);
		const source = exact.length > 0 ? exact : rows;
		return source.slice(0, MAX_COMPARISON_NODES);
	});

	const comparisonKey = $derived(
		comparisonRows.map((r) => `${r.nodeId}:${r.monitor.id}`).join('|')
	);

	const monitorRange = $derived<BeszelStatsType>(
		VALID_MONITOR_RANGES.has(appState.state.monitorRange) ? appState.state.monitorRange : '1m'
	);
	const yScale = $derived<YScaleMode>(appState.state.preferredYScale);
	let chartType = $state<MetricChartType>('line');
	let statsByKey = $state<Record<string, BeszelMonitorStatsPoint[]>>({});
	let chartLoading = $state(false);
	let chartError = $state<string | null>(null);
	let reloadTick = $state(0);
	let fetchedTarget = '';

	const hiddenSeries = new SvelteSet<string>();

	$effect(() => {
		void monitorParam;
		hiddenSeries.clear();
	});

	$effect(() => {
		const key = comparisonKey;
		const range = monitorRange;
		const activeTarget = monitorParam;
		void reloadTick;

		if (!activeTarget || !key) {
			statsByKey = {};
			chartLoading = false;
			chartError = null;
			return;
		}

		if (fetchedTarget !== activeTarget) {
			fetchedTarget = activeTarget;
			statsByKey = {};
		}

		const targets = comparisonRows.map((r) => ({
			nodeId: r.nodeId,
			monitorId: r.monitor.id
		}));
		const controller = new AbortController();
		chartLoading = true;
		chartError = null;

		// One request per node (shared by all its monitors), bounded concurrency
		// to avoid bursts that trip upstream/proxy rate limits.
		const nodeIds = [...new Set(targets.map((i) => i.nodeId))];
		const perNode = new Map<string, Awaited<ReturnType<typeof fetchBeszelMonitorStats>>>();
		const nodeErrors = new Map<string, unknown>();
		let cursor = 0;
		const worker = async () => {
			while (cursor < nodeIds.length && !controller.signal.aborted) {
				const nodeId = nodeIds[cursor++];
				try {
					perNode.set(nodeId, await fetchBeszelMonitorStats(nodeId, range, 400, controller.signal));
				} catch (err) {
					nodeErrors.set(nodeId, err);
				}
			}
		};

		void Promise.all(Array.from({ length: Math.min(4, nodeIds.length) }, worker))
			.then(() =>
				targets.map(
					(item): PromiseSettledResult<{ pairKey: string; points: BeszelMonitorStatsPoint[] }> => {
						const res = perNode.get(item.nodeId);
						if (!res) return { status: 'rejected', reason: nodeErrors.get(item.nodeId) };
						return {
							status: 'fulfilled',
							value: {
								pairKey: `${item.nodeId}:${item.monitorId}`,
								points: res.points.filter((pt) => pt.monitorId === item.monitorId)
							}
						};
					}
				)
			)
			.then((results) => {
				if (controller.signal.aborted) return;
				const next: Record<string, BeszelMonitorStatsPoint[]> = {};
				let succeeded = 0;
				let firstErr: string | null = null;

				for (const res of results) {
					if (res.status === 'fulfilled') {
						next[res.value.pairKey] = res.value.points;
						succeeded++;
					} else if (!firstErr && !isCancelError(res.reason)) {
						firstErr = formatError(res.reason, t('system.monitorHistoryFailed'));
					}
				}

				if (succeeded === 0 && firstErr) {
					chartError = firstErr;
				} else {
					statsByKey = next;
					chartError = null;
				}
				chartLoading = false;
			});

		return () => controller.abort();
	});

	const comparisonChart = $derived.by<MonitorChart>(() => {
		if (comparisonRows.length === 0) return { timestamps: [], series: [] };

		const tsSet = new Set<number>();
		const byPair = new Map<string, Map<number, BeszelMonitorStatsPoint>>();

		for (const row of comparisonRows) {
			const pairKey = `${row.nodeId}:${row.monitor.id}`;
			const pts = statsByKey[pairKey];
			if (!pts || pts.length === 0) continue;
			const bucket = new Map<number, BeszelMonitorStatsPoint>();
			for (const pt of pts) {
				const ts = Math.floor(Date.parse(pt.createdAt) / 1000);
				if (!Number.isFinite(ts)) continue;
				tsSet.add(ts);
				bucket.set(ts, pt);
			}
			if (bucket.size > 0) {
				byPair.set(pairKey, bucket);
			}
		}

		const timestampList = [...tsSet].sort((a, b) => a - b);
		if (timestampList.length === 0) return { timestamps: [], series: [] };

		const labelCounts = new Map<string, number>();
		for (const row of comparisonRows) {
			labelCounts.set(row.nodeName, (labelCounts.get(row.nodeName) ?? 0) + 1);
		}

		const series: MetricChartSeries[] = [];
		comparisonRows.forEach((row, idx) => {
			const pairKey = `${row.nodeId}:${row.monitor.id}`;
			const bucket = byPair.get(pairKey);
			if (!bucket) return;
			const dup = (labelCounts.get(row.nodeName) ?? 0) > 1;
			const protoSuffix = row.monitor.protocol
				? ` (${row.monitor.protocol.toUpperCase()}${row.monitor.port ? `:${row.monitor.port}` : ''})`
				: '';
			const label = dup ? `${row.nodeName}${protoSuffix}` : row.nodeName;
			const aligned = timestampList.map((ts) => bucket.get(ts) ?? null);

			series.push({
				label,
				color: PALETTE[idx % PALETTE.length],
				values: aligned.map((pt) => pt?.avgMs ?? pt?.minMs ?? null),
				formatPoint: (pIdx) => {
					const pt = aligned[pIdx];
					if (!pt) return '—';
					const main = formatMs(pt.avgMs ?? pt.minMs);
					if (pt.lossPercent !== null && pt.lossPercent > 0) {
						return `${main} (${t('system.pointLoss', { value: formatPercent(pt.lossPercent) })})`;
					}
					return main;
				}
			});
		});

		return { timestamps: timestampList, series };
	});

	function toggleSeries(label: string) {
		if (hiddenSeries.has(label)) {
			hiddenSeries.delete(label);
			return;
		}
		const visibleCount = comparisonChart.series.filter((s) => !hiddenSeries.has(s.label)).length;
		if (visibleCount <= 1) {
			hiddenSeries.clear();
			return;
		}
		hiddenSeries.add(label);
	}

	const summaries = $derived(computeSeriesSummaries(comparisonChart.series, hiddenSeries));
</script>

<svelte:head>
	<title>
		{monitorParam ? `${monitorParam} / ${t('monitors.title')}` : t('monitors.title')} / {siteConfig.title}
	</title>
</svelte:head>

{#key monitorParam}
	<div in:fadeTransition={{ duration: 140 }} class="space-y-5 pb-10">
		<section class="space-y-2.5">
			<h1 class="min-w-0 truncate text-lg font-semibold tracking-tight text-ink">
				{monitorParam || t('monitors.title')}
			</h1>
		</section>

		{#if monitorParam && comparisonRows.length > 0}
			<section
				aria-label={t('monitors.title')}
				class="rounded-md border border-line-subtle bg-surface-secondary/25 px-3 pt-2 pb-2.5"
			>
				<div class="mb-2 flex items-center justify-end border-b border-line-subtle">
					<Tabs
						items={MONITOR_RANGE_TABS}
						value={monitorRange}
						onChange={(id) => appStore.getState().setMonitorRange(id as BeszelStatsType)}
						ariaLabel={t('system.timeRange')}
						bordered={false}
						compact
					/>
				</div>

				{#if chartError && comparisonChart.timestamps.length === 0}
					<div class="flex h-52 flex-col items-center justify-center gap-2 text-center text-xs">
						<span class="text-ink-muted">{chartError}</span>
						<button
							type="button"
							onclick={() => reloadTick++}
							class="inline-flex items-center gap-1.5 rounded border border-line px-2 py-0.5 text-xs text-ink-secondary hover:bg-surface-hover hover:text-ink"
						>
							<Reload class="size-3" />
							{t('common.retry')}
						</button>
					</div>
				{:else if chartLoading && comparisonChart.timestamps.length === 0}
					<SkeletonBox width="100%" height="260px" radius="4px" />
					<div
						class="mt-2.5 flex items-center justify-between gap-2 border-t border-line-subtle px-1 pt-2"
					>
						<div class="flex items-center gap-3">
							<SkeletonBox width="72px" height="12px" radius="3px" />
							<SkeletonBox width="84px" height="12px" radius="3px" />
						</div>
						<SkeletonBox width="120px" height="18px" radius="4px" />
					</div>
				{:else if comparisonChart.timestamps.length > 0 && comparisonChart.series.length > 0}
					<div
						class="transition-opacity duration-150 {chartLoading ? 'opacity-60' : 'opacity-100'}"
					>
						<MetricChart
							timestamps={comparisonChart.timestamps}
							series={comparisonChart.series}
							format="ms"
							{chartType}
							height={260}
							{yScale}
							{hiddenSeries}
						/>
					</div>

					<ChartLegend
						series={comparisonChart.series}
						hidden={hiddenSeries}
						onToggle={toggleSeries}
					>
						<span class="shrink-0 font-num whitespace-nowrap tabular-nums">
							{t('common.samples', { count: comparisonChart.timestamps.length })}
						</span>
						<div
							role="group"
							aria-label={t('system.chartStyle')}
							class="inline-flex shrink-0 items-center rounded border border-line-subtle bg-surface p-0.5"
						>
							<button
								type="button"
								onclick={() => (chartType = 'line')}
								aria-pressed={chartType === 'line'}
								class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {chartType ===
								'line'
									? 'bg-accent-soft font-medium text-accent'
									: 'text-ink-muted hover:text-ink'}"
							>
								{t('system.chartLine')}
							</button>
							<button
								type="button"
								onclick={() => (chartType = 'bar')}
								aria-pressed={chartType === 'bar'}
								class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {chartType ===
								'bar'
									? 'bg-accent-soft font-medium text-accent'
									: 'text-ink-muted hover:text-ink'}"
							>
								{t('system.chartBar')}
							</button>
						</div>
						<div
							role="group"
							aria-label={t('system.yAxisScale')}
							class="inline-flex shrink-0 items-center rounded border border-line-subtle bg-surface p-0.5"
						>
							<button
								type="button"
								onclick={() => appStore.getState().setPreferredYScale('zero')}
								aria-pressed={yScale === 'zero'}
								class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {yScale ===
								'zero'
									? 'bg-accent-soft font-medium text-accent'
									: 'text-ink-muted hover:text-ink'}"
							>
								{t('system.zeroBased')}
							</button>
							<button
								type="button"
								onclick={() => appStore.getState().setPreferredYScale('auto')}
								aria-pressed={yScale === 'auto'}
								class="rounded-xs px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap transition-colors {yScale ===
								'auto'
									? 'bg-accent-soft font-medium text-accent'
									: 'text-ink-muted hover:text-ink'}"
							>
								{t('system.auto')}
							</button>
						</div>
					</ChartLegend>

					{#if summaries.length > 0}
						<div
							class="mt-2 flex flex-wrap items-center gap-x-5 gap-y-1.5 border-t border-line-subtle px-1 pt-2 text-[11px]"
						>
							{#each summaries as item (item.label)}
								<div class="inline-flex flex-wrap items-center gap-x-2.5 gap-y-0.5">
									{#if summaries.length > 1}
										<span class="inline-flex items-center gap-1.5 text-ink-muted">
											<span
												class="inline-block h-2 w-0.5 shrink-0 rounded-full"
												style="background-color: {item.color};"
											></span>
											<span class="max-w-36 truncate">{item.label}</span>
										</span>
									{/if}
									<span class="inline-flex items-center gap-2.5 font-num tabular-nums">
										<span class="text-ink-muted">
											{t('system.statMin')}
											<span class="font-medium text-ink">{formatMs(item.min)}</span>
										</span>
										<span class="text-ink-muted">
											{t('system.statAvg')}
											<span class="font-medium text-ink">{formatMs(item.avg)}</span>
										</span>
										<span class="text-ink-muted">
											{t('system.statMax')}
											<span class="font-medium text-ink">{formatMs(item.max)}</span>
										</span>
									</span>
								</div>
							{/each}
						</div>
					{/if}
				{:else}
					<div class="flex h-44 items-center justify-center text-xs text-ink-muted">
						{t('system.noHistory')}
					</div>
				{/if}
			</section>
		{/if}

		<div class="overflow-hidden rounded-md border border-line-subtle">
			<div
				class="flex items-center justify-between gap-2 border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5"
			>
				<h2 class="min-w-0 truncate text-xs font-medium text-ink">{t('common.targets')}</h2>
				<div class="flex shrink-0 items-center gap-2">
					<div class="relative">
						<MagnifyingGlass
							class="pointer-events-none absolute top-1/2 left-2 size-3 -translate-y-1/2 text-ink-muted"
						/>
						<input
							bind:value={search}
							type="text"
							placeholder={t('common.filterTargets')}
							aria-label={t('common.filterTargets')}
							autocomplete="off"
							spellcheck="false"
							onkeydown={(event) => {
								if (event.key !== 'Escape') return;
								if (search) search = '';
								else clearFilter();
							}}
							class="h-6 w-32 rounded border border-line-subtle bg-surface pr-2 pl-6 text-[11px] text-ink transition-colors outline-none placeholder:text-ink-muted focus:border-accent sm:w-44"
						/>
					</div>
					{#if !beszelStore.loading}
						<span class="font-num text-[11px] text-ink-muted tabular-nums">
							{rows.length}{#if query.trim()}<span class="opacity-70">/ {allRows.length}</span>{/if}
						</span>
					{/if}
				</div>
			</div>

			{#if beszelStore.loading && allRows.length === 0}
				<div class="divide-y divide-line-subtle">
					{#each [0, 1, 2, 3] as rowIdx (rowIdx)}
						<div class="flex items-center justify-between gap-4 px-3.5 py-2.5">
							<div class="flex items-center gap-3">
								<SkeletonBox width="120px" height="12px" radius="3px" />
								<SkeletonBox width="96px" height="12px" radius="3px" />
							</div>
							<div class="flex items-center gap-4">
								<SkeletonBox width="48px" height="12px" radius="3px" />
								<SkeletonBox width="48px" height="12px" radius="3px" />
								<SkeletonBox width="36px" height="16px" radius="3px" />
							</div>
						</div>
					{/each}
				</div>
			{:else if rows.length === 0}
				<div
					class="flex flex-col items-center gap-2 px-3.5 py-8 text-center text-xs text-ink-muted"
				>
					{#if query.trim()}
						<p>{t('monitors.noTargetsMatch', { query: query.trim() })}</p>
						<button
							type="button"
							onclick={clearFilter}
							class="rounded border border-line px-2 py-0.5 text-[11px] text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
						>
							{t('common.clearFilter')}
						</button>
					{:else}
						<p>{t('monitors.noMonitors')}</p>
					{/if}
				</div>
			{:else}
				<MonitorTable {rows} />
			{/if}
		</div>
	</div>
{/key}
