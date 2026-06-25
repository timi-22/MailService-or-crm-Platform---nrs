/* ============================================================
   tickets/js/controller.js  —  E-mailing Client Support Desk
   Wires TicketsModel ↔ TicketsView.
   ============================================================ */
'use strict';

const TicketsController = (() => {

    const M = TicketsModel;
    const V = TicketsView;

    let _searchTimer  = null;
    let _assignTimer  = null;
    let _contactTimer = null;
    let _view = 'list'; // 'list' | 'detail'

    function _toast(msg, type = 'info') {
        if (window.ToastManager) (ToastManager[type] || ToastManager.info)(msg);
    }

    /* ── Boot ──────────────────────────────────────────────────────────── */
    async function init() {
        if (!AuthManager.requireAuth()) return;
        _renderListPage();
    }

    async function _renderListPage() {
        _view = 'list';
        V.renderShell();
        _bindShell();
        V.showListLoading();
        // stats + first page in parallel
        M.fetchStats().then(s => V.renderStats(s)).catch(() => V.renderStats(null));
        await _loadTickets(M.get('pagination').page);
    }

    async function _loadTickets(page) {
        V.showListLoading();
        try {
            await M.fetchTickets(page);
            V.renderList(M.get('tickets'), M.get('pagination'));
            V.setClearVisible(M.activeFilterCount() > 0);
            _bindListEvents();
        } catch (err) {
            console.error('[Tickets] load failed:', err);
            V.showListError(err.message);
        }
    }

    /* ── Shell bindings (toolbar + stats + new) ────────────────────────── */
    function _bindShell() {
        document.getElementById('tk-new-btn')?.addEventListener('click', () => _openNew());

        document.getElementById('tk-search-input')?.addEventListener('input', e => {
            clearTimeout(_searchTimer);
            const v = e.target.value;
            _searchTimer = setTimeout(() => { M.setFilter('search', v.trim()); _loadTickets(1); }, 350);
        });
        document.getElementById('tk-filter-status')?.addEventListener('change', e => { M.setFilter('status', e.target.value); _refreshStatSelection(); _loadTickets(1); });
        document.getElementById('tk-filter-priority')?.addEventListener('change', e => { M.setFilter('priority', e.target.value); _loadTickets(1); });
        document.getElementById('tk-filter-assignee')?.addEventListener('input', e => {
            clearTimeout(_assignTimer);
            const v = e.target.value;
            _assignTimer = setTimeout(() => { M.setFilter('assigned_to', v.trim()); _loadTickets(1); }, 350);
        });

        document.getElementById('tk-clear-filters')?.addEventListener('click', () => {
            M.clearFilters();
            ['tk-search-input', 'tk-filter-status', 'tk-filter-priority', 'tk-filter-assignee'].forEach(id => { const el = document.getElementById(id); if (el) el.value = ''; });
            V.setActiveStat(null);
            _loadTickets(1);
        });

        // Stat cards act as quick status filters.
        document.getElementById('tk-stats')?.addEventListener('click', e => {
            const card = e.target.closest('.tk-stat'); if (!card) return;
            const key = card.dataset.stat;
            const statusMap = { open: 'OPEN', in_progress: 'IN_PROGRESS', on_hold: 'ON_HOLD', resolved: 'RESOLVED' };
            if (key === 'total') {
                M.clearFilters();
                ['tk-search-input', 'tk-filter-status', 'tk-filter-priority', 'tk-filter-assignee'].forEach(id => { const el = document.getElementById(id); if (el) el.value = ''; });
                V.setActiveStat(null);
            } else if (key === 'overdue') {
                // Overdue is a read-only KPI — there is no server-side overdue
                // filter, so clicking must not fake a selection or reload the list.
                return;
            } else if (statusMap[key]) {
                M.clearFilters();
                M.setFilter('status', statusMap[key]);
                const sel = document.getElementById('tk-filter-status'); if (sel) sel.value = statusMap[key];
                ['tk-search-input', 'tk-filter-priority', 'tk-filter-assignee'].forEach(id => { const el = document.getElementById(id); if (el) el.value = ''; });
                V.setActiveStat(key);
            }
            _loadTickets(1);
        });
    }

    function _refreshStatSelection() {
        const status = M.getFilters().status;
        const rev = { OPEN: 'open', IN_PROGRESS: 'in_progress', ON_HOLD: 'on_hold', RESOLVED: 'resolved' };
        V.setActiveStat(rev[status] || null);
    }

    function _bindListEvents() {
        document.querySelectorAll('#tk-list-region .tk-row').forEach(row => {
            const open = () => _openDetail(row.dataset.id);
            row.addEventListener('click', open);
            row.addEventListener('keydown', e => { if (e.key === 'Enter') open(); });
        });
        document.getElementById('tk-page-prev')?.addEventListener('click', () => { const p = M.get('pagination'); if (p.page > 1) _loadTickets(p.page - 1); });
        document.getElementById('tk-page-next')?.addEventListener('click', () => { const p = M.get('pagination'); if (p.page < p.totalPages) _loadTickets(p.page + 1); });
    }

    /* ── Detail ────────────────────────────────────────────────────────── */
    async function _openDetail(id) {
        _view = 'detail';
        V.renderDetailLoading();
        try {
            const t = await M.getTicket(id);
            V.renderDetail(t);
            _bindDetail();
            _loadComments(id);
        } catch (err) {
            console.error('[Tickets] detail failed:', err);
            _toast('Could not load ticket. ' + err.message, 'error');
            _renderListPage();
        }
    }

    async function _loadComments(id) {
        try { V.renderComments(await M.fetchComments(id, M.get('includeInternal'))); }
        catch (err) { console.error('[Tickets] comments failed:', err); }
    }

    function _bindDetail() {
        const t = M.get('current');

        document.getElementById('tk-back-btn')?.addEventListener('click', _renderListPage);

        // show/hide resolution box when status implies resolved/closed
        document.getElementById('tk-ctl-status')?.addEventListener('change', e => {
            const wrap = document.getElementById('tk-resolution-wrap');
            if (wrap) wrap.style.display = ['RESOLVED', 'CLOSED'].includes(e.target.value) ? '' : 'none';
        });

        document.getElementById('tk-save-changes')?.addEventListener('click', async () => {
            const patch = {
                status:   document.getElementById('tk-ctl-status')?.value,
                priority: document.getElementById('tk-ctl-priority')?.value,
                category: document.getElementById('tk-ctl-category')?.value,
            };
            const assignee = document.getElementById('tk-ctl-assignee')?.value.trim();
            if (assignee) patch.assigned_to_name = assignee;
            const resBox = document.getElementById('tk-ctl-resolution');
            if (resBox && ['RESOLVED', 'CLOSED'].includes(patch.status)) {
                patch.resolution_notes = resBox.value.trim();
            }
            const btn = document.getElementById('tk-save-changes');
            btn.disabled = true; btn.textContent = 'Saving…';
            try {
                const updated = await M.updateTicket(t.id, patch);
                _toast('Ticket updated.', 'success');
                V.renderDetail(updated);
                _bindDetail();
                _loadComments(updated.id);
            } catch (err) {
                _toast('Update failed. ' + err.message, 'error');
                btn.disabled = false; btn.textContent = 'Save changes';
            }
        });

        document.getElementById('tk-comment-send')?.addEventListener('click', async () => {
            const input = document.getElementById('tk-comment-input');
            const body = (input?.value || '').trim();
            if (!body) { _toast('Message is empty.', 'warning'); return; }
            const internal = document.getElementById('tk-comment-internal')?.checked;
            const btn = document.getElementById('tk-comment-send');
            btn.disabled = true;
            try {
                await M.addComment(t.id, body, internal);
                input.value = '';
                const chk = document.getElementById('tk-comment-internal'); if (chk) chk.checked = false;
                await _loadComments(t.id);
            } catch (err) {
                _toast('Could not send. ' + err.message, 'error');
            } finally {
                btn.disabled = false;
            }
        });
    }

    /* ── New ticket modal ──────────────────────────────────────────────── */
    function _openNew() {
        V.openNewModal();
        _bindNewModal();
    }

    let _newModalBound = false;
    let _contactResults = [];
    function _bindNewModal() {
        _contactResults = [];
        // body content is re-rendered each open; bind contact-search every time.
        document.getElementById('tk-contact-search')?.addEventListener('input', e => {
            clearTimeout(_contactTimer);
            const q = e.target.value.trim();
            if (q.length < 2) { V.hideContactResults(); return; }
            _contactTimer = setTimeout(async () => {
                _contactResults = await M.searchContacts(q);
                V.renderContactResults(_contactResults);
            }, 300);
        });
        document.getElementById('tk-contact-results')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-cid]'); if (!btn) return;
            const c = _contactResults.find(x => String(x.id) === String(btn.dataset.cid));
            if (c) V.prefillContact(c);
            V.hideContactResults();
        });

        if (_newModalBound) return;
        _newModalBound = true;
        document.getElementById('tk-new-close')?.addEventListener('click', V.closeNewModal);
        document.getElementById('tk-new-cancel')?.addEventListener('click', V.closeNewModal);
        document.getElementById('tk-modal-backdrop')?.addEventListener('click', V.closeNewModal);
        document.getElementById('tk-new-create')?.addEventListener('click', _createTicket);
    }

    async function _createTicket() {
        const data = V.readNewForm();
        if (!data.subject) { _toast('Subject is required.', 'warning'); return; }
        const btn = document.getElementById('tk-new-create');
        btn.disabled = true; btn.textContent = 'Creating…';
        try {
            const created = await M.createTicket(data);
            _toast('Ticket created.', 'success');
            V.closeNewModal();
            M.fetchStats().then(s => { if (_view === 'list') V.renderStats(s); }).catch(() => {});
            if (created && created.id) _openDetail(created.id);
            else _loadTickets(1);
        } catch (err) {
            _toast('Could not create ticket. ' + err.message, 'error');
        } finally {
            btn.disabled = false; btn.textContent = 'Create Ticket';
        }
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', TicketsController.init);
window.TicketsController = TicketsController;
