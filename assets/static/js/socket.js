/**
 * @file socket.js
 * @description Manages WebSocket connections for real-time features.
 * Handles online status updates, private messaging, live notifications, and typing indicators.
 */

//--------------------------------------------------------------------------------------|

import { state } from './state.js';
import { API } from './api.js';
import { Toast } from './components/Toast.js';

export const Socket = {
    conn: null,
    onlineUsersInterval: null,

    //--------------------------------------------------------------------------------------|

    /**
     * Establishes a WebSocket connection and sets up event listeners.
     * periodicially refreshes the online users list.
     */
    connect() {
        if (this.conn || !state.user) return;

        const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        this.conn = new WebSocket(`${proto}//${window.location.host}/ws`);

        this.conn.onopen = async () => {
            // Fetch initial online users list with usernames
            try {
                const onlineUsers = await API.getOnlineUsers();
                state.setOnlineUsers(onlineUsers);
            } catch (err) {
                console.error('Failed to fetch online users:', err);
            }

            // Refresh online users every 30 seconds to keep usernames updated
            this.onlineUsersInterval = setInterval(async () => {
                try {
                    const onlineUsers = await API.getOnlineUsers();
                    state.setOnlineUsers(onlineUsers);
                } catch (err) {
                    // Suppress 401s if user logged out
                    if (err.status !== 401) {
                        console.error('Failed to refresh online users:', err);
                    }
                }
            }, 30000);
        };

        this.conn.onmessage = (e) => {
            const lines = e.data.split('\n');
            lines.forEach(line => {
                if (!line) return;
                try {
                    const event = JSON.parse(line);
                    this.handleEvent(event);
                } catch (err) {
                    console.error('Error parsing WS message:', err, line);
                }
            });
        };

        this.conn.onclose = () => {
            this.conn = null;
            if (this.onlineUsersInterval) {
                clearInterval(this.onlineUsersInterval);
                this.onlineUsersInterval = null;
            }
            if (state.user) {
                setTimeout(() => this.connect(), 5000);
            }
        };
    },

    /**
     * Closes the WebSocket connection and clears intervals.
     */
    disconnect() {
        if (this.conn) {
            this.conn.close();
            this.conn = null;
        }
        if (this.onlineUsersInterval) {
            clearInterval(this.onlineUsersInterval);
            this.onlineUsersInterval = null;
        }
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Dispatches incoming WebSocket events to appropriate state handlers.
     * @param {Object} event - The parsed WebSocket event object
     */
    handleEvent(event) {
        switch (event.type) {
            case 'status_update':
                const { user_id, online, username } = event.data;
                state.updateOnlineStatus(user_id, online, username);
                break;
            case 'private_message':
                state.addMessage(event.data);
                if (state.activeChat !== event.data.sender_id && event.data.sender_id !== state.user?.id) {
                    Toast.show(`New message from ${event.data.username}`, 'info');
                }
                break;
            case 'notification':
                state.incrementUnreadCount();
                Toast.show(`${event.data.actor_username} ${event.data.type === 'comment' ? 'commented on' : 'liked'} your ${event.data.target_type}`, 'success');
                break;
            case 'typing':
                window.dispatchEvent(new CustomEvent('user-typing', {
                    detail: {
                        userId: event.data.sender_id,
                        username: event.data.sender_name
                    }
                }));
                break;
            case 'stop_typing':
                window.dispatchEvent(new CustomEvent('user-stop-typing', {
                    detail: { userId: event.data.sender_id }
                }));
                break;
        }
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Sends a private message to another user.
     * @param {number|string} receiverId - The ID of the recipient
     * @param {string} body - Message content
     * @param {string|null} [imageURL=null] - Optional image URL
     */
    sendMessage(receiverId, body, imageURL = null) {
        if (!this.conn || this.conn.readyState !== WebSocket.OPEN) {
            console.error('WebSocket is not open');
            return;
        }
        this.conn.send(JSON.stringify({
            type: 'private_message',
            data: {
                receiver_id: receiverId,
                body: body,
                image_url: imageURL
            }
        }));
    },

    /**
     * Sends a "typing" indicator to the specified user.
     * @param {number|string} receiverId - ID of the user seeing the typing indicator
     */
    sendTypingIndicator(receiverId) {
        if (!this.conn || this.conn.readyState !== WebSocket.OPEN) return;

        this.conn.send(JSON.stringify({
            type: 'typing',
            data: {
                receiver_id: receiverId,
                sender_name: state.user.username
            }
        }));
    },

    /**
     * Sends a "stop typing" signal.
     * @param {number|string} receiverId - ID of the user
     */
    sendStopTyping(receiverId) {
        if (!this.conn || this.conn.readyState !== WebSocket.OPEN) return;

        this.conn.send(JSON.stringify({
            type: 'stop_typing',
            data: {
                receiver_id: receiverId,
                sender_name: state.user.username
            }
        }));
    }
};
