/* ============================================================
   global.js  —  NRS Campaign Tool
   ThemeManager  +  ToastManager
   Both initialised on DOMContentLoaded and exposed on window.
   ============================================================ */

'use strict';

/* ── ThemeManager ──────────────────────────────────────────────────── */
const ThemeManager = (() => {
    let _theme = 'light';

    function _applyTheme(theme) {
        document.documentElement.setAttribute('data-theme', theme);
        _updateToggleIcons(theme);
    }

    function _updateToggleIcons(theme) {
        document.querySelectorAll('[data-theme-toggle]').forEach(btn => {
            const sun  = btn.querySelector('.th-sun');
            const moon = btn.querySelector('.th-moon');
            if (sun)  sun.style.display  = theme === 'dark' ? 'none'  : 'block';
            if (moon) moon.style.display = theme === 'dark' ? 'block' : 'none';
        });
    }

    function init() {
        _theme = localStorage.getItem('ms-theme') || 'light';
        _applyTheme(_theme);

        document.addEventListener('click', e => {
            if (e.target.closest('[data-theme-toggle]')) {
                e.preventDefault();
                toggle();
            }
        });
    }

    function toggle() {
        _theme = _theme === 'light' ? 'dark' : 'light';
        localStorage.setItem('ms-theme', _theme);
        _applyTheme(_theme);
        window.dispatchEvent(new CustomEvent('ms:themechange', { detail: { theme: _theme } }));
    }

    function getCurrent() { return _theme; }

    return { init, toggle, getCurrent };
})();


/* ── ToastManager ──────────────────────────────────────────────────── */
const ToastManager = (() => {
    let _container = null;

    const _icons = { success: '✓', error: '✗', warning: '⚠', info: 'ℹ' };

    function _ensureContainer() {
        if (_container) return;
        _container = document.getElementById('ms-toast-container');
        if (!_container) {
            _container = document.createElement('div');
            _container.id = 'ms-toast-container';
            document.body.appendChild(_container);
        }
    }

    function show(message, type = 'info', duration = 3500) {
        _ensureContainer();

        const toast = document.createElement('div');
        toast.className = `ms-toast ms-toast-${type}`;
        toast.innerHTML = `
            <span class="ms-toast-icon">${_icons[type] || _icons.info}</span>
            <span class="ms-toast-msg">${message}</span>
            <button class="ms-toast-close" aria-label="Dismiss">&times;</button>
        `;

        toast.querySelector('.ms-toast-close').addEventListener('click', () => dismiss(toast));
        _container.appendChild(toast);

        if (duration > 0) {
            setTimeout(() => dismiss(toast), duration);
        }
        return toast;
    }

    function dismiss(toast) {
        if (!toast || toast.classList.contains('closing')) return;
        toast.classList.add('closing');
        setTimeout(() => toast.remove(), 230);
    }

    function dismissAll() {
        _container && _container.querySelectorAll('.ms-toast').forEach(dismiss);
    }

    const success = (msg, d) => show(msg, 'success', d);
    const error   = (msg, d) => show(msg, 'error',   d);
    const warning = (msg, d) => show(msg, 'warning',  d);
    const info    = (msg, d) => show(msg, 'info',     d);

    function init() { _ensureContainer(); }

    return { init, show, dismiss, dismissAll, success, error, warning, info };
})();



