<script lang="ts">
	import type { Component, Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { DropdownMenu, Tooltip as BitsTooltip } from 'bits-ui';
	import { animate } from 'motion';
	import { SkulletProvider } from 'skullet/svelte';
	import {
		Desktop,
		DotsHorizontal,
		DoubleArrowRight,
		GithubLogo,
		Globe,
		HamburgerMenu,
		MagnifyingGlass,
		Moon,
		Reload,
		Sun
	} from 'svelte-radix';
	import faviconLight from '#lib/assets/favicon.ico';
	import faviconDark from '#lib/assets/favicon-dark.ico';
	import Sidebar from '#lib/components/Sidebar.svelte';
	import BreadcrumbNav from '#lib/components/BreadcrumbNav.svelte';
	import Toaster from '#lib/ui/toaster/Toaster.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import {
		activeItemIdFromPathname,
		appState,
		appStore,
		beszelStore,
		buildBreadcrumbRoot,
		buildBreadcrumbs,
		buildNavItems,
		buildSidebarGroups,
		formatHktDateTime,
		formatHktTime,
		i18n,
		LOCALES,
		pickLocalized,
		siteConfig,
		sidePeek,
		t,
		theme,
		toast,
		type MessageKey,
		type NavId,
		type NavItem,
		type SidebarGroup,
		type ThemeMode
	} from '#lib';
	import {
		EASE_OUT_EXPO,
		SKULLET_THEME,
		fadeTransition,
		modShortcut,
		scaleFadeTransition
	} from '#lib/utils/ui.js';

	interface Props {
		children: Snippet;
	}

	let { children }: Props = $props();

	const initialMobile =
		typeof window !== 'undefined' && window.matchMedia('(max-width: 767px)').matches;

	let isMobile = $state(initialMobile);
	let mobileDrawerOpen = $state(false);
	let sidebarPeeking = $state(false);
	let activeNav = $state<NavId>('home');
	let commandOpen = $state(false);
	let shareOpen = $state(false);
	let moreOpen = $state(false);

	function handleShellKeydown(event: KeyboardEvent) {
		if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
		const key = event.key.toLowerCase();
		if (key !== 's' && key !== 'm') return;
		const el = event.target as HTMLElement | null;
		if (el && (el.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(el.tagName))) return;
		if (document.querySelector('[role="dialog"], [role="menu"]')) return;
		event.preventDefault();
		if (key === 's') openLazyShare();
		else moreOpen = !moreOpen;
	}
	let CommandPaletteComp = $state<Component<{ open: boolean }> | null>(null);
	let SidePeekComp = $state<Component | null>(null);
	let SharePopoverComp = $state<Component<{ pageTitle: string; open?: boolean }> | null>(null);
	let mainEl = $state<HTMLElement | null>(null);
	let peekCloseTimer: ReturnType<typeof setTimeout> | null = null;
	let bannerVisible = $state(true);
	let lastScrollTop = 0;

	function preloadSharePopover() {
		if (!SharePopoverComp) {
			void import('#lib/components/SharePopover.svelte').then((m) => {
				SharePopoverComp = m.default;
			});
		}
	}

	function openLazyShare() {
		if (SharePopoverComp) {
			shareOpen = !shareOpen;
			return;
		}
		void import('#lib/components/SharePopover.svelte').then((m) => {
			SharePopoverComp = m.default;
			shareOpen = true;
		});
	}

	$effect(() => {
		if (commandOpen && !CommandPaletteComp) {
			void import('#lib/components/CommandPalette.svelte').then((m) => {
				CommandPaletteComp = m.default;
			});
		}
	});

	$effect(() => {
		if (sidePeek.open && !SidePeekComp) {
			void import('#lib/components/SidePeek.svelte').then((m) => {
				SidePeekComp = m.default;
			});
		}
	});

	const sidebarOpen = $derived(isMobile ? mobileDrawerOpen : appState.state.sidebarOpen);
	const fullWidth = $derived(appState.state.fullWidth);

	let cachedNavKey = '';
	let cachedNavItems: NavItem[] = [];
	const navItems = $derived.by<NavItem[]>(() => {
		const nodes = beszelStore.nodes;
		const key = `${i18n.locale}|${nodes.length}|${nodes.some((n) => n.monitors.length > 0) ? 1 : 0}`;
		if (key === cachedNavKey) return cachedNavItems;
		cachedNavKey = key;
		cachedNavItems = buildNavItems(nodes);
		return cachedNavItems;
	});

	let cachedSidebarKey = '';
	let cachedSidebarGroups: SidebarGroup[] = [];
	const sidebarGroups = $derived.by<SidebarGroup[]>(() => {
		const nodes = beszelStore.nodes;
		const sortField = appState.state.sidebarSortField;
		const sortDir = appState.state.sidebarSortDir;
		if (sortField === 'name') {
			const sig =
				`${i18n.locale}|${sortDir}|` +
				nodes
					.map(
						(n) =>
							`${n.id}:${n.name ?? ''}:${n.os ?? ''}:${n.monitors.map((m) => m.target ?? m.id).join(',')}`
					)
					.join(';');
			if (sig === cachedSidebarKey) return cachedSidebarGroups;
			cachedSidebarKey = sig;
			cachedSidebarGroups = buildSidebarGroups(nodes, sortField, sortDir);
			return cachedSidebarGroups;
		}
		cachedSidebarKey = '';
		return buildSidebarGroups(nodes, sortField, sortDir);
	});
	const activeItemId = $derived(activeItemIdFromPathname(page.url.pathname));

	const breadcrumbRoot = $derived(
		buildBreadcrumbRoot(
			page.url.pathname,
			beszelStore.nodes,
			navItems,
			sidebarGroups,
			activeItemId,
			theme.isDark ? faviconDark : faviconLight,
			() => {
				activeNav = 'home';
			}
		)
	);
	const breadcrumbs = $derived(buildBreadcrumbs(page.url.pathname, beszelStore.nodes));
	const shareTitle = $derived(breadcrumbs.at(-1)?.label ?? siteConfig.title);

	const activeUpdatedAt = $derived.by<number | null>(() => {
		const path = page.url.pathname;
		let iso: string | null = beszelStore.lastUpdatedAt;
		if (path.startsWith('/systems/')) {
			const rawId = path.slice('/systems/'.length).split('/')[0] ?? '';
			const id = rawId ? decodeURIComponent(rawId) : '';
			const current = id ? beszelStore.nodeById.get(id) : null;
			if (current?.updatedAt) iso = current.updatedAt;
		}
		if (!iso) return null;
		const ms = Date.parse(iso);
		return Number.isFinite(ms) ? Math.floor(ms / 1000) : null;
	});

	const THEME_OPTIONS: Array<{ id: ThemeMode; labelKey: MessageKey }> = [
		{ id: 'system', labelKey: 'layout.themeAuto' },
		{ id: 'light', labelKey: 'layout.themeLight' },
		{ id: 'dark', labelKey: 'layout.themeDark' }
	];

	function selectLocale(id: (typeof LOCALES)[number]['id']) {
		i18n.set(id);
		const label = LOCALES.find((option) => option.id === id)?.label ?? id;
		toast.success(t('toast.languageChanged', { label }));
	}

	$effect(() => {
		const mq = window.matchMedia('(max-width: 767px)');
		const syncMobile = (matches: boolean) => {
			isMobile = matches;
			if (matches) {
				mobileDrawerOpen = false;
				sidebarPeeking = false;
			}
		};
		syncMobile(mq.matches);
		const onChange = (e: MediaQueryListEvent) => syncMobile(e.matches);
		mq.addEventListener('change', onChange);
		return () => mq.removeEventListener('change', onChange);
	});

	$effect(() => () => cancelPeekTimer());

	$effect(() => {
		void page.url.pathname;
		sidePeek.close();
		mainEl?.scrollTo({ top: 0 });
		lastScrollTop = 0;
		bannerVisible = true;
	});

	function handleMainScroll(event: Event) {
		const el = event.currentTarget as HTMLElement;
		const st = Math.max(0, el.scrollTop);
		if (st <= 24) {
			bannerVisible = true;
			lastScrollTop = st;
			return;
		}
		const delta = st - lastScrollTop;
		if (delta > 8) {
			bannerVisible = false;
			lastScrollTop = st;
		} else if (delta < -8) {
			bannerVisible = true;
			lastScrollTop = st;
		}
	}

	function menuTransition(node: Element, params: { duration?: number } = {}) {
		return scaleFadeTransition(node, { duration: params.duration ?? 140, y: -4, scale: 0.96 });
	}

	function backdropFade(node: Element) {
		return fadeTransition(node, { duration: 180 });
	}

	function cancelPeekTimer() {
		if (peekCloseTimer !== null) {
			clearTimeout(peekCloseTimer);
			peekCloseTimer = null;
		}
	}

	function openPeek() {
		if (sidebarOpen || isMobile) return;
		cancelPeekTimer();
		sidebarPeeking = true;
	}

	function scheduleClosePeek() {
		if (sidebarOpen || isMobile) return;
		cancelPeekTimer();
		peekCloseTimer = setTimeout(() => {
			sidebarPeeking = false;
			peekCloseTimer = null;
		}, 160);
	}

	function toggleSidebar() {
		cancelPeekTimer();
		if (isMobile) {
			mobileDrawerOpen = !mobileDrawerOpen;
		} else {
			appStore.getState().toggleSidebarOpen();
		}
		sidebarPeeking = false;
	}

	function handleSelectNav(nav: NavId) {
		activeNav = nav;
		const href = navItems.find((item) => item.id === nav)?.href;
		if (href && page.url.pathname !== href) {
			void goto(href);
		}
	}

	$effect(() => {
		const path = page.url.pathname;
		if (path === '/') {
			activeNav = 'home';
		} else if (path.startsWith('/monitors')) {
			activeNav = 'monitors';
		} else if (path.startsWith('/os')) {
			activeNav = 'os';
		} else if (path.startsWith('/systems')) {
			activeNav = 'systems';
		}
	});

	function popIn(node: HTMLElement) {
		const controls = animate(
			node,
			{ opacity: [0, 1], scale: [0.9, 1] },
			{ duration: 0.16, ease: EASE_OUT_EXPO }
		);
		return {
			destroy() {
				controls.stop();
			}
		};
	}
