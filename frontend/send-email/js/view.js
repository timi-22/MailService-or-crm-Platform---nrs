/* ============================================================
   send-email/js/view.js  —  E-mailing Client
   Pure rendering. No business logic.
   ============================================================ */
'use strict';

const SendEmailView = (() => {

    // ── Icons ─────────────────────────────────────────────────────────
    const I = {
        arrow:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>`,
        check:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>`,
        trash:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/></svg>`,
        file:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><polyline points="13 2 13 9 20 9"/></svg>`,
        close:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>`,
        spin:   `<svg class="se-spinner" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10" stroke-opacity=".2"/><path d="M12 2a10 10 0 0 1 10 10" stroke-linecap="round"/></svg>`,
    };

    const _esc = s => String(s ?? '')
        .replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');

    const _fmtN = n => Number(n || 0).toLocaleString();

    // ── Step navigation ────────────────────────────────────────────────
    function goToStep(n) {
        document.querySelectorAll('.se-panel').forEach(p => p.classList.add('hidden'));
        document.getElementById(`se-panel-${n}`)?.classList.remove('hidden');
        document.querySelectorAll('.se-step').forEach(s => {
            const sn = parseInt(s.dataset.step, 10);
            s.classList.toggle('active', sn === n);
            s.classList.toggle('done',   sn < n);
        });
        window.scrollTo({ top: 0, behavior: 'smooth' });
    }

    // ── Step 1: senders ────────────────────────────────────────────────
    function renderSenders(senders, selectedId) {
        const el = document.getElementById('se-sender-list');
        if (!el) return;
        if (!senders.length) {
            el.innerHTML = `<div class="se-empty-note">No sender addresses configured.</div>`;
            return;
        }
        el.innerHTML = senders.map(s => `
        <label class="se-sender-item ${s.id === selectedId ? 'active' : ''}" data-sender-id="${_esc(s.id)}">
            <input type="radio" name="se-sender" value="${_esc(s.id)}" ${s.id === selectedId ? 'checked' : ''} style="display:none">
            <div class="se-sender-item__radio"></div>
            <div class="se-sender-item__name">${_esc(s.sender_name)}</div>
            <span class="se-sender-item__addr">${_esc(s.address)}</span>
        </label>`).join('');
    }

    // ── Step 2: name search ────────────────────────────────────────────
    function renderSearchResults(taxpayers, isStaged) {
        const el = document.getElementById('se-search-results');
        if (!el) return;
        if (!taxpayers.length) {
            el.innerHTML = `<div class="se-empty-note">No taxpayers match.</div>`;
            return;
        }
        el.innerHTML = taxpayers.map(t => {
            const id      = t.taxpayer_id || t.email;
            const staged  = isStaged(id);
            const noEmail = !t.email;
            const meta    = [t.email || 'no email on file', t.tin, t.office_name].filter(Boolean).map(_esc).join(' · ');
            return `
            <div class="se-result-row" data-tp-id="${_esc(id)}">
                <div class="se-result-row__info">
                    <div class="se-result-row__name">${_esc(t.name || '(no name)')}</div>
                    <div class="se-result-row__meta">${meta}</div>
                </div>
                <button class="se-btn se-btn--add" data-add-recipient="${_esc(id)}" ${staged || noEmail ? 'disabled' : ''}>
                    ${noEmail ? 'No email' : staged ? `${I.check} Added` : `Add ${I.arrow}`}
                </button>
            </div>`;
        }).join('');
    }

    function renderChips(recipients) {
        const el    = document.getElementById('se-chips');
        const count = document.getElementById('se-staged-count');
        const clear = document.getElementById('se-clear-staged');
        if (count) count.textContent = `${_fmtN(recipients.length)} recipient${recipients.length !== 1 ? 's' : ''} staged`;
        if (clear) clear.style.display = recipients.length ? '' : 'none';
        if (!el) return;
        if (!recipients.length) { el.innerHTML = ''; return; }
        // Cap the visible chips so a 5,000-strong audience doesn't melt the DOM.
        const CAP = 300;
        const shown = recipients.slice(0, CAP).map(r => {
            const id = r.taxpayer_id || r.email;
            return `
            <div class="se-chip" data-chip="${_esc(id)}">
                <span class="se-chip__name">${_esc(r.name || r.email)}</span>
                <span class="se-chip__email">${_esc(r.email)}</span>
                <button class="se-chip__remove" data-remove-chip="${_esc(id)}" aria-label="Remove">${I.close}</button>
            </div>`;
        }).join('');
        const more = recipients.length > CAP
            ? `<div class="se-chip se-chip--more">+ ${_fmtN(recipients.length - CAP)} more…</div>` : '';
        el.innerHTML = shown + more;
    }

    // ── Step 2: tax-IDs resolve result ─────────────────────────────────
    function renderTaxIdsResult(res) {
        const el = document.getElementById('se-taxids-result');
        if (!el) return;
        el.classList.remove('hidden');
        if (!res.success) {
            el.innerHTML = `<div class="se-empty-note">${_esc(res.message || 'Could not resolve tax IDs.')}</div>`;
            return;
        }
        const resolved = res.taxpayers.length;
        const exempt   = res.exempted || [];
        const head = `<div class="se-tax-preview__head">${_fmtN(resolved)} of ${_fmtN(res.requested)} resolved${exempt.length ? ` · ${_fmtN(exempt.length)} exempted` : ''}</div>`;
        let body = '';
        if (exempt.length) {
            const reasonLabel = r => r === 'not_found' ? 'not found'
                : r === 'out_of_coverage' ? 'outside your coverage' : (r || 'exempted');
            const rows = exempt.slice(0, 100).map(e => `
                <div class="se-tax-row se-tax-row--exempt">
                    <span class="se-tax-row__name">${_esc(e.taxid)}</span>
                    <span class="se-tax-row__meta">${_esc(reasonLabel(e.reason))}</span>
                </div>`).join('');
            const more = exempt.length > 100 ? `<div class="se-tax-more">+ ${_fmtN(exempt.length - 100)} more…</div>` : '';
            body = `<div class="se-tax-preview__sub">Exempted tax IDs</div><div class="se-tax-preview__list">${rows}${more}</div>`;
        }
        el.innerHTML = head + body;
    }

    // ── Step 2: taxpayer audience filter ───────────────────────────────
    function renderTaxpayerFilters(offices, states) {
        const offOpts = offices.length
            ? offices.map(o => `<option value="${_esc(String(o.office_id))}">${_esc(o.name)} (#${_esc(String(o.office_id))})</option>`).join('')
            : `<option value="" disabled>No offices in your coverage</option>`;
        const stOpts = states.length
            ? states.map(s => `<option value="${_esc(String(s.state_id))}">${_esc(s.name)}</option>`).join('')
            : `<option value="" disabled>No states in your coverage</option>`;

        const set = (id, html) => { const el = document.getElementById(id); if (el) el.innerHTML = html; };
        set('se-tax-offices',    offOpts);
        set('se-except-offices', offOpts);
        set('se-tax-states',     stOpts);
        set('se-except-states',  stOpts);
    }

    function renderTaxpayerPreview(taxpayers, total) {
        const el = document.getElementById('se-tax-preview');
        if (!el) return;
        el.classList.remove('hidden');
        if (!total) {
            el.innerHTML = `<div class="se-empty-note">No taxpayers match this filter.</div>`;
            return;
        }
        const sample = taxpayers.slice(0, 8).map(t => `
            <div class="se-tax-row">
                <div class="se-tax-row__name">${_esc(t.name || '(no name)')}</div>
                <div class="se-tax-row__meta">${_esc(t.email || 'no email on file')}${t.tin ? ` · ${_esc(t.tin)}` : ''}${t.office_name ? ` · ${_esc(t.office_name)}` : ''}</div>
            </div>`).join('');
        const more = total > taxpayers.length
            ? `<div class="se-tax-more">+ ${_fmtN(total - taxpayers.length)} more…</div>` : '';
        el.innerHTML = `
            <div class="se-tax-preview__head">${_fmtN(total)} taxpayer${total !== 1 ? 's' : ''} match this filter</div>
            <div class="se-tax-preview__list">${sample}${more}</div>`;
    }

    // ── Step 3: compose ────────────────────────────────────────────────
    function renderTemplateList(templates, selectedId, query) {
        const el = document.getElementById('se-tpl-list');
        if (!el) return;
        const q = (query || '').toLowerCase();
        const filtered = templates.filter(t =>
            !q || (t.name || '').toLowerCase().includes(q) || (t.subject || '').toLowerCase().includes(q)
        );
        if (!filtered.length) {
            el.innerHTML = `<div class="se-empty-note">No templates match.</div>`;
            return;
        }
        el.innerHTML = filtered.map(t => {
            const id = t.id || t.ID;
            return `
            <div class="se-tpl-item ${id === selectedId ? 'active' : ''}" data-tpl-id="${_esc(id)}">
                <div class="se-tpl-item__head">
                    <span class="se-tpl-item__name">${_esc(t.name)}</span>
                    <span class="se-tpl-item__scope se-tpl-item__scope--${_esc(t.scope)}">${_esc(t.scope)}</span>
                </div>
                <div class="se-tpl-item__subject">${_esc(t.subject || '—')}</div>
            </div>`;
        }).join('');
    }

    // Taxpayer merge variables — a single flat list of click-to-insert pills.
    function renderMergeFields(fields) {
        const el = document.getElementById('se-fields-pills');
        if (!el) return;
        if (!fields.length) { el.innerHTML = `<span class="se-empty-note">No variables.</span>`; return; }
        el.innerHTML = fields.map(f =>
            `<button class="se-field-pill" type="button" data-field-key="${_esc(f.key)}" title="${_esc(f.label)} — e.g. ${_esc(f.example)}">${_esc(f.key)}</button>`
        ).join('');
    }

    // Single shared attachment (≤5 MB) — render the staged file, or nothing.
    function renderAttachment(attachment, maxBytes) {
        const el = document.getElementById('se-attach-list');
        if (!el) return;
        if (!attachment) { el.innerHTML = ''; return; }
        const pct = Math.min(100, (attachment.size / maxBytes) * 100);
        el.innerHTML = `
        <div class="se-attach-item">
            ${I.file}
            <span class="se-attach-item__name">${_esc(attachment.name)}</span>
            <span class="se-attach-item__size">${SendEmailModel.fmtBytes(attachment.size)}</span>
            <button class="se-attach-item__remove" data-remove-attach aria-label="Remove">${I.close}</button>
        </div>
        <div class="se-attach-meter">
            <div class="se-attach-meter__bar">
                <div class="se-attach-meter__fill" style="width:${pct.toFixed(1)}%;background:${pct > 85 ? '#dc2626' : 'var(--ms-red)'}"></div>
            </div>
            <span class="se-attach-meter__label">${SendEmailModel.fmtBytes(attachment.size)} / ${SendEmailModel.fmtBytes(maxBytes)}</span>
        </div>`;
    }

    function setBodyHTML(html) {
        const ed = document.getElementById('se-body-editor');
        if (ed) ed.innerHTML = html || '';
        const src = document.getElementById('se-body-source');
        if (src) src.value = html || '';
    }

    function getBodyHTML() {
        const src = document.getElementById('se-body-source');
        if (src && src.style.display !== 'none') return src.value;
        return document.getElementById('se-body-editor')?.innerHTML || '';
    }

    // Render the live preview against a sample taxpayer (variables substituted).
    function updatePreview(subject, bodyHtml, sample) {
        const subEl  = document.getElementById('se-preview-subject-line');
        const bodyEl = document.getElementById('se-preview-body');
        if (subEl)  subEl.textContent = subject || 'Subject line';
        if (bodyEl) {
            bodyEl.innerHTML = bodyHtml
                ? bodyHtml
                : `<div class="se-preview-placeholder">${I.spin}<p>Your email preview will appear here</p></div>`;
        }
        const wrap = document.getElementById('se-preview-sample');
        const lbl  = document.getElementById('se-preview-sample-label');
        if (wrap) wrap.style.display = sample ? '' : 'none';
        if (lbl && sample) lbl.textContent = `Sample: ${sample.name || sample.email || '—'}`;
    }

    // ── Step 4: review & send ──────────────────────────────────────────
    function renderReviewSummary(model) {
        const el = document.getElementById('se-review-summary');
        if (!el) return;
        const sender = model.get('selectedSender');
        const recips = model.get('stagedRecipients');
        const att    = model.get('attachment');
        el.innerHTML = `
        <div class="se-review-summary-grid">
            <div class="se-review-stat">
                <div class="se-review-stat__val">${_fmtN(recips.length)}</div>
                <div class="se-review-stat__label">Taxpayers</div>
            </div>
            <div class="se-review-stat">
                <div class="se-review-stat__val se-review-stat__val--sm">${_esc(sender?.address || '—')}</div>
                <div class="se-review-stat__label">Sender</div>
            </div>
            <div class="se-review-stat">
                <div class="se-review-stat__val">${att ? 1 : 0}</div>
                <div class="se-review-stat__label">Attachment</div>
            </div>
            <div class="se-review-stat">
                <div class="se-review-stat__val se-review-stat__val--sm">${_esc(model.get('subject') || '—')}</div>
                <div class="se-review-stat__label">Subject</div>
            </div>
        </div>`;
    }

    function renderReviewList(recipients, model) {
        const el      = document.getElementById('se-review-list');
        const countEl = document.getElementById('se-review-count');
        const sendLbl = document.getElementById('se-send-count-label');
        if (!el) return;

        if (countEl) countEl.textContent = `${_fmtN(recipients.length)} recipient${recipients.length !== 1 ? 's' : ''}`;
        if (sendLbl) sendLbl.textContent = _fmtN(recipients.length);

        if (!recipients.length) { el.innerHTML = `<div class="se-empty-note">No recipients.</div>`; return; }

        // Cap the rendered rows — the audience can be thousands strong.
        const CAP = 500;
        const rawSubject = model.get('subject') || '';
        const rows = recipients.slice(0, CAP).map((r, i) => {
            const id  = r.taxpayer_id || r.email;
            const sub = model.applyVars(rawSubject, r);
            return `
            <div class="se-review-card" data-review-id="${_esc(id)}">
                <div class="se-review-card__idx">${i + 1}</div>
                <div class="se-review-card__main">
                    <div class="se-review-card__name">${_esc(r.name || r.email)}</div>
                    <div class="se-review-card__email">${_esc(r.email)}${r.tin ? ` · ${_esc(r.tin)}` : ''}${r.office_name ? ` · ${_esc(r.office_name)}` : ''}</div>
                    <div class="se-review-card__subject" title="${_esc(sub)}">${_esc(sub) || '—'}</div>
                </div>
                <div class="se-review-card__actions">
                    <button class="se-review-action-btn se-review-action-btn--danger" data-remove-review="${_esc(id)}" title="Remove">${I.trash}</button>
                </div>
            </div>`;
        }).join('');
        const more = recipients.length > CAP
            ? `<div class="se-empty-note">Showing first ${_fmtN(CAP)} of ${_fmtN(recipients.length)} — all will be sent.</div>` : '';
        el.innerHTML = rows + more;
    }

    // ── Step 4: dispatch progress ──────────────────────────────────────
    function showDispatch() {
        document.getElementById('se-send-action')?.classList.add('hidden');
        document.getElementById('se-dispatch')?.classList.remove('hidden');
        document.getElementById('se-step4-footer')?.classList.add('hidden');
    }

    function updateProgress(idx, total) {
        const bar  = document.getElementById('se-progress-bar');
        const sent = document.getElementById('se-progress-sent');
        const pct  = document.getElementById('se-progress-pct');
        const rem  = document.getElementById('se-progress-remaining');
        const p    = total ? Math.round((idx / total) * 100) : 0;
        if (bar)  bar.style.width = `${p}%`;
        if (sent) sent.textContent = `${_fmtN(idx)} sent`;
        if (pct)  pct.textContent  = `${p}%`;
        if (rem)  rem.textContent  = `${_fmtN(total - idx)} remaining`;
    }

    function updateStatusCounter(status, val) {
        const map = { sent:'sc-sent', deferred:'sc-deferred', bounced_hard:'sc-bounced-hard', bounced_soft:'sc-bounced-soft', rejected:'sc-rejected' };
        const el  = document.getElementById(map[status]);
        if (el) el.textContent = _fmtN(val);
    }

    function appendLogEntry(entry) {
        const log = document.getElementById('se-sse-log');
        if (!log) return;
        const row = document.createElement('div');
        row.className = `se-log-entry se-log-entry--${entry.status}`;
        row.innerHTML = `
            <span class="se-log-idx">${_esc(entry.index)}</span>
            <span class="se-log-code">${_esc(entry.smtp_code || '')}</span>
            <span class="se-log-email">${_esc(entry.email)}</span>
            <span class="se-log-subject">${_esc(entry.subject || '')}</span>
            <span class="se-log-status">${_esc(entry.status)}</span>`;
        if (log.children.length >= 10000) log.removeChild(log.lastChild);
        log.insertBefore(row, log.firstChild);
    }

    function showDoneBanner(stats) {
        document.querySelector('.se-dispatch__warning')?.style.setProperty('display','none');
        const summary = document.getElementById('se-done-summary');
        if (summary) {
            const bounced = (stats.bounced_hard || 0) + (stats.bounced_soft || 0);
            summary.textContent = ` ${_fmtN(stats.sent)} sent · ${_fmtN(stats.deferred)} queued · ${_fmtN(bounced)} failed · ${_fmtN(stats.rejected)} rejected`;
        }
        document.getElementById('se-done-banner')?.classList.remove('hidden');
        const backBtn = document.getElementById('se-back-to-compose-btn');
        if (backBtn) backBtn.style.display = 'none';
        document.getElementById('se-new-dispatch-btn')?.classList.remove('hidden');
    }

    // Scheduled send: no live SSE — confirm the future delivery time instead.
    function showScheduledBanner(total, scheduledAt) {
        document.querySelector('.se-dispatch__warning')?.style.setProperty('display','none');
        document.querySelector('.se-progress-wrap')?.style.setProperty('display','none');
        document.querySelector('.se-status-counters')?.style.setProperty('display','none');
        document.querySelector('.se-sse-log-header')?.style.setProperty('display','none');
        document.getElementById('se-sse-log')?.style.setProperty('display','none');

        const summary = document.getElementById('se-scheduled-summary');
        if (summary) {
            let when = scheduledAt;
            try { when = new Date(scheduledAt).toLocaleString(undefined, { dateStyle:'medium', timeStyle:'short' }); } catch {}
            summary.textContent = ` ${_fmtN(total)} email${total !== 1 ? 's' : ''} will be delivered at ${when}.`;
        }
        document.getElementById('se-scheduled-banner')?.classList.remove('hidden');
        const backBtn = document.getElementById('se-back-to-compose-btn');
        if (backBtn) backBtn.style.display = 'none';
        document.getElementById('se-new-dispatch-btn')?.classList.remove('hidden');
    }

    return {
        goToStep,
        renderSenders,
        renderSearchResults, renderChips, renderTaxIdsResult,
        renderTaxpayerFilters, renderTaxpayerPreview,
        renderTemplateList, renderMergeFields, renderAttachment,
        setBodyHTML, getBodyHTML, updatePreview,
        renderReviewSummary, renderReviewList,
        showDispatch, updateProgress, updateStatusCounter,
        appendLogEntry, showDoneBanner, showScheduledBanner,
        I,
    };
})();

window.SendEmailView = SendEmailView;
