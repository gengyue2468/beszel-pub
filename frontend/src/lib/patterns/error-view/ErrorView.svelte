<script lang="ts">
	import type { Snippet } from 'svelte';
	import Button from '../../ui/button/Button.svelte';

	export interface ErrorViewLabels {
		notFoundTitle?: string;
		genericTitle?: string;
		notFoundPrefix?: string;
		notFoundSuffix?: string;
		unexpected?: string;
		backHome?: string;
	}

	interface Props {
		status?: number;
		code?: string;
		pathname?: string;
		message?: string;
		homeHref?: string;
		labels?: ErrorViewLabels;
		actions?: Snippet;
	}

	let {
		status = 404,
		code,
		pathname = '',
		message,
		homeHref = '/',
		labels,
		actions
	}: Props = $props();

	const isNotFound = $derived(status === 404);
	const badgeLabel = $derived(
		code && code !== `HTTP ${status}` && code !== String(status)
			? `${status} / ${code}`
			: `HTTP ${status}`
	);
</script>

<div class="mx-auto flex max-w-md flex-col items-center py-20 text-center">
	<code
		class="rounded bg-status-error-bg/70 px-2 py-0.5 font-mono text-[11px] font-medium tracking-wide text-status-error uppercase"
	>
		{badgeLabel}
	</code>
	<h1 class="mt-2.5 text-base font-semibold text-ink">
		{isNotFound ? (labels?.notFoundTitle ?? '页面不存在') : (labels?.genericTitle ?? '发生错误')}
	</h1>
	<p class="mt-1.5 text-xs text-ink-secondary">
		{#if isNotFound && pathname}
			{labels?.notFoundPrefix ?? '找不到路径 '}
			<code class="rounded bg-surface-hover px-1.5 py-0.5 font-mono text-ink">{pathname}</code>
			{labels?.notFoundSuffix ?? ''}
		{:else}
			{message ?? labels?.unexpected ?? '请稍后重试或返回首页。'}
		{/if}
	</p>
	<div class="mt-5 flex items-center gap-2">
		{#if actions}
			{@render actions()}
		{:else}
			<Button variant="accent" size="sm" href={homeHref}>
				{labels?.backHome ?? '返回首页'}
			</Button>
		{/if}
	</div>
</div>
