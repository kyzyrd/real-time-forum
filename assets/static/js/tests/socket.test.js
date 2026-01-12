import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { Socket } from '../socket.js';
import { state } from '../state.js';
import { API } from '../api.js';
import { Toast } from '../components/Toast.js';

vi.mock('../state.js');
vi.mock('../api.js');
vi.mock('../components/Toast.js');

describe('socket.js', () => {
    let mockWebSocket;

    beforeEach(() => {
        mockWebSocket = {
            send: vi.fn(),
            close: vi.fn(),
            readyState: 1, // OPEN
        };
        const WebSocketMock = vi.fn(() => mockWebSocket);
        WebSocketMock.OPEN = 1;
        vi.stubGlobal('WebSocket', WebSocketMock);
        vi.stubGlobal('location', { protocol: 'http:', host: 'localhost' });
        vi.stubGlobal('console', { log: vi.fn(), error: vi.fn() });

        // Mock API.getOnlineUsers
        API.getOnlineUsers.mockResolvedValue([]);

        // Reset Socket state
        Socket.conn = null;
        if (Socket.onlineUsersInterval) {
            clearInterval(Socket.onlineUsersInterval);
            Socket.onlineUsersInterval = null;
        }
    });

    afterEach(() => {
        vi.unstubAllGlobals();
    });

    it('connects to WebSocket and fetches initial online users', async () => {
        Socket.connect();

        expect(WebSocket).toHaveBeenCalledWith('ws://localhost/ws');
        expect(Socket.conn).toBe(mockWebSocket);

        // Simulate onopen
        await mockWebSocket.onopen();
        expect(API.getOnlineUsers).toHaveBeenCalled();
        expect(state.setOnlineUsers).toHaveBeenCalled();
    });

    it('handles incoming messages', () => {
        Socket.connect();
        const eventData = { type: 'status_update', data: { user_id: 1, online: true, username: 'test' } };

        mockWebSocket.onmessage({ data: JSON.stringify(eventData) });

        expect(state.updateOnlineStatus).toHaveBeenCalledWith(1, true, 'test');
    });

    it('handles private messages and shows toast', () => {
        Socket.connect();
        state.activeChat = 5;
        state.user = { id: 1 };

        const eventData = {
            type: 'private_message',
            data: { sender_id: 2, username: 'other', body: 'hi' }
        };

        mockWebSocket.onmessage({ data: JSON.stringify(eventData) });

        expect(state.addMessage).toHaveBeenCalledWith(eventData.data);
        expect(Toast.show).toHaveBeenCalledWith('New message from other', 'info');
    });

    it('handles notification events', () => {
        Socket.connect();
        const eventData = {
            type: 'notification',
            data: { actor_username: 'user1', type: 'comment', target_type: 'post' }
        };

        mockWebSocket.onmessage({ data: JSON.stringify(eventData) });

        expect(state.incrementUnreadCount).toHaveBeenCalled();
        expect(Toast.show).toHaveBeenCalledWith('user1 commented on your post', 'success');
    });

    it('sends messages', () => {
        Socket.connect();
        Socket.sendMessage(2, 'Hello');

        expect(mockWebSocket.send).toHaveBeenCalledWith(JSON.stringify({
            type: 'private_message',
            data: { receiver_id: 2, body: 'Hello', image_url: null }
        }));
    });

    it('reconnects when closed if user is logged in', () => {
        vi.useFakeTimers();
        state.user = { id: 1 };
        Socket.connect();

        mockWebSocket.onclose();

        expect(Socket.conn).toBeNull();

        vi.advanceTimersByTime(5000);
        expect(WebSocket).toHaveBeenCalledTimes(2);
        vi.useRealTimers();
    });

    it('handles multiple events in one message', () => {
        Socket.connect();
        const event1 = { type: 'status_update', data: { user_id: 1, online: true, username: 'u1' } };
        const event2 = { type: 'status_update', data: { user_id: 2, online: true, username: 'u2' } };

        mockWebSocket.onmessage({ data: JSON.stringify(event1) + '\n' + JSON.stringify(event2) });

        expect(state.updateOnlineStatus).toHaveBeenCalledWith(1, true, 'u1');
        expect(state.updateOnlineStatus).toHaveBeenCalledWith(2, true, 'u2');
    });

    it('handles invalid JSON gracefully', () => {
        Socket.connect();
        const spy = vi.spyOn(console, 'error');

        mockWebSocket.onmessage({ data: 'invalid-json' });

        expect(spy).toHaveBeenCalledWith(expect.stringContaining('Error parsing WS message:'), expect.any(Error), 'invalid-json');
    });

    it('handles typing and stop_typing events', () => {
        Socket.connect();
        const dispatchSpy = vi.spyOn(window, 'dispatchEvent');

        const typingData = { type: 'typing', data: { sender_id: 5, sender_name: 'typer' } };
        mockWebSocket.onmessage({ data: JSON.stringify(typingData) });

        expect(dispatchSpy).toHaveBeenCalledWith(expect.objectContaining({
            type: 'user-typing',
            detail: { userId: 5, username: 'typer' }
        }));

        const stopTypingData = { type: 'stop_typing', data: { sender_id: 5 } };
        mockWebSocket.onmessage({ data: JSON.stringify(stopTypingData) });

        expect(dispatchSpy).toHaveBeenCalledWith(expect.objectContaining({
            type: 'user-stop-typing',
            detail: { userId: 5 }
        }));
    });

    it('sends typing and stop_typing indicators', () => {
        state.user = { id: 1, username: 'me' };
        Socket.connect();

        Socket.sendTypingIndicator(10);
        expect(mockWebSocket.send).toHaveBeenCalledWith(JSON.stringify({
            type: 'typing',
            data: { receiver_id: 10, sender_name: 'me' }
        }));

        Socket.sendStopTyping(10);
        expect(mockWebSocket.send).toHaveBeenCalledWith(JSON.stringify({
            type: 'stop_typing',
            data: { receiver_id: 10, sender_name: 'me' }
        }));
    });

    it('disconnects and clears interval', () => {
        Socket.connect();
        Socket.onlineUsersInterval = 123;

        Socket.disconnect();

        expect(mockWebSocket.close).toHaveBeenCalled();
        expect(Socket.conn).toBeNull();
        expect(Socket.onlineUsersInterval).toBeNull();
    });

    it('fetches online users periodically', () => {
        vi.useFakeTimers();
        Socket.connect();
        mockWebSocket.onopen();

        vi.advanceTimersByTime(30000);
        expect(API.getOnlineUsers).toHaveBeenCalledTimes(2);

        vi.useRealTimers();
    });
});
