/* send-email/js/view.js — NRS Campaign Tool send-campaign rendering layer.
   Pure rendering: builds HTML from the wizard state; the controller owns all
   events and state mutation. Every interpolated data string goes through MSUI.esc. */
'use strict';

const SendView = (() => {
    const mount = () => document.getElementById('app');
    const { esc, escAttr, fmtNum } = MSUI;

    const STEPS = ['Details', 'Recipients', 'Compose', 'Review'];

    const FONTS = ['Arial', 'Georgia', 'Times New Roman', 'Courier New', 'Verdana', 'system-ui'];
    const SIZES = [
        { v: '1', label: 'Small' }, { v: '3', label: 'Normal' },
        { v: '4', label: 'Large' }, { v: '5', label: 'X-Large' }, { v: '6', label: 'Huge' },
    ];

    function svg(inner) {
        return `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${inner}</svg>`;
    }
    // Inline spinner — a <span> (valid inside <button>/<span>, unlike MSUI.spinner's <div>).
    const inlineSpin = () => '<span class="se-spin" aria-hidden="true"></span>';

    /* ── Page shell + step rail ──────────────────────────────────────────── */
    function stepRail(active) {
        const items = STEPS.map((label, i) => {
            const n = i + 1;
            const cls = n < active ? 'is-done' : n === active ? 'is-active' : '';
            const mark = n < active ? svg('<polyline points="20 6 9 17 4 12"/>') : n;
            return `<li class="se-step ${cls}"><span class="se-step__dot">${mark}</span><span class="se-step__label">${esc(label)}</span></li>`;
        }).join('<li class="se-step__bar" aria-hidden="true"></li>');
        return `<ol class="se-steps" aria-label="Progress">${items}</ol>`;
    }

    function shell(state, innerHTML, footerHTML) {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
            <div class="ms-container ms-page se-page">
                <div class="ms-page-head">
                    <div class="ms-page-head__left">
                        <span class="ms-eyebrow">NRS Campaign Tool</span>
                        <h1 class="ms-page-title">Send Campaign</h1>
                        <p class="ms-page-sub">Compose, choose recipients, and dispatch in a few steps.</p>
                    </div>
                    <div class="ms-page-head__actions">
                        ${stepRail(state.step)}
                    </div>
                </div>
                <div class="se-body">${innerHTML}</div>
                ${footerHTML ? `<div class="se-foot">${footerHTML}</div>` : ''}
            </div>`;
    }

    function navFooter(state, opts) {
        opts = opts || {};
        const back = state.step > 1
            ? `<button class="ms-btn" data-act="back">${svg('<line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/>')} Back</button>`
            : '<span></span>';
        let next;
        if (state.step < 4) {
            next = `<button class="ms-btn ms-btn--primary" data-act="next">Continue ${svg('<line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/>')}</button>`;
        } else {
            const label = state.scheduleOn ? 'Schedule campaign' : 'Send now';
            next = `<button class="ms-btn ms-btn--primary" data-act="send"${state.sending ? ' disabled' : ''}>${state.sending ? inlineSpin() : svg('<line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/>')} ${esc(state.sending ? 'Sending…' : label)}</button>`;
        }
        return `<div class="se-nav">${back}${next}</div>`;
    }

    /* ── STEP 1 — Campaign details ───────────────────────────────────────── */
    function senderBlock(state) {
        if (state.senderState === 'loading') return `<div class="se-sender">${MSUI.spinner('Loading default sender…')}</div>`;
        if (state.senderState === 'error') return `<div class="se-sender">${MSUI.errorState(state.senderError || 'Could not load sender.', 'data-act="retry-sender"')}</div>`;
        if (state.senderState === 'empty') {
            return `<div class="se-sender se-sender--empty">
                ${MSUI.emptyState('No ' + (state.channel === 'sms' ? 'SMS' : 'email') + ' sender configured', 'An admin must add a sender and mark it default before campaigns can go out.')}
                <a class="ms-btn ms-btn--primary se-center" href="/senders">Manage senders</a>
            </div>`;
        }
        const s = state.sender || {};
        const rows = [
            ['From address', s.address || '—'],
            ['Display name', s.display_name || '—'],
        ];
        if (state.channel === 'email') rows.push(['Reply-to', s.reply_to || '—']);
        rows.push(['Provider', (s.provider || '—')]);
        return `
            <div class="se-sender">
                <div class="se-sender__head">
                    <span class="se-sender__title">Default sender</span>
                    ${s.is_default ? MSUI.badge('Default', 'accent') : ''}
                    ${MSUI.statusBadge(s.status)}
                </div>
                <dl class="ms-dl se-dl">
                    ${rows.map(r => `<dt>${esc(r[0])}</dt><dd>${esc(r[1])}</dd>`).join('')}
                </dl>
                <p class="ms-hint">This is the office default — every campaign sends through it. Change it in <a class="se-link" href="/senders">Senders</a>.</p>
            </div>`;
    }

    function step1(state) {
        const seg = (val, label) => `<button type="button" data-channel="${val}" class="${state.channel === val ? 'is-active' : ''}">${esc(label)}</button>`;
        // Channel picker is admin-only — or shown to a non-admin whose office default
        // sender is SMS. Regular email users never see that SMS exists.
        const channelField = state.smsAllowed ? `
                <div class="ms-field">
                    <span class="ms-label">Channel</span>
                    <div class="ms-segmented se-seg" data-seg="channel">${seg('email', 'Email')}${seg('sms', 'SMS')}</div>
                    <span class="ms-hint">Email is the primary channel. SMS is a plain-text secondary channel.</span>
                </div>` : '';
        const inner = `
            <div class="ms-card se-card">
                <div class="ms-field">
                    <label class="ms-label" for="se-tag">Campaign tag / title</label>
                    <input id="se-tag" class="ms-input" type="text" maxlength="160" placeholder="e.g. Q2 Filing Reminder" value="${escAttr(state.campaignTag)}" data-field="campaignTag" autocomplete="off">
                    <span class="ms-hint">Free text used to group and search this campaign later.</span>
                </div>
                ${channelField}
                ${senderBlock(state)}
            </div>`;
        shell(state, inner, navFooter(state));
    }

    /* ── STEP 2 — Recipients ─────────────────────────────────────────────── */
    function previewTable(state) {
        const rows = state.recipients.slice(0, 8);
        if (!rows.length) return '';
        const isSms = state.channel === 'sms';
        const head = isSms ? '<th>Phone</th><th>Serial</th>' : '<th>Serial</th><th>Email</th>';
        const body = rows.map(r => isSms
            ? `<tr><td class="ms-mono">${esc(r.phone)}</td><td>${esc(r.serial_number || '—')}</td></tr>`
            : `<tr><td>${esc(r.serial_number || '—')}</td><td class="ms-mono">${esc(r.email)}</td></tr>`).join('');
        const more = state.recipients.length > rows.length ? `<div class="se-preview__more">+ ${fmtNum(state.recipients.length - rows.length)} more</div>` : '';
        return `<div class="se-preview">
            <div class="ms-table-wrap"><table class="ms-table"><thead><tr>${head}</tr></thead><tbody>${body}</tbody></table></div>
            ${more}
        </div>`;
    }

    function recipientCount(state) {
        const n = state.recipients.length;
        const tone = n > 0 ? 'good' : 'muted';
        const dupes = state.dupes > 0 ? `${fmtNum(state.dupes)} duplicate${state.dupes === 1 ? '' : 's'} removed` : '';
        return `${MSUI.badge(fmtNum(n) + ' valid recipient' + (n === 1 ? '' : 's'), tone)}<span class="ms-hint">${esc(dupes || 'Ready when at least one is valid.')}</span>`;
    }
    // Count + preview wrapped in ONE stable region so the controller can patch it
    // in place (no full re-render → keeps the focused input from being destroyed).
    function recipientSummary(state, withPreview) {
        return `<div class="se-recip" data-recip-summary>
            <div class="se-count">${recipientCount(state)}</div>
            ${withPreview ? previewTable(state) : ''}
        </div>`;
    }
    function patchRecipients(state, withPreview) {
        const host = document.querySelector('[data-recip-summary]');
        if (!host) return;
        const tmp = document.createElement('div');
        tmp.innerHTML = recipientSummary(state, withPreview);
        host.replaceWith(tmp.firstElementChild);
    }

    function singleForm(state) {
        const isSms = state.channel === 'sms';
        const labelB = isSms ? 'Phone number' : 'Email address';
        const typeB = isSms ? 'tel' : 'email';
        const phB = isSms ? '+2348012345678' : 'recipient@example.com';
        return `
            <div class="se-grid2">
                <div class="ms-field">
                    <label class="ms-label" for="se-serial">Serial number</label>
                    <input id="se-serial" class="ms-input" type="text" placeholder="e.g. SN-00123" value="${escAttr(state.single.a)}" data-single="a" autocomplete="off">
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="se-dest">${esc(labelB)}</label>
                    <input id="se-dest" class="ms-input" type="${typeB}" placeholder="${escAttr(phB)}" value="${escAttr(state.single.b)}" data-single="b" autocomplete="off">
                </div>
            </div>
            ${recipientSummary(state, false)}`;
    }

    function bulkForm(state) {
        const isSms = state.channel === 'sms';
        const b = state.bulk;
        const hasFile = !!b.byName;
        const sheetPicker = (hasFile && b.sheets.length > 1)
            ? `<div class="ms-field"><label class="ms-label" for="se-sheet">Sheet</label>
                 <select id="se-sheet" class="ms-select" data-bulk="sheetName">
                   ${b.sheets.map(n => `<option value="${escAttr(n)}"${n === b.sheetName ? ' selected' : ''}>${esc(n)}</option>`).join('')}
                 </select></div>`
            : '';
        const col1Label = isSms ? 'Phone column' : 'Serial column';
        const col2Label = isSms ? 'Serial column' : 'Email column';
        const mapping = hasFile ? `
            <div class="se-grid3">
                ${sheetPicker}
                <div class="ms-field"><label class="ms-label" for="se-c1">${esc(col1Label)}</label>
                    <input id="se-c1" class="ms-input" type="number" min="1" value="${escAttr(b.col1)}" data-bulk="col1"></div>
                <div class="ms-field"><label class="ms-label" for="se-c2">${esc(col2Label)}</label>
                    <input id="se-c2" class="ms-input" type="number" min="1" value="${escAttr(b.col2)}" data-bulk="col2"></div>
            </div>
            <label class="se-check"><input type="checkbox" data-bulk="header"${b.header ? ' checked' : ''}> First row is a header (skip it)</label>
            ${recipientSummary(state, true)}` : '';
        return `
            <div class="ms-field">
                <label class="ms-label" for="se-file">Spreadsheet (.xls / .xlsx)</label>
                <input id="se-file" class="ms-input se-file" type="file" accept=".xls,.xlsx" data-bulk-file>
                ${b.fileName ? `<span class="ms-hint">Loaded: <strong>${esc(b.fileName)}</strong></span>` : `<span class="ms-hint">Columns are 1-based. ${isSms ? 'Phones are cleaned to digits + a single leading “+”.' : 'Invalid emails are dropped; duplicates removed.'}</span>`}
            </div>
            ${mapping}`;
    }

    function step2(state) {
        const seg = (val, label) => `<button type="button" data-mode="${val}" class="${state.mode === val ? 'is-active' : ''}">${esc(label)}</button>`;
        const inner = `
            <div class="ms-card se-card">
                <div class="ms-field">
                    <span class="ms-label">Recipients</span>
                    <div class="ms-segmented se-seg" data-seg="mode">${seg('single', 'Single')}${seg('bulk', 'Bulk upload')}</div>
                </div>
                ${state.mode === 'single' ? singleForm(state) : bulkForm(state)}
            </div>`;
        shell(state, inner, navFooter(state));
    }

    /* ── STEP 3 — Compose ────────────────────────────────────────────────── */
    function toolbar() {
        const btn = (cmd, title, inner) => `<button type="button" class="se-tool" data-cmd="${cmd}" title="${escAttr(title)}" aria-label="${escAttr(title)}">${inner}</button>`;
        const fontOpts = FONTS.map(f => `<option value="${escAttr(f)}">${esc(f)}</option>`).join('');
        const sizeOpts = SIZES.map(s => `<option value="${s.v}"${s.v === '3' ? ' selected' : ''}>${esc(s.label)}</option>`).join('');
        return `
            <div class="se-toolbar" role="toolbar" aria-label="Formatting">
                <select class="ms-select se-tsel" data-tool="font" title="Font family"><option value="">Font</option>${fontOpts}</select>
                <select class="ms-select se-tsel" data-tool="size" title="Font size">${sizeOpts}</select>
                <span class="se-tsep"></span>
                ${btn('bold', 'Bold', '<strong>B</strong>')}
                ${btn('italic', 'Italic', '<em>I</em>')}
                ${btn('underline', 'Underline', '<u>U</u>')}
                <label class="se-tool se-tool--color" title="Text color"><span>A</span><input type="color" data-tool="color" value="#111827"></label>
                <button type="button" class="se-tool se-swatch" data-color="#b91c1c" title="NRS red" aria-label="Text colour: NRS red" style="background:#b91c1c"></button>
                <button type="button" class="se-tool se-swatch" data-color="#f59e0b" title="Yellow" aria-label="Text colour: yellow" style="background:#f59e0b"></button>
                <button type="button" class="se-tool se-swatch" data-color="#111827" title="Black" aria-label="Text colour: black" style="background:#111827"></button>
                <span class="se-tsep"></span>
                ${btn('justifyLeft', 'Align left', svg('<line x1="17" y1="10" x2="3" y2="10"/><line x1="21" y1="6" x2="3" y2="6"/><line x1="21" y1="14" x2="3" y2="14"/><line x1="17" y1="18" x2="3" y2="18"/>'))}
                ${btn('justifyCenter', 'Align center', svg('<line x1="18" y1="10" x2="6" y2="10"/><line x1="21" y1="6" x2="3" y2="6"/><line x1="21" y1="14" x2="3" y2="14"/><line x1="18" y1="18" x2="6" y2="18"/>'))}
                ${btn('justifyRight', 'Align right', svg('<line x1="21" y1="10" x2="7" y2="10"/><line x1="21" y1="6" x2="3" y2="6"/><line x1="21" y1="14" x2="3" y2="14"/><line x1="21" y1="18" x2="7" y2="18"/>'))}
                ${btn('justifyFull', 'Justify', svg('<line x1="21" y1="10" x2="3" y2="10"/><line x1="21" y1="6" x2="3" y2="6"/><line x1="21" y1="14" x2="3" y2="14"/><line x1="21" y1="18" x2="3" y2="18"/>'))}
                <span class="se-tsep"></span>
                <label class="se-tool se-tool--color" title="Horizontal rule color"><span>—</span><input type="color" data-tool="hr-color" value="#b91c1c"></label>
                <button type="button" class="se-tool se-tool--wide" data-tool="hr" title="Insert horizontal rule">Insert rule</button>
                <select class="ms-select se-tsel" data-tool="logo-align" title="NRS logo alignment" aria-label="NRS logo alignment">
                    <option value="center" selected>Logo: center</option>
                    <option value="left">Logo: left</option>
                    <option value="right">Logo: right</option>
                </select>
                <button type="button" class="se-tool se-tool--wide" data-tool="logo" title="Embed NRS logo">NRS logo</button>
            </div>`;
    }

    function attachmentBlock(state) {
        const a = state.attachment;
        let status = '';
        if (a) {
            if (a.uploading) status = `<span class="se-attach__status">${inlineSpin()} Uploading…</span>`;
            else if (a.error) status = `<span class="se-attach__status se-attach__status--err">${esc(a.error)}</span>`;
            else if (a.id) status = `<span class="se-attach__status se-attach__status--ok">${svg('<polyline points="20 6 9 17 4 12"/>')} Uploaded</span>`;
            status = `<div class="se-attach__row">
                <span class="se-attach__name">${svg('<path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/>')} ${esc(a.file.name)} <span class="ms-hint">(${(a.file.size / 1024 / 1024).toFixed(2)} MB)</span></span>
                ${status}
                <button type="button" class="ms-btn ms-btn--ghost ms-btn--sm" data-attach-remove>Remove</button>
            </div>`;
        }
        return `
            <div class="ms-field se-attach">
                <span class="ms-label">Attachment <span class="ms-hint">— optional, one file ≤ 5 MB</span></span>
                <input id="se-attach-file" class="ms-input se-file" type="file" data-attach-file${a ? ' hidden' : ''}>
                ${status}
            </div>`;
    }

    function step3Email(state) {
        return `
            <div class="ms-card se-card">
                <div class="ms-field">
                    <label class="ms-label" for="se-subject">Subject</label>
                    <input id="se-subject" class="ms-input" type="text" maxlength="255" placeholder="Subject line" value="${escAttr(state.subject)}" data-field="subject" autocomplete="off">
                </div>
                <div class="ms-field">
                    <span class="ms-label">Body</span>
                    ${toolbar()}
                    <div id="se-editor" class="se-editor" contenteditable="true" role="textbox" aria-multiline="true" aria-label="Email body"></div>
                    <span class="ms-hint">Rich text — formatting is preserved in the sent email.</span>
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="se-footer">Footer <span class="ms-hint">— optional, appended below the body</span></label>
                    <textarea id="se-footer" class="ms-textarea se-footer" rows="2" placeholder="e.g. Nigeria Revenue Service · Do not reply" data-field="footer">${esc(state.footer)}</textarea>
                </div>
                ${attachmentBlock(state)}
            </div>`;
    }

    function step3Sms(state) {
        const len = (state.smsText || '').length;
        const segs = Math.max(1, Math.ceil(len / 153) || 1);
        return `
            <div class="ms-card se-card">
                <div class="ms-field">
                    <label class="ms-label" for="se-sms">Message text</label>
                    <textarea id="se-sms" class="ms-textarea se-sms" rows="6" placeholder="Type your SMS message…" data-field="smsText">${esc(state.smsText)}</textarea>
                    <div class="se-sms__meta"><span class="ms-hint" data-sms-count>${len} character${len === 1 ? '' : 's'} · ~${segs} segment${segs === 1 ? '' : 's'}</span></div>
                </div>
            </div>`;
    }

    function step3(state) {
        const inner = state.channel === 'sms' ? step3Sms(state) : step3Email(state);
        shell(state, inner, navFooter(state));
        // Restore editor HTML after mount (contenteditable is not value-bound).
        if (state.channel === 'email') {
            const ed = document.getElementById('se-editor');
            if (ed) ed.innerHTML = state.body || '';
        }
    }

    /* ── STEP 4 — Review & Send ──────────────────────────────────────────── */
    function reviewRow(label, value, mono) {
        return `<dt>${esc(label)}</dt><dd${mono ? ' class="ms-mono"' : ''}>${esc(value)}</dd>`;
    }

    function step4(state) {
        const s = state.sender || {};
        const isSms = state.channel === 'sms';
        const rows = [
            ['Channel', isSms ? 'SMS' : 'Email'],
            ['Campaign tag', state.campaignTag || '—'],
            ['Sender', (s.display_name ? s.display_name + ' · ' : '') + (s.address || '—')],
        ];
        if (!isSms) rows.push(['Reply-to', s.reply_to || '—']);
        if (!isSms) rows.push(['Subject', state.subject || '—']);
        rows.push(['Recipients', fmtNum(state.recipients.length)]);
        if (!isSms) {
            const a = state.attachment;
            rows.push(['Attachment', a && a.id ? a.file.name : (a ? a.file.name + ' (not uploaded)' : 'None')]);
        }

        const dt = state.scheduledLocal;
        const inner = `
            <div class="ms-card se-card">
                <div class="se-review">
                    <dl class="ms-dl se-dl">${rows.map(r => reviewRow(r[0], r[1], r[0] === 'Sender' || r[0] === 'Reply-to')).join('')}</dl>
                </div>
                <div class="ms-field se-schedule">
                    <span class="ms-label">When to send</span>
                    <div class="ms-segmented se-seg" data-seg="schedule">
                        <button type="button" data-schedule="now" class="${!state.scheduleOn ? 'is-active' : ''}">Send now</button>
                        <button type="button" data-schedule="later" class="${state.scheduleOn ? 'is-active' : ''}">Schedule</button>
                    </div>
                    ${state.scheduleOn ? `<input class="ms-input se-when" type="datetime-local" value="${escAttr(dt)}" data-field="scheduledLocal">` : ''}
                    ${state.scheduleOn ? '<span class="ms-hint">First delivery is deferred to this local time.</span>' : ''}
                </div>
            </div>`;
        shell(state, inner, navFooter(state));
    }

    /* ── SUCCESS screen ──────────────────────────────────────────────────── */
    function success(state) {
        const r = state.result || {};
        const sched = r.scheduled && r.scheduledAt ? MSUI.fmtDateTime(r.scheduledAt) : null;
        const rows = [
            ['Job ID', r.jobId || '—'],
            ['Recipients', fmtNum(r.total)],
            ['Status', sched ? 'Scheduled' : 'Queued'],
        ];
        if (sched) rows.push(['Scheduled for', sched]);
        const el = mount();
        if (!el) return;
        el.innerHTML = `
            <div class="ms-container ms-page se-page">
                <div class="se-success">
                    <div class="se-success__icon">${svg('<path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/>')}</div>
                    <h1 class="se-success__title">${esc(sched ? 'Campaign scheduled' : 'Campaign queued')}</h1>
                    <p class="se-success__sub">${esc(sched ? 'Your campaign is scheduled and will be delivered at the set time.' : 'Your campaign was accepted and is being delivered in the background.')}</p>
                    <dl class="ms-dl se-dl se-success__dl">${rows.map(x => `<dt>${esc(x[0])}</dt><dd class="ms-mono">${esc(x[1])}</dd>`).join('')}</dl>
                    <div class="se-success__live" id="se-live" hidden>
                        <div class="se-success__live-head">Live progress</div>
                        <div class="se-progress"><div class="se-progress__bar" id="se-live-bar" style="width:0%"></div></div>
                        <div class="se-success__live-meta" id="se-live-meta">Connecting…</div>
                    </div>
                    <div class="se-success__actions">
                        <button class="ms-btn ms-btn--primary" data-act="new">New campaign</button>
                        <a class="ms-btn" href="/past-campaigns">View past campaigns</a>
                    </div>
                </div>
            </div>`;
    }

    /* Update live SSE panel without re-rendering the page. */
    function updateLive(meta, pct) {
        const live = document.getElementById('se-live');
        if (live && live.hasAttribute('hidden')) live.removeAttribute('hidden');
        const m = document.getElementById('se-live-meta');
        if (m && meta != null) m.textContent = meta;
        const bar = document.getElementById('se-live-bar');
        if (bar && pct != null) bar.style.width = Math.max(0, Math.min(100, pct)) + '%';
    }

    function render(state) {
        if (state.result) return success(state);
        switch (state.step) {
            case 1: return step1(state);
            case 2: return step2(state);
            case 3: return step3(state);
            case 4: return step4(state);
            default: return step1(state);
        }
    }

    return { render, success, updateLive, patchRecipients, FONTS, SIZES };
})();

window.SendView = SendView;
