/* users/js/controller.js — NRS Campaign Tool user management controller */
'use strict';

const UsersController = (() => {

    let _page    = 1;
    let _limit   = 50;
    let _search  = '';
    let _users   = [];   // current page data (for in-place role updates)

    const _currentUser = () => AuthManager.getUser();
    const _currentId   = () => { const u = _currentUser(); return u ? (u.id || u.sub || '') : ''; };

    /* ── Data load ──────────────────────────────────────────────────── */
    async function load() {
        UsersView.renderLoading();
        try {
            const json = await UsersModel.list({ search: _search, page: _page, limit: _limit });
            _users = json.data || [];
            UsersView.renderTable(_users, json.pagination, _currentId());
        } catch (err) {
            console.error('[Users] load error:', err);
            UsersView.renderError(err.message);
        }
    }

    /* ── Add user ───────────────────────────────────────────────────── */
    function openAdd() {
        UsersView.openAddModal(async (body, submitBtn) => {
            UsersView.setBusy(submitBtn, true, 'Add user');
            try {
                await UsersModel.add(body);
                MSUI.modal.close();
                ToastManager.success('User added successfully.');
                _page = 1;
                await load();
            } catch (err) {
                ToastManager.error(err.message || 'Failed to add user.');
            } finally {
                UsersView.setBusy(submitBtn, false, 'Add user');
            }
        });
    }

    /* ── Role change ────────────────────────────────────────────────── */
    function openRole(userId, promote) {
        const user = _users.find(u => u.id === userId);
        if (!user) return;
        UsersView.openRoleModal(user, promote, async (confirmBtn) => {
            const label = promote ? 'Promote' : 'Revoke admin from';
            UsersView.setBusy(confirmBtn, true, label);
            try {
                const json = await UsersModel.setRole(userId, promote);
                // Update the row in-place so we don't need a full reload
                const idx = _users.findIndex(u => u.id === userId);
                if (idx !== -1) _users[idx] = json.data;
                MSUI.modal.close();
                ToastManager.success(promote
                    ? `${user.name} promoted to admin.`
                    : `Admin access revoked from ${user.name}.`);
                // Re-render in-place (pagination unchanged)
                UsersView.renderTable(_users, null, _currentId());
            } catch (err) {
                ToastManager.error(err.message || 'Failed to update role.');
                UsersView.setBusy(confirmBtn, false, label);
            }
        });
    }

    /* ── Remove user ────────────────────────────────────────────────── */
    function openRemove(userId, userName) {
        const user = _users.find(u => u.id === userId) || { id: userId, name: userName };
        UsersView.openRemoveModal(user, async (message, confirmBtn) => {
            UsersView.setBusy(confirmBtn, true, 'Remove user');
            try {
                await UsersModel.remove(userId, message);
                MSUI.modal.close();
                ToastManager.success(`${user.name} has been removed.`);
                await load();
            } catch (err) {
                ToastManager.error(err.message || 'Failed to remove user.');
                UsersView.setBusy(confirmBtn, false, 'Remove user');
            }
        });
    }

    /* ── Event binding ──────────────────────────────────────────────── */
    // All delegated from #app (persistent). #us-body / #us-pagination are
    // replaced on each load(), so we never bind directly to them.
    function _bindAppEvents() {
        const app = document.getElementById('app');
        if (!app) return;

        app.addEventListener('click', e => {
            if (e.target.closest('#us-add-btn'))      { openAdd(); return; }
            if (e.target.closest('[data-us-retry]'))  { load();    return; }
            if (e.target.closest('#us-prev'))         { _page--; load(); return; }
            if (e.target.closest('#us-next'))         { _page++; load(); return; }

            const btn = e.target.closest('[data-action]');
            if (btn && !btn.disabled) {
                const action  = btn.dataset.action;
                const id      = btn.dataset.id;
                const promote = btn.dataset.promote === 'true';
                const name    = btn.dataset.name || '';
                if (action === 'role')   openRole(id, promote);
                if (action === 'remove') openRemove(id, name);
            }
        });

        app.addEventListener('change', e => {
            if (e.target.id === 'us-limit' || e.target.id === 'us-limit-pg') {
                _limit = parseInt(e.target.value, 10) || 50;
                _page  = 1;
                load();
            }
        });
    }

    /* ── Boot ───────────────────────────────────────────────────────── */
    function init() {
        if (!AuthManager.requireAuth()) return;

        UsersView.renderShell();
        _bindAppEvents();

        // Search (debounced)
        const searchInput = document.getElementById('us-search');
        if (searchInput) {
            searchInput.addEventListener('input', MSUI.debounce(() => {
                _search = searchInput.value.trim();
                _page   = 1;
                load();
            }, 320));
        }

        load();
    }

    return { init, load };
})();

document.addEventListener('DOMContentLoaded', UsersController.init);
window.UsersController = UsersController;
