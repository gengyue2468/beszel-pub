<script lang="ts">
	import BaseSidePeekButton from '#lib/ui/side-peek/SidePeekButton.svelte';
	import { t } from '#lib/stores/i18n.svelte.js';
	import { sidePeek } from '#lib/stores/peek.svelte.js';

	interface Props {
		systemId: string;
		reveal?: boolean;
		class?: string;
	}

	let { systemId, reveal = true, class: className = '' }: Props = $props();
</script>

<BaseSidePeekButton
	onclick={() => sidePeek.openWith(systemId)}
	{reveal}
	label={t('common.open')}
	tooltip={t('common.openInSidePeek')}
	class={className}
/>
