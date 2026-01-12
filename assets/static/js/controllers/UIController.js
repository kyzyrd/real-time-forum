/**
 * @file UIController.js
 * @description Coordinates high-level UI updates for the application.
 * Manages navigation visibility, notification badges, and chat session states.
 */

import { state } from '../state.js';
import { Socket } from '../socket.js';
import { ChatSidebar } from '../views/ChatSidebar.js';

//--------------------------------------------------------------------------------------|

/**
 * UIController handles high-level UI updates and synchronizes disparate components.
 */
export const UIController = {
    /**
     * Performs a full update of the UI based on the current state.
     */
    update() {
        this.updateNavigation();
        this.updateRoleSpecificFeatures();
        this.updateNotifications();
        this.updateChatSession();
    },

    updateNavigation() {
        const navGuest = document.getElementById('nav-guest');
        const navUser = document.getElementById('nav-user');
        const navUserLinks = document.getElementById('nav-user-links');
        const navUsername = document.getElementById('nav-username');

        if (state.user) {
            navGuest?.classList.add('hidden');
            navUser?.classList.remove('hidden');
            navUserLinks?.classList.remove('hidden');
            if (navUsername) {
                navUsername.textContent = state.user.username;
                navUsername.href = '/profile';
                navUsername.setAttribute('data-link', '');
                navUsername.classList.add('username-nav-link');
            }
        } else {
            navGuest?.classList.remove('hidden');
            navUser?.classList.add('hidden');
            navUserLinks?.classList.add('hidden');
        }
    },

    updateRoleSpecificFeatures() {
        const navAdmin = document.getElementById('nav-admin');
        const navModRequest = document.getElementById('nav-mod-request');

        if (state.user) {
            if (navAdmin) {
                const isStaff = state.user.role === 'admin' || state.user.role === 'moderator';
                navAdmin.classList.toggle('hidden', !isStaff);

                const adminLink = navAdmin.querySelector('a');
                if (adminLink) {
                    adminLink.textContent = state.user.role === 'admin' ? 'admin' : 'moderate';
                }
            }
            if (navModRequest) {
                navModRequest.classList.toggle('hidden', state.user.role !== 'user');
            }
        } else {
            navAdmin?.classList.add('hidden');
            navModRequest?.classList.add('hidden');
        }
    },

    updateNotifications() {
        const unreadBadge = document.getElementById('unread-count');
        if (state.user && unreadBadge) {
            const hasUnread = state.unreadNotificationCount > 0;
            unreadBadge.classList.toggle('hidden', !hasUnread);
            if (hasUnread) unreadBadge.textContent = state.unreadNotificationCount;
        }
    },

    async updateChatSession() {
        const chatContainer = document.getElementById('active-chat-container');
        if (!chatContainer) return;

        if (state.user) {
            Socket.connect();
            ChatSidebar.render();

            if (state.activeChat) {
                const { ChatView } = await import('../views/ChatView.js');
                const existingChat = chatContainer.querySelector('.chat-container');
                if (existingChat && existingChat.dataset.userId === String(state.activeChat)) {
                    ChatView.update(existingChat);
                } else {
                    if (existingChat && typeof existingChat.unmount === 'function') {
                        existingChat.unmount();
                    }
                    const content = await ChatView.render();
                    chatContainer.innerHTML = '';
                    if (content) chatContainer.appendChild(content);
                }
                chatContainer.classList.remove('hidden');
            } else {
                chatContainer.innerHTML = '';
                chatContainer.classList.add('hidden');
            }
        } else {
            Socket.disconnect();
            ChatSidebar.render();
            chatContainer.innerHTML = '';
            chatContainer.classList.add('hidden');
        }
    }
};
