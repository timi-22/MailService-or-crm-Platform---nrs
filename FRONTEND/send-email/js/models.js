/* ============================================================
   send-email/js/models.js  —  MailService
   State · API · Attachment logic · Batch preparation
   All API calls use AuthManager (Bearer token + auto-refresh).
   ============================================================ */
'use strict';

const PARAM_ORDINALS = ['','1st','2nd','3rd','4th','5th','6th','7th','8th','9th','10th',
    '11th','12th','13th','14th','15th','16th','17th','18th','19th','20th',
    '21st','22nd','23rd','24th','25th','26th','27th','28th','29th','30th'];

const PARAM_KEYS     = PARAM_ORDINALS.slice(1).map(o => `@${o}param`);
const CSV_PARAM_COLS = PARAM_ORDINALS.slice(1).map(o => `${o}param`);

// Attachment limits
const MAX_GLOBAL_BYTES    = 5   * 1024 * 1024;   // 5 MB global per-dispatch
const MAX_PER_RECIP_BYTES = 5   * 1024 * 1024;   // 5 MB per individual recipient
const MAX_COMBINED_BYTES  = 5.5 * 1024 * 1024;   // 5.5 MB combined per email

// Batch limits
const MAX_BATCH_EMAILS = 10_000;
const MAX_BATCH_BYTES  = 550 * 1024 * 1024;      // 550 MB per batch

