/* ============================================================
   authnav/js/view.js  —  MailService authnav rendering layer
   Pure DOM manipulation — zero business logic.
   ============================================================ */

'use strict';

const AuthNavView = (() => {

    /* ── HTML escape (defence-in-depth for any interpolated app field) ── */
    function esc(s) {
        return String(s == null ? '' : s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }

    /* ── Element refs (resolved lazily so partial can be anywhere) ───── */
    const el = () => ({
        nav:             document.getElementById('ms-nav'),
        userName:        document.getElementById('ms-user-name'),
        userEmail:       document.getElementById('ms-user-email'),
        appsBtn:         document.getElementById('ms-apps-btn'),
        appsDropdown:    document.getElementById('ms-apps-dropdown'),
        appsGrid:        document.getElementById('ms-apps-grid'),
        profileBtn:      document.getElementById('ms-profile-btn'),
        profileDropdown: document.getElementById('ms-profile-dropdown'),
        logoutBtn:       document.getElementById('ms-logout-btn'),
    });

    /* ── User info ───────────────────────────────────────────────────── */
    function renderUserInfo(name, email) {
        const e = el();
        if (e.userName)  e.userName.textContent  = name;
        if (e.userEmail) e.userEmail.textContent = email;
    }

    function showUserLoading() {
        const e = el();
        if (e.userName)  e.userName.textContent  = 'Loading…';
        if (e.userEmail) e.userEmail.textContent = '…';
    }

    /* ── Apps grid ───────────────────────────────────────────────────── */
    function renderApps(apps) {
        const grid = el().appsGrid;
        if (!grid) return;

        grid.innerHTML = apps.map(app => `
            <a
                class="ms-app-item"
                href="${esc(app.href)}"
                data-app-id="${esc(app.id)}"
                role="menuitem"
                title="${esc(app.label)}"
            >
                <div class="ms-app-item__icon ms-app-icon--${esc(app.color)}" aria-hidden="true">
                    ${esc(app.icon)}
                </div>
                <span class="ms-app-item__label">${esc(app.label)}</span>
            </a>
        `).join('');
    }

    /* ── Dropdown open/close ─────────────────────────────────────────── */
    function openDropdown(dropdown, triggerBtn) {
        if (!dropdown) return;
        dropdown.classList.add('ms-dropdown--open');
        if (triggerBtn) triggerBtn.setAttribute('aria-expanded', 'true');
    }

    function closeDropdown(dropdown, triggerBtn) {
        if (!dropdown) return;
        dropdown.classList.remove('ms-dropdown--open');
        if (triggerBtn) triggerBtn.setAttribute('aria-expanded', 'false');
    }

    function toggleDropdown(dropdown, triggerBtn) {
        if (!dropdown) return;
        const isOpen = dropdown.classList.contains('ms-dropdown--open');
        isOpen ? closeDropdown(dropdown, triggerBtn) : openDropdown(dropdown, triggerBtn);
    }

    function closeAll() {
        const e = el();
        closeDropdown(e.appsDropdown, e.appsBtn);
        closeDropdown(e.profileDropdown, e.profileBtn);
    }

    function isDropdownOpen(dropdown) {
        return dropdown && dropdown.classList.contains('ms-dropdown--open');
    }

    /* ── Scroll shadow ───────────────────────────────────────────────── */
    function attachScrollShadow() {
        const nav = el().nav;
        if (!nav) return;
        const update = () => {
            nav.classList.toggle('ms-nav--scrolled', window.scrollY > 4);
        };
        window.addEventListener('scroll', update, { passive: true });
        update();
    }

    /* ── Event binders (called by controller) ────────────────────────── */
    function bindAppsBtn(handler) {
        const e = el();
        e.appsBtn && e.appsBtn.addEventListener('click', ev => {
            ev.stopPropagation();
            handler(e.appsDropdown, e.appsBtn, e.profileDropdown, e.profileBtn);
        });
    }

    function bindProfileBtn(handler) {
        const e = el();
        e.profileBtn && e.profileBtn.addEventListener('click', ev => {
            ev.stopPropagation();
            handler(e.profileDropdown, e.profileBtn, e.appsDropdown, e.appsBtn);
        });
    }

    function bindLogout(handler) {
        const e = el();
        e.logoutBtn && e.logoutBtn.addEventListener('click', ev => {
            ev.preventDefault();
            handler();
        });
    }

    function bindOutsideClick(handler) {
        document.addEventListener('click', ev => {
            const e = el();
            const clickedInsideApps    = e.appsDropdown    && (e.appsDropdown.contains(ev.target)    || (e.appsBtn    && e.appsBtn.contains(ev.target)));
            const clickedInsideProfile = e.profileDropdown && (e.profileDropdown.contains(ev.target) || (e.profileBtn && e.profileBtn.contains(ev.target)));
            if (!clickedInsideApps && !clickedInsideProfile) {
                handler();
            }
        });
    }

    function bindEscapeKey(handler) {
        document.addEventListener('keydown', ev => {
            if (ev.key === 'Escape') handler();
        });
    }

    /* ── Redirect ────────────────────────────────────────────────────── */
    function navigateTo(path) {
        window.location.href = path;
    }

    /* ── Public ──────────────────────────────────────────────────────── */
    return {
        renderUserInfo,
        showUserLoading,
        renderApps,
        openDropdown,
        closeDropdown,
        toggleDropdown,
        closeAll,
        isDropdownOpen,
        attachScrollShadow,
        bindAppsBtn,
        bindProfileBtn,
        bindLogout,
        bindOutsideClick,
        bindEscapeKey,
        navigateTo,
        el,   // exposed so controller can access elements if needed
    };
})();

window.AuthNavView = AuthNavView;