/* ── AuthManager ───────────────────────────────────────────────────── */
/*
   Token storage + authFetch() wrapper + silent refresh + logout.
   No async init — reads localStorage synchronously.

   Usage in any page models.js:
     AuthManager.authFetch(url, opts)   — drop-in for fetch()
     AuthManager.authRequest(url, opts) — fetch + JSON parse + throws on error
   
   Call AuthManager.requireAuth() at top of every protected controller.
*/
const AuthManager = (() => {

    const KEYS = {
        ACCESS:  'ms_access_token',
        REFRESH: 'ms_refresh_token',
        USER:    'ms_user',
    };

    function getAccessToken()  { return localStorage.getItem(KEYS.ACCESS);  }
    function getRefreshToken() { return localStorage.getItem(KEYS.REFRESH); }
    function isAuthenticated() { return !!getAccessToken(); }

    function getUser() {
        try { return JSON.parse(localStorage.getItem(KEYS.USER) || 'null'); }
        catch (_) { return null; }
    }

    // The access token is mirrored into a cookie (same name as the localStorage key)
    // so the SERVER can gate admin PAGE routes: a top-level navigation sends cookies,
    // not the Authorization header our API calls use. This is no new secret — the
    // token already lives in JS-readable localStorage; the cookie is purely the
    // transport that lets the backend see who you are when it serves an HTML page.
    function _setPageAuthCookie(token) {
        const secure = location.protocol === 'https:' ? '; Secure' : '';
        document.cookie = KEYS.ACCESS + '=' + token + '; Path=/; SameSite=Lax' + secure;
    }
    function _clearPageAuthCookie() {
        document.cookie = KEYS.ACCESS + '=; Path=/; Max-Age=0; SameSite=Lax';
    }

    function saveTokens(accessToken, refreshToken, user) {
        if (accessToken)  { localStorage.setItem(KEYS.ACCESS, accessToken); _setPageAuthCookie(accessToken); }
        if (refreshToken) localStorage.setItem(KEYS.REFRESH, refreshToken);
        if (user)         localStorage.setItem(KEYS.USER, JSON.stringify(user));
    }

    function clearTokens() {
        localStorage.removeItem(KEYS.ACCESS);
        localStorage.removeItem(KEYS.REFRESH);
        localStorage.removeItem(KEYS.USER);
        _clearPageAuthCookie();
    }

    function redirectToLogin() {
        clearTokens();
        if (!window.location.pathname.startsWith('/login')) {
            window.location.replace('/login');
        }
    }

    // Silent token refresh — returns true on success
    let _refreshPromise = null;

    async function _refresh() {
        // Deduplicate concurrent refreshes — all callers await the same promise
        if (_refreshPromise) return _refreshPromise;

        _refreshPromise = (async () => {
            const rt = getRefreshToken();
            if (!rt) return false;
            try {
                const res = await fetch('/api/v1/auth/token/refresh', {
                    method:  'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body:    JSON.stringify({ refresh_token: rt }),
                });
                const json = await res.json();
                if (!res.ok || !json.success || !json.access_token) return false;
                saveTokens(json.access_token, json.refresh_token, null);
                return true;
            } catch (_) {
                return false;
            }
        })();

        try {
            return await _refreshPromise;
        } finally {
            _refreshPromise = null;
        }
    }

    // Drop-in for fetch(). Attaches Bearer token.
    // On 401 → silent refresh → retry once → on second 401 → redirect to /login.
    async function authFetch(url, options, _isRetry) {
        options = options || {};
        const token = getAccessToken();
        const opts = Object.assign({}, options, {
            headers: Object.assign(
                { 'Content-Type': 'application/json' },
                options.headers || {},
                token ? { 'Authorization': 'Bearer ' + token } : {}
            ),
        });

        let res;
        try { res = await fetch(url, opts); }
        catch (err) { throw err; }

        if (res.status === 401 && !_isRetry) {
            const ok = await _refresh();
            if (ok) return authFetch(url, options, true);
            redirectToLogin();
            throw new Error('Session expired. Please sign in again.');
        }

        if (res.status === 401 && _isRetry) {
            redirectToLogin();
            throw new Error('Session expired. Please sign in again.');
        }

        return res;
    }

    // authFetch + JSON parse + throws if !success
    async function authRequest(url, options) {
        const res  = await authFetch(url, options);
        const json = await res.json();
        if (!res.ok || !json.success) {
            throw new Error(json.message || ('HTTP ' + res.status));
        }
        return json;
    }

    async function logout() {
        const token = getAccessToken();
        try {
            await fetch('/api/v1/auth/logout', {
                method:  'POST',
                headers: Object.assign(
                    { 'Content-Type': 'application/json' },
                    token ? { 'Authorization': 'Bearer ' + token } : {}
                ),
            });
        } catch (_) {}
        clearTokens();
        window.location.replace('/login');
    }

    // Call at top of every protected page controller
    function requireAuth() {
        if (!isAuthenticated()) { redirectToLogin(); return false; }
        return true;
    }

    // File upload — never sets Content-Type, lets browser handle multipart boundary.
    // Use for FormData uploads. Handles 401 refresh like authFetch.
    async function authUpload(url, formData, _isRetry) {
        const token = getAccessToken();
        const res = await fetch(url, {
            method: 'POST',
            body: formData,
            headers: token ? { 'Authorization': 'Bearer ' + token } : {},
        });

        if (res.status === 401 && !_isRetry) {
            const ok = await _refresh();
            if (ok) return authUpload(url, formData, true);
            redirectToLogin();
            throw new Error('Session expired. Please sign in again.');
        }
        if (res.status === 401 && _isRetry) {
            redirectToLogin();
            throw new Error('Session expired. Please sign in again.');
        }
        return res;
    }

    // Re-arm the page-guard cookie from any existing token on every load: covers a
    // session that predates this cookie and keeps it present (it's a session cookie)
    // so the server-side admin-page guard always sees the current token.
    try { const _t = getAccessToken(); if (_t) _setPageAuthCookie(_t); } catch (_) {}

    return {
        getAccessToken, getRefreshToken, getUser,
        isAuthenticated, saveTokens, clearTokens,
        redirectToLogin, authFetch, authRequest, authUpload,
        logout, requireAuth,
    };
})();

/* ── Boot ──────────────────────────────────────────────────────────── */
document.addEventListener('DOMContentLoaded', () => {
    ThemeManager.init();
    ToastManager.init();
});

// Global exposure — synchronous, available to all scripts on the page
window.ThemeManager = ThemeManager;
window.ToastManager = ToastManager;
window.AuthManager  = AuthManager;