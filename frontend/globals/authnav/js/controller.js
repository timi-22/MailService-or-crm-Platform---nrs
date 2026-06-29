/* ============================================================
   authnav/js/controller.js  —  NRS Campaign Tool chrome controller
   Injects the top bar + side rail, renders nav/launcher, gates
   admin sections on the server-authoritative profile, and persists
   the collapsed rail. The bar's hamburger collapses the rail on
   desktop and opens the drawer on mobile. Skips /login.
   ============================================================ */
'use strict';

const AuthNavController = (() => {

    const COLLAPSE_KEY = 'ms-panel-collapsed';

    function init() {
        AuthNavView.injectTopBar(AuthNavModel.WORKSPACE_URL);
        AuthNavView.injectPanel();
        AuthNavView.renderNav(AuthNavModel.MAIN_NAV, AuthNavModel.ADMIN_NAV);
        AuthNavView.renderApps(AuthNavModel.MAIN_NAV, AuthNavModel.ADMIN_NAV);
        AuthNavView.markActive(window.location.pathname);
        AuthNavView.applyCollapsed(localStorage.getItem(COLLAPSE_KEY) === '1');
        AuthNavView.attachScrollShadow();
        _bindEvents();
        _loadProfile();
    }

    async function _loadProfile() {
        const p = await AuthNavModel.fetchProfile();
        AuthNavView.renderUser(p);
        AuthNavView.setAdminVisible(p.is_superadmin);
    }

    function _bindEvents() {
        // One hamburger, two jobs: drawer on mobile, icon-rail on desktop.
        AuthNavView.bindMenu(() => {
            if (AuthNavView.isMobile()) {
                AuthNavView.isMobileOpen() ? AuthNavView.closeMobile() : AuthNavView.openMobile();
            } else {
                const collapsed = AuthNavView.toggleCollapsed();
                localStorage.setItem(COLLAPSE_KEY, collapsed ? '1' : '0');
            }
        });

        // Workspace launcher.
        AuthNavView.bindAppsBtn(() => AuthNavView.toggleDropdown());
        AuthNavView.bindOutsideClick(() => AuthNavView.closeDropdown());

        // Mobile drawer dismissal.
        AuthNavView.bindBackdrop(() => AuthNavView.closeMobile());
        AuthNavView.bindNavClick(() => AuthNavView.closeMobile());

        // Escape closes whatever is open.
        AuthNavView.bindEscape(() => {
            AuthNavView.closeDropdown();
            AuthNavView.closeMobile();
        });

        // AuthManager.logout() clears the session and redirects to /login itself.
        AuthNavView.bindLogout(async () => {
            if (window.ToastManager) ToastManager.info('Signing you out…', 1200);
            await AuthNavModel.logout();
        });
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', () => {
    if (window.location.pathname.startsWith('/login')) return;
    AuthNavController.init();
});

window.AuthNavController = AuthNavController;
