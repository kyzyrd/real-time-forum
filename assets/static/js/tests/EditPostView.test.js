import { describe, it, expect, vi, beforeEach } from 'vitest';
import { EditPostView } from '../views/EditPostView.js';
import { API } from '../api.js';

import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');

describe('EditPostView.js', () => {
    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
    });

    it('renders the edit post form with data', async () => {
        TestUtils.mockAPIResponse(API, 'getPostEdit', {
            post: { id: 1, title: 'Old Title', body: 'Old Body' },
            categories: [{ id: 1, name: 'Tech' }],
            selected_categories: { 1: true }
        });

        const { element } = await EditPostView.render(1);
        expect(element.querySelector('#title').value).toBe('Old Title');
        expect(element.querySelector('#body').value).toBe('Old Body');
        expect(element.querySelector('input[type="checkbox"]').checked).toBe(true);
    });

    it('handles successful update', async () => {
        TestUtils.mockAPIResponse(API, 'getPostEdit', {
            post: { id: 1, title: 'Old', body: 'Old' },
            categories: [],
            selected_categories: {}
        });
        TestUtils.mockAPIResponse(API, 'updatePost', { success: true });

        const locationStub = { href: '' };
        vi.stubGlobal('location', locationStub);

        const { element } = await EditPostView.render(1);
        TestUtils.submitForm(element, '#edit-post-form', {});

        await vi.waitFor(() => {
            expect(API.updatePost).toHaveBeenCalled();
            expect(locationStub.href).toBe('/posts/1');
        });
    });

    it('handles update error', async () => {
        TestUtils.mockAPIResponse(API, 'getPostEdit', {
            post: { id: 1, title: 'Old', body: 'Old' },
            categories: [],
            selected_categories: {}
        });
        TestUtils.mockAPIError(API, 'updatePost', 'Update failed');

        const { element } = await EditPostView.render(1);
        const errorDiv = element.querySelector('#edit-error');

        TestUtils.submitForm(element, '#edit-post-form', {});

        await vi.waitFor(() => {
            expect(errorDiv.textContent).toBe('Update failed');
        });
    });

    it('handles fetch error', async () => {
        TestUtils.mockAPIError(API, 'getPostEdit', 'Post not found');

        const { element } = await EditPostView.render(1);
        expect(element.innerHTML).toContain('Failed to load post for editing: Post not found');
    });
});
