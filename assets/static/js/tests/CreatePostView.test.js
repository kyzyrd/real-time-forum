import { describe, it, expect, vi, beforeEach } from 'vitest';
import { CreatePostView } from '../views/CreatePostView.js';
import { API } from '../api.js';
import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');

describe('CreatePostView.js', () => {
    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
        // Mock history.pushState
        vi.stubGlobal('history', {
            pushState: vi.fn()
        });
    });

    it('renders the create post form with categories', async () => {
        TestUtils.mockAPIResponse(API, 'getCategories', {
            categories: [{ id: 1, name: 'Tech' }, { id: 2, name: 'General' }]
        });

        const { element } = await CreatePostView.render();
        expect(element.querySelector('#create-post-form')).not.toBeNull();
        expect(element.innerHTML).toContain('Tech');
        expect(element.innerHTML).toContain('General');
    });

    it('handles successful post creation', async () => {
        TestUtils.mockAPIResponse(API, 'getCategories', [{ id: 1, name: 'Tech' }]);
        TestUtils.mockAPIResponse(API, 'createPost', { id: 123 });

        const { element } = await CreatePostView.render();
        const dispatchSpy = vi.spyOn(window, 'dispatchEvent');

        TestUtils.submitForm(element, '#create-post-form', {
            title: 'My Title',
            body: 'My Content'
        });

        await vi.waitFor(() => {
            expect(API.createPost).toHaveBeenCalled();
            expect(history.pushState).toHaveBeenCalledWith(null, null, '/posts/123');
            expect(dispatchSpy).toHaveBeenCalledWith(expect.any(Event));
        });
    });

    it('handles creation error', async () => {
        TestUtils.mockAPIResponse(API, 'getCategories', [{ id: 1, name: 'Tech' }]);
        TestUtils.mockAPIError(API, 'createPost', 'Title too short');

        const { element } = await CreatePostView.render();
        const errorDiv = element.querySelector('#create-error');

        TestUtils.submitForm(element, '#create-post-form', {});

        await vi.waitFor(() => {
            expect(errorDiv.textContent).toBe('Title too short');
        });
    });

    it('handles category fetch error', async () => {
        TestUtils.mockAPIError(API, 'getCategories', 'Network error');

        const { element } = await CreatePostView.render();
        expect(element.innerHTML).toContain('Failed to load categories: Network error');
    });
});
