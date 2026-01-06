import { API } from '../api.js';
import { state } from '../state.js';
import { escapeHTML } from '../utils.js';

export default class ProfileView {
    setTitle(title) {
        document.title = title;
    }

    async render() {
        this.setTitle('User Profile');
        const user = state.user;
        const container = document.createElement('div');
        container.className = 'content-container';

        if (!user) {
            container.innerHTML = `
                <div class="error-container">
                    <h2>Unauthorized</h2>
                    <p>Please log in to view your profile.</p>
                    <a href="/login" data-link class="btn btn-primary">Login</a>
                </div>
            `;
            return { element: container };
        }

        container.innerHTML = `
            <div class="form-card">
                <h2>Your Profile</h2>
                <form id="profile-form" class="auth-form">
                    <div class="form-group">
                        <label for="username">Username (Read-only)</label>
                        <input type="text" id="username" value="${escapeHTML(user.username)}" readonly class="readonly-input">
                    </div>
                    <div class="form-group">
                        <label for="email">Email</label>
                        <input type="email" id="email" name="email" value="${escapeHTML(user.email)}" required>
                    </div>
                    <div class="form-group">
                        <label for="first_name">First Name</label>
                        <input type="text" id="first_name" name="first_name" value="${escapeHTML(user.first_name || '')}">
                    </div>
                    <div class="form-group">
                        <label for="last_name">Last Name</label>
                        <input type="text" id="last_name" name="last_name" value="${escapeHTML(user.last_name || '')}">
                    </div>
                    <div class="form-group">
                        <label for="age">Age</label>
                        <input type="number" id="age" name="age" value="${user.age || ''}" min="0">
                    </div>
                    <div class="form-group">
                        <label for="gender">Gender</label>
                        <select id="gender" name="gender">
                            <option value="">Select Gender</option>
                            <option value="male" ${user.gender === 'male' ? 'selected' : ''}>Male</option>
                            <option value="female" ${user.gender === 'female' ? 'selected' : ''}>Female</option>
                            <option value="other" ${user.gender === 'other' ? 'selected' : ''}>Other</option>
                        </select>
                    </div>
                    <hr class="form-divider">
                    <h3>Change Password (Optional)</h3>
                    <div class="form-group">
                        <label for="password">New Password</label>
                        <input type="password" id="password" name="password" placeholder="Leave blank to keep current password">
                    </div>
                    <div class="form-group">
                        <label for="confirm_password">Confirm New Password</label>
                        <input type="password" id="confirm_password" placeholder="Confirm new password">
                    </div>
                    <div id="profile-error" class="error-message hidden"></div>
                    <div id="profile-success" class="success-message hidden">Profile updated successfully!</div>
                    <button type="submit" class="btn btn-primary btn-block">Update Profile</button>
                </form>
            </div>
        `;

        this.attachEvents(container);
        return { element: container };
    }

    attachEvents(container) {
        const form = container.querySelector('#profile-form');
        if (!form) return;

        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            const errorEl = container.querySelector('#profile-error');
            const successEl = container.querySelector('#profile-success');
            errorEl.classList.add('hidden');
            successEl.classList.add('hidden');

            const formData = new FormData(form);
            const data = Object.fromEntries(formData.entries());

            // Ensure age is an integer (default to 0 if empty or NaN)
            data.age = parseInt(data.age) || 0;

            const password = form.querySelector('#password').value;
            const confirmPassword = form.querySelector('#confirm_password').value;

            if (password && password !== confirmPassword) {
                errorEl.textContent = 'Passwords do not match';
                errorEl.classList.remove('hidden');
                return;
            }

            try {
                const updatedUser = await API.updateProfile(data);
                state.user = updatedUser;
                state.notify();
                successEl.classList.remove('hidden');
                form.querySelector('#password').value = '';
                form.querySelector('#confirm_password').value = '';
            } catch (err) {
                errorEl.textContent = err.message;
                errorEl.classList.remove('hidden');
            }
        });
    }
}
