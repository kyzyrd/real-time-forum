export const state = {
    user: null,
    posts: [],
    onlineUsers: new Set(),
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

    setUser(user) {
        this.user = user;
        this.notify();
    },

    setOnlineUsers(users) {
        this.onlineUsers = new Set(users);
        this.notify();
    },

    updateOnlineStatus(userId, online) {
        if (online) {
            this.onlineUsers.add(userId);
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
            // Add to notifications if it's not the active chat
            this.notifications.push({
                type: 'new_message',
                user_id: otherUserId,
                username: msg.username
            });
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

    reset() {
        this.user = null;
        this.posts = [];
        this.onlineUsers = new Set();
        this.activeChat = null;
        this.conversations = new Map();
        this.notifications = [];
        this.unreadNotificationCount = 0;
        this.listeners = [];
    }
};
