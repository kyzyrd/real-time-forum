/**
 * @file Toast.js
 * @description Provides a reusable toast notification component for feedback.
 */

//--------------------------------------------------------------------------------------|

import { escapeHTML } from '../utils.js';

export const Toast = {
    /**
     * Shows a toast notification.
     * @param {string} message - Message to display
     * @param {string} [type='info'] - Type of toast (info, success, error, warning)
     * @param {number} [duration=5000] - Duration in ms before auto-dismissal
     */
    show(message, type = 'info', duration = 5000) {
        let container = document.getElementById('toast-container');
        if (!container) {
            container = document.createElement('div');
            container.id = 'toast-container';
            document.body.appendChild(container);
        }

        const toast = document.createElement('div');
        toast.className = `toast toast-${type}`;
        toast.innerHTML = `
            <div class="toast-content">${escapeHTML(message)}</div>
            <button class="toast-close">&times;</button>
        `;

        container.appendChild(toast);

        // Add progress bar
        const progress = document.createElement('div');
        progress.className = 'toast-progress';
        toast.appendChild(progress);

        // Auto remove
        const timer = setTimeout(() => {
            this.remove(toast);
        }, duration);

        toast.querySelector('.toast-close').onclick = () => {
            clearTimeout(timer);
            this.remove(toast);
        };

        // Animation
        requestAnimationFrame(() => {
            toast.classList.add('visible');
            progress.style.transition = `width ${duration}ms linear`;
            progress.style.width = '0%';
        });
    },

    remove(toast) {
        toast.classList.remove('visible');
        toast.addEventListener('transitionend', () => {
            if (toast.parentNode) {
                toast.parentNode.removeChild(toast);
            }
        });
    }
};
