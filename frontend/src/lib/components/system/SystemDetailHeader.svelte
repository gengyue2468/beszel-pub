<script lang="ts">
	import { page } from '$app/state';
	import { SkeletonBox } from 'skullet/svelte';
	import { ArrowTopRight, Check, Link2 } from 'svelte-radix';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import { systemHref, t, type BeszelNode } from '#lib';
	import { CopyState } from '#lib/utils/clipboard.svelte.js';
	import { formatPercent, statusBadgeClass, statusLabel } from '#lib/utils/format.js';
	import { summarizeCpu } from '#lib/utils/system-detail.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		systemId: string;
		displayName: string;
		node: BeszelNode | null;
		loading?: boolean;
	}

	let { systemId, displayName, node, loading = false }: Props = $props();

	const clipboard = new CopyState();
	const copied = $derived(clipboard.copied);
	const specItems = $derived.by<Array<{ id: string; label: string; value: string }>>(() => {
		if (!node) return [];
		const list: Array<{ id: string; label: string; value: string }> = [];
		if (node.os) list.push({ id: 'os', label: t('system.system'), value: node.os });
		if (node.kernel) list.push({ id: 'kernel', label: t('preview.kernel'), value: node.kernel });
		const cpu = summarizeCpu(node);
		if (cpu) list.push({ id: 'cpu', label: t('system.cpu'), value: cpu });
		if (node.arch) list.push({ id: 'arch', label: t('preview.arch'), value: node.arch });
		return list;
	});
	const specGridClass = $derived(
		specItems.length >= 4
			? 'grid-cols-2 divide-x divide-y lg:grid-cols-4 lg:divide-y-0'
			: specItems.length === 3
				? 'grid-cols-1 divide-y sm:grid-cols-3 sm:divide-x sm:divide-y-0'
				: specItems.length === 2
					? 'grid-cols-1 divide-y sm:grid-cols-2 sm:divide-x sm:divide-y-0'
					: 'grid-cols-1'
	);

	async function copyCurrentLink() {
		const url = new URL(page.url.pathname + page.url.search, window.location.origin).href;
		await clipboard.copy(url, t('toast.linkCopied'), t('toast.copyFailed'));
	}
</script>

<section class="space-y-3">
	<div class="flex min-w-0 flex-wrap items-center justify-between gap-2">
		<div class="flex min-w-0 items-center gap-2">
			{#if loading}
				<SkeletonBox width="160px" height="22px" radius="4px" />
				<SkeletonBox width="44px" height="20px" radius="4px" />
			{:else}
				<h1 class="max-w-full min-w-0 truncate text-lg font-semibold tracking-tight text-ink">
					{displayName}
				</h1>
				{#if node}
					{@const batteryPct = node.battery?.percent ?? null}
					<span
						class="inline-flex shrink-0 items-center rounded-sm px-1.5 py-0.5 text-[11px] font-medium {statusBadgeClass(
							node.status
						)}"
					>
						{statusLabel(node.status)}
					</span>
					{#if batteryPct !== null}
						<Tooltip text="{t('system.battery')}: {formatPercent(batteryPct)}" side="bottom">
							{#snippet trigger({ props })}
								<span
									{...props}
									class="inline-flex shrink-0 items-center rounded-sm bg-surface-hover px-1.5 py-0.5 font-num text-[11px] font-medium text-ink-secondary tabular-nums"
								>
									{t('system.battery')}
									{Math.round(batteryPct)}%
								</span>
							{/snippet}
						</Tooltip>
					{/if}
					{#if node.status !== 'up' && node.updatedAt}
						<Tooltip text={formatLastSeen(node.updatedAt, { seconds: true })} side="bottom">
							{#snippet trigger({ props })}
								<span {...props} class="shrink-0 font-num text-[11px] text-ink-muted tabular-nums">
									{t('system.lastSeen')}
									{formatLastSeen(node.updatedAt)}
								</span>
							{/snippet}
						</Tooltip>
					{/if}
				{/if}
			{/if}
		</div>

		<div class="flex shrink-0 items-center gap-0.5">
			<Tooltip text={copied ? t('common.copied') : t('common.copyLink')} side="bottom">
				{#snippet trigger({ props })}
					<button
						{...props}
						type="button"
						onclick={() => void copyCurrentLink()}
						aria-label={t('common.copyLink')}
						class="flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
					>
						{#if copied}
							<Check class="size-3.5 text-status-ok" />
						{:else}
							<Link2 class="size-3.5" />
						{/if}
					</button>
				{/snippet}
			</Tooltip>

			<Tooltip text={t('common.openInNewTab')} side="bottom">
				{#snippet trigger({ props })}
					<a
						{...props}
						href={systemHref(systemId)}
						target="_blank"
						rel="noopener noreferrer"
						aria-label={t('common.openInNewTab')}
						class="flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
					>
						<ArrowTopRight class="size-3.5" />
					</a>
				{/snippet}
			</Tooltip>
		</div>
	</div>

	{#if loading}
		<div
			class="grid grid-cols-2 divide-x divide-y divide-line-subtle overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/35 lg:grid-cols-4 lg:divide-y-0"
		>
			{#each [t('system.system'), t('preview.kernel'), t('system.cpu'), t('preview.arch')] as label, idx (label)}
				<div class="min-w-0 px-3.5 py-2.5">
					<p class="text-[11px] text-ink-muted uppercase">{label}</p>
					<div class="mt-0.5 flex h-4 items-center">
						<SkeletonBox
							width={idx === 2 ? '82%' : idx === 1 ? '72%' : idx === 0 ? '60%' : '48px'}
							height="12px"
							radius="3px"
						/>
					</div>
				</div>
			{/each}
		</div>
	{:else if specItems.length > 0}
		<div
			class="grid divide-line-subtle overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/35 {specGridClass}"
		>
			{#each specItems as item (item.id)}
				<Tooltip text={item.value} side="bottom">
					{#snippet trigger({ props })}
						<div {...props} class="min-w-0 px-3.5 py-2.5">
							<p class="text-[11px] text-ink-muted uppercase">{item.label}</p>
							<p class="mt-0.5 truncate text-xs text-ink-secondary">
								{item.value}
							</p>
						</div>
					{/snippet}
				</Tooltip>
			{/each}
		</div>
	{/if}
</section>
