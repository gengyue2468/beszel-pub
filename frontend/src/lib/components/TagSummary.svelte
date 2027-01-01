<script lang="ts">
	import { t, type BeszelNode } from '#lib';

	interface Props {
		nodes: BeszelNode[];
		selected?: string[];
		onToggle: (tag: string) => void;
	}

	let { nodes, selected = [], onToggle }: Props = $props();

	interface TagSummaryRow {
		id: string;
		label: string;
		online: number;
		total: number;
	}

	const rows = $derived.by<TagSummaryRow[]>(() => {
		const map = new Map<string, TagSummaryRow>();
		for (const node of nodes) {
			const seen = new Set<string>();
			for (const raw of node.tags ?? []) {
				const tag = raw.trim();
				if (!tag || seen.has(tag)) continue;
				seen.add(tag);
				const row = map.get(tag) ?? { id: tag, label: tag, online: 0, total: 0 };
				row.total += 1;
				if (node.status === 'up') row.online += 1;
				map.set(tag, row);
			}
		}
		for (const tag of selected) {
			if (!map.has(tag)) map.set(tag, { id: tag, label: tag, online: 0, total: 0 });
		}
		return [...map.values()].sort((a, b) =>
			a.label.localeCompare(b.label, undefined, { numeric: true, sensitivity: 'base' })
		);
	});
</script>

{#if rows.length > 0}
	<fieldset class="box">
		<legend>{t('common.tags')} ({rows.length})</legend>
		<ul class="itemlist">
			{#each rows as tag (tag.id)}
				<li>
					<span class="grow">
						<button
							type="button"
							class="tag-summary__toggle"
							class:is-active={selected.includes(tag.id)}
							aria-pressed={selected.includes(tag.id)}
							onclick={() => onToggle(tag.id)}
						>
							{tag.label}
						</button>
					</span>
					<span class="count meta">{tag.online} / {tag.total}</span>
				</li>
			{/each}
		</ul>
	</fieldset>
{/if}
