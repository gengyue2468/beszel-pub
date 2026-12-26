<script lang="ts">
	import { t } from '#lib/stores/i18n.svelte.js';

	interface Props {
		label: string;
		direction: 'ascending' | 'descending' | 'none';
		align?: 'left' | 'right';
		onclick: () => void;
	}

	let { label, direction, align = 'left', onclick }: Props = $props();
</script>

<th scope="col" class:is-right={align === 'right'} aria-sort={direction}>
	<button type="button" class="sort-button" {onclick} title={t('common.sortBy')}>
		{label}
	</button>
</th>
