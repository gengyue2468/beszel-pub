<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import SystemList from '#lib/components/SystemList.svelte';
	import CpuDetailsSection from '#lib/components/system/CpuDetailsSection.svelte';
	import MetricChartPanel from '#lib/components/system/MetricChartPanel.svelte';
	import MonitorsSection from '#lib/components/system/MonitorsSection.svelte';
	import NetworkInterfacesSection from '#lib/components/system/NetworkInterfacesSection.svelte';
	import StorageSection from '#lib/components/system/StorageSection.svelte';
	import SystemDetailHeader from '#lib/components/system/SystemDetailHeader.svelte';
	import SystemStatsStrip from '#lib/components/system/SystemStatsStrip.svelte';
	import TemperatureSection from '#lib/components/system/TemperatureSection.svelte';
	import {
		beszelStore,
		fetchBeszelMonitorStats,
		fetchBeszelSystemStats,
		siteConfig,
		t,
		type BeszelMonitorStatsResponse,
		type BeszelStatsPoint,
		type BeszelStatsType,
		type BeszelSystemStatsResponse
	} from '#lib';
	import {
		RANGE_TABS,
		VALID_RANGES,
		buildChartConfig,
		buildChartHistory,
		buildMetricTabs,
		buildMonitorChart,
		type ChartMetricId,
		type YScaleMode
	} from '#lib/utils/system-detail.js';

	const systemId = $derived.by(() => {
		const raw = (page.params.system ?? '').split('/')[0] ?? '';
		return raw ? decodeURIComponent(raw) : '';
	});
	const node = $derived(beszelStore.nodeById.get(systemId) ?? null);
	const displayName = $derived(node?.name?.trim() || systemId);

	const selectedRange = $derived.by<BeszelStatsType>(() => {
		const raw = page.url.searchParams.get('range');
		return raw && VALID_RANGES.has(raw) ? (raw as BeszelStatsType) : '1m';
	});

	let activeMetric = $state<ChartMetricId>('cpu');
	let yScale = $state<YScaleMode>('zero');
	let chartHeight = $state(320);

	let statsResponse = $state<BeszelSystemStatsResponse | null>(null);
	let statsLoading = $state(true);
	let statsError = $state<string | null>(null);
	let monitorStatsResponse = $state<BeszelMonitorStatsResponse | null>(null);
	let monitorStatsLoading = $state(false);
	let monitorStatsError = $state<string | null>(null);
	let reloadTick = $state(0);
	// Tracks which node the cached responses belong to, so switching nodes clears
	// the previous node's history immediately instead of showing it while loading.
	let statsForSystem: string | null = null;
	let monitorsForSystem: string | null = null;

	$effect(() => {
		const mq = window.matchMedia('(max-width: 639px)');
		const sync = (matches: boolean) => {
			chartHeight = matches ? 240 : 320;
		};
		sync(mq.matches);
		const onChange = (e: MediaQueryListEvent) => sync(e.matches);
		mq.addEventListener('change', onChange);
		return () => mq.removeEventListener('change', onChange);
	});

	$effect(() => {
		const id = systemId;
		const range = selectedRange;
		void reloadTick;
		if (!id) return;

		if (statsForSystem !== id) {
			statsForSystem = id;
			statsResponse = null;
			statsError = null;
			monitorStatsResponse = null;
			monitorStatsError = null;
		}

		const controller = new AbortController();
		statsLoading = true;
		statsError = null;

		void fetchBeszelSystemStats(id, range, 120, controller.signal)
			.then((res) => {
				if (controller.signal.aborted) return;
				statsResponse = res;
				statsLoading = false;
			})
			.catch((err: unknown) => {
				if (controller.signal.aborted) return;
				statsError = err instanceof Error ? err.message : t('system.systemHistoryFailed');
				statsLoading = false;
			});

		return () => controller.abort();
	});

	const hasMonitors = $derived((node?.monitors.length ?? 0) > 0);

	$effect(() => {
		const id = systemId;
		const range = selectedRange;
		const enabled = hasMonitors;
		void reloadTick;
		if (!id || !enabled) {
			monitorStatsResponse = null;
			monitorStatsLoading = false;
			monitorStatsError = null;
			return;
		}

		const controller = new AbortController();
		monitorStatsLoading = true;
		monitorStatsError = null;

		if (monitorsForSystem !== id) {
			monitorsForSystem = id;
			monitorStatsResponse = null;
		}

		void fetchBeszelMonitorStats(id, range, 400, controller.signal)
			.then((res) => {
				if (controller.signal.aborted) return;
				monitorStatsResponse = res;
				monitorStatsLoading = false;
			})
			.catch((err: unknown) => {
				if (controller.signal.aborted) return;
				monitorStatsError = err instanceof Error ? err.message : t('system.monitorHistoryFailed');
				monitorStatsLoading = false;
			});

		return () => controller.abort();
	});

	const points = $derived<BeszelStatsPoint[]>(statsResponse?.points ?? []);
	const timestamps = $derived(points.map((p) => Math.floor(Date.parse(p.createdAt) / 1000)));

	const history = $derived(buildChartHistory(node, points));
	const metricTabs = $derived(buildMetricTabs(history));
	const effectiveMetric = $derived<ChartMetricId>(
		metricTabs.some((tab) => tab.id === activeMetric) ? activeMetric : 'cpu'
	);
	const chartConfig = $derived(buildChartConfig(effectiveMetric, node, history));
	const monitorChart = $derived(buildMonitorChart(node, monitorStatsResponse));
	const showStatSkeleton = $derived(beszelStore.loading && !node);

	function updateRange(next: string) {
		const url = new URL(page.url.href);
		url.searchParams.set('range', next);
		void goto(`${url.pathname}${url.search}`, { replace: true });
	}

	function selectMetric(id: string) {
		activeMetric = id as ChartMetricId;
	}

	function setYScale(scale: YScaleMode) {
		yScale = scale;
	}
