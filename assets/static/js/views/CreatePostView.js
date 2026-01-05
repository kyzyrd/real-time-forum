import { API } from '../api.js';
import { escapeHTML } from '../utils.js';

export const CreatePostView = {
    async render() {
        const container = document.createElement('div');
        container.className = 'create-post-container';

        try {
            const data = await API.getCategories();
            const categories = data.categories || data;

            container.innerHTML = `
                <h2>create post</h2>
                <form id="create-post-form" class="hn-form">
                    <div class="form-group">
                        <label for="title">title:</label>
                        <input type="text" name="title" id="title" class="form-input" required maxlength="100" autofocus>
                    </div>

                    <div class="form-group">
                        <label for="body">content:</label>
                        <textarea name="body" id="body" class="form-input" required maxlength="2500" style="height: 200px;"></textarea>
                    </div>

                    <div class="form-group">
                        <label>categories:</label>
                        <div class="category-list-scroll create-post-categories">
                            ${categories.map(c => `
                                <label class="checkbox-label">
                                    <input type="checkbox" name="category_ids" value="${c.id}">
                                    ${escapeHTML(c.name)}
                                </label>
                            `).join('')}
                        </div>
                    </div>

                    <div class="form-group">
                        <label for="image">image (optional):</label>
                        <input type="file" name="image" id="image" class="form-input" accept="image/*">
                    </div>

                    <div id="create-error" class="error-msg"></div>

                    <div class="form-actions">
                        <button type="submit" class="button primary-button">submit</button>
                    </div>
                </form>
            `;

            container.querySelector('#create-post-form').onsubmit = async (e) => {
                e.preventDefault();
                const form = e.target;
                const formData = new FormData(form);

                // Validation
                const errorDiv = container.querySelector('#create-error');
                errorDiv.textContent = '';

                try {
                    const post = await API.createPost(formData);
                    // Redirect to the new post
                    // We need a way to navigate. In app.js we have the router.
                    // For now, let's use history.pushState or similar if we don't have direct access.
                    // Actually, app.js popstate listener handles history changes.
                    history.pushState(null, null, `/posts/${post.id}`);
                    window.dispatchEvent(new Event('popstate'));
                } catch (err) {
                    errorDiv.textContent = err.message;
                }
            };

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load categories: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    }
};
