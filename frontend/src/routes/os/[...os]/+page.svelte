<script lang="ts">
	import { page } from '$app/state';
	import { SkeletonBox } from 'skullet/svelte';
	import SystemList from '#lib/components/SystemList.svelte';
	import { beszelStore, extractOsFamily, siteConfig, t } from '#lib';
	import { fadeTransition } from '#lib/utils/ui.js';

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
	<div in:fadeTransition={{ duration: 140 }} class="space-y-5 pb-10">
		<section class="space-y-2.5">
			<h1 class="min-w-0 truncate text-lg font-semibold tracking-tight text-ink">
				{t('os.title')}
			</h1>
		</section>

		<div class="overflow-hidden rounded-md border border-line-subtle">
			<div
				class="flex items-center justify-between gap-2 border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5"
			>
				<h2 class="min-w-0 truncate text-xs font-medium text-ink">{t('os.families')}</h2>
				<span class="font-num text-[11px] text-ink-muted tabular-nums">
					{families.length}
				</span>
			</div>

			{#if beszelStore.loading && families.length === 0}
				<div class="divide-y divide-line-subtle">
					{#each [0, 1, 2] as rowIdx (rowIdx)}
						<div class="flex items-center justify-between gap-3 px-3.5 py-2.5">
							<SkeletonBox width={rowIdx === 0 ? '96px' : '76px'} height="13px" radius="3px" />
							<SkeletonBox width="24px" height="12px" radius="3px" />
						</div>
					{/each}
				</div>
			{:else if families.length === 0}
				<div class="px-3.5 py-8 text-center text-xs text-ink-muted">
					{beszelStore.loading ? t('os.loadingSystems') : t('os.noSystems')}
				</div>
			{:else}
				<ul class="divide-y divide-line-subtle">
					{#each families as item (item.id)}
						<li>
							<a
								href="/os/{encodeURIComponent(item.id)}"
								class="group/row flex items-center justify-between gap-3 px-3.5 py-2 text-xs transition-colors hover:bg-surface-secondary"
							>
								<span
									class="min-w-0 flex-1 truncate font-medium text-ink group-hover/row:underline"
								>
									{item.label}
								</span>
								<span class="shrink-0 font-num text-[11px] text-ink-secondary tabular-nums">
									{item.count}
								</span>
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</div>
{/if}
