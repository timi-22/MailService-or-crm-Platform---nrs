/* ============================================================
   saved-templates/js/models.js  —  MailService
   Data layer: fetches templates + merge fields from API.
   All API calls use AuthManager (Bearer token + auto-refresh).
   ============================================================ */
'use strict';

const TemplatesModel = (() => {

    let _templates    = [];
    let _mergeFields  = [];
    let _activeScope  = 'all';
    let _searchQuery  = '';
    let _activeTag    = '';
    let _editingId    = null;
    let _isSuperAdmin = false;

    // ── Internal fetch helper ─────────────────────────────────────────
    // GET  → AuthManager.authRequest(url)              returns full json
    // POST/PUT/DELETE → AuthManager.authRequest(url, opts)  same
    // AuthManager handles: Bearer token, 401 refresh, redirect to /login on failure

    async function _get(url) {
        return AuthManager.authRequest(url);
    }

    async function _send(url, method, body) {
        return AuthManager.authRequest(url, {
            method,
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify(body),
        });
    }

    // ── API ───────────────────────────────────────────────────────────

    async function fetchTemplates(scope = 'all') {
        try {
            const data = await _get(`/api/v1/templates?scope=${scope}`);
            _templates = data.templates || [];
        } catch (err) {
            console.error('[Templates] Fetch failed:', err);
            _templates = [];
        }
        return _templates;
    }

    async function fetchMergeFields() {
        try {
            const data = await _get('/api/v1/templates/meta/query-details');
            _mergeFields = data.fields || [];
        } catch (err) {
            console.error('[Templates] Merge fields fetch failed:', err);
            _mergeFields = [];
        }
        return _mergeFields;
    }

    async function createTemplate(payload) {
        return _send('/api/v1/templates', 'POST', payload);
    }

    async function updateTemplate(id, payload) {
        return _send(`/api/v1/templates/${id}`, 'PUT', payload);
    }

    async function deleteTemplate(id) {
        return AuthManager.authRequest(`/api/v1/templates/${id}`, { method: 'DELETE' });
    }

    async function elevateTemplate(id) {
        return _send(`/api/v1/templates/${id}/elevate`, 'POST', {});
    }

    async function fetchPreviewSampleData(dateFormat = '02 Jan 2006') {
        try {
            const data = await _send('/api/v1/templates/preview', 'POST', { date_format: dateFormat });
            return data.sample_data || {};
        } catch {
            return {};
        }
    }

    // ── Filtering / search ────────────────────────────────────────────

    function setScope(scope) { _activeScope = scope; }
    function setSearch(q)    { _searchQuery = q.toLowerCase().trim(); }
    function setTag(tag)     { _activeTag = (tag === '' || tag === _activeTag) ? '' : tag; }

    function getFiltered() {
        return _templates.filter(t => {
            if (_activeScope !== 'all' && t.scope !== _activeScope) return false;
            if (_activeTag && !t.tags.includes(_activeTag)) return false;
            if (_searchQuery) {
                const hay = (t.name + ' ' + t.subject + ' ' + (t.tags || []).join(' ')).toLowerCase();
                if (!hay.includes(_searchQuery)) return false;
            }
            return true;
        });
    }

    function getCountByScope(scope) {
        return _templates.filter(t => scope === 'all' || t.scope === scope).length;
    }

    function getAllTags() {
        const set = new Set();
        _templates.forEach(t => (t.tags || []).forEach(tag => set.add(tag)));
        return [...set].sort();
    }

    // ── Token replacement for preview ─────────────────────────────────

    function applyTokens(html, sampleData) {
        let out = html;
        const entries = Object.entries(sampleData).sort((a, b) => b[0].length - a[0].length);
        entries.forEach(([key, val]) => {
            const escaped = key.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
            out = out.replace(
                new RegExp(escaped, 'g'),
                `<mark style="background:#fef3c7;color:#92400e;border-radius:2px;padding:0 2px;">${val}</mark>`
            );
        });
        return out;
    }

    function applyTokensPlain(text, sampleData) {
        let out = text;
        const entries = Object.entries(sampleData).sort((a, b) => b[0].length - a[0].length);
        entries.forEach(([key, val]) => {
            const escaped  = key.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
            const plainVal = String(val).replace(/<[^>]+>/g, '');
            out = out.replace(new RegExp(escaped, 'g'), plainVal);
        });
        return out;
    }

    // ── Edit state ────────────────────────────────────────────────────

    function setEditingId(id)     { _editingId    = id; }
    function getEditingId()       { return _editingId; }
    function setIsSuperAdmin(val) { _isSuperAdmin = !!val; }
    function getIsSuperAdmin()    { return _isSuperAdmin; }
    function getById(id)          { return _templates.find(t => t.ID === id || t.id === id) || null; }

    // ── Public ────────────────────────────────────────────────────────

    return {
        fetchTemplates,
        fetchMergeFields,
        createTemplate,
        updateTemplate,
        deleteTemplate,
        elevateTemplate,
        fetchPreviewSampleData,
        setScope, setSearch, setTag,
        getFiltered, getCountByScope, getAllTags,
        getMergeFields:  () => _mergeFields,
        getActiveTag:    () => _activeTag,
        getActiveScope:  () => _activeScope,
        applyTokens,
        applyTokensPlain,
        setEditingId, getEditingId, getById,
        setIsSuperAdmin, getIsSuperAdmin,
    };
})();

window.TemplatesModel = TemplatesModel;