</script>

<svelte:window onkeydown={handleShellKeydown} />
<SkulletProvider theme={SKULLET_THEME} mode={theme.resolved} reveal="together">
	<BitsTooltip.Provider delayDuration={300}>
		<div class="flex h-svh overflow-hidden overscroll-none bg-surface text-ink">
			<!-- Left-edge hover hotzone for Notion-style peek when collapsed (desktop only) -->
			{#if !isMobile && !sidebarOpen && !sidebarPeeking}
				<div
					aria-hidden="true"
					onmouseenter={openPeek}
					class="fixed top-9 bottom-0 left-0 z-30 w-3"
				></div>
			{/if}

			<!-- Mobile drawer backdrop -->
			{#if isMobile && sidebarOpen}
				<button
					type="button"
					transition:backdropFade
					onclick={() => (mobileDrawerOpen = false)}
					aria-label={t('layout.closeSidebar')}
					class="fixed inset-0 z-40 bg-black/45 backdrop-blur-[1px]"
				></button>
			{/if}

			<Sidebar
				open={sidebarOpen}
				peeking={sidebarPeeking}
				mobile={isMobile}
				{navItems}
				groups={sidebarGroups}
				loading={beszelStore.loading}
				error={beszelStore.error}
				{activeNav}
				{activeItemId}
				onToggle={toggleSidebar}
				onSelectNav={handleSelectNav}
				onNavigate={() => {
					if (isMobile) mobileDrawerOpen = false;
				}}
				onOpenSearch={() => {
					if (isMobile) mobileDrawerOpen = false;
					commandOpen = !commandOpen;
				}}
				onPeekEnter={openPeek}
				onPeekLeave={scheduleClosePeek}
				onRetry={() => beszelStore.retry()}
			/>

			<div
				bind:this={mainEl}
				onscroll={handleMainScroll}
				class="sidebar-scroll flex min-w-0 flex-1 flex-col overflow-y-auto"
			>
				<header
					class="sticky top-0 z-30 flex h-9 shrink-0 items-center justify-between gap-2 border-b border-line-subtle bg-surface pr-2.5 {sidebarOpen &&
					!isMobile
						? 'pl-5'
						: 'pl-3'}"
				>
					<div class="flex min-w-0 flex-1 items-center gap-1 text-[13px]">
						{#if !sidebarOpen || isMobile}
							<Tooltip
								text={t('layout.openSidebar')}
								shortcut="{modShortcut('B')} / ["
								side="bottom"
							>
								{#snippet trigger({ props })}
									<button
										{...props}
										use:popIn
										type="button"
										onclick={toggleSidebar}
										onmouseenter={openPeek}
										onmouseleave={scheduleClosePeek}
										aria-label={t('layout.openSidebar')}
										class="group flex size-6 shrink-0 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
									>
										<HamburgerMenu class="size-4 group-hover:hidden" />
										<DoubleArrowRight class="hidden size-4 group-hover:block" />
									</button>
								{/snippet}
							</Tooltip>
						{/if}

						<BreadcrumbNav root={breadcrumbRoot} crumbs={breadcrumbs} mobile={isMobile} />
					</div>

					<div class="flex shrink-0 items-center gap-0.5">
						{#if activeUpdatedAt !== null}
							<Tooltip text={formatHktDateTime(activeUpdatedAt, { seconds: true })} side="bottom">
								{#snippet trigger({ props })}
									<span
										{...props}
										class="mr-0.5 hidden h-6 items-center rounded px-2 text-[11px] leading-none whitespace-nowrap text-ink-muted transition-colors hover:bg-surface-hover hover:text-ink-secondary sm:inline-flex"
									>
										<span class="inline-flex items-baseline gap-1.5">
											<span>{t('layout.updatedAt')}</span>
											<span class="font-num tabular-nums">{formatHktTime(activeUpdatedAt)}</span>
										</span>
									</span>
								{/snippet}
							</Tooltip>
						{/if}

						{#if SharePopoverComp}
							<SharePopoverComp pageTitle={shareTitle} bind:open={shareOpen} />
						{:else}
							<Tooltip text={t('share.share')} shortcut="S" side="bottom">
								{#snippet trigger({ props })}
									<button
										{...props}
										type="button"
										onmouseenter={preloadSharePopover}
										onfocus={preloadSharePopover}
										onclick={openLazyShare}
										aria-label={t('share.share')}
										class="flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
									>
										<svg
											viewBox="0 0 16 16"
											fill="none"
											stroke="currentColor"
											stroke-width="1.4"
											stroke-linecap="round"
											stroke-linejoin="round"
											class="size-3.5"
											aria-hidden="true"
										>
											<path d="M8 2.25v7.25" />
											<path d="M5.25 4.75 8 2l2.75 2.75" />
											<path
												d="M3.25 8.5v4a1.25 1.25 0 0 0 1.25 1.25h7a1.25 1.25 0 0 0 1.25-1.25v-4"
											/>
										</svg>
									</button>
								{/snippet}
							</Tooltip>
						{/if}

						<Tooltip text={t('common.search')} shortcut={modShortcut('K')} side="bottom">
							{#snippet trigger({ props })}
								<button
									{...props}
									type="button"
									onclick={() => (commandOpen = true)}
									aria-label={t('common.search')}
									class="flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
								>
									<MagnifyingGlass class="size-3.5" />
								</button>
							{/snippet}
						</Tooltip>

						<DropdownMenu.Root bind:open={moreOpen}>
							<Tooltip text={t('layout.pageOptions')} shortcut="M" side="bottom">
								{#snippet trigger({ props: tipProps })}
									<DropdownMenu.Trigger
										{...tipProps}
										type="button"
										aria-label={t('layout.pageOptions')}
										class="flex size-6 items-center justify-center rounded text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink active:scale-95"
									>
										<DotsHorizontal class="size-4" />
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
													in:menuTransition|global={{ duration: 140 }}
													out:menuTransition={{ duration: 110 }}
													class="w-60 rounded-md border border-line bg-surface-elevated p-2 text-xs text-ink outline-none"
													style="box-shadow: var(--shadow-popover);"
												>
													<!-- Theme selector -->
													<div class="mb-2">
														<p
															class="mb-1.5 px-1 text-[10px] font-medium tracking-wide text-ink-muted uppercase"
														>
															{t('layout.theme')}
														</p>
														<div class="grid grid-cols-3 gap-1">
															{#each THEME_OPTIONS as opt (opt.id)}
																{@const active = theme.mode === opt.id}
																<button
																	type="button"
																	onclick={() => theme.set(opt.id)}
																	class="flex items-center justify-center gap-1 rounded py-1 text-[11px] transition-colors {active
																		? 'bg-accent-soft font-medium text-accent'
																		: 'text-ink-secondary hover:bg-surface-hover hover:text-ink'}"
																>
																	{#if opt.id === 'system'}
																		<Desktop class="size-3" />
																	{:else if opt.id === 'light'}
																		<Sun class="size-3" />
																	{:else}
																		<Moon class="size-3" />
																	{/if}
																	<span>{t(opt.labelKey)}</span>
																</button>
															{/each}
														</div>
													</div>

													<!-- Language selector -->
													<div>
														<p
															class="mb-1.5 px-1 text-[10px] font-medium tracking-wide text-ink-muted uppercase"
														>
															{t('layout.language')}
														</p>
														<div class="grid grid-cols-3 gap-1">
															{#each LOCALES as opt (opt.id)}
																{@const active = i18n.locale === opt.id}
																<button
																	type="button"
																	onclick={() => selectLocale(opt.id)}
																	class="flex items-center justify-center gap-1 rounded py-1 text-[11px] transition-colors {active
																		? 'bg-accent-soft font-medium text-accent'
																		: 'text-ink-secondary hover:bg-surface-hover hover:text-ink'}"
																>
																	<span>{opt.label}</span>
																</button>
															{/each}
														</div>
													</div>

													{#if !isMobile}
														<div class="my-2 h-px bg-line-subtle"></div>

														<!-- Full width toggle -->
														<button
															type="button"
															role="switch"
															aria-checked={fullWidth}
															onclick={() => appStore.getState().toggleFullWidth()}
															class="flex w-full items-center justify-between rounded px-1.5 py-1 text-xs text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
														>
															<span>{t('layout.fullWidth')}</span>
															<span
																class="relative inline-flex h-4 w-7 shrink-0 items-center rounded-full transition-colors {fullWidth
																	? 'bg-accent'
																	: 'bg-line'}"
															>
																<span
																	class="inline-block size-3 rounded-full bg-white shadow-xs transition-transform {fullWidth
																		? 'translate-x-3.5'
																		: 'translate-x-0.5'}"
																></span>
															</span>
														</button>
													{/if}
												</div>
											</div>
										{/if}
									{/snippet}
								</DropdownMenu.Content>
							</DropdownMenu.Portal>
						</DropdownMenu.Root>
					</div>
				</header>

				{#if siteConfig.banner.enabled}
					<!-- Sticky zero-height overlay wrapper so banner fold animation never changes scrollHeight -->
					<div class="sticky top-9 z-20 h-0 overflow-visible">
						<div
							aria-hidden={!bannerVisible}
							class="grid transition-[grid-template-rows,opacity] duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] {bannerVisible
								? 'grid-rows-[1fr] opacity-100'
								: 'pointer-events-none grid-rows-[0fr] opacity-0'}"
						>
							<div class="overflow-hidden">
								<div
									class="flex flex-wrap items-center justify-center gap-x-2.5 gap-y-1.5 border-b border-accent/20 bg-accent-soft px-4 py-1.5 text-xs text-accent transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] {bannerVisible
										? 'translate-y-0'
										: '-translate-y-1.5'}"
								>
									<span class="font-medium">
										{pickLocalized(siteConfig.banner.text, i18n.locale, '')}
									</span>
									{#if siteConfig.banner.links.length > 0}
										<div class="flex items-center gap-1.5">
											{#each siteConfig.banner.links as link (link.id)}
												<a
													href={link.href}
													target="_blank"
													rel="noopener noreferrer"
													tabindex={bannerVisible ? 0 : -1}
													class="inline-flex h-6 items-center gap-1.5 rounded border border-accent/45 px-2 text-[11px] font-medium text-accent transition-colors hover:bg-accent/12 active:scale-[0.98]"
												>
													{#if link.icon === 'github'}
														<GithubLogo class="size-3 shrink-0" />
													{:else}
														<Globe class="size-3 shrink-0" />
													{/if}
													<span>{pickLocalized(link.label, i18n.locale, link.id)}</span>
												</a>
											{/each}
										</div>
									{/if}
								</div>
							</div>
						</div>
					</div>
				{/if}

				<main
					class="flex-1 px-4 pb-4 sm:px-6 sm:pb-6 md:px-10 {siteConfig.banner.enabled
						? 'pt-20 sm:pt-15'
						: 'pt-4 sm:pt-6'}"
				>
					<div class={fullWidth ? 'w-full' : 'mx-auto w-full max-w-5xl'}>
						{#if beszelStore.errorMessage && (beszelStore.snapshot !== null || page.url.pathname !== '/')}
							<div
								role="alert"
								class="mb-4 flex flex-wrap items-center justify-between gap-2 rounded-md border border-line bg-status-error-bg/40 px-3.5 py-2.5 text-xs"
							>
								<div class="flex min-w-0 items-center gap-2">
									{#if beszelStore.errorCode}
										<code
											class="shrink-0 rounded bg-status-error-bg px-1.5 py-0.5 font-mono text-[11px] font-medium text-status-error"
										>
											{beszelStore.errorCode}
										</code>
									{/if}
									<span class="min-w-0 truncate text-status-error">
										{beszelStore.errorMessage}
									</span>
								</div>
								<button
									type="button"
									onclick={() => beszelStore.retry()}
									class="inline-flex shrink-0 items-center gap-1.5 rounded border border-line bg-surface px-2 py-0.5 text-xs text-ink transition-colors hover:bg-surface-hover"
								>
									<Reload class="size-3" />
									{t('common.retry')}
								</button>
							</div>
						{/if}
						{@render children()}
					</div>
				</main>
			</div>
		</div>
		{#if CommandPaletteComp}
			<CommandPaletteComp bind:open={commandOpen} />
		{/if}
		{#if SidePeekComp}
			<SidePeekComp />
		{/if}
		<Toaster dismissLabel={t('common.dismiss')} />
	</BitsTooltip.Provider>
</SkulletProvider>
