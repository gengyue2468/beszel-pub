export function resolveApiBase(configured: string | undefined, development: boolean): string {
	if (development) return '/api';
	const base = configured?.trim() || '/api';

	// Only absolute HTTP(S) URLs and same-origin absolute paths are supported.
	// In particular, protocol-relative URLs must not silently change origin.
	const relative = base.startsWith('/') && !base.startsWith('//') && !base.includes('\\');
	let url: URL;
	try {
		url = relative ? new URL(base, 'https://example.invalid') : new URL(base);
	} catch {
		throw new Error('VITE_BESZEL_API_BASE must be an HTTP(S) URL or a same-origin absolute path');
	}
	if (
		!['http:', 'https:'].includes(url.protocol) ||
		url.username ||
		url.password ||
		url.search ||
		url.hash
	) {
		throw new Error('VITE_BESZEL_API_BASE must not contain credentials, a query, or a fragment');
	}
	const path = url.pathname.replace(/\/+$/, '');
	return relative ? path : `${url.origin}${path}`;
}
