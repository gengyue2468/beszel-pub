<script lang="ts">
	import { t } from '#lib';
	import type { TagMatchMode } from '#lib/utils/filters.js';

	interface Props {
		osLabel?: string;
		tags: string[];
		mode: TagMatchMode;
		count: number;
	}

	let { osLabel, tags, mode, count }: Props = $props();
</script>

{#if osLabel || tags.length > 0}
	<div class="sidebar-scope" role="region" aria-label={t('filter.sidebarScope')}>
		<div class="sidebar-scope__head">
			<strong>{t('filter.sidebarFiltered')}</strong>
			<span aria-hidden="true">/</span>
			<span>{t('filter.sidebarCount', { count })}</span>
		</div>
		<div class="sidebar-scope__items">
			{#if osLabel}<span>{osLabel}</span>{/if}
			{#if tags.length > 0}
				<span>
					{t('filter.taggedWith')}
					{#each tags as tag, index (tag)}
						{#if index > 0}
							{mode === 'all' ? '+' : t('filter.tagOr')}
						{/if}
						"{tag}"
					{/each}
				</span>
			{/if}
		</div>
	</div>
{/if}
