import assert from 'node:assert/strict';
import test from 'node:test';
import { resolveApiBase } from './api-base.ts';

void test('development always uses the local API proxy', () => {
	assert.equal(resolveApiBase('https://api.example.com', true), '/api');
	assert.equal(resolveApiBase('invalid', true), '/api');
});

void test('production supports same-origin and independent API bases', () => {
	assert.equal(resolveApiBase(undefined, false), '/api');
	assert.equal(resolveApiBase('/api/', false), '/api');
	assert.equal(resolveApiBase('/', false), '');
	assert.equal(resolveApiBase('https://api.example.com/', false), 'https://api.example.com');
	assert.equal(
		resolveApiBase('https://api.example.com/api/', false),
		'https://api.example.com/api'
	);
});

void test('invalid or unsafe API bases are rejected', () => {
	for (const value of [
		'//evil.example',
		'/\\evil.example',
		'api',
		'javascript:alert(1)',
		'https://user:pass@example.com',
		'https://example.com/api?token=x',
		'/api#fragment'
	]) {
		assert.throws(() => resolveApiBase(value, false), value);
	}
});
