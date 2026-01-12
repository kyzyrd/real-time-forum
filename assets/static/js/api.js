/**
 * @file api.js
 * @description Centralized API client for handling all HTTP requests to the backend server.
 * Provides methods for authentication, posts, comments, notifications, and administrative actions.
 */

//--------------------------------------------------------------------------------------|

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

    //--------------------------------------------------------------------------------------|

    /**
     * Authenticates a user with email and password.
     * @param {string} email - User's email address
     * @param {string} password - User's password
     * @returns {Promise<Object>} Response containing user session info
     */
    login(email, password) {
        return this.request('/login', {
            method: 'POST',
            body: JSON.stringify({ email, password }),
        });
    },

    /**
     * Registers a new user.
     * @param {Object} user - User registration data
     * @param {string} user.username - Desired username
     * @param {string} user.email - User's email
     * @param {string} user.password - User's password
     * @param {string} user.firstName - User's first name
     * @param {string} user.lastName - User's last name
     * @param {string} user.age - User's age as a string (YYYY-MM-DD)
     * @param {string} user.gender - User's gender
     * @returns {Promise<Object>} Response containing registered user info
     */
    register(user) {
        return this.request('/register', {
            method: 'POST',
            body: JSON.stringify(user),
        });
    },

    /**
     * Logs out the current user by invalidating the session.
     * @returns {Promise<Object>} Success message
     */
    logout() {
        return this.request('/logout', { method: 'POST' });
    },

    //--------------------------------------------------------------------------------------|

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

    /**
     * Retrieves a single post by ID details.
     * @param {number|string} id - The ID of the post to retrieve
     * @returns {Promise<{post: Object, comments: Array}>} Post details and comments
     */
    getPost(id) {
        return this.request(`/posts/${id}`);
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Fetches all available categories.
     * @returns {Promise<Array>} List of categories
     */
    getCategories() {
        return this.request('/categories');
    },

    /**
     * Creates a new category (Admin only).
     * @param {string} name - Name of the category
     * @returns {Promise<Object>} Created category
     */
    createCategory(name) {
        return this.request('/categories/create', {
            method: 'POST',
            params: { name }
        });
    },

    //--------------------------------------------------------------------------------------|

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

    //--------------------------------------------------------------------------------------|

    /**
     * Creates a new comment on a post.
     * @param {Object} comment - Comment data
     * @param {number|string} comment.post_id - ID of the post
     * @param {string} comment.body - Content of the comment
     * @returns {Promise<Object>} Created comment
     */
    createComment(comment) {
        return this.request('/comments/create', {
            method: 'POST',
            body: JSON.stringify(comment),
        });
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Retrieves notifications for the current user.
     * @returns {Promise<Array>} List of notifications
     */
    getNotifications() {
        return this.request('/notifications');
    },

    /**
     * Gets the count of unread notifications.
     * @returns {Promise<{count: number}>} Unread count
     */
    getUnreadCount() {
        return this.request('/notifications/unread-count');
    },

    /**
     * Marks a specific notification as read.
     * @param {number|string} id - Notification ID
     * @returns {Promise<Object>} Success status
     */
    markNotificationRead(id) {
        return this.request('/notifications/mark-read', {
            method: 'POST',
            params: { notification_id: id }
        });
    },

    /**
     * Marks all notifications as read.
     * @returns {Promise<Object>} Success status
     */
    markAllNotificationsRead() {
        return this.request('/notifications/mark-all-read', {
            method: 'POST'
        });
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Retrieves messages for a specific user conversation (Prototype).
     * @param {number|string} userId - ID of the other user in the conversation
     * @param {number} [limit=10] - Message limit
     * @param {number} [offset=0] - Message offset
     * @returns {Promise<Array>} List of messages
     */
    getMessages(userId, limit = 10, offset = 0) {
        return this.request('/api/messages', {
            params: { user_id: userId, limit, offset }
        });
    },

    //--------------------------------------------------------------------------------------|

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

    //--------------------------------------------------------------------------------------|

    /**
     * Retrieves admin dashboard statistics and pending items.
     * @returns {Promise<Object>} Admin dashboard data
     */
    async getAdminDashboard() {
        return this.request('/admin');
    },

    /**
     * Approves a pending post.
     * @param {number|string} postId - ID of the post to approve
     * @returns {Promise<Object>} Success status
     */
    async approvePost(postId) {
        return this.request('/admin/posts/approve', {
            method: 'POST',
            params: { post_id: postId }
        });
    },

    /**
     * Rejects (and removes) a pending post.
     * @param {number|string} postId - ID of the post to reject
     * @returns {Promise<Object>} Success status
     */
    async rejectPost(postId) {
        return this.request('/admin/posts/reject', {
            method: 'POST',
            params: { post_id: postId }
        });
    },

    /**
     * Approves a pending comment.
     * @param {number|string} commentId - ID of the comment to approve
     * @returns {Promise<Object>} Success status
     */
    async approveComment(commentId) {
        return this.request('/admin/comments/approve', {
            method: 'POST',
            params: { comment_id: commentId }
        });
    },

    /**
     * Rejects (and removes) a pending comment.
     * @param {number|string} commentId - ID of the comment to reject
     * @returns {Promise<Object>} Success status
     */
    async rejectComment(commentId) {
        return this.request('/admin/comments/reject', {
            method: 'POST',
            params: { comment_id: commentId }
        });
    },

    /**
     * Resolves a user report.
     * @param {number|string} reportId - ID of the report
     * @param {string} action - Action taken ('delete', 'keep', 'warn')
     * @param {string} targetType - Type of target ('post', 'comment')
     * @param {number|string} targetId - ID of the target content
     * @returns {Promise<Object>} Success status
     */
    async resolveReport(reportId, action, targetType, targetId) {
        return this.request('/admin/reports/resolve', {
            method: 'POST',
            params: { report_id: reportId, action, target_type: targetType, target_id: targetId }
        });
    },

    /**
     * Promotes a user to moderator status.
     * @param {number|string} userId - ID of the user to promote
     * @returns {Promise<Object>} Success status
     */
    async promoteUser(userId) {
        return this.request('/admin/users/promote', {
            method: 'POST',
            params: { user_id: userId }
        });
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Submits a request to become a moderator.
     * @returns {Promise<Object>} Success status
     */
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

    //--------------------------------------------------------------------------------------|

    /**
     * Fetches post data for editing.
     * @param {number|string} id - Post ID
     * @returns {Promise<{post: Object, categories: Array}>} Post data and available categories
     */
    async getPostEdit(id) {
        return this.request(`/posts/edit/${id}`);
    },

    /**
     * Updates an existing post.
     * @param {number|string} id - Post ID
     * @param {Object} data - Updated post data (title, body, category_ids)
     * @returns {Promise<Object>} Success status
     */
    async updatePost(id, data) {
        return this.request(`/posts/edit/${id}`, {
            method: 'POST',
            params: data
        });
    },

    /**
     * Deletes a post.
     * @param {number|string} id - Post ID
     * @returns {Promise<Object>} Success status
     */
    async deletePost(id) {
        return this.request('/posts/delete', {
            method: 'POST',
            params: { post_id: id }
        });
    },

    /**
     * Deletes a comment.
     * @param {number|string} id - Comment ID
     * @returns {Promise<Object>} Success status
     */
    async deleteComment(id) {
        return this.request('/comments/delete', {
            method: 'POST',
            params: { comment_id: id }
        });
    },

    //--------------------------------------------------------------------------------------|

    /**
     * Updates user profile information.
     * @param {Object} data - Profile data
     * @returns {Promise<Object>} Updated profile
     */
    async updateProfile(data) {
        return this.request('/api/profile', {
            method: 'PUT',
            body: JSON.stringify(data)
        });
    },

    /**
     * Gets a list of currently online users.
     * @returns {Promise<Array>} List of online users
     */
    getOnlineUsers() {
        return this.request('/api/online-users');
    },

    /**
     * Uploads an image for a chat message.
     * @param {File} file - The image file to upload
     * @returns {Promise<{url: string}>} The URL of the uploaded image
     */
    uploadChatImage(file) {
        const formData = new FormData();
        formData.append('image', file);
        return this.request('/api/chat/upload', {
            method: 'POST',
            body: formData
        });
    }
};
