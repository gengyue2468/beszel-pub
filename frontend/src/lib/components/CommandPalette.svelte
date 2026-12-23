<script lang="ts">
	import { goto } from '$app/navigation';
	import { Dialog as BitsDialog } from 'bits-ui';
	import {
		Check,
		ArrowTopRight,
		Link2,
		MagnifyingGlass,
		MixerHorizontal,
		PanelRight
	} from 'svelte-radix';
	import NodePreview from '#lib/components/NodePreview.svelte';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import {
		buildPaletteItems,
		filterPaletteItems,
		groupPaletteResults,
		type PaletteItem,
		type PaletteSection
	} from '#lib/components/palette.js';
	import type { TabItem } from '#lib/ui/tabs/tabs-motion.js';
	import { CopyState } from '#lib/utils/clipboard.svelte.js';
	import {
		collapseHeight as collapseY,
		fadeTransition as overlayTransition,
		modShortcut,
		scaleFadeTransition as panelTransition,
		slideFadeX as previewPaneTransition
	} from '#lib/utils/ui.js';
	import { siteConfig, t } from '#lib';

	interface Props {
		open: boolean;
	}

	let { open = $bindable(false) }: Props = $props();

	let query = $state('');
	let selectedIndex = $state(0);
	let showPreview = $state(true);
	let showFilters = $state(true);
	let scopeFilter = $state<'all' | PaletteSection>('all');
	const clipboard = new CopyState();
	const copied = $derived(clipboard.copied);

	let inputEl = $state<HTMLInputElement | null>(null);
	let listEl = $state<HTMLDivElement | null>(null);

	const allItems = $derived.by<PaletteItem[]>(() => buildPaletteItems());
	const filteredItems = $derived.by<PaletteItem[]>(() =>
		filterPaletteItems(allItems, query, scopeFilter)
	);
	const groupedResults = $derived(groupPaletteResults(filteredItems));
	const flatOrderedItems = $derived(
		groupedResults.flatMap((group) => group.items.map((g) => g.item))
	);
	const activeItem = $derived(flatOrderedItems[selectedIndex] ?? null);
	const activeItemId = $derived(activeItem?.id ?? null);
	const activeSystemId = $derived(activeItem?.systemId ?? null);

	$effect(() => {
		if (open) {
			query = '';
			selectedIndex = 0;
			scopeFilter = 'all';
			requestAnimationFrame(() => inputEl?.focus());
		}
	});

	$effect(() => {
		void query;
		void scopeFilter;
		selectedIndex = 0;
	});

	$effect(() => {
		const idx = selectedIndex;
		if (!listEl) return;
		const el = listEl.querySelector<HTMLElement>(`[data-palette-idx="${idx}"]`);
		el?.scrollIntoView({ block: 'nearest' });
	});

	function runItem(item: PaletteItem, newTab = false) {
		open = false;
		if (item.href) {
			if (newTab) {
				window.open(item.href, '_blank', 'noopener,noreferrer');
			} else {
				void goto(item.href);
			}
			return;
		}
		item.action?.();
	}

	function copyActiveLink() {
		if (!activeItem?.href) return;
		void clipboard.copy(
			new URL(activeItem.href, window.location.origin).href,
			t('toast.linkCopied'),
			t('toast.copyFailed')
		);
	}

	function handleInputKeydown(event: KeyboardEvent) {
		const total = flatOrderedItems.length;
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			if (total > 0) selectedIndex = (selectedIndex + 1) % total;
		} else if (event.key === 'ArrowUp') {
			event.preventDefault();
			if (total > 0) selectedIndex = (selectedIndex - 1 + total) % total;
		} else if (event.key === 'Enter') {
			event.preventDefault();
			if (activeItem) {
				runItem(activeItem, event.ctrlKey || event.metaKey);
			}
		}
	}

	const SCOPE_TABS = $derived<TabItem[]>([
		{ id: 'all', label: t('common.all') },
		{ id: 'Servers', label: t('palette.sectionServers') },
		{ id: 'Commands', label: t('palette.sectionCommands') }
	]);

	function sectionLabel(section: PaletteSection): string {
		return section === 'Servers' ? t('palette.sectionServers') : t('palette.sectionCommands');
	}
</script>