const SendEmailModel = (() => {

    const _s = {
        currentStep:    1,
        mode:           'single',
        selectedSender: null,
        replyTo:        '',

        stagedRecipients:        [],
        validatedEmails:         [],
        invalidEmails:           [],
        overrideInvalid:         false,
        finalRecipients:         [],

        selectedTemplateId:      null,
        composeSource:           'template',
        subject:                 '',
        bodyHtml:                '',
        dateFormat:              '02 Jan 2006',

        globalAttachments:       [],
        perRecipientAttachments: {},
        recipientOverrides:      {},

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

    // ── Internal API helpers ───────────────────────────────────────────
    // AuthManager.authRequest: attaches Bearer token, handles 401 refresh,
    // throws on !res.ok or !json.success, returns parsed json.

    async function _get(url) {
        return AuthManager.authRequest(url);
    }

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

    async function searchRecipients(q, limit = 20) {
        try {
            const d = await _get(`/api/v1/send-email/search-recipients?q=${encodeURIComponent(q)}&limit=${limit}`);
            return d.recipients || [];
        } catch {
            return [];
        }
    }

    // Taxpayer audience-builder: the filter dropdown options, then resolve a filter
    // into matching taxpayers. Both read the LOCAL taxpayer cache server-side.
    async function fetchTaxpayerFilters() {
        try {
            const d = await _get('/api/v1/send-email/taxpayer-filters');
            return { offices: d.offices || [], states: d.states || [] };
        } catch (err) {
            console.error('[SendEmail] fetchTaxpayerFilters failed:', err);
            return { offices: [], states: [] };
        }
    }

    // resolveTaxpayers turns an audience filter into matching taxpayers. Returns
    // { taxpayers, total } — total is the full match count, which may exceed the
    // returned page (so the UI can warn when the audience is larger than the cap).
    async function resolveTaxpayers(filter, limit = 50, offset = 0) {
        const p = new URLSearchParams();
        if (filter.officeIds && filter.officeIds.length) p.set('office_ids', filter.officeIds.join(','));
        if (filter.stateId) p.set('state_id', filter.stateId);
        if (filter.tin)     p.set('tin', filter.tin);
        if (filter.q)       p.set('q', filter.q);
        p.set('limit', limit);
        p.set('offset', offset);
        try {
            const d = await _get(`/api/v1/send-email/taxpayers?${p.toString()}`);
            return { taxpayers: d.taxpayers || [], total: d.total || 0 };
        } catch (err) {
            console.error('[SendEmail] resolveTaxpayers failed:', err);
            return { taxpayers: [], total: 0 };
        }
    }

    // taxpayerToRecipient maps a taxpayer record onto the positional merge-param
    // recipient shape the send path uses: 1st=name, 2nd=TIN, 3rd=office, 4th=address
    // (mirrors the CSV template's column order).
    function taxpayerToRecipient(t) {
        return {
            email:      t.email || '',
            '1stparam': t.name        || '',
            '2ndparam': t.tin         || '',
            '3rdparam': t.office_name || '',
            '4thparam': t.address     || '',
        };
    }

    async function validateRecipients(emails) {
        try {
            const d = await _post('/api/v1/send-email/validate-recipients', { emails });
            _s.validatedEmails = d.valid   || [];
            _s.invalidEmails   = d.invalid || [];
            return d;
        } catch {
            return { success: false };
        }
    }

    async function dispatch(payload) {
        try {
            return await _post('/api/v1/send-email/dispatch', payload);
        } catch {
            return { success: false };
        }
    }

    // ── Recipients ────────────────────────────────────────────────────

    function addRecipient(r) {
        if (_s.stagedRecipients.some(s => s.email === r.email)) return false;
        _s.stagedRecipients.push({ ...r });
        return true;
    }

    function removeRecipient(email) {
        _s.stagedRecipients = _s.stagedRecipients.filter(r => r.email !== email);
        delete _s.perRecipientAttachments[email];
        delete _s.recipientOverrides[email];
    }

    function clearStaged() {
        _s.stagedRecipients        = [];
        _s.perRecipientAttachments = {};
        _s.recipientOverrides      = {};
    }

    function buildFinalRecipients() {
        if (_s.overrideInvalid) {
            _s.finalRecipients = [..._s.stagedRecipients];
        } else {
            const valid = new Set(_s.validatedEmails.map(v => v.email));
            _s.finalRecipients = _s.stagedRecipients.filter(r => valid.has(r.email));
        }
        return _s.finalRecipients;
    }

    function removeFinalRecipient(email) {
        _s.finalRecipients = _s.finalRecipients.filter(r => r.email !== email);
    }

    function getRecipientOverride(email)              { return _s.recipientOverrides[email] || null; }
    function setRecipientOverride(email, subject, bodyHtml) {
        _s.recipientOverrides[email] = { subject, bodyHtml };
    }

    // ── Global attachments ────────────────────────────────────────────

    function addGlobalAttachment(file) {
        const used = _s.globalAttachments.reduce((s, a) => s + a.size, 0);
        if (used + file.size > MAX_GLOBAL_BYTES) {
            return { ok: false, reason: `Global attachments limited to 5 MB. ${fmtBytes(MAX_GLOBAL_BYTES - used)} remaining.` };
        }
        if (_s.globalAttachments.some(a => a.name === file.name)) {
            return { ok: false, reason: `"${file.name}" is already attached.` };
        }
        _s.globalAttachments.push({ file, name: file.name, size: file.size });
        return { ok: true };
    }

    function removeGlobalAttachment(name) {
        _s.globalAttachments = _s.globalAttachments.filter(a => a.name !== name);
    }

    function globalAttachmentBytes() {
        return _s.globalAttachments.reduce((s, a) => s + a.size, 0);
    }

    // ── Per-recipient attachments ─────────────────────────────────────

    function addRecipientAttachment(email, file) {
        if (!_s.perRecipientAttachments[email]) _s.perRecipientAttachments[email] = [];
        const recipUsed    = _s.perRecipientAttachments[email].reduce((s, a) => s + a.size, 0);
        const globalUsed   = globalAttachmentBytes();
        const wouldBeTotal = globalUsed + recipUsed + file.size;

        if (recipUsed + file.size > MAX_PER_RECIP_BYTES) {
            return { ok: false, reason: 'Per-recipient files cannot exceed 5 MB.' };
        }
        if (wouldBeTotal > MAX_COMBINED_BYTES) {
            return { ok: false, reason: `Combined attachments cannot exceed 5.5 MB. ${fmtBytes(MAX_COMBINED_BYTES - globalUsed - recipUsed)} remaining.` };
        }
        _s.perRecipientAttachments[email].push({ file, name: file.name, size: file.size });
        return { ok: true };
    }

    function removeRecipientAttachment(email, name) {
        if (_s.perRecipientAttachments[email]) {
            _s.perRecipientAttachments[email] = _s.perRecipientAttachments[email].filter(a => a.name !== name);
        }
    }

    function recipientTotalBytes(email) {
        const own = (_s.perRecipientAttachments[email] || []).reduce((s, a) => s + a.size, 0);
        return own + globalAttachmentBytes();
    }

    // ── Batch builder ──────────────────────────────────────────────────

    function buildBatches(jobId) {
        const batches = [];
        let batch = [], batchBytes = 0;

        for (const r of _s.finalRecipients) {
            const ov       = _s.recipientOverrides[r.email];
            const subject  = ov?.subject  || _s.subject;
            const bodyHtml = ov?.bodyHtml || _s.bodyHtml;

            const globalA = _s.globalAttachments.map(a => ({
                originalName: a.name,
                renamedName:  _rename(a.name, r.email, jobId),
                size:         a.size,
            }));
            const recipA = (_s.perRecipientAttachments[r.email] || []).map(a => ({
                originalName: a.name,
                renamedName:  _rename(a.name, r.email, jobId),
                size:         a.size,
            }));
            const attachments = [...globalA, ...recipA];
            const emailBytes  = attachments.reduce((s, a) => s + a.size, 0);

            if (batch.length > 0 && (batch.length >= MAX_BATCH_EMAILS || batchBytes + emailBytes > MAX_BATCH_BYTES)) {
                batches.push(_mkBatch(batch, jobId));
                batch = []; batchBytes = 0;
            }

            batch.push({ email: r.email, params: r, subject, bodyHtml, attachments });
            batchBytes += emailBytes;
        }

        if (batch.length) batches.push(_mkBatch(batch, jobId));
        return batches;
    }

    function _mkBatch(emails, jobId) {
        const sender = _s.selectedSender;
        return {
            job_id:         jobId,
            sender_id:      sender?.id,
            sender_address: sender?.address,
            reply_to:       _s.replyTo || sender?.address || '',
            mode:           _s.mode,
            total:          emails.length,
            subject:        _s.subject,
            body:           _s.bodyHtml,
            recipients:     emails.map(e => ({
                email:       e.email,
                params:      e.params,
                subject:     e.subject,
                body:        e.bodyHtml,
                attachments: e.attachments,
            })),
            sent_at: new Date().toISOString(),
        };
    }

    function _rename(name, email, jobId) {
        const dot  = name.lastIndexOf('.');
        const base = dot > 0 ? name.slice(0, dot) : name;
        const ext  = dot > 0 ? name.slice(dot)    : '';
        const safe = email.replace(/[^a-zA-Z0-9.@_-]/g, '_');
        return `${base} - ${safe} - ${jobId}${ext}`;
    }

    // ── Token replacement ──────────────────────────────────────────────

    function applyTokens(html, recipient, dateFormat) {
        if (!html) return '';
        let out = html;
        const fmt = dateFormat || _s.dateFormat || '02 Jan 2006';

        function fmtDate(d) {
            const moA = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'];
            const moF = ['January','February','March','April','May','June','July','August','September','October','November','December'];
            const dd = String(d.getDate()).padStart(2,'0');
            const mm = String(d.getMonth()+1).padStart(2,'0');
            const yyyy = String(d.getFullYear());
            const mon  = d.getMonth();
            let r = '', i = 0;
            while (i < fmt.length) {
                if      (fmt.startsWith('January',i)) { r += moF[mon]; i+=7; }
                else if (fmt.startsWith('Jan',i))     { r += moA[mon]; i+=3; }
                else if (fmt.startsWith('2006',i))    { r += yyyy;     i+=4; }
                else if (fmt.startsWith('01',i))      { r += mm;       i+=2; }
                else if (fmt.startsWith('02',i))      { r += dd;       i+=2; }
                else if (fmt.startsWith('06',i))      { r += yyyy.slice(2); i+=2; }
                else                                  { r += fmt[i];   i++;  }
            }
            return r;
        }

        const now = new Date(), day = 86400000;

        [
            ['@today-30', new Date(now-30*day)],['@today-21', new Date(now-21*day)],
            ['@today-14', new Date(now-14*day)],['@today-7',  new Date(now-7*day)],
            ['@today-1',  new Date(now-1*day)],
            ['@today+30', new Date(now+30*day)],['@today+21', new Date(now+21*day)],
            ['@today+14', new Date(now+14*day)],['@today+7',  new Date(now+7*day)],
            ['@today+1',  new Date(now+1*day)],
            ['@today',    now],
        ].forEach(([k, d]) => { out = out.split(k).join(fmtDate(d)); });

        const moF = ['January','February','March','April','May','June','July','August','September','October','November','December'];
        function fmtMonth(d) { return `${moF[d.getMonth()]} ${d.getFullYear()}`; }
        function addMonths(d, n) { const r = new Date(d); r.setMonth(r.getMonth() + n); return r; }

        [
            ['@this_month-12', addMonths(now,-12)],['@this_month-9', addMonths(now,-9)],
            ['@this_month-3',  addMonths(now,-3)], ['@this_month-1', addMonths(now,-1)],
            ['@this_month+12', addMonths(now,12)], ['@this_month+9', addMonths(now, 9)],
            ['@this_month+3',  addMonths(now, 3)], ['@this_month+1', addMonths(now, 1)],
            ['@this_month',    now],
        ].forEach(([k, d]) => { out = out.split(k).join(fmtMonth(d)); });

        const yr = now.getFullYear();
        [
            ['@this_year-5', yr-5],['@this_year-3', yr-3],['@this_year-1', yr-1],
            ['@this_year+5', yr+5],['@this_year+3', yr+3],['@this_year+1', yr+1],
            ['@this_year',   yr],
        ].forEach(([k, v]) => { out = out.split(k).join(String(v)); });

        [...PARAM_KEYS].sort((a,b) => b.length-a.length).forEach(key => {
            const val = (recipient || {})[key.slice(1)];
            out = out.split(key).join(val != null && val !== '' ? val : `[${key.slice(1)}]`);
        });
        return out;
    }

    // ── CSV parser ─────────────────────────────────────────────────────

    function parseCSV(text) {
        const lines = text.trim().split(/\r?\n/);
        if (!lines.length) return [];
        const hdrs = lines[0].split(',').map(h => h.trim().replace(/^"|"$/g,'').toLowerCase());
        return lines.slice(1).map(line => {
            const vals = line.split(',').map(v => v.trim().replace(/^"|"$/g,''));
            const obj  = {};
            hdrs.forEach((h, i) => { obj[h] = vals[i] || ''; });
            return obj;
        }).filter(r => r.email);
    }

    // ── Utilities ──────────────────────────────────────────────────────

    function fmtBytes(b) {
        if (b < 1024)        return `${b} B`;
        if (b < 1024*1024)   return `${(b/1024).toFixed(1)} KB`;
        return `${(b/1024/1024).toFixed(1)} MB`;
    }

    // ── Public ─────────────────────────────────────────────────────────

    return {
        get, set,
        fetchSenders, fetchTemplates, fetchMergeFields,
        searchRecipients, validateRecipients, dispatch,
        fetchTaxpayerFilters, resolveTaxpayers, taxpayerToRecipient,
        addRecipient, removeRecipient, clearStaged,
        buildFinalRecipients, removeFinalRecipient,
        getRecipientOverride, setRecipientOverride,
        addGlobalAttachment, removeGlobalAttachment, globalAttachmentBytes,
        addRecipientAttachment, removeRecipientAttachment, recipientTotalBytes,
        buildBatches, applyTokens, parseCSV, fmtBytes,
        MAX_GLOBAL_BYTES, MAX_PER_RECIP_BYTES, MAX_COMBINED_BYTES,
        PARAM_KEYS, CSV_PARAM_COLS,
    };
})();

window.SendEmailModel = SendEmailModel;