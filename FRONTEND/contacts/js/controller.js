/* ============================================================
   contacts/js/controller.js  —  MailService CRM
   Wires ContactsModel ↔ ContactsView.
   ============================================================ */
'use strict';

const ContactsController = (() => {

    const M = ContactsModel;
    const V = ContactsView;

    let _searchTimer = null;
    let _modalMode   = 'create'; // 'create' | 'edit'
    let _editingId   = null;

    function _toast(msg, type = 'info') {
        if (window.ToastManager) ToastManager[type] ? ToastManager[type](msg) : ToastManager.info(msg);
    }

    /* ── Boot ──────────────────────────────────────────────────────────── */
    async function init() {
        if (!AuthManager.requireAuth()) return;
        V.renderShell();
        _bindToolbar();
        _bindModals();
        _bindDrawer();

        // Tags power the filter menu; load in parallel with contacts.
        M.fetchTags().then(tags => V.renderTagFilterMenu(tags, M.getFilters().tags)).catch(() => {});
        await _loadContacts();
    }

    async function _loadContacts(page) {
        V.showTableLoading();
        try {
            await M.fetchContacts(page);
            _renderList();
        } catch (err) {
            console.error('[Contacts] load failed:', err);
            V.showTableError(err.message);
        }
    }

    function _renderList() {
        const contacts   = M.get('contacts');
        const pagination = M.get('pagination');
        const sel        = M.get('selectedContact');
        V.renderTable(contacts, pagination, sel && sel.id);
        const filters = M.getFilters();
        V.renderActiveFilters(filters);
        V.updateTagFilterLabel(filters.tags.length);
        V.setClearVisible(M.activeFilterCount() > 0);
        _bindTableEvents();
    }

    /* ── Toolbar ───────────────────────────────────────────────────────── */
    function _bindToolbar() {
        document.getElementById('cr-search-input')?.addEventListener('input', e => {
            clearTimeout(_searchTimer);
            const v = e.target.value;
            _searchTimer = setTimeout(() => { M.setFilter('search', v.trim()); _loadContacts(1); }, 350);
        });

        document.getElementById('cr-filter-status')?.addEventListener('change', e => { M.setFilter('status', e.target.value); _loadContacts(1); });
        document.getElementById('cr-filter-type')?.addEventListener('change',   e => { M.setFilter('contact_type', e.target.value); _loadContacts(1); });
        document.getElementById('cr-filter-channel')?.addEventListener('change', e => { M.setFilter('channel', e.target.value); _loadContacts(1); });

        document.getElementById('cr-clear-filters')?.addEventListener('click', () => {
            M.clearFilters();
            const s = document.getElementById('cr-search-input'); if (s) s.value = '';
            ['cr-filter-status', 'cr-filter-type', 'cr-filter-channel'].forEach(id => { const el = document.getElementById(id); if (el) el.value = ''; });
            V.renderTagFilterMenu(M.get('tags'), []);
            _loadContacts(1);
        });

        // Tag filter dropdown
        document.getElementById('cr-tagfilter-btn')?.addEventListener('click', e => { e.stopPropagation(); V.toggleTagFilterMenu(); });
        document.getElementById('cr-tagfilter-menu')?.addEventListener('change', e => {
            const name = e.target.dataset.tagopt;
            if (!name) return;
            M.toggleTagFilter(name);
            V.updateTagFilterLabel(M.getFilters().tags.length);
            _loadContacts(1);
        });
        document.addEventListener('click', e => {
            const anchor = document.getElementById('cr-tagfilter-anchor');
            if (anchor && !anchor.contains(e.target)) V.toggleTagFilterMenu(false);
        });

        // Active-filter chip removal
        document.getElementById('cr-active-filters')?.addEventListener('click', e => {
            const fk = e.target.closest('[data-clear-filter]')?.dataset.clearFilter;
            const tg = e.target.closest('[data-clear-tag]')?.dataset.clearTag;
            if (fk) {
                M.setFilter(fk, '');
                const map = { status: 'cr-filter-status', contact_type: 'cr-filter-type', channel: 'cr-filter-channel' };
                const el = document.getElementById(map[fk]); if (el) el.value = '';
                _loadContacts(1);
            } else if (tg) {
                M.toggleTagFilter(tg);
                V.renderTagFilterMenu(M.get('tags'), M.getFilters().tags);
                _loadContacts(1);
            }
        });

        document.getElementById('cr-add-btn')?.addEventListener('click', () => {
            _modalMode = 'create'; _editingId = null;
            V.openContactModal('create', {});
        });
        document.getElementById('cr-import-btn')?.addEventListener('click', () => V.openImportModal());
    }

    /* ── Table (rebound after each render) ─────────────────────────────── */
    function _bindTableEvents() {
        document.querySelectorAll('#cr-table-region .cr-row').forEach(row => {
            const open = () => _openContact(row.dataset.id);
            row.addEventListener('click', open);
            row.addEventListener('keydown', e => { if (e.key === 'Enter') open(); });
        });
        document.getElementById('cr-page-prev')?.addEventListener('click', () => {
            const p = M.get('pagination'); if (p.page > 1) _loadContacts(p.page - 1);
        });
        document.getElementById('cr-page-next')?.addEventListener('click', () => {
            const p = M.get('pagination'); if (p.page < p.totalPages) _loadContacts(p.page + 1);
        });
    }

    /* ── Detail drawer ─────────────────────────────────────────────────── */
    async function _openContact(id) {
        V.drawerLoading();
        V.openDrawer();
        try {
            const c = await M.getContact(id);
            M.set('selectedContact', c);
            V.renderDrawer(c);
            _bindDrawerInner();
            _renderList(); // highlight active row
            _loadNotes(id);
            _loadActivity(id);
        } catch (err) {
            console.error('[Contacts] detail failed:', err);
            _toast('Could not load contact. ' + err.message, 'error');
            V.closeDrawer();
        }
    }

    async function _loadNotes(id) {
        try { V.renderNotes(await M.getNotes(id)); }
        catch (err) { console.error('[Contacts] notes failed:', err); }
    }

    async function _loadActivity(id) {
        try { V.renderActivity(await M.getActivity(id)); }
        catch (err) { console.error('[Contacts] activity failed:', err); }
    }

    function _bindDrawer() {
        document.getElementById('cr-drawer-backdrop')?.addEventListener('click', V.closeDrawer);
        document.addEventListener('keydown', e => { if (e.key === 'Escape') V.closeDrawer(); });
    }

    // Bound each time drawer content is (re)rendered.
    function _bindDrawerInner() {
        const sel = () => M.get('selectedContact');

        document.getElementById('cr-drawer-close')?.addEventListener('click', V.closeDrawer);

        document.getElementById('cr-drawer-tabs')?.addEventListener('click', e => {
            const tab = e.target.closest('.cr-tab'); if (tab) V.switchTab(tab.dataset.tab);
        });

        document.getElementById('cr-drawer-edit')?.addEventListener('click', () => {
            const c = sel(); if (!c) return;
            _modalMode = 'edit'; _editingId = c.id;
            V.openContactModal('edit', c);
        });

        document.getElementById('cr-drawer-delete')?.addEventListener('click', async () => {
            const c = sel(); if (!c) return;
            if (!confirm(`Delete contact "${c.full_name}"? This cannot be undone.`)) return;
            try {
                await M.deleteContact(c.id);
                _toast('Contact deleted.', 'success');
                V.closeDrawer();
                M.set('selectedContact', null);
                await _loadContacts(M.get('pagination').page);
            } catch (err) {
                _toast('Delete failed. ' + err.message, 'error');
            }
        });

        // Notes
        document.getElementById('cr-note-add')?.addEventListener('click', async () => {
            const c = sel(); if (!c) return;
            const input = document.getElementById('cr-note-input');
            const body  = (input?.value || '').trim();
            if (!body) { _toast('Note is empty.', 'warning'); return; }
            const pinned = document.getElementById('cr-note-pin')?.checked;
            try {
                await M.addNote(c.id, body, pinned);
                input.value = '';
                const pin = document.getElementById('cr-note-pin'); if (pin) pin.checked = false;
                _loadNotes(c.id);
            } catch (err) { _toast('Could not add note. ' + err.message, 'error'); }
        });

        document.getElementById('cr-notes-list')?.addEventListener('click', async e => {
            const id = e.target.closest('[data-del-note]')?.dataset.delNote;
            if (!id) return;
            try { await M.deleteNote(id); _loadNotes(sel().id); }
            catch (err) { _toast('Could not delete note. ' + err.message, 'error'); }
        });
    }

    /* ── Modals (create/edit + import) ─────────────────────────────────── */
    function _bindModals() {
        document.getElementById('cr-modal-close')?.addEventListener('click', V.closeContactModal);
        document.getElementById('cr-modal-cancel')?.addEventListener('click', V.closeContactModal);
        document.getElementById('cr-modal-backdrop')?.addEventListener('click', V.closeContactModal);
        document.getElementById('cr-modal-save')?.addEventListener('click', _saveContact);

        document.getElementById('cr-import-close')?.addEventListener('click', V.closeImportModal);
        document.getElementById('cr-import-cancel')?.addEventListener('click', V.closeImportModal);
        document.getElementById('cr-import-backdrop')?.addEventListener('click', V.closeImportModal);
        document.getElementById('cr-import-run')?.addEventListener('click', _runImport);

        // Live preview for import textarea (delegated since it's injected)
        document.getElementById('cr-import-body')?.addEventListener('input', e => {
            if (e.target.id === 'cr-import-text') {
                V.renderImportPreview(M.parseCSV(e.target.value));
            }
        });
    }

    async function _saveContact() {
        const data = V.readContactForm();
        if (!data.full_name) { _toast('Full name is required.', 'warning'); return; }
        const btn = document.getElementById('cr-modal-save');
        btn.disabled = true;
        try {
            if (_modalMode === 'edit' && _editingId) {
                const updated = await M.updateContact(_editingId, data);
                _toast('Contact updated.', 'success');
                V.closeContactModal();
                // refresh drawer if open on this contact
                if (M.get('selectedContact') && M.get('selectedContact').id === _editingId) {
                    M.set('selectedContact', updated);
                    V.renderDrawer(updated);
                    _bindDrawerInner();
                    _loadNotes(_editingId);
                    _loadActivity(_editingId);
                }
                await _loadContacts(M.get('pagination').page);
            } else {
                await M.createContact(data);
                _toast('Contact created.', 'success');
                V.closeContactModal();
                await _loadContacts(1);
            }
        } catch (err) {
            _toast('Save failed. ' + err.message, 'error');
        } finally {
            btn.disabled = false;
        }
    }

    async function _runImport() {
        const rows = M.parseCSV(V.getImportText());
        if (!rows.length) { _toast('Nothing to import.', 'warning'); return; }
        const btn = document.getElementById('cr-import-run');
        btn.disabled = true; btn.textContent = 'Importing…';
        try {
            const res = await M.importContacts(rows);
            const n = res && res.imported != null ? res.imported : rows.length;
            _toast(`Imported ${n} contact(s).`, 'success');
            V.closeImportModal();
            await _loadContacts(1);
        } catch (err) {
            _toast('Import failed. ' + err.message, 'error');
        } finally {
            btn.disabled = false; btn.textContent = 'Import';
        }
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', ContactsController.init);
window.ContactsController = ContactsController;
