<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import Tooltip from '#lib/components/Tooltip.svelte';
	import { t } from '#lib/stores/i18n.svelte.js';
	import { sidePeek } from '#lib/stores/peek.svelte.js';

	interface Props {
		systemId: string;
		reveal?: boolean;
		class?: string;
	}

	let { systemId, reveal = true, class: className = '' }: Props = $props();

	function handleClick(event: MouseEvent) {
		event.preventDefault();
		event.stopPropagation();
		sidePeek.openSystem(systemId);
	}
</script>

{#snippet triggerButton(props: Record<string, unknown>)}
	<button
		{...props}
		type="button"
		onclick={handleClick}
		aria-label={t('common.openInSidePeek')}
		class="inline-flex h-5 shrink-0 items-center gap-1 rounded border border-line bg-surface-elevated px-1.5 text-[10px] font-medium tracking-wide whitespace-nowrap text-ink-secondary transition-colors hover:border-line-strong hover:bg-surface-tertiary hover:text-ink active:scale-[0.97] {className}"
		style="box-shadow: var(--shadow-sm);"
	>
		<Icon name="sidePeek" class="size-3" />
		<span>{t('common.open')}</span>
	</button>
{/snippet}

{#if reveal}
	<span
		class="pointer-events-none absolute top-1/2 right-0 hidden -translate-y-1/2 items-center opacity-0 transition-opacity duration-150 md:inline-flex md:group-hover/row:pointer-events-auto md:group-hover/row:opacity-100 md:focus-within:pointer-events-auto md:focus-within:opacity-100"
	>
		<Tooltip text={t('common.openInSidePeek')} side="top">
			{#snippet trigger({ props }: { props: Record<string, unknown> })}
				{@render triggerButton(props)}
			{/snippet}
		</Tooltip>
	</span>
{:else}
	<Tooltip text={t('common.openInSidePeek')} side="top">
		{#snippet trigger({ props }: { props: Record<string, unknown> })}
			{@render triggerButton(props)}
		{/snippet}
	</Tooltip>
{/if}
