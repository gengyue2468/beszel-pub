<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import CanonicalIcon from '#lib/ui/icon/CanonicalIcon.svelte';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import { beszelStore, siteConfig, t } from '#lib';
	import { collectMonitorRows } from '#lib/utils/home-data.js';

	const monitorParam = $derived((page.params.monitor ?? '').trim());
	const protocolParam = $derived(
		(page.url.searchParams.get('protocol') ?? '').trim().toLowerCase()
	);

	let search = $state('');
	const query = $derived(search.trim() || monitorParam);
	const hasFilter = $derived(query.trim().length > 0 || protocolParam.length > 0);

	function clearFilter() {
		search = '';
		if (monitorParam || protocolParam) void goto('/monitors');
	}

	const allRows = $derived(collectMonitorRows(beszelStore.nodes));

	const rows = $derived.by(() => {
		let list = allRows;
		if (protocolParam) {
			list = list.filter((row) => (row.monitor.protocol ?? '').toLowerCase() === protocolParam);
		}
		const q = query.trim().toLowerCase();
		if (!q) return list;
		return list.filter((row) =>
			[
				row.nodeName,
				row.nodeId,
				row.monitor.name ?? '',
				row.monitor.target ?? '',
				row.monitor.id,
				row.monitor.protocol ?? ''
			]
				.join(' ')
				.toLowerCase()
				.includes(q)
		);
	});
</script>

<svelte:head>
	<title>
		{monitorParam ? `${monitorParam} / ${t('monitors.title')}` : t('monitors.title')} / {siteConfig.title}
	</title>
</svelte:head>

{#key `${monitorParam}|${protocolParam}`}
	<div class="page">
		<div class="page-heading">
			<h1 class="page-title">{monitorParam || t('monitors.title')}</h1>
			<UpdatedAt />
		</div>

		<div class="card card--flush">
			<div class="card__header">
				<h2 class="card__title">
					<CanonicalIcon name="connected" size={24} />{t('common.targets')}
				</h2>
				<div class="toolbar">
					<div class="filter-field">
						<CanonicalIcon name="filter" size={14} class="filter-field__icon" />
						<input
							class="filter-input has-icon"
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
						/>
					</div>
					{#if !beszelStore.loading}
						<span class="count-label">
							{rows.length}{#if hasFilter}
								/ {allRows.length}{/if}
						</span>
					{/if}
				</div>
			</div>

			{#if beszelStore.loading && allRows.length === 0}
				<div class="empty-state"><LoadingIndicator label={t('sidebar.loadingServers')} /></div>
			{:else if rows.length === 0}
				<div class="empty-state">
					{#if hasFilter}
						<p>
							{t('monitors.noTargetsMatch', {
								query: query.trim() || protocolParam.toUpperCase()
							})}
						</p>
						<button type="button" class="p-button is-small" onclick={clearFilter}>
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
