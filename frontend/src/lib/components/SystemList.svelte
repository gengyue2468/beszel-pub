<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import ActiveFilters from '#lib/components/ActiveFilters.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import ResourceUsage from '#lib/components/ResourceUsage.svelte';
	import ServerTable from '#lib/components/ServerTable.svelte';
	import SidebarFilterScope from '#lib/components/SidebarFilterScope.svelte';
	import TagFilter from '#lib/components/TagFilter.svelte';
	import TagSummary from '#lib/components/TagSummary.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import { beszelStore, t, type BeszelNode } from '#lib';
	import { statusLabel } from '#lib/utils/format.js';
	import {
		filterNodesByOs,
		filterNodesByTags,
		readTagFilter,
		toggleTag,
		writeTagFilter,
		type FilterChip,
		type TagMatchMode
	} from '#lib/utils/filters.js';
	import {
		buildOsTabItems,
		buildTagOptions,
		computeHomeKpi,
		computeHomeRankings
	} from '#lib/utils/home-data.js';

	interface Props {
		title: string;
		nodes: BeszelNode[];
	}

	let { title, nodes }: Props = $props();

	let query = $state('');

	const showOsFilter = $derived(page.url.pathname === '/systems');
	const osTabs = $derived(showOsFilter ? buildOsTabItems(nodes) : []);
	const selectedOs = $derived(
		showOsFilter ? (page.url.searchParams.get('os') ?? '__all__') : '__all__'
	);
	const activeOs = $derived(osTabs.some((tab) => tab.id === selectedOs) ? selectedOs : '__all__');
	const activeOsLabel = $derived(osTabs.find((tab) => tab.id === activeOs)?.label ?? activeOs);
	const osFilteredNodes = $derived(filterNodesByOs(nodes, activeOs));

	const tagFilter = $derived(readTagFilter(page.url.searchParams));
	const selectedTags = $derived(tagFilter.tags);
	const tagMode = $derived(tagFilter.mode);
	const tagOptions = $derived(buildTagOptions(osFilteredNodes));
	const tagFilteredNodes = $derived(filterNodesByTags(osFilteredNodes, selectedTags, tagMode));

	const visibleNodes = $derived.by<BeszelNode[]>(() => {
		const q = query.trim().toLowerCase();
		if (!q) return tagFilteredNodes;
		return tagFilteredNodes.filter((node) =>
			[
				node.name ?? '',
				node.id,
				node.os ?? '',
				node.cpuModel ?? '',
				statusLabel(node.status),
				...(node.tags ?? [])
			]
				.join(' ')
				.toLowerCase()
				.includes(q)
		);
	});

	const counts = $derived.by(() => {
		const out = { up: 0, down: 0, paused: 0, pending: 0, unknown: 0 };
		for (const node of tagFilteredNodes) out[node.status] += 1;
		return out;
	});
	const isReady = $derived(beszelStore.snapshot !== null);
	const isLoading = $derived(beszelStore.loading && !isReady);
	const kpi = $derived(isReady ? computeHomeKpi(tagFilteredNodes) : null);
	const rankings = $derived(isReady ? computeHomeRankings(tagFilteredNodes, 5) : []);

	const activeChips = $derived.by<FilterChip[]>(() => {
		const chips: FilterChip[] = [];
		if (showOsFilter && activeOs !== '__all__') {
			chips.push({
				id: `os-${activeOs}`,
				label: t('filter.os'),
				value: activeOsLabel,
				removeLabel: t('filter.removeFilter', { filter: activeOsLabel }),
				onRemove: () => setSelectedOs('__all__')
			});
		}
		for (const tag of selectedTags) {
			chips.push({
				id: `tag-${tag}`,
				label: t('filter.tag'),
				value: tag,
				removeLabel: t('filter.removeFilter', { filter: tag }),
				onRemove: () =>
					setTagFilter(
						selectedTags.filter((item) => item !== tag),
						tagMode
					)
			});
		}
		if (query.trim()) {
			const value = query.trim();
			chips.push({
				id: 'search',
				label: t('filter.search'),
				value,
				removeLabel: t('filter.removeFilter', { filter: value }),
				onRemove: () => {
					query = '';
				}
			});
		}
		return chips;
	});

	function updateUrl(mutate: (params: URLSearchParams) => void) {
		const url = new URL(page.url.href);
		mutate(url.searchParams);
		void goto(`${url.pathname}${url.search}`, { replace: true, reset: false });
	}

	function setSelectedOs(osId: string) {
		updateUrl((params) => {
			if (osId === '__all__') params.delete('os');
			else params.set('os', osId);
		});
	}

	function setTagFilter(tags: string[], mode: TagMatchMode = tagMode) {
		updateUrl((params) => writeTagFilter(params, tags, mode));
	}

	function toggleSelectedTag(tag: string) {
		setTagFilter(toggleTag(selectedTags, tag), tagMode);
	}

	function setTagMode(mode: TagMatchMode) {
		setTagFilter(selectedTags, mode);
	}

	function clearAllFilters() {
		query = '';
		updateUrl((params) => {
			params.delete('os');
			params.delete('tags');
			params.delete('tag');
			params.delete('tagMode');
		});
	}
