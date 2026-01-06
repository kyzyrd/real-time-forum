import { API } from '../api.js';
import { Toast } from '../components/Toast.js';

/**
 * BaseView provides shared utility methods for handling common event bindings
 * across different views, such as voting, deleting, and reporting content.
 */
export class BaseView {
    /**
     * Binds voting events to all .vote-button elements within a container.
     * @param {HTMLElement} container - The container element to scan for vote buttons.
     */
    static bindVoteEvents(container) {
        container.querySelectorAll('.vote-button').forEach(btn => {
            btn.onclick = async (e) => {
                e.preventDefault();
                const id = btn.dataset.id;
                const type = btn.dataset.type;
                let value = parseInt(btn.dataset.value);

                // Toggle logic: if already active, set value to 0 to remove vote
                if (btn.classList.contains('active')) {
                    value = 0;
                }

                try {
                    await API.vote(id, type, value);
                    // Refresh current view by triggering popstate or custom event
                    window.dispatchEvent(new Event('popstate'));
                } catch (err) {
                    Toast.show(err.message, 'error');
                }
            };
        });
    }

    /**
     * Binds delete events to all matching elements within a container.
     * @param {HTMLElement} container - The container element.
     * @param {string} selector - CSS selector for delete buttons.
     * @param {Function} deleteFn - The API function to call (e.g., API.deletePost).
     * @param {string} confirmMsg - Message to show in confirm().
     * @param {string} redirectUrl - Optional URL to redirect to after deletion.
     */
    static bindDeleteEvents(container, selector, deleteFn, confirmMsg, redirectUrl = null) {
        container.querySelectorAll(selector).forEach(btn => {
            btn.onclick = async (e) => {
                e.preventDefault();
                if (!confirm(confirmMsg)) return;
                try {
                    await deleteFn(btn.dataset.id);
                    if (redirectUrl) {
                        window.location.href = redirectUrl;
                    } else {
                        window.dispatchEvent(new Event('popstate'));
                    }
                } catch (err) {
                    Toast.show(err.message, 'error');
                }
            };
        });
    }

    /**
     * Binds report events to all matching elements within a container.
     * @param {HTMLElement} container - The container element.
     * @param {string} selector - CSS selector for report buttons.
     */
    static bindReportEvents(container, selector) {
        container.querySelectorAll(selector).forEach(btn => {
            btn.onclick = async (e) => {
                e.preventDefault();
                const reason = prompt('Reason for reporting (irrelevant, obscene, illegal, insulting):');
                if (!reason) return;
                const description = prompt('Additional details (optional):') || '';
                try {
                    await API.reportContent(btn.dataset.id, btn.dataset.type, reason, description);
                    Toast.show('Report submitted. Thank you.', 'success');
                } catch (err) {
                    Toast.show(err.message, 'error');
                }
            };
        });
    }
}
