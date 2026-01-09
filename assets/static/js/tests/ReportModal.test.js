import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { ReportModal } from '../components/ReportModal.js';

describe('ReportModal', () => {
    let modalElement;

    beforeEach(() => {
        document.body.innerHTML = '';
    });

    afterEach(() => {
        // Clean up any remaining modals
        document.querySelectorAll('.modal-overlay').forEach(el => el.remove());
    });

    it('should create modal in DOM when shown', () => {
        ReportModal.show(1, 'post');

        const modal = document.querySelector('.modal-overlay');
        expect(modal).toBeTruthy();
        expect(modal.querySelector('.report-modal')).toBeTruthy();
        expect(modal.querySelector('#report-reason')).toBeTruthy();
        expect(modal.querySelector('#report-description')).toBeTruthy();
    });

    it('should resolve with form data on submit', async () => {
        const promise = ReportModal.show(1, 'post');

        // Wait for modal to be added to DOM
        await new Promise(resolve => setTimeout(resolve, 0));

        const modal = document.querySelector('.modal-overlay');
        const form = modal.querySelector('#report-form');
        const reasonSelect = modal.querySelector('#report-reason');
        const descriptionTextarea = modal.querySelector('#report-description');

        // Fill form
        reasonSelect.value = 'irrelevant';
        descriptionTextarea.value = 'This is spam';

        // Submit form
        form.dispatchEvent(new Event('submit'));

        const result = await promise;
        expect(result.reason).toBe('irrelevant');
        expect(result.description).toBe('This is spam');
    });

    it('should reject on cancel button click', async () => {
        const promise = ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 0));

        const modal = document.querySelector('.modal-overlay');
        const cancelBtn = modal.querySelector('.cancel-report');

        cancelBtn.click();

        await expect(promise).rejects.toThrow('Report cancelled');
    });

    it('should reject on close button click', async () => {
        const promise = ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 0));

        const modal = document.querySelector('.modal-overlay');
        const closeBtn = modal.querySelector('.close-modal');

        closeBtn.click();

        await expect(promise).rejects.toThrow('Report cancelled');
    });

    it('should reject on overlay click', async () => {
        const promise = ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 0));

        const modal = document.querySelector('.modal-overlay');

        // Click on overlay (not on modal content)
        modal.dispatchEvent(new MouseEvent('click', { bubbles: true }));

        await expect(promise).rejects.toThrow('Report cancelled');
    });

    it('should not close when clicking modal content', async () => {
        const promise = ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 0));

        const modal = document.querySelector('.modal-overlay');
        const modalContent = modal.querySelector('.modal-content');

        // Click on modal content (should not close)
        modalContent.dispatchEvent(new MouseEvent('click', { bubbles: true }));

        // Modal should still be in DOM
        expect(document.querySelector('.modal-overlay')).toBeTruthy();
    });

    it('should remove modal from DOM after submit', async () => {
        const promise = ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 0));

        const form = document.querySelector('#report-form');
        const reasonSelect = document.querySelector('#report-reason');

        reasonSelect.value = 'obscene';
        form.dispatchEvent(new Event('submit'));

        await promise;

        // Modal should be removed
        expect(document.querySelector('.modal-overlay')).toBeFalsy();
    });

    it('should remove modal from DOM after cancel', async () => {
        const promise = ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 0));

        const cancelBtn = document.querySelector('.cancel-report');
        cancelBtn.click();

        try {
            await promise;
        } catch (e) {
            // Expected rejection
        }

        // Modal should be removed
        expect(document.querySelector('.modal-overlay')).toBeFalsy();
    });

    it('should handle empty description', async () => {
        const promise = ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 0));

        const form = document.querySelector('#report-form');
        const reasonSelect = document.querySelector('#report-reason');

        reasonSelect.value = 'illegal';
        // Don't fill description

        form.dispatchEvent(new Event('submit'));

        const result = await promise;
        expect(result.reason).toBe('illegal');
        expect(result.description).toBe('');
    });

    it('should focus reason select after opening', async () => {
        const focusSpy = vi.fn();

        ReportModal.show(1, 'post');

        await new Promise(resolve => setTimeout(resolve, 150));

        const reasonSelect = document.querySelector('#report-reason');

        // Check if element is focused (in JSDOM, we can check activeElement)
        expect(document.activeElement).toBe(reasonSelect);
    });
});
