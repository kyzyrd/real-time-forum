import { API } from '../api.js';
import { state } from '../state.js';
import { escapeHTML, formatDate } from '../utils.js';
import { Toast } from '../components/Toast.js';
import { BaseView } from './BaseView.js';

export class PostView extends BaseView {
    async render(id) {
        this.setTitle('View Post');
        const container = document.createElement('div');
        container.className = 'content-container';

        try {
            const data = await API.getPost(id);
            const { post, comments } = data;

            container.innerHTML = `
                <div class="post-detail-card">
                    <header class="post-header">
                        ${BaseView.renderVoteButtons(post.id, 'post', post.user_like)}
                        <div class="header-main">
                            <h1>${escapeHTML(post.title)}</h1>
                            <div class="meta-row">
                                <span>by <strong>${escapeHTML(post.username)}</strong></span>
                                <span>|</span>
                                <span>${formatDate(post.created_at)}</span>
                                <span class="score-badge">${post.likes - post.dislikes} points</span>
                            </div>
                        </div>
                    </header>

                    <div class="post-body">
                        ${post.image_url ? `
                            <div class="post-image-container">
                                <img src="${post.image_url}" alt="Post image" class="post-detail-image">
                            </div>
                        ` : ''}
                        <div class="post-text">${escapeHTML(post.body)}</div>
                    </div>

                    <footer class="post-footer">
                        <div class="action-row">
                            ${(state.user && (state.user.id === post.user_id || state.user.role === 'admin' || state.user.role === 'moderator')) ? `
                                <a href="/posts/edit/${post.id}" class="nav-link" data-link>edit</a>
                                <span class="separator">|</span>
                                <a href="#" class="nav-link delete-post" data-id="${post.id}">delete</a>
                                <span class="separator">|</span>
                            ` : ''}
                            <a href="#" class="nav-link report-content" data-id="${post.id}" data-type="post">report</a>
                        </div>
                    </footer>

                    <div class="comments-section">
                        <h3>Comments</h3>
                        <form id="comment-form" class="hn-form comment-create-form">
                            <textarea name="body" required maxlength="1250" class="form-input comment-textarea" placeholder="What are your thoughts?"></textarea>
                            <button type="submit" class="button primary-button">add comment</button>
                        </form>

                        <div class="comments-list">
                            ${this.renderComments(comments, state.user)}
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
                    Toast.show(err.message, 'error');
                }
            };

            BaseView.bindVoteEvents(container);
            BaseView.bindDeleteEvents(container, '.delete-post', id => API.deletePost(id), 'Are you sure you want to delete this post?', '/');
            BaseView.bindDeleteEvents(container, '.delete-comment', id => API.deleteComment(id), 'Are you sure you want to delete this comment?');
            BaseView.bindReportEvents(container, '.report-content');

            container.querySelectorAll('.reply-link').forEach(btn => {
                btn.onclick = (e) => {
                    e.preventDefault();
                    const commentId = btn.dataset.id;
                    const replyContainer = container.querySelector(`#reply-container-${commentId}`);

                    if (replyContainer.innerHTML) {
                        replyContainer.innerHTML = '';
                        return;
                    }

                    container.querySelectorAll('.reply-container').forEach(c => c.innerHTML = '');

                    replyContainer.innerHTML = `
                        <form class="hn-form reply-form">
                            <textarea name="body" required maxlength="1250" class="form-input comment-textarea" placeholder="reply to this comment..."></textarea>
                            <div class="form-actions">
                                <button type="submit" class="button primary-button">reply</button>
                                <button type="button" class="button cancel-reply">cancel</button>
                            </div>
                        </form>
                    `;

                    replyContainer.querySelector('.cancel-reply').onclick = () => {
                        replyContainer.innerHTML = '';
                    };

                    replyContainer.querySelector('form').onsubmit = async (se) => {
                        se.preventDefault();
                        const body = new FormData(se.target).get('body');
                        try {
                            await API.createComment({
                                post_id: parseInt(id),
                                parent_id: parseInt(commentId),
                                body
                            });
                            window.dispatchEvent(new Event('popstate'));
                        } catch (err) {
                            Toast.show(err.message, 'error');
                        }
                    };
                };
            });

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load post: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    }

    renderComments(comments, user) {
        if (!comments || comments.length === 0) return '';
        const isPrivileged = user && (user.role === 'admin' || user.role === 'moderator');

        return comments.map(c => {
            const isOwner = user && user.id === c.user_id;
            return `
                <div class="comment-item">
                    ${BaseView.renderVoteButtons(c.id, 'comment', c.user_like)}
                    <div class="comment-main">
                        <div class="comment-meta-row">
                            <span class="author"><strong>${escapeHTML(c.username)}</strong></span>
                            <span class="score">${c.likes - c.dislikes} points</span>
                            <span class="age">${formatDate(c.created_at)}</span>

                            ${(isOwner || isPrivileged) ? `<span class="separator">|</span> <a href="#" class="nav-link delete-comment" data-id="${c.id}">delete</a>` : ''}
                            ${user ? `<span class="separator">|</span> <a href="#" class="nav-link report-content" data-id="${c.id}" data-type="comment">report</a>` : ''}
                            ${user ? `<span class="separator">|</span> <a href="#" class="nav-link reply-link" data-id="${c.id}">reply</a>` : ''}
                        </div>
                        <div class="comment-body-text">${escapeHTML(c.body)}</div>
                        <div id="reply-container-${c.id}" class="reply-container"></div>
                        ${c.replies && c.replies.length > 0 ? `
                            <div class="comment-replies">
                                ${this.renderComments(c.replies, user)}
                            </div>
                        ` : ''}
                    </div>
                </div>
            `;
        }).join('');
    }
}
