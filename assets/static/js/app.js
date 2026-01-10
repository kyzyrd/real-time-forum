/**
 * @file app.js
 * @description Main entry point for the single-page application (SPA).
 * Handles initialization, routing configuration, global error handling, and initial data fetching.
 */

import { Router } from './router.js';
import { API } from './api.js';
import { state } from './state.js';
import { UIController } from './controllers/UIController.js';
import { Toast } from './components/Toast.js';

//--------------------------------------------------------------------------------------|
// Global Error Boundary
//--------------------------------------------------------------------------------------|

/**
 * Handle unhandled promise rejections
 */
window.addEventListener('unhandledrejection', (event) => {
    console.error('Unhandled promise rejection:', event.reason);
    Toast.show('An unexpected error occurred. Please try again.', 'error');
    event.preventDefault();
});

/**
 * Handle uncaught errors
 */
window.addEventListener('error', (event) => {
    console.error('Uncaught error:', event.error);
    // Don't show toast for script loading errors
    if (!event.filename) {
        Toast.show('An unexpected error occurred. Please refresh the page.', 'error');
    }
});

//--------------------------------------------------------------------------------------|

/**
 * Initializes the application.
 * Sets up routes, global state subscriptions, event listeners, and fetches initial data.
 */
async function init() {
    const routes = {
        '/': async () => {
            const { PostsView } = await import('./views/PostsView.js');
            return new PostsView().render();
        },
        '/login': async () => {
            const { LoginView } = await import('./views/AuthViews.js');
            return new LoginView().render();
        },
        '/register': async () => {
            const { RegisterView } = await import('./views/AuthViews.js');
            return new RegisterView().render();
        },
        '/posts/create': async () => (await import('./views/CreatePostView.js')).CreatePostView.render(),
        '/posts/edit/:id': async (id) => (await import('./views/EditPostView.js')).EditPostView.render(id),
        '/posts/:id': async (id) => {
            const { PostView } = await import('./views/PostView.js');
            return new PostView().render(id);
        },
        '/notifications': async () => (await import('./views/NotificationsView.js')).NotificationsView.render(),
        '/admin': async () => (await import('./views/AdminDashboardView.js')).AdminDashboardView.render(),
        '/moderator/request': async () => (await import('./views/ModeratorRequestView.js')).ModeratorRequestView.render(),
        '/profile': async () => {
            const { default: ProfileView } = await import('./views/ProfileView.js');
            return new ProfileView().render();
        },
    };

    const router = new Router(routes);

    // Delegate UI updates to specialized controller
    state.subscribe(() => UIController.update());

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
