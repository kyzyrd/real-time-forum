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
});
