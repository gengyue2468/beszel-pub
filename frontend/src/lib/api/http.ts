import { resolveApiBase } from './api-base.js';

export interface HttpErrorOptions {
	message: string;
	status?: number;
	code?: string;
	data?: unknown;
	isCanceled?: boolean;
	cause?: unknown;
}

export interface HttpRequestConfig {
	params?: Record<string, string | number | boolean | undefined>;
	headers?: Record<string, string>;
	signal?: AbortSignal;
	timeout?: number;
}

export class HttpError extends Error {
	readonly status?: number;
	readonly code?: string;
	readonly data?: unknown;
	readonly isCanceled: boolean;

	constructor(options: HttpErrorOptions) {
		super(options.message, { cause: options.cause });
		this.name = 'HttpError';
		this.status = options.status;
		this.code = options.code;
		this.data = options.data;
		this.isCanceled = options.isCanceled ?? false;
	}
}

export function isHttpError(error: unknown): error is HttpError {
	return error instanceof HttpError;
}

export function isCancelError(error: unknown): boolean {
	return (
		(error instanceof HttpError && error.isCanceled) ||
		(error instanceof DOMException && error.name === 'AbortError')
	);
}

export const apiBase = resolveApiBase(import.meta.env.VITE_BESZEL_API_BASE, import.meta.env.DEV);
const DEFAULT_TIMEOUT_MS = 15_000;

function extractErrorMessage(data: unknown, fallback: string): string {
	if (typeof data === 'string' && data.trim()) return data.trim();
	if (data && typeof data === 'object') {
		const record = data as Record<string, unknown>;
		for (const key of ['error', 'message', 'detail']) {
			if (typeof record[key] === 'string' && record[key].trim()) {
				return record[key].trim();
			}
		}
	}
	return fallback;
}

function buildUrl(path: string, params?: HttpRequestConfig['params']): string {
	const normalizedPath = path.startsWith('/') ? path : `/${path}`;
	let full = `${apiBase}${normalizedPath}`;
	if (params) {
		const search = new URLSearchParams();
		for (const [key, value] of Object.entries(params)) {
			if (value !== undefined) search.set(key, String(value));
		}
		const qs = search.toString();
		if (qs) full += (full.includes('?') ? '&' : '?') + qs;
	}
	return full;
}

async function parseResponseBody(response: Response): Promise<unknown> {
	const contentType = response.headers.get('content-type') ?? '';
	if (contentType.includes('application/json')) {
		return response.json();
	}
	const text = await response.text();
	if (!text) return undefined;
	try {
		return JSON.parse(text);
	} catch {
		return text;
	}
}

async function getJson<T>(url: string, config: HttpRequestConfig = {}): Promise<T> {
	const timeoutMs = config.timeout ?? DEFAULT_TIMEOUT_MS;
	const controller = new AbortController();
	let timedOut = false;

	const onAbort = () => controller.abort(config.signal?.reason);
	if (config.signal) {
		if (config.signal.aborted) {
			throw new HttpError({
				message: 'Request canceled',
				code: 'ERR_CANCELED',
				isCanceled: true
			});
		}
		config.signal.addEventListener('abort', onAbort, { once: true });
	}

	const timer =
		timeoutMs > 0
			? setTimeout(() => {
					timedOut = true;
					controller.abort();
				}, timeoutMs)
			: null;

	try {
		const response = await fetch(buildUrl(url, config.params), {
			method: 'GET',
			headers: {
				Accept: 'application/json',
				...config.headers
			},
			signal: controller.signal
		});
		const data = await parseResponseBody(response);

		if (!response.ok) {
			const fallback = `Request failed with status ${response.status}`;
			throw new HttpError({
				message: extractErrorMessage(data, fallback),
				status: response.status,
				data
			});
		}

		return data as T;
	} catch (error: unknown) {
		if (error instanceof HttpError) throw error;
		if (timedOut) {
			throw new HttpError({
				message: `Request timed out after ${timeoutMs}ms`,
				code: 'ECONNABORTED',
				isCanceled: false,
				cause: error
			});
		}
		if (config.signal?.aborted || (error instanceof DOMException && error.name === 'AbortError')) {
			throw new HttpError({
				message: 'Request canceled',
				code: 'ERR_CANCELED',
				isCanceled: true,
				cause: error
			});
		}
		throw new HttpError({
			message: error instanceof Error ? error.message : 'Network error',
			cause: error
		});
	} finally {
		if (timer !== null) clearTimeout(timer);
		config.signal?.removeEventListener('abort', onAbort);
	}
}

export const http = {
	get: getJson
};
