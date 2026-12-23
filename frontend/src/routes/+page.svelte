<script lang="ts">
	import type { Component } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Skeleton } from 'skullet/svelte';
	import {
		ArrowDown,
		ArrowTopRight,
		ArrowUp,
		CaretSort,
		MagnifyingGlass,
		Reload
	} from 'svelte-radix';
	import Icon from '#lib/components/Icon.svelte';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import SidePeekButton from '#lib/components/SidePeekButton.svelte';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import {
		SIDEBAR_SORT_OPTIONS,
		appState,
		appStore,
		beszelStore,
		extractOsFamily,
		sortNodes,
		systemHref,
		t,
		type BeszelNode,
		type SidebarSortDir,
		type SidebarSortField
	} from '#lib';
	import {
		formatBytes,
		formatLoad,
		formatLoadTooltip,
		formatPercent,
		formatPercentNum,
		formatRate,
		formatRateParts,
		formatUptime,
		statusBadgeClass,
		statusLabel,
		usageBadgeClass
	} from '#lib/utils/format.js';
	import { formatLastSeen } from '#lib/utils/time.js';
	import { fadeTransition } from '#lib/utils/ui.js';
	import {
		SAMPLE_HOME_KPI,
		SAMPLE_HOME_NODES,
		SAMPLE_HOME_RANKINGS,
		buildOsTabItems,
		collectMonitorRows,
		computeHomeKpi,
		computeHomeRankings,
		type HomeKpiData,
		type RankingCardData
	} from '#lib/utils/home-data.js';

	const selectedOs = $derived(page.url.searchParams.get('os') ?? appState.state.preferredOs);

	const isReady = $derived(beszelStore.snapshot !== null);
	const isLoading = $derived(beszelStore.loading && !isReady);
	const loadError = $derived(beszelStore.error);

	const osTabs = $derived(buildOsTabItems(beszelStore.nodes));
	const activeOsTab = $derived(
		selectedOs && osTabs.some((t) => t.id === selectedOs) ? selectedOs : '__all__'
	);

	const osFilteredNodes = $derived.by<BeszelNode[]>(() => {
		const list =
			activeOsTab === '__all__'
				? beszelStore.nodes
				: beszelStore.nodes.filter((n) => extractOsFamily(n.os).toLowerCase() === activeOsTab);
		return list;
	});

	const tableSortField = $derived<SidebarSortField>(appState.state.tableSortField);
	const tableSortDir = $derived<SidebarSortDir>(appState.state.tableSortDir);

	let tableQuery = $state('');

	const visibleNodes = $derived.by<BeszelNode[]>(() => {
		const q = tableQuery.trim().toLowerCase();
		const list = q
			? osFilteredNodes.filter((node) =>
					[node.name ?? '', node.id, node.os ?? '', node.cpuModel ?? '', statusLabel(node.status)]
						.join(' ')
						.toLowerCase()
						.includes(q)
				)
			: osFilteredNodes;
		return sortNodes(list, tableSortField, tableSortDir);
	});

	const kpiData = $derived<HomeKpiData | null>(isReady ? computeHomeKpi(osFilteredNodes) : null);
	const activeOsLabel = $derived(
		activeOsTab === '__all__'
			? null
			: (osTabs.find((tab) => tab.id === activeOsTab)?.label ?? activeOsTab)
	);
	const rankingsData = $derived<RankingCardData[] | null>(
		isReady ? computeHomeRankings(osFilteredNodes, 5) : null
	);
	const tableNodes = $derived<BeszelNode[] | null>(isReady ? visibleNodes : null);
	const monitorRows = $derived(collectMonitorRows(osFilteredNodes));

	let serversDialogOpen = $state(false);
	let monitorsDialogOpen = $state(false);
	let rankingDialogOpen = $state(false);
	let rankingDialogCard = $state<RankingCardData | null>(null);
	let NodeListDialogComp = $state<Component<{
		open: boolean;
		title: string;
		subtitle?: string;
		nodes: BeszelNode[];
	}> | null>(null);
	let MonitorListDialogComp = $state<Component<{
		open: boolean;
		rows: typeof monitorRows;
		title?: string;
	}> | null>(null);

	$effect(() => {
		if ((serversDialogOpen || rankingDialogOpen) && !NodeListDialogComp) {
			void import('#lib/components/NodeListDialog.svelte').then((m) => {
				NodeListDialogComp = m.default;
			});
		}
	});

	$effect(() => {
		if (monitorsDialogOpen && !MonitorListDialogComp) {
			void import('#lib/components/MonitorListDialog.svelte').then((m) => {
				MonitorListDialogComp = m.default;
			});
		}
	});

	const rankingDialogNodes = $derived<BeszelNode[]>(
		(rankingDialogCard?.entries ?? [])
			.map((entry) => beszelStore.nodeById.get(entry.nodeId))
			.filter((node): node is BeszelNode => Boolean(node))
	);

	function openRankingDialog(card: RankingCardData) {
		rankingDialogCard = card;
		rankingDialogOpen = true;
	}

	function defaultSortDir(field: SidebarSortField): SidebarSortDir {
		return SIDEBAR_SORT_OPTIONS.find((opt) => opt.id === field)?.defaultDir ?? 'asc';
	}

	function toggleSort(field: SidebarSortField) {
		if (tableSortField === field) {
			appStore.getState().setTableSort(field, tableSortDir === 'asc' ? 'desc' : 'asc');
			return;
		}
		appStore.getState().setTableSort(field, defaultSortDir(field));
	}

	function ariaSort(field: SidebarSortField): 'ascending' | 'descending' | 'none' {
		if (tableSortField !== field) return 'none';
		return tableSortDir === 'asc' ? 'ascending' : 'descending';
	}

	function setSelectedOs(id: string) {
		appStore.getState().setPreferredOs(id);
		const url = new URL(page.url.href);
		if (id === '__all__') {
			url.searchParams.delete('os');
		} else {
			url.searchParams.set('os', id);
		}
		void goto(`${url.pathname}${url.search}`, { replace: true });
	}

	function nodeTitle(node: BeszelNode): string {
		return node.name?.trim() || node.id;
	}

	function capacityTooltip(used: number | null, total: number | null): string {
		if (used === null && total === null) return '';
		return `${formatBytes(used)} / ${formatBytes(total)}`;
	}

	function networkTotalTooltip(node: BeszelNode): string {
		const ifaces = Object.values(node.network?.interfaces ?? {});
		if (ifaces.length === 0) return '';
		let tx = 0;
		let rx = 0;
		let hasAny = false;
		for (const iface of ifaces) {
			if (iface.txBytesTotal !== null) {
				tx += iface.txBytesTotal;
				hasAny = true;
			}
			if (iface.rxBytesTotal !== null) {
				rx += iface.rxBytesTotal;
				hasAny = true;
			}
		}
		if (!hasAny) return '';
		return `${t('common.total')}: ↑ ${formatBytes(tx)} / ↓ ${formatBytes(rx)}`;
	}

	function splitValueUnit(formatted: string): { num: string; unit: string } {
		const idx = formatted.indexOf(' ');
		if (idx === -1) return { num: formatted, unit: '' };
		return { num: formatted.slice(0, idx), unit: formatted.slice(idx + 1) };
	}
