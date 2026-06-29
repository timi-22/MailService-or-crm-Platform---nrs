/* users/js/view.js — NRS Campaign Tool user management rendering layer */
'use strict';

const UsersView = (() => {
    const mount = () => document.getElementById('app');
    const { esc, fmtDate, badge, spinner, emptyState, errorState, pageSizeSelectHTML, modal } = MSUI;

    /* ── Role badge ─────────────────────────────────────────────────── */
    function roleBadge(u) {
        return u.is_superadmin ? badge('Admin', 'accent') : badge('Member', 'muted');
    }

    /* ── Page shell ─────────────────────────────────────────────────── */
    function renderShell() {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
        <div class="ms-container ms-page">
            <div class="ms-page-head">
                <div class="ms-page-head__left">
                    <span class="ms-eyebrow">NRS Campaign Tool</span>
                    <h1 class="ms-page-title">Users</h1>
                    <p class="ms-page-sub">Manage the officer roster — add, promote or remove accounts.</p>
                </div>
                <div class="ms-page-head__actions">
                    <button class="ms-btn ms-btn--primary" id="us-add-btn">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                        Add user
                    </button>
                </div>
            </div>

            <div class="ms-toolbar us-toolbar">
                <div class="ms-search">
                    <svg class="ms-search__icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                    <input id="us-search" class="ms-input" type="search" placeholder="Search name, email or IR…" autocomplete="off">
                </div>
                ${pageSizeSelectHTML(50, 'id="us-limit"')}
            </div>

            <div id="us-body"></div>
            <div id="us-pagination"></div>
        </div>`;
    }

    /* ── Loading / error / empty helpers ────────────────────────────── */
    function renderLoading() {
        const b = document.getElementById('us-body');
        if (b) b.innerHTML = `<div class="ms-table-wrap">${spinner('Loading users…')}</div>`;
        const p = document.getElementById('us-pagination');
        if (p) p.innerHTML = '';
    }

    function renderError(msg) {
        const b = document.getElementById('us-body');
        if (b) b.innerHTML = errorState(msg, 'data-us-retry');
        const p = document.getElementById('us-pagination');
        if (p) p.innerHTML = '';
    }

    /* ── Table ──────────────────────────────────────────────────────── */
    function renderTable(users, pagination, currentUserId) {
        const b = document.getElementById('us-body');
        if (!b) return;

        if (!users || !users.length) {
            b.innerHTML = emptyState('No users found', 'Try a different search term or add the first user.');
            const p = document.getElementById('us-pagination');
            if (p) p.innerHTML = '';
            return;
        }

        const rows = users.map(u => {
            const isSelf = u.id === currentUserId;
            const deleted = u.deleted_account;
            const roleBtn = u.is_superadmin
                ? `<button class="ms-btn ms-btn--ghost ms-btn--sm" data-action="role" data-id="${esc(u.id)}" data-promote="false"${isSelf ? ' disabled title="Cannot revoke your own admin access"' : ''}>Revoke admin</button>`
                : `<button class="ms-btn ms-btn--ghost ms-btn--sm" data-action="role" data-id="${esc(u.id)}" data-promote="true">Make admin</button>`;
            const removeBtn = `<button class="ms-btn ms-btn--danger ms-btn--sm" data-action="remove" data-id="${esc(u.id)}" data-name="${esc(u.name)}"${isSelf || deleted ? ' disabled' : ''}${deleted ? ' title="Already removed"' : ''}${isSelf ? ' title="Cannot remove your own account"' : ''}>Remove</button>`;
            return `
            <tr${deleted ? ' class="us-deleted"' : ''}>
                <td>
                    <div class="us-name">${esc(u.name)}</div>
                    ${u.deleted_account ? '<div class="us-sub">Removed</div>' : ''}
                </td>
                <td>${esc(u.email)}</td>
                <td class="ms-mono">${esc(u.ir_no || '—')}</td>
                <td>${esc(u.unit || '—')}</td>
                <td>${roleBadge(u)}</td>
                <td class="ms-cell-actions">${roleBtn}${removeBtn}</td>
            </tr>`;
        }).join('');

        b.innerHTML = `
        <div class="ms-table-wrap">
            <table class="ms-table">
                <thead>
                    <tr>
                        <th>Name</th>
                        <th>Email</th>
                        <th>IR No.</th>
                        <th>Unit</th>
                        <th>Role</th>
                        <th></th>
                    </tr>
                </thead>
                <tbody>${rows}</tbody>
            </table>
        </div>`;

        renderPagination(pagination);
    }

    /* ── Pagination bar ─────────────────────────────────────────────── */
    function renderPagination(pg) {
        const el = document.getElementById('us-pagination');
        if (!el || !pg) return;
        const { page, totalPages, total, limit } = pg;
        el.innerHTML = `
        <div class="ms-pagination">
            <div class="ms-pagination__info">
                Page ${esc(page)} of ${esc(totalPages || 1)} &mdash; ${esc(total)} user${total === 1 ? '' : 's'}
            </div>
            <div class="ms-pagination__controls">
                ${pageSizeSelectHTML(limit, 'id="us-limit-pg"')}
                <button class="ms-btn ms-btn--sm ms-btn--ghost" id="us-prev"${page <= 1 ? ' disabled' : ''}>&#8592; Prev</button>
                <button class="ms-btn ms-btn--sm ms-btn--ghost" id="us-next"${page >= (totalPages || 1) ? ' disabled' : ''}>Next &#8594;</button>
            </div>
        </div>`;
    }

    /* ── Add-user modal ─────────────────────────────────────────────── */
    function openAddModal(onSubmit) {
        const body = `
        <form id="us-add-form" novalidate>
            <div class="us-form-grid">
                <div class="ms-field">
                    <label class="ms-label" for="ua-name">Name<span class="us-req">*</span></label>
                    <input id="ua-name" class="ms-input" type="text" required autocomplete="off" placeholder="Full name">
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="ua-email">Email<span class="us-req">*</span></label>
                    <input id="ua-email" class="ms-input" type="email" required autocomplete="off" placeholder="officer@example.gov.ng">
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="ua-ir">IR Number<span class="us-req">*</span></label>
                    <input id="ua-ir" class="ms-input" type="text" required autocomplete="off" placeholder="e.g. 1234567">
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="ua-unit">Unit / department</label>
                    <input id="ua-unit" class="ms-input" type="text" autocomplete="off" placeholder="e.g. Audit">
                </div>
                <div class="us-full us-check-row">
                    <input id="ua-superadmin" type="checkbox">
                    <label for="ua-superadmin">Grant admin access (superadmin)</label>
                </div>
            </div>
        </form>`;

        const footer = `
            <button class="ms-btn ms-btn--ghost" id="ua-cancel">Cancel</button>
            <button class="ms-btn ms-btn--primary" id="ua-submit">Add user</button>`;

        const { body: bodyEl, foot } = modal.open({ title: 'Add user', body, footer, size: 'lg' });

        foot.querySelector('#ua-cancel').addEventListener('click', modal.close);
        foot.querySelector('#ua-submit').addEventListener('click', () => {
            const name    = bodyEl.querySelector('#ua-name').value.trim();
            const email   = bodyEl.querySelector('#ua-email').value.trim();
            const irNo    = bodyEl.querySelector('#ua-ir').value.trim();
            if (!name || !email || !irNo) {
                ToastManager.warning('Name, email and IR number are required.');
                return;
            }
            onSubmit({
                name,
                email,
                ir_no:         irNo,
                unit:          bodyEl.querySelector('#ua-unit').value.trim(),
                is_superadmin: bodyEl.querySelector('#ua-superadmin').checked,
            }, foot.querySelector('#ua-submit'));
        });
    }

    /* ── Role-change confirm modal ──────────────────────────────────── */
    function openRoleModal(user, promote, onConfirm) {
        const action = promote ? 'Promote' : 'Revoke admin from';
        const title  = promote ? `Promote ${MSUI.esc(user.name)} to admin?` : `Revoke admin from ${MSUI.esc(user.name)}?`;
        const body   = `<p class="us-confirm-text">${promote
            ? `<strong>${esc(user.name)}</strong> will be granted superadmin access and can manage all users and settings.`
            : `<strong>${esc(user.name)}</strong> will lose superadmin access and become a regular member.`
        }</p>`;
        const footer = `
            <button class="ms-btn ms-btn--ghost" id="ur-cancel">Cancel</button>
            <button class="ms-btn${promote ? ' ms-btn--primary' : ' ms-btn--danger'}" id="ur-confirm">${action}</button>`;

        const { foot } = modal.open({ title, body, footer, size: 'sm' });
        foot.querySelector('#ur-cancel').addEventListener('click', modal.close);
        foot.querySelector('#ur-confirm').addEventListener('click', () =>
            onConfirm(foot.querySelector('#ur-confirm'))
        );
    }

    /* ── Remove confirm modal ───────────────────────────────────────── */
    function openRemoveModal(user, onConfirm) {
        const body = `
        <p class="us-confirm-text">Remove <strong>${esc(user.name)}</strong>? Their account will be soft-deleted and they will no longer be able to sign in. This action can only be undone by a database admin.</p>
        <div class="ms-field">
            <label class="ms-label" for="ur-message">Reason (optional)</label>
            <textarea id="ur-message" class="ms-input ms-textarea" rows="3" placeholder="Enter a reason for removal…"></textarea>
        </div>`;

        const footer = `
            <button class="ms-btn ms-btn--ghost" id="urm-cancel">Cancel</button>
            <button class="ms-btn ms-btn--danger" id="urm-confirm">Remove user</button>`;

        const { body: bodyEl, foot } = modal.open({ title: `Remove ${esc(user.name)}?`, body, footer, size: 'sm' });
        foot.querySelector('#urm-cancel').addEventListener('click', modal.close);
        foot.querySelector('#urm-confirm').addEventListener('click', () =>
            onConfirm(
                (bodyEl.querySelector('#ur-message').value || '').trim(),
                foot.querySelector('#urm-confirm')
            )
        );
    }

    /* ── Button busy state ──────────────────────────────────────────── */
    function setBusy(btn, busy, label) {
        if (!btn) return;
        btn.disabled = busy;
        if (label) btn.textContent = busy ? '…' : label;
    }

    return {
        renderShell, renderLoading, renderError,
        renderTable, renderPagination,
        openAddModal, openRoleModal, openRemoveModal,
        setBusy,
    };
})();

window.UsersView = UsersView;
