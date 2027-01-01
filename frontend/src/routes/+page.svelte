<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import ResourceUsage from '#lib/components/ResourceUsage.svelte';
	import ServerTable from '#lib/components/ServerTable.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import {
		appState,
		appStore,
		beszelStore,
		extractOsFamily,
		siteConfig,
		t,
		type BeszelNode
	} from '#lib';
	import { statusLabel } from '#lib/utils/format.js';
	import {
		buildOsTabItems,
		collectMonitorRows,
		computeHomeKpi,
		computeHomeRankings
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
		for (const node of osFilteredNodes) counts[node.status] += 1;
		return counts;
	});

	const totalServers = $derived(osFilteredNodes.length);
	const notOnline = $derived(totalServers - statusCounts.up);
	const overallTone = $derived(
		!isReady || totalServers === 0
			? ''
			: statusCounts.down > 0
				? 'down'
				: notOnline > 0
					? 'degraded'
					: 'operational'
	);
	const overallLabel = $derived.by(() => {
		if (!isReady) return isLoading ? t('home.loadingOverview') : t('common.noServers');
		if (totalServers === 0) return t('common.noServers');
		if (notOnline === 0) return t('overview.allOnline');
		return t('overview.someOffline', { count: notOnline });
	});

	const kpi = $derived(isReady ? computeHomeKpi(osFilteredNodes) : null);
	const rankings = $derived(isReady ? computeHomeRankings(osFilteredNodes, 5) : []);
	const monitorRows = $derived(collectMonitorRows(osFilteredNodes));

	let tableQuery = $state('');
	const visibleNodes = $derived.by<BeszelNode[]>(() => {
		const q = tableQuery.trim().toLowerCase();
		if (!q) return osFilteredNodes;
		return osFilteredNodes.filter((node) =>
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
		);
	});

	function setSelectedOs(id: string) {
		appStore.getState().setPreferredOs(id);
		const url = new URL(page.url.href);
		if (id === '__all__') url.searchParams.delete('os');
		else url.searchParams.set('os', id);
		void goto(`${url.pathname}${url.search}`, { replace: true, reset: false });
	}
</script>

<svelte:head>
	<title>{t('nav.home')} / {siteConfig.title}</title>
</svelte:head>

<div class="center">
	<div class="pagehead">
		<h1>{t('nav.home')}</h1>
		<UpdatedAt />
	</div>

	{#if loadError && !isReady}
		<div class="errorbox" role="alert">
			{loadError}
			<button type="button" onclick={() => beszelStore.retry()}>{t('common.retry')}</button>
		</div>
	{:else if isLoading}
		<LoadingIndicator label={t('home.loadingOverview')} />
	{:else}
		<div class="statusline {overallTone ? `status-${overallTone}` : ''}">
			<div class="statusline-main">
				<b>{overallLabel}</b>
				<span class="meta">
					{statusCounts.up}
					{t('status.up')} / {statusCounts.down}
					{t('status.down')} /
					{statusCounts.paused}
					{t('status.paused')} /
					{statusCounts.pending + statusCounts.unknown}
					{t('status.pending')}
					{#if kpi && kpi.totalCores > 0}
						/ {kpi.totalCores}C/{kpi.totalThreads}T
					{/if}
				</span>
			</div>
		</div>

		<fieldset class="box">
			<legend>{t('common.servers')} ({visibleNodes.length})</legend>
			<div class="toolbar toolbar--filter">
				<div class="toolbar__group">
					{#if osTabs.length > 2}
						<select
							aria-label={t('home.filterByOs')}
							value={activeOsTab}
							onchange={(event) => setSelectedOs(event.currentTarget.value)}
						>
							{#each osTabs as tab (tab.id)}
								<option value={tab.id}>{tab.label}</option>
							{/each}
						</select>
					{/if}
					<input
						class="filter-input"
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
			</div>

			{#if visibleNodes.length === 0}
				<p class="empty">
					{#if tableQuery.trim()}
						{t('home.noServersMatch', { query: tableQuery.trim() })}
						<button type="button" onclick={() => (tableQuery = '')}>
							{t('common.clearFilter')}
						</button>
					{:else}
						{t('common.noServers')}
					{/if}
				</p>
			{:else}
				<ServerTable nodes={visibleNodes} />
			{/if}
			<p class="small"><a href="/systems">{t('overview.systemsList')}</a></p>
		</fieldset>

		{#if monitorRows.length > 0}
			<fieldset class="box">
				<legend>{t('monitors.title')} ({monitorRows.length})</legend>
				<MonitorTable rows={monitorRows} />
				<p class="small"><a href="/monitors">{t('overview.monitorsList')}</a></p>
			</fieldset>
		{/if}
	{/if}
</div>

<aside class="rightinfo">
	<ResourceUsage {kpi} {rankings} loading={isLoading} />

	{#if osRows.length > 0}
		<fieldset class="box">
			<legend>{t('os.title')}</legend>
			<ul class="itemlist">
				{#each osRows as family (family.id)}
					<li>
						<span class="grow">
							<a href={`/os/${encodeURIComponent(family.id)}`}>{family.label}</a>
						</span>
						<span class="count meta">{family.online} / {family.servers}</span>
					</li>
				{/each}
			</ul>
		</fieldset>
	{/if}
</aside>
