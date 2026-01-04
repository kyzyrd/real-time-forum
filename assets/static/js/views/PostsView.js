import { API } from '../api.js';
import { escapeHTML, formatDate } from '../utils.js';

export const PostsView = {
    async render() {
        const container = document.createElement('div');

        try {
            const data = await API.getPosts();
            container.innerHTML = `
                <div class="top-row">
                    <h2>posts</h2>
                    <form method="GET" action="/" class="filter-form" id="filter-form">
                        <label for="category" class="form-label">category:</label>
                        <select name="category" id="category" class="form-select">
                            <option value="">All Categories</option>
                            ${data.categories.map(c => `<option value="${c.id}">${escapeHTML(c.name)}</option>`).join('')}
                        </select>
                        <button type="submit" class="button primary-button">filter</button>
                    </form>
                </div>

                <div class="post-list-container">
                    ${data.posts.map((post, index) => `
                        <div class="post-item">
                            <div class="post-rank">${index + 1}.</div>
                            <div class="votelink-blank"></div>
                            <div class="post-content">
                                <div class="title-row">
                                    ${post.image_url.Valid ? `<img src="${post.image_url.String}" alt="thumbnail" class="post-thumbnail">` : ''}
                                    <a href="/posts/${post.id}" class="post-title-link" data-link>${escapeHTML(post.title)}</a>
                                    <span class="sitebit">
                                        (${post.categories && post.categories.length > 0 ? post.categories.map(c => escapeHTML(c.name)).join('; ') : 'forum.local'})
                                    </span>
                                </div>
                                <div class="post-meta-row">
                                    <span class="score">${post.likes} points</span> by <span class="author">${escapeHTML(post.username)}</span>
                                    <span class="age"><a href="/posts/${post.id}" data-link>${formatDate(post.created_at)}</a></span>
                                    <span class="separator">|</span>
                                    <a href="/posts/${post.id}" class="comments-link" data-link>discuss</a>
                                </div>
                            </div>
                        </div>
                    `).join('')}
                    ${data.posts.length === 0 ? '<p>no posts found.</p>' : ''}
                </div>
            `;

            const form = container.querySelector('#filter-form');
            if (form) {
                form.onsubmit = (e) => {
                    e.preventDefault();
                    const category = form.category.value;
                    const url = category ? `/?category=${category}` : '/';
                    // We need access to router here, or use window.location/history.
                    // The easiest way in this simple setup is to dispatch a custom event or just pushState.
                    // But app.js manages the router. Let's use history.pushState + dispatch popstate.
                    history.pushState(null, null, url);
                    window.dispatchEvent(new Event('popstate'));
                };
            }
        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load posts: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    }
};
