export const state = {
    user: null,
    posts: [],
    onlineUsers: new Map(), // userId -> {id, username}
    activeChat: null, // userId of the user we are currently chatting with
    conversations: new Map(), // userId -> message[]
    notifications: [],
    unreadNotificationCount: 0,

    listeners: [],

    subscribe(callback) {
        this.listeners.push(callback);
    },

    notify() {
        this.listeners.forEach(cb => cb(this));
    },

    update(changes) {
        Object.assign(this, changes);
        this.notify();
    },

    setUser(user) {
        this.user = user;
        this.notify();
    },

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

    setActiveChat(userId) {
        this.activeChat = userId;
        // Clear notifications for this user
        this.notifications = this.notifications.filter(n => n.user_id !== userId);
        this.notify();
    },

    setUnreadNotificationCount(count) {
        this.unreadNotificationCount = count;
        this.notify();
    },

    incrementUnreadCount() {
        this.unreadNotificationCount++;
        this.notify();
    },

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
