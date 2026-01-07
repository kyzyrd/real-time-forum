import { describe, it, expect, vi, beforeEach } from 'vitest';
import { PostsView } from '../views/PostsView.js';
import { API } from '../api.js';

import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');

describe('PostsView.js', () => {
    let view;

    beforeEach(() => {
        TestUtils.setupContainer();
        view = new PostsView();

        // Mock window.location
        vi.stubGlobal('location', {
            search: '',
            pathname: '/posts'
        });
    });

    it('renders posts successfully', async () => {
        const mockData = {
            posts: [{ id: 1, title: 'Test Post', username: 'user1', likes: 10, dislikes: 2 }],
            categories: [{ id: 1, name: 'General' }]
        };
        TestUtils.mockAPIResponse(API, 'getPosts', mockData);

        const result = await view.render();
        expect(result.element.innerHTML).toContain('Test Post');
        expect(result.element.innerHTML).toContain('user1');
    });

    it('handles error during render', async () => {
        TestUtils.mockAPIError(API, 'getPosts', 'Network error');

        const result = await view.render();
        expect(result.element.innerHTML).toContain('Failed to load posts: Network error');
    });
});
