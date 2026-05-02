/* ============================================================
   authnav/js/controller.js  —  MailService authnav controller
   Wires AuthNavModel ↔ AuthNavView.
   Self-initialises on DOMContentLoaded.
   ============================================================ */

'use strict';

const AuthNavController = (() => {

    async function init() {
        // Render apps grid immediately (static data, no API needed)
        AuthNavView.renderApps(AuthNavModel.getApps());

        // Show loading state while fetching profile
        AuthNavView.showUserLoading();

        // Fetch profile from API (falls back to dummy automatically)
        const profile = await AuthNavModel.fetchProfile();
        AuthNavView.renderUserInfo(profile.name, profile.email);

        // Attach scroll shadow to nav
        AuthNavView.attachScrollShadow();

        _bindEvents();
    }

    function _bindEvents() {
        // Apps button  → toggle apps dropdown, close profile dropdown
        AuthNavView.bindAppsBtn((appsDd, appsBtn, profileDd, profileBtn) => {
            const wasOpen = AuthNavView.isDropdownOpen(appsDd);
            AuthNavView.closeAll();
            if (!wasOpen) AuthNavView.openDropdown(appsDd, appsBtn);
        });

        // Profile button → toggle profile dropdown, close apps dropdown
        AuthNavView.bindProfileBtn((profileDd, profileBtn, appsDd, appsBtn) => {
            const wasOpen = AuthNavView.isDropdownOpen(profileDd);
            AuthNavView.closeAll();
            if (!wasOpen) AuthNavView.openDropdown(profileDd, profileBtn);
        });

        // Logout
        AuthNavView.bindLogout(async () => {
            const ok = await AuthNavModel.logout();
            if (ok) {
                // Show brief toast then redirect
                if (window.ToastManager) {
                    ToastManager.info('Signing you out…', 1200);
                }
                setTimeout(() => AuthNavView.navigateTo('/login'), 900);
            } else {
                if (window.ToastManager) {
                    ToastManager.error('Logout failed. Please try again.');
                }
            }
        });

        // Close all dropdowns when clicking outside
        AuthNavView.bindOutsideClick(() => AuthNavView.closeAll());

        // Close all dropdowns on Escape
        AuthNavView.bindEscapeKey(() => AuthNavView.closeAll());
    }

    return { init };
})();

/* ── Boot ────────────────────────────────────────────────────────────── */
document.addEventListener('DOMContentLoaded', () => {
    // Guard: only boot if the nav is actually on this page
    if (document.getElementById('ms-nav')) {
        AuthNavController.init();
    }
});

window.AuthNavController = AuthNavController;