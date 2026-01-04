export const API = {
    async request(url, options = {}) {
        const response = await fetch(url, {
            ...options,
            headers: {
                'Accept': 'application/json',
                'Content-Type': 'application/json',
                ...options.headers,
            },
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

    createPost(post) {
        return this.request('/posts/create', {
            method: 'POST',
            body: JSON.stringify(post),
        });
    },

    createComment(comment) {
        return this.request('/comments/create', {
            method: 'POST',
            body: JSON.stringify(comment),
        });
    },

    getMessages(userId, limit = 10, offset = 0) {
        return this.request(`/api/messages?user_id=${userId}&limit=${limit}&offset=${offset}`);
    },

    getOnlineUsers() {
        return this.request('/api/online-users');
    }
};
