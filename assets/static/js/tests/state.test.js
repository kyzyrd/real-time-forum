import { describe, it, expect, vi, beforeEach } from 'vitest';
import { state } from '../state.js';

describe('state.js', () => {
    beforeEach(() => {
        state.reset();
    });
    it('should initialize with default values', () => {
        expect(state.user).toBeNull();
        expect(state.posts).toEqual([]);
        expect(state.onlineUsers).toBeInstanceOf(Map);
    });

    it('should notify subscribers on user change', () => {
        const callback = vi.fn();
        state.subscribe(callback);

        state.setUser({ id: 1, username: 'testuser' });

        expect(state.user.username).toBe('testuser');
        expect(callback).toHaveBeenCalledWith(state);
    });

    it('should add messages to conversations', () => {
        state.setUser({ id: 1 });
        const msg = {
            id: 101,
            sender_id: 2,
            receiver_id: 1,
            body: 'Hello',
            username: 'otheruser',
            created_at: new Date().toISOString()
        };

        state.addMessage(msg);

        expect(state.conversations.has(2)).toBe(true);
        expect(state.conversations.get(2)).toHaveLength(1);
        expect(state.conversations.get(2)[0].body).toBe('Hello');
    });

    it('should add notification if message is from non-active chat', () => {
        state.setUser({ id: 1 });
        state.setActiveChat(3);

        const msg = {
            id: 102,
            sender_id: 2,
            receiver_id: 1,
            body: 'Notification test',
            username: 'otheruser',
            created_at: new Date().toISOString()
        };

        state.addMessage(msg);

        expect(state.notifications).toHaveLength(1);
        expect(state.notifications[0].user_id).toBe(2);
    });

    it('should clear notifications when setting active chat', () => {
        state.notifications = [{ user_id: 2 }];
        state.setActiveChat(2);
        expect(state.notifications).toHaveLength(0);
    });

    it('should perform batch updates and notify', () => {
        const callback = vi.fn();
        state.subscribe(callback);

        state.update({
            unreadNotificationCount: 5,
            activeChat: 10
        });

        expect(state.unreadNotificationCount).toBe(5);
        expect(state.activeChat).toBe(10);
        expect(callback).toHaveBeenCalledTimes(1);
    });

    it('should set online users from array and handle individual changes', () => {
        const users1 = [{ id: 1, username: 'user1' }];
        state.setOnlineUsers(users1);
        expect(state.onlineUsers.size).toBe(1);

        // Same size but different user
        const users2 = [{ id: 2, username: 'user2' }];
        state.setOnlineUsers(users2);
        expect(state.onlineUsers.get(2).username).toBe('user2');

        // Same users - should not notify twice (though we don't track notify count here easily without spy)
        state.setOnlineUsers(users2);
        expect(state.onlineUsers.size).toBe(1);
    });

    it('should update online status for individual users', () => {
        state.updateOnlineStatus(1, true, 'newuser');
        expect(state.onlineUsers.get(1).username).toBe('newuser');

        state.updateOnlineStatus(1, false);
        expect(state.onlineUsers.has(1)).toBe(false);

        // Fallback username
        state.updateOnlineStatus(2, true);
        expect(state.onlineUsers.get(2).username).toBe('user 2');
    });

    it('should get username with fallbacks', () => {
        // 1. Online users
        state.updateOnlineStatus(1, true, 'online_name');
        expect(state.getUsername(1)).toBe('online_name');

        // 2. Converstation backup
        state.setUser({ id: 99 });
        state.addMessage({
            id: 1,
            sender_id: 2,
            receiver_id: 99,
            username: 'chat_name',
            body: 'hi'
        });
        expect(state.getUsername(2)).toBe('chat_name');

        // 3. Fallback
        expect(state.getUsername(3)).toBe('user 3');
    });

    it('should set unread count directly', () => {
        state.setUnreadNotificationCount(10);
        expect(state.unreadNotificationCount).toBe(10);
    });

    it('should increment unread count', () => {
        state.unreadNotificationCount = 0;
        state.incrementUnreadCount();
        expect(state.unreadNotificationCount).toBe(1);
    });

    it('should reset state', () => {
        state.user = { id: 1 };
        state.reset();
        expect(state.user).toBeNull();
        expect(state.posts).toEqual([]);
    });
});
