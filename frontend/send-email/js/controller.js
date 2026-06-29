/* send-email/js/controller.js — NRS Campaign Tool send-campaign controller.
   Orchestrates the 4-step wizard: holds state, validates each step, drives the
   view, and talks to the backend through SendModel. Event delegation on #app so
   handlers survive re-renders. */
'use strict';

const SendController = (() => {
    let state = SendModel.fresh();
    let sse = null;
    let smsAllowed = false;   // resolved once from profile (+ default SMS sender for non-admins)

    const $app = () => document.getElementById('app');
    const rerender = () => SendView.render(state);

    /* ── SMS visibility ──────────────────────────────────────────────────
       SMS is hidden from regular users. It surfaces only for admins, or for a
       non-admin whose office default sender is an SMS sender ("made default"). */
    async function resolveSmsAccess() {
        try {
            const p = await AuthNavModel.fetchProfile();
            if (p && p.is_superadmin) {
                smsAllowed = true;
            } else {
                const s = await SendModel.fetchDefaultSender('sms');
                smsAllowed = !!(s && s.is_default);
            }
        } catch (_) {
            smsAllowed = false;
        }
        state.smsAllowed = smsAllowed;
        if (!state.result && state.step === 1) { rerender(); afterRender(); }
    }

    /* ── Sender resolution (step 1) ──────────────────────────────────────── */
    async function loadSender() {
        state.senderState = 'loading';
        state.sender = null;
        rerender();
        try {
            const s = await SendModel.fetchDefaultSender(state.channel);
            if (s) { state.sender = s; state.senderState = 'ready'; }
            else { state.senderState = 'empty'; }
        } catch (err) {
            state.senderState = 'error';
            state.senderError = err.message;
        }
        rerender();
    }

    function setChannel(ch) {
        if (ch === state.channel) return;
        state.channel = ch;
        // Channel change invalidates channel-specific recipients + sender.
        state.recipients = [];
        state.dupes = 0;
        state.bulk = SendModel.fresh().bulk;
        state.single = { a: '', b: '' };
        state.attachment = null;
        loadSender();
    }

    /* ── Recipients (step 2) ─────────────────────────────────────────────── */
    function recomputeSingle() {
        const { a, b } = state.single;
        const hasB = state.channel === 'sms' ? !!MSUI.cleanPhone(b).replace('+', '') : SendModel.isValidEmail(b);
        state.recipients = hasB ? [SendModel.singleRecipient(state.channel, a, b)] : [];
        state.dupes = 0;
    }

    function recomputeBulk() {
        const b = state.bulk;
        if (!b.byName || !b.sheetName) { state.recipients = []; state.dupes = 0; return; }
        const rows = b.byName[b.sheetName] || [];
        const { recipients, dupes } = SendModel.buildRecipients(state.channel, rows, {
            header: b.header, col1: Number(b.col1) || 1, col2: Number(b.col2) || 1,
        });
        state.recipients = recipients;
        state.dupes = dupes;
    }

    async function onFile(input) {
        const file = input.files && input.files[0];
        if (!file) return;
        try {
            const buf = await file.arrayBuffer();
            const { sheets, byName } = SendModel.parseWorkbook(buf);
            if (!sheets.length) { ToastManager.error('No sheets found in that file.'); return; }
            state.bulk.fileName = file.name;
            state.bulk.sheets = sheets;
            state.bulk.byName = byName;
            state.bulk.sheetName = sheets[0];
            state.bulk.col1 = 1;
            state.bulk.col2 = 2;
            state.bulk.header = true;
            recomputeBulk();
            rerender();
        } catch (err) {
            console.error('Spreadsheet parse error:', err);
            ToastManager.error('Could not read that spreadsheet.');
        }
    }

    /* ── Attachment (step 3, email) ──────────────────────────────────────── */
    async function onAttach(input) {
        const file = input.files && input.files[0];
        if (!file) return;
        if (file.size > SendModel.MAX_ATTACH_BYTES) {
            ToastManager.error('Attachment exceeds the 5 MB limit.');
            input.value = '';
            return;
        }
        state.attachment = { file, id: null, uploading: true, error: '' };
        rerender();
        try {
            const id = await SendModel.uploadAttachment(state.jobId, file);
            if (state.attachment && state.attachment.file === file) {
                state.attachment.id = id;
                state.attachment.uploading = false;
            }
            ToastManager.success('Attachment uploaded.');
        } catch (err) {
            if (state.attachment && state.attachment.file === file) {
                state.attachment.uploading = false;
                state.attachment.error = err.message;
            }
            ToastManager.error('Attachment upload failed: ' + err.message);
        }
        rerender();
    }

    /* ── Editor (step 3, email) — execCommand-based WYSIWYG ───────────────── */
    function syncEditor() {
        const ed = document.getElementById('se-editor');
        if (ed) state.body = ed.innerHTML;
    }

    function exec(cmd, value) {
        const ed = document.getElementById('se-editor');
        if (ed) ed.focus();
        try { document.execCommand(cmd, false, value); } catch (_) {}
        syncEditor();
    }

    // Insert HTML at the caret (NRS logo, horizontal rule). Routes through
    // restoreSel() so a toolbar press that stole focus — notably picking an option
    // from the logo-align <select> — doesn't leave the editor caret-less, which would
    // make execCommand('insertHTML') silently insert nothing.
    function insertHTML(html) {
        if (!restoreSel()) return;
        try { document.execCommand('insertHTML', false, html); } catch (_) {}
        syncEditor();
    }

    // Insert a fully-formed DOM node at the caret. Used for the NRS-logo block, whose
    // wrapping <div style="text-align:…"> must survive intact: execCommand('insertHTML')
    // UNWRAPS a block <div> at the caret (its children get merged into the current
    // line) so the alignment is lost — that's why the logo always landed left. Splicing
    // the real node in via the Range API keeps the wrapper, hence the alignment. Falls
    // back to appending at the end when there's no caret.
    function insertNode(node) {
        const ed = restoreSel();
        if (!ed) return;
        const sel = window.getSelection();
        if (sel && sel.rangeCount) {
            const r = sel.getRangeAt(0);
            r.deleteContents();
            r.insertNode(node);
            r.setStartAfter(node);
            r.collapse(true);
            sel.removeAllRanges();
            sel.addRange(r);
        } else {
            ed.appendChild(node);
        }
        syncEditor();
    }

    function bindEditor() {
        const ed = document.getElementById('se-editor');
        if (!ed || ed.dataset.bound) return;
        ed.dataset.bound = '1';
        const sync = MSUI.debounce(syncEditor, 150);
        ed.addEventListener('input', sync);
        ed.addEventListener('blur', syncEditor);
    }

    /* ── Selection preservation for toolbar actions ──────────────────────────
       A contenteditable drops its selection the instant focus moves to a toolbar
       control — a colour swatch, the native <input type=color> dialog, or the
       logo-align <select>. Left unhandled, execCommand('foreColor') would miss the
       text you'd highlighted and execCommand('insertHTML') would have no caret to
       insert at. So we snapshot the editor's range on toolbar mousedown (which fires
       BEFORE focus shifts) via saveSel(), then restore it via restoreSel() right
       before running the command. */
    let _savedRange = null;

    function saveSel() {
        const ed = document.getElementById('se-editor');
        const sel = window.getSelection && window.getSelection();
        if (ed && sel && sel.rangeCount) {
            const r = sel.getRangeAt(0);
            if (ed.contains(r.commonAncestorContainer)) _savedRange = r.cloneRange();
        }
    }

    // Focus the editor and put the caret back: restore the saved snapshot when it's
    // still valid, otherwise drop the caret at the END of the editor so insertions
    // append rather than no-op (covers an editor that was never clicked into, or one
    // whose selection bounced out through a toolbar <select>). Returns the editor, or
    // null when it isn't mounted.
    function restoreSel() {
        const ed = document.getElementById('se-editor');
        if (!ed) return null;
        ed.focus();
        const sel = window.getSelection && window.getSelection();
        if (!sel) return ed;
        if (_savedRange && ed.contains(_savedRange.commonAncestorContainer)) {
            sel.removeAllRanges();
            sel.addRange(_savedRange);
        } else if (!sel.rangeCount || !ed.contains(sel.getRangeAt(0).commonAncestorContainer)) {
            const r = document.createRange();
            r.selectNodeContents(ed);
            r.collapse(false);   // caret at end
            sel.removeAllRanges();
            sel.addRange(r);
        }
        return ed;
    }

    /* Colour a real selection by hand: extract it, strip any existing text colour on
       the fragment so the new colour wins (lets you re-colour already-coloured text),
       wrap it in a coloured <span>, splice it back, and re-select it. Crucially this
       does NOT need the editor to be the active element — which is the whole problem
       with the freeform picker: the macOS system colour panel stays open and keeps
       window focus, so execCommand('foreColor') silently no-ops. Returns false (caller
       falls back to execCommand) when there's no usable selection. */
    function colorSelectionManually(color) {
        const ed = document.getElementById('se-editor');
        if (!ed || !_savedRange || !ed.contains(_savedRange.commonAncestorContainer)) return false;
        const range = _savedRange.cloneRange();
        if (range.collapsed) return false;
        const frag = range.extractContents();
        frag.querySelectorAll('*').forEach(el => {
            if (el.style) el.style.color = '';
            if (el.removeAttribute) el.removeAttribute('color');
        });
        const span = document.createElement('span');
        span.style.color = color;
        span.appendChild(frag);
        range.insertNode(span);
        const sel = window.getSelection();
        if (sel) {
            sel.removeAllRanges();
            const r = document.createRange();
            r.selectNodeContents(span);
            sel.addRange(r);
            _savedRange = r.cloneRange();
        }
        return true;
    }

    // Apply a text colour. preferManual (the freeform <input type=color>) routes a real
    // selection through colorSelectionManually so it works even while the macOS colour
    // panel holds focus; the preset swatches keep the simpler execCommand path. A
    // collapsed caret falls through to foreColor, which sets the colour for typing next.
    function applyColor(color, preferManual) {
        if (!color) return;
        const ed = restoreSel();
        if (!ed) return;
        const sel = window.getSelection();
        const live = sel && sel.rangeCount && !sel.getRangeAt(0).collapsed;
        if (preferManual && live && colorSelectionManually(color)) {
            syncEditor();
            return;
        }
        try { document.execCommand('foreColor', false, color); } catch (_) {}
        syncEditor();
    }

    function hrColor() {
        const el = document.querySelector('[data-tool="hr-color"]');
        return (el && el.value) || '#b91c1c';
    }

    // Chosen NRS-logo alignment from the toolbar select (left | center | right).
    function logoAlign() {
        const el = document.querySelector('[data-tool="logo-align"]');
        const v = el && el.value;
        return (v === 'left' || v === 'right') ? v : 'center';
    }

    // The logo sits inside a text-aligned block rather than aligning the <img>
    // directly: a wrapping block is the email-safe way to position an image (Outlook
    // ignores margin:auto / float on the <img>), and it lets the Align buttons
    // re-align an already-inserted logo. Built as a real node so insertNode() can
    // splice it in with the alignment intact; serialises back to the same
    // <div style="text-align:…"> in the sent email.
    function logoNode(align) {
        const div = document.createElement('div');
        div.style.textAlign = align;
        div.style.margin = '12px 0';
        const img = document.createElement('img');
        img.src = '/static/globals/assets/nrs-logo.png';
        img.alt = 'NRS';
        img.style.maxWidth = '180px';
        img.style.height = 'auto';
        div.appendChild(img);
        return div;
    }

    /* ── Validation per step ─────────────────────────────────────────────── */
    function validateStep(n) {
        if (n === 1) {
            if (!state.campaignTag.trim()) { ToastManager.warning('Enter a campaign tag.'); return false; }
            if (state.senderState !== 'ready' || !state.sender) { ToastManager.warning('A default sender is required. Add one in Senders.'); return false; }
            return true;
        }
        if (n === 2) {
            if (state.mode === 'single') recomputeSingle(); else recomputeBulk();
            if (!state.recipients.length) { ToastManager.warning('Add at least one valid recipient.'); return false; }
            return true;
        }
        if (n === 3) {
            if (state.channel === 'email') {
                syncEditor();
                if (!state.subject.trim()) { ToastManager.warning('Subject is required.'); return false; }
                const text = (state.body || '').replace(/<[^>]*>/g, '').replace(/&nbsp;/g, ' ').trim();
                if (!text && !/<(img|hr)\b/i.test(state.body || '')) { ToastManager.warning('Message body cannot be empty.'); return false; }
                if (state.attachment && state.attachment.uploading) { ToastManager.warning('Wait for the attachment to finish uploading.'); return false; }
            } else {
                if (!state.smsText.trim()) { ToastManager.warning('Message text cannot be empty.'); return false; }
            }
            return true;
        }
        return true;
    }

    function next() {
        if (!validateStep(state.step)) return;
        if (state.step < 4) { state.step++; rerender(); afterRender(); }
    }
    function back() {
        if (state.step > 1) { state.step--; rerender(); afterRender(); }
    }

    /* ── Compose body (email) — body + optional footer ───────────────────── */
    function composedBody() {
        let body = state.body || '';
        const footer = (state.footer || '').trim();
        if (footer) {
            const safe = MSUI.esc(footer).replace(/\n/g, '<br>');
            body += `<hr><div style="font-size:12px;color:#6b7280;margin-top:8px">${safe}</div>`;
        }
        return body;
    }

    /* ── Submit (step 4) ─────────────────────────────────────────────────── */
    function scheduledAtISO() {
        if (!state.scheduleOn || !state.scheduledLocal) return null;
        const d = new Date(state.scheduledLocal);
        if (isNaN(d.getTime())) return null;
        return d.toISOString();
    }

    async function send() {
        if (state.sending) return;
        if (state.scheduleOn) {
            if (!state.scheduledLocal) { ToastManager.warning('Pick a date and time to schedule.'); return; }
            const d = new Date(state.scheduledLocal);
            if (isNaN(d.getTime())) { ToastManager.warning('That schedule time is invalid.'); return; }
        }
        state.sending = true;
        rerender();
        try {
            if (state.channel === 'sms') {
                await sendSms();
            } else {
                await sendEmail();
            }
        } catch (err) {
            console.error('Dispatch error:', err);
            ToastManager.error(err.message || 'Failed to send campaign.');
            state.sending = false;
            rerender();
        }
    }

    async function sendEmail() {
        const s = state.sender || {};
        const payload = {
            sender_id: s.id || '',
            sender_address: s.address || '',
            reply_to: s.reply_to || '',
            campaign_tag: state.campaignTag.trim(),
            subject: state.subject.trim(),
            body: composedBody(),
            mode: state.mode,
            job_id: state.jobId,
            total: state.recipients.length,
            recipients: state.recipients,
            scheduled_at: scheduledAtISO(),
            attachment_ids: state.attachment && state.attachment.id ? [state.attachment.id] : [],
        };
        const json = await SendModel.dispatchEmail(payload);
        finishSuccess(json);
    }

    async function sendSms() {
        const s = state.sender || {};
        const payload = {
            campaign_tag: state.campaignTag.trim(),
            channel: 'sms',
            provider: s.provider || '',
            sender: s.address || '',
            content_type: 'text',
            text: state.smsText.trim(),
            recipients: state.recipients,
            job_id: state.jobId,
        };
        const json = await SendModel.dispatchSms(payload);
        finishSuccess(json);
    }

    function finishSuccess(json) {
        state.sending = false;
        state.result = {
            jobId: json.job_id || state.jobId,
            total: json.total != null ? json.total : state.recipients.length,
            sseUrl: json.sse_url || '',
            scheduled: !!json.scheduled,
            scheduledAt: json.scheduled_at || null,
        };
        ToastManager.success(json.message || 'Campaign queued.');
        SendView.success(state);
        openStream(withSseToken(state.result.sseUrl));
    }

    // The stream endpoint authenticates via ?token= (EventSource can't send the
    // bearer header); dev mode ignores it. sse_url already carries ?total=, so append.
    function withSseToken(url) {
        if (!url) return url;
        const tok = AuthManager.getAccessToken && AuthManager.getAccessToken();
        if (!tok) return url;
        return url + (url.indexOf('?') >= 0 ? '&' : '?') + 'token=' + encodeURIComponent(tok);
    }

    /* ── SSE (best-effort live progress) ─────────────────────────────────────
       Wire contract (infrastructure/.../sse/publish.go): every event arrives as a
       default `message` (server writes `data: <json>`). Progress ticks are
       {type:"progress", index, total, remaining, status, ...} where `index` is the
       1-based processed count; completion is {type:"done", total}. EventSource
       can't send the bearer header, so on any error we keep the static confirmation. */
    function openStream(url) {
        closeStream();
        if (!url || typeof EventSource === 'undefined') return;
        try {
            sse = new EventSource(url);
        } catch (_) { return; }

        sse.onmessage = ev => {
            let d = null;
            try { d = JSON.parse(ev.data); } catch (_) { return; }
            if (!d) return;
            const total = Number(d.total) || (state.result && state.result.total) || 0;
            if (d.type === 'done') {
                SendView.updateLive(`Completed · ${MSUI.fmtNum(total)} processed`, 100);
                closeStream();
                return;
            }
            const done = Number(d.index) || 0;
            const pct = total > 0 ? Math.round((done / total) * 100) : null;
            const label = total > 0 ? `${MSUI.fmtNum(done)} / ${MSUI.fmtNum(total)} processed` : (d.status || 'Working…');
            SendView.updateLive(label, pct);
        };
        sse.onerror = () => closeStream();
    }
    function closeStream() {
        if (sse) { try { sse.close(); } catch (_) {} sse = null; }
    }

    /* ── Reset ───────────────────────────────────────────────────────────── */
    function reset() {
        closeStream();
        state = SendModel.fresh();
        state.smsAllowed = smsAllowed;   // SMS access already resolved — keep it across "New campaign"
        rerender();
        afterRender();
        loadSender();
    }

    /* ── Post-render hooks (bind contenteditable etc.) ───────────────────── */
    function afterRender() {
        if (!state.result && state.step === 3 && state.channel === 'email') bindEditor();
    }

    /* ── Field syncing ───────────────────────────────────────────────────── */
    function onInput(e) {
        const t = e.target;
        if (t.dataset.field) {
            state[t.dataset.field] = t.type === 'checkbox' ? t.checked : t.value;
            if (t.dataset.field === 'smsText') {
                const len = (state.smsText || '').length;
                const segs = Math.max(1, Math.ceil(len / 153) || 1);
                const c = document.querySelector('[data-sms-count]');
                if (c) c.textContent = `${len} character${len === 1 ? '' : 's'} · ~${segs} segment${segs === 1 ? '' : 's'}`;
            }
            return;
        }
        if (t.dataset.single) {
            // Patch only the count region so the focused text input is preserved.
            state.single[t.dataset.single] = t.value;
            recomputeSingle();
            SendView.patchRecipients(state, false);
            return;
        }
        if (t.dataset.bulk) {
            const key = t.dataset.bulk;
            state.bulk[key] = t.type === 'checkbox' ? t.checked : t.value;
            recomputeBulk();
            // Sheet switch changes available columns → full re-render; column/header
            // tweaks patch the summary+preview in place (keeps number inputs focused).
            if (key === 'sheetName') { rerender(); afterRender(); }
            else SendView.patchRecipients(state, true);
            return;
        }
    }

    /* ── Click delegation ────────────────────────────────────────────────── */
    function onClick(e) {
        const seg = e.target.closest('[data-channel],[data-mode],[data-schedule]');
        if (seg) {
            if (seg.dataset.channel) setChannel(seg.dataset.channel);
            else if (seg.dataset.mode) { state.mode = seg.dataset.mode; if (state.mode === 'single') recomputeSingle(); else recomputeBulk(); rerender(); afterRender(); }
            else if (seg.dataset.schedule) { state.scheduleOn = seg.dataset.schedule === 'later'; rerender(); afterRender(); }
            return;
        }
        const act = e.target.closest('[data-act]');
        if (act) {
            const a = act.dataset.act;
            if (a === 'next') next();
            else if (a === 'back') back();
            else if (a === 'send') send();
            else if (a === 'new') reset();
            else if (a === 'retry-sender') loadSender();
            return;
        }
        // Toolbar
        const sw = e.target.closest('[data-color]');
        if (sw) { e.preventDefault(); applyColor(sw.dataset.color); return; }
        const cmdBtn = e.target.closest('[data-cmd]');
        if (cmdBtn) { e.preventDefault(); exec(cmdBtn.dataset.cmd); return; }
        const tool = e.target.closest('[data-tool]');
        if (tool && tool.tagName === 'BUTTON') {
            e.preventDefault();
            if (tool.dataset.tool === 'hr') insertHTML(`<hr style="border:none;border-top:2px solid ${hrColor()};margin:12px 0">`);
            else if (tool.dataset.tool === 'logo') insertNode(logoNode(logoAlign()));
            return;
        }
        if (e.target.closest('[data-attach-remove]')) {
            state.attachment = null;
            rerender(); afterRender();
            return;
        }
    }

    function onChange(e) {
        const t = e.target;
        if (t.matches('[data-bulk-file]')) { onFile(t); return; }
        if (t.matches('[data-attach-file]')) { onAttach(t); return; }
        if (t.dataset.tool === 'font') { if (t.value) exec('fontName', t.value); return; }
        if (t.dataset.tool === 'size') { exec('fontSize', t.value); return; }
        if (t.dataset.tool === 'color') { applyColor(t.value, true); return; }
        // <select> / checkbox state — fall through to the same handler as inputs so
        // the sheet picker and header toggle update even where only `change` fires.
        if (t.dataset.field || t.dataset.single || t.dataset.bulk) onInput(e);
    }

    /* ── Init ────────────────────────────────────────────────────────────── */
    function init() {
        if (!AuthManager.requireAuth()) return;
        const app = $app();
        if (!app) return;
        app.addEventListener('input', onInput);
        app.addEventListener('change', onChange);
        app.addEventListener('click', onClick);
        // Capture the editor's selection BEFORE a toolbar press steals focus, so the
        // colour controls can recolour the text that was selected (see applyColor).
        app.addEventListener('mousedown', (e) => { if (e.target.closest('.se-toolbar')) saveSel(); }, true);
        rerender();
        afterRender();
        loadSender();
        resolveSmsAccess();   // async — reveals the channel picker only when SMS is permitted
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', SendController.init);
window.SendController = SendController;
