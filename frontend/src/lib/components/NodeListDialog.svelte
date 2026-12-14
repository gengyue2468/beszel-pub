<script lang="ts">
	import Dialog from '#lib/ui/dialog/Dialog.svelte';
	import NodePreview from '#lib/components/NodePreview.svelte';
	import { extractOsFamily, systemHref, t, type BeszelNode } from '#lib';
	import { statusLabel } from '#lib/utils/format.js';

	interface Props {
		open: boolean;
		title: string;
		subtitle?: string;
		nodes: BeszelNode[];
	}

	let { open = $bindable(false), title, subtitle, nodes }: Props = $props();

	let selectedId = $state<string | null>(null);

	const activeId = $derived(
		selectedId && nodes.some((node) => node.id === selectedId) ? selectedId : (nodes[0]?.id ?? null)
	);

	const fullPageHref = $derived(activeId ? systemHref(activeId) : undefined);

	function nodeTitle(node: BeszelNode): string {
		return node.name?.trim() || node.id;
	}
</script>

<Dialog
	bind:open
	{title}
	{subtitle}
	{fullPageHref}
	size="xl"
	flush
	labels={{
		openAsFullPage: t('common.openAsFullPage'),
		openInNewTab: t('common.openInNewTab'),
		copyLink: t('common.copyLink'),
		copied: t('common.copied'),
		toastCopied: t('toast.linkCopied'),
		toastCopyFailed: t('toast.copyFailed'),
		close: t('common.close')
	}}
>
	<div class="grid max-h-[calc(82svh-2.25rem)] grid-cols-1 md:grid-cols-[248px_minmax(0,1fr)]">
		<div
			class="sidebar-scroll max-h-56 space-y-0.5 overflow-y-auto border-b border-line-subtle p-2.5 md:max-h-none md:border-r md:border-b-0"
		>
			{#each nodes as node (node.id)}
				{@const active = node.id === activeId}
				<button
					type="button"
					onclick={() => (selectedId = node.id)}
					aria-current={active ? 'true' : undefined}
					class="flex w-full items-center justify-between gap-2 rounded px-2 py-1.5 text-left text-xs transition-colors {active
						? 'bg-surface-active font-medium text-ink'
						: 'text-ink-secondary hover:bg-surface-hover hover:text-ink'}"
				>
					<span class="min-w-0 flex-1 truncate">{nodeTitle(node)}</span>
					<span class="shrink-0 text-[10px] whitespace-nowrap text-ink-muted">
						{extractOsFamily(node.os)}
					</span>
					<span class="shrink-0 text-[10px] whitespace-nowrap text-ink-muted">
						{statusLabel(node.status)}
					</span>
				</button>
			{/each}
		</div>

		<div class="sidebar-scroll min-w-0 overflow-y-auto p-4">
			{#if activeId}
				{#key activeId}
					<NodePreview systemId={activeId} chartHeight={240} />
				{/key}
			{:else}
				<div
					class="flex h-[320px] items-center justify-center rounded border border-line-subtle text-xs text-ink-muted"
				>
					{t('common.noServers')}
				</div>
			{/if}
		</div>
	</div>
</Dialog>
