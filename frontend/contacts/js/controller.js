/* ============================================================
   contacts/js/controller.js  —  E-mailing Client CRM
   Wires ContactsModel (read-only directory) ↔ ContactsView.
   The directory is a projection over taxpayer_details ∪
   consultants — list + filter + a read-only detail drawer.
   No create / edit / delete / notes (each source owns writes).
   ============================================================ */
'use strict';

const ContactsController = (() => {

    const M = ContactsModel;
    const V = ContactsView;

    let _searchTimer = null;
    let _stateTimer  = null;
    let _officeTimer = null;

    /* ── Boot ──────────────────────────────────────────────────────────── */
    async function init() {
        if (!AuthManager.requireAuth()) return;
        V.renderShell();
        _bindToolbar();
        _bindDrawer();
        await _load();
    }

    async function _load(page) {
        V.showTableLoading();
        try {
            await M.fetchDirectory(page);
            _renderList();
        } catch (err) {
            console.error('[Contacts] load failed:', err);
            V.showTableError(err.message);
        }
    }

    function _renderList() {
        const entries    = M.get('entries');
        const pagination = M.get('pagination');
        const sel        = M.get('selected');
        V.renderTable(entries, pagination, sel ? `${sel.type}:${sel.id}` : null);
        V.renderActiveFilters(M.getFilters());
        V.setClearVisible(M.activeFilterCount() > 0);
        _bindTableEvents();
    }

    /* ── Toolbar (search / source / status / state / office) ───────────── */
    function _bindToolbar() {
        document.getElementById('cr-search-input')?.addEventListener('input', e => {
            clearTimeout(_searchTimer);
            const v = e.target.value;
            _searchTimer = setTimeout(() => { M.setFilter('search', v.trim()); _load(1); }, 350);
        });
        document.getElementById('cr-filter-state')?.addEventListener('input', e => {
            clearTimeout(_stateTimer);
            const v = e.target.value;
            _stateTimer = setTimeout(() => { M.setFilter('state', v.trim()); _load(1); }, 350);
        });
        document.getElementById('cr-filter-office')?.addEventListener('input', e => {
            clearTimeout(_officeTimer);
            const v = e.target.value;
            _officeTimer = setTimeout(() => { M.setFilter('tax_office', v.trim()); _load(1); }, 350);
        });

        document.getElementById('cr-filter-type')?.addEventListener('change',   e => { M.setFilter('type', e.target.value);   _load(1); });
        document.getElementById('cr-filter-status')?.addEventListener('change', e => { M.setFilter('status', e.target.value); _load(1); });

        document.getElementById('cr-clear-filters')?.addEventListener('click', () => {
            M.clearFilters();
            ['cr-search-input', 'cr-filter-state', 'cr-filter-office', 'cr-filter-type', 'cr-filter-status']
                .forEach(id => { const el = document.getElementById(id); if (el) el.value = ''; });
            _load(1);
        });

        // Active-filter chip removal
        document.getElementById('cr-active-filters')?.addEventListener('click', e => {
            const fk = e.target.closest('[data-clear-filter]')?.dataset.clearFilter;
            if (!fk) return;
            M.setFilter(fk, '');
            const map = { type: 'cr-filter-type', status: 'cr-filter-status', state: 'cr-filter-state', tax_office: 'cr-filter-office' };
            const el = document.getElementById(map[fk]); if (el) el.value = '';
            _load(1);
        });
    }

    /* ── Table (rebound after each render) ─────────────────────────────── */
    function _bindTableEvents() {
        document.querySelectorAll('#cr-table-region .cr-row').forEach(row => {
            const open = () => _openEntry(row.dataset.type, row.dataset.id);
            row.addEventListener('click', open);
            row.addEventListener('keydown', e => { if (e.key === 'Enter') open(); });
        });
        document.getElementById('cr-page-prev')?.addEventListener('click', () => {
            const p = M.get('pagination'); if (p.page > 1) _load(p.page - 1);
        });
        document.getElementById('cr-page-next')?.addEventListener('click', () => {
            const p = M.get('pagination'); if (p.page < p.totalPages) _load(p.page + 1);
        });
    }

    /* ── Read-only detail drawer ───────────────────────────────────────── */
    function _openEntry(type, id) {
        const entry = M.getEntry(type, id);   // straight from the in-memory page — no per-row GET
        if (!entry) return;
        M.set('selected', entry);
        V.renderDrawer(entry);
        V.openDrawer();
        document.getElementById('cr-drawer-close')?.addEventListener('click', _closeDrawer);
        _renderList(); // highlight the active row
    }

    function _closeDrawer() {
        V.closeDrawer();
        M.set('selected', null);
        _renderList();
    }

    function _bindDrawer() {
        document.getElementById('cr-drawer-backdrop')?.addEventListener('click', _closeDrawer);
        document.addEventListener('keydown', e => { if (e.key === 'Escape') _closeDrawer(); });
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', ContactsController.init);
window.ContactsController = ContactsController;
