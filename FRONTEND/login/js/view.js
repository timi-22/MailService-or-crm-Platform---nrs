/* login/js/view.js — MailService */
'use strict';

const LoginView = (() => {

    function _mount() { return document.getElementById('app'); }

    const APPS = [
        { icon: '📊', name: 'Dashboard',        desc: 'Metrics & activity overview' },
        { icon: '✉️',  name: 'Send Email',       desc: 'Compose & dispatch mail' },
        { icon: '📂', name: 'Past Emails',       desc: 'Logs & delivery history' },
        { icon: '📋', name: 'Saved Templates',   desc: 'Reusable email templates' },
        { icon: '📧', name: 'Email Addresses',   desc: 'Manage sender accounts' },
        { icon: '👤', name: 'Profile',           desc: 'Account & settings' },
    ];

    const I = {
        shield: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/></svg>`,
        warn:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>`,
        lock:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>`,
        sun:    `<svg class="th-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/></svg>`,
        moon:   `<svg class="th-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="display:none"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/></svg>`,
    };

    function renderLogin(errorMsg) {
        const el = _mount();
        if (!el) return;

        const appsHtml = APPS.map(a => `
            <div class="login-app-tile">
                <div class="login-app-tile__icon">${a.icon}</div>
                <div class="login-app-tile__name">${a.name}</div>
                <div class="login-app-tile__desc">${a.desc}</div>
            </div>`).join('');

        el.innerHTML = `
        <div class="login-shell">

            <!-- Left: hero -->
            <div class="login-hero">
                <div class="login-hero__photo"></div>

                <div class="login-hero__top">
                    <img src="/static/globals/assets/nrs-logo.png" alt="NRS"
                         class="login-hero__logo"
                         onerror="this.style.display='none';this.nextElementSibling.style.display='flex'">
                    <div class="login-hero__logo-fallback">NRS</div>
                    <div class="login-hero__sep"></div>
                    <span class="login-hero__wordmark">Mail<em>Service</em></span>
                </div>

                <div class="login-hero__mid">
                    <p class="login-hero__eyebrow">Internal Mail Platform</p>
                    <h2 class="login-hero__headline">Secure<br><span>Mail</span><br>Management</h2>
                    <p class="login-hero__sub">Administrative access only.</p>
                </div>

                <div class="login-hero__apps">
                    <p class="login-hero__apps-label">What's inside</p>
                    <div class="login-apps-grid">${appsHtml}</div>
                </div>

                <div class="login-hero__bot">
                    <div class="login-hero__badge">
                        ${I.shield}
                        <span>Secured </span>
                    </div>
                </div>
            </div>

            <!-- Right: sign-in -->
            <div class="login-panel">
                <button class="login-theme-btn" data-theme-toggle aria-label="Toggle theme">
                    ${I.sun}${I.moon}
                </button>
                <div class="login-box">
                    <p class="login-eyebrow">MailService</p>
                    <h1 class="login-title">Sign in</h1>
                    <p class="login-sub">Administrative access. Use your organisation SSO credentials.</p>
                    <div class="login-rule"></div>
                    ${errorMsg ? `
                    <div class="login-error" role="alert">
                        ${I.warn}
                        <p>${_esc(errorMsg)}</p>
                    </div>` : ''}
                    <a href="/api/v1/auth/sso/initiate" class="login-sso-btn">
                        ${I.lock}
                        Continue with SSO
                    </a>
                    <div class="login-or"><span>or</span></div>
                    <button type="button" id="dev-login-btn" class="login-dev-btn">
                        Skip sign-in — Test user
                    </button>
                    <p class="login-note">&copy; ${new Date().getFullYear()} Nigeria Revenue Service</p>
                </div>
            </div>

        </div>`;

        // Sync theme icons
        var theme = ThemeManager.getCurrent();
        el.querySelectorAll('[data-theme-toggle]').forEach(function(btn) {
            var sun  = btn.querySelector('.th-sun');
            var moon = btn.querySelector('.th-moon');
            if (sun)  sun.style.display  = theme === 'dark' ? 'none'  : 'block';
            if (moon) moon.style.display = theme === 'dark' ? 'block' : 'none';
        });
    }

    function _esc(str) {
        var d = document.createElement('div');
        d.textContent = String(str || '');
        return d.innerHTML;
    }

    return { renderLogin };
})();

window.LoginView = LoginView;