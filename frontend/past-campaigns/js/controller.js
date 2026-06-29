/* past-campaigns/js/controller.js — NRS Campaign Tool past-campaigns controller */
'use strict';

const PastController = (() => {

    // Single source of truth for the page.
    const state = {
        tab: 'list',                 // 'list' | 'tags'
        isAdmin: false,              // gates SMS/RCS out of the channel filter
        options: { tags: [], actors: [], senders: [] },
        optionsLoaded: false,
        filters: {
            search: '', actor: '', campaign_tag: '', campaign_id: '',
            channel: '', provider: '', sender: '', status: '',
            date_from: '', date_to: '',
            sort_by: '', sort_dir: 'desc',
            page: 1, limit: 50,
        },
        drillTag: null,              // active group-by-tag drill-down tag
        drill: { page: 1, limit: 50 },
        currentDetail: null,         // record behind the open detail modal (for Print)
    };

    /* ── List tab ───────────────────────────────────────────────────────── */
    async function ensureOptions() {
        if (state.optionsLoaded) return;
        try {
            state.options = await PastModel.fetchOptions();
        } catch (err) {
            console.error('Options load error:', err);
            state.options = { tags: [], actors: [], senders: [] };
        }
        state.optionsLoaded = true;
    }

    // is_superadmin gates SMS/RCS out of the channel filter for regular users.
    async function ensureProfile() {
        try {
            const p = await AuthNavModel.fetchProfile();
            state.isAdmin = !!(p && p.is_superadmin);
        } catch (_) {
            state.isAdmin = false;
        }
    }

    async function showList() {
        state.tab = 'list';
        await Promise.all([ensureOptions(), ensureProfile()]);
        PastView.renderListLayout(state, state.options);
        loadList();
    }

    async function loadList() {
        PastView.renderListLoading();
        try {
            const { rows, pagination } = await PastModel.fetchLogs(state.filters);
            PastView.renderList(state, rows, pagination);
        } catch (err) {
            console.error('List load error:', err);
            PastView.renderListError(err.message);
            ToastManager.error('Failed to load campaigns.');
        }
    }

    function resetFilters() {
        Object.assign(state.filters, {
            search: '', actor: '', campaign_tag: '', campaign_id: '',
            channel: '', provider: '', sender: '', status: '',
            date_from: '', date_to: '', sort_by: '', sort_dir: 'desc', page: 1,
        });
    }

    /* ── Tags tab ───────────────────────────────────────────────────────── */
    async function showTags() {
        state.tab = 'tags';
        if (state.drillTag) { loadDrilldown(); return; }
        PastView.renderTagsLoading();
        try {
            const groups = await PastModel.fetchTagGroups();
            PastView.renderTagGroups(groups);
        } catch (err) {
            console.error('Tag groups load error:', err);
            PastView.renderTagsError(err.message);
            ToastManager.error('Failed to load tags.');
        }
    }

    function openDrilldown(tag) {
        state.drillTag = tag;
        state.drill.page = 1;
        loadDrilldown();
    }

    async function loadDrilldown() {
        const tag = state.drillTag;
        PastView.renderDrilldownLoading(tag);
        try {
            const { rows, pagination } = await PastModel.fetchByTag(tag, state.drill.page, state.drill.limit);
            PastView.renderDrilldown(tag, rows, pagination);
        } catch (err) {
            console.error('Drilldown load error:', err);
            PastView.renderDrilldownError(tag, err.message);
            ToastManager.error('Failed to load campaigns for this tag.');
        }
    }

    function backToTags() {
        state.drillTag = null;
        showTags();
    }

    /* ── Detail + retry ─────────────────────────────────────────────────── */
    async function openDetail(channel, id) {
        MSUI.modal.open({ title: 'Loading…', body: MSUI.spinner('Loading detail…'), size: 'lg' });
        try {
            const d = await PastModel.fetchDetail(channel, id);
            if (!d) { MSUI.modal.close(); ToastManager.error('Log not found.'); return; }
            state.currentDetail = d;
            PastView.openDetail(d);
        } catch (err) {
            MSUI.modal.close();
            console.error('Detail load error:', err);
            ToastManager.error(err.message || 'Failed to load detail.');
        }
    }

    async function doRetry(channel, id, btn) {
        if (btn) { btn.disabled = true; }
        try {
            const res = await PastModel.retry(channel, id);
            const status = (res && res.status) || 'queued';
            PastView.updateRowStatus(id, channel, status);
            ToastManager.success('Send re-queued.');
            // Reflect in an open modal (swap Retry → none, update is handled on next open).
            if (MSUI.modal.isOpen()) MSUI.modal.close();
        } catch (err) {
            console.error('Retry error:', err);
            ToastManager.error(err.message || 'Retry failed.');
            if (btn) btn.disabled = false;
        }
    }

    /* ── Tab switching ──────────────────────────────────────────────────── */
    function switchTab(tab) {
        // Re-clicking the active Tags tab while drilled in returns to the grid.
        if (tab === state.tab) {
            if (tab === 'tags' && state.drillTag) { state.drillTag = null; showTags(); }
            return;
        }
        // Re-render shell to flip the active tab indicator, then render the panel.
        PastView.renderShell(tab);
        if (tab === 'list') showList();
        else showTags();
    }

    /* ── Event delegation (bound once on #app) ──────────────────────────── */
    const onSearch = MSUI.debounce(() => {
        const inp = document.getElementById('pc-search');
        state.filters.search = inp ? inp.value.trim() : '';
        state.filters.page = 1;
        loadList();
    }, 350);

    function bindEvents() {
        const app = document.getElementById('app');
        if (!app) return;

        // Debounced search.
        app.addEventListener('input', e => {
            if (e.target && e.target.id === 'pc-search') onSearch();
        });

        // Selects / date / provider changes (filter the list).
        app.addEventListener('change', e => {
            const t = e.target;
            if (!t) return;
            const map = {
                'pc-f-actor': 'actor', 'pc-f-tag': 'campaign_tag', 'pc-f-channel': 'channel',
                'pc-f-sender': 'sender', 'pc-f-status': 'status', 'pc-f-from': 'date_from', 'pc-f-to': 'date_to',
            };
            if (map[t.id] != null) {
                state.filters[map[t.id]] = t.value;
                state.filters.page = 1;
                loadList();
                return;
            }
            // Page-size select — scope tells which list it belongs to.
            if (t.matches('[data-page-size]')) {
                const scope = t.closest('.ms-pagination')?.getAttribute('data-scope');
                const size = Number(t.value) || 50;
                if (scope === 'drill') { state.drill.limit = size; state.drill.page = 1; loadDrilldown(); }
                else { state.filters.limit = size; state.filters.page = 1; loadList(); }
            }
        });

        // Provider is a free-text input — apply on Enter or blur.
        app.addEventListener('keydown', e => {
            if (e.target && e.target.id === 'pc-f-provider' && e.key === 'Enter') {
                state.filters.provider = e.target.value.trim();
                state.filters.page = 1;
                loadList();
            }
        });
        app.addEventListener('blur', e => {
            if (e.target && e.target.id === 'pc-f-provider' && state.filters.provider !== e.target.value.trim()) {
                state.filters.provider = e.target.value.trim();
                state.filters.page = 1;
                loadList();
            }
        }, true);

        // Clicks — tabs, sort, pagination, chips, rows, retry, view, tag cards, drilldown.
        app.addEventListener('click', e => {
            const tabBtn = e.target.closest('[data-tab]');
            if (tabBtn) { switchTab(tabBtn.getAttribute('data-tab')); return; }

            if (e.target.closest('[data-pc-retry]')) { loadList(); return; }
            if (e.target.closest('[data-pc-tags-retry]')) { showTags(); return; }
            if (e.target.closest('[data-pc-drill-retry]')) { loadDrilldown(); return; }

            // Clear all filters.
            if (e.target.closest('#pc-clear')) {
                resetFilters();
                PastView.renderListLayout(state, state.options);
                loadList();
                return;
            }

            // Remove campaign_id chip.
            if (e.target.closest('#pc-chip-campaign')) {
                state.filters.campaign_id = '';
                state.filters.page = 1;
                PastView.renderChips(state);
                loadList();
                return;
            }

            // Sort headers (List tab).
            const th = e.target.closest('.ms-sortable[data-sort]');
            if (th) {
                const key = th.getAttribute('data-sort');
                if (state.filters.sort_by === key) {
                    state.filters.sort_dir = state.filters.sort_dir === 'asc' ? 'desc' : 'asc';
                } else {
                    state.filters.sort_by = key;
                    state.filters.sort_dir = 'asc';
                }
                state.filters.page = 1;
                loadList();
                return;
            }

            // Pagination prev/next.
            const prev = e.target.closest('[data-page-prev]');
            const next = e.target.closest('[data-page-next]');
            if (prev || next) {
                const scope = e.target.closest('.ms-pagination')?.getAttribute('data-scope');
                const delta = next ? 1 : -1;
                if (scope === 'drill') {
                    state.drill.page = Math.max(1, state.drill.page + delta);
                    loadDrilldown();
                } else {
                    state.filters.page = Math.max(1, state.filters.page + delta);
                    loadList();
                }
                return;
            }

            // Row-level retry (List tab) — stop the row-open.
            const retryBtn = e.target.closest('[data-retry]');
            if (retryBtn) {
                e.stopPropagation();
                const tr = retryBtn.closest('tr');
                doRetry(tr.getAttribute('data-channel'), tr.getAttribute('data-id'), retryBtn);
                return;
            }

            // View / row click → detail (List tab).
            const listRow = e.target.closest('#pc-list-body tr[data-id]');
            if (listRow) {
                openDetail(listRow.getAttribute('data-channel'), listRow.getAttribute('data-id'));
                return;
            }

            // Tag card → drilldown.
            const card = e.target.closest('[data-tag]');
            if (card) { openDrilldown(card.getAttribute('data-tag')); return; }

            // Back to tags.
            if (e.target.closest('#pc-back-tags')) { backToTags(); return; }

            // Drilldown campaign row → List tab filtered by campaign_id.
            const drillRow = e.target.closest('tr[data-campaign-id]');
            if (drillRow) {
                const cid = drillRow.getAttribute('data-campaign-id');
                resetFilters();
                state.filters.campaign_id = cid;
                state.drillTag = null;
                PastView.renderShell('list');
                showList();
                return;
            }

        });

        // The shared modal is portaled to <body> (outside #app), so clicks on its
        // action buttons never bubble to the #app delegate above — that's why the
        // Print / Save PDF (and Retry send) buttons did nothing. Bind them at the
        // document level, where the body-level modal does live.
        document.addEventListener('click', e => {
            if (e.target.closest('#pc-modal-print')) { PastView.printDetail(state.currentDetail); return; }
            const modalRetry = e.target.closest('#pc-modal-retry');
            if (modalRetry) {
                doRetry(modalRetry.getAttribute('data-channel'), modalRetry.getAttribute('data-id'), modalRetry);
            }
        });
    }

    /* ── Init ───────────────────────────────────────────────────────────── */
    function init() {
        if (!AuthManager.requireAuth()) return;

        // Deep-link: ?campaign_id=… opens the List tab pre-filtered.
        const params = new URLSearchParams(window.location.search);
        const cid = (params.get('campaign_id') || '').trim();
        if (cid) state.filters.campaign_id = cid;

        PastView.renderShell('list');
        bindEvents();
        showList();
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', PastController.init);
window.PastController = PastController;
