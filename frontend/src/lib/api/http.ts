import axios from 'axios';
import { resolveApiBase } from './api-base.js';

export const apiBase = resolveApiBase(import.meta.env.VITE_BESZEL_API_BASE, import.meta.env.DEV);

export const http = axios.create({
	baseURL: apiBase,
	timeout: 15_000,
	headers: {
		Accept: 'application/json'
	}
});
