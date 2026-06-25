/* ============================================================
   past-emails/js/controller.js — E-mailing Client
   Wires PastEmailsModel ↔ PastEmailsView.
   ============================================================ */
'use strict';

const PastEmailsController = (() => {

    const M = PastEmailsModel;
    const V = PastEmailsView;

    let _currentView = 'logs'; // 'logs' | 'groups'
    let _filterDebounce = null;
    let _allLogs = [];          // cache for grouped export

    // ── Boot ──────────────────────────────────────────────────────────
    async function init() {
        V.renderPage();
        _bindNav();
        _bindFilters();
        _bindModal();
        _bindExport();
        await _loadAll();
    }

    // ── Load everything ───────────────────────────────────────────────
    async function _loadAll() {
        V.showLoading();
        try {
            await M.fetchLogs({ limit: 50000 });
            _allLogs = M.getFiltered().slice(); // keep a full copy
            _populateOfficeFilter();
            _refreshSummary();
            _renderCurrentView();
        } catch (err) {
            console.error('[PastEmails] Load error:', err);
            if (window.ToastManager) ToastManager.error('Failed to load email logs.');
            document.getElementById('pe-main-content').innerHTML =
                `<div class="pe-empty"><p>Failed to load data. Please try again.</p></div>`;
        }
    }

    function _refreshSummary() {
        const s = M.computeSummary(M.getFiltered());
        V.renderSummary(s);
    }

    function _renderCurrentView() {
        if (_currentView === 'logs') {
            _renderLogsView();
        } else {
            _renderGroupsView();
        }
    }

    function _renderLogsView() {
        const page = M.getPage(M.getCurrentPage());
        V.renderLogs(page, M);
        V.setSectionLabel('logs', M.getTotalFiltered());
        _bindTableEvents();
    }

    function _renderGroupsView() {
        const groups = M.getGroupedFiltered();
        V.renderGroups(groups);
        V.setSectionLabel('groups', groups.length);
        _bindGroupEvents();
    }

    // ── Nav tabs ──────────────────────────────────────────────────────
    function _bindNav() {
        document.getElementById('pe-view-tabs')?.addEventListener('click', e => {
            const tab = e.target.closest('.pe-view-tab');
            if (!tab) return;
            const view = tab.dataset.view;
            if (view === _currentView) return;
            _currentView = view;
            document.querySelectorAll('.pe-view-tab').forEach(t => t.classList.toggle('active', t.dataset.view === view));
            _renderCurrentView();
        });
    }

    // ── Filters ───────────────────────────────────────────────────────
    function _bindFilters() {
        const inputs = [
            { id: 'pe-filter-from',       key: 'fromAddress' },
            { id: 'pe-filter-to',         key: 'toAddress' },
            { id: 'pe-filter-subject',    key: 'subject' },
            { id: 'pe-filter-date-from',  key: 'dateFrom' },
            { id: 'pe-filter-date-to',    key: 'dateTo' },
        ];
        inputs.forEach(({ id, key }) => {
            document.getElementById(id)?.addEventListener('input', e => {
                clearTimeout(_filterDebounce);
                _filterDebounce = setTimeout(() => {
                    M.setFilter(key, e.target.value.trim());
                    _refreshSummary();
                    _renderCurrentView();
                }, 280);
            });
        });

        document.getElementById('pe-filter-status')?.addEventListener('change', e => {
            M.setFilter('status', e.target.value);
            _refreshSummary();
            _renderCurrentView();
        });

        document.getElementById('pe-filter-attachment')?.addEventListener('change', e => {
            M.setFilter('hasAttachment', e.target.value);
            _refreshSummary();
            _renderCurrentView();
        });

        document.getElementById('pe-filter-office')?.addEventListener('change', e => {
            M.setFilter('office', e.target.value);
            _refreshSummary();
            _renderCurrentView();
        });

        document.getElementById('pe-filter-clear')?.addEventListener('click', () => {
            M.clearFilters();
            ['pe-filter-from','pe-filter-to','pe-filter-subject',
             'pe-filter-date-from','pe-filter-date-to'].forEach(id => {
                const el = document.getElementById(id);
                if (el) el.value = '';
            });
            document.getElementById('pe-filter-status').value = '';
            document.getElementById('pe-filter-attachment').value = '';
            const officeSel = document.getElementById('pe-filter-office');
            if (officeSel) officeSel.value = '';
            _refreshSummary();
            _renderCurrentView();
        });
    }

    // Fill the Office filter from the office ids present in the loaded logs. Called
    // once after the initial load; the option set is whatever the caller's coverage
    // scope returned (NATIONAL → every office that sent mail; OFFICE → just theirs).
    function _populateOfficeFilter() {
        const sel = document.getElementById('pe-filter-office');
        if (!sel) return;
        const ids = M.getOfficeOptions();
        const current = sel.value;
        sel.innerHTML = '<option value="">All Offices</option>' +
            ids.map(id => `<option value="${id}">Office ${id}</option>`).join('');
        sel.value = current; // preserve a selection across re-population
    }

    // ── Table events (logs view) ──────────────────────────────────────
    function _bindTableEvents() {
        // Sort headers
        document.querySelectorAll('.pe-logs-table th[data-sort]').forEach(th => {
            th.addEventListener('click', () => {
                M.setSort(th.dataset.sort);
                _renderLogsView();
            });
        });

        // Row click → open modal
        document.getElementById('pe-logs-table')?.addEventListener('click', e => {
            const row = e.target.closest('tr[data-log-id]');
            if (!row) return;
            const id  = row.dataset.logId;
            const log = M.getFiltered().find(l => l.email_id === id);
            if (log) V.openLogModal(log);
        });

        // Pagination clicks
        document.addEventListener('click', e => {
            const btn = e.target.closest('.pe-page-btn[data-page]');
            if (!btn || btn.disabled) return;
            const page = parseInt(btn.dataset.page, 10);
            if (!page || page < 1 || page > M.getTotalPages()) return;
            const rows = M.getPage(page);
            V.renderLogs(rows, M);
            _bindTableEvents();
            window.scrollTo({ top: 0, behavior: 'smooth' });
        });
    }

    // ── Group events ──────────────────────────────────────────────────
    function _bindGroupEvents() {
        // Expand/collapse
        document.getElementById('pe-groups-list')?.addEventListener('click', e => {
            const hdr = e.target.closest('[data-group-idx]');
            if (hdr) {
                const card = hdr.closest('.pe-group-card');
                if (card) card.classList.toggle('open');
                return;
            }
            // Row click inside group → modal
            const row = e.target.closest('tr[data-log-id]');
            if (row) {
                const id  = row.dataset.logId;
                const log = M.getFiltered().find(l => l.email_id === id);
                if (log) V.openLogModal(log);
                return;
            }
            // Export group button
            const expBtn = e.target.closest('[data-export-group]');
            if (expBtn) {
                const gi     = parseInt(expBtn.dataset.exportGroup, 10);
                const groups = M.getGroupedFiltered();
                if (groups[gi]) M.exportCSV(groups[gi].logs);
            }
        });
    }

    // ── Modal ─────────────────────────────────────────────────────────
    function _bindModal() {
        document.getElementById('pe-modal-close')?.addEventListener('click', V.closeLogModal);
        document.getElementById('pe-modal-backdrop')?.addEventListener('click', V.closeLogModal);
        document.addEventListener('keydown', e => {
            if (e.key === 'Escape') V.closeLogModal();
        });
    }

    // ── Export ────────────────────────────────────────────────────────
    function _bindExport() {
        document.getElementById('pe-export-btn')?.addEventListener('click', () => {
            const rows = M.getFiltered();
            if (!rows.length) {
                if (window.ToastManager) ToastManager.warning('No data to export.');
                return;
            }
            M.exportAll();
            if (window.ToastManager) ToastManager.success(`Exporting ${rows.length.toLocaleString()} records…`);
        });
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', PastEmailsController.init);
window.PastEmailsController = PastEmailsController;