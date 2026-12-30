<script lang="ts">
	import { page } from '$app/state';
	import ServerName from '#lib/components/ServerName.svelte';
	import { beszelStore, buildNavItems, t } from '#lib';

	const navItems = $derived(buildNavItems(beszelStore.nodes));

	function normalizePath(value: string): string {
		try {
			return decodeURIComponent(value);
		} catch {
			return value;
		}
	}

	function isActive(href: string): boolean {
		const path = normalizePath(page.url.pathname);
		if (href === '/') return path === '/';
		return path === href || path.startsWith(`${href}/`);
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
</script>

<nav class="leftnav" aria-label={t('layout.navigation')}>
	<ul class="menu">
		{#each navItems as item (item.id)}
			<li>
				{#if item.children.length === 0}
					<a
						href={item.href}
						class:current={isActive(item.href)}
						aria-current={isActive(item.href) ? 'page' : undefined}
					>
						{item.label}
					</a>
				{:else}
					<span class="group-title">{item.label}</span>
					<ul>
						{#each item.children as child (child.id)}
							<li>
								<a
									href={child.href}
									class:current={isChildActive(child.href)}
									aria-current={isChildActive(child.href) ? 'page' : undefined}
									title={child.label}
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
</nav>
