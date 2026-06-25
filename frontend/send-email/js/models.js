/* ============================================================
   send-email/js/models.js  —  E-mailing Client
   State · API · Recipients (taxpayers) · Attachment · Variables
   All API calls use AuthManager (Bearer token + auto-refresh).
   ============================================================ */
'use strict';

// Single attachment for the whole dispatch — one file for everyone, max 5 MB.
const MAX_ATTACH_BYTES = 5 * 1024 * 1024;

// Pasting / uploading tax IDs is capped server-side at 1000 per resolve.
const MAX_TAXIDS = 1000;

// NRS logo, inserted into the body as an absolute URL so it renders in mail clients.
const NRS_LOGO_URL =
    (window.location && window.location.origin ? window.location.origin : '') +
    '/static/globals/assets/nrs-logo.png';

// Client-side mirror of backend mergevars.Apply — named @token → taxpayer field. Each
// key is named after the taxpayer field it fills and kept in lock-step with
// business/_cores/mergevars (List): @name, @taxid, @office, @state, @address, @email,
// @controller.
const TAXPAYER_VARS = [
    ['@name',       t => t.name        || ''],
    ['@taxid',      t => t.taxpayer_id || ''],
    ['@office',     t => t.office_name || ''],
    ['@state',      t => t.state_name  || ''],
    ['@address',    t => t.address     || ''],
    ['@email',      t => t.email       || ''],
    ['@controller', t => t.tc_name     || ''],
];

