import { describe, it, expect, vi, beforeEach } from 'vitest';
import { ChatSidebar } from '../views/ChatSidebar.js';
import { state } from '../state.js';

import { TestUtils } from './TestUtils.js';

vi.mock('../state.js', () => ({
    state: {
        user: null,
        onlineUsers: new Map(),
        conversations: new Map(),
        notifications: [],
        activeChat: null,
        getUsername: vi.fn().mockReturnValue('offlineuser'),
        setActiveChat: vi.fn()
    }
}));

describe('ChatSidebar.js', () => {
    beforeEach(() => {
        document.body.innerHTML = '<div id="chat-sidebar"></div>';
        vi.clearAllMocks();
        state.user = null;
        state.onlineUsers.clear();
        state.conversations.clear();
        state.notifications = [];
        state.activeChat = null;
    });

    it('hides when no user is logged in', () => {
        const sidebar = document.getElementById('chat-sidebar');
        ChatSidebar.render();
        expect(sidebar.classList.contains('hidden')).toBe(true);
    });

    it('renders online users and recent chats', () => {
        TestUtils.mockAuthState(state, { id: 1 });
        state.onlineUsers.set(2, { id: 2, username: 'online_u2' });
        state.conversations.set(3, []); // Offline conversation

        const sidebar = document.getElementById('chat-sidebar');
        ChatSidebar.render();

        expect(sidebar.innerHTML).toContain('online_u2');
        expect(sidebar.innerHTML).toContain('offlineuser');
        expect(sidebar.classList.contains('hidden')).toBe(false);
    });

    it('shows unread badges', () => {
        TestUtils.mockAuthState(state, { id: 1 });
        state.onlineUsers.set(2, { id: 2, username: 'u2' });
        state.notifications = [{ type: 'new_message', user_id: 2 }];

        ChatSidebar.render();
        expect(document.getElementById('chat-sidebar').innerHTML).toContain('(1)');
    });

    it('sets active chat on click', () => {
        TestUtils.mockAuthState(state, { id: 1 });
        state.onlineUsers.set(2, { id: 2, username: 'u2' });

        ChatSidebar.render();
        const userItem = document.querySelector('.user-item');
        userItem.click();

        expect(state.setActiveChat).toHaveBeenCalledWith(2);
    });
});
