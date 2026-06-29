/* audit/js/controller.js — NRS Campaign Tool audit log controller */
'use strict';

const AuditController = (() => {

    // ── Page state ───────────────────────────────────────────────────────
    const _state = {
        rows:    [],
        cursor:  '',
        hasMore: false,
        filters: { action: '', actor: '' },
        limit:   50,
        loading: false,
    };

    // CSV export columns
    const _CSV_COLUMNS = [
        { label: 'When',     value: r => r.at },
        { label: 'Actor',    key:   'actor_tag' },
        { label: 'Actor IR', key:   'actor_ir' },
        { label: 'Action',   key:   'action' },
        { label: 'Target',   key:   'target' },
        { label: 'IP',       key:   'ip' },
        { label: 'Meta',     value: r => typeof r.meta === 'object' ? JSON.stringify(r.meta) : r.meta },
    ];

    // ── Internal helpers ─────────────────────────────────────────────────

    // Find a loaded log row by id (for the detail modal)
    function _findLog(id) {
        return _state.rows.find(r => String(r.id) === String(id)) || null;
    }

    // Reset feed state and fetch from the top
    async function _reset() {
        _state.rows   = [];
        _state.cursor = '';
        _state.hasMore = false;
        AuditView.renderLoading();
        await _fetchNext();
    }

    // Fetch the next page and merge into state
    async function _fetchNext() {
        if (_state.loading) return;
        _state.loading = true;

        try {
            const json = await AuditModel.fetchLogs({
                action: _state.filters.action,
                actor:  _state.filters.actor,
                limit:  _state.limit,
                cursor: _state.cursor,
            });

            const incoming = json.logs || [];
            const nextCursor = json.next_cursor || '';
            _state.hasMore = !!nextCursor && incoming.length >= _state.limit;
            _state.cursor  = nextCursor;

            if (_state.rows.length === 0) {
                _state.rows = incoming;
                AuditView.renderTable(_state.rows);
            } else {
                _state.rows = _state.rows.concat(incoming);
                AuditView.appendRows(incoming);
            }

            AuditView.updateFooter(_state.rows.length, _state.hasMore);
        } catch (err) {
            console.error('Audit fetch error:', err);
            if (_state.rows.length === 0) {
                AuditView.renderError(err.message);
            } else {
                ToastManager.error('Failed to load more: ' + err.message);
            }
            AuditView.updateFooter(_state.rows.length, false);
        } finally {
            _state.loading = false;
            AuditView.setLoadMoreBusy(false);
        }
    }

    // ── Event wiring (delegated on document) ─────────────────────────────
    function _bindEvents() {
        const _debouncedReset = MSUI.debounce(() => _reset(), 350);

        document.addEventListener('input', e => {
            if (e.target.id === 'audit-filter-action') {
                _state.filters.action = e.target.value.trim();
                _debouncedReset();
            }
            if (e.target.id === 'audit-filter-actor') {
                _state.filters.actor = e.target.value.trim();
                _debouncedReset();
            }
        });

        document.addEventListener('change', e => {
            if (e.target.id === 'audit-limit-select') {
                _state.limit = Number(e.target.value) || 50;
                _reset();
            }
        });

        document.addEventListener('click', e => {
            // Load more
            if (e.target.closest('#audit-load-more')) {
                AuditView.setLoadMoreBusy(true);
                _fetchNext();
                return;
            }

            // Retry on error
            if (e.target.closest('[data-audit-retry]')) {
                _reset();
                return;
            }

            // Full-row details modal
            const metaBtn = e.target.closest('[data-audit-meta]');
            if (metaBtn) {
                const id  = metaBtn.getAttribute('data-log-id');
                const log = _findLog(id);
                if (log) AuditView.openDetailModal(log);
                return;
            }

            // Export CSV
            if (e.target.closest('#audit-export-btn')) {
                if (!_state.rows.length) {
                    ToastManager.info('No rows loaded to export.');
                    return;
                }
                const csv = MSUI.toCSV(_state.rows, _CSV_COLUMNS);
                MSUI.downloadCSV('audit-log.csv', csv);
                ToastManager.success('Exported ' + _state.rows.length + ' rows.');
            }
        });
    }

    // ── Public init ───────────────────────────────────────────────────────
    function init() {
        if (!AuthManager.requireAuth()) return;

        AuditView.renderShell(_state);
        _bindEvents();
        _reset();
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', AuditController.init);
window.AuditController = AuditController;
