import { API } from '../api.js';
import { escapeHTML } from '../utils.js';

export const ModeratorRequestView = {
    async render() {
        const container = document.createElement('div');
        container.className = 'moderator-request-container';

        container.innerHTML = `
            <h2>Apply for Moderator Status</h2>
            <div class="hn-form-explanation">
                <p>Moderators help keep the community clean by:</p>
                <ul>
                    <li>Approving or rejecting new posts and comments</li>
                    <li>Resolving user reports about inappropriate content</li>
                    <li>Maintaining the quality and tone of discussions</li>
                </ul>
                <p>Your request will be reviewed by an administrator.</p>
            </div>

            <form id="mod-request-form" class="hn-form">
                <div id="request-error" class="error-msg"></div>
                <div id="request-success" class="success-msg hidden">Request submitted successfully!</div>

                <div class="form-actions">
                    <button type="submit" class="button primary-button">Submit Application</button>
                    <a href="/" class="button" data-link>Back to Home</a>
                </div>
            </form>
        `;

        container.querySelector('#mod-request-form').onsubmit = async (e) => {
            e.preventDefault();
            const errorDiv = container.querySelector('#request-error');
            const successDiv = container.querySelector('#request-success');
            errorDiv.textContent = '';
            successDiv.classList.add('hidden');

            try {
                await API.requestModerator();
                successDiv.classList.remove('hidden');
                e.target.querySelector('button').disabled = true;
            } catch (err) {
                errorDiv.textContent = err.message;
            }
        };

        return { element: container };
    }
};
