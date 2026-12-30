<script lang="ts">
	import ServerSortHead from '#lib/components/ServerSortHead.svelte';
	import ServerName from '#lib/components/ServerName.svelte';
	import ServerTags from '#lib/components/ServerTags.svelte';
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import LoadingIndicator from '#lib/components/LoadingIndicator.svelte';
	import CanonicalIcon from '#lib/ui/icon/CanonicalIcon.svelte';
	import {
		appState,
		beszelStore,
		extractOsFamily,
		sortNodes,
		systemHref,
		t,
		type BeszelNode,
		type SidebarSortDir,
		type SidebarSortField
	} from '#lib';
	import {
		formatPercent,
		formatUptime,
		statusBadgeClass,
		statusLabel,
		usageBadgeClass
	} from '#lib/utils/format.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		title: string;
		nodes: BeszelNode[];
	}

	let { title, nodes }: Props = $props();

	let query = $state('');
	const sortField = $derived<SidebarSortField>(appState.state.tableSortField);
	const sortDir = $derived<SidebarSortDir>(appState.state.tableSortDir);

	const visibleNodes = $derived.by<BeszelNode[]>(() => {
		const q = query.trim().toLowerCase();
		const list = q
			? nodes.filter((node) =>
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
				)
			: nodes;
		return sortNodes(list, sortField, sortDir);
	});

	function nodeTitle(node: BeszelNode): string {
		return node.name?.trim() || node.id;
	}
</script>

<div class="page">
	<div class="detail-header">
		<div class="detail-header__main">
			<h1 class="page-title">{title}</h1>
		</div>
		<UpdatedAt />
	</div>

	<div class="card card--flush">
		<div class="card__header">
			<h2 class="card__title"><CanonicalIcon name="machines" size={24} />{t('common.servers')}</h2>
			<div class="toolbar">
				<div class="filter-field">
					<CanonicalIcon name="filter" size={14} class="filter-field__icon" />
					<input
						class="filter-input has-icon"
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
				{#if !beszelStore.loading}
					<span class="count-label">
						{visibleNodes.length}{#if query.trim()}
							/ {nodes.length}{/if}
					</span>
				{/if}
			</div>
		</div>

		{#if beszelStore.loading && nodes.length === 0}
			<div class="empty-state"><LoadingIndicator label={t('sidebar.loadingServers')} /></div>
		{:else if visibleNodes.length === 0}
			<div class="empty-state">
				{#if query.trim()}
					<p>{t('home.noServersMatch', { query: query.trim() })}</p>
					<button type="button" class="p-button is-small" onclick={() => (query = '')}>
						{t('common.clearFilter')}
					</button>
				{:else}
					<p>{beszelStore.loading ? t('sidebar.loadingServers') : t('common.noServers')}</p>
				{/if}
			</div>
		{:else}
			<div class="table-wrap">
				<table class="data-table">
					<thead>
						<tr>
							<ServerSortHead field="name" label={t('common.server')} />
							<th scope="col">OS</th>
							<ServerSortHead field="status" label={t('sort.status')} />
							<ServerSortHead field="cpu" label={t('sort.cpu')} align="right" />
							<ServerSortHead field="memory" label={t('sort.memory')} align="right" />
							<ServerSortHead field="disk" label={t('sort.disk')} align="right" />
							<ServerSortHead field="uptime" label={t('sort.uptime')} align="right" />
						</tr>
					</thead>
					<tbody>
						{#each visibleNodes as node (node.id)}
							<tr>
								<td>
									<div class="server-name-cell">
										<a href={systemHref(node.id)} class="link-strong">
											<ServerName name={nodeTitle(node)} />
										</a>
										<ServerTags tags={node.tags} />
									</div>
								</td>
								<td class="u-muted">{extractOsFamily(node.os)}</td>
								<td>
									<span class="p-badge {statusBadgeClass(node.status)}">
										{statusLabel(node.status)}
									</span>
								</td>
								<td class="is-right">
									<span class="font-num usage-badge {usageBadgeClass(node.cpuPercent)}">
										{formatPercent(node.cpuPercent)}
									</span>
								</td>
								<td class="is-right">
									<span class="font-num usage-badge {usageBadgeClass(node.memoryPercent)}">
										{formatPercent(node.memoryPercent)}
									</span>
								</td>
								<td class="is-right">
									<span class="font-num usage-badge {usageBadgeClass(node.diskPercent)}">
										{formatPercent(node.diskPercent)}
									</span>
								</td>
								<td class="is-right font-num">
									{#if node.status !== 'up' && (node.lastSeenAt || node.updatedAt)}
										{@const lastSeen = node.lastSeenAt ?? node.updatedAt ?? ''}
										<span
											class="u-muted"
											title="{t('system.lastSeen')}: {formatLastSeen(lastSeen, { seconds: true })}"
										>
											{t('system.lastSeen')}
											{formatLastSeen(lastSeen, { seconds: false, suffix: false })}
										</span>
									{:else}
										{formatUptime(node.uptimeSeconds)}
									{/if}
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}
	</div>
</div>
