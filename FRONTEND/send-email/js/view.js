/* ============================================================
   send-email/js/view.js  —  MailService
   Pure rendering. No business logic.
   ============================================================ */
'use strict';

const SendEmailView = (() => {

    // ── Icons ─────────────────────────────────────────────────────────
    const I = {
        send:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/></svg>`,
        check:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"/></svg>`,
        trash:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/></svg>`,
        edit:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>`,
        attach: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>`,
        search: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>`,
        user:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>`,
        users:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>`,
        arrow:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>`,
        back:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>`,
        warn:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/><line x1="12" y1="9" x2="12" y2="13"/><line x1="12" y1="17" x2="12.01" y2="17"/></svg>`,
        ok:     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/><polyline points="22 4 12 14.01 9 11.01"/></svg>`,
        x:      `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>`,
        file:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><polyline points="13 2 13 9 20 9"/></svg>`,
        up:     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>`,
        close:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>`,
        spin:   `<svg class="se-spinner" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="10" stroke-opacity=".2"/><path d="M12 2a10 10 0 0 1 10 10" stroke-linecap="round"/></svg>`,
    };

    const _esc = s => String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');

    // ── Step navigation ────────────────────────────────────────────────
    function goToStep(n) {
        document.querySelectorAll('.se-panel').forEach(p => p.classList.add('hidden'));
        document.getElementById(`se-panel-${n}`)?.classList.remove('hidden');

        document.querySelectorAll('.se-step').forEach(s => {
            const sn = parseInt(s.dataset.step);
            s.classList.toggle('active', sn === n);
            s.classList.toggle('done',   sn < n);
        });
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
        <label class="se-sender-item ${s.id === selectedId ? 'active' : ''}" data-sender-id="${s.id}">
            <input type="radio" name="se-sender" value="${s.id}" ${s.id === selectedId ? 'checked' : ''} style="display:none">
            <div class="se-sender-item__radio"></div>
            <div class="se-sender-item__name">${_esc(s.sender_name)}</div>
            <span class="se-sender-item__addr">${_esc(s.address)}</span>
        </label>`).join('');
    }

    // ── Step 2: recipients ────────────────────────────────────────────
    function renderSearchResults(results) {
        const el = document.getElementById('se-search-results');
        if (!el) return;
        if (!results.length) {
            el.innerHTML = `<div class="se-empty-note">No results found.</div>`;
            return;
        }
        el.innerHTML = results.map(r => `
        <div class="se-result-row" data-email="${_esc(r.email)}">
            <div class="se-result-row__info">
                <div class="se-result-row__name">${_esc(r['1stparam'] || r.email)}</div>
                <div class="se-result-row__meta">${_esc(r.email)}${r['2ndparam'] ? ` · ${_esc(r['2ndparam'])}` : ''}</div>
            </div>
            <button class="se-btn se-btn--add" data-add-recipient="${_esc(r.email)}">
                Add ${I.arrow}
            </button>
        </div>`).join('');
    }

    function renderChips(recipients) {
        const el    = document.getElementById('se-chips');
        const count = document.getElementById('se-staged-count');
        const clear = document.getElementById('se-clear-staged');
        if (count) count.textContent = `${recipients.length} recipient${recipients.length !== 1 ? 's' : ''} staged`;
        if (clear) clear.style.display = recipients.length ? '' : 'none';
        if (!el) return;
        el.innerHTML = recipients.map(r => `
        <div class="se-chip" data-chip="${_esc(r.email)}">
            <span class="se-chip__name">${_esc(r['1stparam'] || r.email)}</span>
            <span class="se-chip__email">${_esc(r.email)}</span>
            <button class="se-chip__remove" data-remove-chip="${_esc(r.email)}" aria-label="Remove">${I.close}</button>
        </div>`).join('');
    }

    // ── Step 2: taxpayer audience filter ───────────────────────────────
    function renderTaxpayerFilters(offices, states) {
        const offEl = document.getElementById('se-tax-offices');
        if (offEl) {
            offEl.innerHTML = offices.length
                ? offices.map(o => `<option value="${_esc(String(o.office_id))}">${_esc(o.name)} (#${_esc(String(o.office_id))})</option>`).join('')
                : `<option value="" disabled>No offices cached yet — run the IDM sync</option>`;
        }
        const stEl = document.getElementById('se-tax-state');
        if (stEl) {
            stEl.innerHTML = `<option value="">Any state</option>` +
                states.map(s => `<option value="${_esc(String(s.state_id))}">${_esc(s.name)}</option>`).join('');
        }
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
            ? `<div class="se-tax-more">+ ${(total - taxpayers.length).toLocaleString()} more…</div>` : '';
        el.innerHTML = `
            <div class="se-tax-preview__head">${total.toLocaleString()} taxpayer${total !== 1 ? 's' : ''} match this filter</div>
            <div class="se-tax-preview__list">${sample}${more}</div>`;
    }

    // ── Step 3: validation ────────────────────────────────────────────
    function showValidating() {
        document.getElementById('se-val-progress')?.classList.remove('hidden');
        document.getElementById('se-val-results')?.classList.add('hidden');
        document.getElementById('se-step3-next')?.style.setProperty('display','none');
    }

    function renderValidationResults(valid, invalid) {
        document.getElementById('se-val-progress')?.classList.add('hidden');
        document.getElementById('se-val-results')?.classList.remove('hidden');

        const vCount = document.getElementById('se-val-valid-count');
        const iCount = document.getElementById('se-val-invalid-count');
        if (vCount) vCount.textContent = valid.length;
        if (iCount) iCount.textContent = invalid.length;

        const vList = document.getElementById('se-val-valid-list');
        if (vList) {
            vList.innerHTML = valid.map(v => `
            <div class="se-val-item">
                <span class="se-val-item__dot se-val-item__dot--ok"></span>
                <span class="se-val-item__email">${_esc(v.email)}</span>
            </div>`).join('') || '<div class="se-empty-note">None valid.</div>';
        }

        const iList = document.getElementById('se-val-invalid-list');
        if (iList) {
            if (!invalid.length) {
                iList.innerHTML = '<div class="se-empty-note">None — all valid!</div>';
            } else {
                iList.innerHTML = invalid.map(v => `
                <div class="se-val-item se-val-item--invalid">
                    <span class="se-val-item__dot se-val-item__dot--bad"></span>
                    <div class="se-val-item__body">
                        <span class="se-val-item__email">${_esc(v.email)}</span>
                        <span class="se-val-item__reason">${_esc(v.reason || 'invalid')}</span>
                    </div>
                    <span class="se-val-item__code">${v.code || ''}</span>
                    <button class="se-val-item__action" data-delete-invalid="${_esc(v.email)}">Delete</button>
                </div>`).join('');
            }
        }

        // Show next button
        document.getElementById('se-step3-next')?.style.setProperty('display','');
    }

    // ── Step 4: compose ────────────────────────────────────────────────
    function renderTemplateList(templates, selectedId, query) {
        const el = document.getElementById('se-tpl-list');
        if (!el) return;
        const q = (query || '').toLowerCase();
        const filtered = templates.filter(t =>
            !q || t.name.toLowerCase().includes(q) || (t.subject || '').toLowerCase().includes(q)
        );
        if (!filtered.length) {
            el.innerHTML = `<div class="se-empty-note">No templates match.</div>`;
            return;
        }
        el.innerHTML = filtered.map(t => `
        <div class="se-tpl-item ${t.id === selectedId || t.ID === selectedId ? 'active' : ''}"
             data-tpl-id="${t.id || t.ID}">
            <div class="se-tpl-item__head">
                <span class="se-tpl-item__name">${_esc(t.name)}</span>
                <span class="se-tpl-item__scope se-tpl-item__scope--${t.scope}">${t.scope}</span>
            </div>
            <div class="se-tpl-item__subject">${_esc(t.subject || '—')}</div>
        </div>`).join('');
    }

    function renderMergeFields(fields) {
        const el = document.getElementById('se-fields-pills');
        if (!el) return;
        const params  = fields.filter(f => f.category === 'params');
        const dates   = fields.filter(f => f.category === 'date');
        const months  = fields.filter(f => f.category === 'month');
        const years   = fields.filter(f => f.category === 'year');

        el.innerHTML = `
        <div class="se-fields-group">
            <span class="se-fields-group__label">Params</span>
            ${params.map(f => `<button class="se-field-pill" data-field-key="${f.key}" title="${f.label}">${f.key}</button>`).join('')}
        </div>
        <div class="se-fields-group se-fields-group--date">
            <span class="se-fields-group__label">Day tokens</span>
            ${dates.map(f => `<button class="se-field-pill se-field-pill--date" data-field-key="${f.key}" title="${f.label}">${f.key}</button>`).join('')}
        </div>
        <div class="se-fields-group se-fields-group--month">
            <span class="se-fields-group__label">Month tokens</span>
            ${months.map(f => `<button class="se-field-pill se-field-pill--month" data-field-key="${f.key}" title="${f.label}: ${f.example}">${f.key}</button>`).join('')}
        </div>
        <div class="se-fields-group se-fields-group--year">
            <span class="se-fields-group__label">Year tokens</span>
            ${years.map(f => `<button class="se-field-pill se-field-pill--year" data-field-key="${f.key}" title="${f.label}: ${f.example}">${f.key}</button>`).join('')}
        </div>`;
    }

    function renderGlobalAttachments(attachments, maxBytes) {
        const el = document.getElementById('se-attach-list');
        if (!el) return;
        const used = attachments.reduce((s, a) => s + a.size, 0);
        const pct  = Math.min(100, (used / maxBytes) * 100);

        el.innerHTML = `
        <div class="se-attach-meter">
            <div class="se-attach-meter__bar">
                <div class="se-attach-meter__fill" style="width:${pct.toFixed(1)}%;background:${pct > 85 ? '#dc2626' : 'var(--ms-red)'}"></div>
            </div>
            <span class="se-attach-meter__label">${SendEmailModel.fmtBytes(used)} / ${SendEmailModel.fmtBytes(maxBytes)}</span>
        </div>
        ${attachments.map(a => `
        <div class="se-attach-item">
            ${I.file}
            <span class="se-attach-item__name">${_esc(a.name)}</span>
            <span class="se-attach-item__size">${SendEmailModel.fmtBytes(a.size)}</span>
            <button class="se-attach-item__remove" data-remove-global="${_esc(a.name)}">${I.close}</button>
        </div>`).join('')}`;
    }

    function setBodyHTML(html) {
        const ed = document.getElementById('se-body-editor');
        if (ed) ed.innerHTML = html;
        const src = document.getElementById('se-body-source');
        if (src && src.style.display !== 'none') src.value = html;
    }

    function getBodyHTML() {
        const src = document.getElementById('se-body-source');
        if (src && src.style.display !== 'none') return src.value;
        return document.getElementById('se-body-editor')?.innerHTML || '';
    }

    function updatePreview(subject, bodyHtml, recipient) {
        const subEl  = document.getElementById('se-preview-subject-line');
        const bodyEl = document.getElementById('se-preview-body');
        if (subEl)  subEl.textContent = subject || 'Subject line';
        if (bodyEl) {
            bodyEl.innerHTML = bodyHtml
                ? bodyHtml
                : `<div class="se-preview-placeholder">${I.spin}<p>Your preview will appear here</p></div>`;
        }
        // Update recipient label in nav
        if (recipient) {
            const lbl = document.getElementById('se-preview-recipient-label');
            if (lbl) lbl.textContent = recipient['1stparam'] || recipient.email || 'Recipient 1';
        }
    }

    function updateRecipientNav(idx, total) {
        const nav = document.getElementById('se-preview-nav');
        if (!nav) return;
        nav.style.display = total > 1 ? '' : 'none';
        const lbl = document.getElementById('se-preview-recipient-label');
        if (lbl) lbl.textContent = `${idx + 1} / ${total}`;
    }

    // ── Step 5: review & send ──────────────────────────────────────────
    function renderReviewSummary(model) {
        const el = document.getElementById('se-review-summary');
        if (!el) return;
        const sender = model.get('selectedSender');
        const final  = model.get('finalRecipients');
        const glAtt  = model.get('globalAttachments');

        el.innerHTML = `
        <div class="se-review-summary-grid">
            <div class="se-review-stat">
                <div class="se-review-stat__val">${final.length.toLocaleString()}</div>
                <div class="se-review-stat__label">Recipients</div>
            </div>
            <div class="se-review-stat">
                <div class="se-review-stat__val se-review-stat__val--sm">${_esc(sender?.address || '—')}</div>
                <div class="se-review-stat__label">Sender</div>
            </div>
            <div class="se-review-stat">
                <div class="se-review-stat__val">${glAtt.length}</div>
                <div class="se-review-stat__label">Global Attachment${glAtt.length !== 1 ? 's' : ''}</div>
            </div>
            <div class="se-review-stat">
                <div class="se-review-stat__val">${_esc(model.get('mode') === 'bulk' ? 'Bulk' : 'Single')}</div>
                <div class="se-review-stat__label">Mode</div>
            </div>
        </div>`;
    }

    function renderReviewList(recipients, model) {
        const el      = document.getElementById('se-review-list');
        const countEl = document.getElementById('se-review-count');
        const sendLbl = document.getElementById('se-send-count-label');
        if (!el) return;

        if (countEl) countEl.textContent = `${recipients.length.toLocaleString()} email${recipients.length !== 1 ? 's' : ''} ready to send`;
        if (sendLbl) sendLbl.textContent = recipients.length.toLocaleString();

        if (!recipients.length) {
            el.innerHTML = `<div class="se-empty-note">No recipients.</div>`;
            return;
        }

        const dateFmt = document.getElementById('se-date-format')?.value || '02 Jan 2006';

        el.innerHTML = recipients.map((r, i) => {
            const ov          = model.getRecipientOverride(r.email);
            const rawSubject  = ov?.subject  || model.get('subject') || '';
            const resolvedSub = model.applyTokens(rawSubject, r, dateFmt);
            const displayName = r['1stparam'] && r['1stparam'] !== '[1stparam]' ? r['1stparam'] : r.email;
            const globalAtt   = model.get('globalAttachments');
            const recipAtt    = model.get('perRecipientAttachments')[r.email] || [];
            const totalBytes  = model.recipientTotalBytes(r.email);
            const maxBytes    = model.MAX_COMBINED_BYTES;
            const pct         = Math.min(100, (totalBytes / maxBytes) * 100);
            const atCapacity  = totalBytes >= maxBytes;

            return `
            <div class="se-review-card" data-review-email="${_esc(r.email)}">

                <div class="se-review-card__idx">${i + 1}</div>

                <div class="se-review-card__main">
                    <div class="se-review-card__name">${_esc(displayName)}</div>
                    <div class="se-review-card__email">${_esc(r.email)}</div>
                    <div class="se-review-card__subject" title="${_esc(resolvedSub)}">${_esc(resolvedSub) || '—'}</div>

                    <div class="se-review-card__footer">
                        ${ov ? `<span class="se-review-card__badge">Edited</span>` : ''}

                        ${globalAtt.map(a => `
                        <span class="se-attach-chip se-attach-chip--global" title="Shared attachment: ${_esc(a.name)}">
                            ${I.file}<span class="se-attach-chip__name">${_esc(a.name)}</span>
                            <span class="se-attach-chip__size">${model.fmtBytes(a.size)}</span>
                        </span>`).join('')}

                        ${recipAtt.map(a => `
                        <span class="se-attach-chip" title="${_esc(a.name)}">
                            ${I.file}<span class="se-attach-chip__name">${_esc(a.name)}</span>
                            <span class="se-attach-chip__size">${model.fmtBytes(a.size)}</span>
                            <button class="se-attach-chip__del" data-remove-recip-att="${_esc(r.email)}" data-att-name="${_esc(a.name)}" title="Remove">${I.close}</button>
                        </span>`).join('')}

                        <label class="se-attach-add${atCapacity ? ' se-attach-add--disabled' : ''}"
                               title="${atCapacity ? `Limit reached (${model.fmtBytes(maxBytes)} max)` : 'Add file'}">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>
                            Attach
                            <input type="file" class="se-recip-file-input" data-recipient-email="${_esc(r.email)}"
                                   style="display:none" multiple ${atCapacity ? 'disabled' : ''}>
                        </label>

                        ${totalBytes > 0 ? `<span class="se-attach-usage" title="${model.fmtBytes(totalBytes)} / ${model.fmtBytes(maxBytes)}">
                            <span class="se-attach-usage__bar"><span class="se-attach-usage__fill" style="width:${pct.toFixed(0)}%;background:${pct > 85 ? '#dc2626' : '#10b981'}"></span></span>
                            <span class="se-attach-usage__label">${model.fmtBytes(totalBytes)}</span>
                        </span>` : ''}
                    </div>
                </div>

                <div class="se-review-card__actions">
                    <button class="se-review-action-btn" data-edit-email="${_esc(r.email)}" title="Edit">
                        ${I.edit}<span>Edit</span>
                    </button>
                    <button class="se-review-action-btn se-review-action-btn--danger" data-remove-review="${_esc(r.email)}" title="Remove">
                        ${I.trash}
                    </button>
                </div>

            </div>`;
        }).join('');
    }

    // ── Step 5: progress ───────────────────────────────────────────────
    function showDispatch() {
        document.getElementById('se-send-action')?.classList.add('hidden');
        document.getElementById('se-dispatch')?.classList.remove('hidden');
        document.getElementById('se-step5-footer')?.classList.add('hidden');
    }

    function updateProgress(idx, total) {
        const bar  = document.getElementById('se-progress-bar');
        const sent = document.getElementById('se-progress-sent');
        const pct  = document.getElementById('se-progress-pct');
        const rem  = document.getElementById('se-progress-remaining');
        const p    = total ? Math.round((idx / total) * 100) : 0;
        if (bar)  bar.style.width = `${p}%`;
        if (sent) sent.textContent = `${idx.toLocaleString()} sent`;
        if (pct)  pct.textContent  = `${p}%`;
        if (rem)  rem.textContent  = `${(total - idx).toLocaleString()} remaining`;
    }

    function updateStatusCounter(status, val) {
        const map = { sent:'sc-sent', deferred:'sc-deferred', bounced_hard:'sc-bounced-hard', bounced_soft:'sc-bounced-soft', rejected:'sc-rejected' };
        const el  = document.getElementById(map[status]);
        if (el) el.textContent = val.toLocaleString();
    }

    function appendLogEntry(entry) {
        const log = document.getElementById('se-sse-log');
        if (!log) return;
        const cls = `se-log-entry se-log-entry--${entry.status}`;
        const row = document.createElement('div');
        row.className = cls;
        row.innerHTML = `
            <span class="se-log-idx">${entry.index}</span>
            <span class="se-log-code">${entry.smtp_code}</span>
            <span class="se-log-email">${_esc(entry.email)}</span>
            <span class="se-log-subject">${_esc(entry.subject || '')}</span>
            <span class="se-log-status">${entry.status}</span>`;
        // Keep at most 10000 rows, insert at top
        if (log.children.length >= 10000) log.removeChild(log.lastChild);
        log.insertBefore(row, log.firstChild);
    }

    function showDoneBanner(stats) {
        document.querySelector('.se-dispatch__warning')?.style.setProperty('display','none');
        const banner  = document.getElementById('se-done-banner');
        const summary = document.getElementById('se-done-summary');
        if (summary) {
            const bounced = (stats.bounced_hard || 0) + (stats.bounced_soft || 0);
            summary.textContent = ` ${(stats.sent||0).toLocaleString()} sent · ${(stats.deferred||0).toLocaleString()} deferred · ${bounced.toLocaleString()} bounced · ${(stats.rejected||0).toLocaleString()} rejected`;
        }
        banner?.classList.remove('hidden');
        // Hide "Back to Compose", reveal "New Dispatch"
        const backBtn = document.getElementById('se-back-to-compose-btn');
        if (backBtn) backBtn.style.display = 'none';
        document.getElementById('se-new-dispatch-btn')?.classList.remove('hidden');
    }

    // ── Edit modal ─────────────────────────────────────────────────────
    function openEditModal(email, subject, bodyHtml) {
        document.getElementById('se-edit-modal-title').textContent = `Edit — ${email}`;
        document.getElementById('se-edit-subject').value = subject || '';
        const body = document.getElementById('se-edit-body');
        if (body) body.innerHTML = bodyHtml || '';
        document.getElementById('se-edit-backdrop')?.classList.add('open');
        document.getElementById('se-edit-modal')?.classList.add('open');
        document.getElementById('se-edit-modal')?.setAttribute('aria-hidden','false');
        document.body.style.overflow = 'hidden';
    }

    function closeEditModal() {
        document.getElementById('se-edit-backdrop')?.classList.remove('open');
        document.getElementById('se-edit-modal')?.classList.remove('open');
        document.getElementById('se-edit-modal')?.setAttribute('aria-hidden','true');
        document.body.style.overflow = '';
    }

    function getEditModalValues() {
        return {
            subject: document.getElementById('se-edit-subject')?.value || '',
            bodyHtml: document.getElementById('se-edit-body')?.innerHTML || '',
        };
    }

    return {
        goToStep,
        renderSenders, renderSearchResults, renderChips,
        renderTaxpayerFilters, renderTaxpayerPreview,
        showValidating, renderValidationResults,
        renderTemplateList, renderMergeFields,
        renderGlobalAttachments, setBodyHTML, getBodyHTML,
        updatePreview, updateRecipientNav,
        renderReviewSummary, renderReviewList,
        showDispatch, updateProgress, updateStatusCounter,
        appendLogEntry, showDoneBanner,
        openEditModal, closeEditModal, getEditModalValues,
        I,
    };
})();

window.SendEmailView = SendEmailView;