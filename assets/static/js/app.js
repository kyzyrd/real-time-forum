import { Router } from './router.js';
import { API } from './api.js';
import { state } from './state.js';
import { Socket } from './socket.js';
import { LoginView, RegisterView } from './views/AuthViews.js';
import { PostsView } from './views/PostsView.js';
import { PostView } from './views/PostView.js';
import { ChatSidebar } from './views/ChatSidebar.js';

async function init() {
    console.log('SPA Initializing...');

    const routes = {
        '/': () => PostsView.render(),
        '/login': () => LoginView.render(),
        '/register': () => RegisterView.render(),
        '/posts/:id': (id) => PostView.render(id),
    };

    const router = new Router(routes);

    state.subscribe(() => {
        const navGuest = document.getElementById('nav-guest');
        const navUser = document.getElementById('nav-user');
        const navUserLinks = document.getElementById('nav-user-links');
        const navUsername = document.getElementById('nav-username');

        if (state.user) {
            navGuest?.classList.add('hidden');
            navUser?.classList.remove('hidden');
            navUserLinks?.classList.remove('hidden');
            if (navUsername) navUsername.textContent = state.user.username;
            Socket.connect();
            ChatSidebar.render();
            renderChat();
        } else {
            navGuest?.classList.remove('hidden');
            navUser?.classList.add('hidden');
            navUserLinks?.classList.add('hidden');
        }
    });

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
        router.navigateTo('/');
    });

    router.handleRoute();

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
