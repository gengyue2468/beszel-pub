<script lang="ts">
	import Dialog from '#lib/ui/dialog/Dialog.svelte';
	import MonitorTable from '#lib/components/MonitorTable.svelte';
	import { t } from '#lib';
	import type { MonitorRow } from '#lib/utils/home-data.js';

	interface Props {
		open: boolean;
		rows: MonitorRow[];
		title?: string;
	}

	let { open = $bindable(false), rows, title }: Props = $props();
</script>

<Dialog
	bind:open
	title={title ?? t('monitors.title')}
	fullPageHref="/monitors"
	size="xl"
	flush
	labels={{
		openAsFullPage: t('common.openAsFullPage'),
		openInNewTab: t('common.openInNewTab'),
		copyLink: t('common.copyLink'),
		copied: t('common.copied'),
		toastCopied: t('toast.linkCopied'),
		toastCopyFailed: t('toast.copyFailed'),
		close: t('common.close')
	}}
>
	<div class="sidebar-scroll max-h-[calc(82svh-2.25rem)] overflow-y-auto">
		<MonitorTable {rows} />
	</div>
</Dialog>
