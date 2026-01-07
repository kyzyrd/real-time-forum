import { describe, it, expect, beforeEach, vi } from 'vitest';
import { Toast } from '../components/Toast.js';

describe('Toast.js', () => {
    beforeEach(() => {
        document.body.innerHTML = '';
        vi.useFakeTimers();
    });

    it('show creates a toast element', () => {
        Toast.show('Test Message', 'success');
        const toast = document.querySelector('.toast');
        expect(toast).not.toBeNull();
        expect(toast.textContent).toContain('Test Message');
        expect(toast.className).toContain('toast-success');
    });

    it('toast disappears after delay', () => {
        const spy = vi.spyOn(Toast, 'remove').mockImplementation((toast) => {
            if (toast.parentNode) {
                toast.parentNode.removeChild(toast);
            }
        });

        Toast.show('Test Message');
        let toast = document.querySelector('.toast');
        expect(toast).not.toBeNull();

        vi.advanceTimersByTime(5100);
        toast = document.querySelector('.toast');
        expect(toast).toBeNull();
        expect(spy).toHaveBeenCalled();
    });
});
