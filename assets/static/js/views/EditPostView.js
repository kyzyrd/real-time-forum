import { API } from '../api.js';
import { escapeHTML } from '../utils.js';

export const EditPostView = {
    async render(id) {
        const container = document.createElement('div');
        container.className = 'edit-post-container';

        try {
            const data = await API.getPostEdit(id);
            const { post, categories, selected_categories } = data;

            container.innerHTML = `
                <h2>edit post</h2>
                <form id="edit-post-form" class="hn-form">
                    <div id="edit-error" class="error-msg"></div>

                    <div class="form-group">
                        <label for="title">title:</label>
                        <input type="text" name="title" id="title" required maxlength="100" class="form-input" value="${escapeHTML(post.title)}">
                    </div>

                    <div class="form-group">
                        <label for="body">body:</label>
                        <textarea name="body" id="body" required maxlength="5000" class="form-input" rows="8">${escapeHTML(post.body)}</textarea>
                    </div>

                    <div class="form-group">
                        <label>categories:</label>
                        <div class="category-list-scroll create-post-categories">
                            ${categories.map(c => `
                                <label class="checkbox-label">
                                    <input type="checkbox" name="category_ids" value="${c.id}" ${selected_categories[c.id] ? 'checked' : ''}>
                                    ${escapeHTML(c.name)}
                                </label>
                            `).join('')}
                        </div>
                    </div>

                    <div class="form-actions">
                        <button type="submit" class="button primary-button">Update Post</button>
                        <a href="/posts/${post.id}" class="button" data-link>Cancel</a>
                    </div>
                </form>
            `;

            container.querySelector('#edit-post-form').onsubmit = async (e) => {
                e.preventDefault();
                const form = e.target;
                const formData = new FormData(form);
                const data = {
                    title: formData.get('title'),
                    body: formData.get('body'),
                    category_ids: formData.getAll('category_ids')
                };

                try {
                    await API.updatePost(id, data);
                    window.location.href = `/posts/${id}`;
                } catch (err) {
                    container.querySelector('#edit-error').textContent = err.message;
                }
            };

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load post for editing: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    }
};
