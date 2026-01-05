import { describe, it, expect, vi, beforeEach } from 'vitest';
import { API } from '../api.js';

describe('api.js', () => {
    beforeEach(() => {
        vi.stubGlobal('fetch', vi.fn());
        vi.stubGlobal('dispatchEvent', vi.fn());
        vi.stubGlobal('CustomEvent', vi.fn());
    });

    describe('request', () => {
        it('appends query parameters for GET requests', async () => {
            fetch.mockResolvedValueOnce({
                ok: true,
                status: 200,
                json: async () => ({ success: true }),
            });

            await API.request('/test', { params: { foo: 'bar', baz: 123 } });

            expect(fetch).toHaveBeenCalledWith('/test?foo=bar&baz=123', expect.any(Object));
        });

        it('handles arrays in query parameters', async () => {
            fetch.mockResolvedValueOnce({
                ok: true,
                json: async () => ({}),
            });

            await API.request('/test', { params: { tags: ['a', 'b'] } });

            expect(fetch).toHaveBeenCalledWith('/test?tags=a&tags=b', expect.any(Object));
        });

        it('sets correct headers for POST requests with body', async () => {
            fetch.mockResolvedValueOnce({
                ok: true,
                json: async () => ({}),
            });

            await API.request('/test', {
                method: 'POST',
                body: JSON.stringify({ a: 1 })
            });

            const callOptions = fetch.mock.calls[0][1];
            expect(callOptions.method).toBe('POST');
            expect(callOptions.headers['Content-Type']).toBe('application/json');
        });

        it('dispatches unauthorized event on 401', async () => {
            fetch.mockResolvedValueOnce({
                ok: false,
                status: 401,
                json: async () => ({ error: 'Unauthorized' }),
            });

            try {
                await API.request('/test');
            } catch (e) {
                // expected
            }

            expect(window.dispatchEvent).toHaveBeenCalled();
        });

        it('throws error on non-ok response', async () => {
            fetch.mockResolvedValueOnce({
                ok: false,
                status: 500,
                json: async () => ({ error: 'Server error' }),
            });

            await expect(API.request('/test')).rejects.toThrow('Server error');
        });
    });

    describe('specific endpoints', () => {
        it('getMe calls /api/me', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({ id: 1 }) });
            await API.getMe();
            expect(fetch).toHaveBeenCalledWith('/api/me', expect.any(Object));
        });

        it('getPosts includes params', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => [] });
            await API.getPosts({ page: 1 });
            expect(fetch).toHaveBeenCalledWith('/posts?page=1', expect.any(Object));
        });
    });
});
