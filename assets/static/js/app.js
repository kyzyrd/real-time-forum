import { Router } from './router.js';
import { API } from './api.js';
import { state } from './state.js';
import { Socket } from './socket.js';
import { ChatSidebar } from './views/ChatSidebar.js';

async function init() {
    const routes = {
        '/': async () => (await import('./views/PostsView.js')).PostsView.render(),
        '/login': async () => (await import('./views/AuthViews.js')).LoginView.render(),
        '/register': async () => (await import('./views/AuthViews.js')).RegisterView.render(),
        '/posts/create': async () => (await import('./views/CreatePostView.js')).CreatePostView.render(),
        '/posts/edit/:id': async (id) => (await import('./views/EditPostView.js')).EditPostView.render(id),
        '/posts/:id': async (id) => (await import('./views/PostView.js')).PostView.render(id),
        '/notifications': async () => (await import('./views/NotificationsView.js')).NotificationsView.render(),
        '/admin': async () => (await import('./views/AdminDashboardView.js')).AdminDashboardView.render(),
        '/moderator/request': async () => (await import('./views/ModeratorRequestView.js')).ModeratorRequestView.render(),
        '/profile': async () => {
            const { default: ProfileView } = await import('./views/ProfileView.js');
            const view = new ProfileView();
            return view.getHtml();
        },
    };

    const router = new Router(routes);

    const updateUI = async () => {
        const navGuest = document.getElementById('nav-guest');
        const navUser = document.getElementById('nav-user');
        const navUserLinks = document.getElementById('nav-user-links');
        const navUsername = document.getElementById('nav-username');
        const navAdmin = document.getElementById('nav-admin');
        const navModRequest = document.getElementById('nav-mod-request');
        const unreadBadge = document.getElementById('unread-count');
        const chatContainer = document.getElementById('active-chat-container');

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

            if (unreadBadge) {
                const hasUnread = state.unreadNotificationCount > 0;
                unreadBadge.classList.toggle('hidden', !hasUnread);
                if (hasUnread) unreadBadge.textContent = state.unreadNotificationCount;
            }

            Socket.connect();
            ChatSidebar.render();

            if (state.activeChat) {
                const { ChatView } = await import('./views/ChatView.js');
                const existingChat = chatContainer.querySelector('.chat-container');
                if (existingChat && existingChat.dataset.userId === String(state.activeChat)) {
                    ChatView.update(existingChat);
                } else {
                    const content = await ChatView.render();
                    chatContainer.innerHTML = '';
                    if (content) chatContainer.appendChild(content);
                }
                chatContainer?.classList.remove('hidden');
            } else {
                chatContainer.innerHTML = '';
                chatContainer?.classList.add('hidden');
            }
        } else {
            navGuest?.classList.remove('hidden');
            navUser?.classList.add('hidden');
            navUserLinks?.classList.add('hidden');
            navAdmin?.classList.add('hidden');
            navModRequest?.classList.add('hidden');
            Socket.disconnect();
            ChatSidebar.render();
            chatContainer.innerHTML = '';
            chatContainer?.classList.add('hidden');
        }
    };

    state.subscribe(updateUI);

    const fetchInitialData = async () => {
        if (!state.user) {
            try {
                const user = await API.getMe();
                state.setUser(user);
            } catch (err) {
                return;
            }
        }

        try {
            const { count } = await API.getUnreadCount();
            state.setUnreadNotificationCount(count);
        } catch (err) {
            console.error('Failed to fetch unread count:', err);
        }
    };

    document.getElementById('btn-logout')?.addEventListener('click', async (e) => {
        e.preventDefault();
        try {
            await API.logout();
            state.reset();
            router.navigateTo('/login');
        } catch (err) {
            console.error('Logout failed:', err);
        }
    });

    window.addEventListener('login-success', () => {
        fetchInitialData();
        router.navigateTo('/');
    });

    window.addEventListener('unauthorized', () => {
        state.reset();
        router.navigateTo('/login');
    });

    router.handleRoute();
    fetchInitialData();
}

document.addEventListener('DOMContentLoaded', init);
