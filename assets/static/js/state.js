/**
 * @file state.js
 * @description Centralized state management for the application.
 * Manages user session, posts, chat conversations, online users, and notifications.
 * Implements a publish-subscribe pattern for UI updates.
 */

//--------------------------------------------------------------------------------------|

export const state = {
    user: null,
    posts: [],
    onlineUsers: new Map(), // userId -> {id, username}
    activeChat: null, // userId of the user we are currently chatting with
    conversations: new Map(), // userId -> message[]
    notifications: [],
    unreadNotificationCount: 0,

    listeners: [],

    //--------------------------------------------------------------------------------------|

    /**
     * Subscribes a callback function to state changes.
     * @param {Function} callback - Function to execute when state changes
     */
    subscribe(callback) {
        this.listeners.push(callback);
    },

    /**
     * Notifies all subscribers of a state change.
     */
    notify() {
        this.listeners.forEach(cb => cb(this));
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Updates multiple state properties at once and notifies subscribers.
     * @param {Object} changes - Key-value pairs of state properties to update
     */
    update(changes) {
        Object.assign(this, changes);
        this.notify();
    },

    /**
     * Sets the current authenticated user.
     * @param {Object} user - User object
     */
    setUser(user) {
        this.user = user;
        this.notify();
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Updates the list of currently online users.
     * @param {Array} users - List of user objects
     */
    setOnlineUsers(users) {
        const newMap = new Map();
        users.forEach(user => newMap.set(user.id, user));

        // Simple check: if sizes differ, it changed
        if (newMap.size !== this.onlineUsers.size) {
            this.onlineUsers = newMap;
            this.notify();
            return;
        }

        // Check each user
        for (const [id, user] of newMap) {
            const existing = this.onlineUsers.get(id);
            if (!existing || existing.username !== user.username) {
                this.onlineUsers = newMap;
                this.notify();
                return;
            }
        }
    },

    /**
     * Updates the online status of a single user.
     * @param {number|string} userId - User ID
     * @param {boolean} online - True if coming online, false if going offline
     * @param {string} [username=null] - Username (optional if already known)
     */
    updateOnlineStatus(userId, online, username = null) {
        if (online) {
            // Use provided username or fetch it from existing data
            const existingUser = this.onlineUsers.get(userId);
            const finalUsername = username || existingUser?.username || `user ${userId}`;
            this.onlineUsers.set(userId, { id: userId, username: finalUsername });
        } else {
            this.onlineUsers.delete(userId);
        }
        this.notify();
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Appends a new message to the conversation history.
     * @param {Object} msg - The message object
     */
    addMessage(msg) {
        // Determine which userId this message belongs to (sent to or received from)
        const otherUserId = msg.sender_id === this.user?.id ? msg.receiver_id : msg.sender_id;

        if (!this.conversations.has(otherUserId)) {
            this.conversations.set(otherUserId, []);
        }

        const messages = this.conversations.get(otherUserId);
        // Avoid duplicates if we get both an echo and an echo from some other source if implemented
        if (!messages.find(m => m.id === msg.id)) {
            messages.push(msg);
            // Sort by creation time to be sure
            messages.sort((a, b) => new Date(a.created_at) - new Date(b.created_at));
        }

        if (this.activeChat !== otherUserId && msg.sender_id !== this.user?.id) {
            // Check if we already have a notification for this user
            if (!this.notifications.find(n => n.type === 'new_message' && n.user_id === otherUserId)) {
                this.notifications.push({
                    type: 'new_message',
                    user_id: otherUserId,
                    username: msg.username
                });
            }
        }

        this.notify();
    },

    /**
     * Sets the user ID of the currently active chat window.
     * @param {number|string} userId - ID of the user we are chatting with
     */
    setActiveChat(userId) {
        this.activeChat = userId;
        // Clear notifications for this user
        this.notifications = this.notifications.filter(n => n.user_id !== userId);
        this.notify();
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Updates the total count of unread notifications.
     * @param {number} count - New unread count
     */
    setUnreadNotificationCount(count) {
        this.unreadNotificationCount = count;
        this.notify();
    },

    /**
     * Increments the unread notification count by 1.
     */
    incrementUnreadCount() {
        this.unreadNotificationCount++;
        this.notify();
    },

    /**
     * Helper to get a username by ID from known data sources.
     * @param {number|string} userId - User ID
     * @returns {string} Username or placeholder
     */
    getUsername(userId) {
        // 1. Check online users
        if (this.onlineUsers.has(userId)) {
            return this.onlineUsers.get(userId).username;
        }

        // 2. Check conversations for a message from this user
        // We know for sure that if we chatted with them, we have their ID as sender or receiver
        // But we specifically need their username. The message object contains 'username' of the sender.
        const messages = this.conversations.get(userId);
        if (messages && messages.length > 0) {
            // Find a message sent by them
            const msg = messages.find(m => m.sender_id === userId);
            if (msg) return msg.username;

            // If we only SENT messages to them, we might not have their username in the message structure 
            // unless the backend sends receiver_username (which it might not).
            // But usually we have at least one message from them if it's a "conversation".
        }

        // 3. Fallback
        return `user ${userId}`;
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Resets the entire application state (e.g., on logout).
     */
    reset() {
        this.user = null;
        this.posts = [];
        this.onlineUsers = new Map();
        this.activeChat = null;
        this.conversations = new Map();
        this.notifications = [];
        this.unreadNotificationCount = 0;
        this.notify();
    }
};
