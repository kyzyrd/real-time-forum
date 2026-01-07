import { API } from '../api.js';
import { state } from '../state.js';
import { escapeHTML, formatDate } from '../utils.js';

export const AdminDashboardView = {
    async render() {
        const container = document.createElement('div');
        container.className = 'admin-dashboard';

        try {
            const data = await API.getAdminDashboard();
            const isAdmin = state.user && state.user.role === 'admin';

            // Ensure all arrays exist with defaults
            const pendingPosts = data.pending_posts || [];
            const pendingComments = data.pending_comments || [];
            const reports = data.reports || [];
            const requests = data.requests || [];

            container.innerHTML = `
                <div class="top-row">
                    <h2>${isAdmin ? 'admin' : 'moderator'} dashboard</h2>
                </div>

                <div class="admin-sections">
                    <section class="admin-section">
                        <h3>pending posts (${pendingPosts.length})</h3>
                        <div class="admin-list">
                            ${this.renderPendingPosts(pendingPosts)}
                        </div>
                    </section>

                    <section class="admin-section">
                        <h3>pending comments (${pendingComments.length})</h3>
                        <div class="admin-list">
                            ${this.renderPendingComments(pendingComments)}
                        </div>
                    </section>

                    <section class="admin-section">
                        <h3>active reports (${reports.length})</h3>
                        <div class="admin-list">
                            ${this.renderReports(reports)}
                        </div>
                    </section>

                    ${isAdmin ? `
                    <section class="admin-section">
                        <h3>moderator requests (${requests.length})</h3>
                        <div class="admin-list">
                            ${this.renderModRequests(requests)}
                        </div>
                    </section>

                    <section class="admin-section">
                        <h3>create new category</h3>
                        <div class="admin-list">
                            <form id="create-category-form" class="hn-form category-create-form">
                                <input type="text" name="name" required maxlength="50" class="form-input" placeholder="Enter category name...">
                                <button type="submit" class="button primary-button">create category</button>
                            </form>
                        </div>
                    </section>
                    ` : ''}
                </div>
            `;

            this.attachEventListeners(container);

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load admin dashboard: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    },

    renderPendingPosts(posts) {
        if (!posts || posts.length === 0) return '<p class="none-text">no pending posts</p>';
        return posts.map(p => `
            <div class="admin-item" data-id="${p.id}">
                <div class="item-info">
                    <a href="/posts/${p.id}" data-link><strong>${escapeHTML(p.title)}</strong></a>
                    <span class="meta">by ${escapeHTML(p.username)} | ${formatDate(p.created_at)}</span>
                </div>
                <div class="item-actions">
                    <button class="button secondary-button approve-post" data-id="${p.id}">approve</button>
                    <button class="button danger-button reject-post" data-id="${p.id}">reject</button>
                </div>
            </div>
        `).join('');
    },

    renderPendingComments(comments) {
        if (!comments || comments.length === 0) return '<p class="none-text">no pending comments</p>';
        return comments.map(c => `
            <div class="admin-item" data-id="${c.id}">
                <div class="item-info">
                    <div class="comment-preview">${escapeHTML(c.body.substring(0, 100))}...</div>
                    <span class="meta">by ${escapeHTML(c.username)} on post #${c.post_id} | ${formatDate(c.created_at)}</span>
                </div>
                <div class="item-actions">
                    <button class="button secondary-button approve-comment" data-id="${c.id}">approve</button>
                    <button class="button danger-button reject-comment" data-id="${c.id}">reject</button>
                </div>
            </div>
        `).join('');
    },

    renderReports(reports) {
        if (!reports || reports.length === 0) return '<p class="none-text">no active reports</p>';
        return reports.map(r => `
            <div class="admin-item report-item" data-id="${r.id}">
                <div class="item-info">
                    <strong>${escapeHTML(r.target_type)} #${r.target_id}</strong> reported as <span class="reason-tag">${escapeHTML(r.reason)}</span>
                    <div class="report-desc">"${escapeHTML(r.description)}"</div>
                    <span class="meta">reported by ${escapeHTML(r.reporter_name)} | ${formatDate(r.created_at)}</span>
                </div>
                <div class="item-actions">
                    <button class="button secondary-button resolve-report" data-id="${r.id}" data-action="accept" data-target-type="${r.target_type}" data-target-id="${r.target_id}">accept & reject content</button>
                    <button class="button danger-button resolve-report" data-id="${r.id}" data-action="dismiss">dismiss</button>
                </div>
            </div>
        `).join('');
    },

    renderModRequests(requests) {
        if (!requests || requests.length === 0) return '<p class="none-text">no pending requests</p>';
        return requests.map(r => `
            <div class="admin-item" data-id="${r.id}">
                <div class="item-info">
                    <strong>${escapeHTML(r.username)}</strong> wants to be a moderator
                    <span class="meta">requested ${formatDate(r.requested_at)}</span>
                </div>
                <div class="item-actions">
                    <button class="button secondary-button promote-user" data-id="${r.user_id}">promote</button>
                </div>
            </div>
        `).join('');
    },

    attachEventListeners(container) {
        const refresh = () => {
            window.dispatchEvent(new Event('popstate'));
        };

        container.querySelectorAll('.approve-post').forEach(btn => {
            btn.onclick = async () => {
                await API.approvePost(btn.dataset.id);
                refresh();
            };
        });

        container.querySelectorAll('.reject-post').forEach(btn => {
            btn.onclick = async () => {
                await API.rejectPost(btn.dataset.id);
                refresh();
            };
        });

        container.querySelectorAll('.approve-comment').forEach(btn => {
            btn.onclick = async () => {
                await API.approveComment(btn.dataset.id);
                refresh();
            };
        });

        container.querySelectorAll('.reject-comment').forEach(btn => {
            btn.onclick = async () => {
                await API.rejectComment(btn.dataset.id);
                refresh();
            };
        });

        container.querySelectorAll('.resolve-report').forEach(btn => {
            btn.onclick = async () => {
                await API.resolveReport(btn.dataset.id, btn.dataset.action, btn.dataset.targetType, btn.dataset.targetId);
                refresh();
            };
        });

        container.querySelectorAll('.promote-user').forEach(btn => {
            btn.onclick = async () => {
                await API.promoteUser(btn.dataset.id);
                refresh();
            };
        });

        const categoryForm = container.querySelector('#create-category-form');
        if (categoryForm) {
            categoryForm.onsubmit = async (e) => {
                e.preventDefault();
                const name = new FormData(categoryForm).get('name');
                try {
                    await API.createCategory(name);
                    refresh();
                } catch (err) {
                    alert(err.message);
                }
            };
        }
    }
}
