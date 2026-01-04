import { API } from '../api.js';
import { escapeHTML, formatDate } from '../utils.js';

export const PostView = {
    async render(id) {
        const container = document.createElement('div');

        try {
            const { post, comments } = await API.getPost(id);
            container.innerHTML = `
                <div class="main-post-content">
                    <h2 class="post-detail-title">${escapeHTML(post.title)}</h2>

                    <div class="post-meta-row post-detail-meta">
                        <span class="score">${post.likes} points</span> by <span class="author">${escapeHTML(post.username)}</span>
                        <span class="age">${formatDate(post.created_at)}</span>

                        <span class="separator">|</span>
                        <span class="categories-list">categories:
                            ${post.categories && post.categories.length > 0 ?
                    post.categories.map(c => `<a href="/?category=${c.id}" class="category-link" data-link>${escapeHTML(c.name)}</a>`).join(', ') :
                    'None'}
                        </span>
                    </div>

                    <div class="post-body">${escapeHTML(post.body)}</div>

                    ${post.image_url.Valid ? `
                    <div class="post-image">
                        <img src="${post.image_url.String}" alt="Post image">
                    </div>` : ''}

                    <h3>comments</h3>
                    <form id="comment-form" class="hn-form comment-create-form">
                        <textarea name="body" id="body" required maxlength="1250" class="form-input comment-textarea"></textarea>
                        <button type="submit" class="button primary-button">add comment</button>
                    </form>

                    <div class="comments-list">
                        ${this.renderComments(comments)}
                        ${(!comments || comments.length === 0) ? '<p>No comments yet.</p>' : ''}
                    </div>
                </div>
            `;

            container.querySelector('#comment-form').onsubmit = async (e) => {
                e.preventDefault();
                const body = new FormData(e.target).get('body');
                try {
                    await API.createComment({ post_id: parseInt(id), body });
                    // Refresh current view by triggering a route handle
                    window.dispatchEvent(new Event('popstate'));
                } catch (err) {
                    alert(err.message);
                }
            };

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load post: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    },

    renderComments(comments) {
        if (!comments || comments.length === 0) return '';
        return comments.map(c => `
            <div class="comment-item" style="margin-left: ${c.depth * 40}px; margin-top: 10px;">
                <div class="comment-meta-row">
                    <span class="author"><strong>${escapeHTML(c.username)}</strong></span>
                    <span class="age">${formatDate(c.created_at)}</span>
                </div>
                <div class="comment-body">${escapeHTML(c.body)}</div>
            </div>
        `).join('');
    }
};
