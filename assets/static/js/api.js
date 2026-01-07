export const API = {
    async request(url, options = {}) {
        const { params, ...fetchOptions } = options;

        const isGetRequest = !fetchOptions.method || ['GET', 'HEAD'].includes(fetchOptions.method.toUpperCase());

        let finalUrl = url;
        if (params && isGetRequest) {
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
            'Cache-Control': 'no-store, no-cache, must-revalidate',
            'Pragma': 'no-cache',
            ...fetchOptions.headers,
        };

        if (params && !isGetRequest && !fetchOptions.body) {
            const bodyParams = new URLSearchParams();
            for (const [key, value] of Object.entries(params)) {
                if (Array.isArray(value)) {
                    value.forEach(v => bodyParams.append(key, v));
                } else if (value !== undefined && value !== null && value !== '') {
                    bodyParams.append(key, value);
                }
            }
            fetchOptions.body = bodyParams.toString();
            headers['Content-Type'] = 'application/x-www-form-urlencoded';
        }

        if (fetchOptions.body && !(fetchOptions.body instanceof FormData) && !headers['Content-Type']) {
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
        return this.request('/logout', { method: 'POST' });
    },

    getPosts(params = {}) {
        return this.request('/posts', { params });
    },

    getPost(id) {
        return this.request(`/posts/${id}`);
    },

    getCategories() {
        return this.request('/categories');
    },

    createCategory(name) {
        return this.request('/categories/create', {
            method: 'POST',
            params: { name }
        });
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
            params: { notification_id: id }
        });
    },

    markAllNotificationsRead() {
        return this.request('/notifications/mark-all-read', {
            method: 'POST'
        });
    },

    getMessages(userId, limit = 10, offset = 0) {
        return this.request('/api/messages', {
            params: { user_id: userId, limit, offset }
        });
    },

    vote(targetId, targetType, value) {
        return this.request('/likes', {
            method: 'POST',
            params: { target_id: targetId, target_type: targetType, value }
        });
    },

    async getAdminDashboard() {
        return this.request('/admin');
    },

    async approvePost(postId) {
        return this.request('/admin/posts/approve', {
            method: 'POST',
            params: { post_id: postId }
        });
    },

    async rejectPost(postId) {
        return this.request('/admin/posts/reject', {
            method: 'POST',
            params: { post_id: postId }
        });
    },

    async approveComment(commentId) {
        return this.request('/admin/comments/approve', {
            method: 'POST',
            params: { comment_id: commentId }
        });
    },

    async rejectComment(commentId) {
        return this.request('/admin/comments/reject', {
            method: 'POST',
            params: { comment_id: commentId }
        });
    },

    async resolveReport(reportId, action, targetType, targetId) {
        return this.request('/admin/reports/resolve', {
            method: 'POST',
            params: { report_id: reportId, action, target_type: targetType, target_id: targetId }
        });
    },

    async promoteUser(userId) {
        return this.request('/admin/users/promote', {
            method: 'POST',
            params: { user_id: userId }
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
            params: { target_id: targetId, target_type: targetType, reason, description }
        });
    },

    async getPostEdit(id) {
        return this.request(`/posts/edit/${id}`);
    },

    async updatePost(id, data) {
        return this.request(`/posts/edit/${id}`, {
            method: 'POST',
            params: data
        });
    },

    async deletePost(id) {
        return this.request('/posts/delete', {
            method: 'POST',
            params: { post_id: id }
        });
    },

    async deleteComment(id) {
        return this.request('/comments/delete', {
            method: 'POST',
            params: { comment_id: id }
        });
    },

    async updateProfile(data) {
        return this.request('/api/profile', {
            method: 'PUT',
            body: JSON.stringify(data)
        });
    },

    getOnlineUsers() {
        return this.request('/api/online-users');
    }
};
