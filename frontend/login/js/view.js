/* login/js/view.js — NRS Campaign Tool */
'use strict';

const LoginView = (() => {

    function _mount() { return document.getElementById('app'); }

    // Workspace icons — line-style SVGs, consistent with the in-app chrome (no emoji).
    const ICN = {
        grid:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/></svg>`,
        send:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/></svg>`,
        history: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 3v5h5"/><path d="M3.05 13A9 9 0 1 0 6 5.3L3 8"/><polyline points="12 7 12 12 15 13"/></svg>`,
        shield:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>`,
        mail:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="4" width="20" height="16" rx="2"/><polyline points="22 6 12 13 2 6"/></svg>`,
        file:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>`,
    };

    // "What's inside" — the breadth of the Campaign Tool: compose, send,
    // track, and govern bulk email campaigns. (Public page: no SMS wording.)
    const APPS = [
        { icon: ICN.grid,    name: 'Dashboard',      desc: 'Delivery at a glance' },
        { icon: ICN.send,    name: 'Send Campaign',  desc: 'Compose, schedule & send' },
        { icon: ICN.history, name: 'Past Campaigns', desc: 'Logs, retries & exports' },
        { icon: ICN.shield,  name: 'Deliverability', desc: 'Bounces & suppressions' },
        { icon: ICN.mail,    name: 'Senders',        desc: 'Verified from-addresses' },
        { icon: ICN.file,    name: 'Audit Logs',     desc: 'Every action, tracked' },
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
                    <span class="login-hero__wordmark">Campaign<em> Tool</em></span>
                </div>

                <div class="login-hero__mid">
                    <p class="login-hero__eyebrow">Nigeria Revenue Service</p>
                    <h2 class="login-hero__headline">Bulk email<br><span>campaigns</span><br>at scale</h2>
                    <p class="login-hero__sub">Bulk email — composed, scheduled &amp; tracked end to end.</p>
                </div>

                <div class="login-hero__apps">
                    <p class="login-hero__apps-label">What's inside</p>
                    <div class="login-apps-grid">${appsHtml}</div>
                </div>

                <div class="login-hero__bot">
                    <div class="login-hero__badge">
                        ${I.shield}
                        <span>Authorised access only</span>
                    </div>
                </div>
            </div>

            <!-- Right: sign-in -->
            <div class="login-panel">
                <button class="login-theme-btn" data-theme-toggle aria-label="Toggle theme">
                    ${I.sun}${I.moon}
                </button>
                <div class="login-box">
                    <p class="login-eyebrow">NRS Campaign Tool</p>
                    <h1 class="login-title">Sign in</h1>
                    <p class="login-sub">For authorised NRS officers. Continue with your single sign-on.</p>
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
                    <div class="login-or"><span>or skip sign-in</span></div>
                    <div class="login-dev-row">
                        <button type="button" class="login-dev-btn" data-dev-role="admin">Test admin</button>
                        <button type="button" class="login-dev-btn" data-dev-role="user">Test officer</button>
                    </div>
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
