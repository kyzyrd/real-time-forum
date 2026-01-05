import { API } from '../api.js';
import { escapeHTML, formatDate } from '../utils.js';
import { Toast } from '../components/Toast.js';

export const PostsView = {
    async render() {
        const container = document.createElement('div');

        try {
            const urlParams = new URLSearchParams(window.location.search);
            const selectedCategories = urlParams.getAll('categories').map(id => parseInt(id));
            const activeFilter = urlParams.get('filter') || 'all';

            const data = await API.getPosts({ categories: selectedCategories, filter: activeFilter });

            container.innerHTML = `
                <div class="posts-layout">
                    <aside class="posts-sidebar">
                        <section class="sidebar-section">
                            <h3>filters</h3>
                            <ul class="filter-links">
                                <li><a href="/" class="${activeFilter === 'all' ? 'active' : ''}" data-link>all posts</a></li>
                                <li><a href="/?filter=created" class="${activeFilter === 'created' ? 'active' : ''}" data-link>my posts</a></li>
                                <li><a href="/?filter=liked" class="${activeFilter === 'liked' ? 'active' : ''}" data-link>liked posts</a></li>
                            </ul>
                        </section>

                        <section class="sidebar-section">
                            <div class="sidebar-header-row">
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
                            <h2>${activeFilter === 'all' ? 'top posts' : activeFilter === 'created' ? 'my posts' : 'liked posts'}</h2>
                        </div>

                        <div class="post-list-container">
                            ${data.posts.map((post, index) => `
                                <div class="post-item">
                                    <div class="post-rank">${index + 1}.</div>
                                    <div class="votelink-container">
                                        <a href="#" class="vote-button upvote ${post.user_like === 1 ? 'active' : ''}" data-id="${post.id}" data-type="post" data-value="1"></a>
                                        <a href="#" class="vote-button downvote ${post.user_like === -1 ? 'active' : ''}" data-id="${post.id}" data-type="post" data-value="-1"></a>
                                    </div>
                                    <div class="post-content">
                                        <div class="title-row">
                                            ${post.image_url ? `<img src="${post.image_url}" alt="thumbnail" class="post-thumbnail">` : ''}
                                            <a href="/posts/${post.id}" class="post-title-link" data-link>${escapeHTML(post.title)}</a>
                                            <span class="sitebit">
                                                (${post.categories && post.categories.length > 0 ? post.categories.map(c => escapeHTML(c.name)).join('; ') : window.location.hostname})
                                            </span>
                                        </div>
                                        <div class="post-meta-row">
                                            <span class="score">${post.likes - post.dislikes} points</span> by <span class="author">${escapeHTML(post.username)}</span>
                                            <span class="age"><a href="/posts/${post.id}" data-link>${formatDate(post.created_at)}</a></span>
                                            <span class="separator">|</span>
                                            <a href="/posts/${post.id}" class="comments-link" data-link>discuss</a>
                                        </div>
                                    </div>
                                </div>
                            `).join('')}
                            ${data.posts.length === 0 ? '<p class="none-text">no posts found.</p>' : ''}
                        </div>
                    </main>
                </div>
            `;

            const catForm = container.querySelector('#category-filter-form');
            catForm.onsubmit = (e) => {
                e.preventDefault();
                const formData = new FormData(catForm);
                const selected = formData.getAll('categories');

                const newParams = new URLSearchParams(window.location.search);
                newParams.delete('categories');
                newParams.delete('category'); // Clear old single category filter
                selected.forEach(id => newParams.append('categories', id));

                history.pushState(null, null, `/?${newParams.toString()}`);
                window.dispatchEvent(new Event('popstate'));
            };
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
                        // Simple refresh: just re-render the view
                        window.dispatchEvent(new Event('popstate'));
                    } catch (err) {
                        Toast.show(err.message, 'error');
                    }
                };
            });
        } catch (err) {
            container.innerHTML = `<div class="error-msg">Failed to load posts: ${escapeHTML(err.message)}</div>`;
        }

        return { element: container };
    }
};
