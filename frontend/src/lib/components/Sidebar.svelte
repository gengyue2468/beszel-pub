<script lang="ts">
	import { DropdownMenu } from 'bits-ui';
	import { animate } from 'motion';
	import { Skeleton } from 'skullet/svelte';
	import {
		ArrowDown,
		ArrowTopRight,
		ArrowUp,
		CaretSort,
		ChevronDown,
		ChevronLeft,
		ChevronRight,
		DotsHorizontal,
		Link2,
		PanelLeft,
		Reload
	} from 'svelte-radix';
	import Icon from '#lib/components/Icon.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import { createNavMotionAction } from '#lib/components/sidebar-motion.js';
	import {
		SAMPLE_SIDEBAR_GROUPS,
		SIDEBAR_SORT_OPTIONS,
		appState,
		appStore,
		groupIntoMajorSections,
		sidePeek,
		t,
		type NavId,
		type NavItem,
		type SidebarGroup,
		type SidebarItem,
		type SidebarSortOption
	} from '#lib';
	import {
		EASE_OUT_EXPO,
		SIDEBAR_WIDTH,
		collapseHeight,
		modShortcut,
		scaleFadeTransition,
		slideFadeX
	} from '#lib/utils/ui.js';
	import { CopyState } from '#lib/utils/clipboard.svelte.js';

	interface Props {
		open: boolean;
		peeking?: boolean;
		mobile?: boolean;
		navItems: NavItem[];
		groups: SidebarGroup[];
		loading?: boolean;
		error?: string | null;
		activeNav: NavId;
		activeItemId: string | null;
		onToggle: () => void;
		onSelectNav: (nav: NavId) => void;
		onNavigate?: () => void;
		onOpenSearch?: () => void;
		onPeekEnter?: () => void;
		onPeekLeave?: () => void;
		onRetry?: () => void;
	}

	let {
		open,
		peeking = false,
		mobile = false,
		navItems,
		groups,
		loading = false,
		error = null,
		activeNav,
		activeItemId,
		onToggle,
		onSelectNav,
		onNavigate,
		onOpenSearch,
		onPeekEnter,
		onPeekLeave,
		onRetry
	}: Props = $props();

	let spacerEl = $state<HTMLDivElement | null>(null);
	let asideEl = $state<HTMLElement | null>(null);
	let navScrollEl = $state<HTMLDivElement | null>(null);
	let canScrollNavLeft = $state(false);
	let canScrollNavRight = $state(false);
	let openMenuId = $state<string | null>(null);
	let sortMenuOpen = $state(false);
	let hasMountedSpacer = false;
	let hasMountedAside = false;
	const clipboard = new CopyState();

	const collapsedGroups = $derived(appState.state.collapsedGroups);
	const sortField = $derived(appState.state.sidebarSortField);
	const sortDir = $derived(appState.state.sidebarSortDir);
	const isCustomSort = $derived(sortField !== 'name' || sortDir !== 'asc');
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

	const effectiveActiveNav = $derived<NavId>(
		navItems.some((item) => item.id === activeNav) ? activeNav : 'home'
	);
	const navItemsKey = $derived(navItems.map((item) => item.id).join('|'));
	const isInitialLoading = $derived(loading && groups.length === 0);
	const isFloating = $derived(!mobile && !open);
	const isVisible = $derived(open || (!mobile && peeking));
	const isDockedSpacer = $derived(open && !mobile);

	const visibleGroups = $derived<SidebarGroup[]>(
		effectiveActiveNav === 'home' ? groups : groups.filter((g) => g.navId === effectiveActiveNav)
	);

	function updateNavScrollButtons() {
		const el = navScrollEl;
		if (!el) {
			canScrollNavLeft = false;
			canScrollNavRight = false;
			return;
		}
		canScrollNavLeft = el.scrollLeft > 2;
		canScrollNavRight = el.scrollLeft + el.clientWidth < el.scrollWidth - 2;
	}

	function scrollNav(direction: -1 | 1) {
		const el = navScrollEl;
		if (!el) return;
		const step = Math.max(100, Math.round(el.clientWidth * 0.6));
		el.scrollBy({ left: direction * step, behavior: 'smooth' });
	}

	function toggleGroup(groupId: string) {
		appStore.getState().toggleGroupCollapsed(groupId);
	}

	function sortItemTooltip(opt: SidebarSortOption): string {
		const active = sortField === opt.id;
		const dir = active ? (sortDir === 'asc' ? 'desc' : 'asc') : opt.defaultDir;
		const dirLabel =
			opt.id === 'name'
				? dir === 'asc'
					? 'A–Z'
					: 'Z–A'
				: dir === 'asc'
					? t('sort.asc')
					: t('sort.desc');
		const base = t('sort.itemTooltip', { label: t(`sort.${opt.id}`), dir: dirLabel });
		return active ? `${base}\n${t('sort.itemTooltipToggle')}` : base;
	}

	function selectSortOption(opt: SidebarSortOption) {
		const nextDir = sortField === opt.id ? (sortDir === 'asc' ? 'desc' : 'asc') : opt.defaultDir;
		appStore.getState().setSidebarSort(opt.id, nextDir);
	}

	function dropdownTransition(node: Element, params: { duration?: number } = {}) {
		return slideFadeX(node, { duration: params.duration ?? 140, x: -4, scale: 0.96 });
	}

	function sortMenuTransition(node: Element, params: { duration?: number } = {}) {
		return scaleFadeTransition(node, { duration: params.duration ?? 140, y: -4, scale: 0.96 });
	}

	async function copyLink(href: string) {
		await clipboard.copy(
			new URL(href, window.location.origin).href,
			t('toast.linkCopied'),
			t('toast.copyFailed')
		);
	}

	$effect(() => {
		void navScrollEl;
		void navItemsKey;
		void effectiveActiveNav;
		const id = requestAnimationFrame(() => updateNavScrollButtons());
		return () => cancelAnimationFrame(id);
	});

	$effect(() => {
		const showSpacer = isDockedSpacer;
		if (!spacerEl) return;

		if (!hasMountedSpacer) {
			hasMountedSpacer = true;
			spacerEl.style.width = showSpacer ? `${SIDEBAR_WIDTH}px` : '0px';
			return;
		}

		const widthAnim = animate(
			spacerEl,
			{ width: showSpacer ? `${SIDEBAR_WIDTH}px` : '0px' },
			{ duration: 0.24, ease: EASE_OUT_EXPO }
		);

		return () => widthAnim.stop();
	});

	$effect(() => {
		const visible = isVisible;
		if (!asideEl) return;

		if (!hasMountedAside) {
			hasMountedAside = true;
			asideEl.style.transform = visible
				? 'translateX(0px)'
				: `translateX(-${SIDEBAR_WIDTH + 12}px)`;
			asideEl.style.opacity = visible ? '1' : '0';
			return;
		}

		const slideAnim = animate(
			asideEl,
			{
				x: visible ? 0 : -(SIDEBAR_WIDTH + 12),
				opacity: visible ? 1 : 0
			},
			{ duration: visible ? 0.22 : 0.18, ease: EASE_OUT_EXPO }
		);

		return () => slideAnim.stop();
	});

	const navMotion = createNavMotionAction(
		() => navScrollEl,
		() => updateNavScrollButtons()
	);

	function isEditableTarget(target: EventTarget | null): boolean {
		if (!(target instanceof HTMLElement)) return false;
		const tag = target.tagName;
		return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable;
	}

	function handleWindowKeydown(event: KeyboardEvent) {
		const key = event.key.toLowerCase();
		if ((event.ctrlKey || event.metaKey) && key === 'k') {
			event.preventDefault();
			onOpenSearch?.();
			return;
		}
		if ((event.ctrlKey || event.metaKey) && !event.shiftKey && !event.altKey && key === 'b') {
			if (isEditableTarget(event.target)) return;
			event.preventDefault();
			onToggle();
			return;
		}
		if (!event.ctrlKey && !event.metaKey && !event.altKey && event.key === '[') {
			if (isEditableTarget(event.target)) return;
			if (document.querySelector('[role="dialog"]')) return;
			event.preventDefault();
			onToggle();
		}
	}
