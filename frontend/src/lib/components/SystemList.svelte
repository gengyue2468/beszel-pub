<script lang="ts">
	import { DropdownMenu } from 'bits-ui';
	import { SkeletonBox } from 'skullet/svelte';
	import { ArrowDown, ArrowUp, CaretSort, MagnifyingGlass } from 'svelte-radix';
	import SidePeekButton from '#lib/components/SidePeekButton.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import {
		SIDEBAR_SORT_OPTIONS,
		appState,
		appStore,
		beszelStore,
		extractOsFamily,
		sortNodes,
		systemHref,
		t,
		type BeszelNode,
		type SidebarSortDir,
		type SidebarSortField,
		type SidebarSortOption
	} from '#lib';
	import { formatPercent, statusBadgeClass, statusLabel } from '#lib/utils/format.js';
	import { formatLastSeen } from '#lib/utils/time.js';
	import { fadeTransition, scaleFadeTransition } from '#lib/utils/ui.js';

	interface Props {
		title: string;
		nodes: BeszelNode[];
	}

	let { title, nodes }: Props = $props();

	let query = $state('');
	const sortField = $derived<SidebarSortField>(appState.state.tableSortField);
	const sortDir = $derived<SidebarSortDir>(appState.state.tableSortDir);
	let sortMenuOpen = $state(false);

	const sortTooltip = $derived.by(() => {
		const label = t(`sort.${sortField}`);
		const dirLabel =
			sortField === 'name'
				? sortDir === 'asc'
					? 'A–Z'
					: 'Z–A'
				: sortDir === 'asc'
					? t('sort.asc')
					: t('sort.desc');
		return t('sort.tooltip', { label, dir: dirLabel });
	});

	const isCustomSort = $derived(sortField !== 'name' || sortDir !== 'asc');

	const visibleNodes = $derived.by<BeszelNode[]>(() => {
		const q = query.trim().toLowerCase();
		const list = q
			? nodes.filter((node) =>
					[node.name ?? '', node.id, node.os ?? '', node.cpuModel ?? '', statusLabel(node.status)]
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

	function selectSortOption(opt: SidebarSortOption) {
		const nextDir = sortField === opt.id ? (sortDir === 'asc' ? 'desc' : 'asc') : opt.defaultDir;
		appStore.getState().setTableSort(opt.id, nextDir);
	}

	function sortMenuTransition(node: Element, params: { duration?: number } = {}) {
		return scaleFadeTransition(node, { duration: params.duration ?? 140, y: -4, scale: 0.96 });
	}
</script>

<div in:fadeTransition={{ duration: 140 }} class="space-y-5 pb-10">
	<section class="space-y-2.5">
		<div class="flex min-w-0 items-center justify-between gap-2">
			<h1 class="min-w-0 truncate text-lg font-semibold tracking-tight text-ink">{title}</h1>

			<DropdownMenu.Root bind:open={sortMenuOpen}>
				<Tooltip text={sortTooltip} side="bottom">
					{#snippet trigger({ props: tipProps })}
						<DropdownMenu.Trigger
							{...tipProps}
							type="button"
							aria-label={sortTooltip}
							class="flex size-7 shrink-0 items-center justify-center rounded transition-colors hover:bg-surface-hover active:scale-95 {isCustomSort ||
							sortMenuOpen
								? 'text-ink'
								: 'text-ink-muted hover:text-ink'}"
						>
							<CaretSort class="size-4" />
						</DropdownMenu.Trigger>
					{/snippet}
				</Tooltip>

				<DropdownMenu.Portal>
					<DropdownMenu.Content forceMount side="bottom" align="end" sideOffset={6}>
						{#snippet child({ wrapperProps, props, open: isOpen })}
							{#if isOpen}
								<div
									{...wrapperProps}
									style="{typeof wrapperProps.style === 'string'
										? wrapperProps.style
										: ''}; z-index: 60;"
								>
									<div
										{...props}
										in:sortMenuTransition|global={{ duration: 140 }}
										out:sortMenuTransition={{ duration: 110 }}
										class="w-40 rounded-md border border-line bg-surface-elevated p-1 text-xs text-ink outline-none"
										style="box-shadow: var(--shadow-popover);"
									>
										<p
											class="px-2 py-1 text-[10px] font-medium tracking-wide text-ink-muted uppercase"
										>
											{t('common.sortBy')}
										</p>
										{#each SIDEBAR_SORT_OPTIONS as opt (opt.id)}
											{@const active = sortField === opt.id}
											<DropdownMenu.Item
												onSelect={() => selectSortOption(opt)}
												class="flex cursor-pointer items-center justify-between gap-2 rounded px-2 py-1 transition-colors outline-none data-highlighted:bg-surface-hover {active
													? 'font-medium text-ink'
													: 'text-ink-secondary data-highlighted:text-ink'}"
											>
												<span>{t(`sort.${opt.id}`)}</span>
												{#if active}
													<span class="inline-flex items-center text-accent">
														{#if sortDir === 'asc'}
															<ArrowUp class="size-3" />
														{:else}
															<ArrowDown class="size-3" />
														{/if}
													</span>
												{/if}
											</DropdownMenu.Item>
										{/each}
									</div>
								</div>
							{/if}
						{/snippet}
					</DropdownMenu.Content>
				</DropdownMenu.Portal>
			</DropdownMenu.Root>
		</div>
	</section>

	<div class="overflow-hidden rounded-md border border-line-subtle">
		<div
			class="flex items-center justify-between gap-2 border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5"
		>
			<h2 class="min-w-0 truncate text-xs font-medium text-ink">{t('common.servers')}</h2>
			<div class="flex shrink-0 items-center gap-2">
				<div class="relative">
					<MagnifyingGlass
						class="pointer-events-none absolute top-1/2 left-2 size-3 -translate-y-1/2 text-ink-muted"
					/>
					<input
						bind:value={query}
						type="text"
						placeholder={t('common.filterServers')}
						aria-label={t('common.filterServers')}
						autocomplete="off"
						spellcheck="false"
						onkeydown={(event) => {
							if (event.key === 'Escape') query = '';
						}}
						class="h-6 w-32 rounded border border-line-subtle bg-surface pr-2 pl-6 text-[11px] text-ink transition-colors outline-none placeholder:text-ink-muted focus:border-accent sm:w-44"
					/>
				</div>
				{#if !beszelStore.loading}
					<span class="font-num text-[11px] text-ink-muted tabular-nums">
						{visibleNodes.length}{#if query.trim()}<span class="opacity-70">
								/ {nodes.length}
							</span>{/if}
					</span>
				{/if}
			</div>
		</div>

		{#if beszelStore.loading && nodes.length === 0}
			<div class="divide-y divide-line-subtle">
				{#each [0, 1, 2, 3, 4] as rowIdx (rowIdx)}
					<div class="flex items-center justify-between gap-3 px-3.5 py-2.5">
						<div class="flex items-center gap-2">
							<SkeletonBox
								width={rowIdx % 2 === 0 ? '132px' : '108px'}
								height="13px"
								radius="3px"
							/>
							<SkeletonBox width="48px" height="16px" radius="3px" />
						</div>
						<div class="flex items-center gap-3">
							<SkeletonBox width="38px" height="18px" radius="3px" />
							<SkeletonBox width="56px" height="12px" radius="3px" />
						</div>
					</div>
				{/each}
			</div>
		{:else if visibleNodes.length === 0}
			<div class="flex flex-col items-center gap-2 px-3.5 py-8 text-center text-xs text-ink-muted">
				{#if query.trim()}
					<p>{t('home.noServersMatch', { query: query.trim() })}</p>
					<button
						type="button"
						onclick={() => (query = '')}
						class="rounded border border-line px-2 py-0.5 text-[11px] text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
					>
						{t('common.clearFilter')}
					</button>
				{:else}
					<p>
						{beszelStore.loading ? t('sidebar.loadingServers') : t('common.noServers')}
					</p>
				{/if}
			</div>
		{:else}
			<ul class="divide-y divide-line-subtle">
				{#each visibleNodes as node (node.id)}
					<li>
						<div
							class="group/row flex items-center justify-between gap-3 px-3.5 py-2 text-xs transition-colors hover:bg-surface-secondary"
						>
							<div class="flex min-w-0 flex-1 items-center gap-2">
								<div class="relative flex min-w-0 flex-1 items-center">
									<a
										href={systemHref(node.id)}
										class="min-w-0 flex-1 truncate font-medium text-ink group-hover/row:underline"
									>
										{nodeTitle(node)}
									</a>
									<SidePeekButton systemId={node.id} />
								</div>
								<a
									href={systemHref(node.id)}
									class="shrink-0 rounded-sm bg-surface-hover px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap text-ink-secondary"
								>
									{extractOsFamily(node.os)}
								</a>
							</div>
							<span class="flex shrink-0 items-center gap-3">
								<span
									class="rounded-sm px-1.5 py-0.5 text-[11px] font-medium whitespace-nowrap {statusBadgeClass(
										node.status
									)}"
								>
									{statusLabel(node.status)}
								</span>
								<span
									class="font-num text-[11px] whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{#if node.status !== 'up' && node.updatedAt}
										<Tooltip text={formatLastSeen(node.updatedAt, { seconds: true })} side="top">
											{#snippet trigger({ props })}
												<span {...props} class="text-ink-muted">
													{t('system.lastSeen')}
													{formatLastSeen(node.updatedAt, { seconds: false, suffix: false })}
												</span>
											{/snippet}
										</Tooltip>
									{:else}
										CPU {formatPercent(node.cpuPercent)}
									{/if}
								</span>
							</span>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</div>
