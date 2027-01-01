<script lang="ts">
	import { t } from '#lib';
	import type { FilterChip, TagMatchMode } from '#lib/utils/filters.js';

	interface Props {
		chips: FilterChip[];
		tagMode?: TagMatchMode;
		showTagMode?: boolean;
		onTagModeChange?: (mode: TagMatchMode) => void;
		onClearAll: () => void;
	}

	let {
		chips,
		tagMode = 'all',
		showTagMode = false,
		onTagModeChange,
		onClearAll
	}: Props = $props();
</script>

{#if chips.length > 0}
	<div class="active-filters" role="region" aria-label={t('filter.activeFilters')}>
		<span class="active-filters__label">{t('filter.activeFilters')}:</span>
		{#each chips as chip (chip.id)}
			<button
				type="button"
				class="filter-chip"
				title={chip.removeLabel}
				aria-label={chip.removeLabel}
				onclick={chip.onRemove}
			>
				<span class="filter-chip__label">{chip.label}</span>
				<span class="filter-chip__value">{chip.value}</span>
				<span class="filter-chip__x" aria-hidden="true">×</span>
			</button>
		{/each}
		{#if showTagMode && onTagModeChange}
			<span class="active-filters__mode" role="group" aria-label={t('filter.matchMode')}>
				<button
					type="button"
					class:active={tagMode === 'all'}
					aria-pressed={tagMode === 'all'}
					onclick={() => onTagModeChange('all')}
				>
					{t('filter.matchAll')}
				</button>
				<button
					type="button"
					class:active={tagMode === 'any'}
					aria-pressed={tagMode === 'any'}
					onclick={() => onTagModeChange('any')}
				>
					{t('filter.matchAny')}
				</button>
			</span>
		{/if}
		<button type="button" class="active-filters__clear" onclick={onClearAll}>
			{t('filter.clearAll')}
		</button>
	</div>
{/if}
