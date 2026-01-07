import { describe, it, expect, vi, beforeEach } from 'vitest';
import { API } from '../api.js';
import { TestUtils } from './TestUtils.js';

describe('api.js', () => {
    beforeEach(() => {
        vi.stubGlobal('dispatchEvent', vi.fn());
    });

    describe('request', () => {
        it('appends query parameters for GET requests', async () => {
            TestUtils.mockFetch({ success: true });

            await API.request('/test', { params: { foo: 'bar', baz: 123 } });

            expect(fetch).toHaveBeenCalledWith('/test?foo=bar&baz=123', expect.any(Object));
        });

        it('handles arrays in query parameters', async () => {
            TestUtils.mockFetch({});

            await API.request('/test', { params: { tags: ['a', 'b'] } });

            expect(fetch).toHaveBeenCalledWith('/test?tags=a&tags=b', expect.any(Object));
        });

        it('dispatches unauthorized event on 401', async () => {
            TestUtils.mockFetch({ error: 'Unauthorized' }, false, 401);

            try {
                await API.request('/test');
            } catch (e) { /* expected */ }

            expect(window.dispatchEvent).toHaveBeenCalled();
        });

        it('throws error on non-ok response', async () => {
            TestUtils.mockFetch({ error: 'Server error' }, false, 500);

            await expect(API.request('/test')).rejects.toThrow('Server error');
        });
    });

    describe('specific endpoints', () => {
        it('register sends user data as JSON', async () => {
            TestUtils.mockFetch({ success: true });
            const user = { username: 'test', email: 'test@example.com', password: 'password' };
            await API.register(user);
            expect(fetch).toHaveBeenCalledWith('/register', expect.objectContaining({
                method: 'POST',
                body: JSON.stringify(user)
            }));
        });

        it('markNotificationRead sends notification_id in body', async () => {
            TestUtils.mockFetch({});
            await API.markNotificationRead(123);
            const callOptions = fetch.mock.calls[fetch.mock.calls.length - 1][1];
            expect(callOptions.method).toBe('POST');
            expect(callOptions.body).toBe('notification_id=123');
        });

        it('updateProfile uses PUT method', async () => {
            TestUtils.mockFetch({});
            const data = { bio: 'test' };
            await API.updateProfile(data);
            expect(fetch).toHaveBeenCalledWith('/api/profile', expect.objectContaining({
                method: 'PUT',
                body: JSON.stringify(data)
            }));
        });
    });
});
