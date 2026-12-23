import { extractErrorCode, isCancelError } from '#lib/api/http.js';
import { toast } from '#lib/stores/toast.svelte.js';

export function handleError({
	error,
	status,
	message
}: {
	error: unknown;
	status: number;
	message: string;
}): App.Error {
	const code: string = extractErrorCode(error) ?? `HTTP ${status}`;
	const detail: string =
		error instanceof Error && error.message.trim() ? error.message.trim() : message;

	if (!isCancelError(error) && status >= 500) {
		toast.error(`[${code}] ${detail}`);
	}

	return { message: detail, code, status };
}
