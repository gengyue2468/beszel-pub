<script lang="ts">
	import { page } from '$app/state';
	import ErrorView from '#lib/patterns/error-view/ErrorView.svelte';
	import { siteConfig, t } from '#lib';

	const notFoundParts = $derived(t('error.notFoundDetail').split('{path}'));
</script>

<svelte:head>
	<title>{page.status} / {siteConfig.title}</title>
</svelte:head>

<ErrorView
	status={page.status}
	code={page.error?.code}
	pathname={page.url.pathname}
	message={page.error?.message}
	labels={{
		notFoundTitle: t('error.notFound'),
		genericTitle: t('error.generic'),
		notFoundPrefix: notFoundParts[0] ?? '',
		notFoundSuffix: notFoundParts[1] ?? '',
		unexpected: t('error.unexpected'),
		backHome: t('error.backHome')
	}}
/>