</script>

<svelte:window onkeydown={handleWindowKeydown} />

{#snippet sidebarItemRow(item: SidebarItem, nested = false)}
	{@const isSelected = activeItemId === item.id}
	{@const menuId = `${item.navId}:${item.id}`}
	{@const menuOpen = openMenuId === menuId}
	<li class="group/item relative flex items-center">
		{#if isSelected}
			<span
				aria-hidden="true"
				class="pointer-events-none absolute top-1.5 bottom-1.5 left-0.5 w-0.5 rounded-full bg-accent"
			></span>
		{/if}
		<a
			href={item.href}
			onclick={() => onNavigate?.()}
			aria-current={isSelected ? 'page' : undefined}
			class="flex min-w-0 flex-1 items-center rounded py-1 pr-7 text-left text-[13px] transition-colors active:scale-[0.99] {nested
				? 'pl-5'
				: 'pl-2.5'} {isSelected
				? 'bg-surface-active font-medium text-ink'
				: 'text-ink/85 hover:bg-surface-hover hover:text-ink'}"
		>
			<span class="truncate">{item.label}</span>
		</a>

		<DropdownMenu.Root
			open={menuOpen}
			onOpenChange={(next) => {
				openMenuId = next ? menuId : openMenuId === menuId ? null : openMenuId;
			}}
		>
			<Tooltip
				text={t('sidebar.moreActions', { label: item.label })}
				side="right"
				disabled={menuOpen}
			>
				{#snippet trigger({ props: tipProps })}
					<DropdownMenu.Trigger
						{...tipProps}
						type="button"
						aria-label={t('sidebar.moreActions', { label: item.label })}
						class="absolute right-1 flex size-5 items-center justify-center rounded text-ink-muted transition-opacity hover:bg-surface-active hover:text-ink {menuOpen ||
						mobile
							? 'opacity-100'
							: 'opacity-0 group-hover/item:opacity-100 focus-visible:opacity-100'}"
					>
						<DotsHorizontal class="size-3.5" />
					</DropdownMenu.Trigger>
				{/snippet}
			</Tooltip>

			<DropdownMenu.Portal>
				<DropdownMenu.Content forceMount side="right" align="start" sideOffset={8}>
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
									in:dropdownTransition|global={{ duration: 140 }}
									out:dropdownTransition={{ duration: 110 }}
									class="min-w-40 rounded-md border border-line bg-surface-elevated p-1 text-xs text-ink outline-none"
									style="box-shadow: var(--shadow-popover);"
								>
									{#if item.kind === 'system'}
										<DropdownMenu.Item
											onSelect={() => sidePeek.openWith(item.systemId)}
											class="flex cursor-pointer items-center gap-2 rounded px-2 py-1 text-ink-secondary transition-colors outline-none data-highlighted:bg-surface-hover data-highlighted:text-ink"
										>
											<Icon name="sidePeek" class="size-3.5 shrink-0" />
											<span>{t('common.openInSidePeek')}</span>
										</DropdownMenu.Item>
									{/if}

									<DropdownMenu.Item
										onSelect={() => {
											window.open(item.href, '_blank', 'noopener,noreferrer');
										}}
										class="flex cursor-pointer items-center gap-2 rounded px-2 py-1 text-ink-secondary transition-colors outline-none data-highlighted:bg-surface-hover data-highlighted:text-ink"
									>
										<ArrowTopRight class="size-3.5 shrink-0" />
										<span>{t('common.openInNewTab')}</span>
									</DropdownMenu.Item>

									<DropdownMenu.Item
										onSelect={() => {
											void copyLink(item.href);
										}}
										class="flex cursor-pointer items-center gap-2 rounded px-2 py-1 text-ink-secondary transition-colors outline-none data-highlighted:bg-surface-hover data-highlighted:text-ink"
									>
										<Link2 class="size-3.5 shrink-0" />
										<span>{t('common.copyLink')}</span>
									</DropdownMenu.Item>
								</div>
							</div>
						{/if}
					{/snippet}
				</DropdownMenu.Content>
			</DropdownMenu.Portal>
		</DropdownMenu.Root>
	</li>
{/snippet}

<!-- Layout spacer for docked mode -->
<div bind:this={spacerEl} aria-hidden="true" class="h-svh shrink-0"></div>

<aside
	bind:this={asideEl}
	inert={!isVisible}
	aria-label={t('sidebar.navigation')}
	aria-hidden={!isVisible}
	onmouseenter={() => {
		if (isFloating) onPeekEnter?.();
	}}
	onmouseleave={() => {
		if (isFloating && openMenuId === null && !sortMenuOpen) onPeekLeave?.();
	}}
	class="fixed left-0 flex flex-col overflow-hidden bg-surface-secondary select-none {mobile
		? 'top-0 bottom-0 z-50 border-r border-line'
		: isFloating
			? 'top-10 bottom-3 z-40 rounded-r-md border border-l-0 border-line'
			: 'top-0 bottom-0 z-40 border-r border-line-subtle'} {isVisible ? '' : 'pointer-events-none'}"
	style="width: {SIDEBAR_WIDTH}px; {isFloating || mobile
		? 'box-shadow: var(--shadow-popover);'
		: ''}"