</script>

<svelte:head>
	<title
		>{systemId
			? `${displayName} / ${siteConfig.title}`
			: `${t('nav.systems')} / ${siteConfig.title}`}</title
	>
</svelte:head>

{#if systemId}
	<div class="space-y-5 pb-10">
		<SystemDetailHeader {systemId} {displayName} {node} />

		{#if !beszelStore.loading && !node}
			<div
				class="rounded-md border border-line-subtle bg-surface-secondary/40 px-4 py-8 text-center"
			>
				<p class="text-sm text-ink-secondary">
					{t('system.notFound')} <span class="font-mono">{systemId}</span>
				</p>
				<a href="/" class="mt-2 inline-block text-xs text-accent hover:text-accent-hover">
					{t('system.backOverview')}
				</a>
			</div>
		{:else}
			<SystemStatsStrip {node} loading={showStatSkeleton} />

			<MetricChartPanel
				{metricTabs}
				activeMetric={effectiveMetric}
				onMetricChange={selectMetric}
				rangeTabs={RANGE_TABS}
				{selectedRange}
				onRangeChange={updateRange}
				{chartConfig}
				{timestamps}
				sampleCount={points.length}
				loading={statsLoading}
				initialLoading={statsLoading && !statsResponse}
				error={statsResponse ? null : statsError}
				onRetry={() => reloadTick++}
				height={chartHeight}
				{yScale}
				onYScaleChange={setYScale}
			/>

			<CpuDetailsSection {node} />
			<StorageSection {node} />
			<NetworkInterfacesSection {node} />
			<TemperatureSection {node} />

			{#if node && node.monitors.length > 0}
				<MonitorsSection
					{node}
					chart={monitorChart}
					loading={monitorStatsLoading}
					error={monitorStatsError}
					onRetry={() => reloadTick++}
					{yScale}
				/>
			{/if}
		{/if}
	</div>
{:else}
	<SystemList nodes={beszelStore.nodes} title={t('nav.systems')} />
{/if}
