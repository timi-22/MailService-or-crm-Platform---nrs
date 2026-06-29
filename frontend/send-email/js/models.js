/* send-email/js/models.js — NRS Campaign Tool send-campaign data + state layer */
'use strict';

const SendModel = (() => {

    const API = {
        SENDERS:      ch => '/api/v1/senders?channel=' + encodeURIComponent(ch),
        UPLOAD:       '/api/v1/send-email/upload-attachments',
        DISPATCH:     '/api/v1/send-email/dispatch',
        MSG_DISPATCH: '/api/v1/send-message/dispatch',
    };

    const MAX_ATTACH_BYTES = 5 * 1024 * 1024; // spec: one file ≤ 5MB
    // The final segment (TLD) must be ≥ 2 chars — every real TLD is (.co, .com, .ng),
    // so a single-char tail like "a@b.c" is a typo and must fail.
    const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/;

    /* ── Wizard state (single source of truth) ───────────────────────────
       Re-created on reset; the controller drives it, the view reads it. */
    function fresh() {
        return {
            step: 1,                 // 1..4
            jobId: newJobId(),       // minted once, reused for upload + dispatch
            channel: 'email',        // 'email' | 'sms'
            smsAllowed: false,       // SMS UI shown only to admins (or a non-admin whose default sender is SMS)
            campaignTag: '',
            sender: null,            // resolved default sender (read-only)
            senderState: 'loading',  // 'loading' | 'ready' | 'empty' | 'error'
            senderError: '',
            mode: 'single',          // 'single' | 'bulk'
            // recipients: email → {serial_number,email}; sms → {phone,serial_number}
            recipients: [],
            dupes: 0,
            // single-entry scratch
            single: { a: '', b: '' },     // a=serial, b=email|phone
            // bulk parsing scratch
            bulk: { fileName: '', sheets: [], byName: null, sheetName: '', header: true, col1: 1, col2: 2 },
            // compose
            subject: '',
            body: '',                // editor innerHTML (email) — synced on submit
            footer: '',              // optional plain footer text (email)
            smsText: '',             // plain text (sms)
            // attachment (email only, one ≤5MB)
            attachment: null,        // { file, id, uploading, error }
            // send
            scheduleOn: false,
            scheduledLocal: '',      // datetime-local value
            sending: false,
            // result
            result: null,            // { jobId, total, sseUrl, scheduled, scheduledAt }
        };
    }

    function newJobId() {
        try {
            if (window.crypto && crypto.randomUUID) return crypto.randomUUID();
        } catch (_) {}
        // RFC4122-ish fallback
        return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, c => {
            const r = (Math.random() * 16) | 0;
            const v = c === 'x' ? r : (r & 0x3) | 0x8;
            return v.toString(16);
        });
    }

    /* ── Senders ─────────────────────────────────────────────────────────
       GET /api/v1/senders?channel= → {success, senders:[Sender]} default-first.
       Pick the default (or first) sender for the chosen channel. */
    async function fetchDefaultSender(channel) {
        const json = await AuthManager.authRequest(API.SENDERS(channel));
        const senders = Array.isArray(json.senders) ? json.senders : [];
        if (!senders.length) return null;
        return senders.find(s => s.is_default) || senders[0];
    }

    /* ── Bulk spreadsheet parse (SheetJS) ────────────────────────────────
       Returns { sheets:[names], byName:{name: rows} }; rows are arrays of
       cell strings (header:1, raw:false). */
    function parseWorkbook(arrayBuffer) {
        const wb = XLSX.read(arrayBuffer, { type: 'array' });
        const sheets = wb.SheetNames.slice();
        const byName = {};
        sheets.forEach(name => {
            byName[name] = XLSX.utils.sheet_to_json(wb.Sheets[name], { header: 1, raw: false });
        });
        return { sheets, byName };
    }

    /* ── Build recipients from parsed rows ───────────────────────────────
       email: col1=serial, col2=email; drop empty/invalid email, de-dupe by
       email (keep first). sms: col1=phone, col2=serial; clean phones, drop
       empty phone, de-dupe by phone. Columns are 1-based in the UI.
       Returns { recipients, dupes }. */
    function buildRecipients(channel, rows, opts) {
        const start = opts.header ? 1 : 0;
        const seen = new Set();
        const out = [];
        let dupes = 0;

        for (let i = start; i < rows.length; i++) {
            const row = rows[i] || [];
            if (channel === 'sms') {
                const phone = MSUI.cleanPhone(String(row[opts.col1 - 1] != null ? row[opts.col1 - 1] : ''));
                const serial = String(row[opts.col2 - 1] != null ? row[opts.col2 - 1] : '').trim();
                if (!phone || phone === '+') continue;
                if (seen.has(phone)) { dupes++; continue; }
                seen.add(phone);
                out.push({ phone, serial_number: serial });
            } else {
                const serial = String(row[opts.col1 - 1] != null ? row[opts.col1 - 1] : '').trim();
                const email = String(row[opts.col2 - 1] != null ? row[opts.col2 - 1] : '').trim().toLowerCase();
                if (!email || !EMAIL_RE.test(email)) continue;
                if (seen.has(email)) { dupes++; continue; }
                seen.add(email);
                out.push({ serial_number: serial, email });
            }
        }
        return { recipients: out, dupes };
    }

    function singleRecipient(channel, a, b) {
        if (channel === 'sms') {
            return { phone: MSUI.cleanPhone(b), serial_number: String(a == null ? '' : a).trim() };
        }
        return { serial_number: String(a == null ? '' : a).trim(), email: String(b == null ? '' : b).trim().toLowerCase() };
    }

    function isValidEmail(s) { return EMAIL_RE.test(String(s || '').trim().toLowerCase()); }

    /* ── Attachment upload (multipart; one file) ─────────────────────────
       POST /upload-attachments  files[] + job_id → {success, attachments:[{id,...}]} */
    async function uploadAttachment(jobId, file) {
        const fd = new FormData();
        fd.append('files[]', file, file.name);
        fd.append('job_id', jobId);
        const res = await AuthManager.authUpload(API.UPLOAD, fd);
        const json = await res.json();
        if (!res.ok || !json.success) throw new Error(json.message || ('Upload failed (HTTP ' + res.status + ')'));
        const first = (json.attachments || [])[0];
        if (!first || !first.id) throw new Error('Upload returned no attachment id');
        return first.id;
    }

    /* ── Email dispatch ──────────────────────────────────────────────────
       POST /send-email/dispatch → {success, job_id, total, sse_url, scheduled, scheduled_at, message} */
    async function dispatchEmail(payload) {
        const res = await AuthManager.authFetch(API.DISPATCH, { method: 'POST', body: JSON.stringify(payload) });
        const json = await res.json();
        if (!res.ok || !json.success) throw new Error(json.message || ('Dispatch failed (HTTP ' + res.status + ')'));
        return json;
    }

    /* ── SMS dispatch ────────────────────────────────────────────────────
       POST /send-message/dispatch → 202 {success, job_id, total, sse_url, campaign_id, message} */
    async function dispatchSms(payload) {
        const res = await AuthManager.authFetch(API.MSG_DISPATCH, { method: 'POST', body: JSON.stringify(payload) });
        const json = await res.json();
        if (!res.ok || !json.success) throw new Error(json.message || ('Dispatch failed (HTTP ' + res.status + ')'));
        return json;
    }

    return {
        fresh, newJobId, MAX_ATTACH_BYTES,
        fetchDefaultSender,
        parseWorkbook, buildRecipients, singleRecipient, isValidEmail,
        uploadAttachment, dispatchEmail, dispatchSms,
    };
})();

window.SendModel = SendModel;
