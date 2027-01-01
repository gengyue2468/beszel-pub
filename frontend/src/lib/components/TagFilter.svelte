<script lang="ts">
	import { t } from '#lib';
	import type { TagOption } from '#lib/utils/home-data.js';
	import type { TagMatchMode } from '#lib/utils/filters.js';

	interface Props {
		options: TagOption[];
		selected: string[];
		mode: TagMatchMode;
		onChange: (tags: string[]) => void;
		onModeChange: (mode: TagMatchMode) => void;
	}

	let { options, selected, mode, onChange, onModeChange }: Props = $props();

	let sortMode = $state<'alpha' | 'count'>('alpha');
	let detailsEl: HTMLDetailsElement;
	let summaryEl: HTMLElement;

	function handlePointerDown(event: PointerEvent) {
		if (!detailsEl?.open) return;
		const target = event.target;
		if (target instanceof Node && detailsEl.contains(target)) return;
		detailsEl.open = false;
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key !== 'Escape' || !detailsEl?.open) return;
		detailsEl.open = false;
		summaryEl?.focus();
	}

	const available = $derived.by<TagOption[]>(() => {
		const map = new Map(options.map((option) => [option.id, option]));
		for (const tag of selected) {
			if (!map.has(tag)) map.set(tag, { id: tag, label: tag, count: 0 });
		}
		const list = [...map.values()];
		if (sortMode === 'count') {
			return list.sort((a, b) => b.count - a.count || a.label.localeCompare(b.label));
		}
		return list.sort((a, b) =>
			a.label.localeCompare(b.label, undefined, { numeric: true, sensitivity: 'base' })
		);
	});

	function toggle(id: string, checked: boolean) {
		const next = checked ? [...new Set([...selected, id])] : selected.filter((tag) => tag !== id);
		onChange(next);
	}
</script>

<svelte:window onpointerdown={handlePointerDown} onkeydown={handleKeydown} />

<details class="tag-filter" bind:this={detailsEl}>
	<summary class="tag-filter__summary" bind:this={summaryEl}>
		<span>{t('common.tags')}</span>
		{#if selected.length === 0}
			<span class="tag-filter__value">{t('common.allTags')}</span>
		{:else}
			<span class="tag-filter__value">
				{selected.slice(0, 2).join(', ')}{#if selected.length > 2}
					+{selected.length - 2}{/if}
			</span>
		{/if}
	</summary>
	<div class="tag-filter__menu">
		<div class="tag-filter__head">
			<span class="meta">{t('home.filterByTag')}</span>
			<span class="tag-filter__sort" role="group" aria-label={t('filter.sortBy')}>
				<button
					type="button"
					class:active={sortMode === 'alpha'}
					aria-pressed={sortMode === 'alpha'}
					onclick={() => (sortMode = 'alpha')}
				>
					{t('filter.sortAlpha')}
				</button>
				<button
					type="button"
					class:active={sortMode === 'count'}
					aria-pressed={sortMode === 'count'}
					onclick={() => (sortMode = 'count')}
				>
					{t('filter.sortCount')}
				</button>
			</span>
		</div>
		<div class="tag-filter__list">
			{#each available as option (option.id)}
				<label class="tag-filter__option">
					<input
						type="checkbox"
						checked={selected.includes(option.id)}
						onchange={(event) => toggle(option.id, event.currentTarget.checked)}
					/>
					<span class="tag-filter__label">{option.label}</span>
					<span class="meta">{option.count}</span>
				</label>
			{:else}
				<p class="empty">{t('common.noEntries')}</p>
			{/each}
		</div>
		{#if selected.length > 0}
			<div class="tag-filter__footer">
				{#if selected.length > 1}
					<span class="tag-filter__mode" role="group" aria-label={t('filter.matchMode')}>
						<button
							type="button"
							class:active={mode === 'all'}
							aria-pressed={mode === 'all'}
							onclick={() => onModeChange('all')}
						>
							{t('filter.matchAll')}
						</button>
						<button
							type="button"
							class:active={mode === 'any'}
							aria-pressed={mode === 'any'}
							onclick={() => onModeChange('any')}
						>
							{t('filter.matchAny')}
						</button>
					</span>
				{/if}
				<button type="button" onclick={() => onChange([])}>{t('filter.clearTags')}</button>
			</div>
		{/if}
	</div>
</details>
