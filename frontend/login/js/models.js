/* login/js/models.js — NRS Campaign Tool */
'use strict';

const LoginModel = (() => {

    /* After SSO callback, backend redirects to /login?token=abcd&refresh=qwiue&...
       This reads those params and saves them to localStorage via AuthManager. */
    function handleCallbackParams() {
        const p = new URLSearchParams(window.location.search);
        const access  = p.get('token');
        const refresh = p.get('refresh');
        const user    = {
            id:         p.get('id')         || '',
            name:       p.get('name')        || '',
            email:      p.get('email')       || '',
            rank:       p.get('rank')        || '',
            is_head:    p.get('is_head')     || '',
            unit:       p.get('unit')        || '',
            tax_office: p.get('tax_office')  || '',
        };

        if (access) {
            AuthManager.saveTokens(access, refresh, user);
            // Clean the URL so tokens don't sit in history
            window.history.replaceState({}, '', '/login');
            return true;
        }
        return false;
    }

    /* Dev/test sign-in bypass — POSTs to the backend dev-login endpoint, which
       issues a signed access+refresh pair for a seeded test user (no WSO2, no
       cookies). role ('admin' | 'user') picks which seeded officer to sign in as;
       an empty role keeps the legacy "first seeded user" behaviour. On success the
       tokens are saved via AuthManager exactly as the SSO callback does. Throws
       with the server message on failure (e.g. disabled in production, or the
       database not yet seeded). */
    async function devLogin(role) {
        const res  = await fetch('/api/v1/auth/dev-login', {
            method:  'POST',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify({ role: role || '' }),
        });
        let json = {};
        try { json = await res.json(); } catch (_) {}
        if (!res.ok || !json.success || !json.access_token) {
            throw new Error(json.message || 'Test sign-in is unavailable.');
        }
        AuthManager.saveTokens(json.access_token, json.refresh_token, json.user || null);
        return true;
    }

    return { handleCallbackParams, devLogin };
})();

window.LoginModel = LoginModel;