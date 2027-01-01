import type { BeszelNode } from '#lib/api/beszel.js';
import { extractOsFamily } from './navigation.js';

export type TagMatchMode = 'all' | 'any';

export interface FilterChip {
	id: string;
	label: string;
	value: string;
	removeLabel: string;
	onRemove: () => void;
}

export function parseTagList(raw: string | null | undefined): string[] {
	if (!raw) return [];
	const result: string[] = [];
	const seen = new Set<string>();
	for (const part of raw.split(',')) {
		const tag = part.trim();
		if (!tag || seen.has(tag)) continue;
		seen.add(tag);
		result.push(tag);
	}
	return result;
}

export function parseTagMatchMode(raw: string | null | undefined): TagMatchMode {
	return raw === 'any' ? 'any' : 'all';
}

export function readTagFilter(params: { get(name: string): string | null }): {
	tags: string[];
	mode: TagMatchMode;
} {
	return {
		tags: parseTagList(params.get('tags') ?? params.get('tag')),
		mode: parseTagMatchMode(params.get('tagMode'))
	};
}

export function writeTagFilter(
	params: URLSearchParams,
	tags: string[],
	mode: TagMatchMode = 'all'
): void {
	params.delete('tag');
	const normalized = parseTagList(tags.join(','));
	if (normalized.length > 0) params.set('tags', normalized.join(','));
	else params.delete('tags');
	if (normalized.length > 1 && mode === 'any') params.set('tagMode', 'any');
	else params.delete('tagMode');
}

export function toggleTag(tags: string[], tag: string): string[] {
	const normalized = parseTagList(tags.join(','));
	return normalized.includes(tag)
		? normalized.filter((item) => item !== tag)
		: [...normalized, tag];
}

export function nodeMatchesTags(
	node: BeszelNode,
	tags: string[],
	mode: TagMatchMode = 'all'
): boolean {
	if (tags.length === 0) return true;
	const nodeTags = new Set((node.tags ?? []).map((tag) => tag.trim()).filter(Boolean));
	return mode === 'any'
		? tags.some((tag) => nodeTags.has(tag))
		: tags.every((tag) => nodeTags.has(tag));
}

export function filterNodesByTags(
	nodes: BeszelNode[],
	tags: string[],
	mode: TagMatchMode = 'all'
): BeszelNode[] {
	if (tags.length === 0) return nodes;
	return nodes.filter((node) => nodeMatchesTags(node, tags, mode));
}

export function filterNodesByOs(
	nodes: BeszelNode[],
	osId: string | null | undefined
): BeszelNode[] {
	if (!osId || osId === '__all__') return nodes;
	return nodes.filter((node) => extractOsFamily(node.os).toLowerCase() === osId);
}

export function tagFilterHref(
	pathname: string,
	tags: string[],
	mode: TagMatchMode = 'all'
): string {
	const params = new URLSearchParams();
	writeTagFilter(params, tags, mode);
	const query = params.toString();
	return query ? `${pathname}?${query}` : pathname;
}
