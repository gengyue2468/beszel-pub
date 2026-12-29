<script lang="ts">
	import ServerName from '#lib/components/ServerName.svelte';
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import {
		beszelStore,
		buildNavItems,
		i18n,
		LOCALES,
		siteConfig,
		t,
		toast,
		theme,
		type NavId,
		type ThemeMode
	} from '#lib';
	import CanonicalIcon from '#lib/ui/icon/CanonicalIcon.svelte';

	interface Props {
		open: boolean;
		mobileOpen: boolean;
		onCloseMobile: () => void;
		onToggleMobile: () => void;
		onToggle: () => void;
	}

	let { open, mobileOpen, onCloseMobile, onToggleMobile, onToggle }: Props = $props();

	const navItems = $derived(buildNavItems(beszelStore.nodes));
	let openGroups = $state<Record<string, boolean>>({});
	const brandParts = $derived.by(() => {
		const title = siteConfig.title;
		const dot = title.indexOf('.');
		if (dot <= 0) return { base: title, suffix: '' };
		return { base: title.slice(0, dot), suffix: title.slice(dot) };
	});

	const NAV_ICONS: Record<string, string> = {
		home: 'switcher-dashboard',
		systems: 'status',
		os: 'layout-grid',
		monitors: 'notifications'
	};

	const THEME_OPTIONS: Array<{
		id: ThemeMode;
		labelKey: 'layout.themeAuto' | 'layout.themeLight' | 'layout.themeDark';
	}> = [
		{ id: 'system', labelKey: 'layout.themeAuto' },
		{ id: 'light', labelKey: 'layout.themeLight' },
		{ id: 'dark', labelKey: 'layout.themeDark' }
	];

	function isActive(id: string, href: string): boolean {
		const path = page.url.pathname;
		if (id === 'home' || href === '/') return path === '/';
		return path === href || path.startsWith(`${href}/`);
	}

	function normalizePath(value: string): string {
		try {
			return decodeURIComponent(value);
		} catch {
			return value;
		}
	}

	function isChildActive(href: string): boolean {
		const current = page.url;
		const target = new URL(href, current.origin);
		if (normalizePath(current.pathname) !== normalizePath(target.pathname)) return false;
		if (target.searchParams.has('protocol')) {
			return current.searchParams.get('protocol') === target.searchParams.get('protocol');
		}
		if (normalizePath(target.pathname) === '/monitors') {
			return !current.searchParams.has('protocol');
		}
		return true;
	}

	function isGroupOpen(id: NavId): boolean {
		return openGroups[id] ?? false;
	}

	function toggleGroup(id: NavId) {
		if (!open && !mobileOpen) {
			onToggle();
			openGroups = { ...openGroups, [id]: true };
			return;
		}
		openGroups = { ...openGroups, [id]: !isGroupOpen(id) };
	}

	$effect(() => {
		const path = normalizePath(page.url.pathname);
		untrack(() => {
			if (path === '/systems' || path.startsWith('/systems/')) setGroupOpen('systems');
			if (path === '/os' || path.startsWith('/os/')) setGroupOpen('os');
			if (path === '/monitors' || path.startsWith('/monitors/')) setGroupOpen('monitors');
		});
	});

	function setGroupOpen(id: NavId) {
		if (openGroups[id]) return;
		openGroups = { ...openGroups, [id]: true };
	}

	function selectLocale(id: string) {
		const locale = id as (typeof LOCALES)[number]['id'];
		i18n.set(locale);
		const label = LOCALES.find((option) => option.id === locale)?.label ?? locale;
		toast.success(t('toast.languageChanged', { label }));
	}
</script>

<header class="l-navigation-bar sidebar-mobile-bar">
	<a class="sidebar-brand" href="/" onclick={onCloseMobile}>
		{brandParts.base}<span>{brandParts.suffix}</span>
	</a>
	<button
		class="sidebar-mobile-button"
		type="button"
		aria-label={t('layout.openSidebar')}
		aria-expanded={mobileOpen}
		aria-controls="main-navigation"
		onclick={onToggleMobile}
	>
		<CanonicalIcon name="menu" />
		<span>{t('layout.navigation')}</span>
	</button>
</header>

{#if mobileOpen}
	<button
		class="nav-backdrop"
		type="button"
		aria-label={t('layout.closeSidebar')}
		onclick={onCloseMobile}
	></button>
{/if}

<nav
	id="main-navigation"
	aria-label={t('layout.navigation')}
	class="l-navigation sidebar {open ? 'is-pinned' : 'is-collapsed'} {mobileOpen
		? 'is-mobile-open'
		: ''}"
