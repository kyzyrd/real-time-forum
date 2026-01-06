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

        it('login sends credentials as JSON', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({ success: true }) });
            await API.login('test@example.com', 'password');
            expect(fetch).toHaveBeenCalledWith('/login', expect.objectContaining({
                method: 'POST',
                body: JSON.stringify({ email: 'test@example.com', password: 'password' })
            }));
        });

        it('register sends user data as JSON', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({ success: true }) });
            const user = { username: 'test', email: 'test@example.com', password: 'password' };
            await API.register(user);
            expect(fetch).toHaveBeenCalledWith('/register', expect.objectContaining({
                method: 'POST',
                body: JSON.stringify(user)
            }));
        });

        it('logout uses POST method', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({}) });
            await API.logout();
            expect(fetch).toHaveBeenCalledWith('/logout', expect.objectContaining({ method: 'POST' }));
        });

        it('getPosts includes params', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => [] });
            await API.getPosts({ page: 1 });
            expect(fetch).toHaveBeenCalledWith('/posts?page=1', expect.any(Object));
        });

        it('createPost handles FormData', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({ id: 1 }) });
            const formData = new FormData();
            formData.append('title', 'Test');
            await API.createPost(formData);
            expect(fetch).toHaveBeenCalledWith('/posts/create', expect.objectContaining({
                method: 'POST',
                body: formData
            }));
        });

        it('createComment sends JSON body', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({ ok: true }) });
            const comment = { post_id: 1, body: 'test' };
            await API.createComment(comment);
            expect(fetch).toHaveBeenCalledWith('/comments/create', expect.objectContaining({
                method: 'POST',
                body: JSON.stringify(comment)
            }));
        });

        it('markNotificationRead appends params to URLSearchParams for POST', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({}) });
            await API.markNotificationRead(123);
            const callOptions = fetch.mock.calls[fetch.mock.calls.length - 1][1];
            expect(callOptions.method).toBe('POST');
            expect(callOptions.body).toBe('notification_id=123');
            expect(callOptions.headers['Content-Type']).toBe('application/x-www-form-urlencoded');
        });

        it('vote sends correct params', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({}) });
            await API.vote(1, 'post', 1);
            const callOptions = fetch.mock.calls[fetch.mock.calls.length - 1][1];
            expect(callOptions.body).toBe('target_id=1&target_type=post&value=1');
        });

        it('admin actions use correct endpoints and methods', async () => {
            fetch.mockResolvedValue({ ok: true, json: async () => ({}) });

            await API.approvePost(1);
            expect(fetch).toHaveBeenCalledWith('/admin/posts/approve', expect.objectContaining({
                method: 'POST',
                body: 'post_id=1'
            }));

            await API.rejectComment(2);
            expect(fetch).toHaveBeenCalledWith('/admin/comments/reject', expect.objectContaining({
                method: 'POST',
                body: 'comment_id=2'
            }));

            await API.promoteUser(3);
            expect(fetch).toHaveBeenCalledWith('/admin/users/promote', expect.objectContaining({
                method: 'POST',
                body: 'user_id=3'
            }));
        });

        it('updateProfile uses PUT method', async () => {
            fetch.mockResolvedValueOnce({ ok: true, json: async () => ({}) });
            const data = { bio: 'test' };
            await API.updateProfile(data);
            expect(fetch).toHaveBeenCalledWith('/api/profile', expect.objectContaining({
                method: 'PUT',
                body: JSON.stringify(data)
            }));
        });
    });
});
