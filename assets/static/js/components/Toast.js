export const Toast = {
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
            <div class="toast-content">${this.escapeHTML(message)}</div>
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
    },

    escapeHTML(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }
};
