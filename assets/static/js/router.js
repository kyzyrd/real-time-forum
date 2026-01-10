/**
 * @file router.js
 * @description Handles client-side routing, URL navigation, and dynamic route matching for the SPA.
 */

//--------------------------------------------------------------------------------------|

export class Router {
    /**
     * Initializes the router.
     * @param {Object} routes - Map of URL paths to view loader functions
     */
    constructor(routes) {
        this.routes = routes;
        this.root = document.getElementById('main-content');
        window.addEventListener('popstate', () => this.handleRoute());
        document.addEventListener('click', e => {
            const link = e.target.closest('[data-link]');
            if (link) {
                e.preventDefault();
                this.navigateTo(link.href);
            }
        });
    }

    //--------------------------------------------------------------------------------------|

    /**
     * Navigates to a specific URL and updates the view.
     * @param {string} url - The URL to navigate to
     */
    navigateTo(url) {
        history.pushState(null, null, url);
        this.handleRoute();
    }

    //--------------------------------------------------------------------------------------|

    /**
     * Resolves the current URL path to a configured route and renders the matching view.
     * Supports dynamic parameters (e.g., /posts/:id).
     */
    async handleRoute() {
        const path = window.location.pathname;
        let route = this.routes[path];

        // Cleanup previous view if it has an unmount hook
        if (this.currentView && typeof this.currentView.unmount === 'function') {
            this.currentView.unmount();
        }

        if (!route) {
            // Check for dynamic routes like /posts/:id
            for (const [rPath, rView] of Object.entries(this.routes)) {
                const regex = new RegExp('^' + rPath.replace(/:\w+/g, '(\\d+)') + '$');
                const match = path.match(regex);
                if (match) {
                    // Store the template for later execution
                    route = async () => rView(match[1]);
                    break;
                }
            }
        }

        if (!route) {
            route = this.routes['/'] || (() => '404');
        }

        const view = await route();
        this.currentView = view; // Tracker for lifecycle

        if (typeof view === 'string') {
            this.root.innerHTML = view;
        } else if (view instanceof HTMLElement) {
            this.root.innerHTML = '';
            this.root.appendChild(view);
        } else if (view && view.element) {
            // Support for views that return an object with an element and lifecycle hooks
            this.root.innerHTML = '';
            this.root.appendChild(view.element);
        }
    }
}
