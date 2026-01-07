import { API } from '../api.js';
import { state } from '../state.js';
import { escapeHTML, formatDate } from '../utils.js';
import { BaseView } from './BaseView.js';

export class PostsView extends BaseView {
    async render() {
        this.setTitle('Home');
        const container = document.createElement('div');
        container.className = 'posts-container';

        const urlParams = new URLSearchParams(window.location.search);
        const activeFilter = urlParams.get('filter') || 'all';
        const selectedCategories = urlParams.getAll('category').map(Number);

        const getFilterUrl = (f) => {
            const p = new URLSearchParams(window.location.search);
            p.set('filter', f);
            return `/posts?${p.toString()}`;
        };

        try {
            const data = await API.getPosts({ filter: activeFilter, category: selectedCategories });

            container.innerHTML = `
                <div class="posts-layout">
                    <aside class="posts-sidebar">
                        <section class="sidebar-section">
                            <h3>filters</h3>
                            <ul class="filter-links">
                                <li><a href="${getFilterUrl('all')}" class="${activeFilter === 'all' ? 'active' : ''}" data-link>all posts</a></li>
                                ${state.user ? `
                                    <li><a href="${getFilterUrl('created')}" class="${activeFilter === 'created' ? 'active' : ''}" data-link>my posts</a></li>
                                    <li><a href="${getFilterUrl('liked')}" class="${activeFilter === 'liked' ? 'active' : ''}" data-link>liked posts</a></li>
                                ` : ''}
                            </ul>
                        </section>

                        <section class="sidebar-section">
                            <div class="sidebar-header">
                                <h3>categories</h3>
                                <button type="submit" form="category-filter-form" class="button secondary-button filter-apply-btn-mini">apply</button>
                            </div>
                            <form id="category-filter-form" class="category-filter-form">
                                <div class="category-list-scroll">
                                    ${data.categories.map(c => `
                                        <label class="checkbox-label">
                                            <input type="checkbox" name="categories" value="${c.id}" ${selectedCategories.includes(c.id) ? 'checked' : ''}>
                                            ${escapeHTML(c.name)}
                                        </label>
                                    `).join('')}
                                </div>
                            </form>
                        </section>
                    </aside>

                    <main class="posts-main">
                        <div class="top-row">
                            <h2>${activeFilter === 'all' ? 'all posts' : activeFilter === 'created' ? 'my posts' : 'liked posts'}</h2>
                        </div>

                        <div class="post-list-container">
                            ${data.posts.map((post, index) => `
                                <div class="post-item">
                                    <div class="post-rank">${index + 1}.</div>
                                    ${BaseView.renderVoteButtons(post.id, 'post', post.user_like)}
                                    <div class="post-content">
                                        <div class="title-row">
                                            ${post.image_url ? `<img src="${post.image_url}" alt="thumbnail" class="post-thumbnail">` : ''}
                                            <a href="/posts/${post.id}" class="post-title" data-link>${escapeHTML(post.title)}</a>
                                        </div>
                                        <div class="post-meta">
                                            ${post.likes - post.dislikes} points by 
                                            <span class="author">${escapeHTML(post.username)}</span> 
                                            <span class="age">${formatDate(post.created_at)}</span>
                                            ${post.categories ? post.categories.map(c => `<span class="category-tag">${escapeHTML(c.name)}</span>`).join('') : ''}
                                        </div>
                                    </div>
                                </div>
                            `).join('')}
                            ${data.posts.length === 0 ? '<p class="none-text">No posts found.</p>' : ''}
                        </div>
                    </main>
                </div>
            `;

            BaseView.bindVoteEvents(container);

            container.querySelector('#category-filter-form').onsubmit = (e) => {
                e.preventDefault();
                const formData = new FormData(e.target);
                const categories = formData.getAll('categories');
                const params = new URLSearchParams(window.location.search);
                params.delete('category');
                categories.forEach(c => params.append('category', c));
                window.history.pushState({}, '', `${window.location.pathname}?${params.toString()}`);
                window.dispatchEvent(new Event('popstate'));
            };

        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load posts: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    }
}
