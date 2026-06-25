/* ============================================================
   authnav/js/models.js  —  MailService authnav data layer
   ============================================================ */
'use strict';

const AuthNavModel = (() => {

    const APPS = [
        { id: 'dashboard',       label: 'Dashboard',       icon: '🏠', color: 'blue',   href: '/' },
        { id: 'email-addresses', label: 'Email Addresses', icon: '📧', color: 'red',    href: '/email-addresses' },
        { id: 'profile',         label: 'Profile',         icon: '👤', color: 'green',  href: '/profile' },
        { id: 'past-emails',     label: 'Past Emails',     icon: '📂', color: 'amber',  href: '/past-emails' },
        { id: 'email-deliverability', label: 'Deliverability', icon: '🚫', color: 'red', href: '/email-deliverability' },
        { id: 'recently-contacted', label: 'Recently Contacted', icon: '🕘', color: 'amber', href: '/recently-contacted' },
        { id: 'senders',         label: 'Senders',         icon: '📤', color: 'purple', href: '/senders' },
        { id: 'send-email',      label: 'Send Email',      icon: '✉️', color: 'teal',   href: '/send-email' },
        { id: 'saved-templates', label: 'Saved Templates', icon: '📋', color: 'purple', href: '/saved-templates' },
        { id: 'contacts',        label: 'Contacts',        icon: '👥', color: 'blue',   href: '/contacts' },
        { id: 'tickets',         label: 'Tickets',         icon: '🎫', color: 'amber',  href: '/tickets' },
        { id: 'messaging',       label: 'Messaging',       icon: '💬', color: 'teal',   href: '/messaging' },
        { id: 'settings',        label: 'Settings',        icon: '⚙️', color: 'green',  href: '/settings' },
    ];

    let _profile = { name: '—', email: '—' };

    async function fetchProfile() {
        try {
            const json = await AuthManager.authRequest('/api/v1/nav/profile');
            _profile = {
                name:  json.user.name  || '—',
                email: json.user.email || '—',
            };
        } catch (err) {
            console.warn('[AuthNav] Profile fetch failed, using dummy data.', err.message);
            _profile = { name: 'NIL', email: 'nil' };
        }
        return _profile;
    }

    async function logout() {
        await AuthManager.logout();
    }

    return {
        fetchProfile,
        getApps:    () => APPS,
        getProfile: () => _profile,
        logout,
    };
})();

window.AuthNavModel = AuthNavModel;