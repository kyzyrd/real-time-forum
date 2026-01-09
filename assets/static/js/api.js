export const API = {
    /**
     * Makes an HTTP request to the API.
     * @param {string} url - The URL to request
     * @param {Object} [options={}] - Request options
     * @param {Object} [options.params] - Query parameters or body parameters
     * @param {string} [options.method='GET'] - HTTP method
     * @param {Object} [options.headers={}] - Additional headers
     * @param {string|FormData} [options.body] - Request body
     * @returns {Promise<Object>} The JSON response
     * @throws {Error} If the request fails
     */
    async request(url, options = {}) {
        const { params, method = 'GET', headers = {}, body } = options;
        const isGet = ['GET', 'HEAD'].includes(method.toUpperCase());

        let finalUrl = url;
        let finalBody = body;
        const finalHeaders = {
            'Accept': 'application/json',
            'Cache-Control': 'no-store, no-cache, must-revalidate',
            'Pragma': 'no-cache',
            ...headers,
        };

        if (params) {
            const searchParams = new URLSearchParams();
            Object.entries(params).forEach(([key, value]) => {
                const values = Array.isArray(value) ? value : [value];
                values.forEach(v => {
                    if (v !== undefined && v !== null && v !== '') {
                        searchParams.append(key, v);
                    }
                });
            });

            if (isGet) {
                const query = searchParams.toString();
                if (query) {
                    finalUrl += (url.includes('?') ? '&' : '?') + query;
                }
            } else if (!finalBody) {
                finalBody = searchParams.toString();
                finalHeaders['Content-Type'] = 'application/x-www-form-urlencoded';
            }
        }

        if (finalBody && !(finalBody instanceof FormData) && !finalHeaders['Content-Type']) {
            finalHeaders['Content-Type'] = 'application/json';
        }

        const response = await fetch(finalUrl, {
            ...options,
            method,
            headers: finalHeaders,
            body: finalBody,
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

    /**
     * Get the current authenticated user.
     * @returns {Promise<{id: number, username: string, email: string, role: string}>}
     */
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

    /**
     * Fetches posts with optional filters.
     * @param {Object} [params={}] - Query parameters
     * @param {string} [params.filter] - Filter type (all, created, liked)
     * @param {number|number[]} [params.category] - Category ID(s) to filter by
     * @param {number} [params.limit] - Maximum number of posts to return
     * @param {number} [params.offset] - Offset for pagination
     * @returns {Promise<{posts: Array, categories: Array}>}
     */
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

    /**
     * Creates a new post.
     * @param {Object|FormData} formData - Post data (can be plain object or FormData for file uploads)
     * @param {string} formData.title - Post title
     * @param {string} formData.body - Post content
     * @param {number[]} formData.category_ids - Category IDs
     * @param {File} [formData.image] - Optional image file (when using FormData)
     * @returns {Promise<{post: Object}>}
     */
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

    /**
     * Vote on a post or comment.
     * @param {number|string} targetId - ID of the post or comment
     * @param {string} targetType - Type of target ('post' or 'comment')
     * @param {number} value - Vote value (1 for upvote, -1 for downvote, 0 to remove vote)
     * @returns {Promise<Object>}
     */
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

    /**
     * Report inappropriate content.
     * @param {number|string} targetId - ID of the content to report
     * @param {string} targetType - Type of content ('post' or 'comment')
     * @param {string} reason - Reason for reporting (irrelevant, obscene, illegal, insulting)
     * @param {string} [description=''] - Additional details
     * @returns {Promise<Object>}
     */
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
