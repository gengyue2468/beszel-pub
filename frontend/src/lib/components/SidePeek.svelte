<script lang="ts">
	import type { TransitionConfig } from 'svelte/transition';
	import { Check, DoubleArrowRight, ArrowTopRight, Link2 } from 'svelte-radix';
	import Icon from '#lib/components/Icon.svelte';
	import NodePreview from '#lib/components/NodePreview.svelte';
	import Tooltip from '#lib/components/Tooltip.svelte';
	import { CopyState } from '#lib/utils/clipboard.svelte.js';
	import { easeOutExpo, fadeTransition as fadeBackdrop } from '#lib/utils/ui.js';
	import { sidePeek } from '#lib/stores/peek.svelte.js';
	import { t } from '#lib/stores/i18n.svelte.js';
	import { systemHref } from '#lib/utils/navigation.js';

	const clipboard = new CopyState();
	const copied = $derived(clipboard.copied);

	const fullPageHref = $derived(sidePeek.systemId ? systemHref(sidePeek.systemId) : '/');

	function slideRight(_node: Element, params: { duration?: number } = {}): TransitionConfig {
		return {
			duration: params.duration ?? 220,
			easing: easeOutExpo,
			css: (t) => `transform: translateX(${(1 - t) * 100}%);`
		};
	}

	function copyLink() {
		void clipboard.copy(new URL(fullPageHref, window.location.origin).href);
	}

	function handleWindowKeydown(event: KeyboardEvent) {
		if (sidePeek.open && event.key === 'Escape') {
			sidePeek.close();
		}
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

{#if sidePeek.open && sidePeek.systemId}
	<!-- Mobile backdrop; desktop stays interactive so another row can be opened -->
	<button
		type="button"
		transition:fadeBackdrop
		onclick={() => sidePeek.close()}
		aria-label={t('common.closePeek')}
		class="fixed inset-0 z-40 bg-black/45 backdrop-blur-[1px] md:hidden"
	></button>

	<aside
		in:slideRight={{ duration: 220 }}
		out:slideRight={{ duration: 170 }}
		aria-label={t('sidePeek.title')}
		class="fixed top-0 right-0 bottom-0 z-50 flex w-full max-w-[540px] flex-col border-l border-line bg-surface text-ink"
		style="box-shadow: var(--shadow-popover);"
	>
		<div
			class="flex h-9 shrink-0 items-center justify-between gap-2 border-b border-line-subtle px-3"
		>
			<div class="flex items-center gap-0.5">
				<Tooltip text={t('common.closePeek')} side="bottom">
					{#snippet trigger({ props })}
						<button
							{...props}
							type="button"
							onclick={() => sidePeek.close()}
							aria-label={t('common.closePeek')}
							class="flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
						>
							<DoubleArrowRight class="size-3.5" />
						</button>
					{/snippet}
				</Tooltip>

				<Tooltip text={t('common.openAsFullPage')} side="bottom">
					{#snippet trigger({ props })}
						<a
							{...props}
							href={fullPageHref}
							onclick={() => sidePeek.close()}
							aria-label={t('common.openAsFullPage')}
							class="flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
						>
							<Icon name="expand" class="size-3.5" />
						</a>
					{/snippet}
				</Tooltip>
			</div>

			<div class="flex items-center gap-0.5">
				<Tooltip text={copied ? t('common.copied') : t('common.copyLink')} side="bottom">
					{#snippet trigger({ props })}
						<button
							{...props}
							type="button"
							onclick={copyLink}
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
							href={fullPageHref}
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

		<div class="sidebar-scroll flex-1 overflow-y-auto p-5">
			{#key sidePeek.systemId}
				<NodePreview systemId={sidePeek.systemId} chartHeight={220} />
			{/key}
		</div>
	</aside>
{/if}
