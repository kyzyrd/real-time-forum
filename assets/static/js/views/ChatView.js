import { state } from '../state.js';
import { API } from '../api.js';
import { Socket } from '../socket.js';
import { escapeHTML, formatDate } from '../utils.js';

export const ChatView = {
    async render() {
        if (!state.activeChat) {
            return '';
        }

        const userId = state.activeChat;
        const messages = state.conversations.get(userId) || [];

        // If no messages in state, try to fetch first 10
        if (messages.length === 0) {
            try {
                const history = await API.getMessages(userId, 10, 0);
                if (history && history.length > 0) {
                    // History comes DESC, we want ASC for rendering
                    history.reverse().forEach(m => state.addMessage(m));
                }
            } catch (err) {
                console.error('Failed to load chat history:', err);
            }
        }

        const container = document.createElement('div');
        container.className = 'chat-container';
        container.dataset.userId = userId;
        container.innerHTML = `
            <div class="chat-header">
                <h3>chat with ${escapeHTML(state.getUsername(userId))}</h3>
                <button id="close-chat" class="close-button">x</button>
            </div>
            <div class="chat-messages" id="chat-messages">
                <button id="load-more" class="load-more-chat ${messages.length < 10 ? 'hidden' : ''}">load more...</button>
                <div id="messages-list">
                    ${this.renderMessages(messages)}
                </div>
            </div>
            <form id="chat-form" class="chat-input-row">
                <input type="text" name="message" id="chat-input" placeholder="type a message..." required autocomplete="off">
                <button type="submit" class="button primary-button">send</button>
            </form>
        `;

        const chatForm = container.querySelector('#chat-form');
        const loadMoreBtn = container.querySelector('#load-more');

        chatForm.onsubmit = (e) => {
            e.preventDefault();
            const input = container.querySelector('#chat-input');
            const body = input.value.trim();
            if (body) {
                Socket.sendMessage(userId, body);
                input.value = '';
            }
        };

        container.querySelector('#close-chat').onclick = () => {
            state.setActiveChat(null);
        };

        loadMoreBtn.onclick = async () => {
            const currentCount = (state.conversations.get(userId) || []).length;
            try {
                const history = await API.getMessages(userId, 10, currentCount);
                if (history && history.length > 0) {
                    history.reverse().forEach(m => state.addMessage(m));
                } else {
                    loadMoreBtn.classList.add('hidden');
                }
            } catch (err) {
                console.error('Error loading more messages:', err);
            }
        };

        // Scroll to bottom after render
        setTimeout(() => {
            const chatMessages = container.querySelector('#chat-messages');
            if (chatMessages) chatMessages.scrollTop = chatMessages.scrollHeight;
        }, 0);

        return container;
    },

    update(container) {
        const userId = state.activeChat;
        if (!userId) return;

        const messages = state.conversations.get(userId) || [];
        const messagesList = container.querySelector('#messages-list');
        const loadMoreBtn = container.querySelector('#load-more');
        const headerTitle = container.querySelector('.chat-header h3');

        if (headerTitle) {
            headerTitle.textContent = `chat with ${state.getUsername(userId)}`;
        }

        if (messagesList) {
            const newContent = this.renderMessages(messages);
            if (messagesList.innerHTML !== newContent) {
                const shouldScroll = this.isScrolledToBottom(container.querySelector('#chat-messages'));
                messagesList.innerHTML = newContent;
                if (shouldScroll) {
                    this.scrollToBottom(container.querySelector('#chat-messages'));
                }
            }
        }

        if (loadMoreBtn) {
            loadMoreBtn.classList.toggle('hidden', messages.length < 10);
        }
    },

    isScrolledToBottom(el) {
        if (!el) return false;
        return el.scrollHeight - el.scrollTop <= el.clientHeight + 50;
    },

    scrollToBottom(el) {
        if (!el) return;
        el.scrollTop = el.scrollHeight;
    },

    renderMessages(messages) {
        return messages.map(m => `
            <div class="message-item ${m.sender_id === state.user.id ? 'sent' : 'received'}">
                <div class="message-meta">
                    <span class="author">${escapeHTML(m.username)}</span>
                    <span class="age">${formatDate(m.created_at)}</span>
                </div>
                <div class="message-body">${escapeHTML(m.body)}</div>
            </div>
        `).join('');
    }
};
