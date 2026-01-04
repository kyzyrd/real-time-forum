export const API = {
    async request(url, options = {}) {
        const { params, ...fetchOptions } = options;

        let finalUrl = url;
        if (params) {
            const query = new URLSearchParams();
            for (const [key, value] of Object.entries(params)) {
                if (Array.isArray(value)) {
                    value.forEach(v => query.append(key, v));
                } else if (value !== undefined && value !== null && value !== '') {
                    query.append(key, value);
                }
            }
            const queryString = query.toString();
            if (queryString) {
                finalUrl += (url.includes('?') ? '&' : '?') + queryString;
            }
        }

        const headers = {
            'Accept': 'application/json',
            ...fetchOptions.headers,
        };

        if (fetchOptions.body && !(fetchOptions.body instanceof FormData)) {
            headers['Content-Type'] = 'application/json';
        }

        const response = await fetch(finalUrl, {
            ...fetchOptions,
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

    async getPosts(params = {}) {
        const query = new URLSearchParams();
        for (const [key, value] of Object.entries(params)) {
            if (Array.isArray(value)) {
                value.forEach(v => query.append(key, v));
            } else if (value !== undefined && value !== null && value !== '') {
                query.append(key, value);
            }
        }
        const queryString = query.toString();
        return this.request(`/posts${queryString ? `?${queryString}` : ''}`);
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

    async getAdminDashboard() {
        return this.request('/admin');
    },

    async approvePost(postId) {
        return this.request('/admin/posts/approve', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `post_id=${postId}`
        });
    },

    async rejectPost(postId) {
        return this.request('/admin/posts/reject', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `post_id=${postId}`
        });
    },

    async approveComment(commentId) {
        return this.request('/admin/comments/approve', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `comment_id=${commentId}`
        });
    },

    async rejectComment(commentId) {
        return this.request('/admin/comments/reject', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `comment_id=${commentId}`
        });
    },

    async resolveReport(reportId, action, targetType, targetId) {
        return this.request('/admin/reports/resolve', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `report_id=${reportId}&action=${action}&target_type=${targetType}&target_id=${targetId}`
        });
    },

    async promoteUser(userId) {
        return this.request('/admin/users/promote', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `user_id=${userId}`
        });
    },

    async requestModerator() {
        return this.request('/moderator/request', {
            method: 'POST'
        });
    },

    async reportContent(targetId, targetType, reason, description) {
        return this.request('/report', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `target_id=${targetId}&target_type=${targetType}&reason=${reason}&description=${description}`
        });
    },

    async getPostEdit(id) {
        return this.request(`/posts/edit/${id}`);
    },

    async updatePost(id, data) {
        const params = new URLSearchParams();
        params.append('title', data.title);
        params.append('body', data.body);
        if (data.category_ids) {
            data.category_ids.forEach(cid => params.append('category_ids', cid));
        }
        return this.request(`/posts/edit/${id}`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: params.toString()
        });
    },

    async deletePost(id) {
        return this.request('/posts/delete', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `post_id=${id}`
        });
    },

    async deleteComment(id) {
        return this.request('/comments/delete', {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: `comment_id=${id}`
        });
    },

    getOnlineUsers() {
        return this.request('/api/online-users');
    }
};
