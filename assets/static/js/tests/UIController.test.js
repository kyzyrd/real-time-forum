import { describe, it, expect, vi, beforeEach } from 'vitest';
import { UIController } from '../controllers/UIController.js';
import { state } from '../state.js';
import { Socket } from '../socket.js';
import { ChatSidebar } from '../views/ChatSidebar.js';

vi.mock('../socket.js', () => ({
    Socket: {
        connect: vi.fn(),
        disconnect: vi.fn()
    }
}));

vi.mock('../views/ChatSidebar.js', () => ({
    ChatSidebar: {
        render: vi.fn()
    }
}));

vi.mock('../views/ChatView.js', () => ({
    ChatView: {
        render: vi.fn().mockResolvedValue(document.createElement('div')),
        update: vi.fn()
    }
}));

describe('UIController', () => {
    beforeEach(() => {
        // Setup DOM
        document.body.innerHTML = `
            <nav>
                <div id="nav-guest"></div>
                <div id="nav-user" class="hidden"></div>
                <div id="nav-user-links" class="hidden"></div>
                <a id="nav-username"></a>
                <div id="nav-admin" class="hidden"><a></a></div>
                <div id="nav-mod-request" class="hidden"></div>
                <span id="unread-count" class="hidden"></span>
                <div id="active-chat-container" class="hidden"></div>
            </nav>
        `;

        state.reset();
        vi.clearAllMocks();
    });

    describe('updateNavigation', () => {
        it('should show guest nav when user is null', () => {
            state.user = null;
            UIController.updateNavigation();

            expect(document.getElementById('nav-guest').classList.contains('hidden')).toBe(false);
            expect(document.getElementById('nav-user').classList.contains('hidden')).toBe(true);
            expect(document.getElementById('nav-user-links').classList.contains('hidden')).toBe(true);
        });

        it('should show user nav when user is logged in', () => {
            state.user = { id: 1, username: 'testuser', role: 'user' };
            UIController.updateNavigation();

            expect(document.getElementById('nav-guest').classList.contains('hidden')).toBe(true);
            expect(document.getElementById('nav-user').classList.contains('hidden')).toBe(false);
            expect(document.getElementById('nav-user-links').classList.contains('hidden')).toBe(false);
        });

        it('should update username link', () => {
            state.user = { id: 1, username: 'johndoe', role: 'user' };
            UIController.updateNavigation();

            const usernameLink = document.getElementById('nav-username');
            expect(usernameLink.textContent).toBe('johndoe');
            expect(usernameLink.href).toContain('/profile');
            expect(usernameLink.hasAttribute('data-link')).toBe(true);
            expect(usernameLink.classList.contains('username-nav-link')).toBe(true);
        });
    });

    describe('updateRoleSpecificFeatures', () => {
        it('should hide admin nav for regular users', () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            UIController.updateRoleSpecificFeatures();

            expect(document.getElementById('nav-admin').classList.contains('hidden')).toBe(true);
        });

        it('should show admin nav for admin users', () => {
            state.user = { id: 1, username: 'admin', role: 'admin' };
            UIController.updateRoleSpecificFeatures();

            const navAdmin = document.getElementById('nav-admin');
            expect(navAdmin.classList.contains('hidden')).toBe(false);
            expect(navAdmin.querySelector('a').textContent).toBe('admin');
        });

        it('should show moderate nav for moderators', () => {
            state.user = { id: 1, username: 'mod', role: 'moderator' };
            UIController.updateRoleSpecificFeatures();

            const navAdmin = document.getElementById('nav-admin');
            expect(navAdmin.classList.contains('hidden')).toBe(false);
            expect(navAdmin.querySelector('a').textContent).toBe('moderate');
        });

        it('should show moderator request link for regular users', () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            UIController.updateRoleSpecificFeatures();

            expect(document.getElementById('nav-mod-request').classList.contains('hidden')).toBe(false);
        });

        it('should hide moderator request link for staff', () => {
            state.user = { id: 1, username: 'admin', role: 'admin' };
            UIController.updateRoleSpecificFeatures();

            expect(document.getElementById('nav-mod-request').classList.contains('hidden')).toBe(true);
        });

        it('should hide all role features when user is null', () => {
            state.user = null;
            UIController.updateRoleSpecificFeatures();

            expect(document.getElementById('nav-admin').classList.contains('hidden')).toBe(true);
            expect(document.getElementById('nav-mod-request').classList.contains('hidden')).toBe(true);
        });
    });

    describe('updateNotifications', () => {
        it('should hide unread badge when count is 0', () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            state.unreadNotificationCount = 0;
            UIController.updateNotifications();

            expect(document.getElementById('unread-count').classList.contains('hidden')).toBe(true);
        });

        it('should show unread badge when count > 0', () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            state.unreadNotificationCount = 5;
            UIController.updateNotifications();

            const badge = document.getElementById('unread-count');
            expect(badge.classList.contains('hidden')).toBe(false);
            expect(badge.textContent).toBe('5');
        });

        it('should update badge count when it changes', () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            state.unreadNotificationCount = 3;
            UIController.updateNotifications();

            expect(document.getElementById('unread-count').textContent).toBe('3');

            state.unreadNotificationCount = 10;
            UIController.updateNotifications();

            expect(document.getElementById('unread-count').textContent).toBe('10');
        });

        it('should not show badge when user is null', () => {
            state.user = null;
            state.unreadNotificationCount = 5;
            UIController.updateNotifications();

            // Badge should remain hidden
            expect(document.getElementById('unread-count').classList.contains('hidden')).toBe(true);
        });
    });

    describe('updateChatSession', () => {
        it('should connect socket when user logs in', async () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            await UIController.updateChatSession();

            expect(Socket.connect).toHaveBeenCalled();
            expect(ChatSidebar.render).toHaveBeenCalled();
        });

        it('should disconnect socket when user logs out', async () => {
            state.user = null;
            await UIController.updateChatSession();

            expect(Socket.disconnect).toHaveBeenCalled();
        });

        it('should hide chat container when no active chat', async () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            state.activeChat = null;
            await UIController.updateChatSession();

            const chatContainer = document.getElementById('active-chat-container');
            expect(chatContainer.classList.contains('hidden')).toBe(true);
            expect(chatContainer.innerHTML).toBe('');
        });

        it('should show chat container when active chat exists', async () => {
            state.user = { id: 1, username: 'user', role: 'user' };
            state.activeChat = 2;
            await UIController.updateChatSession();

            const chatContainer = document.getElementById('active-chat-container');
            expect(chatContainer.classList.contains('hidden')).toBe(false);
        });

        it('should do nothing when chat container does not exist', async () => {
            document.getElementById('active-chat-container').remove();
            state.user = { id: 1, username: 'user', role: 'user' };

            // Should not throw
            await expect(UIController.updateChatSession()).resolves.toBeUndefined();
        });
    });

    describe('update', () => {
        it('should call all update methods', () => {
            const updateNavigationSpy = vi.spyOn(UIController, 'updateNavigation');
            const updateRoleSpy = vi.spyOn(UIController, 'updateRoleSpecificFeatures');
            const updateNotificationsSpy = vi.spyOn(UIController, 'updateNotifications');
            const updateChatSpy = vi.spyOn(UIController, 'updateChatSession');

            UIController.update();

            expect(updateNavigationSpy).toHaveBeenCalled();
            expect(updateRoleSpy).toHaveBeenCalled();
            expect(updateNotificationsSpy).toHaveBeenCalled();
            expect(updateChatSpy).toHaveBeenCalled();
        });
    });
});
