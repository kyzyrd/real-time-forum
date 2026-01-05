import { API } from '../api.js';
import { state } from '../state.js';
import { escapeHTML, formatDate } from '../utils.js';
import { Toast } from '../components/Toast.js';

export const PostView = {
    async render(id) {
        const container = document.createElement('div');

        try {
            const { post, comments } = await API.getPost(id);
            const isAuthor = state.user && state.user.id === post.user_id;
            const isPrivileged = state.user && (state.user.role === 'admin' || state.user.role === 'moderator');

            container.innerHTML = `
                <div class="main-post-content post-detail-layout">
                    <div class="votelink-container detail-votelink">
                        <a href="#" class="vote-button upvote ${post.user_like === 1 ? 'active' : ''}" data-id="${post.id}" data-type="post" data-value="1"></a>
                        <a href="#" class="vote-button downvote ${post.user_like === -1 ? 'active' : ''}" data-id="${post.id}" data-type="post" data-value="-1"></a>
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

                            ${isAuthor ? `<span class="separator">|</span> <a href="/posts/edit/${post.id}" class="nav-link" data-link>edit</a>` : ''}
                            ${(isAuthor || isPrivileged) ? `<span class="separator">|</span> <a href="#" class="nav-link delete-post" data-id="${post.id}">delete</a>` : ''}
                            ${state.user ? `<span class="separator">|</span> <a href="#" class="nav-link report-content" data-id="${post.id}" data-type="post">report</a>` : ''}
                        </div>

                        <div class="post-body">${escapeHTML(post.body)}</div>

                        ${post.image_url ? `
                        <div class="post-image">
                            <img src="${post.image_url}" alt="Post image">
                        </div>` : ''}

                        <form id="comment-form" class="hn-form comment-create-form">
                            <textarea name="body" id="body" required maxlength="1250" class="form-input comment-textarea" placeholder="add your comment..."></textarea>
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
                        Toast.show(err.message, 'error');
                    }
                };
            });

            container.querySelectorAll('.delete-post').forEach(btn => {
                btn.onclick = async (e) => {
                    e.preventDefault();
                    if (!confirm('Are you sure you want to delete this post?')) return;
                    try {
                        await API.deletePost(btn.dataset.id);
                        window.location.href = '/';
                    } catch (err) {
                        Toast.show(err.message, 'error');
                    }
                };
            });

            container.querySelectorAll('.delete-comment').forEach(btn => {
                btn.onclick = async (e) => {
                    e.preventDefault();
                    if (!confirm('Are you sure you want to delete this comment?')) return;
                    try {
                        await API.deleteComment(btn.dataset.id);
                        window.dispatchEvent(new Event('popstate'));
                    } catch (err) {
                        Toast.show(err.message, 'error');
                    }
                };
            });
            container.querySelectorAll('.report-content').forEach(btn => {
                btn.onclick = async (e) => {
                    e.preventDefault();
                    const reason = prompt('Reason for reporting (irrelevant, obscene, illegal, insulting):');
                    if (!reason) return;
                    const description = prompt('Additional details (optional):') || '';
                    try {
                        await API.reportContent(btn.dataset.id, btn.dataset.type, reason, description);
                        Toast.show('Report submitted. Thank you.', 'success');
                    } catch (err) {
                        Toast.show(err.message, 'error');
                    }
                };
            });

            container.querySelectorAll('.reply-link').forEach(btn => {
                btn.onclick = (e) => {
                    e.preventDefault();
                    const commentId = btn.dataset.id;
                    const replyContainer = container.querySelector(`#reply-container-${commentId}`);

                    if (replyContainer.innerHTML) {
                        replyContainer.innerHTML = '';
                        return;
                    }

                    // Remove any other open reply forms first for better UX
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
    },

    renderComments(comments, user) {
        if (!comments || comments.length === 0) return '';
        const isPrivileged = user && (user.role === 'admin' || user.role === 'moderator');

        return comments.map(c => {
            const isOwner = user && user.id === c.user_id;
            return `
                <div class="comment-item" style="--depth: ${c.depth}">
                    <div class="votelink-container comment-votelink">
                        <a href="#" class="vote-button upvote ${c.user_like === 1 ? 'active' : ''}" data-id="${c.id}" data-type="comment" data-value="1"></a>
                        <a href="#" class="vote-button downvote ${c.user_like === -1 ? 'active' : ''}" data-id="${c.id}" data-type="comment" data-value="-1"></a>
                    </div>
                    <div class="comment-main">
                        <div class="comment-meta-row">
                            <span class="author"><strong>${escapeHTML(c.username)}</strong></span>
                            <span class="score">${c.likes - c.dislikes} points</span>
                            <span class="age">${formatDate(c.created_at)}</span>

                            ${(isOwner || isPrivileged) ? `<span class="separator">|</span> <a href="#" class="nav-link delete-comment" data-id="${c.id}">delete</a>` : ''}
                            ${user ? `<span class="separator">|</span> <a href="#" class="nav-link report-content" data-id="${c.id}" data-type="comment">report</a>` : ''}
                            ${user ? `<span class="separator">|</span> <a href="#" class="nav-link reply-link" data-id="${c.id}">reply</a>` : ''}
                        </div>
                        <div class="comment-body">${escapeHTML(c.body)}</div>
                        <div class="reply-container" id="reply-container-${c.id}"></div>
                    </div>
                </div>
                ${this.renderComments(c.children, user)}
            `;
        }).join('');
    }
};
