<script lang="ts">
	import NodePreview from '#lib/components/NodePreview.svelte';
	import BaseSidePeek from '#lib/ui/side-peek/SidePeek.svelte';
	import { sidePeek } from '#lib/stores/peek.svelte.js';
	import { t } from '#lib/stores/i18n.svelte.js';
	import { systemHref } from '#lib/utils/navigation.js';

	const fullPageHref = $derived(sidePeek.payload ? systemHref(sidePeek.payload) : '/');
</script>

<BaseSidePeek
	bind:open={sidePeek.open}
	{fullPageHref}
	labels={{
		title: t('sidePeek.title'),
		close: t('common.closePeek'),
		openAsFullPage: t('common.openAsFullPage'),
		openInNewTab: t('common.openInNewTab'),
		copyLink: t('common.copyLink'),
		copied: t('common.copied'),
		toastCopied: t('toast.linkCopied'),
		toastCopyFailed: t('toast.copyFailed')
	}}
>
	{#if sidePeek.payload}
		{#key sidePeek.payload}
			<NodePreview systemId={sidePeek.payload} chartHeight={220} />
		{/key}
	{/if}
</BaseSidePeek>