</script>

{#snippet sortHeader(
	field: SidebarSortField,
	label: string,
	align: 'left' | 'right' = 'left',
	sticky = false,
	edge = false
)}
	<th
		scope="col"
		aria-sort={ariaSort(field)}
		class="{sticky
			? 'px-3.5 md:sticky md:left-0 md:z-10 md:bg-surface'
			: edge
				? 'px-3.5'
				: 'px-2.5'} py-2 font-medium whitespace-nowrap {align === 'right'
			? 'text-right'
			: 'text-left'}"
	>
		<Tooltip text={t('common.sortBy')} side="top">
			{#snippet trigger({ props })}
				<button
					{...props}
					type="button"
					onclick={() => toggleSort(field)}
					class="inline-flex items-center gap-1 rounded transition-colors hover:text-ink {tableSortField ===
					field
						? 'text-ink'
						: 'text-ink-muted'}"
				>
					<span>{label}</span>
					{#if tableSortField === field}
						{#if tableSortDir === 'asc'}
							<ArrowUp class="size-3" />
						{:else}
							<ArrowDown class="size-3" />
						{/if}
					{:else}
						<CaretSort class="size-3 opacity-0 transition-opacity group-hover/th:opacity-60" />
					{/if}
				</button>
			{/snippet}
		</Tooltip>
	</th>
{/snippet}

<div in:fadeTransition={{ duration: 140 }} class="space-y-7 pb-10">
	{#if loadError && !isReady}
		<div
			role="alert"
			class="flex flex-wrap items-center justify-between gap-2 rounded-md border border-line bg-status-error-bg/40 px-4 py-3 text-[13px]"
		>
			<div class="flex min-w-0 items-center gap-2">
				{#if beszelStore.errorCode}
					<code
						class="shrink-0 rounded bg-status-error-bg px-1.5 py-0.5 font-mono text-[11px] font-medium text-status-error"
					>
						{beszelStore.errorCode}
					</code>
				{/if}
				<span class="text-status-error">{beszelStore.errorMessage ?? loadError}</span>
			</div>
			<button
				type="button"
				onclick={() => beszelStore.retry()}
				class="inline-flex shrink-0 items-center gap-1.5 rounded border border-line bg-surface px-2.5 py-1 text-xs text-ink hover:bg-surface-hover"
			>
				<Reload class="size-3" />
				{t('common.retry')}
			</button>
		</div>
	{:else}
		<!-- KPI overview -->
		<section aria-label={t('home.overviewMetrics')}>
			<Skeleton
				id="home-kpi"
				data={isLoading ? null : kpiData}
				sample={SAMPLE_HOME_KPI}
				label={t('home.loadingOverview')}
			>
				{#snippet children(kpi: HomeKpiData)}
					{@const totalRate = formatRateParts(kpi.totalTxBytesPerSec + kpi.totalRxBytesPerSec)}
					{@const totalDiskRate = formatRateParts(
						kpi.totalDiskReadBytesPerSec + kpi.totalDiskWriteBytesPerSec
					)}
					{@const memUsed = splitValueUnit(formatBytes(kpi.memoryUsedBytes))}
					{@const diskUsed = splitValueUnit(formatBytes(kpi.diskUsedBytes))}
					{@const swapUsed = splitValueUnit(formatBytes(kpi.swapUsedBytes))}
					{@const totalTx = splitValueUnit(formatBytes(kpi.totalTxBytes))}
					{@const totalRx = splitValueUnit(formatBytes(kpi.totalRxBytes))}
					<div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
						<div class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5">
							<p
								class="flex min-w-0 items-center gap-1 text-[11px] font-medium tracking-wide text-ink-muted uppercase"
							>
								<span class="shrink-0">{t('common.servers')}</span>
								{#if activeOsLabel}
									<span class="min-w-0 truncate text-accent" title={activeOsLabel}>
										/ {activeOsLabel}
									</span>
								{/if}
							</p>
							<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
								{kpi.onlineServers}<span class="text-sm font-normal text-ink-muted">
									/{kpi.totalServers}
								</span>
							</p>
						</div>

						<div class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5">
							<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
								{t('home.avgCpu')}
							</p>
							<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
								{#if kpi.avgCpuPercent !== null}
									{formatPercentNum(kpi.avgCpuPercent)}<span
										class="ml-0.5 text-xs font-normal text-ink-muted"
									>
										%
									</span>
								{:else}
									—
								{/if}
							</p>
						</div>

						<div class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5">
							<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
								{t('home.avgMemory')}
							</p>
							<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
								{#if kpi.avgMemoryPercent !== null}
									{formatPercentNum(kpi.avgMemoryPercent)}<span
										class="ml-0.5 text-xs font-normal text-ink-muted"
									>
										%
									</span>
								{:else}
									—
								{/if}
							</p>
						</div>

						<div class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5">
							<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
								{t('home.avgDisk')}
							</p>
							<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
								{#if kpi.avgDiskPercent !== null}
									{formatPercentNum(kpi.avgDiskPercent)}<span
										class="ml-0.5 text-xs font-normal text-ink-muted"
									>
										%
									</span>
								{:else}
									—
								{/if}
							</p>
						</div>

						<div class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5">
							<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
								{t('home.totalCpu')}
							</p>
							<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
								{#if kpi.totalCores > 0}
									{kpi.totalCores}<span class="ml-0.5 text-xs font-normal text-ink-muted">
										C
									</span>{#if kpi.totalThreads > 0}<span
											class="ml-1 text-sm font-normal text-ink-muted"
										>
											/ {kpi.totalThreads}T
										</span>{/if}
								{:else}
									—
								{/if}
							</p>
						</div>

						<Tooltip
							text={kpi.memoryTotalBytes > 0
								? `${formatBytes(kpi.memoryUsedBytes)} / ${formatBytes(kpi.memoryTotalBytes)}`
								: ''}
							side="top"
						>
							{#snippet trigger({ props })}
								<div
									{...props}
									class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5"
								>
									<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
										{t('home.memoryUsed')}
									</p>
									<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
										{#if kpi.memoryTotalBytes > 0}
											{memUsed.num}<span class="ml-1 text-xs font-normal text-ink-muted">
												{memUsed.unit} / {formatBytes(kpi.memoryTotalBytes)}
											</span>
										{:else}
											—
										{/if}
									</p>
								</div>
							{/snippet}
						</Tooltip>

						<Tooltip
							text={kpi.swapTotalBytes > 0
								? `${formatBytes(kpi.swapUsedBytes)} / ${formatBytes(kpi.swapTotalBytes)}`
								: ''}
							side="top"
						>
							{#snippet trigger({ props })}
								<div
									{...props}
									class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5"
								>
									<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
										{t('home.swapUsed')}
									</p>
									<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
										{#if kpi.swapTotalBytes > 0}
											{swapUsed.num}<span class="ml-1 text-xs font-normal text-ink-muted">
												{swapUsed.unit} / {formatBytes(kpi.swapTotalBytes)}
											</span>
										{:else}
											—
										{/if}
									</p>
								</div>
							{/snippet}
						</Tooltip>

						<Tooltip
							text={kpi.diskTotalBytes > 0
								? `${formatBytes(kpi.diskUsedBytes)} / ${formatBytes(kpi.diskTotalBytes)}`
								: ''}
							side="top"
						>
							{#snippet trigger({ props })}
								<div
									{...props}
									class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5"
								>
									<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
										{t('home.diskUsed')}
									</p>
									<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
										{#if kpi.diskTotalBytes > 0}
											{diskUsed.num}<span class="ml-1 text-xs font-normal text-ink-muted">
												{diskUsed.unit} / {formatBytes(kpi.diskTotalBytes)}
											</span>
										{:else}
											—
										{/if}
									</p>
								</div>
							{/snippet}
						</Tooltip>

						<Tooltip
							text="{t('system.seriesRead')}: {formatRate(kpi.totalDiskReadBytesPerSec)} / {t(
								'system.seriesWrite'
							)}: {formatRate(kpi.totalDiskWriteBytesPerSec)}"
							side="top"
						>
							{#snippet trigger({ props })}
								<div
									{...props}
									class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5"
								>
									<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
										{t('home.diskIo')}
									</p>
									<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
										{#if totalDiskRate}
											{totalDiskRate.num}<span class="ml-1 text-xs font-normal text-ink-muted">
												{totalDiskRate.unit}
											</span>
										{:else}
											—
										{/if}
									</p>
								</div>
							{/snippet}
						</Tooltip>

						<Tooltip
							text="↑ {formatRate(kpi.totalTxBytesPerSec)} / ↓ {formatRate(kpi.totalRxBytesPerSec)}"
							side="top"
						>
							{#snippet trigger({ props })}
								<div
									{...props}
									class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5"
								>
									<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
										{t('home.networkIo')}
									</p>
									<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
										{#if totalRate}
											{totalRate.num}<span class="ml-1 text-xs font-normal text-ink-muted">
												{totalRate.unit}
											</span>
										{:else}
											—
										{/if}
									</p>
								</div>
							{/snippet}
						</Tooltip>

						<Tooltip text={kpi.totalTxBytes > 0 ? formatBytes(kpi.totalTxBytes) : ''} side="top">
							{#snippet trigger({ props })}
								<div
									{...props}
									class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5"
								>
									<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
										{t('home.totalTx')}
									</p>
									<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
										{#if kpi.totalTxBytes > 0}
											{totalTx.num}<span class="ml-1 text-xs font-normal text-ink-muted">
												{totalTx.unit}
											</span>
										{:else}
											—
										{/if}
									</p>
								</div>
							{/snippet}
						</Tooltip>

						<Tooltip text={kpi.totalRxBytes > 0 ? formatBytes(kpi.totalRxBytes) : ''} side="top">
							{#snippet trigger({ props })}
								<div
									{...props}
									class="rounded-md border border-line-subtle bg-surface-secondary/50 p-3.5"
								>
									<p class="text-[11px] font-medium tracking-wide text-ink-muted uppercase">
										{t('home.totalRx')}
									</p>
									<p class="mt-1.5 font-num text-2xl font-semibold text-ink tabular-nums">
										{#if kpi.totalRxBytes > 0}
											{totalRx.num}<span class="ml-1 text-xs font-normal text-ink-muted">
												{totalRx.unit}
											</span>
										{:else}
											—
										{/if}
									</p>
								</div>
							{/snippet}
						</Tooltip>
					</div>
				{/snippet}
			</Skeleton>
		</section>

		<!-- Notion-style OS filter tab bar -->
		{#if osTabs.length > 2}
			<Tabs
				items={osTabs}
				value={activeOsTab}
				onChange={setSelectedOs}
				ariaLabel={t('home.filterByOs')}
				labels={{ scrollLeft: t('tabs.scrollLeft'), scrollRight: t('tabs.scrollRight') }}
			/>
		{/if}

		<!-- Rankings -->
		<section class="space-y-3" aria-label={t('home.topResourceUsage')}>
			<div class="flex items-center justify-between">
				<h2 class="text-xs font-medium tracking-wide text-ink-muted uppercase">
					{t('home.rankings')}
				</h2>
			</div>

			<Skeleton
				id="home-rankings"
				data={isLoading ? null : rankingsData}
				sample={SAMPLE_HOME_RANKINGS}
				label={t('home.loadingRankings')}
			>
				{#snippet children(cards: RankingCardData[])}
					<div class="grid grid-cols-1 gap-3 md:grid-cols-2">
						{#each cards as card (card.id)}
							<div
								class="rounded-md border border-line-subtle bg-surface-secondary/40 px-3.5 pt-2.5 pb-3"
							>
								<div class="mb-2 flex items-center justify-between gap-2">
									<h3
										class="inline-flex min-w-0 items-center gap-1.5 text-[13px] font-medium text-ink"
									>
										<Icon metric={card.id} class="size-3.5" />
										<span class="truncate">{card.title}</span>
									</h3>
									{#if card.entries.length > 0}
										<Tooltip text={t('common.expand')} side="top">
											{#snippet trigger({ props: tipProps })}
												<button
													{...tipProps}
													type="button"
													onclick={() => openRankingDialog(card)}
													aria-label={t('common.expand')}
													class="-mr-1 flex size-6 shrink-0 items-center justify-center rounded text-ink-muted transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
												>
													<Icon name="expand" class="size-3.5" />
												</button>
											{/snippet}
										</Tooltip>
									{/if}
								</div>

								{#if card.entries.length === 0}
									<p class="py-3 text-center text-xs text-ink-muted">{t('common.noEntries')}</p>
								{:else}
									<ul class="space-y-1">
										{#each card.entries as entry (`${card.id}-${entry.nodeId}`)}
											<li
												class="group/row flex w-full items-center justify-between gap-2 rounded px-2 py-1 text-left text-xs transition-colors hover:bg-surface-hover"
											>
												<div class="relative flex min-w-0 flex-1 items-center">
													<a
														href={systemHref(entry.nodeId)}
														class="min-w-0 flex-1 truncate text-ink hover:underline"
													>
														{entry.nodeName}
													</a>
													<SidePeekButton systemId={entry.nodeId} />
												</div>

												<a href={systemHref(entry.nodeId)} class="flex shrink-0 items-center gap-2">
													<span
														class="inline-flex items-center rounded-sm bg-surface-hover px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap text-ink-secondary"
													>
														{entry.osFamily}
													</span>
													{#if card.unit === 'percent'}
														<span
															class="rounded-sm px-1.5 py-0.5 text-right font-num text-[11px] font-medium tabular-nums {usageBadgeClass(
																entry.value
															)}"
														>
															{formatPercent(entry.value)}
														</span>
													{:else}
														{@const rate = formatRateParts(entry.value)}
														<span
															class="rounded-sm bg-surface-hover px-1.5 py-0.5 text-right font-num text-[11px] font-medium text-ink tabular-nums"
														>
															{#if rate}
																{rate.num}<span class="ml-0.5 text-[10px] font-normal opacity-75">
																	{rate.unit}
																</span>
															{:else}
																—
															{/if}
														</span>
													{/if}
												</a>
											</li>
										{/each}
									</ul>
								{/if}
							</div>
						{/each}
					</div>
				{/snippet}
			</Skeleton>
		</section>

		<!-- Live Servers Matrix -->
		<section class="space-y-3" aria-label={t('home.serversOverview')}>
			<div class="flex items-center justify-between">
				<h2 class="text-xs font-medium tracking-wide text-ink-muted uppercase">
					{t('home.liveServers')}
				</h2>
			</div>

			<div class="overflow-hidden rounded-md border border-line-subtle">
				<div
					class="flex items-center justify-between gap-2 border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5"
				>
					<h3 class="min-w-0 truncate text-xs font-medium text-ink">
						{activeOsTab === '__all__'
							? t('common.servers')
							: (osTabs.find((tab) => tab.id === activeOsTab)?.label ?? t('common.servers'))}
					</h3>
					<div class="flex shrink-0 items-center gap-2">
						<div class="relative">
							<MagnifyingGlass
								class="pointer-events-none absolute top-1/2 left-2 size-3 -translate-y-1/2 text-ink-muted"
							/>
							<input
								bind:value={tableQuery}
								type="text"
								placeholder={t('common.filterServers')}
								aria-label={t('common.filterServers')}
								autocomplete="off"
								spellcheck="false"
								onkeydown={(event) => {
									if (event.key === 'Escape') tableQuery = '';
								}}
								class="h-6 w-32 rounded border border-line-subtle bg-surface pr-2 pl-6 text-[11px] text-ink transition-colors outline-none placeholder:text-ink-muted focus:border-accent sm:w-44"
							/>
						</div>
						{#if !isLoading}
							<span class="font-num text-[11px] text-ink-muted tabular-nums">
								{visibleNodes.length}{#if tableQuery.trim()}<span class="opacity-70">
										/ {osFilteredNodes.length}
									</span>{/if}
							</span>
						{/if}
						<span class="h-3.5 w-px bg-line-subtle" aria-hidden="true"></span>
						<Tooltip text={t('common.expand')} side="bottom">
							{#snippet trigger({ props: tipProps })}
								<button
									{...tipProps}
									type="button"
									onclick={() => (serversDialogOpen = true)}
									aria-label={t('home.expandServers')}
									class="flex size-6 items-center justify-center rounded text-ink-muted transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
								>
									<Icon name="expand" class="size-3.5" />
								</button>
							{/snippet}
						</Tooltip>
						<Tooltip text={t('common.openInNewTab')} side="bottom">
							{#snippet trigger({ props: tipProps })}
								<a
									{...tipProps}
									href="/systems"
									target="_blank"
									rel="noopener noreferrer"
									aria-label={t('home.openServersNewTab')}
									class="flex size-6 items-center justify-center rounded text-ink-muted transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
								>
									<ArrowTopRight class="size-3.5" />
								</a>
							{/snippet}
						</Tooltip>
					</div>
				</div>

				<Skeleton
					id="home-matrix"
					data={isLoading ? null : tableNodes}
					sample={SAMPLE_HOME_NODES}
					empty={!isLoading && visibleNodes.length === 0}
					label={t('home.loadingServersTable')}
				>
					{#snippet children(rows: BeszelNode[])}
						<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
							<table class="w-full border-collapse text-xs">
								<thead>
									<tr class="group/th border-b border-line-subtle text-[11px] text-ink-muted">
										{@render sortHeader('name', t('common.server'), 'left', true, true)}
										{@render sortHeader('status', t('sort.status'))}
										{@render sortHeader('cpu', t('sort.cpu'), 'right')}
										{@render sortHeader('memory', t('sort.memory'), 'right')}
										{@render sortHeader('disk', t('sort.disk'), 'right')}
										{@render sortHeader('network', t('sort.network'), 'right')}
										{@render sortHeader('load', t('sort.load'), 'right')}
										{@render sortHeader('uptime', t('sort.uptime'), 'right', false, true)}
									</tr>
								</thead>
								<tbody class="divide-y divide-line-subtle">
									{#each rows as node (node.id)}
										<tr class="group/row transition-colors hover:bg-surface-secondary">
											<td
												class="bg-surface px-3.5 py-2 whitespace-nowrap transition-colors group-hover/row:bg-surface-secondary md:sticky md:left-0 md:z-10"
											>
												<div class="relative flex items-center">
													<a
														href={systemHref(node.id)}
														class="flex-1 font-medium whitespace-nowrap text-ink hover:underline"
													>
														{nodeTitle(node)}
													</a>
													<SidePeekButton systemId={node.id} />
												</div>
											</td>
											<td class="px-2.5 py-1.5 whitespace-nowrap">
												<span
													class="inline-flex items-center rounded-sm px-1.5 py-0.5 text-[11px] font-medium {statusBadgeClass(
														node.status
													)}"
												>
													{statusLabel(node.status)}
												</span>
											</td>
											<td class="px-2.5 py-1.5 text-right whitespace-nowrap">
												<span
													class="inline-flex items-center justify-end rounded-sm px-1.5 py-0.5 font-num tabular-nums {usageBadgeClass(
														node.cpuPercent
													)}"
												>
													{formatPercent(node.cpuPercent)}
												</span>
											</td>
											<td class="px-2.5 py-1.5 text-right whitespace-nowrap">
												<Tooltip
													text={capacityTooltip(node.memoryUsedBytes, node.memoryTotalBytes)}
													side="top"
												>
													{#snippet trigger({ props })}
														<span
															{...props}
															class="inline-flex items-center justify-end rounded-sm px-1.5 py-0.5 font-num tabular-nums {usageBadgeClass(
																node.memoryPercent
															)}"
														>
															{formatPercent(node.memoryPercent)}
														</span>
													{/snippet}
												</Tooltip>
											</td>
											<td class="px-2.5 py-1.5 text-right whitespace-nowrap">
												<Tooltip
													text={capacityTooltip(node.diskUsedBytes, node.diskTotalBytes)}
													side="top"
												>
													{#snippet trigger({ props })}
														<span
															{...props}
															class="inline-flex items-center justify-end rounded-sm px-1.5 py-0.5 font-num tabular-nums {usageBadgeClass(
																node.diskPercent
															)}"
														>
															{formatPercent(node.diskPercent)}
														</span>
													{/snippet}
												</Tooltip>
											</td>
											<td
												class="px-2.5 py-1.5 text-right font-num text-[11px] whitespace-nowrap text-ink-secondary tabular-nums"
											>
												{#if node.network.txBytesPerSecond !== null || node.network.rxBytesPerSecond !== null}
													<Tooltip text={networkTotalTooltip(node)} side="top">
														{#snippet trigger({ props })}
															<span {...props}>
																<span>↑ {formatRate(node.network.txBytesPerSecond)}</span>
																<span class="mx-1 text-ink-muted">/</span>
																<span>↓ {formatRate(node.network.rxBytesPerSecond)}</span>
															</span>
														{/snippet}
													</Tooltip>
												{:else}
													<span class="text-ink-muted">—</span>
												{/if}
											</td>
											<td
												class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
											>
												<Tooltip text={formatLoadTooltip(node.loadAverage)} side="top">
													{#snippet trigger({ props })}
														<span {...props}>{formatLoad(node.loadAverage)}</span>
													{/snippet}
												</Tooltip>
											</td>
											<td
												class="px-3.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
											>
												{#if node.status !== 'up' && node.updatedAt}
													<Tooltip
														text="{t('system.lastSeen')}: {formatLastSeen(node.updatedAt, {
															seconds: true
														})}"
														side="top"
													>
														{#snippet trigger({ props })}
															<span {...props} class="text-ink-muted">
																{formatLastSeen(node.updatedAt, { seconds: false, suffix: false })}
															</span>
														{/snippet}
													</Tooltip>
												{:else}
													{formatUptime(node.uptimeSeconds)}
												{/if}
											</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/snippet}

					{#snippet emptyMessage()}
						<div
							class="flex flex-col items-center gap-2 px-4 py-8 text-center text-xs text-ink-muted"
						>
							<p>
								{tableQuery.trim()
									? t('home.noServersMatch', { query: tableQuery.trim() })
									: t('common.noServers')}
							</p>
							{#if tableQuery.trim()}
								<button
									type="button"
									onclick={() => (tableQuery = '')}
									class="rounded border border-line px-2 py-0.5 text-[11px] text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
								>
									{t('common.clearFilter')}
								</button>
							{/if}
						</div>
					{/snippet}
				</Skeleton>
			</div>
		</section>

		<!-- Network Monitors (rendered automatically when present in Beszel) -->
		{#if monitorRows.length > 0}
			<section class="space-y-3" aria-label={t('monitors.title')}>
				<div class="flex items-center justify-between">
					<h2 class="text-xs font-medium tracking-wide text-ink-muted uppercase">
						{t('monitors.title')}
					</h2>
				</div>

				<div class="overflow-hidden rounded-md border border-line-subtle">
					<div
						class="flex items-center justify-between gap-2 border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5"
					>
						<h3 class="min-w-0 truncate text-xs font-medium text-ink">
							{t('common.targets')}
						</h3>
						<div class="flex shrink-0 items-center gap-1">
							<Tooltip text={t('common.expand')} side="bottom">
								{#snippet trigger({ props: tipProps })}
									<button
										{...tipProps}
										type="button"
										onclick={() => (monitorsDialogOpen = true)}
										aria-label={t('home.expandMonitors')}
										class="flex size-6 items-center justify-center rounded text-ink-muted transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
									>
										<Icon name="expand" class="size-3.5" />
									</button>
								{/snippet}
							</Tooltip>
							<Tooltip text={t('common.openInNewTab')} side="bottom">
								{#snippet trigger({ props: tipProps })}
									<a
										{...tipProps}
										href="/monitors"
										target="_blank"
										rel="noopener noreferrer"
										aria-label={t('home.openMonitorsNewTab')}
										class="flex size-6 items-center justify-center rounded text-ink-muted transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
									>
										<ArrowTopRight class="size-3.5" />
									</a>
								{/snippet}
							</Tooltip>
						</div>
					</div>
					<MonitorTable rows={monitorRows} />
				</div>
			</section>
		{/if}
	{/if}

	{#if NodeListDialogComp}
		<NodeListDialogComp
			bind:open={serversDialogOpen}
			title={activeOsTab === '__all__'
				? t('common.servers')
				: (osTabs.find((tab) => tab.id === activeOsTab)?.label ?? t('common.servers'))}
			nodes={visibleNodes}
		/>
		<NodeListDialogComp
			bind:open={rankingDialogOpen}
			title={rankingDialogCard?.title ?? t('home.rankings')}
			nodes={rankingDialogNodes}
		/>
	{/if}
	{#if MonitorListDialogComp}
		<MonitorListDialogComp bind:open={monitorsDialogOpen} rows={monitorRows} />
	{/if}
</div>
