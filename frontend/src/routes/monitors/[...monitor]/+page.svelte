<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import ActiveFilters from '#lib/components/ActiveFilters.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import TagFilter from '#lib/components/TagFilter.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import { beszelStore, siteConfig, t } from '#lib';
	import {
		filterNodesByOs,
		filterNodesByTags,
		readTagFilter,
		writeTagFilter,
		type FilterChip,
		type TagMatchMode
	} from '#lib/utils/filters.js';
	import { buildOsTabItems, buildTagOptions, collectMonitorRows } from '#lib/utils/home-data.js';

	const monitorParam = $derived((page.params.monitor ?? '').trim());
	const protocolParam = $derived(
		(page.url.searchParams.get('protocol') ?? '').trim().toLowerCase()
	);
	const selectedMonitor = $derived.by(() => {
		if (!monitorParam) return null;
		for (const node of beszelStore.nodes) {
			const found = (node.monitors ?? []).find(
				(monitor) => monitor.target === monitorParam || monitor.id === monitorParam
			);
			if (found) return found;
		}
		return null;
	});
	const pageTitleText = $derived(
		selectedMonitor?.name?.trim() || monitorParam || t('monitors.title')
	);

	let search = $state('');
	const query = $derived(search.trim() || monitorParam);
	const displayQuery = $derived(search.trim() || selectedMonitor?.name?.trim() || monitorParam);

	const osTabs = $derived(buildOsTabItems(beszelStore.nodes));
	const selectedOs = $derived(page.url.searchParams.get('os') ?? '__all__');
	const activeOs = $derived(osTabs.some((tab) => tab.id === selectedOs) ? selectedOs : '__all__');
	const activeOsLabel = $derived(osTabs.find((tab) => tab.id === activeOs)?.label ?? activeOs);
	const osFilteredNodes = $derived(filterNodesByOs(beszelStore.nodes, activeOs));

	const tagFilter = $derived(readTagFilter(page.url.searchParams));
	const selectedTags = $derived(tagFilter.tags);
	const tagMode = $derived(tagFilter.mode);
	const tagOptions = $derived(buildTagOptions(osFilteredNodes));
	const filteredNodes = $derived(filterNodesByTags(osFilteredNodes, selectedTags, tagMode));

	const allRows = $derived(collectMonitorRows(filteredNodes));
	const hasFilter = $derived(
		query.trim().length > 0 ||
			protocolParam.length > 0 ||
			activeOs !== '__all__' ||
			selectedTags.length > 0
	);

	const rows = $derived.by(() => {
		let list = allRows;
		if (protocolParam) {
			list = list.filter((row) => (row.monitor.protocol ?? '').toLowerCase() === protocolParam);
		}
		const q = query.trim().toLowerCase();
		if (!q) return list;
		return list.filter((row) =>
			[
				row.nodeName,
				row.nodeId,
				row.monitor.name ?? '',
				row.monitor.target ?? '',
				row.monitor.id,
				row.monitor.protocol ?? ''
			]
				.join(' ')
				.toLowerCase()
				.includes(q)
		);
	});

	const activeChips = $derived.by<FilterChip[]>(() => {
		const chips: FilterChip[] = [];
		if (activeOs !== '__all__') {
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
		if (protocolParam) {
			chips.push({
				id: `protocol-${protocolParam}`,
				label: t('common.protocol'),
				value: protocolParam.toUpperCase(),
				removeLabel: t('filter.removeFilter', { filter: protocolParam.toUpperCase() }),
				onRemove: clearProtocol
			});
		}
		if (query.trim()) {
			const value = displayQuery;
			chips.push({
				id: 'search',
				label: t('filter.search'),
				value,
				removeLabel: t('filter.removeFilter', { filter: value }),
				onRemove: clearSearch
			});
		}
		return chips;
	});

	function updateUrl(mutate: (params: URLSearchParams) => void, resetPath = false) {
		const url = new URL(page.url.href);
		if (resetPath && monitorParam) url.pathname = '/monitors';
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

	function setTagMode(mode: TagMatchMode) {
		setTagFilter(selectedTags, mode);
	}

	function clearProtocol() {
		updateUrl((params) => params.delete('protocol'));
	}

	function clearSearch() {
		search = '';
		if (monitorParam) updateUrl(() => {}, true);
	}

	function clearAllFilters() {
		search = '';
		updateUrl((params) => {
			params.delete('os');
			params.delete('tags');
			params.delete('tag');
			params.delete('tagMode');
			params.delete('protocol');
		}, true);
	}
</script>

<svelte:head>
	<title>
		{monitorParam ? `${pageTitleText} / ${t('monitors.title')}` : t('monitors.title')} / {siteConfig.title}
	</title>
</svelte:head>

{#key `${monitorParam}|${protocolParam}`}
	<div class="center">
		<div class="pagehead">
			<h1>{pageTitleText}</h1>
			<UpdatedAt />
		</div>

		<fieldset class="box">
			<legend>{t('common.targets')} ({rows.length})</legend>
			<div class="toolbar toolbar--filter">
				<div class="toolbar__group">
					{#if osTabs.length > 2}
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
						bind:value={search}
						type="text"
						placeholder={t('common.filterTargets')}
						aria-label={t('common.filterTargets')}
						autocomplete="off"
						spellcheck="false"
						onkeydown={(event) => {
							if (event.key !== 'Escape') return;
							if (search) search = '';
							else clearAllFilters();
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

			{#if beszelStore.loading && beszelStore.nodes.length === 0}
				<LoadingIndicator label={t('sidebar.loadingServers')} />
			{:else if rows.length === 0}
				<p class="empty">
					{#if hasFilter && (query.trim() || protocolParam)}
						{t('monitors.noTargetsMatch', {
							query: displayQuery || protocolParam.toUpperCase()
						})}
					{:else if activeOs !== '__all__' || selectedTags.length > 0}
						{t('filter.noMatch')}
					{:else}
						{t('monitors.noMonitors')}
					{/if}
				</p>
			{:else}
				<MonitorTable {rows} />
			{/if}
		</fieldset>
	</div>
{/key}
