import { API } from '../api.js';
import { escapeHTML, formatDate } from '../utils.js';

export const PostView = {
    async render(id) {
        const container = document.createElement('div');

        try {
            const { post, comments } = await API.getPost(id);
            container.innerHTML = `
                <div class="main-post-content post-detail-layout">
                    <div class="votelink-container detail-votelink">
                        <center>
                            <a href="#" class="vote-button upvote ${post.user_like.Int64 === 1 ? 'active' : ''}" data-id="${post.id}" data-type="post" data-value="1"></a>
                        </center>
                    </div>
                    <div class="post-detail-main">
                        <h2 class="post-detail-title">${escapeHTML(post.title)}</h2>

                        <div class="post-meta-row post-detail-meta">
                            <span class="score">${post.likes - post.dislikes} points</span> by <span class="author">${escapeHTML(post.username)}</span>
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

                        <form id="comment-form" class="hn-form comment-create-form">
                            <textarea name="body" id="body" required maxlength="1250" class="form-input comment-textarea" placeholder="add your comment..."></textarea>
                            <button type="submit" class="button primary-button">add comment</button>
                        </form>

                        <div class="comments-list">
                            ${this.renderComments(comments)}
                            ${(!comments || comments.length === 0) ? '<p class="none-text">No comments yet.</p>' : ''}
                        </div>
                    </div>
                </div>
            `;

            container.querySelector('#comment-form').onsubmit = async (e) => {
                e.preventDefault();
                const body = new FormData(e.target).get('body');
                try {
                    await API.createComment({ post_id: parseInt(id), body });
                    window.dispatchEvent(new Event('popstate'));
                } catch (err) {
                    alert(err.message);
                }
            };

            container.querySelectorAll('.vote-button').forEach(btn => {
                btn.onclick = async (e) => {
                    e.preventDefault();
                    const targetId = btn.dataset.id;
                    const targetType = btn.dataset.type;
                    let value = parseInt(btn.dataset.value);

                    if (btn.classList.contains('active')) {
                        value = 0;
                    }

                    try {
                        await API.vote(targetId, targetType, value);
                        window.dispatchEvent(new Event('popstate'));
                    } catch (err) {
                        alert(err.message);
                    }
                };
            });

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load post: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    },

    renderComments(comments) {
        if (!comments || comments.length === 0) return '';
        return comments.map(c => `
            <div class="comment-item" style="margin-left: ${c.depth * 40}px;">
                <div class="votelink-container comment-votelink">
                    <center>
                        <a href="#" class="vote-button upvote ${c.user_like.Int64 === 1 ? 'active' : ''}" data-id="${c.id}" data-type="comment" data-value="1"></a>
                    </center>
                </div>
                <div class="comment-main">
                    <div class="comment-meta-row">
                        <span class="author"><strong>${escapeHTML(c.username)}</strong></span>
                        <span class="score">${c.likes - c.dislikes} points</span>
                        <span class="age">${formatDate(c.created_at)}</span>
                    </div>
                    <div class="comment-body">${escapeHTML(c.body)}</div>
                </div>
            </div>
        `).join('');
    }
};
