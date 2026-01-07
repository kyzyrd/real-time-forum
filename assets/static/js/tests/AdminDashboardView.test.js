import { describe, it, expect, vi, beforeEach } from 'vitest';
import { AdminDashboardView } from '../views/AdminDashboardView.js';
import { API } from '../api.js';
import { state } from '../state.js';
import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');
vi.mock('../state.js');

describe('AdminDashboardView.js', () => {
    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
    });

    const mockAdminData = {
        pending_posts: [{ id: 1, title: 'Pending Post', username: 'u1', created_at: new Date().toISOString() }],
        pending_comments: [{ id: 1, body: 'Pending Comment', username: 'u2', post_id: 1, created_at: new Date().toISOString() }],
        reports: [{ id: 1, target_type: 'post', target_id: 1, reason: 'spam', description: 'ads', reporter_name: 'u3', created_at: new Date().toISOString() }],
        requests: [{ id: 1, user_id: 2, username: 'u2', requested_at: new Date().toISOString() }]
    };

    it('renders the dashboard for admin', async () => {
        TestUtils.mockAuthState(state, { role: 'admin' });
        TestUtils.mockAPIResponse(API, 'getAdminDashboard', mockAdminData);

        const { element } = await AdminDashboardView.render();
        expect(element.innerHTML).toContain('admin dashboard');
        expect(element.innerHTML).toContain('Pending Post');
        expect(element.innerHTML).toContain('Pending Comment');
        expect(element.innerHTML).toContain('moderator requests');
        expect(element.querySelector('#create-category-form')).not.toBeNull();
    });

    it('renders the dashboard for moderator', async () => {
        TestUtils.mockAuthState(state, { role: 'moderator' });
        TestUtils.mockAPIResponse(API, 'getAdminDashboard', { ...mockAdminData, requests: [] });

        const { element } = await AdminDashboardView.render();
        expect(element.innerHTML).toContain('moderator dashboard');
        expect(element.innerHTML).not.toContain('moderator requests');
        expect(element.querySelector('#create-category-form')).toBeNull();
    });

    it('handles button clicks (approve/reject/promote)', async () => {
        TestUtils.mockAuthState(state, { role: 'admin' });
        TestUtils.mockAPIResponse(API, 'getAdminDashboard', mockAdminData);
        const dispatchSpy = vi.spyOn(window, 'dispatchEvent');

        const { element } = await AdminDashboardView.render();

        // Approve Post
        element.querySelector('.approve-post').click();
        await vi.waitFor(() => expect(API.approvePost).toHaveBeenCalledWith("1"));

        // Promote User
        element.querySelector('.promote-user').click();
        await vi.waitFor(() => expect(API.promoteUser).toHaveBeenCalledWith("2"));

        expect(dispatchSpy).toHaveBeenCalledWith(expect.any(Event));
    });

    it('handles category creation', async () => {
        TestUtils.mockAuthState(state, { role: 'admin' });
        TestUtils.mockAPIResponse(API, 'getAdminDashboard', mockAdminData);
        const { element } = await AdminDashboardView.render();

        TestUtils.submitForm(element, '#create-category-form', { name: 'New Category' });

        await vi.waitFor(() => {
            expect(API.createCategory).toHaveBeenCalledWith('New Category');
        });
    });

    it('handles fetch error', async () => {
        TestUtils.mockAPIError(API, 'getAdminDashboard', 'Unauthorized');
        const { element } = await AdminDashboardView.render();
        expect(element.innerHTML).toContain('Failed to load admin dashboard: Unauthorized');
    });
});
