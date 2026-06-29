/* email-deliverability/js/controller.js — NRS Campaign Tool suppression ledger */
'use strict';

const DeliverController = (() => {
    const _debouncedSearch = MSUI.debounce(() => {
        const val = document.getElementById('dlv-search')?.value || '';
        if (DeliverModel.setSearch(val)) _loadTable();
    }, 300);

    /* ── Boot ────────────────────────────────────────────────────────── */
    async function init() {
        if (!AuthManager.requireAuth()) return;

        DeliverView.renderLoading();

        try {
            const { items, total, threshold } = await DeliverModel.fetchPage();
            const state = DeliverModel.getState();
            DeliverView.renderShell();
            DeliverView.renderMeta(state);
            DeliverView.renderPageSizeSelect(state.limit);
            DeliverView.renderTable(items, state);
            DeliverView.renderPagination(state);
            _bindControls();
        } catch (err) {
            console.error('Deliverability init error:', err);
            DeliverView.renderError(err.message);
            document.addEventListener('click', e => {
                if (e.target.closest('[data-dlv-retry]')) init();
            }, { once: true });
        }
    }

    /* ── Load table region only (shell stays, search keeps focus) ────── */
    async function _loadTable() {
        DeliverView.renderTableLoading();
        try {
            const { items } = await DeliverModel.fetchPage();
            const state = DeliverModel.getState();
            DeliverView.renderMeta(state);
            DeliverView.renderTable(items, state);
            DeliverView.renderPagination(state);
            _bindPagerButtons();
        } catch (err) {
            console.error('Deliverability load error:', err);
            ToastManager.error(err.message || 'Failed to load ledger.');
        }
    }

    /* ── Wire up controls (called after shell render) ────────────────── */
    function _bindControls() {
        const searchEl = document.getElementById('dlv-search');
        if (searchEl) searchEl.addEventListener('input', _debouncedSearch);

        const limitEl = document.getElementById('dlv-limit');
        if (limitEl) {
            limitEl.addEventListener('change', () => {
                if (DeliverModel.setLimit(limitEl.value)) _loadTable();
            });
        }

        _bindPagerButtons();

        // Table action delegation (remove buttons)
        document.addEventListener('click', _handleTableClick);
    }

    function _bindPagerButtons() {
        document.getElementById('dlv-prev')?.addEventListener('click', () => {
            if (DeliverModel.prevPage()) _loadTable();
        });
        document.getElementById('dlv-next')?.addEventListener('click', () => {
            if (DeliverModel.nextPage()) _loadTable();
        });
    }

    /* ── Remove (un-suppress) a ledger entry ─────────────────────────── */
    function _handleTableClick(e) {
        const btn = e.target.closest('[data-dlv-remove]');
        if (!btn) return;
        const email = btn.getAttribute('data-dlv-remove');
        if (!email) return;

        DeliverView.openRemoveModal(email, async () => {
            btn.disabled = true;
            try {
                const json = await DeliverModel.deleteEntry(email);
                ToastManager.success(json.message || `${email} removed from suppression ledger.`);
                await _loadTable();
            } catch (err) {
                console.error('Remove error:', err);
                ToastManager.error(err.message || 'Failed to remove entry.');
                btn.disabled = false;
            }
        });
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', DeliverController.init);
window.DeliverController = DeliverController;
