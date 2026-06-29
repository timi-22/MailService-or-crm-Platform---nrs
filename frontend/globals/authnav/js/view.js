/* ============================================================
   authnav/js/view.js  —  NRS Campaign Tool chrome view
   Self-injecting app chrome — pure DOM, no business logic:
     • a sticky top bar (brand, Workspace launcher, theme, user,
       sign-out), and
     • a collapsible left section rail toggled from the bar.
   One source of truth; pages no longer inline any nav.
   ============================================================ */
'use strict';

const AuthNavView = (() => {

    function esc(s) {
        return String(s == null ? '' : s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }

    /* Wrap inner SVG markup in the shared stroked <svg>. */
    function svg(inner, cls) {
        return `<svg class="${cls || ''}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${inner}</svg>`;
    }

    const ICON = {
        menu:    '<line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="12" x2="21" y2="12"/><line x1="3" y1="18" x2="21" y2="18"/>',
        logout:  '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/>',
        sun:     '<circle cx="12" cy="12" r="5"/><line x1="12" y1="1" x2="12" y2="3"/><line x1="12" y1="21" x2="12" y2="23"/><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"/><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"/><line x1="1" y1="12" x2="3" y2="12"/><line x1="21" y1="12" x2="23" y2="12"/><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"/><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"/>',
        moon:    '<path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>',
        ext:     '<path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" y1="14" x2="21" y2="3"/>',
    };

    /* 3×3 waffle — filled tiles, distinct from the stroked icon set. */
    const WAFFLE = '<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><rect x="3" y="3" width="5" height="5" rx="1.4"/><rect x="9.5" y="3" width="5" height="5" rx="1.4"/><rect x="16" y="3" width="5" height="5" rx="1.4"/><rect x="3" y="9.5" width="5" height="5" rx="1.4"/><rect x="9.5" y="9.5" width="5" height="5" rx="1.4"/><rect x="16" y="9.5" width="5" height="5" rx="1.4"/><rect x="3" y="16" width="5" height="5" rx="1.4"/><rect x="9.5" y="16" width="5" height="5" rx="1.4"/><rect x="16" y="16" width="5" height="5" rx="1.4"/></svg>';

    /* ── Top bar ─────────────────────────────────────────────────────── */
    function injectTopBar(workspaceUrl) {
        if (document.getElementById('ms-nav')) return;

        // Workspace launcher footer link — disabled for now. To restore, swap
        // footLink for the commented markup below (it uses workspaceUrl).
        // const footLink = `<a class="ms-apps-dropdown__foot" href="${esc(workspaceUrl || '#')}" target="_blank" rel="noopener" role="menuitem"><span>Open NRS Workspace</span>${svg(ICON.ext)}</a>`;
        const footLink = '';

        const html = `
        <header class="ms-nav no-print" id="ms-nav" role="banner">
            <div class="ms-nav__inner">
                <div class="ms-nav__left">
                    <button class="ms-icon-btn ms-nav__menu" id="ms-nav-menu" aria-label="Toggle sections" aria-expanded="true" aria-controls="ms-panel">
                        ${svg(ICON.menu)}
                    </button>
                    <a class="ms-nav__brand" href="/" title="NRS Campaign Tool">
                        <img class="ms-nav__logo" src="/static/globals/assets/nrs-logo.png" alt="NRS" onerror="this.style.display='none'">
                        <span class="ms-nav__divider"></span>
                        <span class="ms-nav__service-name">Campaign <span>Tool</span></span>
                    </a>
                </div>

                <div class="ms-nav__actions">
                    <div class="ms-nav__dropdown-anchor" id="ms-apps-anchor">
                        <button class="ms-icon-btn" id="ms-apps-btn" aria-haspopup="true" aria-expanded="false" aria-label="Workspace apps" title="Workspace">
                            ${WAFFLE}
                        </button>
                        <div class="ms-dropdown ms-apps-dropdown" id="ms-apps-dropdown" role="menu" aria-label="Workspace">
                            <div class="ms-apps-dropdown__header">Workspace</div>
                            <div class="ms-apps-grid" id="ms-apps-grid"></div>
                            ${footLink}
                        </div>
                    </div>

                    <button class="ms-icon-btn ms-theme-toggle" data-theme-toggle aria-label="Toggle theme" title="Toggle theme">
                        ${svg(ICON.sun, 'th-sun')}${svg(ICON.moon, 'th-moon')}
                    </button>

                    <div class="ms-nav__user-info" id="ms-nav-user" title="">
                        <span class="ms-nav__user-name"  id="ms-user-name">—</span>
                        <span class="ms-nav__user-email" id="ms-user-email">—</span>
                    </div>

                    <button class="ms-icon-btn ms-nav__logout" id="ms-logout-btn" aria-label="Sign out" title="Sign out">
                        ${svg(ICON.logout)}
                    </button>
                </div>
            </div>
        </header>`;

        document.body.insertAdjacentHTML('afterbegin', html);
        document.body.classList.add('ms-has-nav');
    }

    /* ── Side rail (the "additional" persistent section nav) ─────────── */
    function injectPanel() {
        if (document.getElementById('ms-panel')) return;

        const html = `
        <aside class="ms-panel no-print" id="ms-panel" aria-label="Sections">
            <nav class="ms-panel__nav">
                <div class="ms-panel__group" id="ms-panel-main"></div>
                <div class="ms-panel__group ms-panel__group--admin" id="ms-panel-admin" hidden>
                    <div class="ms-panel__group-label">Admin</div>
                    <div id="ms-panel-admin-items"></div>
                </div>
            </nav>
        </aside>
        <div class="ms-panel-backdrop no-print" id="ms-panel-backdrop" aria-hidden="true"></div>`;

        document.body.insertAdjacentHTML('afterbegin', html);
        document.body.classList.add('ms-has-panel');
    }

    /* ── Section rail items ──────────────────────────────────────────── */
    function _railItemHTML(item) {
        return `
            <a class="ms-panel__item" href="${esc(item.href)}" data-nav="${esc(item.id)}" title="${esc(item.label)}">
                <span class="ms-panel__icon">${svg(item.icon)}</span>
                <span class="ms-panel__label">${esc(item.label)}</span>
            </a>`;
    }

    function renderNav(mainNav, adminNav) {
        const main = document.getElementById('ms-panel-main');
        const admin = document.getElementById('ms-panel-admin-items');
        if (main)  main.innerHTML  = mainNav.map(_railItemHTML).join('');
        if (admin) admin.innerHTML = adminNav.map(_railItemHTML).join('');
    }

    /* ── Workspace launcher tiles ────────────────────────────────────── */
    function _tileHTML(item, isAdmin) {
        return `
            <a class="ms-app-item" href="${esc(item.href)}" data-app="${esc(item.id)}"${isAdmin ? ' data-admin="1" hidden' : ''} role="menuitem" title="${esc(item.label)}">
                <span class="ms-app-item__icon ms-app-icon--${esc(item.color)}">${svg(item.icon)}</span>
                <span class="ms-app-item__label">${esc(item.label)}</span>
            </a>`;
    }

    /* Render every tile once; admin tiles ship hidden and are revealed by
       setAdminVisible — same single-render path as the rail. */
    function renderApps(mainNav, adminNav) {
        const grid = document.getElementById('ms-apps-grid');
        if (!grid) return;
        grid.innerHTML =
            mainNav.map(i => _tileHTML(i, false)).join('') +
            adminNav.map(i => _tileHTML(i, true)).join('');
    }

    /* Active link by pathname: exact for "/", prefix-match otherwise.
       Highlights both the rail item and its launcher tile. */
    function markActive(pathname) {
        const isActive = href => href === '/'
            ? pathname === '/'
            : (pathname === href || pathname.startsWith(href + '/'));

        document.querySelectorAll('.ms-panel__item[data-nav]').forEach(a => {
            const on = isActive(a.getAttribute('href'));
            a.classList.toggle('is-active', on);
            on ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current');
        });
        document.querySelectorAll('.ms-app-item[data-app]').forEach(a => {
            a.classList.toggle('is-active', isActive(a.getAttribute('href')));
        });
    }

    /* Reveal admin sections in BOTH surfaces from one trusted flag. */
    function setAdminVisible(show) {
        const g = document.getElementById('ms-panel-admin');
        if (g) g.hidden = !show;
        document.querySelectorAll('.ms-app-item[data-admin]').forEach(t => { t.hidden = !show; });
    }

    function renderUser(p) {
        const name = document.getElementById('ms-user-name');
        const email = document.getElementById('ms-user-email');
        const wrap = document.getElementById('ms-nav-user');
        if (name)  name.textContent  = p.name;
        if (email) email.textContent = p.email;
        if (wrap)  wrap.setAttribute('title', `${p.name} · ${p.email}`);
    }

    /* ── Scroll shadow on the bar ────────────────────────────────────── */
    function attachScrollShadow() {
        const nav = document.getElementById('ms-nav');
        if (!nav) return;
        const update = () => nav.classList.toggle('ms-nav--scrolled', window.scrollY > 4);
        window.addEventListener('scroll', update, { passive: true });
        update();
    }

    /* ── Workspace dropdown ──────────────────────────────────────────── */
    function _dd()    { return document.getElementById('ms-apps-dropdown'); }
    function _appsBtn(){ return document.getElementById('ms-apps-btn'); }
    function openDropdown() {
        const d = _dd(), b = _appsBtn();
        if (d) d.classList.add('ms-dropdown--open');
        if (b) b.setAttribute('aria-expanded', 'true');
    }
    function closeDropdown() {
        const d = _dd(), b = _appsBtn();
        if (d) d.classList.remove('ms-dropdown--open');
        if (b) b.setAttribute('aria-expanded', 'false');
    }
    function toggleDropdown() {
        const d = _dd();
        d && d.classList.contains('ms-dropdown--open') ? closeDropdown() : openDropdown();
    }
    function isDropdownOpen() {
        const d = _dd();
        return !!d && d.classList.contains('ms-dropdown--open');
    }

    /* ── Desktop collapse (icon rail) ────────────────────────────────── */
    function applyCollapsed(collapsed) {
        document.body.classList.toggle('ms-panel-collapsed', !!collapsed);
        const btn = document.getElementById('ms-nav-menu');
        if (btn) btn.setAttribute('aria-expanded', collapsed ? 'false' : 'true');
    }
    function toggleCollapsed() {
        const next = !document.body.classList.contains('ms-panel-collapsed');
        applyCollapsed(next);
        return next;
    }

    /* ── Mobile off-canvas drawer ────────────────────────────────────── */
    function openMobile()  {
        document.body.classList.add('ms-panel-open');
        const b = document.getElementById('ms-nav-menu');
        if (b) b.setAttribute('aria-expanded', 'true');
    }
    function closeMobile() {
        document.body.classList.remove('ms-panel-open');
        const b = document.getElementById('ms-nav-menu');
        if (b) b.setAttribute('aria-expanded', 'false');
    }
    function isMobileOpen() { return document.body.classList.contains('ms-panel-open'); }

    /* True on the off-canvas breakpoint (keep in sync with the CSS). */
    function isMobile() { return window.matchMedia('(max-width: 900px)').matches; }

    /* ── Event binders (called by controller) ────────────────────────── */
    function bindMenu(h) {
        const e = document.getElementById('ms-nav-menu');
        e && e.addEventListener('click', ev => { ev.preventDefault(); h(); });
    }
    function bindAppsBtn(h) {
        const e = _appsBtn();
        e && e.addEventListener('click', ev => { ev.stopPropagation(); h(); });
    }
    function bindLogout(h) {
        const e = document.getElementById('ms-logout-btn');
        e && e.addEventListener('click', ev => { ev.preventDefault(); h(); });
    }
    function bindBackdrop(h) {
        const e = document.getElementById('ms-panel-backdrop');
        e && e.addEventListener('click', h);
    }
    function bindOutsideClick(h) {
        document.addEventListener('click', ev => {
            const anchor = document.getElementById('ms-apps-anchor');
            if (!anchor || !anchor.contains(ev.target)) h();
        });
    }
    function bindEscape(h) {
        document.addEventListener('keydown', ev => { if (ev.key === 'Escape') h(); });
    }
    /* Close the drawer after tapping a rail link on mobile. */
    function bindNavClick(h) {
        const nav = document.querySelector('.ms-panel__nav');
        nav && nav.addEventListener('click', ev => { if (ev.target.closest('.ms-panel__item')) h(); });
    }

    return {
        injectTopBar, injectPanel,
        renderNav, renderApps, markActive, setAdminVisible, renderUser,
        attachScrollShadow,
        openDropdown, closeDropdown, toggleDropdown, isDropdownOpen,
        applyCollapsed, toggleCollapsed,
        openMobile, closeMobile, isMobileOpen, isMobile,
        bindMenu, bindAppsBtn, bindLogout, bindBackdrop,
        bindOutsideClick, bindEscape, bindNavClick,
        esc,
    };
})();

window.AuthNavView = AuthNavView;
