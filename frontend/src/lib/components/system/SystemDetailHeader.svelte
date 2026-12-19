<script lang="ts">
	import { page } from '$app/state';
	import { ArrowTopRight, Check, Link2 } from 'svelte-radix';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import { systemHref, t, type BeszelNode } from '#lib';
	import { CopyState } from '#lib/utils/clipboard.svelte.js';
	import { statusBadgeClass, statusLabel } from '#lib/utils/format.js';
	import { summarizeHardware, summarizeOs } from '#lib/utils/system-detail.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		systemId: string;
		displayName: string;
		node: BeszelNode | null;
	}

	let { systemId, displayName, node }: Props = $props();

	const clipboard = new CopyState();
	const copied = $derived(clipboard.copied);
	const osSummary = $derived(summarizeOs(node));
	const hardwareSummary = $derived(summarizeHardware(node));
	const hasPrimarySpecs = $derived(Boolean(osSummary || hardwareSummary));

	async function copyCurrentLink() {
		const url = new URL(page.url.pathname + page.url.search, window.location.origin).href;
		await clipboard.copy(url, t('toast.linkCopied'), t('toast.copyFailed'));
	}
</script>

<section class="space-y-3">
	<div class="flex min-w-0 flex-wrap items-center justify-between gap-2">
		<div class="flex min-w-0 items-center gap-2">
			<h1 class="max-w-full min-w-0 truncate text-lg font-semibold tracking-tight text-ink">
				{displayName}
			</h1>
			{#if node}
				<span
					class="inline-flex shrink-0 items-center rounded-sm px-1.5 py-0.5 text-[11px] font-medium {statusBadgeClass(
						node.status
					)}"
				>
					{statusLabel(node.status)}
				</span>
				{#if node.status !== 'up' && node.updatedAt}
					<span
						class="shrink-0 font-num text-[11px] text-ink-muted tabular-nums"
						title={formatLastSeen(node.updatedAt, { seconds: true })}
					>
						{t('system.lastSeen')}
						{formatLastSeen(node.updatedAt)}
					</span>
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

	{#if hasPrimarySpecs}
		<div
			class="grid grid-cols-1 divide-y divide-line-subtle overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/35 {osSummary &&
			hardwareSummary
				? 'sm:grid-cols-2 sm:divide-x sm:divide-y-0'
				: ''}"
		>
			{#if osSummary}
				<div class="min-w-0 px-3.5 py-2.5">
					<p class="text-[11px] text-ink-muted uppercase">{t('system.system')}</p>
					<p class="mt-0.5 truncate text-xs text-ink-secondary" title={osSummary}>
						{osSummary}
					</p>
				</div>
			{/if}
			{#if hardwareSummary}
				<div class="min-w-0 px-3.5 py-2.5">
					<p class="text-[11px] text-ink-muted uppercase">{t('system.cpu')}</p>
					<p class="mt-0.5 truncate text-xs text-ink-secondary" title={hardwareSummary}>
						{hardwareSummary}
					</p>
				</div>
			{/if}
		</div>
	{/if}
</section>
