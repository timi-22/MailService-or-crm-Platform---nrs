/* ============================================================
   contacts/js/models.js  —  E-mailing Client CRM
   Data layer · state · API calls.
   Read-only UNIFIED DIRECTORY over taxpayer_details ∪ consultants
   (GET /api/v1/crm/directory). Each row is tagged taxpayer|consultant.
   All API calls use AuthManager (Bearer token + auto-refresh,
   redirects to /login on persistent 401, throws on !success).
   ============================================================ */
'use strict';

const ContactsModel = (() => {

    const PAGE_SIZE = 25;

    // The two id-spaces the directory unions — drives the Source (type) filter.
    const TYPES    = ['taxpayer', 'consultant'];
    // The status vocabulary common to both sources.
    const STATUSES = ['active', 'inactive'];

    const _s = {
        entries:    [],
        pagination: { page: 1, limit: PAGE_SIZE, total: 0, totalPages: 1 },
        filters: {
            search:     '',
            type:       '',
            status:     '',
            state:      '',
            tax_office: '',
        },
        selected: null,
    };

    const get = k => _s[k];
    const set = (k, v) => { _s[k] = v; };

    // ── Internal API helpers ───────────────────────────────────────────
    function _get(url) { return AuthManager.authRequest(url); }

    function _buildQuery(page) {
        const f = _s.filters;
        const p = new URLSearchParams();
        if (f.search)     p.set('search', f.search);
        if (f.type)       p.set('type', f.type);
        if (f.status)     p.set('status', f.status);
        if (f.state)      p.set('state', f.state);
        if (f.tax_office) p.set('tax_office', f.tax_office);
        p.set('page',  page || _s.pagination.page);
        p.set('limit', PAGE_SIZE);
        return p.toString();
    }

    // ── Directory ──────────────────────────────────────────────────────
    async function fetchDirectory(page) {
        const json = await _get(`/api/v1/crm/directory?${_buildQuery(page)}`);
        _s.entries    = json.data || [];
        _s.pagination = json.pagination || { page: 1, limit: PAGE_SIZE, total: _s.entries.length, totalPages: 1 };
        return _s.entries;
    }

    // The list row already carries every DirectoryEntry field, so the detail
    // drawer reads straight from in-memory state — there is no per-row GET (the
    // directory is a read-only projection with no detail endpoint).
    function getEntry(type, id) {
        return _s.entries.find(e => e.id === id && e.type === type) || null;
    }

    // ── Filters ────────────────────────────────────────────────────────
    function setFilter(key, val) {
        _s.filters[key] = val;
        _s.pagination.page = 1;
    }

    function clearFilters() {
        _s.filters = { search: '', type: '', status: '', state: '', tax_office: '' };
        _s.pagination.page = 1;
    }

    function getFilters() { return { ..._s.filters }; }

    function activeFilterCount() {
        const f = _s.filters;
        let n = 0;
        ['search', 'type', 'status', 'state', 'tax_office'].forEach(k => { if (f[k]) n++; });
        return n;
    }

    return {
        get, set,
        fetchDirectory, getEntry,
        setFilter, clearFilters, getFilters, activeFilterCount,
        PAGE_SIZE, TYPES, STATUSES,
    };
})();

window.ContactsModel = ContactsModel;
