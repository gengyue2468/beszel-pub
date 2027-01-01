<script lang="ts">
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import ServerName from '#lib/components/ServerName.svelte';
	import ServerTags from '#lib/components/ServerTags.svelte';
	import { t, type BeszelNode } from '#lib';
	import { statusTone, statusLabel } from '#lib/utils/format.js';
	import { tagFilterHref } from '#lib/utils/filters.js';

	interface Props {
		displayName: string;
		node: BeszelNode | null;
	}

	let { displayName, node }: Props = $props();
</script>

<div class="breadcrumb"><a href="/systems">{t('nav.systems')}</a></div>
<div class="pagehead">
	<div class="pagehead-title">
		<h1><ServerName name={displayName} /></h1>
		{#if node}
			<span class="tone-{statusTone(node.status)}">{statusLabel(node.status)}</span>
			<ServerTags
				tags={node.tags}
				max={4}
				hrefFor={(tag: string) => tagFilterHref('/systems', [tag])}
			/>
		{/if}
	</div>
	<UpdatedAt value={node?.updatedAt} />
</div>
