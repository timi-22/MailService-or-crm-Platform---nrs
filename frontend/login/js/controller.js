/* login/js/controller.js — NRS Campaign Tool */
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

    // Wires the "Test admin" / "Test officer" bypass buttons: each calls the
    // dev-login model with its role, then routes to the dashboard on success
    // (mirroring the SSO callback path). Both buttons disable while one is busy.
    function _bindDevLogin() {
        const btns = Array.from(document.querySelectorAll('[data-dev-role]'));
        if (!btns.length) return;
        btns.forEach((btn) => {
            btn.addEventListener('click', async () => {
                const original = btn.textContent;
                btns.forEach((b) => { b.disabled = true; });
                btn.textContent = 'Signing in…';
                try {
                    await LoginModel.devLogin(btn.dataset.devRole);
                    window.location.replace('/');
                } catch (e) {
                    btns.forEach((b) => { b.disabled = false; });
                    btn.textContent = original;
                    if (window.ToastManager) ToastManager.error(e.message || 'Test sign-in failed.');
                    else alert(e.message || 'Test sign-in failed.');
                }
            });
        });
    }

    return { init };
})();

window.LoginController = LoginController;

document.addEventListener('DOMContentLoaded', function () {
    LoginController.init();
});