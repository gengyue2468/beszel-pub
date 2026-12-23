<script lang="ts">
	import '@fontsource/azeret-mono/400.css';
	import '@fontsource/azeret-mono/500.css';
	import '@fontsource/azeret-mono/600.css';
	import 'skullet/styles.css';
	import './layout.css';
	import { page } from '$app/state';
	import faviconLight from '#lib/assets/favicon.ico';
	import faviconDark from '#lib/assets/favicon-dark.ico';
	import AppShell from '#lib/components/AppShell.svelte';
	import { beszelStore, formatError, i18n, isCancelError, siteConfig, theme, toast } from '#lib';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	function needsCountryFlagPolyfill(): boolean {
		if (typeof document === 'undefined') return false;
		try {
			const canvas = document.createElement('canvas');
			canvas.width = 24;
			canvas.height = 18;
			const ctx = canvas.getContext('2d', { willReadFrequently: true });
			if (!ctx) return false;
			ctx.font = '16px sans-serif';
			ctx.fillText('\uD83C\uDDFA\uD83C\uDDF8', 0, 15);
			const { data } = ctx.getImageData(0, 0, canvas.width, canvas.height);
			for (let i = 0; i < data.length; i += 4) {
				if (data[i + 3] > 0 && (data[i] !== data[i + 1] || data[i] !== data[i + 2])) {
					return false;
				}
			}
			return true;
		} catch {
			return false;
		}
	}

	$effect(() => theme.init());
	$effect(() => i18n.init());
	$effect(() => beszelStore.init());
	$effect(() => {
		const onUnhandledRejection = (event: PromiseRejectionEvent) => {
			if (isCancelError(event.reason)) return;
			toast.error(formatError(event.reason, 'Unhandled async error'));
		};
		const onWindowError = (event: ErrorEvent) => {
			if (!event.error && !event.message) return;
			toast.error(formatError(event.error ?? new Error(event.message), 'Runtime error'));
		};
		window.addEventListener('unhandledrejection', onUnhandledRejection);
		window.addEventListener('error', onWindowError);
		return () => {
			window.removeEventListener('unhandledrejection', onUnhandledRejection);
			window.removeEventListener('error', onWindowError);
		};
	});
	$effect(() => {
		if (!needsCountryFlagPolyfill()) return;
		void Promise.all([
			import('country-flag-emoji-polyfill'),
			import('country-flag-emoji-polyfill/dist/TwemojiCountryFlags.woff2?url')
		]).then(([{ polyfillCountryFlagEmojis }, { default: twemojiFlagsUrl }]) => {
			polyfillCountryFlagEmojis('Twemoji Country Flags', twemojiFlagsUrl);
		});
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
