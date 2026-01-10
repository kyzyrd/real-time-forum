/**
 * @file BaseView.js
 * @description Provides a base class for Views with shared utility methods.
 * Handles common functionality like event binding, voting, and reporting.
 */

import { API } from '../api.js';
import { Toast } from '../components/Toast.js';
import { ReportModal } from '../components/ReportModal.js';

//--------------------------------------------------------------------------------------|

/**
 * BaseView provides shared utility methods for handling common event bindings
 * across different views, such as voting, deleting, and reporting content.
 */
export class BaseView {
    /**
     * Binds an event to elements matching a selector within a container.
     * @param {HTMLElement} container - The container element.
     * @param {string} selector - CSS selector for elements.
     * @param {string} eventType - The event type (e.g., 'click').
     * @param {Function} handler - The event handler.
     */
    static bindEvents(container, selector, eventType, handler) {
        container.querySelectorAll(selector).forEach(el => {
            el.addEventListener(eventType, handler);
        });
    }

    /**
     * Set the page title.
     * @param {string} title - The title to set.
     */
    setTitle(title) {
        document.title = title;
    }

    /**
     * Render an error message into a container.
     * @param {HTMLElement} container - The container element.
     * @param {string} selector - CSS selector for the error element.
     * @param {string} message - The error message.
     */
    renderError(container, selector, message) {
        const errorEl = container.querySelector(selector);
        if (errorEl) {
            errorEl.textContent = message;
            errorEl.classList.remove('hidden');
        }
    }

    /**
     * Renders standard vote buttons HTML.
     * @param {number|string} id - Target ID.
     * @param {string} type - Target type ('post' or 'comment').
     * @param {number} userLike - Current user vote (1, -1, or 0).
     * @returns {string} HTML string for vote buttons.
     */
    static renderVoteButtons(id, type, userLike) {
        return `
            <div class="votelink-container ${type === 'comment' ? 'comment-votelink' : ''}">
                <a href="#" class="vote-button upvote ${userLike === 1 ? 'active' : ''}" data-id="${id}" data-type="${type}" data-value="1" title="upvote"></a>
                <a href="#" class="vote-button downvote ${userLike === -1 ? 'active' : ''}" data-id="${id}" data-type="${type}" data-value="-1" title="downvote"></a>
            </div>
        `;
    }

    /**
     * Binds voting events to all .vote-button elements within a container.
     * @param {HTMLElement} container - The container element to scan for vote buttons.
     */
    static bindVoteEvents(container) {
        this.bindEvents(container, '.vote-button', 'click', async (e) => {
            e.preventDefault();
            const btn = e.currentTarget;
            const id = btn.dataset.id;
            const type = btn.dataset.type;
            let value = parseInt(btn.dataset.value);

            if (btn.classList.contains('active')) {
                value = 0;
            }

            try {
                await API.vote(id, type, value);
                window.dispatchEvent(new Event('popstate'));
            } catch (err) {
                Toast.show(err.message, 'error');
            }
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
        this.bindEvents(container, selector, 'click', async (e) => {
            const btn = e.currentTarget;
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
        });
    }

    /**
     * Binds report events to all matching elements within a container.
     * @param {HTMLElement} container - The container element.
     * @param {string} selector - CSS selector for report buttons.
     */
    static bindReportEvents(container, selector) {
        this.bindEvents(container, selector, 'click', async (e) => {
            const btn = e.currentTarget;
            e.preventDefault();

            try {
                const { reason, description } = await ReportModal.show(btn.dataset.id, btn.dataset.type);
                await API.reportContent(btn.dataset.id, btn.dataset.type, reason, description);
                Toast.show('Report submitted. Thank you.', 'success');
            } catch (err) {
                // User cancelled or error occurred
                if (err.message !== 'Report cancelled') {
                    Toast.show(err.message, 'error');
                }
            }
        });
    }
}
