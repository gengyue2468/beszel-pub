<script lang="ts">
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { SkeletonBox } from 'skullet/svelte';
	import SystemList from '#lib/components/SystemList.svelte';
	import CpuDetailsSection from '#lib/components/system/CpuDetailsSection.svelte';
	import GpuSection from '#lib/components/system/GpuSection.svelte';
	import MemorySection from '#lib/components/system/MemorySection.svelte';
	import MetricChartPanel from '#lib/components/system/MetricChartPanel.svelte';
	import MonitorsSection from '#lib/components/system/MonitorsSection.svelte';
	import NetworkInterfacesSection from '#lib/components/system/NetworkInterfacesSection.svelte';
	import StorageSection from '#lib/components/system/StorageSection.svelte';
	import SystemDetailHeader from '#lib/components/system/SystemDetailHeader.svelte';
	import SystemStatsStrip from '#lib/components/system/SystemStatsStrip.svelte';
	import TemperatureSection from '#lib/components/system/TemperatureSection.svelte';
	import {
		appState,
		appStore,
		beszelStore,
		fetchBeszelMonitorStats,
		fetchBeszelSystemStats,
		formatError,
		isCancelError,
		siteConfig,
		t,
		type BeszelMonitorStatsResponse,
		type BeszelStatsPoint,
		type BeszelStatsType,
		type BeszelSystemStatsResponse
	} from '#lib';
	import {
		MONITOR_RANGE_TABS,
		VALID_MONITOR_RANGES,
		VALID_RANGES,
		buildChartConfig,
		buildChartHistory,
		buildMetricTabs,
		buildMonitorChart,
		buildRangeTabs,
		nodeToStatsPoint,
		type ChartMetricId,
		type ChartRangeId,
		type CoreHistorySample,
		type YScaleMode
	} from '#lib/utils/system-detail.js';
	import { fadeTransition } from '#lib/utils/ui.js';

	const MAX_LIVE_POINTS = 120;

	const systemId = $derived.by(() => {
		const raw = (page.params.system ?? '').split('/')[0] ?? '';
		return raw ? decodeURIComponent(raw) : '';
	});
	const node = $derived(beszelStore.nodeById.get(systemId) ?? null);
	const displayName = $derived(node?.name?.trim() || systemId);

	const selectedRange = $derived.by<ChartRangeId>(() => {
		const raw = page.url.searchParams.get('range');
		if (raw && VALID_RANGES.has(raw)) return raw as ChartRangeId;
		const preferred = appState.state.preferredRange;
		return VALID_RANGES.has(preferred) ? preferred : 'live';
	});
	const isLiveRange = $derived(selectedRange === 'live');
	const monitorRange = $derived<BeszelStatsType>(
		VALID_MONITOR_RANGES.has(appState.state.monitorRange) ? appState.state.monitorRange : '1m'
	);
	const rangeTabs = $derived(buildRangeTabs());

	const activeMetric = $derived<ChartMetricId>(appState.state.preferredMetric);
	const yScale = $derived<YScaleMode>(appState.state.preferredYScale);
	let chartHeight = $state(320);

	let livePoints = $state<BeszelStatsPoint[]>([]);
	let liveForSystem: string | null = null;
	let lastLiveSec = 0;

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
		const current = node;
		const updatedIso = beszelStore.lastUpdatedAt;
		if (liveForSystem !== id) {
			liveForSystem = id;
			livePoints = [];
			lastLiveSec = 0;
		}
		if (!id || !current) return;
		if (current.status !== 'up') {
			if (untrack(() => livePoints.length > 0)) {
				livePoints = [];
			}
			lastLiveSec = 0;
			return;
		}

		const iso = current.updatedAt ?? updatedIso ?? new Date().toISOString();
		const parsedMs = Date.parse(iso);
		const sec = Number.isFinite(parsedMs)
			? Math.floor(parsedMs / 1000)
			: Math.floor(Date.now() / 1000);
		if (sec <= lastLiveSec) return;
		lastLiveSec = sec;

		const nextPoint = nodeToStatsPoint(current, new Date(sec * 1000).toISOString());
		const prev = untrack(() => livePoints);
		livePoints =
			prev.length >= MAX_LIVE_POINTS
				? [...prev.slice(prev.length - MAX_LIVE_POINTS + 1), nextPoint]
				: [...prev, nextPoint];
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

		if (range === 'live') {
			statsLoading = false;
			statsError = null;
			return;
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
				if (controller.signal.aborted || isCancelError(err)) return;
				statsError = formatError(err, t('system.systemHistoryFailed'));
				statsLoading = false;
			});

		return () => controller.abort();
	});

	const hasMonitors = $derived((node?.monitors.length ?? 0) > 0);

	$effect(() => {
		const id = systemId;
		const range = monitorRange;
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
				if (controller.signal.aborted || isCancelError(err)) return;
				monitorStatsError = formatError(err, t('system.monitorHistoryFailed'));
				monitorStatsLoading = false;
			});

		return () => controller.abort();
	});

	const points = $derived<BeszelStatsPoint[]>(
		isLiveRange ? livePoints : (statsResponse?.points ?? [])
	);
	const timestamps = $derived(points.map((p) => Math.floor(Date.parse(p.createdAt) / 1000)));
	const coreSamples = $derived.by<CoreHistorySample[]>(() => {
		const out: CoreHistorySample[] = [];
		for (let i = 0; i < points.length; i++) {
			const cores = points[i].cpuCorePercents;
			if (cores && cores.length > 0) {
				out.push({ ts: timestamps[i], cores });
			}
		}
		return out;
	});
	const coreCount = $derived.by(() => {
		if (node?.cpuCorePercents?.length) return node.cpuCorePercents.length;
		let max = 0;
		for (const sample of coreSamples) {
			if (sample.cores.length > max) max = sample.cores.length;
		}
		return max;
	});

	const history = $derived(buildChartHistory(node, points));
	const metricTabs = $derived(buildMetricTabs(history));
	const effectiveMetric = $derived<ChartMetricId>(
		metricTabs.some((tab) => tab.id === activeMetric) ? activeMetric : 'cpu'
	);
	const chartConfig = $derived(buildChartConfig(effectiveMetric, node, history));
	const monitorChart = $derived(buildMonitorChart(node, monitorStatsResponse));
	const showStatSkeleton = $derived(beszelStore.loading && !node);
	const chartInitialLoading = $derived(
		showStatSkeleton || (!isLiveRange && statsLoading && !statsResponse)
	);

	function updateRange(next: string) {
		if (VALID_RANGES.has(next)) {
			appStore.getState().setPreferredRange(next as ChartRangeId);
		}
		const url = new URL(page.url.href);
		url.searchParams.set('range', next);
		void goto(`${url.pathname}${url.search}`, { replace: true });
	}

	function selectMetric(id: string) {
		appStore.getState().setPreferredMetric(id as ChartMetricId);
	}

	function setYScale(scale: YScaleMode) {
		appStore.getState().setPreferredYScale(scale);
	}

	function updateMonitorRange(next: BeszelStatsType) {
		appStore.getState().setMonitorRange(next);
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
	{#key systemId}
		<div in:fadeTransition={{ duration: 140 }} class="space-y-5 pb-10">
			<SystemDetailHeader {systemId} {displayName} {node} loading={showStatSkeleton} />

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
					{rangeTabs}
					{selectedRange}
					onRangeChange={updateRange}
					{chartConfig}
					{timestamps}
					sampleCount={points.length}
					loading={!isLiveRange && statsLoading}
					initialLoading={chartInitialLoading}
					error={isLiveRange || statsResponse ? null : statsError}
					onRetry={() => reloadTick++}
					height={chartHeight}
					{yScale}
					onYScaleChange={setYScale}
					liveWindowSeconds={isLiveRange ? 120 : null}
					{coreSamples}
					{coreCount}
				/>

				{#if showStatSkeleton}
					<div class="space-y-5">
						<div class="grid grid-cols-1 gap-3 md:grid-cols-2">
							{#each [0, 1] as cardIdx (cardIdx)}
								<div class="rounded-md border border-line-subtle bg-surface-secondary/35 p-3.5">
									<SkeletonBox width="96px" height="12px" radius="3px" />
									<div class="mt-3 grid grid-cols-2 gap-2 sm:grid-cols-4">
										{#each [0, 1, 2, 3] as cellIdx (cellIdx)}
											<SkeletonBox width="100%" height="26px" radius="4px" />
										{/each}
									</div>
								</div>
							{/each}
						</div>

						<div
							class="overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/25"
						>
							<div class="border-b border-line-subtle px-3.5 py-2">
								<SkeletonBox width="112px" height="12px" radius="3px" />
							</div>
							<div class="divide-y divide-line-subtle">
								{#each [0, 1, 2] as rowIdx (rowIdx)}
									<div class="flex items-center justify-between gap-4 px-3.5 py-2.5">
										<SkeletonBox width="96px" height="12px" radius="3px" />
										<div class="flex items-center gap-4">
											<SkeletonBox width="56px" height="12px" radius="3px" />
											<SkeletonBox width="56px" height="12px" radius="3px" />
											<SkeletonBox width="44px" height="16px" radius="3px" />
										</div>
									</div>
								{/each}
							</div>
						</div>
					</div>
				{:else}
					<div class={node && node.status !== 'up' ? 'space-y-5 opacity-70' : 'space-y-5'}>
						<CpuDetailsSection {node} />
						<GpuSection {node} />
						<MemorySection {node} />
						<StorageSection {node} />
						<NetworkInterfacesSection {node} />
						<TemperatureSection {node} />
					</div>

					{#if node && node.monitors.length > 0}
						<MonitorsSection
							{node}
							chart={monitorChart}
							statsPoints={monitorStatsResponse?.points ?? []}
							rangeTabs={MONITOR_RANGE_TABS}
							selectedRange={monitorRange}
							onRangeChange={updateMonitorRange}
							loading={monitorStatsLoading}
							error={monitorStatsError}
							onRetry={() => reloadTick++}
							{yScale}
						/>
					{/if}
				{/if}
			{/if}
		</div>
	{/key}
{:else}
	<SystemList nodes={beszelStore.nodes} title={t('nav.systems')} />
{/if}
