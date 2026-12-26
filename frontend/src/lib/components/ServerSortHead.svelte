<script lang="ts">
	import TableSortHead from './TableSortHead.svelte';
	import { appState, appStore, SIDEBAR_SORT_OPTIONS, type SidebarSortField } from '#lib';

	let {
		field,
		label,
		align = 'left'
	}: { field: SidebarSortField; label: string; align?: 'left' | 'right' } = $props();

	const direction = $derived(
		appState.state.tableSortField !== field
			? 'none'
			: appState.state.tableSortDir === 'asc'
				? 'ascending'
				: 'descending'
	);

	function toggleSort() {
		const state = appState.state;
		const next =
			state.tableSortField === field
				? state.tableSortDir === 'asc'
					? 'desc'
					: 'asc'
				: (SIDEBAR_SORT_OPTIONS.find((option) => option.id === field)?.defaultDir ?? 'asc');
		appStore.getState().setTableSort(field, next);
	}
</script>

<TableSortHead {label} {align} {direction} onclick={toggleSort} />
