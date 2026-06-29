/* ============================================================
   authnav/js/models.js  —  NRS Campaign Tool nav data layer
   One nav config drives BOTH chrome surfaces:
     • the top-bar Workspace launcher (colored app tiles), and
     • the collapsible side rail (section links).
   Plus the server-authoritative profile (name, email,
   is_superadmin) used to gate the admin sections in both.
   ============================================================ */
'use strict';

const AuthNavModel = (() => {

    /* Each item: { id, label, href, icon, color }.
       icon = inner SVG markup (feather-style, 24×24, stroke=currentColor);
       the view wraps it in a common <svg>. color = the launcher-tile preset
       (blue|red|green|amber|purple|teal). */
    const MAIN_NAV = [
        {
            id: 'dashboard', label: 'Dashboard', href: '/', color: 'blue',
            icon: '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/>',
        },
        {
            id: 'send', label: 'Send Campaign', href: '/send-email', color: 'teal',
            icon: '<line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/>',
        },
        {
            id: 'past', label: 'Past Campaigns', href: '/past-campaigns', color: 'amber',
            icon: '<path d="M3 12a9 9 0 1 0 3-6.7"/><polyline points="3 4 3 9 8 9"/><polyline points="12 8 12 12 15 14"/>',
        },
    ];

    /* Admin-only — rendered hidden in both surfaces, revealed once the
       profile confirms is_superadmin. The server still enforces access;
       this only hides links a non-admin can't use anyway. */
    const ADMIN_NAV = [
        {
            id: 'senders', label: 'Senders', href: '/senders', color: 'purple',
            icon: '<rect x="2" y="4" width="20" height="16" rx="2"/><polyline points="22 6 12 13 2 6"/>',
        },
        {
            id: 'users', label: 'Users', href: '/users', color: 'blue',
            icon: '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
        },
        {
            id: 'deliver', label: 'Deliverability', href: '/email-deliverability', color: 'red',
            icon: '<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/>',
        },
        {
            id: 'audit', label: 'Audit Logs', href: '/audit', color: 'green',
            icon: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><polyline points="10 9 9 9 8 9"/>',
        },
    ];

    /* The wider NRS Workspace — the launcher's footer links out to it. */
    const WORKSPACE_URL = 'https://workspace.nrs.gov.ng';

    let _profile = { name: '—', email: '—', is_superadmin: false };
    let _profilePromise = null;   // shared cache: one /nav/profile call per page load

    /* Server-authoritative profile. Carries is_superadmin (login params
       don't), so the chrome can gate admin sections from one trusted call.
       On failure, fall back to the cached login user with admin OFF.
       Cached & shared: the nav, dashboard, send-email and past-campaigns all
       gate SMS/admin visibility on is_superadmin, so they reuse ONE request. */
    function fetchProfile() {
        if (_profilePromise) return _profilePromise;
        _profilePromise = (async () => {
            try {
                const json = await AuthManager.authRequest('/api/v1/nav/profile');
                _profile = {
                    name:          json.user.name  || '—',
                    email:         json.user.email || '—',
                    is_superadmin: !!json.user.is_superadmin,
                };
            } catch (err) {
                const u = (AuthManager.getUser && AuthManager.getUser()) || {};
                _profile = {
                    name:          u.name  || '—',
                    email:         u.email || '—',
                    is_superadmin: false,
                };
            }
            return _profile;
        })();
        return _profilePromise;
    }

    return {
        MAIN_NAV,
        ADMIN_NAV,
        WORKSPACE_URL,
        fetchProfile,
        getProfile: () => _profile,
        logout:     () => AuthManager.logout(),
    };
})();

window.AuthNavModel = AuthNavModel;
