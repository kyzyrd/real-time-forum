/**
 * @file ReportModal.js
 * @description Provides a reusable modal dialog for reporting inappropriate content via user reasons.
 */

//--------------------------------------------------------------------------------------|

export const ReportModal = {
    /**
     * Displays the report modal and returns a promise resolving with the report data.
     * @param {number|string} targetId - ID of the item being reported
     * @param {string} targetType - Type of item ('post' or 'comment')
     * @returns {Promise<{reason: string, description: string}>}
     */
    show(targetId, targetType) {
        return new Promise((resolve, reject) => {
            // Create modal HTML
            const modal = document.createElement('div');
            modal.className = 'modal-overlay';
            modal.innerHTML = `
                <div class="modal-content report-modal">
                    <div class="modal-header">
                        <h3>Report Content</h3>
                        <button class="close-modal" aria-label="Close">&times;</button>
                    </div>
                    <form id="report-form">
                        <div class="form-group">
                            <label for="report-reason">Reason for reporting *</label>
                            <select id="report-reason" name="reason" required>
                                <option value="">Select a reason...</option>
                                <option value="irrelevant">Irrelevant</option>
                                <option value="obscene">Obscene</option>
                                <option value="illegal">Illegal</option>
                                <option value="insulting">Insulting</option>
                            </select>
                        </div>
                        <div class="form-group">
                            <label for="report-description">Additional details (optional)</label>
                            <textarea id="report-description" name="description" rows="4" placeholder="Provide any additional context..."></textarea>
                        </div>
                        <div class="modal-actions">
                            <button type="button" class="button secondary-button cancel-report">Cancel</button>
                            <button type="submit" class="button primary-button">Submit Report</button>
                        </div>
                    </form>
                </div>
            `;

            document.body.appendChild(modal);

            const form = modal.querySelector('#report-form');
            const closeBtn = modal.querySelector('.close-modal');
            const cancelBtn = modal.querySelector('.cancel-report');

            const cleanup = () => {
                modal.remove();
            };

            const handleSubmit = (e) => {
                e.preventDefault();
                const formData = new FormData(form);
                const reason = formData.get('reason');
                const description = formData.get('description') || '';

                cleanup();
                resolve({ reason, description });
            };

            const handleCancel = () => {
                cleanup();
                reject(new Error('Report cancelled'));
            };

            form.addEventListener('submit', handleSubmit);
            closeBtn.addEventListener('click', handleCancel);
            cancelBtn.addEventListener('click', handleCancel);

            // Close on overlay click
            modal.addEventListener('click', (e) => {
                if (e.target === modal) {
                    handleCancel();
                }
            });

            // Focus first input
            setTimeout(() => {
                modal.querySelector('#report-reason').focus();
            }, 100);
        });
    }
};
