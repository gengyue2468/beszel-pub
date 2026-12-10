<script lang="ts">
	import '@fontsource/schibsted-grotesk/400.css';
	import '@fontsource/schibsted-grotesk/500.css';
	import '@fontsource/schibsted-grotesk/600.css';
	import '@fontsource/schibsted-grotesk/700.css';
	import '@fontsource/barlow/400.css';
	import '@fontsource/barlow/500.css';
	import '@fontsource/barlow/600.css';
	import '@fontsource/azeret-mono/400.css';
	import '@fontsource/azeret-mono/500.css';
	import '@fontsource/azeret-mono/600.css';
	import 'skullet/styles.css';
	import './layout.css';
	import { page } from '$app/state';
	import { polyfillCountryFlagEmojis } from 'country-flag-emoji-polyfill';
	import twemojiFlagsUrl from 'country-flag-emoji-polyfill/dist/TwemojiCountryFlags.woff2?url';
	import faviconLight from '#lib/assets/favicon.ico';
	import faviconDark from '#lib/assets/favicon-dark.ico';
	import AppShell from '#lib/components/AppShell.svelte';
	import { beszelStore, i18n, siteConfig, theme } from '#lib';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	$effect(() => theme.init());
	$effect(() => i18n.init());
	$effect(() => beszelStore.init());
	$effect(() => {
		polyfillCountryFlagEmojis('Twemoji Country Flags', twemojiFlagsUrl);
	});
</script>

<svelte:head>
	<title>{siteConfig.title}</title>
	<meta name="description" content={siteConfig.description} />
	<link rel="icon" href={faviconLight} media="(prefers-color-scheme: light)" />
	<link rel="icon" href={faviconDark} media="(prefers-color-scheme: dark)" />
</svelte:head>

<AppShell>
	{#key page.url.pathname}
		{@render children()}
	{/key}
</AppShell>
