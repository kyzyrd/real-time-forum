import { describe, it, expect, vi, beforeEach } from 'vitest';
import { ChatView } from '../views/ChatView.js';
import { API } from '../api.js';
import { Socket } from '../socket.js';
import { state } from '../state.js';

import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');
vi.mock('../socket.js');
vi.mock('../state.js', () => ({
    state: {
        activeChat: null,
        user: { id: 1 },
        conversations: new Map(),
        getUsername: vi.fn().mockReturnValue('otheruser'),
        addMessage: vi.fn(),
        setActiveChat: vi.fn()
    }
}));

describe('ChatView.js', () => {
    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
        state.conversations.clear();
        state.activeChat = null;
    });

    it('returns empty if no active chat', async () => {
        const result = await ChatView.render();
        expect(result).toBe('');
    });

    it('renders messages and handles send', async () => {
        state.activeChat = 2;
        const mockMessages = [
            { id: 1, sender_id: 1, receiver_id: 2, body: 'hello', username: 'me', created_at: new Date().toISOString() },
            { id: 2, sender_id: 2, receiver_id: 1, body: 'hi', username: 'otheruser', created_at: new Date().toISOString() }
        ];
        state.conversations.set(2, mockMessages);

        const container = await ChatView.render();
        expect(container.innerHTML).toContain('hello');
        expect(container.innerHTML).toContain('hi');
        expect(container.innerHTML).toContain('chat with otheruser');

        TestUtils.submitForm(container, '#chat-form', { 'chat-input': 'test message' });

        expect(Socket.sendMessage).toHaveBeenCalledWith(2, 'test message', null);
        expect(container.querySelector('#chat-input').value).toBe('');
    });

    it('fetches history if conversations is empty', async () => {
        state.activeChat = 3;
        const mockHistory = [
            { id: 10, sender_id: 3, receiver_id: 1, body: 'old msg', username: 'u3', created_at: new Date().toISOString() }
        ];
        TestUtils.mockAPIResponse(API, 'getMessages', mockHistory);

        await ChatView.render();
        expect(API.getMessages).toHaveBeenCalledWith(3, 10, 0);
        expect(state.addMessage).toHaveBeenCalled();
    });

    it('handles close chat', async () => {
        state.activeChat = 2;
        state.conversations.set(2, []);
        const container = await ChatView.render();

        container.querySelector('#close-chat').click();
        expect(state.setActiveChat).toHaveBeenCalledWith(null);
    });

    it('updates existing container', () => {
        state.activeChat = 2;
        state.conversations.set(2, [{ id: 1, sender_id: 2, body: 'msg', username: 'u2' }]);

        const container = document.createElement('div');
        container.innerHTML = '<div id="messages-list"></div><div class="chat-header"><h3></h3></div>';

        ChatView.update(container);
        expect(container.querySelector('#messages-list').innerHTML).toContain('msg');
    });
});