</script>

<div class="center">
	<div class="pagehead">
		<h1>{title}</h1>
		<UpdatedAt />
	</div>

	<fieldset class="box">
		<legend>{t('common.servers')} ({visibleNodes.length})</legend>
		<div class="toolbar toolbar--filter">
			<div class="toolbar__group">
				{#if showOsFilter && osTabs.length > 2}
					<span class="filter-select-wrap">
						<select
							class="filter-select"
							aria-label={t('home.filterByOs')}
							value={activeOs}
							onchange={(event) => setSelectedOs(event.currentTarget.value)}
						>
							{#each osTabs as tab (tab.id)}
								<option value={tab.id}>{tab.label}</option>
							{/each}
						</select>
					</span>
				{/if}
				{#if tagOptions.length > 0 || selectedTags.length > 0}
					<TagFilter
						options={tagOptions}
						selected={selectedTags}
						mode={tagMode}
						onChange={(tags: string[]) => setTagFilter(tags, tagMode)}
						onModeChange={setTagMode}
					/>
				{/if}
				<input
					class="filter-input"
					bind:value={query}
					type="text"
					placeholder={t('common.filterServers')}
					aria-label={t('common.filterServers')}
					autocomplete="off"
					spellcheck="false"
					onkeydown={(event) => {
						if (event.key === 'Escape') query = '';
					}}
				/>
			</div>
		</div>

		<ActiveFilters
			chips={activeChips}
			{tagMode}
			showTagMode={selectedTags.length > 1}
			onTagModeChange={setTagMode}
			onClearAll={clearAllFilters}
		/>

		{#if beszelStore.loading && nodes.length === 0}
			<LoadingIndicator label={t('sidebar.loadingServers')} />
		{:else if visibleNodes.length === 0}
			<p class="empty">
				{#if query.trim()}
					{t('home.noServersMatch', { query: query.trim() })}
					<button type="button" onclick={() => (query = '')}>{t('common.clearFilter')}</button>
				{:else if activeChips.length > 0}
					{t('filter.noMatch')}
					<button type="button" onclick={clearAllFilters}>{t('filter.clearAll')}</button>
				{:else}
					{beszelStore.loading ? t('sidebar.loadingServers') : t('common.noServers')}
				{/if}
			</p>
		{:else}
			<ServerTable nodes={visibleNodes} {selectedTags} onTagClick={toggleSelectedTag} />
		{/if}
	</fieldset>
</div>

<aside class="rightinfo" aria-label={t('overview.fleetStatus')}>
	<SidebarFilterScope
		osLabel={showOsFilter && activeOs !== '__all__' ? activeOsLabel : undefined}
		tags={selectedTags}
		mode={tagMode}
		count={tagFilteredNodes.length}
	/>
	<fieldset class="box">
		<legend>{t('overview.fleetStatus')}</legend>
		<dl class="kv">
			<dt>{t('status.up')}</dt>
			<dd><span class="dot dot-ok"></span>{counts.up}</dd>
			<dt>{t('status.down')}</dt>
			<dd><span class="dot dot-error"></span>{counts.down}</dd>
			<dt>{t('status.paused')}</dt>
			<dd><span class="dot dot-warn"></span>{counts.paused}</dd>
			<dt>{t('status.pending')} / {t('status.unknown')}</dt>
			<dd><span class="dot"></span>{counts.pending + counts.unknown}</dd>
		</dl>
	</fieldset>

	<ResourceUsage {kpi} {rankings} loading={isLoading} />

	<TagSummary nodes={osFilteredNodes} selected={selectedTags} onToggle={toggleSelectedTag} />
</aside>