>
	<div class="sidebar-inner">
		<div class="sidebar-header">
			<a class="sidebar-brand" href="/" onclick={onCloseMobile}>
				{brandParts.base}<span>{brandParts.suffix}</span>
			</a>
			<button
				class="sidebar-close"
				type="button"
				aria-label={t('layout.closeSidebar')}
				onclick={onCloseMobile}
			>
				<CanonicalIcon name="close" />
			</button>
		</div>

		<ul class="sidebar-list">
			{#each navItems as item (item.id)}
				{@const active = isActive(item.id, item.href)}
				<li>
					{#if item.children.length === 0}
						<a
							class="sidebar-link"
							class:sidebar-link--active={active}
							href={item.href}
							aria-current={active ? 'page' : undefined}
							title={!open ? item.label : undefined}
							onclick={onCloseMobile}
						>
							<CanonicalIcon
								name={NAV_ICONS[item.id] ?? 'switcher-dashboard'}
								class="sidebar-link__icon"
							/>
							<span class="sidebar-link__label">{item.label}</span>
						</a>
					{:else}
						<button
							class="sidebar-link sidebar-group"
							class:sidebar-group--active={active}
							type="button"
							aria-label={item.label}
							aria-expanded={isGroupOpen(item.id) && (open || mobileOpen)}
							aria-controls={`sidebar-group-${item.id}`}
							title={!open ? item.label : undefined}
							onclick={() => toggleGroup(item.id)}
						>
							<CanonicalIcon
								name={NAV_ICONS[item.id] ?? 'switcher-dashboard'}
								class="sidebar-link__icon"
							/>
							<span class="sidebar-link__label">{item.label}</span>
							<CanonicalIcon
								name={isGroupOpen(item.id) ? 'chevron-down' : 'chevron-right'}
								class="sidebar-group__chevron"
							/>
						</button>
						<ul
							id={`sidebar-group-${item.id}`}
							class="sidebar-sublist"
							hidden={!isGroupOpen(item.id)}
						>
							{#each item.children as child (child.id)}
								{@const childActive = isChildActive(child.href)}
								<li>
									<a
										class="sidebar-sublink"
										class:sidebar-sublink--active={childActive}
										href={child.href}
										aria-current={childActive ? 'page' : undefined}
										title={child.label}
										onclick={onCloseMobile}
									>
										<ServerName name={child.label} />
									</a>
								</li>
							{/each}
						</ul>
					{/if}
				</li>
			{/each}
		</ul>

		<div class="sidebar-footer">
			<div class="sidebar-controls">
				<label class="sidebar-field" title={t('layout.theme')}>
					<svg
						viewBox="0 0 24 24"
						width="16"
						height="16"
						fill="none"
						stroke="currentColor"
						stroke-width="1.7"
						aria-hidden="true"
					>
						<circle cx="12" cy="12" r="9" />
						<path d="M12 3a9 9 0 0 1 0 18Z" fill="currentColor" stroke="none" />
					</svg>
					<select
						aria-label={t('layout.theme')}
						value={theme.mode}
						onchange={(event) => theme.set(event.currentTarget.value as ThemeMode)}
					>
						{#each THEME_OPTIONS as option (option.id)}
							<option value={option.id}>{t(option.labelKey)}</option>
						{/each}
					</select>
				</label>
				<label class="sidebar-field" title={t('layout.language')}>
					<svg
						viewBox="0 0 24 24"
						width="16"
						height="16"
						fill="none"
						stroke="currentColor"
						stroke-width="1.7"
						aria-hidden="true"
					>
						<circle cx="12" cy="12" r="9" />
						<path
							d="M3 12h18M12 3c2.5 2.5 3.5 5.5 3.5 9s-1 6.5-3.5 9c-2.5-2.5-3.5-5.5-3.5-9s1-6.5 3.5-9Z"
						/>
					</svg>
					<select
						aria-label={t('layout.language')}
						value={i18n.locale}
						onchange={(event) => selectLocale(event.currentTarget.value)}
					>
						{#each LOCALES as option (option.id)}
							<option value={option.id}>{option.label}</option>
						{/each}
					</select>
				</label>
			</div>
			<div class="sidebar-footer__toggle">
				<button
					class="sidebar-collapse"
					type="button"
					aria-label={open ? t('layout.closeSidebar') : t('layout.openSidebar')}
					aria-expanded={open}
					aria-controls="main-navigation"
					title={open ? t('layout.closeSidebar') : t('layout.openSidebar')}
					onclick={onToggle}
				>
					<CanonicalIcon name={open ? 'collapse-side-nav' : 'expand-side-nav'} size={16} />
				</button>
			</div>
		</div>
	</div>
</nav>