<BitsDialog.Root bind:open>
	<BitsDialog.Portal>
		<BitsDialog.Overlay forceMount>
			{#snippet child({ props, open: isOpen })}
				{#if isOpen}
					<div
						{...props}
						in:overlayTransition|global={{ duration: 150 }}
						out:overlayTransition={{ duration: 120 }}
						class="fixed inset-0 z-50 bg-black/45 backdrop-blur-[2px]"
					></div>
				{/if}
			{/snippet}
		</BitsDialog.Overlay>

		<BitsDialog.Content forceMount>
			{#snippet child({ props, open: isOpen })}
				{#if isOpen}
					<div
						{...props}
						class="fixed top-[6svh] left-1/2 z-50 w-[calc(100vw-1.25rem)] -translate-x-1/2 transition-[max-width] duration-200 ease-out outline-none sm:top-[10svh] sm:w-[calc(100vw-2rem)] {showPreview
							? 'max-w-4xl'
							: 'max-w-2xl'}"
					>
						<div
							in:panelTransition|global={{ duration: 180 }}
							out:panelTransition={{ duration: 130 }}
							class="flex h-[82svh] max-h-[620px] flex-col overflow-hidden rounded-md border border-line bg-surface-elevated text-ink sm:h-[74svh]"
							style="box-shadow: var(--shadow-popover);"
						>
							<BitsDialog.Title class="sr-only">
								{t('palette.title', { site: siteConfig.title })}
							</BitsDialog.Title>

							<!-- Top Notion search input bar -->
							<div
								class="flex h-11 shrink-0 items-center gap-2.5 border-b border-line-subtle px-3.5"
							>
								<MagnifyingGlass class="size-4 shrink-0 text-ink-muted" />
								<input
									bind:this={inputEl}
									bind:value={query}
									onkeydown={handleInputKeydown}
									type="text"
									placeholder={t('palette.placeholder')}
									aria-label={t('palette.ariaSearch')}
									class="min-w-0 flex-1 bg-transparent text-[13px] text-ink placeholder:text-ink-muted focus:outline-none"
								/>

								<kbd
									class="hidden shrink-0 rounded bg-surface-hover px-1.5 py-0.5 font-mono text-[10px] text-ink-muted sm:block"
								>
									ESC
								</kbd>

								<div class="flex shrink-0 items-center gap-1">
									<Tooltip
										text={showPreview ? t('palette.hidePreview') : t('palette.showPreview')}
										side="bottom"
									>
										{#snippet trigger({ props: tipProps })}
											<button
												{...tipProps}
												type="button"
												onclick={() => (showPreview = !showPreview)}
												aria-label={showPreview
													? t('palette.hidePreview')
													: t('palette.showPreview')}
												class="hidden size-6 items-center justify-center rounded transition-colors md:flex {showPreview
													? 'bg-accent-soft text-accent'
													: 'text-ink-muted hover:bg-surface-hover hover:text-ink'}"
											>
												<PanelRight class="size-3.5" />
											</button>
										{/snippet}
									</Tooltip>

									<Tooltip
										text={showFilters ? t('palette.hideFilters') : t('palette.showFilters')}
										side="bottom"
									>
										{#snippet trigger({ props: tipProps })}
											<button
												{...tipProps}
												type="button"
												onclick={() => (showFilters = !showFilters)}
												aria-label={showFilters
													? t('palette.hideFilters')
													: t('palette.showFilters')}
												class="flex size-6 items-center justify-center rounded transition-colors {showFilters
													? 'bg-accent-soft text-accent'
													: 'text-ink-muted hover:bg-surface-hover hover:text-ink'}"
											>
												<MixerHorizontal class="size-3.5" />
											</button>
										{/snippet}
									</Tooltip>
								</div>
							</div>

							{#if showFilters}
								<div
									transition:collapseY
									class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-line-subtle px-3 pt-1.5"
								>
									<Tabs
										items={SCOPE_TABS}
										value={scopeFilter}
										onChange={(id) => (scopeFilter = id as 'all' | PaletteSection)}
										ariaLabel={t('palette.scopeSearch')}
										bordered={false}
										compact
										surface="elevated"
									/>
									<span class="mb-1.5 font-num text-[11px] text-ink-muted tabular-nums">
										{t('palette.items', { count: flatOrderedItems.length })}
									</span>
								</div>
							{/if}

							<div
								class="grid min-h-0 flex-1 grid-cols-1 {showPreview
									? 'md:grid-cols-[minmax(0,1fr)_minmax(0,1.25fr)]'
									: ''}"
							>
								<!-- Results list -->
								<div bind:this={listEl} class="sidebar-scroll min-h-0 overflow-y-auto p-2">
									{#if groupedResults.length === 0}
										<p class="py-12 text-center text-xs text-ink-muted">
											{t('common.noMatchingResults')}
										</p>
									{:else}
										{#each groupedResults as group (group.section)}
											<div class="mb-3 last:mb-0">
												<div class="px-2 py-1 text-[11px] font-medium text-ink-muted">
													{sectionLabel(group.section)}
												</div>
												<div class="space-y-0.5">
													{#each group.items as entry (entry.item.id)}
														{@const active = selectedIndex === entry.flatIndex}
														<button
															data-palette-idx={entry.flatIndex}
															type="button"
															onmouseenter={() => (selectedIndex = entry.flatIndex)}
															onclick={(e) => runItem(entry.item, e.ctrlKey || e.metaKey)}
															class="flex w-full items-center justify-between gap-2 rounded px-2 py-1.5 text-left text-[13px] transition-colors {active
																? 'bg-surface-active text-ink'
																: 'text-ink/85 hover:bg-surface-hover'}"
														>
															<span class="min-w-0 truncate font-medium">
																{entry.item.label}
															</span>
														</button>
													{/each}
												</div>
											</div>
										{/each}
									{/if}
								</div>

								<!-- Preview card -->
								{#if showPreview}
									<div
										in:previewPaneTransition={{ duration: 180 }}
										out:previewPaneTransition={{ duration: 130 }}
										class="hidden min-h-0 overflow-y-auto p-3 pl-1 md:flex md:flex-col"
									>
										<div
											class="sidebar-scroll relative flex flex-1 flex-col overflow-y-auto rounded-md border border-line bg-surface p-3.5"
										>
											{#if activeItem?.href}
												<div class="mb-2 flex items-center justify-end">
													<div
														class="inline-flex items-center overflow-hidden rounded border border-line bg-surface-elevated"
													>
														<Tooltip
															text={copied ? t('common.copied') : t('common.copyLink')}
															side="bottom"
														>
															{#snippet trigger({ props: tipProps })}
																<button
																	{...tipProps}
																	type="button"
																	onclick={copyActiveLink}
																	aria-label={t('common.copyLink')}
																	class="flex size-6 items-center justify-center text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
																>
																	{#if copied}
																		<Check class="size-3 text-status-ok" />
																	{:else}
																		<Link2 class="size-3" />
																	{/if}
																</button>
															{/snippet}
														</Tooltip>
														<span class="h-3.5 w-px bg-line-subtle" aria-hidden="true"></span>
														<Tooltip
															text={t('common.openInNewTab')}
															shortcut={modShortcut('Enter')}
															side="bottom"
														>
															{#snippet trigger({ props: tipProps })}
																<a
																	{...tipProps}
																	href={activeItem.href}
																	target="_blank"
																	rel="noopener noreferrer"
																	aria-label={t('common.openInNewTab')}
																	class="flex size-6 items-center justify-center text-ink-secondary transition-colors hover:bg-surface-hover hover:text-ink"
																>
																	<ArrowTopRight class="size-3" />
																</a>
															{/snippet}
														</Tooltip>
													</div>
												</div>
											{/if}

											{#key activeItemId}
												<div class="flex min-w-0 flex-1 flex-col">
													{#if !activeItem}
														<div
															class="flex flex-1 items-center justify-center text-xs text-ink-muted"
														>
															{t('palette.selectPreview')}
														</div>
													{:else if activeSystemId}
														<NodePreview systemId={activeSystemId} chartHeight={170} />
													{:else}
														<div class="flex flex-1 flex-col justify-center space-y-1.5 px-2">
															<h3 class="text-sm font-semibold text-ink">{activeItem.label}</h3>
															{#if activeItem.description}
																<p class="text-xs text-ink-secondary">{activeItem.description}</p>
															{/if}
															<p class="pt-2 text-[11px] text-ink-muted">
																{t('palette.pressEnter')}
															</p>
														</div>
													{/if}
												</div>
											{/key}
										</div>
									</div>
								{/if}
							</div>

							<!-- Bottom hint footer -->
							<div
								class="hidden shrink-0 items-center justify-between border-t border-line-subtle px-3.5 py-1.5 text-[11px] text-ink-muted sm:flex"
							>
								<span>{t('palette.footerNewTab')}</span>
								<span class="inline-flex items-center gap-2">
									<span>{t('palette.footerNavigate')}</span>
									<span class="text-line-strong">/</span>
									<span>{t('palette.footerOpen')}</span>
								</span>
							</div>
						</div>
					</div>
				{/if}
			{/snippet}
		</BitsDialog.Content>
	</BitsDialog.Portal>
</BitsDialog.Root>
