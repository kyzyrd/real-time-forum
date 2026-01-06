import { API } from '../api.js';
import { state } from '../state.js';
import { escapeHTML } from '../utils.js';

class BaseAuthView {
    setTitle(title) {
        document.title = title;
    }

    renderError(container, message) {
        const errorEl = container.querySelector('#auth-error');
        if (errorEl) {
            errorEl.textContent = escapeHTML(message);
            errorEl.classList.remove('hidden');
        }
    }
}

export class LoginView extends BaseAuthView {
    async render() {
        this.setTitle('Login');
        const container = document.createElement('div');
        container.innerHTML = `
            <h2>login</h2>
            <form id="login-form">
                <label for="email">email or username:</label>
                <input type="text" name="email" id="email" class="form-input" required autofocus>
                
                <label for="password">password:</label>
                <input type="password" name="password" id="password" class="form-input" required>
                
                <button type="submit" class="button primary-button">login</button>
            </form>
            <div id="auth-error" class="error-message hidden"></div>
            
            <div class="oauth-separator">
                <span>or</span>
            </div>

            <div class="oauth-buttons">
                <a href="/auth/google/login" class="button oauth-btn google-btn">
                    <i class="fab fa-google"></i> Google
                </a>
                <a href="/auth/github/login" class="button oauth-btn github-btn">
                    <i class="fab fa-github"></i> GitHub
                </a>
            </div>
        `;

        container.querySelector('form').onsubmit = async (e) => {
            e.preventDefault();
            const formData = new FormData(e.target);
            const data = Object.fromEntries(formData);
            try {
                const user = await API.login(data.email, data.password);
                state.setUser(user);
                window.dispatchEvent(new CustomEvent('login-success'));
            } catch (err) {
                this.renderError(container, err.message);
            }
        };

        return { element: container };
    }
}

export class RegisterView extends BaseAuthView {
    async render() {
        this.setTitle('Register');
        const container = document.createElement('div');
        container.innerHTML = `
            <h2>register</h2>
            <form id="register-form">
                <label for="username">username:</label>
                <input type="text" name="username" id="username" class="form-input" required>
                
                <label for="email">email:</label>
                <input type="email" name="email" id="email" class="form-input" required>
                
                <label for="password">password:</label>
                <input type="password" name="password" id="password" class="form-input" required>

                <label for="age">age:</label>
                <input type="number" name="age" id="age" class="form-input" required>

                <label for="gender">gender:</label>
                <select name="gender" id="gender" class="form-select" required>
                    <option value="male">male</option>
                    <option value="female">female</option>
                    <option value="other">other</option>
                </select>

                <label for="first_name">first name:</label>
                <input type="text" name="first_name" id="first_name" class="form-input" required>

                <label for="last_name">last name:</label>
                <input type="text" name="last_name" id="last_name" class="form-input" required>
                
                <button type="submit" class="button primary-button">register</button>
            </form>
            <div id="auth-error" class="error-message hidden"></div>
        `;

        container.querySelector('form').onsubmit = async (e) => {
            e.preventDefault();
            const formData = new FormData(e.target);
            const data = Object.fromEntries(formData);
            data.age = parseInt(data.age) || 0;
            try {
                const user = await API.register(data);
                state.setUser(user);
                window.dispatchEvent(new CustomEvent('login-success'));
            } catch (err) {
                this.renderError(container, err.message);
            }
        };

        return { element: container };
    }
}
