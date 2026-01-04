import { Router } from './router.js';
import { API } from './api.js';
import { state } from './state.js';
import { Socket } from './socket.js';
import { LoginView, RegisterView } from './views/AuthViews.js';
import { PostsView } from './views/PostsView.js';
import { PostView } from './views/PostView.js';
import { ChatSidebar } from './views/ChatSidebar.js';

import { NotificationsView } from './views/NotificationsView.js';

import { CreatePostView } from './views/CreatePostView.js';

async function init() {
    console.log('SPA Initializing...');

    const routes = {
        '/': () => PostsView.render(),
        '/login': () => LoginView.render(),
        '/register': () => RegisterView.render(),
        '/posts/create': () => CreatePostView.render(),
        '/posts/:id': (id) => PostView.render(id),
        '/notifications': () => NotificationsView.render(),
    };

    const router = new Router(routes);

    state.subscribe(async () => {
        const navGuest = document.getElementById('nav-guest');
        const navUser = document.getElementById('nav-user');
        const navUserLinks = document.getElementById('nav-user-links');
        const navUsername = document.getElementById('nav-username');
        const unreadBadge = document.getElementById('unread-count');

        if (state.user) {
            navGuest?.classList.add('hidden');
            navUser?.classList.remove('hidden');
            navUserLinks?.classList.remove('hidden');
            if (navUsername) navUsername.textContent = state.user.username;

            if (unreadBadge) {
                if (state.unreadNotificationCount > 0) {
                    unreadBadge.textContent = state.unreadNotificationCount;
                    unreadBadge.classList.remove('hidden');
                } else {
                    unreadBadge.classList.add('hidden');
                }
            }

            Socket.connect();
            ChatSidebar.render();
            renderChat();
        } else {
            navGuest?.classList.remove('hidden');
            navUser?.classList.add('hidden');
            navUserLinks?.classList.add('hidden');
        }
    });

    const fetchInitialData = async () => {
        if (!state.user) {
            try {
                const user = await API.getMe();
                state.setUser(user);
            } catch (err) {
                // Not logged in, that's fine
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
            state.setUser(null);
            router.navigateTo('/login');
        } catch (err) {
            console.error('Logout failed:', err);
        }
    });

    window.addEventListener('login-success', () => {
        fetchInitialData();
        router.navigateTo('/');
    });

    router.handleRoute();
    fetchInitialData();

    window.addEventListener('unauthorized', () => {
        router.navigateTo('/login');
    });

    const chatContainer = document.getElementById('active-chat-container');
    const renderChat = async () => {
        if (state.activeChat) {
            const chatView = await import('./views/ChatView.js').then(m => m.ChatView);
            const content = await chatView.render();
            chatContainer.innerHTML = '';
            if (content) chatContainer.appendChild(content);
        } else {
            chatContainer.innerHTML = '';
        }
    };
    init.renderChat = renderChat; // Attach for usage in listener
}

document.addEventListener('DOMContentLoaded', init);
