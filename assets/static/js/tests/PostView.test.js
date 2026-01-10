import { describe, it, expect, vi, beforeEach } from 'vitest';
import { PostView } from '../views/PostView.js';
import { API } from '../api.js';
import { state } from '../state.js';
import { Toast } from '../components/Toast.js';
import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');
vi.mock('../state.js');
vi.mock('../components/Toast.js');

describe('PostView.js', () => {
    let view;
    let container;

    beforeEach(() => {
        container = TestUtils.setupContainer();
        view = new PostView();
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
        TestUtils.mockAPIResponse(API, 'getPost', {
            post: { id: 123, title: 'T', body: 'B', username: 'A', likes: 10, dislikes: 5, user_like: 0 },
            comments: []
        });

        const result = await view.render('123');
        const upvoteBtn = result.element.querySelector('.vote-button.upvote');

        const dispatchSpy = vi.spyOn(window, 'dispatchEvent');

        TestUtils.mockAPIResponse(API, 'vote', { likes: 11, dislikes: 5, user_like: 1 });
        upvoteBtn.click();

        await vi.waitFor(() => {
            expect(API.vote).toHaveBeenCalledWith("123", 'post', 1);
            expect(dispatchSpy).toHaveBeenCalledWith(expect.objectContaining({ type: 'popstate' }));
        });
    });

    it('handles comment submission', async () => {
        API.getPost.mockResolvedValue({
            post: { id: 123, title: 'T', body: 'B', username: 'A', likes: 0, dislikes: 0, user_like: 0 },
            comments: []
        });
        API.createComment = vi.fn().mockResolvedValue({ id: 999, body: 'New comment' });

        const result = await view.render('123');
        const form = result.element.querySelector('#comment-form');
        const textarea = form.querySelector('textarea');

        textarea.value = 'New comment content';
        form.dispatchEvent(new Event('submit'));

        await vi.waitFor(() => {
            expect(API.createComment).toHaveBeenCalledWith({
                post_id: 123,
                body: 'New comment content'
            });
        });
    });

    it('renders error on fetch failure', async () => {
        API.getPost.mockRejectedValue(new Error('Post not found'));

        const result = await view.render('404');
        expect(result.element.innerHTML).toContain('Failed to load post: Post not found');
    });

    it('handles reply functionality', async () => {
        const mockPost = { id: 123, title: 'T', body: 'B', username: 'A', likes: 0, dislikes: 0, user_like: 0 };
        const mockComments = [
            { id: 1, body: 'C1', username: 'u2', likes: 0, dislikes: 0, user_like: 0, replies: [] }
        ];
        TestUtils.mockAPIResponse(API, 'getPost', { post: mockPost, comments: mockComments });
        TestUtils.mockAuthState(state, { id: 99, username: 'tester' });

        const result = await view.render('123');
        const replyLink = result.element.querySelector('.reply-link');
        replyLink.click();

        expect(result.element.querySelector('.reply-form')).not.toBeNull();

        const replyForm = result.element.querySelector('.reply-form');
        replyForm.querySelector('textarea').value = 'My reply';

        API.createComment.mockResolvedValue({ id: 2, body: 'My reply' });
        const dispatchSpy = vi.spyOn(window, 'dispatchEvent');

        replyForm.dispatchEvent(new Event('submit'));

        await vi.waitFor(() => {
            expect(API.createComment).toHaveBeenCalledWith(expect.objectContaining({
                parent_id: 1,
                body: 'My reply'
            }));
            expect(dispatchSpy).toHaveBeenCalledWith(expect.any(Event));
        });
    });

    it('renders deep recursive comments', async () => {
        const mockPost = { id: 123, title: 'T', body: 'B', username: 'A', likes: 0, dislikes: 0, user_like: 0 };
        const mockComments = [
            {
                id: 1, body: 'C1', username: 'u2', likes: 0, dislikes: 0, user_like: 0,
                replies: [{
                    id: 2, body: 'R1', username: 'u3', likes: 0, dislikes: 0, user_like: 0,
                    replies: [{ id: 3, body: 'R2', username: 'u4', likes: 0, dislikes: 0, user_like: 0, replies: [] }]
                }]
            }
        ];
        API.getPost.mockResolvedValue({ post: mockPost, comments: mockComments });

        const result = await view.render('123');
        expect(result.element.innerHTML).toContain('C1');
        expect(result.element.innerHTML).toContain('R1');
        expect(result.element.innerHTML).toContain('R2');
        expect(result.element.querySelectorAll('.comment-replies').length).toBe(2);
    });

    it('renders post image if present', async () => {
        const mockPost = {
            id: 123, title: 'T', body: 'B', username: 'A', likes: 0, dislikes: 0, user_like: 0,
            image_url: '/uploads/test.jpg'
        };
        API.getPost.mockResolvedValue({ post: mockPost, comments: [] });

        const result = await view.render('123');
        const img = result.element.querySelector('.post-detail-image');
        expect(img).not.toBeNull();
        expect(img.getAttribute('src')).toBe('/uploads/test.jpg');
    });

    it('shows edit/delete only for authorized users', async () => {
        const mockPost = { id: 123, title: 'T', body: 'B', username: 'A', user_id: 10, likes: 0, dislikes: 0, user_like: 0 };
        API.getPost.mockResolvedValue({ post: mockPost, comments: [] });

        // Case 1: Anonymous
        TestUtils.mockAuthState(state, null);
        let result = await view.render('123');
        expect(result.element.querySelector('.delete-post')).toBeNull();

        // Case 2: Different user
        TestUtils.mockAuthState(state, { id: 11, role: 'user' });
        result = await view.render('123');
        expect(result.element.querySelector('.delete-post')).toBeNull();

        // Case 3: Owner
        TestUtils.mockAuthState(state, { id: 10, role: 'user' });
        result = await view.render('123');
        expect(result.element.querySelector('.delete-post')).not.toBeNull();

        // Case 4: Admin
        TestUtils.mockAuthState(state, { id: 99, role: 'admin' });
        result = await view.render('123');
        expect(result.element.querySelector('.delete-post')).not.toBeNull();
    });

    it('shows toast on comment submission failure', async () => {
        API.getPost.mockResolvedValue({
            post: { id: 123, title: 'T', body: 'B', username: 'A', likes: 0, dislikes: 0, user_like: 0 },
            comments: []
        });
        API.createComment.mockRejectedValue(new Error('Unauthorized'));

        const result = await view.render('123');
        const form = result.element.querySelector('#comment-form');
        const textarea = form.querySelector('textarea');

        textarea.value = 'Failed comment';
        await form.dispatchEvent(new Event('submit'));

        await vi.waitFor(() => {
            expect(Toast.show).toHaveBeenCalledWith('Unauthorized', 'error');
        });
    });

    it('toggles reply form on second click', async () => {
        const mockPost = { id: 123, title: 'T', body: 'B', username: 'A', likes: 0, dislikes: 0, user_like: 0 };
        const mockComments = [{ id: 1, body: 'C1', username: 'u2', likes: 0, dislikes: 0, user_like: 0, replies: [] }];
        API.getPost.mockResolvedValue({ post: mockPost, comments: mockComments });
        TestUtils.mockAuthState(state, { id: 99 });

        const result = await view.render('123');
        const replyLink = result.element.querySelector('.reply-link');

        // First click: opens
        replyLink.click();
        expect(result.element.querySelector('.reply-form')).not.toBeNull();

        // Second click: closes
        replyLink.click();
        expect(result.element.querySelector('.reply-form')).toBeNull();
    });
});