const SendEmailModel = (() => {

    const _s = {
        currentStep:   1,
        recipientType: 'taxpayer',   // taxpayer | staff | consultant (only taxpayer is live)
        selectedSender: null,
        replyTo:        '',

        // Staged recipients are full models.Taxpayer objects — the SAME shape the
        // dispatch endpoint expects, so they ride straight through to /dispatch.
        stagedRecipients: [],

        selectedTemplateId: null,
        composeSource:      'template',
        subject:            '',
        bodyHtml:           '',

        attachment: null,            // { file, name, size } | null — one file for all
        scheduledAt: null,           // ISO string (RFC3339) | null

        jobId:    null,
        jobTotal: 0,
        sseStats: { sent:0, deferred:0, bounced_hard:0, bounced_soft:0, rejected:0 },

        templates:   [],
        mergeFields: [],
        senders:     [],
    };

    // ── Accessors ──────────────────────────────────────────────────────
    const get = k      => _s[k];
    const set = (k, v) => { _s[k] = v; };

    // Stable identity for a taxpayer (dedupe key) — id first, email as fallback.
    const _rid = t => String(t.taxpayer_id || t.email || '');

    // ── Internal API helpers ───────────────────────────────────────────
    // AuthManager.authRequest: attaches Bearer token, handles 401 refresh,
    // throws on !res.ok or !json.success, returns parsed json.
    async function _get(url)        { return AuthManager.authRequest(url); }
    async function _post(url, body) {
        return AuthManager.authRequest(url, {
            method:  'POST',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify(body),
        });
    }

    // ── API ────────────────────────────────────────────────────────────

    async function fetchSenders() {
        try {
            const d = await _get('/api/v1/send-email/senders');
            _s.senders = d.senders || [];
        } catch (err) {
            console.error('[SendEmail] fetchSenders failed:', err);
        }
        return _s.senders;
    }

    async function fetchTemplates() {
        try {
            const d = await _get('/api/v1/templates?scope=all');
            _s.templates = d.templates || [];
        } catch (err) {
            console.error('[SendEmail] fetchTemplates failed:', err);
        }
        return _s.templates;
    }

    async function fetchMergeFields() {
        try {
            const d = await _get('/api/v1/templates/meta/query-details');
            _s.mergeFields = d.fields || [];
        } catch (err) {
            console.error('[SendEmail] fetchMergeFields failed:', err);
        }
        return _s.mergeFields;
    }

    // Audience-filter dropdown options (offices / states), coverage-scoped server-side.
    async function fetchTaxpayerFilters() {
        try {
            const d = await _get('/api/v1/send-email/taxpayer-filters');
            return { offices: d.offices || [], states: d.states || [] };
        } catch (err) {
            console.error('[SendEmail] fetchTaxpayerFilters failed:', err);
            return { offices: [], states: [] };
        }
    }

    // resolveTaxpayers turns an audience filter into matching taxpayers. The same call
    // backs the name search (just {q}) and the filter builder (offices/states/except).
    // Returns { taxpayers, total } — total is the full match count (may exceed the page).
    async function resolveTaxpayers(filter = {}, limit = 50, offset = 0) {
        const p = new URLSearchParams();
        if (filter.officeIds && filter.officeIds.length)  p.set('office_ids', filter.officeIds.join(','));
        if (filter.stateIds  && filter.stateIds.length)   p.set('state_ids',  filter.stateIds.join(','));
        if (filter.exceptOfficeIds && filter.exceptOfficeIds.length) p.set('except_office_ids', filter.exceptOfficeIds.join(','));
        if (filter.exceptStateIds  && filter.exceptStateIds.length)  p.set('except_state_ids',  filter.exceptStateIds.join(','));
        if (filter.exceptTaxIds && filter.exceptTaxIds.length)       p.set('except_taxids',     filter.exceptTaxIds.join(','));
        if (filter.tin) p.set('tin', filter.tin);
        if (filter.q)   p.set('q',   filter.q);
        p.set('limit',  limit);
        p.set('offset', offset);
        try {
            const d = await _get(`/api/v1/send-email/taxpayers?${p.toString()}`);
            return { taxpayers: d.taxpayers || [], total: d.total || 0 };
        } catch (err) {
            console.error('[SendEmail] resolveTaxpayers failed:', err);
            return { taxpayers: [], total: 0 };
        }
    }

    // resolveByTaxIds posts pasted/uploaded IDs; the backend matches + coverage-prunes
    // and returns the included taxpayers plus the exempted IDs (not_found/out_of_coverage)
    // so the UI can echo what was dropped.
    async function resolveByTaxIds(taxids) {
        try {
            const d = await _post('/api/v1/send-email/taxpayers/by-taxids', { taxids });
            return {
                success:   true,
                taxpayers: d.taxpayers || [],
                exempted:  d.exempted  || [],
                requested: d.requested || 0,
                total:     d.total     || 0,
                message:   d.message   || '',
            };
        } catch (err) {
            console.error('[SendEmail] resolveByTaxIds failed:', err);
            return { success: false, taxpayers: [], exempted: [], requested: 0, total: 0, message: err.message || 'Resolve failed' };
        }
    }

    async function dispatch(payload) {
        try {
            return await _post('/api/v1/send-email/dispatch', payload);
        } catch (err) {
            return { success: false, message: err.message || 'Dispatch failed' };
        }
    }

    // ── Recipients (taxpayers) ─────────────────────────────────────────

    function addRecipient(t) {
        if (!t) return false;
        const id = _rid(t);
        if (!id) return false;
        if (_s.stagedRecipients.some(r => _rid(r) === id)) return false;
        _s.stagedRecipients.push(t);
        return true;
    }

    // addRecipients bulk-adds, reporting how many were added vs skipped (duplicate or
    // no email — we can't email a taxpayer with no address on file).
    function addRecipients(list) {
        let added = 0, skipped = 0, noEmail = 0;
        (list || []).forEach(t => {
            if (!t.email) { noEmail++; skipped++; return; }
            addRecipient(t) ? added++ : skipped++;
        });
        return { added, skipped, noEmail };
    }

    function removeRecipient(id) {
        _s.stagedRecipients = _s.stagedRecipients.filter(r => _rid(r) !== String(id));
    }

    function clearStaged() { _s.stagedRecipients = []; }

    function isStaged(id) { return _s.stagedRecipients.some(r => _rid(r) === String(id)); }

    // A random staged taxpayer for the compose preview ("try another" picks again).
    function randomRecipient() {
        const list = _s.stagedRecipients;
        if (!list.length) return null;
        return list[Math.floor(Math.random() * list.length)];
    }

    // ── Single attachment ──────────────────────────────────────────────

    function setAttachment(file) {
        if (file.size > MAX_ATTACH_BYTES) {
            return { ok: false, reason: `Attachment exceeds 5 MB (${fmtBytes(file.size)}).` };
        }
        _s.attachment = { file, name: file.name, size: file.size };
        return { ok: true };
    }

    function removeAttachment() { _s.attachment = null; }

    // ── Variable substitution (client mirror of mergevars.Apply) ───────

    function applyVars(text, t) {
        if (!text) return '';
        if (!t)    return text;
        let out = text;
        for (const [key, val] of TAXPAYER_VARS) {
            out = out.split(key).join(val(t));
        }
        return out;
    }

    // ── Tax-ID list parser (paste or CSV/TXT upload) ───────────────────
    // Splits on newlines / commas, trims, drops blanks, de-dupes — order preserved.
    function parseTaxIds(text) {
        const seen = new Set();
        const out  = [];
        (text || '').split(/[\r\n,]+/).forEach(raw => {
            const id = raw.trim();
            if (id && !seen.has(id)) { seen.add(id); out.push(id); }
        });
        return out;
    }

    // ── Utilities ──────────────────────────────────────────────────────

    function fmtBytes(b) {
        if (b < 1024)      return `${b} B`;
        if (b < 1024*1024) return `${(b/1024).toFixed(1)} KB`;
        return `${(b/1024/1024).toFixed(1)} MB`;
    }

    // ── Public ─────────────────────────────────────────────────────────

    return {
        get, set,
        fetchSenders, fetchTemplates, fetchMergeFields,
        fetchTaxpayerFilters, resolveTaxpayers, resolveByTaxIds, dispatch,
        addRecipient, addRecipients, removeRecipient, clearStaged, isStaged, randomRecipient,
        setAttachment, removeAttachment,
        applyVars, parseTaxIds, fmtBytes,
        MAX_ATTACH_BYTES, MAX_TAXIDS, NRS_LOGO_URL,
    };
})();

window.SendEmailModel = SendEmailModel;
