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
            <div id="typing-indicator" class="typing-indicator hidden">
                <span class="typing-user"></span>
                <span class="typing-animation">
                    <span class="dot"></span>
                    <span class="dot"></span>
                    <span class="dot"></span>
                </span>
            </div>
            <div id="chat-preview-container" class="preview-area hidden">
                <img id="chat-image-preview" class="img-preview" src="">
                <button id="remove-image-btn" class="remove-prev-btn">×</button>
            </div>
            <form id="chat-form" class="chat-input-row">
                <input type="file" id="chat-image-input" class="hidden" accept="image/*">
                <button type="button" id="chat-image-trigger" class="chat-image-btn" title="upload image">+</button>
                <input type="text" name="message" id="chat-input" placeholder="type a message..." required autocomplete="off">
                <button type="submit" class="button primary-button">send</button>
            </form>
        `;

        const chatForm = container.querySelector('#chat-form');
        const loadMoreBtn = container.querySelector('#load-more');
        const chatInput = container.querySelector('#chat-input');
        const imageInput = container.querySelector('#chat-image-input');
        const imageTrigger = container.querySelector('#chat-image-trigger');
        const previewContainer = container.querySelector('#chat-preview-container');
        const previewImg = container.querySelector('#chat-image-preview');
        const removeImageBtn = container.querySelector('#remove-image-btn');

        let selectedFile = null;

        imageTrigger.onclick = () => imageInput.click();

        imageInput.onchange = (e) => {
            const file = e.target.files[0];
            if (file) {
                if (file.size > 20 * 1024 * 1024) {
                    alert('Image is too big (max 20MB)');
                    imageInput.value = '';
                    return;
                }
                selectedFile = file;
                const reader = new FileReader();
                reader.onload = (e) => {
                    previewImg.src = e.target.result;
                    previewContainer.classList.remove('hidden');
                };
                reader.readAsDataURL(file);
            }
        };

        removeImageBtn.onclick = () => {
            selectedFile = null;
            imageInput.value = '';
            previewContainer.classList.add('hidden');
            previewImg.src = '';
        };

        // Typing indicator logic
        let typingTimeout;
        let isTyping = false;

        chatInput.addEventListener('input', () => {
            if (!isTyping) {
                isTyping = true;
                Socket.sendTypingIndicator(userId);
            }

            clearTimeout(typingTimeout);
            typingTimeout = setTimeout(() => {
                isTyping = false;
                Socket.sendStopTyping(userId);
            }, 1000);
        });

        chatInput.addEventListener('blur', () => {
            clearTimeout(typingTimeout);
            if (isTyping) {
                isTyping = false;
                Socket.sendStopTyping(userId);
            }
        });

        // Listen for incoming typing events
        const handleUserTyping = (e) => {
            if (e.detail.userId === userId) {
                this.showTypingIndicator(container, e.detail.username);
            }
        };

        const handleUserStopTyping = (e) => {
            if (e.detail.userId === userId) {
                this.hideTypingIndicator(container);
            }
        };

        const handleChatImageLoaded = () => {
            this.scrollToBottom(container.querySelector('#chat-messages'));
        };

        const handleImageClick = (e) => {
            if (e.target.tagName === 'IMG' && e.target.closest('.message-image')) {
                this.showLightbox(e.target.src);
            }
        };

        window.addEventListener('user-typing', handleUserTyping);
        window.addEventListener('user-stop-typing', handleUserStopTyping);
        window.addEventListener('chat-image-loaded', handleChatImageLoaded);
        container.addEventListener('click', handleImageClick);

        // Store cleanup function for the router to call upon navigation
        container.unmount = () => {
            window.removeEventListener('user-typing', handleUserTyping);
            window.removeEventListener('user-stop-typing', handleUserStopTyping);
            window.removeEventListener('chat-image-loaded', handleChatImageLoaded);
            container.removeEventListener('click', handleImageClick);
            clearTimeout(typingTimeout);
        };

        chatForm.onsubmit = async (e) => {
            e.preventDefault();
            const input = container.querySelector('#chat-input');
            const body = input.value.trim();

            if (body || selectedFile) {
                try {
                    let imageURL = null;
                    if (selectedFile) {
                        const res = await API.uploadChatImage(selectedFile);
                        imageURL = res.url;
                    }

                    Socket.sendMessage(userId, body, imageURL);
                    input.value = '';

                    // Reset image
                    selectedFile = null;
                    imageInput.value = '';
                    previewContainer.classList.add('hidden');
                    previewImg.src = '';

                    // Stop typing indicator on send
                    clearTimeout(typingTimeout);
                    if (isTyping) {
                        isTyping = false;
                        Socket.sendStopTyping(userId);
                    }
                } catch (err) {
                    alert('Failed to send message: ' + err.message);
                }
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
                ${m.image_url ? `
                    <div class="message-image">
                        <img src="${m.image_url}" alt="Image Attachment" onerror="this.style.display='none'" onload="window.dispatchEvent(new CustomEvent('chat-image-loaded'))">
                    </div>
                ` : ''}
                <div class="message-body">${escapeHTML(m.body)}</div>
            </div>
        `).join('');
    },

    showTypingIndicator(container, username) {
        const indicator = container.querySelector('#typing-indicator');
        const userSpan = indicator.querySelector('.typing-user');
        if (indicator && userSpan) {
            userSpan.textContent = `${username} is typing`;
            indicator.classList.remove('hidden');
        }
    },

    hideTypingIndicator(container) {
        const indicator = container.querySelector('#typing-indicator');
        if (indicator) {
            indicator.classList.add('hidden');
        }
    },

    showLightbox(src) {
        const modal = document.createElement('div');
        modal.className = 'lightbox-modal';
        modal.innerHTML = `<img src="${src}" class="lightbox-content">`;
        modal.onclick = () => modal.remove();
        document.body.appendChild(modal);
    }
};
