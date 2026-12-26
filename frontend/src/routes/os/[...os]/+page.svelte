<script lang="ts">
	import { page } from '$app/state';
	import SystemList from '#lib/components/SystemList.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import { beszelStore, extractOsFamily, siteConfig, t } from '#lib';

	const osId = $derived((page.params.os ?? '').split('/')[0]?.trim().toLowerCase() ?? '');

	const families = $derived.by(() => {
		const buckets = new Map<string, { id: string; label: string; count: number }>();
		for (const node of beszelStore.nodes) {
			const label = extractOsFamily(node.os);
			const id = label.toLowerCase();
			const entry = buckets.get(id);
			if (entry) {
				entry.count += 1;
			} else {
				buckets.set(id, { id, label, count: 1 });
			}
		}
		return [...buckets.values()].sort((a, b) => {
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
	<div class="page">
		<div class="page-heading">
			<h1 class="page-title">{t('os.title')}</h1>
			<UpdatedAt />
		</div>

		<div class="card card--flush">
			<div class="card__header">
				<h2 class="card__title">{t('os.families')}</h2>
				<span class="count-label">{families.length}</span>
			</div>

			{#if beszelStore.loading && families.length === 0}
				<div class="empty-state"><LoadingIndicator label={t('os.loadingSystems')} /></div>
			{:else if families.length === 0}
				<div class="empty-state">
					{beszelStore.loading ? t('os.loadingSystems') : t('os.noSystems')}
				</div>
			{:else}
				<ul class="os-list">
					{#each families as item (item.id)}
						<li>
							<a href="/os/{encodeURIComponent(item.id)}" class="os-list__row">
								<span class="os-list__name">{item.label}</span>
								<span class="count-label">{item.count}</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</div>
{/if}
