import { API } from '../api.js';
import { escapeHTML, formatDate } from '../utils.js';
import { state } from '../state.js';

export const NotificationsView = {
    async render() {
        const container = document.createElement('div');
        container.className = 'notifications-container';

        try {
            const data = await API.getNotifications();
            let notifications = data.notifications || data || [];
            if (!Array.isArray(notifications)) notifications = [];

            // Auto-mark read on visit is often annoying if you haven't seen them all.
            // Let's rely on the button for explicit action, or clear the badge only.
            // await API.markAllNotificationsRead();
            state.setUnreadNotificationCount(0); // Clear badge on visit

            container.innerHTML = `
                <div class="top-row">
                    <h2>notifications</h2>
                    <button id="mark-all-read" class="button secondary-button">mark all as read</button>
                </div>
                <div class="notifications-list">
                    ${notifications.map(n => this.renderNotification(n)).join('')}
                    ${notifications.length === 0 ? '<p>no notifications yet.</p>' : ''}
                </div>
            `;

            container.querySelector('#mark-all-read').addEventListener('click', async () => {
                // Optimistic UI update
                container.querySelectorAll('.notification-item.unread').forEach(el => {
                    el.classList.remove('unread');
                });

                await API.markAllNotificationsRead();
                state.setUnreadNotificationCount(0);
                // No need to reload page if we updated DOM
            });

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load notifications: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    },

    renderNotification(n) {
        let message = '';
        const actor = `<strong>${escapeHTML(n.actor_username)}</strong>`;
        const target = `<em>${escapeHTML(n.target_title || 'content')}</em>`;

        switch (n.notification_type) {
            case 'like':
                message = `${actor} liked your ${n.target_type}: ${target}`;
                break;
            case 'dislike':
                message = `${actor} disliked your ${n.target_type}: ${target}`;
                break;
            case 'comment':
                message = `${actor} commented on your ${n.target_type}: ${target}`;
                break;
            default:
                message = `${actor} interacted with your ${n.target_type}`;
        }

        const isUnread = !n.is_read ? 'unread' : '';

        return `
            <div class="notification-item ${isUnread}">
                <div class="notification-body">
                    <a href="/posts/${n.link_id}" data-link class="notification-link">
                        ${message}
                    </a>
                </div>
                <div class="notification-meta">
                    ${formatDate(n.created_at)}
                </div>
            </div>
        `;
    }
};
