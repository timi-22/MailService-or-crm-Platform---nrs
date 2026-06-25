/* ============================================================
   tickets/js/models.js  —  E-mailing Client Support Desk
   Data layer · state · API calls (AuthManager-backed).
   ============================================================ */
'use strict';

const TicketsModel = (() => {

    const PAGE_SIZE = 20;

    // status enum from API is uppercase; priority is lowercase.
    const STATUSES   = ['OPEN', 'IN_PROGRESS', 'ON_HOLD', 'RESOLVED', 'CLOSED'];
    const PRIORITIES = ['low', 'medium', 'high', 'urgent'];
    const CATEGORIES = ['general', 'billing', 'technical', 'assessment', 'registration', 'compliance', 'complaint'];
    // Must match the backend enum exactly: email|sms|rcs|phone|walk_in|portal.
    const CHANNELS   = ['email', 'phone', 'sms', 'rcs', 'portal', 'walk_in'];

    const _s = {
        tickets:    [],
        pagination: { page: 1, limit: PAGE_SIZE, total: 0, totalPages: 1 },
        stats:      null,
        filters: {
            status:      '',
            priority:    '',
            category:    '',
            channel:     '',
            assigned_to: '',
            search:      '',
        },
        current:        null,   // current ticket detail
        comments:       [],
        includeInternal: true,
    };

    const get = k => _s[k];
    const set = (k, v) => { _s[k] = v; };

    function _get(url)        { return AuthManager.authRequest(url); }
    function _post(url, body) { return AuthManager.authRequest(url, { method: 'POST', body: JSON.stringify(body) }); }
    function _put(url, body)  { return AuthManager.authRequest(url, { method: 'PUT',  body: JSON.stringify(body) }); }

    function _buildQuery(page) {
        const f = _s.filters;
        const p = new URLSearchParams();
        if (f.status)      p.set('status', f.status);
        if (f.priority)    p.set('priority', f.priority);
        if (f.category)    p.set('category', f.category);
        if (f.channel)     p.set('channel', f.channel);
        if (f.assigned_to) p.set('assigned_to', f.assigned_to);
        if (f.search)      p.set('search', f.search);
        p.set('page',  page || _s.pagination.page);
        p.set('limit', PAGE_SIZE);
        return p.toString();
    }

    // ── Stats ──────────────────────────────────────────────────────────
    async function fetchStats() {
        const json = await _get('/api/v1/support/tickets/stats');
        _s.stats = json.data || {};
        return _s.stats;
    }

    // ── Tickets ────────────────────────────────────────────────────────
    async function fetchTickets(page) {
        const json = await _get(`/api/v1/support/tickets?${_buildQuery(page)}`);
        _s.tickets    = json.data || [];
        _s.pagination = json.pagination || { page: 1, limit: PAGE_SIZE, total: _s.tickets.length, totalPages: 1 };
        return _s.tickets;
    }

    async function getTicket(id) {
        const json = await _get(`/api/v1/support/tickets/${id}`);
        _s.current = json.data;
        return _s.current;
    }

    async function createTicket(fields) {
        const json = await _post('/api/v1/support/tickets', fields);
        return json.data;
    }

    async function updateTicket(id, patch) {
        const json = await _put(`/api/v1/support/tickets/${id}`, patch);
        _s.current = json.data;
        return _s.current;
    }

    // ── Comments ───────────────────────────────────────────────────────
    async function fetchComments(id, includeInternal) {
        const json = await _get(`/api/v1/support/tickets/${id}/comments?include_internal=${includeInternal ? 'true' : 'false'}`);
        _s.comments = json.data || [];
        return _s.comments;
    }

    async function addComment(id, body, isInternal) {
        const json = await _post(`/api/v1/support/tickets/${id}/comments`, { body, is_internal: !!isInternal });
        return json.data;
    }

    // ── Contact search (for new-ticket prefill) ────────────────────────
    async function searchContacts(q) {
        try {
            const json = await _get(`/api/v1/crm/contacts?search=${encodeURIComponent(q)}&limit=8`);
            return json.data || [];
        } catch {
            return [];
        }
    }

    // ── Filters ────────────────────────────────────────────────────────
    function setFilter(key, val) { _s.filters[key] = val; _s.pagination.page = 1; }
    function getFilters() { return { ..._s.filters }; }
    function clearFilters() {
        _s.filters = { status: '', priority: '', category: '', channel: '', assigned_to: '', search: '' };
        _s.pagination.page = 1;
    }
    function activeFilterCount() {
        return Object.values(_s.filters).filter(Boolean).length;
    }

    // ── Helpers ────────────────────────────────────────────────────────
    function isOverdue(t) {
        if (!t || !t.sla_due) return false;
        const open = !['RESOLVED', 'CLOSED'].includes(t.status);
        return open && new Date(t.sla_due) < new Date();
    }

    return {
        get, set,
        fetchStats, fetchTickets, getTicket, createTicket, updateTicket,
        fetchComments, addComment, searchContacts,
        setFilter, getFilters, clearFilters, activeFilterCount, isOverdue,
        PAGE_SIZE, STATUSES, PRIORITIES, CATEGORIES, CHANNELS,
    };
})();

window.TicketsModel = TicketsModel;
