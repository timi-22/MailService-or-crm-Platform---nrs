/* login/js/controller.js — MailService */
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
    }

    return { init };
})();

window.LoginController = LoginController;

document.addEventListener('DOMContentLoaded', function () {
    LoginController.init();
});