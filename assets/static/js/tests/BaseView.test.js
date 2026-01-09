import { describe, it, expect, vi, beforeEach } from 'vitest';
import { BaseView } from '../views/BaseView.js';
import { TestUtils } from './TestUtils.js';
import { API } from '../api.js';
import { ReportModal } from '../components/ReportModal.js';

vi.mock('../api.js', () => ({
    API: {
        vote: vi.fn(),
        deletePost: vi.fn(),
        reportContent: vi.fn()
    }
}));

vi.mock('../components/ReportModal.js', () => ({
    ReportModal: {
        show: vi.fn()
    }
}));

describe('BaseView.js', () => {
    let container;

    beforeEach(() => {
        container = TestUtils.setupContainer();
        vi.clearAllMocks();
    });

    it('setTitle updates document title', () => {
        const view = new BaseView();
        view.setTitle('Test Page');
        expect(document.title).toBe('Test Page');
    });

    it('renderError shows error message', () => {
        container.innerHTML = '<div class="error-box hidden"></div>';
        const view = new BaseView();
        view.renderError(container, '.error-box', 'Ops!');
        const errorEl = container.querySelector('.error-box');
        expect(errorEl.textContent).toBe('Ops!');
        expect(errorEl.classList.contains('hidden')).toBe(false);
    });

    it('renderVoteButtons returns correct HTML', () => {
        const html = BaseView.renderVoteButtons(1, 'post', 1);
        expect(html).toContain('data-id="1"');
        expect(html).toContain('data-type="post"');
        expect(html).toContain('vote-button upvote active');
    });

    it('bindVoteEvents calls API.vote', async () => {
        container.innerHTML = BaseView.renderVoteButtons(1, 'post', 0);
        BaseView.bindVoteEvents(container);

        const upBtn = container.querySelector('.vote-button.upvote');
        await upBtn.click();

        expect(API.vote).toHaveBeenCalledWith("1", "post", 1);
    });

    it('bindDeleteEvents handles confirmation and API call', async () => {
        container.innerHTML = '<button id="del" data-id="10">Delete</button>';
        vi.stubGlobal('confirm', vi.fn().mockReturnValue(true));

        BaseView.bindDeleteEvents(container, '#del', API.deletePost, 'Sure?');

        const delBtn = container.querySelector('#del');
        await delBtn.click();

        expect(API.deletePost).toHaveBeenCalledWith("10");
    });

    it('bindReportEvents handles ReportModal and API call', async () => {
        container.innerHTML = '<button id="rep" data-id="20" data-type="post">Report</button>';

        // Mock ReportModal.show to return reason and description
        ReportModal.show.mockResolvedValue({
            reason: 'irrelevant',
            description: 'extra info'
        });

        BaseView.bindReportEvents(container, '#rep');

        const repBtn = container.querySelector('#rep');
        await repBtn.click();

        expect(ReportModal.show).toHaveBeenCalledWith("20", "post");
        expect(API.reportContent).toHaveBeenCalledWith("20", "post", "irrelevant", "extra info");
    });
});
