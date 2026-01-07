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
    },

    mockAuthState(stateObj, user = null) {
        stateObj.user = user;
        if (user) {
            stateObj.user.role = user.role || 'user';
        }
    },

    mockAPIResponse(mockObj, method, data) {
        if (mockObj[method]) {
            mockObj[method].mockResolvedValue(data);
        } else {
            mockObj[method] = vi.fn().mockResolvedValue(data);
        }
    },

    mockAPIError(mockObj, method, message = 'Error') {
        if (mockObj[method]) {
            mockObj[method].mockRejectedValue(new Error(message));
        } else {
            mockObj[method] = vi.fn().mockRejectedValue(new Error(message));
        }
    },

    submitForm(container, selector, fields) {
        const form = container.querySelector(selector);
        Object.entries(fields).forEach(([name, value]) => {
            const el = form.querySelector(`[name="${name}"], #${name}`);
            if (el) el.value = value;
        });
        form.dispatchEvent(new Event('submit'));
    }
};
