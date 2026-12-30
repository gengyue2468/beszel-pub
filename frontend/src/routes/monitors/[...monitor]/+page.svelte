<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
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
	<div class="center">
		<div class="pagehead">
			<h1>{monitorParam || t('monitors.title')}</h1>
			<UpdatedAt />
		</div>

		<fieldset class="box">
			<legend>{t('common.targets')} ({rows.length})</legend>
			<div class="toolbar toolbar--filter">
				<div class="toolbar__group">
					<input
						class="filter-input"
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
					{#if hasFilter}
						<button type="button" onclick={clearFilter}>{t('common.clearFilter')}</button>
					{/if}
				</div>
			</div>

			{#if beszelStore.loading && allRows.length === 0}
				<LoadingIndicator label={t('sidebar.loadingServers')} />
			{:else if rows.length === 0}
				<p class="empty">
					{#if hasFilter}
						{t('monitors.noTargetsMatch', {
							query: query.trim() || protocolParam.toUpperCase()
						})}
					{:else}
						{t('monitors.noMonitors')}
					{/if}
				</p>
			{:else}
				<MonitorTable {rows} />
			{/if}
		</fieldset>
	</div>
{/key}
