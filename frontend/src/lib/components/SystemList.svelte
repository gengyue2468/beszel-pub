<script lang="ts">
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import ResourceUsage from '#lib/components/ResourceUsage.svelte';
	import ServerTable from '#lib/components/ServerTable.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import { beszelStore, t, type BeszelNode } from '#lib';
	import { statusLabel } from '#lib/utils/format.js';
	import { computeHomeKpi, computeHomeRankings } from '#lib/utils/home-data.js';

	interface Props {
		title: string;
		nodes: BeszelNode[];
	}

	let { title, nodes }: Props = $props();

	let query = $state('');

	const visibleNodes = $derived.by<BeszelNode[]>(() => {
		const q = query.trim().toLowerCase();
		if (!q) return nodes;
		return nodes.filter((node) =>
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

	const counts = $derived.by(() => {
		const out = { up: 0, down: 0, paused: 0, pending: 0, unknown: 0 };
		for (const node of nodes) out[node.status] += 1;
		return out;
	});
	const isReady = $derived(beszelStore.snapshot !== null);
	const isLoading = $derived(beszelStore.loading && !isReady);
	const kpi = $derived(isReady ? computeHomeKpi(nodes) : null);
	const rankings = $derived(isReady ? computeHomeRankings(nodes, 5) : []);
</script>

<div class="center">
	<div class="pagehead">
		<h1>{title}</h1>
		<UpdatedAt />
	</div>

	<fieldset class="box">
		<legend>{t('common.servers')} ({nodes.length})</legend>
		<div class="toolbar toolbar--filter">
			<div class="toolbar__group">
				<input
					class="filter-input"
					bind:value={query}
					type="text"
					placeholder={t('common.filterServers')}
					aria-label={t('common.filterServers')}
					autocomplete="off"
					spellcheck="false"
					onkeydown={(event) => {
						if (event.key === 'Escape') query = '';
					}}
				/>
			</div>
		</div>

		{#if beszelStore.loading && nodes.length === 0}
			<LoadingIndicator label={t('sidebar.loadingServers')} />
		{:else if visibleNodes.length === 0}
			<p class="empty">
				{#if query.trim()}
					{t('home.noServersMatch', { query: query.trim() })}
					<button type="button" onclick={() => (query = '')}>{t('common.clearFilter')}</button>
				{:else}
					{beszelStore.loading ? t('sidebar.loadingServers') : t('common.noServers')}
				{/if}
			</p>
		{:else}
			<ServerTable nodes={visibleNodes} />
		{/if}
	</fieldset>
</div>

<aside class="rightinfo" aria-label={t('overview.fleetStatus')}>
	<fieldset class="box">
		<legend>{t('overview.fleetStatus')}</legend>
		<dl class="kv">
			<dt>{t('status.up')}</dt>
			<dd><span class="dot dot-ok"></span>{counts.up}</dd>
			<dt>{t('status.down')}</dt>
			<dd><span class="dot dot-error"></span>{counts.down}</dd>
			<dt>{t('status.paused')}</dt>
			<dd><span class="dot dot-warn"></span>{counts.paused}</dd>
			<dt>{t('status.pending')} / {t('status.unknown')}</dt>
			<dd><span class="dot"></span>{counts.pending + counts.unknown}</dd>
		</dl>
	</fieldset>

	<ResourceUsage {kpi} {rankings} loading={isLoading} />
</aside>
