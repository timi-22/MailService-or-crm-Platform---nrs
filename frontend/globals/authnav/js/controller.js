/* ============================================================
   authnav/js/controller.js  —  E-mailing Client authnav controller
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
        // Apps button → toggle apps dropdown
        AuthNavView.bindAppsBtn((appsDd, appsBtn) => {
            const wasOpen = AuthNavView.isDropdownOpen(appsDd);
            AuthNavView.closeAll();
            if (!wasOpen) AuthNavView.openDropdown(appsDd, appsBtn);
        });

        // Logout. AuthManager.logout() clears the session and redirects to /login
        // itself, so we surface a brief notice and delegate — no return-value
        // branching (the old code checked a value logout() never returns, which
        // made it always flash a spurious "Logout failed" error).
        AuthNavView.bindLogout(async () => {
            if (window.ToastManager) ToastManager.info('Signing you out…', 1200);
            await AuthNavModel.logout();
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