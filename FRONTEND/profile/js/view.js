/* profile/js/view.js — MailService */
'use strict';

const ProfileView = (() => {
    const mount = () => document.getElementById('app');

    /* ── Icons ──────────────────────────────────────────────── */
    const I = {
        user: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2"/>
            <circle cx="12" cy="7" r="4"/>
        </svg>`,

        shield: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/>
        </svg>`,

        edit: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M11 4H4a2 2 0 00-2 2v14a2 2 0 002 2h14a2 2 0 002-2v-7"/>
            <path d="M18.5 2.5a2.121 2.121 0 013 3L12 15l-4 1 1-4 9.5-9.5z"/>
        </svg>`,

        invite: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M16 21v-2a4 4 0 00-4-4H6a4 4 0 00-4 4v2"/>
            <circle cx="9" cy="7" r="4"/>
            <line x1="19" y1="8" x2="19" y2="14"/>
            <line x1="22" y1="11" x2="16" y2="11"/>
        </svg>`,

        trash: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="3 6 5 6 21 6"/>
            <path d="M19 6l-1 14a2 2 0 01-2 2H8a2 2 0 01-2-2L5 6"/>
            <path d="M10 11v6M14 11v6"/>
            <path d="M9 6V4a1 1 0 011-1h4a1 1 0 011 1v2"/>
        </svg>`,

        warn: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/>
            <line x1="12" y1="9" x2="12" y2="13"/>
            <line x1="12" y1="17" x2="12.01" y2="17"/>
        </svg>`,

        star: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/>
        </svg>`
    };

    /* ── Helpers ────────────────────────────────────────────── */
    function _esc(s) {
        const d = document.createElement('div');
        d.textContent = String(s ?? '');
        return d.innerHTML;
    }

    /* ── Loading ────────────────────────────────────────────── */
    function renderLoading() {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
            <div class="pf-root">
                <div class="pf-container ms-container">
                    <div class="pf-loading">
                        <div class="pf-spinner"></div>
                        <span>Loading profile&hellip;</span>
                    </div>
                </div>
            </div>
        `;
    }

    /* ── Main render ────────────────────────────────────────── */
    function renderProfile(profile, isSuperAdmin) {
        const el = mount();
        if (!el) return;

        const superBadge = isSuperAdmin
            ? `<span class="pf-head-badge pf-head-badge--super">${I.star} Super Admin</span>`
            : `<span class="pf-head-badge pf-head-badge--admin">Standard User</span>`;

        const isHeadVal = (profile.is_head || '').toUpperCase() === 'YES';

        el.innerHTML = `
            <div class="pf-root">
                <div class="pf-container ms-container">

                    <!-- Header -->
                    <div class="pf-header">
                        <div class="pf-header__left">
                            <span class="pf-eyebrow">MailService</span>
                            <h1 class="pf-title">My Profile</h1>
                            <p class="pf-subtitle">Your account details and preferences</p>
                        </div>
                        <div class="pf-header__actions">
                            <button class="pf-btn pf-btn--invite" id="pf-open-invite">
                                ${I.invite} Invite User
                            </button>
                            <button class="pf-btn pf-btn--ghost" id="pf-open-edit">
                                ${I.edit} Edit Profile
                            </button>
                        </div>
                    </div>

                    <!-- Profile + Access grid -->
                    <div class="pf-grid">

                        <!-- Profile details card -->
                        <div class="pf-card">
                            <div class="pf-card__head">
                                ${I.user}
                                <span class="pf-card__title">Account Details</span>
                            </div>
                            <div class="pf-rows">
                                <div class="pf-row">
                                    <span class="pf-row__label">Name</span>
                                    <span class="pf-row__value">${_esc(profile.name)}</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Email</span>
                                    <span class="pf-row__value pf-row__value--mono">${_esc(profile.email)}</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Rank</span>
                                    <span class="pf-row__value">${_esc(profile.rank || '—')}</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Unit</span>
                                    <span class="pf-row__value">${_esc(profile.unit || '—')}</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Tax Office</span>
                                    <span class="pf-row__value">${_esc(profile.tax_office || '—')}</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Head of Unit</span>
                                    <span class="pf-badge ${isHeadVal ? 'pf-badge--yes' : 'pf-badge--no'}">
                                        ${isHeadVal ? '✓ Yes' : '✗ No'}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <!-- Access level card -->
                        <div class="pf-card">
                            <div class="pf-card__head">
                                ${I.shield}
                                <span class="pf-card__title">Access Level</span>
                                ${superBadge}
                            </div>
                            <div class="pf-rows">
                                <div class="pf-row">
                                    <span class="pf-row__label">Role</span>
                                    <span class="pf-row__value">${isSuperAdmin ? 'Super Administrator' : 'Standard User'}</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">System Templates</span>
                                    <span class="pf-badge ${isSuperAdmin ? 'pf-badge--yes' : 'pf-badge--no'}">
                                        ${isSuperAdmin ? '✓ Allowed' : '✗ Restricted'}
                                    </span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Invite Users</span>
                                    <span class="pf-badge pf-badge--yes">✓ Allowed</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Send Bulk Email</span>
                                    <span class="pf-badge pf-badge--yes">✓ Allowed</span>
                                </div>
                                <div class="pf-row">
                                    <span class="pf-row__label">Manage Addresses</span>
                                    <span class="pf-badge pf-badge--yes">✓ Allowed</span>
                                </div>
                            </div>
                        </div>

                    </div>

                    <!-- Danger zone -->
                    <div class="pf-danger-section">
                        <div class="pf-section-head">
                            <span class="pf-section-label">Danger Zone</span>
                            <div class="pf-section-line"></div>
                        </div>
                        <div class="pf-danger-card">
                            <div class="pf-danger-card__head">
                                ${I.warn}
                                <span class="pf-danger-card__title">Delete Account</span>
                            </div>
                            <div class="pf-danger-card__body">
                                <p class="pf-danger-desc">
                                    Permanently remove your MailService account and all associated data.
                                    This action is <strong>irreversible</strong> — there is no recovery once confirmed.
                                </p>
                                <button class="pf-btn pf-btn--danger" id="pf-open-delete">
                                    ${I.trash} Delete Account
                                </button>
                            </div>
                        </div>
                    </div>

                </div>
            </div>
        `;

        _bindPageButtons(profile, isSuperAdmin);
    }

    /* Bind inline page buttons after render */
    function _bindPageButtons(profile, isSuperAdmin) {
        document.getElementById('pf-open-edit')
            ?.addEventListener('click', () => showEditModal(profile));

        document.getElementById('pf-open-delete')
            ?.addEventListener('click', () => showDeleteModal(profile));

        document.getElementById('pf-open-invite')
            ?.addEventListener('click', () => showInviteModal(isSuperAdmin));
    }

    /* ── Edit modal ─────────────────────────────────────────── */
    function showEditModal(profile) {
        const overlay = document.getElementById('pf-edit-modal');
        if (!overlay) return;

        document.getElementById('pf-edit-rank').value       = profile.rank       || '';
        document.getElementById('pf-edit-unit').value       = profile.unit       || '';
        document.getElementById('pf-edit-tax-office').value = profile.tax_office || '';
        document.getElementById('pf-edit-head').value       = (profile.is_head   || 'NO').toUpperCase();

        _clearError('pf-edit-error');
        overlay.style.display = 'flex';
    }

    function hideEditModal() {
        const overlay = document.getElementById('pf-edit-modal');
        if (overlay) overlay.style.display = 'none';
    }

    function setEditLoading(on) {
        _setLoading('pf-edit-text', 'pf-edit-spinner', 'pf-edit-submit', on, 'Saving…');
    }

    function showEditError(msg) { _showError('pf-edit-error', msg); }

    function getEditValues() {
        return {
            rank:       (document.getElementById('pf-edit-rank')?.value       || '').trim(),
            unit:       (document.getElementById('pf-edit-unit')?.value       || '').trim(),
            tax_office: (document.getElementById('pf-edit-tax-office')?.value || '').trim(),
            is_head:    document.getElementById('pf-edit-head')?.value        || 'NO'
        };
    }

    /* ── Invite modal ───────────────────────────────────────── */
    function showInviteModal(isSuperAdmin) {
        const overlay = document.getElementById('pf-invite-modal');
        if (!overlay) return;
        ['pf-inv-name','pf-inv-email','pf-inv-tax-office','pf-inv-rank','pf-inv-unit'].forEach(id => {
            const el = document.getElementById(id);
            if (el) el.value = '';
        });
        const sa = document.getElementById('pf-inv-superadmin');
        if (sa) sa.checked = false;
        // Only super admins can grant super admin access — hide toggle for others
        const saField = sa ? sa.closest('.pf-field') : null;
        if (saField) saField.style.display = isSuperAdmin ? '' : 'none';
        document.getElementById('pf-inv-head').value = 'NO';
        _clearError('pf-invite-error');
        overlay.style.display = 'flex';
    }

    function hideInviteModal() {
        const overlay = document.getElementById('pf-invite-modal');
        if (overlay) overlay.style.display = 'none';
    }

    function setInviteLoading(on) {
        _setLoading('pf-invite-text', 'pf-invite-spinner', 'pf-invite-submit', on, 'Sending…');
    }

    function showInviteError(msg) { _showError('pf-invite-error', msg); }

    function getInviteValues() {
        return {
            name:         (document.getElementById('pf-inv-name')?.value       || '').trim(),
            email:        (document.getElementById('pf-inv-email')?.value      || '').trim(),
            tax_office:   (document.getElementById('pf-inv-tax-office')?.value || '').trim(),
            rank:         (document.getElementById('pf-inv-rank')?.value       || '').trim(),
            unit:         (document.getElementById('pf-inv-unit')?.value       || '').trim(),
            is_head:      document.getElementById('pf-inv-head')?.value        || 'NO',
            is_superadmin: !!(document.getElementById('pf-inv-superadmin')?.checked)
        };
    }

    /* ── Delete modal ───────────────────────────────────────── */
    const DELETE_PREFIX = 'YES, DELETE MY ACCOUNT. IR NO. IS ';

    function showDeleteModal(profile) {
        const overlay = document.getElementById('pf-delete-modal');
        if (!overlay) return;

        // Show the required prefix — user types their own IR number at the end.
        // The IR number is NOT validated server-side; it is logged verbatim for audit.
        const phraseEl = document.getElementById('pf-delete-phrase');
        if (phraseEl) phraseEl.textContent = DELETE_PREFIX + '<your IR number>';

        const confirmInput = document.getElementById('pf-delete-confirm');
        if (confirmInput) {
            confirmInput.value = '';
            confirmInput.removeEventListener('input', _onDeleteInput);
            confirmInput.addEventListener('input', _onDeleteInput);
        }

        const submitBtn = document.getElementById('pf-delete-submit');
        if (submitBtn) submitBtn.disabled = true;

        _clearError('pf-delete-error');
        overlay.style.display = 'flex';
    }

    function _onDeleteInput(e) {
        const val       = e.target.value;
        const submitBtn = document.getElementById('pf-delete-submit');
        // Enable once the prefix is present and an IR number follows it
        const valid = val.startsWith(DELETE_PREFIX) && val.slice(DELETE_PREFIX.length).trim().length > 0;
        if (submitBtn) submitBtn.disabled = !valid;
    }

    function hideDeleteModal() {
        const overlay = document.getElementById('pf-delete-modal');
        if (overlay) overlay.style.display = 'none';
        const confirmInput = document.getElementById('pf-delete-confirm');
        if (confirmInput) {
            confirmInput.removeEventListener('input', _onDeleteInput);
            confirmInput.value = '';
        }
        // Reset button and spinner state in case it was mid-loading
        const btn = document.getElementById('pf-delete-submit');
        const spinner = document.getElementById('pf-delete-spinner');
        const text = document.getElementById('pf-delete-text');
        if (btn) btn.disabled = true;
        if (spinner) spinner.style.display = 'none';
        if (text) text.style.display = 'inline';
        _clearError('pf-delete-error');
    }

    function setDeleteLoading(on) {
        _setLoading('pf-delete-text', 'pf-delete-spinner', 'pf-delete-submit', on, 'Deleting…');
    }

    function showDeleteError(msg) { _showError('pf-delete-error', msg); }

    function getDeleteConfirmation() {
        return document.getElementById('pf-delete-confirm')?.value || '';
    }

    /* ── Private helpers ────────────────────────────────────── */
    function _clearError(id) {
        const el = document.getElementById(id);
        if (el) el.style.display = 'none';
    }

    function _showError(id, msg) {
        const el = document.getElementById(id);
        if (!el) return;
        el.textContent = msg;
        el.style.display = 'block';
    }

    function _setLoading(textId, spinnerId, btnId, on, loadingLabel) {
        const text    = document.getElementById(textId);
        const spinner = document.getElementById(spinnerId);
        const btn     = document.getElementById(btnId);
        if (text) {
            if (on) {
                // Save original before overwriting
                if (!text.dataset.label) text.dataset.label = text.textContent;
                text.textContent = loadingLabel;
            } else {
                // Restore original
                text.textContent = text.dataset.label || text.textContent;
                delete text.dataset.label;
            }
        }
        if (spinner) spinner.style.display = on ? 'inline-block' : 'none';
        // For the delete button, 'off' should re-enable only if phrase still matches
        if (btn && btnId !== 'pf-delete-submit') btn.disabled = on;
        // Delete button re-enable is handled by _onDeleteInput — just unfreeze spinner/text here
    }

    /* Toast */
    function showToast(msg, type) {
        if (typeof ToastManager !== 'undefined') {
            type === 'success' ? ToastManager.success(msg) : ToastManager.error(msg);
        }
    }

    return {
        renderLoading,
        renderProfile,
        showEditModal,
        hideEditModal,
        setEditLoading,
        showEditError,
        getEditValues,
        showInviteModal,
        hideInviteModal,
        setInviteLoading,
        showInviteError,
        getInviteValues,
        showDeleteModal,
        hideDeleteModal,
        setDeleteLoading,
        showDeleteError,
        getDeleteConfirmation,
        showToast
    };
})();

window.ProfileView = ProfileView;