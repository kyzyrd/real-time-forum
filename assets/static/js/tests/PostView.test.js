import { describe, it, expect, vi, beforeEach } from 'vitest';
import { PostView } from '../views/PostView.js';
import { API } from '../api.js';
import { TestUtils } from './TestUtils.js';

vi.mock('../api.js', () => ({
    API: {
        getPost: vi.fn(),
        getPostComments: vi.fn(),
        vote: vi.fn()
    }
}));

describe('PostView.js', () => {
    let view;
    let container;

    beforeEach(() => {
        container = TestUtils.setupContainer();
        view = new PostView(); // No need to pass ID to constructor if render takes it
        vi.clearAllMocks();
    });

    it('renders post and comments', async () => {
        const mockPost = {
            id: 123,
            title: 'Single Post Title',
            body: 'Post body content',
            username: 'author1',
            likes: 5,
            dislikes: 1,
            user_like: 0
        };
        const mockComments = [
            { id: 1, body: 'Comment 1', username: 'user2', likes: 1, dislikes: 0, user_like: 0, replies: [] }
        ];

        API.getPost.mockResolvedValue({ post: mockPost, comments: mockComments });

        const result = await view.render('123');
        expect(result.element.innerHTML).toContain('Single Post Title');
        expect(result.element.innerHTML).toContain('Post body content');
        expect(result.element.innerHTML).toContain('Comment 1');
    });

    it('handles interaction events', async () => {
        API.getPost.mockResolvedValue({
            post: { id: 123, title: 'T', body: 'B', username: 'A', likes: 0, dislikes: 0, user_like: 0 },
            comments: []
        });

        const result = await view.render('123');
        const voteBtn = result.element.querySelector('.vote-button.upvote');
        expect(voteBtn).not.toBeNull();
    });
});
