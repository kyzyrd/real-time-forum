import { describe, it, expect, vi, beforeEach } from 'vitest';
import ProfileView from '../views/ProfileView.js';
import { API } from '../api.js';
import { state } from '../state.js';

import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');
vi.mock('../state.js', () => ({
    state: {
        user: null,
        notify: vi.fn()
    }
}));

describe('ProfileView.js', () => {
    let view;

    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
        view = new ProfileView();
        state.user = null;
    });

    it('renders unauthorized when no user', async () => {
        const { element } = await view.render();
        expect(element.innerHTML).toContain('Unauthorized');
    });

    it('renders profile form when logged in', async () => {
        TestUtils.mockAuthState(state, { username: 'testuser', email: 'test@example.com' });
        const { element } = await view.render();
        expect(element.querySelector('#username').value).toBe('testuser');
        expect(element.querySelector('#email').value).toBe('test@example.com');
    });

    it('handles successful update', async () => {
        TestUtils.mockAuthState(state, { username: 'testuser', email: 'test@example.com' });
        const updatedUser = { ...state.user, first_name: 'John' };
        TestUtils.mockAPIResponse(API, 'updateProfile', updatedUser);

        const { element } = await view.render();

        TestUtils.submitForm(element, '#profile-form', { first_name: 'John' });

        await vi.waitFor(() => {
            expect(API.updateProfile).toHaveBeenCalled();
            expect(state.user.first_name).toBe('John');
            expect(element.querySelector('#profile-success').classList.contains('hidden')).toBe(false);
        });
    });

    it('handles password mismatch', async () => {
        TestUtils.mockAuthState(state, { username: 'testuser', email: 'test@example.com' });
        const { element } = await view.render();

        TestUtils.submitForm(element, '#profile-form', {
            password: 'pass1',
            confirm_password: 'pass2'
        });

        const errorEl = element.querySelector('#profile-error');
        expect(errorEl.textContent).toBe('Passwords do not match');
        expect(errorEl.classList.contains('hidden')).toBe(false);
    });

    it('handles update error', async () => {
        TestUtils.mockAuthState(state, { username: 'testuser', email: 'test@example.com' });
        TestUtils.mockAPIError(API, 'updateProfile', 'Email already taken');

        const { element } = await view.render();
        TestUtils.submitForm(element, '#profile-form', {});

        await vi.waitFor(() => {
            const errorEl = element.querySelector('#profile-error');
            expect(errorEl.textContent).toBe('Email already taken');
            expect(errorEl.classList.contains('hidden')).toBe(false);
        });
    });
});
