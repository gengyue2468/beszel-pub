<script lang="ts">
	import ServerSortHead from '#lib/components/ServerSortHead.svelte';
	import ServerName from '#lib/components/ServerName.svelte';
	import ServerTags from '#lib/components/ServerTags.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import CanonicalIcon from '#lib/ui/icon/CanonicalIcon.svelte';
	import {
		appState,
		appStore,
		beszelStore,
		extractOsFamily,
		siteConfig,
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
	import {
		buildOsTabItems,
		collectMonitorRows,
		computeHomeKpi,
		computeHomeRankings,
		type RankingCardData
	} from '#lib/utils/home-data.js';

	interface OsFamilyRow {
		id: string;
		label: string;
		servers: number;
		online: number;
		avgCpu: number | null;
		avgMemory: number | null;
	}

	const selectedOs = $derived(page.url.searchParams.get('os') ?? appState.state.preferredOs);
	const isReady = $derived(beszelStore.snapshot !== null);
	const isLoading = $derived(beszelStore.loading && !isReady);
	const loadError = $derived(beszelStore.error);

	const osTabs = $derived(buildOsTabItems(beszelStore.nodes));
	const activeOsTab = $derived(
		selectedOs && osTabs.some((tab) => tab.id === selectedOs) ? selectedOs : '__all__'
	);
	const activeOsLabel = $derived(
		activeOsTab === '__all__'
			? null
			: (osTabs.find((tab) => tab.id === activeOsTab)?.label ?? activeOsTab)
	);

	const osFilteredNodes = $derived.by<BeszelNode[]>(() => {
		if (activeOsTab === '__all__') return beszelStore.nodes;
		return beszelStore.nodes.filter(
			(node) => extractOsFamily(node.os).toLowerCase() === activeOsTab
		);
	});

	function averageOnline(
		list: BeszelNode[],
		pick: (node: BeszelNode) => number | null
	): number | null {
		let sum = 0;
		let count = 0;
		for (const node of list) {
			if (node.status !== 'up') continue;
			const value = pick(node);
			if (value === null || value === undefined) continue;
			sum += value;
			count++;
		}
		return count > 0 ? sum / count : null;
	}

	const osRows = $derived.by<OsFamilyRow[]>(() => {
		const buckets = new Map<string, BeszelNode[]>();
		for (const node of beszelStore.nodes) {
			const id = extractOsFamily(node.os).toLowerCase();
			const list = buckets.get(id);
			if (list) list.push(node);
			else buckets.set(id, [node]);
		}
		return [...buckets.entries()]
			.map(([id, list]) => ({
				id,
				label: extractOsFamily(list[0].os),
				servers: list.length,
				online: list.filter((node) => node.status === 'up').length,
				avgCpu: averageOnline(list, (node) => node.cpuPercent),
				avgMemory: averageOnline(list, (node) => node.memoryPercent)
			}))
			.sort((a, b) => {
				if (a.id === 'other') return 1;
				if (b.id === 'other') return -1;
				return a.label.localeCompare(b.label);
			});
	});

	const statusCounts = $derived.by(() => {
		const counts = { up: 0, down: 0, paused: 0, pending: 0, unknown: 0 };
		for (const node of osFilteredNodes) {
			if (node.status in counts) counts[node.status] += 1;
			else counts.unknown += 1;
		}
		return counts;
	});

	const totalServers = $derived(osFilteredNodes.length);
	const onlinePercent = $derived(
		totalServers > 0 ? Math.round((statusCounts.up / totalServers) * 100) : 0
	);
	const donutStyle = $derived.by(() => {
		if (totalServers === 0) {
			return '--dashboard-ok-end: 0%; --dashboard-error-end: 0%; --dashboard-pending-end: 0%';
		}
		const upEnd = (statusCounts.up / totalServers) * 100;
		const downEnd = ((statusCounts.up + statusCounts.down) / totalServers) * 100;
		const pendingEnd =
			((statusCounts.up + statusCounts.down + statusCounts.paused) / totalServers) * 100;
		return `--dashboard-ok-end: ${upEnd}%; --dashboard-error-end: ${downEnd}%; --dashboard-pending-end: ${pendingEnd}%`;
	});
	const serversIntro = $derived.by(() => {
		if (!isReady) return isLoading ? t('sidebar.loadingServers') : t('common.noServers');
		if (beszelStore.nodes.length === 0) return t('common.noServers');
		return t('overview.serversIntro', {
			servers: beszelStore.nodes.length,
			families: osRows.length
		});
	});

	const kpi = $derived(isReady ? computeHomeKpi(osFilteredNodes) : null);

	function splitValueUnit(formatted: string): { num: string; unit: string } {
		const idx = formatted.indexOf(' ');
		if (idx === -1) return { num: formatted, unit: '' };
		return { num: formatted.slice(0, idx), unit: formatted.slice(idx + 1) };
	}

	function resourceAmount(
		value: { num: string; unit: string } | null | undefined,
		total?: string
	): string {
		const used = value ? [value.num, value.unit].filter(Boolean).join(' ') : '-';
		return total ? `${used} / ${total}` : used;
	}

	const kpiView = $derived.by(() => {
		const k = kpi;
		if (!k) return null;
		const mem = splitValueUnit(formatBytes(k.memoryUsedBytes));
		const disk = splitValueUnit(formatBytes(k.diskUsedBytes));
		const swap = splitValueUnit(formatBytes(k.swapUsedBytes));
		const tx = splitValueUnit(formatBytes(k.totalTxBytes));
		const rx = splitValueUnit(formatBytes(k.totalRxBytes));
		const memoryTotal = k.memoryTotalBytes > 0 ? formatBytes(k.memoryTotalBytes) : '';
		const diskTotal = k.diskTotalBytes > 0 ? formatBytes(k.diskTotalBytes) : '';
		const swapTotal = k.swapTotalBytes > 0 ? formatBytes(k.swapTotalBytes) : '';
		const network = formatRateParts(k.totalTxBytesPerSec + k.totalRxBytesPerSec);
		const diskIo = formatRateParts(k.totalDiskReadBytesPerSec + k.totalDiskWriteBytesPerSec);
		return {
			serversHint: t('overview.onlineOf', {
				online: k.onlineServers,
				total: k.totalServers
			}),
			avgCpu: k.avgCpuPercent !== null ? formatPercentNum(k.avgCpuPercent) : null,
			avgMemory: k.avgMemoryPercent !== null ? formatPercentNum(k.avgMemoryPercent) : null,
			avgDisk: k.avgDiskPercent !== null ? formatPercentNum(k.avgDiskPercent) : null,
			totalCpu: k.totalCores > 0 ? `${k.totalCores}C` : null,
			totalThreads: k.totalThreads > 0 ? ` / ${k.totalThreads}T` : '',
			memory: k.memoryTotalBytes > 0 ? mem : null,
			memoryHint:
				k.memoryTotalBytes > 0
					? t('overview.ofTotal', { total: formatBytes(k.memoryTotalBytes) })
					: '',
			disk: k.diskTotalBytes > 0 ? disk : null,
			diskHint:
				k.diskTotalBytes > 0 ? t('overview.ofTotal', { total: formatBytes(k.diskTotalBytes) }) : '',
			swap: k.swapTotalBytes > 0 ? swap : null,
			swapHint:
				k.swapTotalBytes > 0 ? t('overview.ofTotal', { total: formatBytes(k.swapTotalBytes) }) : '',
			network,
			networkHint: `↑ ${formatRate(k.totalTxBytesPerSec)} / ↓ ${formatRate(k.totalRxBytesPerSec)}`,
			diskIo,
			diskIoHint: `R ${formatRate(k.totalDiskReadBytesPerSec)} / W ${formatRate(k.totalDiskWriteBytesPerSec)}`,
			tx: k.totalTxBytes > 0 ? tx : null,
			rx: k.totalRxBytes > 0 ? rx : null,
			memoryTotal,
			diskTotal,
			swapTotal
		};
	});

	const combinedMemoryPercent = $derived.by(() => {
		const k = kpi;
		if (!k || k.memoryTotalBytes + k.swapTotalBytes <= 0) return null;
		return ((k.memoryUsedBytes + k.swapUsedBytes) / (k.memoryTotalBytes + k.swapTotalBytes)) * 100;
	});
	const combinedMemoryRingStyle = $derived.by(() => {
		const total = (kpi?.memoryTotalBytes ?? 0) + (kpi?.swapTotalBytes ?? 0);
		const memoryEnd =
			total > 0 ? Math.min(100, Math.max(0, ((kpi?.memoryUsedBytes ?? 0) / total) * 100)) : 0;
		const usedEnd = Math.min(100, Math.max(memoryEnd, combinedMemoryPercent ?? 0));
		return `--memory-end: ${memoryEnd}%; --memory-used-end: ${usedEnd}%`;
	});
	const netTotalPerSec = $derived((kpi?.totalTxBytesPerSec ?? 0) + (kpi?.totalRxBytesPerSec ?? 0));
	const diskIoTotalPerSec = $derived(
		(kpi?.totalDiskReadBytesPerSec ?? 0) + (kpi?.totalDiskWriteBytesPerSec ?? 0)
	);
	const netRateParts = $derived(formatRateParts(netTotalPerSec));
	const diskIoRateParts = $derived(formatRateParts(diskIoTotalPerSec));
	const netRingStyle = $derived(
		splitRingStyle(kpi?.totalTxBytesPerSec ?? 0, kpi?.totalRxBytesPerSec ?? 0)
	);
	const diskIoRingStyle = $derived(
		splitRingStyle(kpi?.totalDiskReadBytesPerSec ?? 0, kpi?.totalDiskWriteBytesPerSec ?? 0)
	);

	function usageTone(percent: number | null): string {
		if (percent === null) return 'var(--vf-color-border-default)';
		if (percent >= 90) return 'var(--app-error)';
		if (percent >= 75) return 'var(--app-warn)';
		return 'var(--app-positive)';
	}

	function usageRingStyle(percent: number | null): string {
		const value = percent === null ? 0 : Math.max(0, Math.min(100, percent));
		return `--gauge-value: ${value}%; --gauge-color: ${usageTone(percent)}`;
	}

	function splitRingStyle(first: number, second: number): string {
		const total = first + second;
		const end = total > 0 ? (first / total) * 100 : 0;
		return `--split-first-end: ${end}%`;
	}

	const rankings = $derived<RankingCardData[]>(
		isReady ? computeHomeRankings(osFilteredNodes, 5) : []
	);
	const monitorRows = $derived(collectMonitorRows(osFilteredNodes));
	const monitorTargets = $derived(
		new Set(monitorRows.map((row) => (row.monitor.target || row.monitor.id).toLowerCase())).size
	);

	function setSelectedOs(id: string) {
		appStore.getState().setPreferredOs(id);
		const url = new URL(page.url.href);
		if (id === '__all__') url.searchParams.delete('os');
		else url.searchParams.set('os', id);
		void goto(`${url.pathname}${url.search}`, { replace: true, reset: false });
	}

	// Live server table
	let tableQuery = $state('');
	const sortField = $derived<SidebarSortField>(appState.state.tableSortField);
	const sortDir = $derived<SidebarSortDir>(appState.state.tableSortDir);

	const visibleNodes = $derived.by<BeszelNode[]>(() => {
		const q = tableQuery.trim().toLowerCase();
		const list = q
			? osFilteredNodes.filter((node) =>
					[
						node.name ?? '',
						node.id,
						node.os ?? '',
						node.cpuModel ?? '',
						statusLabel(node.status),
						...(node.tags ?? [])
					]
						.join(' ')
						.toLowerCase()
						.includes(q)
				)
			: osFilteredNodes;
		return sortNodes(list, sortField, sortDir);
	});

	function nodeTitle(node: BeszelNode): string {
		return node.name?.trim() || node.id;
	}

	function capacityTitle(used: number | null, total: number | null): string {
		if (used === null && total === null) return '';
		return `${formatBytes(used)} / ${formatBytes(total)}`;
	}

	function networkTotalTitle(node: BeszelNode): string {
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
</script>

{#snippet resourceLegendRow(
	label: string,
	value: string,
	tone: 'ok' | 'info' | null = null,
	stacked = false
)}
	<div
		class="overview-legend-row"
		class:overview-legend-row--stacked={stacked}
		class:overview-legend-row--with-dot={tone !== null}
	>
		<span class="overview-legend-row__label">
			{#if tone}
				<i class="overview-gauge__dot overview-gauge__dot--{tone}"></i>
			{/if}
			{label}
		</span>
		<span class="overview-legend-row__value">{value}</span>
	</div>
{/snippet}

<svelte:head>
	<title>{t('nav.home')} / {siteConfig.title}</title>
</svelte:head>

<div class="dashboard">
	{#if loadError && !isReady}
		<div role="alert" class="error-banner">
			<div class="error-banner__main">
				{#if beszelStore.errorCode}
					<code class="error-banner__code">{beszelStore.errorCode}</code>
				{/if}
				<span class="error-banner__message">{beszelStore.errorMessage ?? loadError}</span>
			</div>
			<button type="button" class="p-button is-small" onclick={() => beszelStore.retry()}>
				{t('common.retry')}
			</button>
		</div>
	{:else if isLoading}
		<div class="dashboard-loading"><LoadingIndicator label={t('home.loadingOverview')} /></div>
	{:else}
		<div class="overview-tabs-row">
			{#if osTabs.length > 2}
				<Tabs
					items={osTabs}
					value={activeOsTab}
					onChange={setSelectedOs}
					ariaLabel={t('home.filterByOs')}
					labels={{ scrollLeft: t('tabs.scrollLeft'), scrollRight: t('tabs.scrollRight') }}
				/>
			{/if}
			<UpdatedAt />
		</div>

		<div class="dashboard-columns">
			<div class="dashboard-column">
				<section
					class="dashboard-card overview-card overview-card--servers"
					aria-label={t('home.liveServers')}
				>
					<div class="overview-card__header">
						<h2 class="dashboard-card__title">
							<CanonicalIcon name="machines" size={24} />
							{t('home.liveServers')}
						</h2>
						<div class="toolbar">
							<div class="filter-field">
								<CanonicalIcon name="filter" size={14} class="filter-field__icon" />
								<input
									class="filter-input has-icon"
									bind:value={tableQuery}
									type="text"
									placeholder={t('common.filterServers')}
									aria-label={t('common.filterServers')}
									autocomplete="off"
									spellcheck="false"
									onkeydown={(event) => {
										if (event.key === 'Escape') tableQuery = '';
									}}
								/>
							</div>
							<span class="count-label">
								{visibleNodes.length}{#if tableQuery.trim()}
									/ {osFilteredNodes.length}{/if}
							</span>
						</div>
					</div>

					{#if visibleNodes.length === 0}
						<div class="empty-state">
							{#if tableQuery.trim()}
								<p>{t('home.noServersMatch', { query: tableQuery.trim() })}</p>
								<button type="button" class="p-button is-small" onclick={() => (tableQuery = '')}>
									{t('common.clearFilter')}
								</button>
							{:else}
								<p>{t('common.noServers')}</p>
							{/if}
						</div>
					{:else}
						<div class="table-wrap">
							<table class="data-table">
								<thead>
									<tr>
										<ServerSortHead field="name" label={t('common.server')} />
										<ServerSortHead field="status" label={t('sort.status')} />
										<ServerSortHead field="cpu" label={t('sort.cpu')} align="right" />
										<ServerSortHead field="memory" label={t('sort.memory')} align="right" />
										<ServerSortHead field="disk" label={t('sort.disk')} align="right" />
										<ServerSortHead field="network" label={t('sort.network')} align="right" />
										<ServerSortHead field="load" label={t('sort.load')} align="right" />
										<ServerSortHead field="uptime" label={t('sort.uptime')} align="right" />
									</tr>
								</thead>
								<tbody>
									{#each visibleNodes as node (node.id)}
										<tr>
											<td>
												<div class="server-name-cell">
													<a href={systemHref(node.id)} class="link-strong" title={nodeTitle(node)}>
														<ServerName name={nodeTitle(node)} />
													</a>
													<ServerTags tags={node.tags} />
												</div>
											</td>
											<td>
												<span class="p-badge {statusBadgeClass(node.status)}">
													{statusLabel(node.status)}
												</span>
											</td>
											<td class="is-right">
												<span class="usage-badge {usageBadgeClass(node.cpuPercent)}">
													{formatPercent(node.cpuPercent)}
												</span>
											</td>
											<td
												class="is-right"
												title={capacityTitle(node.memoryUsedBytes, node.memoryTotalBytes)}
											>
												<span class="usage-badge {usageBadgeClass(node.memoryPercent)}">
													{formatPercent(node.memoryPercent)}
												</span>
											</td>
											<td
												class="is-right"
												title={capacityTitle(node.diskUsedBytes, node.diskTotalBytes)}
											>
												<span class="usage-badge {usageBadgeClass(node.diskPercent)}">
													{formatPercent(node.diskPercent)}
												</span>
											</td>
											<td
												class="is-right font-num overview-network-cell"
												title={networkTotalTitle(node)}
											>
												{#if node.network?.txBytesPerSecond !== null || node.network?.rxBytesPerSecond !== null}
													↑ {formatRate(node.network?.txBytesPerSecond)} / ↓ {formatRate(
														node.network?.rxBytesPerSecond
													)}
												{:else}
													<span class="u-muted">-</span>
												{/if}
											</td>
											<td
												class="is-right font-num"
												title={formatLoadTooltip(node.loadAverage) || undefined}
											>
												{formatLoad(node.loadAverage)}
											</td>
											<td class="is-right font-num">
												{#if node.status !== 'up' && (node.lastSeenAt || node.updatedAt)}
													{@const lastSeen = node.lastSeenAt ?? node.updatedAt ?? ''}
													<span
														class="u-muted"
														title="{t('system.lastSeen')}: {formatLastSeen(lastSeen, {
															seconds: true
														})}"
													>
														{formatLastSeen(lastSeen, {
															seconds: false,
															suffix: false
														})}
													</span>
												{:else}
													{formatUptime(node.uptimeSeconds)}
												{/if}
											</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
					<div class="dashboard-card__footer">
						<a href="/systems">{t('overview.systemsList')}</a>
					</div>
				</section>

				{#if monitorRows.length > 0}
					<section
						class="dashboard-card overview-card overview-card--monitors"
						aria-label={t('monitors.title')}
					>
						<div class="overview-card__header">
							<h2 class="dashboard-card__title">
								<CanonicalIcon name="connected" size={24} />
								{t('monitors.title')}
							</h2>
							<p class="overview-card__meta">
								{t('overview.monitorsIntro', {
									monitors: monitorRows.length,
									targets: monitorTargets
								})}
							</p>
						</div>
						<MonitorTable rows={monitorRows} />
						<div class="dashboard-card__footer">
							<a href="/monitors">{t('overview.monitorsList')}</a>
						</div>
					</section>
				{/if}
			</div>

			<div class="dashboard-column">
				<section
					class="dashboard-card overview-card overview-card--fleet"
					aria-label={t('overview.fleetStatus')}
				>
					<div class="overview-card__header">
						<h2 class="dashboard-card__title">
							<CanonicalIcon name="status" size={24} />
							{t('overview.fleetStatus')}
						</h2>
						{#if activeOsLabel}
							<span class="overview-tag" title={activeOsLabel}>{activeOsLabel}</span>
						{/if}
					</div>
					<p class="overview-fleet-card__intro">
						{isReady && totalServers > 0
							? t('overview.onlineOf', { online: statusCounts.up, total: totalServers })
							: t('common.noServers')}
					</p>

					<div class="overview-fleet-summary">
						<div
							class="dashboard-donut"
							style={donutStyle}
							role="img"
							aria-label={t('overview.onlineOf', {
								online: statusCounts.up,
								total: totalServers
							})}
						>
							<span>{isReady && totalServers > 0 ? `${onlinePercent}%` : '-'}</span>
						</div>
						<div class="dashboard-legend overview-fleet-legend">
							<div>
								<span><i class="dashboard-dot dashboard-dot--ok"></i>{t('status.up')}</span>
								<strong>{isReady ? statusCounts.up : '-'}</strong>
							</div>
							<div>
								<span><i class="dashboard-dot dashboard-dot--error"></i>{t('status.down')}</span>
								<strong>{isReady ? statusCounts.down : '-'}</strong>
							</div>
							<div>
								<span><i class="dashboard-dot dashboard-dot--warn"></i>{t('status.paused')}</span>
								<strong>{isReady ? statusCounts.paused : '-'}</strong>
							</div>
							<div>
								<span>
									<i class="dashboard-dot"></i>{t('status.pending')} / {t('status.unknown')}
								</span>
								<strong>{isReady ? statusCounts.pending + statusCounts.unknown : '-'}</strong>
							</div>
						</div>
					</div>

					<div class="dashboard-card__footer">
						<a href="/systems">{t('overview.systemsList')}</a>
					</div>
				</section>

				<section
					class="dashboard-card overview-card overview-resource-card"
					aria-label={t('system.cpu')}
				>
					<h2 class="dashboard-card__title">
						<CanonicalIcon name="cpu" size={24} />{t('system.cpu')}
					</h2>
					<div class="overview-gauge-cell">
						<div
							class="overview-gauge"
							style={usageRingStyle(kpi?.avgCpuPercent ?? null)}
							role="img"
							aria-label="{t('home.avgCpu')} {formatPercent(kpi?.avgCpuPercent)}"
						>
							<span>{formatPercent(kpi?.avgCpuPercent)}</span>
						</div>
						<div class="overview-gauge__body">
							{@render resourceLegendRow(
								t('home.totalCpu'),
								`${kpiView?.totalCpu ?? '-'}${kpiView?.totalThreads ?? ''}`
							)}
						</div>
					</div>
				</section>

				<section
					class="dashboard-card overview-card overview-resource-card"
					aria-label={t('system.memory')}
				>
					<h2 class="dashboard-card__title">
						<CanonicalIcon name="memory" size={24} />{t('system.memory')} / {t('system.swap')}
					</h2>
					<div class="overview-gauge-cell">
						<div
							class="overview-gauge overview-gauge--memory"
							style={combinedMemoryRingStyle}
							role="img"
							aria-label="{t('system.memory')} / {t('system.swap')}: {formatPercent(
								combinedMemoryPercent
							)}"
						>
							<span>{formatPercent(combinedMemoryPercent)}</span>
						</div>
						<div class="overview-gauge__body">
							{@render resourceLegendRow(
								t('home.memoryUsed'),
								resourceAmount(kpiView?.memory, kpiView?.memoryTotal),
								'ok',
								true
							)}
							{@render resourceLegendRow(
								t('home.swapUsed'),
								resourceAmount(kpiView?.swap, kpiView?.swapTotal),
								'info',
								true
							)}
						</div>
					</div>
				</section>

				<section
					class="dashboard-card overview-card overview-resource-card"
					aria-label={t('system.disk')}
				>
					<h2 class="dashboard-card__title">
						<CanonicalIcon name="storage" size={24} />{t('system.disk')}
					</h2>
					<div class="overview-gauge-cell">
						<div
							class="overview-gauge"
							style={usageRingStyle(kpi?.avgDiskPercent ?? null)}
							role="img"
							aria-label="{t('home.avgDisk')} {formatPercent(kpi?.avgDiskPercent)}"
						>
							<span>{formatPercent(kpi?.avgDiskPercent)}</span>
						</div>
						<div class="overview-gauge__body">
							{@render resourceLegendRow(
								t('home.diskUsed'),
								resourceAmount(kpiView?.disk, kpiView?.diskTotal),
								null,
								true
							)}
						</div>
					</div>
				</section>

				<section
					class="dashboard-card overview-card overview-resource-card"
					aria-label={t('system.network')}
				>
					<h2 class="dashboard-card__title">
						<CanonicalIcon name="network" size={24} />{t('system.network')}
					</h2>
					<div class="overview-gauge-cell">
						<div
							class="overview-gauge overview-gauge--split"
							class:is-empty={netTotalPerSec <= 0}
							style={netRingStyle}
							role="img"
							aria-label="{t('home.networkIo')} {formatRate(netTotalPerSec)}"
						>
							<span class="overview-gauge__center--rate">
								<strong>{netRateParts?.num ?? '-'}</strong>
								{#if netRateParts}<small>{netRateParts.unit}</small>{/if}
							</span>
						</div>
						<div class="overview-gauge__body">
							{@render resourceLegendRow(
								t('overview.upload'),
								formatRate(kpi?.totalTxBytesPerSec),
								'info'
							)}
							{@render resourceLegendRow(
								t('overview.download'),
								formatRate(kpi?.totalRxBytesPerSec),
								'ok'
							)}
							{@render resourceLegendRow(t('home.totalTx'), resourceAmount(kpiView?.tx))}
							{@render resourceLegendRow(t('home.totalRx'), resourceAmount(kpiView?.rx))}
						</div>
					</div>
				</section>

				<section
					class="dashboard-card overview-card overview-resource-card"
					aria-label={t('system.diskIo')}
				>
					<h2 class="dashboard-card__title">
						<CanonicalIcon name="disk-io" size={24} />{t('system.diskIo')}
					</h2>
					<div class="overview-gauge-cell">
						<div
							class="overview-gauge overview-gauge--split"
							class:is-empty={diskIoTotalPerSec <= 0}
							style={diskIoRingStyle}
							role="img"
							aria-label="{t('home.diskIo')} {formatRate(diskIoTotalPerSec)}"
						>
							<span class="overview-gauge__center--rate">
								<strong>{diskIoRateParts?.num ?? '-'}</strong>
								{#if diskIoRateParts}<small>{diskIoRateParts.unit}</small>{/if}
							</span>
						</div>
						<div class="overview-gauge__body">
							{@render resourceLegendRow(
								t('overview.read'),
								formatRate(kpi?.totalDiskReadBytesPerSec),
								'info'
							)}
							{@render resourceLegendRow(
								t('overview.write'),
								formatRate(kpi?.totalDiskWriteBytesPerSec),
								'ok'
							)}
						</div>
					</div>
				</section>

				<section class="dashboard-card" aria-label={t('os.title')}>
					<h2 class="dashboard-card__title">
						<CanonicalIcon name="applications" size={24} />
						{t('os.title')}
					</h2>
					<p class="dashboard-card__intro">{serversIntro}</p>
					<div class="table-wrap">
						<table class="data-table">
							<thead>
								<tr>
									<th scope="col">OS</th>
									<th scope="col" class="is-right">{t('common.servers')}</th>
									<th scope="col" class="is-right">{t('status.up')}</th>
									<th scope="col" class="is-right">{t('home.avgCpu')}</th>
									<th scope="col" class="is-right">{t('home.avgMemory')}</th>
								</tr>
							</thead>
							<tbody>
								{#if !isReady}
									<tr>
										<td colspan="5" class="u-muted">
											{isLoading ? t('sidebar.loadingServers') : t('common.noServers')}
										</td>
									</tr>
								{:else if osRows.length === 0}
									<tr>
										<td colspan="5" class="u-muted">{t('common.noServers')}</td>
									</tr>
								{:else}
									{#each osRows as family (family.id)}
										<tr>
											<td>
												<a href={`/os/${encodeURIComponent(family.id)}`}>{family.label}</a>
											</td>
											<td class="is-right font-num">{family.servers}</td>
											<td class="is-right font-num">{family.online}</td>
											<td class="is-right font-num">{formatPercent(family.avgCpu)}</td>
											<td class="is-right font-num">{formatPercent(family.avgMemory)}</td>
										</tr>
									{/each}
								{/if}
							</tbody>
						</table>
					</div>
					<div class="dashboard-card__footer">
						<a href="/os">{t('os.title')}</a>
					</div>
				</section>

				<section class="dashboard-card" aria-label={t('home.topResourceUsage')}>
					<h2 class="dashboard-card__title">
						<CanonicalIcon name="chart" size={24} />
						{t('home.rankings')}
					</h2>
					{#if !isReady}
						<div class="empty-state">
							{isLoading ? t('home.loadingRankings') : t('common.noEntries')}
						</div>
					{:else}
						<div class="rankings-grid rankings-grid--overview">
							{#each rankings as card (card.id)}
								<div class="ranking-card">
									<h3 class="ranking-card__title">{card.title}</h3>
									{#if card.entries.length === 0}
										<p class="ranking-empty">{t('common.noEntries')}</p>
									{:else}
										<ul class="ranking-list">
											{#each card.entries as entry (`${card.id}-${entry.nodeId}`)}
												<li class="ranking-row">
													<div class="ranking-row__main">
														<a
															href={systemHref(entry.nodeId)}
															class="ranking-row__name link-strong"
															title={entry.nodeName}
														>
															<ServerName name={entry.nodeName} />
														</a>
													</div>
													<span class="ranking-row__value font-num">
														{#if card.unit === 'percent'}
															{formatPercent(entry.value)}
														{:else}
															{@const rate = formatRateParts(entry.value)}
															{#if rate}
																{rate.num}<span class="metric-cell__unit">{rate.unit}</span>
															{:else}
																-
															{/if}
														{/if}
													</span>
												</li>
											{/each}
										</ul>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
				</section>
			</div>
		</div>
	{/if}
</div>
