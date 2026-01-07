import { describe, it, expect, vi, beforeEach } from 'vitest';
import { ModeratorRequestView } from '../views/ModeratorRequestView.js';
import { API } from '../api.js';

import { TestUtils } from './TestUtils.js';

vi.mock('../api.js');

describe('ModeratorRequestView.js', () => {
    beforeEach(() => {
        TestUtils.setupContainer();
        vi.clearAllMocks();
    });

    it('renders the request form', async () => {
        const { element } = await ModeratorRequestView.render();
        expect(element.querySelector('#mod-request-form')).not.toBeNull();
        expect(element.innerHTML).toContain('Apply for Moderator Status');
    });

    it('handles successful submission', async () => {
        TestUtils.mockAPIResponse(API, 'requestModerator', { success: true });
        const { element } = await ModeratorRequestView.render();
        const submitBtn = element.querySelector('#mod-request-form button');
        const successDiv = element.querySelector('#request-success');

        TestUtils.submitForm(element, '#mod-request-form', {});

        await vi.waitFor(() => {
            expect(API.requestModerator).toHaveBeenCalled();
            expect(successDiv.classList.contains('hidden')).toBe(false);
            expect(submitBtn.disabled).toBe(true);
        });
    });

    it('handles submission error', async () => {
        TestUtils.mockAPIError(API, 'requestModerator', 'Already requested');
        const { element } = await ModeratorRequestView.render();
        const errorDiv = element.querySelector('#request-error');

        TestUtils.submitForm(element, '#mod-request-form', {});

        await vi.waitFor(() => {
            expect(errorDiv.textContent).toBe('Already requested');
        });
    });
});