>
	<!-- Top row: sidebar toggle button only (shown in docked mode) -->
	{#if !isFloating}
		<div class="flex h-9 shrink-0 items-center px-2.5">
			<Skeleton id="sidebar-toggle" loading={isInitialLoading} label={t('sidebar.loadingSidebar')}>
				<Tooltip text={t('layout.closeSidebar')} shortcut="{modShortcut('B')} / [" side="right">
					{#snippet trigger({ props })}
						<button
							{...props}
							type="button"
							onclick={onToggle}
							aria-label={t('layout.closeSidebar')}
							class="skullet-block flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
						>
							<PanelLeft class="size-4" />
						</button>
					{/snippet}
				</Tooltip>
			</Skeleton>
		</div>
	{/if}

	<!-- Command palette search trigger -->
	<div class="px-2.5 pb-2.5 {isFloating ? 'pt-2.5' : ''}">
		<Skeleton id="sidebar-search" loading={isInitialLoading}>
			<Tooltip text={t('sidebar.openQuickSearch')} shortcut={modShortcut('K')} side="right">
				{#snippet trigger({ props })}
					<button
						{...props}
						type="button"
						onclick={() => onOpenSearch?.()}
						aria-label={t('sidebar.openQuickSearch')}
						class="skullet-block flex w-full items-center justify-between gap-2 rounded-md border border-line bg-surface-hover/60 px-2.5 py-1 text-left transition-colors hover:border-line-strong hover:bg-surface"
					>
						<span class="truncate text-[13px] text-ink-muted">
							{t('sidebar.searchPlaceholder')}
						</span>
						<kbd
							class="shrink-0 rounded-sm bg-surface-hover px-1.5 py-0.5 font-mono text-[11px] leading-none text-ink-muted"
						>
							{modShortcut('K')}
						</kbd>
					</button>
				{/snippet}
			</Tooltip>
		</Skeleton>
	</div>

	<!-- Quick navigation row + restrained sort trigger -->
	<nav aria-label={t('sidebar.primarySections')} class="flex items-center gap-1 px-2.5 pb-2">
		<div class="min-w-0 flex-1">
			<Skeleton id="sidebar-nav" loading={isInitialLoading}>
				<div class="relative isolate max-w-full min-w-0">
					{#if canScrollNavLeft}
						<div
							class="skullet-ignore pointer-events-none absolute top-0 bottom-0 left-0 z-20 flex items-center bg-gradient-to-r from-surface-secondary via-surface-secondary/90 to-transparent pr-2.5"
						>
							<button
								type="button"
								onclick={() => scrollNav(-1)}
								aria-label={t('sidebar.scrollLeft')}
								class="pointer-events-auto flex size-6 items-center justify-center rounded border border-line-subtle bg-surface-secondary text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
							>
								<ChevronLeft class="size-3.5" />
							</button>
						</div>
					{/if}

					<div
						bind:this={navScrollEl}
						onscroll={updateNavScrollButtons}
						class="no-scrollbar max-w-full overflow-x-auto"
					>
						<div
							use:navMotion={{
								nav: effectiveActiveNav,
								items: navItems,
								itemsKey: navItemsKey
							}}
							class="relative inline-flex min-w-full items-center gap-0.5"
						>
							<div
								data-nav-pill
								aria-hidden="true"
								class="skullet-ignore pointer-events-none absolute top-0 left-0 h-7 rounded bg-surface-active"
							></div>

							{#each navItems as nav (nav.id)}
								{@const isActive = effectiveActiveNav === nav.id}
								<Tooltip
									text={nav.label}
									side="bottom"
									disabled={isActive && nav.label === nav.shortLabel}
								>
									{#snippet trigger({ props })}
										<button
											{...props}
											type="button"
											onclick={() => onSelectNav(nav.id)}
											aria-current={isActive ? 'page' : undefined}
											class="skullet-block relative z-10 flex h-7 shrink-0 items-center rounded px-1.5 text-[13px] transition-colors {isActive
												? 'text-ink'
												: 'text-ink-secondary hover:bg-surface-hover hover:text-ink'}"
										>
											<Icon nav={nav.icon} class="size-4 shrink-0" />
											<span
												data-nav-wrap={nav.id}
												class="inline-flex overflow-hidden whitespace-nowrap"
												style="width: 0px; margin-left: 0px; opacity: 0;"
											>
												<span data-nav-text={nav.id} class="font-medium">{nav.shortLabel}</span>
											</span>
										</button>
									{/snippet}
								</Tooltip>
							{/each}
						</div>
					</div>

					{#if canScrollNavRight}
						<div
							class="skullet-ignore pointer-events-none absolute top-0 right-0 bottom-0 z-20 flex items-center bg-gradient-to-l from-surface-secondary via-surface-secondary/90 to-transparent pl-2.5"
						>
							<button
								type="button"
								onclick={() => scrollNav(1)}
								aria-label={t('sidebar.scrollRight')}
								class="pointer-events-auto flex size-6 items-center justify-center rounded border border-line-subtle bg-surface-secondary text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
							>
								<ChevronRight class="size-3.5" />
							</button>
						</div>
					{/if}
				</div>
			</Skeleton>
		</div>

		<Skeleton id="sidebar-sort" loading={isInitialLoading}>
			<DropdownMenu.Root bind:open={sortMenuOpen}>
				<Tooltip text={sortTooltip} side="bottom">
					{#snippet trigger({ props: tipProps })}
						<DropdownMenu.Trigger
							{...tipProps}
							type="button"
							aria-label={sortTooltip}
							class="skullet-block flex size-7 shrink-0 items-center justify-center rounded transition-colors hover:bg-surface-hover active:scale-95 {isCustomSort ||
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
											<Tooltip text={sortItemTooltip(opt)} side="right">
												{#snippet trigger({ props: itemTipProps })}
													<DropdownMenu.Item
														{...itemTipProps}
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
												{/snippet}
											</Tooltip>
										{/each}
									</div>
								</div>
							{/if}
						{/snippet}
					</DropdownMenu.Content>
				</DropdownMenu.Portal>
			</DropdownMenu.Root>
		</Skeleton>
	</nav>

	<!-- Grouped item list -->
	<div class="sidebar-scroll flex-1 overflow-y-auto px-2 pb-4">
		<Skeleton
			id="sidebar-targets"
			data={isInitialLoading ? null : visibleGroups}
			sample={SAMPLE_SIDEBAR_GROUPS}
			empty={!loading && !error && visibleGroups.length === 0}
			error={error && groups.length === 0 ? error : undefined}
			label={t('sidebar.loadingServers')}
		>
			{#snippet children(renderedGroups: SidebarGroup[])}
				{#each groupIntoMajorSections(renderedGroups, navItems) as section (section.id)}
					{@const sectionKey = `major:${section.id}`}
					{@const isSectionCollapsed = !!collapsedGroups[sectionKey]}
					<section class="mt-3.5 first:mt-1">
						<button
							type="button"
							onclick={() => toggleGroup(sectionKey)}
							aria-expanded={!isSectionCollapsed}
							class="group/hdr mb-0.5 flex w-full items-center justify-between rounded px-2 py-1 text-left text-[11px] font-medium text-ink-muted transition-colors hover:bg-surface-hover hover:text-ink-secondary"
						>
							<span class="truncate">{section.label}</span>
							{#if isSectionCollapsed}
								<ChevronRight class="size-3 shrink-0 opacity-80" />
							{:else}
								<ChevronDown
									class="size-3 shrink-0 transition-opacity {mobile
										? 'opacity-70'
										: 'opacity-0 group-hover/hdr:opacity-70'}"
								/>
							{/if}
						</button>

						{#if !isSectionCollapsed}
							<div transition:collapseHeight>
								{#if section.flat}
									<ul class="space-y-0.5">
										{#each section.subgroups[0].items as item (item.id)}
											{@render sidebarItemRow(item, false)}
										{/each}
									</ul>
								{:else}
									<div class="space-y-0.5">
										{#each section.subgroups as sub (sub.id)}
											{@const subKey = `sub:${sub.id}`}
											{@const isSubCollapsed = !!collapsedGroups[subKey]}
											<div>
												<button
													type="button"
													onclick={() => toggleGroup(subKey)}
													aria-expanded={!isSubCollapsed}
													class="flex w-full items-center gap-1.5 rounded px-1.5 py-1 text-left text-[13px] font-medium text-ink/85 transition-colors hover:bg-surface-hover hover:text-ink"
												>
													{#if isSubCollapsed}
														<ChevronRight class="size-3.5 shrink-0 text-ink-muted" />
													{:else}
														<ChevronDown class="size-3.5 shrink-0 text-ink-muted" />
													{/if}
													<span class="min-w-0 flex-1 truncate">{sub.label}</span>
													<span
														class="shrink-0 font-num text-[11px] font-normal text-ink-muted tabular-nums"
													>
														{sub.items.length}
													</span>
												</button>

												{#if !isSubCollapsed}
													<ul transition:collapseHeight class="mt-0.5 space-y-0.5">
														{#each sub.items as item (item.id)}
															{@render sidebarItemRow(item, true)}
														{/each}
													</ul>
												{/if}
											</div>
										{/each}
									</div>
								{/if}
							</div>
						{/if}
					</section>
				{/each}
			{/snippet}

			{#snippet emptyMessage()}
				<p class="px-2 py-6 text-center text-xs text-ink-muted">{t('common.noMatchingItems')}</p>
			{/snippet}

			{#snippet errorMessage(err)}
				<div class="space-y-2 px-2 py-6 text-center">
					<p class="text-xs text-status-error">{String(err)}</p>
					{#if onRetry}
						<button
							type="button"
							onclick={onRetry}
							class="inline-flex items-center gap-1.5 rounded border border-line px-2.5 py-1 text-xs text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
						>
							<Reload class="size-3" />
							<span>{t('common.retry')}</span>
						</button>
					{/if}
				</div>
			{/snippet}
		</Skeleton>
	</div>
</aside>
