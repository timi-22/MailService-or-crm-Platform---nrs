/* login/js/controller.js — E-mailing Client */
'use strict';

const LoginController = (() => {

    function init() {
        // 1. If backend redirected back with tokens in URL params — save and go
        if (LoginModel.handleCallbackParams()) {
            window.location.replace('/');
            return;
        }

        // 2. Already logged in — go straight to dashboard
        if (AuthManager.isAuthenticated()) {
            window.location.replace('/');
            return;
        }

        // 3. Show error from IdP if any
        const p   = new URLSearchParams(window.location.search);
        const err = p.get('error');

        LoginView.renderLogin(err ? (p.get('error_description') || 'Sign-in failed. Please try again.') : null);
        _bindDevLogin();
    }

    // Wires the "Skip sign-in — Test user" button: calls the dev-login model,
    // then routes to the dashboard on success (mirroring the SSO callback path).
    function _bindDevLogin() {
        const btn = document.getElementById('dev-login-btn');
        if (!btn) return;
        btn.addEventListener('click', async () => {
            const original = btn.textContent;
            btn.disabled = true;
            btn.textContent = 'Signing in…';
            try {
                await LoginModel.devLogin();
                window.location.replace('/');
            } catch (e) {
                btn.disabled = false;
                btn.textContent = original;
                if (window.ToastManager) ToastManager.error(e.message || 'Test sign-in failed.');
                else alert(e.message || 'Test sign-in failed.');
            }
        });
    }

    return { init };
})();

window.LoginController = LoginController;

document.addEventListener('DOMContentLoaded', function () {
    LoginController.init();
});