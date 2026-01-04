export const API = {
    async request(url, options = {}) {
        const headers = {
            'Accept': 'application/json',
            ...options.headers,
        };

        if (!(options.body instanceof FormData)) {
            headers['Content-Type'] = 'application/json';
        }

        const response = await fetch(url, {
            ...options,
            headers: headers,
        });
        if (response.status === 401) {
            window.dispatchEvent(new CustomEvent('unauthorized'));
        }
        const data = await response.json();
        if (!response.ok) {
            throw new Error(data.error || 'Request failed');
        }
        return data;
    },

    getMe() {
        return this.request('/api/me');
    },

    login(email, password) {
        return this.request('/login', {
            method: 'POST',
            body: JSON.stringify({ email, password }),
        });
    },

    register(user) {
        return this.request('/register', {
            method: 'POST',
            body: JSON.stringify(user),
        });
    },

    logout() {
        return fetch('/logout', { method: 'POST' });
    },

    getPosts() {
        return this.request('/posts');
    },

    getPost(id) {
        return this.request(`/posts/${id}`);
    },

    getCategories() {
        return this.request('/categories');
    },

    createPost(formData) {
        // formData can be plain object or FormData instance
        const isFormData = formData instanceof FormData;
        return this.request('/posts/create', {
            method: 'POST',
            body: isFormData ? formData : JSON.stringify(formData),
        });
    },

    createComment(comment) {
        return this.request('/comments/create', {
            method: 'POST',
            body: JSON.stringify(comment),
        });
    },

    getNotifications() {
        return this.request('/notifications');
    },

    getUnreadCount() {
        return this.request('/notifications/unread-count');
    },

    markNotificationRead(id) {
        return this.request('/notifications/mark-read', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `notification_id=${id}`
        });
    },

    markAllNotificationsRead() {
        return this.request('/notifications/mark-all-read', {
            method: 'POST'
        });
    },

    getMessages(userId, limit = 10, offset = 0) {
        return this.request(`/api/messages?user_id=${userId}&limit=${limit}&offset=${offset}`);
    },

    vote(targetId, targetType, value) {
        return this.request('/likes', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `target_id=${targetId}&target_type=${targetType}&value=${value}`
        });
    },

    getOnlineUsers() {
        return this.request('/api/online-users');
    }
};
