<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { SkeletonBox } from 'skullet/svelte';
	import { MagnifyingGlass } from 'svelte-radix';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import { beszelStore, siteConfig, t } from '#lib';
	import { collectMonitorRows } from '#lib/utils/home-data.js';
	import { fadeTransition } from '#lib/utils/ui.js';

	const monitorParam = $derived((page.params.monitor ?? '').trim());

	let search = $state('');
	const query = $derived(search.trim() || monitorParam);

	function clearFilter() {
		search = '';
		if (monitorParam) void goto('/monitors');
	}

	const allRows = $derived(collectMonitorRows(beszelStore.nodes));

	const rows = $derived.by(() => {
		const q = query.trim().toLowerCase();
		if (!q) return allRows;
		return allRows.filter((row) =>
			[
				row.nodeName,
				row.nodeId,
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

{#key monitorParam}
	<div in:fadeTransition={{ duration: 140 }} class="space-y-5 pb-10">
		<section class="space-y-2.5">
			<h1 class="min-w-0 truncate text-lg font-semibold tracking-tight text-ink">
				{monitorParam || t('monitors.title')}
			</h1>
		</section>

		<div class="overflow-hidden rounded-md border border-line-subtle">
			<div
				class="flex items-center justify-between gap-2 border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5"
			>
				<h2 class="min-w-0 truncate text-xs font-medium text-ink">{t('common.targets')}</h2>
				<div class="flex shrink-0 items-center gap-2">
					<div class="relative">
						<MagnifyingGlass
							class="pointer-events-none absolute top-1/2 left-2 size-3 -translate-y-1/2 text-ink-muted"
						/>
						<input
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
							class="h-6 w-32 rounded border border-line-subtle bg-surface pr-2 pl-6 text-[11px] text-ink transition-colors outline-none placeholder:text-ink-muted focus:border-accent sm:w-44"
						/>
					</div>
					{#if !beszelStore.loading}
						<span class="font-num text-[11px] text-ink-muted tabular-nums">
							{rows.length}{#if query.trim()}<span class="opacity-70">/ {allRows.length}</span>{/if}
						</span>
					{/if}
				</div>
			</div>

			{#if beszelStore.loading && allRows.length === 0}
				<div class="divide-y divide-line-subtle">
					{#each [0, 1, 2, 3] as rowIdx (rowIdx)}
						<div class="flex items-center justify-between gap-4 px-3.5 py-2.5">
							<div class="flex items-center gap-3">
								<SkeletonBox width="120px" height="12px" radius="3px" />
								<SkeletonBox width="96px" height="12px" radius="3px" />
							</div>
							<div class="flex items-center gap-4">
								<SkeletonBox width="48px" height="12px" radius="3px" />
								<SkeletonBox width="48px" height="12px" radius="3px" />
								<SkeletonBox width="36px" height="16px" radius="3px" />
							</div>
						</div>
					{/each}
				</div>
			{:else if rows.length === 0}
				<div
					class="flex flex-col items-center gap-2 px-3.5 py-8 text-center text-xs text-ink-muted"
				>
					{#if query.trim()}
						<p>{t('monitors.noTargetsMatch', { query: query.trim() })}</p>
						<button
							type="button"
							onclick={clearFilter}
							class="rounded border border-line px-2 py-0.5 text-[11px] text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
						>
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
