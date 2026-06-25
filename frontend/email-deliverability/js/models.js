/* email-deliverability/js/models.js — E-mailing Client */
'use strict';

const EmailDeliverabilityModel = (() => {
    // One page of the suppression ledger plus the cursor that produced it. The list is
    // searchable by email OR recipient id (both string spaces); the backend keys the
    // ledger globally by address, so there is no coverage scope here.
    let _items = [];
    let _total = 0;
    let _threshold = 3;   // overwritten by the envelope's suppress_threshold
    let _page = 1;
    let _search = '';
    const LIMIT = 50;

    // All requests go through AuthManager.authRequest (Bearer + 401 silent refresh +
    // throws on !ok/!success), returning the parsed envelope.
    async function apiFetch(url, options) {
        return AuthManager.authRequest(url, options);
    }

    /* Pull the current page for the active search term. */
    async function fetchPage() {
        const params = new URLSearchParams({ page: String(_page), limit: String(LIMIT) });
        if (_search) params.set('q', _search);
        const json = await apiFetch(`/api/v1/deliverability?${params.toString()}`);
        _items = json.items || [];
        _total = json.total || 0;
        if (typeof json.suppress_threshold === 'number') _threshold = json.suppress_threshold;
        return _items;
    }

    /* Search term drives the WHERE clause; changing it resets to page 1. */
    function setSearch(term) {
        const next = (term || '').trim();
        if (next === _search) return false;
        _search = next;
        _page = 1;
        return true;
    }

    function totalPages() {
        return Math.max(1, Math.ceil(_total / LIMIT));
    }

    /* Page steppers — clamped to [1, totalPages]; return true when the cursor moved. */
    function nextPage() {
        if (_page >= totalPages()) return false;
        _page += 1;
        return true;
    }
    function prevPage() {
        if (_page <= 1) return false;
        _page -= 1;
        return true;
    }

    return {
        fetchPage,
        setSearch,
        nextPage,
        prevPage,
        totalPages,
        getItems:     () => _items,
        getTotal:     () => _total,
        getThreshold: () => _threshold,
        getPage:      () => _page,
        getLimit:     () => LIMIT,
        getSearch:    () => _search,
    };
})();

window.EmailDeliverabilityModel = EmailDeliverabilityModel;
