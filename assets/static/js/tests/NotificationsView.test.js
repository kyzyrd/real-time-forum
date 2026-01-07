import { describe, it, expect, vi, beforeEach } from 'vitest';
import { NotificationsView } from '../views/NotificationsView.js';
import { API } from '../api.js';
import { state } from '../state.js';

import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');
vi.mock('../state.js', () => ({
    state: {
        setUnreadNotificationCount: vi.fn()
    }
}));

describe('NotificationsView.js', () => {
    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
    });

    it('renders notifications for different types', async () => {
        const mockNotifications = [
            { notification_type: 'like', actor_username: 'u1', target_type: 'post', target_title: 'T1', is_read: false, created_at: new Date().toISOString() },
            { notification_type: 'comment', actor_username: 'u2', target_type: 'post', target_title: 'T1', is_read: true, created_at: new Date().toISOString() },
            { notification_type: 'unknown', actor_username: 'u3', target_type: 'comment', is_read: false, created_at: new Date().toISOString() }
        ];
        TestUtils.mockAPIResponse(API, 'getNotifications', { notifications: mockNotifications });

        const { element } = await NotificationsView.render();
        expect(element.innerHTML).toContain('<strong>u1</strong> liked your post: <em>T1</em>');
        expect(element.innerHTML).toContain('<strong>u2</strong> commented on your post: <em>T1</em>');
        expect(element.innerHTML).toContain('<strong>u3</strong> interacted with your comment');
        expect(element.querySelectorAll('.notification-item.unread')).toHaveLength(2);
    });

    it('handles empty notifications', async () => {
        TestUtils.mockAPIResponse(API, 'getNotifications', []);

        const { element } = await NotificationsView.render();
        expect(element.innerHTML).toContain('no notifications yet.');
    });

    it('marks all as read optimistic update', async () => {
        TestUtils.mockAPIResponse(API, 'getNotifications', [
            { notification_type: 'like', actor_username: 'u1', target_type: 'post', is_read: false }
        ]);

        const { element } = await NotificationsView.render();
        const markBtn = element.querySelector('#mark-all-read');

        markBtn.click();

        await vi.waitFor(() => {
            expect(API.markAllNotificationsRead).toHaveBeenCalled();
            expect(element.querySelectorAll('.notification-item.unread')).toHaveLength(0);
            expect(state.setUnreadNotificationCount).toHaveBeenCalledWith(0);
        });
    });

    it('handles fetch error', async () => {
        TestUtils.mockAPIError(API, 'getNotifications', 'Fetch failed');
        const { element } = await NotificationsView.render();
        expect(element.innerHTML).toContain('Failed to load notifications: Fetch failed');
    });
});
