import { describe, it, expect, vi, beforeEach } from 'vitest';
import { LoginView, RegisterView } from '../views/AuthViews.js';
import { API } from '../api.js';
import { state } from '../state.js';
import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');
vi.mock('../state.js');

describe('AuthViews.js', () => {
    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
    });

    describe('LoginView', () => {
        it('renders the login form', async () => {
            const view = new LoginView();
            const { element } = await view.render();
            expect(element.querySelector('#login-form')).not.toBeNull();
            expect(element.querySelector('h2').textContent).toBe('login');
        });

        it('handles successful login', async () => {
            const { element } = await new LoginView().render();
            const dispatchSpy = vi.spyOn(window, 'dispatchEvent');

            TestUtils.mockAPIResponse(API, 'login', { id: 1, username: 'testuser' });
            TestUtils.submitForm(element, '#login-form', { email: 'test@example.com', password: 'password' });

            await vi.waitFor(() => {
                expect(API.login).toHaveBeenCalledWith('test@example.com', 'password');
                expect(state.setUser).toHaveBeenCalled();
                expect(dispatchSpy).toHaveBeenCalledWith(expect.any(CustomEvent));
            });
        });

        it('handles login error', async () => {
            const { element } = await new LoginView().render();
            const errorDiv = element.querySelector('#auth-error');

            TestUtils.mockAPIError(API, 'login', 'Invalid credentials');
            TestUtils.submitForm(element, '#login-form', { email: 'wrong@example.com', password: 'wrong' });

            await vi.waitFor(() => {
                expect(errorDiv.classList.contains('hidden')).toBe(false);
                expect(errorDiv.textContent).toBe('Invalid credentials');
            });
        });
    });

    describe('RegisterView', () => {
        it('renders the registration form', async () => {
            const view = new RegisterView();
            const { element } = await view.render();
            expect(element.querySelector('#register-form')).not.toBeNull();
            expect(element.querySelector('#gender')).not.toBeNull();
        });

        it('handles successful registration', async () => {
            const { element } = await new RegisterView().render();

            TestUtils.mockAPIResponse(API, 'register', { id: 2, username: 'newuser' });
            TestUtils.submitForm(element, '#register-form', {
                username: 'newuser',
                email: 'new@example.com',
                password: 'password123',
                age: '25',
                gender: 'female',
                first_name: 'New',
                last_name: 'User'
            });

            await vi.waitFor(() => {
                expect(API.register).toHaveBeenCalledWith(expect.objectContaining({
                    username: 'newuser',
                    age: 25,
                    gender: 'female'
                }));
                expect(state.setUser).toHaveBeenCalled();
            });
        });

        it('handles registration error', async () => {
            const { element } = await new RegisterView().render();
            const errorDiv = element.querySelector('#auth-error');

            TestUtils.mockAPIError(API, 'register', 'Email already exists');
            TestUtils.submitForm(element, '#register-form', {
                username: 'existing',
                email: 'existing@example.com',
                password: 'password',
                age: '25',
                gender: 'male',
                first_name: 'First',
                last_name: 'Last'
            });

            await vi.waitFor(() => {
                expect(errorDiv.classList.contains('hidden')).toBe(false);
                expect(errorDiv.textContent).toBe('Email already exists');
            });
        });
    });
});
