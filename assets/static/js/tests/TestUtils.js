import { vi } from 'vitest';

export const TestUtils = {
    setupContainer() {
        document.body.innerHTML = '<div id="main-content"></div>';
        const container = document.createElement('div');
        document.getElementById('main-content').appendChild(container);
        return container;
    },

    mockFetch(data, ok = true, status = 200) {
        vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
            ok,
            status,
            json: async () => data,
            text: async () => typeof data === 'string' ? data : JSON.stringify(data)
        }));
    },

    setupForm(fields = {}) {
        const form = document.createElement('form');
        Object.entries(fields).forEach(([name, value]) => {
            const input = document.createElement('input');
            input.name = name;
            input.value = value;
            form.appendChild(input);
        });
        return form;
    },

    dispatchPopstate() {
        window.dispatchEvent(new Event('popstate'));
    }
};
