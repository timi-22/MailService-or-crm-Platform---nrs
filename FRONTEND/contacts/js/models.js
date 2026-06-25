/* ============================================================
   contacts/js/models.js  —  MailService CRM
   Data layer · state · API calls.
   All API calls use AuthManager (Bearer token + auto-refresh,
   redirects to /login on persistent 401, throws on !success).
   ============================================================ */
'use strict';

const ContactsModel = (() => {

    const PAGE_SIZE = 25;

    const CONTACT_TYPES = ['taxpayer', 'business', 'agent', 'individual'];
    const STATUSES      = ['active', 'inactive', 'prospect', 'archived'];
    const CHANNELS      = ['email', 'sms', 'rcs'];

    const _s = {
        contacts:   [],
        pagination: { page: 1, limit: PAGE_SIZE, total: 0, totalPages: 1 },
        tags:       [],
        filters: {
            search:       '',
            status:       '',
            contact_type: '',
            state:        '',
            tax_office:   '',
            channel:      '',
            tags:         [],   // array of tag names
        },
        selectedContact: null,
    };

    const get = k => _s[k];
    const set = (k, v) => { _s[k] = v; };

    // ── Internal API helpers ───────────────────────────────────────────
    function _get(url)        { return AuthManager.authRequest(url); }
    function _post(url, body) { return AuthManager.authRequest(url, { method: 'POST',   body: JSON.stringify(body) }); }
    function _put(url, body)  { return AuthManager.authRequest(url, { method: 'PUT',    body: JSON.stringify(body) }); }
    function _del(url)        { return AuthManager.authRequest(url, { method: 'DELETE' }); }

    function _buildQuery(page) {
        const f = _s.filters;
        const p = new URLSearchParams();
        if (f.search)       p.set('search', f.search);
        if (f.status)       p.set('status', f.status);
        if (f.contact_type) p.set('contact_type', f.contact_type);
        if (f.state)        p.set('state', f.state);
        if (f.tax_office)   p.set('tax_office', f.tax_office);
        if (f.channel)      p.set('channel', f.channel);
        if (f.tags.length)  p.set('tags', f.tags.join(','));
        p.set('page',  page || _s.pagination.page);
        p.set('limit', PAGE_SIZE);
        return p.toString();
    }

    // ── Contacts ───────────────────────────────────────────────────────
    async function fetchContacts(page) {
        const json = await _get(`/api/v1/crm/contacts?${_buildQuery(page)}`);
        _s.contacts   = json.data || [];
        _s.pagination = json.pagination || { page: 1, limit: PAGE_SIZE, total: _s.contacts.length, totalPages: 1 };
        return _s.contacts;
    }

    async function getContact(id) {
        const json = await _get(`/api/v1/crm/contacts/${id}`);
        return json.data;
    }

    async function createContact(fields) {
        const json = await _post('/api/v1/crm/contacts', fields);
        return json.data;
    }

    async function updateContact(id, fields) {
        const json = await _put(`/api/v1/crm/contacts/${id}`, fields);
        return json.data;
    }

    async function deleteContact(id) {
        await _del(`/api/v1/crm/contacts/${id}`);
        return true;
    }

    async function importContacts(contacts) {
        const json = await _post('/api/v1/crm/contacts/import', { contacts });
        return json.data; // { imported: N }
    }

    // ── Notes ──────────────────────────────────────────────────────────
    async function getNotes(contactId) {
        const json = await _get(`/api/v1/crm/contacts/${contactId}/notes`);
        return json.data || [];
    }

    async function addNote(contactId, body, pinned) {
        const json = await _post(`/api/v1/crm/contacts/${contactId}/notes`, { body, pinned: !!pinned });
        return json.data;
    }

    async function deleteNote(noteId) {
        await _del(`/api/v1/crm/notes/${noteId}`);
        return true;
    }

    // ── Activity ───────────────────────────────────────────────────────
    async function getActivity(contactId) {
        const json = await _get(`/api/v1/crm/contacts/${contactId}/activity`);
        return json.data || [];
    }

    // ── Tags ───────────────────────────────────────────────────────────
    async function fetchTags() {
        const json = await _get('/api/v1/crm/tags');
        _s.tags = json.data || [];
        return _s.tags;
    }

    // ── Filters ────────────────────────────────────────────────────────
    function setFilter(key, val) {
        _s.filters[key] = val;
        _s.pagination.page = 1;
    }

    function toggleTagFilter(name) {
        const i = _s.filters.tags.indexOf(name);
        if (i === -1) _s.filters.tags.push(name);
        else          _s.filters.tags.splice(i, 1);
        _s.pagination.page = 1;
    }

    function clearFilters() {
        _s.filters = { search: '', status: '', contact_type: '', state: '', tax_office: '', channel: '', tags: [] };
        _s.pagination.page = 1;
    }

    function getFilters() { return { ..._s.filters, tags: [..._s.filters.tags] }; }

    function activeFilterCount() {
        const f = _s.filters;
        let n = 0;
        if (f.search)       n++;
        if (f.status)       n++;
        if (f.contact_type) n++;
        if (f.state)        n++;
        if (f.tax_office)   n++;
        if (f.channel)      n++;
        n += f.tags.length;
        return n;
    }

    // ── CSV parser (for import) ────────────────────────────────────────
    // Accepts either a header row (mapping known fields) or, if no header
    // detected, treats each line as "full_name,email,phone".
    // Exactly the columns the backend import maps (importcsv.Row). Anything else
    // (address, preferred_channel, source, summary) is dropped server-side, so it
    // must not appear here or the parser would extract columns that never persist.
    const KNOWN_FIELDS = [
        'full_name', 'name', 'email', 'phone', 'tin', 'company', 'title',
        'tax_office', 'state', 'contact_type', 'status',
    ];

    function parseCSV(text) {
        const lines = text.split(/\r?\n/).map(l => l.trim()).filter(Boolean);
        if (!lines.length) return [];

        const firstCells = _splitCsvLine(lines[0]).map(c => c.toLowerCase().trim());
        const hasHeader  = firstCells.some(c => KNOWN_FIELDS.includes(c));

        if (hasHeader) {
            const hdrs = firstCells;
            return lines.slice(1).map(line => {
                const vals = _splitCsvLine(line);
                const obj  = {};
                hdrs.forEach((h, i) => {
                    let key = h.trim();
                    if (key === 'name') key = 'full_name';
                    if (KNOWN_FIELDS.includes(key) || key === 'full_name') {
                        obj[key] = (vals[i] || '').trim();
                    }
                });
                return _normalizeImportRow(obj);
            }).filter(r => r.full_name || r.email || r.phone);
        }

        // Positional fallback: full_name, email, phone
        return lines.map(line => {
            const v = _splitCsvLine(line);
            return _normalizeImportRow({
                full_name: (v[0] || '').trim(),
                email:     (v[1] || '').trim(),
                phone:     (v[2] || '').trim(),
            });
        }).filter(r => r.full_name || r.email || r.phone);
    }

    function _splitCsvLine(line) {
        // Minimal CSV splitter that respects double-quoted fields.
        const out = [];
        let cur = '', inQ = false;
        for (let i = 0; i < line.length; i++) {
            const ch = line[i];
            if (ch === '"') {
                if (inQ && line[i + 1] === '"') { cur += '"'; i++; }
                else inQ = !inQ;
            } else if (ch === ',' && !inQ) {
                out.push(cur); cur = '';
            } else {
                cur += ch;
            }
        }
        out.push(cur);
        return out;
    }

    function _normalizeImportRow(obj) {
        const r = { ...obj };
        if (r.contact_type && !CONTACT_TYPES.includes(r.contact_type)) delete r.contact_type;
        if (r.status && !STATUSES.includes(r.status)) delete r.status;
        return r;
    }

    return {
        get, set,
        fetchContacts, getContact, createContact, updateContact, deleteContact, importContacts,
        getNotes, addNote, deleteNote, getActivity,
        fetchTags,
        setFilter, toggleTagFilter, clearFilters, getFilters, activeFilterCount,
        parseCSV,
        PAGE_SIZE, CONTACT_TYPES, STATUSES, CHANNELS,
    };
})();

window.ContactsModel = ContactsModel;
