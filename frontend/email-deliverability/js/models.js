/* email-deliverability/js/models.js — NRS Campaign Tool suppression ledger */
'use strict';

const DeliverModel = (() => {
    const API_LIST   = '/api/v1/deliverability';
    const API_DELETE = (email) => `/api/v1/deliverability/${encodeURIComponent(email)}`;

    const _state = {
        items:     [],
        total:     0,
        threshold: 0,
        page:      1,
        limit:     50,
        q:         '',
    };

    async function fetchPage() {
        const params = new URLSearchParams({
            page:  String(_state.page),
            limit: String(_state.limit),
        });
        if (_state.q) params.set('q', _state.q);

        const json = await AuthManager.authRequest(`${API_LIST}?${params}`);
        _state.items     = json.items || [];
        _state.total     = json.total || 0;
        if (typeof json.suppress_threshold === 'number') {
            _state.threshold = json.suppress_threshold;
        }
        return { items: _state.items, total: _state.total, threshold: _state.threshold };
    }

    async function deleteEntry(emailAddress) {
        const json = await AuthManager.authRequest(API_DELETE(emailAddress), { method: 'DELETE' });
        return json;
    }

    function setSearch(q) {
        const next = (q || '').trim();
        if (next === _state.q) return false;
        _state.q    = next;
        _state.page = 1;
        return true;
    }

    function setLimit(n) {
        const next = Number(n) || 50;
        if (next === _state.limit) return false;
        _state.limit = next;
        _state.page  = 1;
        return true;
    }

    function totalPages() {
        return Math.max(1, Math.ceil(_state.total / _state.limit));
    }

    function prevPage() {
        if (_state.page <= 1) return false;
        _state.page -= 1;
        return true;
    }

    function nextPage() {
        if (_state.page >= totalPages()) return false;
        _state.page += 1;
        return true;
    }

    return {
        fetchPage,
        deleteEntry,
        setSearch,
        setLimit,
        prevPage,
        nextPage,
        totalPages,
        getState: () => ({ ..._state }),
    };
})();

window.DeliverModel = DeliverModel;
