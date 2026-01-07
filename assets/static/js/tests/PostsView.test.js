import { describe, it, expect, vi, beforeEach } from 'vitest';
import { PostsView } from '../views/PostsView.js';
import { API } from '../api.js';

vi.mock('../api.js', () => ({
    API: {
        getPosts: vi.fn()
    }
}));

describe('PostsView.js', () => {
    let view;

    beforeEach(() => {
        document.body.innerHTML = '<div id="main-content"></div>';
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
        API.getPosts.mockResolvedValue(mockData);

        const result = await view.render();
        expect(result.element.innerHTML).toContain('Test Post');
        expect(result.element.innerHTML).toContain('user1');
    });

    it('handles error during render', async () => {
        API.getPosts.mockRejectedValue(new Error('Network error'));

        const result = await view.render();
        expect(result.element.innerHTML).toContain('Failed to load posts: Network error');
    });
});
