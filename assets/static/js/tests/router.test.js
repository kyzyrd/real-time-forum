import { describe, it, expect, vi, beforeEach } from 'vitest';
import { Router } from '../router.js';

describe('router.js', () => {
    let router;
    let mockContainer;

    beforeEach(() => {
        // Mock DOM
        document.body.innerHTML = '';
        mockContainer = document.createElement('div');
        mockContainer.id = 'main-content';
        document.body.appendChild(mockContainer);

        vi.stubGlobal('history', {
            pushState: vi.fn(),
        });

        const routes = {
            '/': () => 'Home View',
            '/about': () => 'About View',
            '/posts/:id': (id) => `Post ${id} View`,
        };

        router = new Router(routes);
    });

    it('navigates to a static route', async () => {
        vi.stubGlobal('location', { pathname: '/about' });
        await router.handleRoute();
        expect(mockContainer.innerHTML).toBe('About View');
    });

    it('navigates to a dynamic route', async () => {
        vi.stubGlobal('location', { pathname: '/posts/123' });
        await router.handleRoute();
        expect(mockContainer.innerHTML).toBe('Post 123 View');
    });

    it('navigateTo updates history and routes', async () => {
        vi.stubGlobal('location', { pathname: '/' });
        const spy = vi.spyOn(router, 'handleRoute');

        router.navigateTo('/about');

        expect(history.pushState).toHaveBeenCalledWith(null, null, '/about');
        expect(spy).toHaveBeenCalled();
    });
});
