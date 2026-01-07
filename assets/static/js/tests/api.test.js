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

        it('login sends credentials as JSON', async () => {
            TestUtils.mockFetch({ success: true });
            await API.login('test@example.com', 'password');
            expect(fetch).toHaveBeenCalledWith('/login', expect.objectContaining({
                method: 'POST',
                body: JSON.stringify({ email: 'test@example.com', password: 'password' })
            }));
        });

        it('logout uses POST method', async () => {
            TestUtils.mockFetch({ success: true });
            await API.logout();
            expect(fetch).toHaveBeenCalledWith('/logout', expect.objectContaining({ method: 'POST' }));
        });

        it('getPosts uses GET and appends params', async () => {
            TestUtils.mockFetch({});
            await API.getPosts({ category: 1 });
            expect(fetch).toHaveBeenCalledWith('/posts?category=1', expect.any(Object));
        });

        it('createPost handles JSON body', async () => {
            TestUtils.mockFetch({});
            const post = { title: 'T', content: 'C' };
            await API.createPost(post);
            expect(fetch).toHaveBeenCalledWith('/posts/create', expect.objectContaining({
                method: 'POST',
                body: JSON.stringify(post)
            }));
        });

        it('createPost handles FormData body', async () => {
            TestUtils.mockFetch({});
            const formData = new FormData();
            formData.append('title', 'T');
            await API.createPost(formData);
            expect(fetch).toHaveBeenCalledWith('/posts/create', expect.objectContaining({
                method: 'POST',
                body: formData
            }));
        });

        it('admin actions use POST and params', async () => {
            TestUtils.mockFetch({});
            await API.approvePost(1);
            expect(fetch).toHaveBeenCalledWith('/admin/posts/approve', expect.objectContaining({
                method: 'POST',
                body: 'post_id=1'
            }));

            await API.rejectPost(2);
            expect(fetch).toHaveBeenCalledWith('/admin/posts/reject', expect.objectContaining({
                method: 'POST',
                body: 'post_id=2'
            }));

            await API.promoteUser(3);
            expect(fetch).toHaveBeenCalledWith('/admin/users/promote', expect.objectContaining({
                method: 'POST',
                body: 'user_id=3'
            }));
        });

        it('resolveReport sends all required params', async () => {
            TestUtils.mockFetch({});
            await API.resolveReport(1, 'approve', 'post', 2);
            const lastCall = fetch.mock.calls[fetch.mock.calls.length - 1];
            expect(lastCall[0]).toBe('/admin/reports/resolve');
            expect(lastCall[1].body).toContain('report_id=1');
            expect(lastCall[1].body).toContain('action=approve');
            expect(lastCall[1].body).toContain('target_type=post');
            expect(lastCall[1].body).toContain('target_id=2');
        });

        it('reportContent sends all required params', async () => {
            TestUtils.mockFetch({});
            await API.reportContent(1, 'post', 'spam', 'desc');
            const lastCall = fetch.mock.calls[fetch.mock.calls.length - 1];
            expect(lastCall[0]).toBe('/report');
            expect(lastCall[1].body).toContain('target_id=1');
            expect(lastCall[1].body).toContain('target_type=post');
            expect(lastCall[1].body).toContain('reason=spam');
            expect(lastCall[1].body).toContain('description=desc');
        });

        it('delete endpoints use POST and params', async () => {
            TestUtils.mockFetch({});
            await API.deletePost(1);
            expect(fetch).toHaveBeenCalledWith('/posts/delete', expect.objectContaining({
                method: 'POST',
                body: 'post_id=1'
            }));

            await API.deleteComment(2);
            expect(fetch).toHaveBeenCalledWith('/comments/delete', expect.objectContaining({
                method: 'POST',
                body: 'comment_id=2'
            }));
        });

        it('other utility endpoints work', async () => {
            TestUtils.mockFetch({});
            await API.getMe();
            expect(fetch).toHaveBeenCalledWith('/api/me', expect.any(Object));

            await API.getCategories();
            expect(fetch).toHaveBeenCalledWith('/categories', expect.any(Object));

            await API.getNotifications();
            expect(fetch).toHaveBeenCalledWith('/notifications', expect.any(Object));

            await API.getOnlineUsers();
            expect(fetch).toHaveBeenCalledWith('/api/online-users', expect.any(Object));

            await API.getPost(1);
            expect(fetch).toHaveBeenCalledWith('/posts/1', expect.any(Object));

            await API.getPostEdit(1);
            expect(fetch).toHaveBeenCalledWith('/posts/edit/1', expect.any(Object));

            await API.updatePost(1, { title: 'New' });
            expect(fetch).toHaveBeenCalledWith('/posts/edit/1', expect.objectContaining({
                method: 'POST',
                body: 'title=New'
            }));

            await API.createCategory('Tech');
            expect(fetch).toHaveBeenCalledWith('/categories/create', expect.objectContaining({
                method: 'POST',
                body: 'name=Tech'
            }));

            await API.rejectComment(1);
            expect(fetch).toHaveBeenCalledWith('/admin/comments/reject', expect.objectContaining({
                method: 'POST',
                body: 'comment_id=1'
            }));

            await API.requestModerator();
            expect(fetch).toHaveBeenCalledWith('/moderator/request', expect.objectContaining({
                method: 'POST'
            }));

            await API.getAdminDashboard();
            expect(fetch).toHaveBeenCalledWith('/admin', expect.any(Object));

            await API.approveComment(1);
            expect(fetch).toHaveBeenCalledWith('/admin/comments/approve', expect.objectContaining({
                method: 'POST',
                body: 'comment_id=1'
            }));

            await API.getMessages(1);
            expect(fetch).toHaveBeenCalledWith('/api/messages?user_id=1&limit=10&offset=0', expect.any(Object));

            await API.vote(1, 'post', 1);
            expect(fetch).toHaveBeenCalledWith('/likes', expect.objectContaining({
                method: 'POST',
                body: 'target_id=1&target_type=post&value=1'
            }));

            await API.createComment({ body: 'hi' });
            expect(fetch).toHaveBeenCalledWith('/comments/create', expect.objectContaining({
                method: 'POST',
                body: JSON.stringify({ body: 'hi' })
            }));

            await API.getUnreadCount();
            expect(fetch).toHaveBeenCalledWith('/notifications/unread-count', expect.any(Object));

            await API.markAllNotificationsRead();
            expect(fetch).toHaveBeenCalledWith('/notifications/mark-all-read', expect.objectContaining({
                method: 'POST'
            }));
        });
    });
});
