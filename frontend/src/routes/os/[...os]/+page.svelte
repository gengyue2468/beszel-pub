<script lang="ts">
	import { page } from '$app/state';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import SystemList from '#lib/components/SystemList.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import { beszelStore, extractOsFamily, siteConfig, t, type BeszelNode } from '#lib';
	import { formatPercent } from '#lib/utils/format.js';

	const osId = $derived((page.params.os ?? '').split('/')[0]?.trim().toLowerCase() ?? '');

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

	const families = $derived.by(() => {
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
				count: list.length,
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

	const family = $derived(families.find((item) => item.id === osId) ?? null);
	const familyLabel = $derived(family?.label ?? osId);
	const nodes = $derived(
		osId ? beszelStore.nodes.filter((node) => extractOsFamily(node.os).toLowerCase() === osId) : []
	);
</script>

<svelte:head>
	<title>{familyLabel || t('os.title')} / {siteConfig.title}</title>
</svelte:head>

{#if osId}
	{#key osId}
		<SystemList {nodes} title={familyLabel} />
	{/key}
{:else}
	<div class="center">
		<div class="pagehead">
			<h1>{t('os.title')}</h1>
			<UpdatedAt />
		</div>

		<fieldset class="box">
			<legend>{t('os.families')} ({families.length})</legend>
			{#if beszelStore.loading && families.length === 0}
				<LoadingIndicator label={t('os.loadingSystems')} />
			{:else if families.length === 0}
				<p class="empty">
					{beszelStore.loading ? t('os.loadingSystems') : t('os.noSystems')}
				</p>
			{:else}
				<div class="table-scroll">
					<table class="data-table">
						<thead>
							<tr>
								<th scope="col">OS</th>
								<th scope="col" class="num">{t('common.servers')}</th>
								<th scope="col" class="num">{t('status.up')}</th>
								<th scope="col" class="num">{t('home.avgCpu')}</th>
								<th scope="col" class="num">{t('home.avgMemory')}</th>
							</tr>
						</thead>
						<tbody>
							{#each families as item (item.id)}
								<tr>
									<td><a href="/os/{encodeURIComponent(item.id)}">{item.label}</a></td>
									<td class="num">{item.count}</td>
									<td class="num">{item.online}</td>
									<td class="num">{formatPercent(item.avgCpu)}</td>
									<td class="num">{formatPercent(item.avgMemory)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		</fieldset>
	</div>
{/if}
