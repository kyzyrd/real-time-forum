import { state } from '../state.js';
import { escapeHTML } from '../utils.js';

export const ChatSidebar = {
    render() {
        const container = document.getElementById('chat-sidebar');
        if (!container) return;

        if (!state.user) {
            container.classList.add('hidden');
            return;
        }
        container.classList.remove('hidden');

        const onlineUsers = Array.from(state.onlineUsers.values()).filter(u => u.id !== state.user.id);
        const onlineCount = onlineUsers.length;
        const chats = Array.from(state.conversations.keys());

        // Notification counts per user
        const notificationMap = new Map();
        state.notifications.forEach(n => {
            if (n.type === 'new_message') {
                notificationMap.set(n.user_id, (notificationMap.get(n.user_id) || 0) + 1);
            }
        });

        container.innerHTML = `
            <div class="sidebar-section">
                <div class="sidebar-title">online users (${onlineCount})</div>
                <div class="user-list">
                    ${onlineUsers.map(user => {
            const count = notificationMap.get(user.id) || 0;
            return `
                            <div class="user-item clickable ${state.activeChat === user.id ? 'active' : ''}" data-user-id="${user.id}">
                                <span class="status-dot online">•</span>
                                <span class="username">${escapeHTML(user.username)}</span>
                                ${count > 0 ? `<span class="unread-badge">(${count})</span>` : ''}
                            </div>
                        `;
        }).join('')}
                    ${onlineCount === 0 ? '<div class="none-text">none</div>' : ''}
                </div>
            </div>

            <div class="sidebar-section">
                <div class="sidebar-title">recent chats</div>
                <div class="user-list">
                    ${chats.filter(id => !state.onlineUsers.has(id)).map(userId => {
            const count = notificationMap.get(userId) || 0;
            // For offline users, we might not have their username stored
            const username = state.getUsername(userId);
            return `
                            <div class="user-item clickable ${state.activeChat === userId ? 'active' : ''}" data-user-id="${userId}">
                                <span class="status-dot offline">•</span>
                                <span class="username">${escapeHTML(username)}</span>
                                ${count > 0 ? `<span class="unread-badge">(${count})</span>` : ''}
                            </div>
                        `;
        }).join('')}
                    ${chats.filter(id => !state.onlineUsers.has(id)).length === 0 ? '<div class="none-text">none</div>' : ''}
                </div>
            </div>
        `;

        container.querySelectorAll('.user-item').forEach(item => {
            item.onclick = () => {
                const userId = parseInt(item.dataset.userId);
                state.setActiveChat(userId);
            };
        });
    }
};
