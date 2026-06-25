/* ============================================================
   send-email/js/controller.js  —  E-mailing Client
   Orchestrates the 4-step taxpayer send workflow:
     1 Setup → 2 Recipients → 3 Compose → 4 Review & Send
   ============================================================ */
'use strict';

const SendEmailController = (() => {

    const M = SendEmailModel;
    const V = SendEmailView;

    let _previewTimer = null;
    let _sample       = null;   // the taxpayer the compose preview renders against
    let _searchCache  = {};     // taxpayer_id → taxpayer, for "Add" from search results
    let _filtersLoaded = false;

    // ─── INIT ─────────────────────────────────────────────────────────
    async function init() {
        V.goToStep(1);
        const [senders, templates, fields] = await Promise.all([
            M.fetchSenders(), M.fetchTemplates(), M.fetchMergeFields(),
        ]);
        V.renderSenders(senders, null);
        V.renderTemplateList(templates, null, '');
        V.renderMergeFields(fields);
        _bindNav();
        _bindStep1();
        _bindStep2();
        _bindStep3();
        _bindStep4();
    }

    // Back buttons + step jumps share one delegated binding.
    function _bindNav() {
        document.querySelectorAll('[data-go-step]').forEach(btn => {
            btn.addEventListener('click', () => V.goToStep(parseInt(btn.dataset.goStep, 10)));
        });
    }

    // ── Step 1: setup ──────────────────────────────────────────────────
    function _bindStep1() {
        // Recipient type — only Taxpayers is live; Staff/Consultants are disabled.
        document.getElementById('se-rtype-tabs')?.addEventListener('click', e => {
            const tab = e.target.closest('.se-rtype-tab');
            if (!tab || tab.disabled || tab.classList.contains('se-rtype-tab--soon')) return;
            document.querySelectorAll('.se-rtype-tab').forEach(t => t.classList.remove('active'));
            tab.classList.add('active');
            M.set('recipientType', tab.dataset.rtype || 'taxpayer');
        });

        document.getElementById('se-sender-list')?.addEventListener('click', e => {
            const item = e.target.closest('.se-sender-item');
            if (!item) return;
            const id     = item.dataset.senderId;
            const sender = M.get('senders').find(s => String(s.id) === String(id));
            M.set('selectedSender', sender || null);
            document.querySelectorAll('.se-sender-item').forEach(el =>
                el.classList.toggle('active', el.dataset.senderId === id));
        });

        document.getElementById('se-step1-next')?.addEventListener('click', () => {
            if (!M.get('selectedSender')) { _toast('Please select a sender address.', 'warn'); return; }
            M.set('replyTo', document.getElementById('se-reply-to')?.value.trim() || '');
            V.goToStep(2);
        });
    }

    // ── Step 2: recipients ─────────────────────────────────────────────
    function _bindStep2() {
        // Input-method tabs: Search by Name / By Tax IDs / By Filters.
        document.getElementById('se-input-tabs')?.addEventListener('click', e => {
            const tab = e.target.closest('.se-input-tab');
            if (!tab) return;
            document.querySelectorAll('.se-input-tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.se-input-panel').forEach(p => { p.classList.add('hidden'); p.classList.remove('active'); });
            tab.classList.add('active');
            const panel = document.getElementById(`se-tab-${tab.dataset.inputTab}`);
            panel?.classList.remove('hidden');
            panel?.classList.add('active');
            if (tab.dataset.inputTab === 'filters') _ensureFilters();
        });

        // ── Search by name (optimised ILIKE on the taxpayers endpoint) ──
        let _searchTimer;
        document.getElementById('se-recipient-search')?.addEventListener('input', e => {
            clearTimeout(_searchTimer);
            const q = e.target.value.trim();
            const host = document.getElementById('se-search-results');
            if (!q) { if (host) host.innerHTML = ''; return; }
            _searchTimer = setTimeout(async () => {
                const { taxpayers } = await M.resolveTaxpayers({ q }, 20);
                taxpayers.forEach(t => { _searchCache[t.taxpayer_id || t.email] = t; });
                V.renderSearchResults(taxpayers, M.isStaged);
            }, 300);
        });

        document.getElementById('se-search-results')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-add-recipient]');
            if (!btn) return;
            const t = _searchCache[btn.dataset.addRecipient];
            if (t && M.addRecipient(t)) {
                btn.disabled = true;
                btn.innerHTML = `${V.I.check} Added`;
                V.renderChips(M.get('stagedRecipients'));
            }
        });

        // ── By tax IDs: paste / upload, then resolve + prune ──
        document.getElementById('se-taxids-file')?.addEventListener('change', e => {
            const file = e.target.files[0];
            if (file) _loadTaxIdsFile(file);
            e.target.value = '';
        });
        _wireDrop('se-taxids-zone', files => { if (files[0]) _loadTaxIdsFile(files[0]); });
        document.getElementById('se-taxids-clear-btn')?.addEventListener('click', () => {
            const ta = document.getElementById('se-taxids-input');
            if (ta) ta.value = '';
            document.getElementById('se-taxids-result')?.classList.add('hidden');
        });
        document.getElementById('se-taxids-resolve-btn')?.addEventListener('click', _resolveTaxIds);

        // ── By filters: preview count, then add the audience ──
        document.getElementById('se-tax-nationwide')?.addEventListener('change', e => {
            const on = e.target.checked;
            ['se-tax-offices', 'se-tax-states'].forEach(id => {
                const el = document.getElementById(id);
                if (el) { el.disabled = on; el.style.opacity = on ? '0.5' : ''; }
            });
        });
        document.getElementById('se-tax-preview-btn')?.addEventListener('click', _previewFilter);
        document.getElementById('se-tax-add-btn')?.addEventListener('click', _addFilter);

        // ── Staged chips ──
        document.getElementById('se-chips')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-remove-chip]');
            if (!btn) return;
            M.removeRecipient(btn.dataset.removeChip);
            V.renderChips(M.get('stagedRecipients'));
        });
        document.getElementById('se-clear-staged')?.addEventListener('click', () => {
            M.clearStaged();
            V.renderChips([]);
        });

        document.getElementById('se-step2-next')?.addEventListener('click', () => {
            if (!M.get('stagedRecipients').length) { _toast('Add at least one taxpayer.', 'warn'); return; }
            V.goToStep(3);
            _enterCompose();
        });
    }

    async function _ensureFilters() {
        if (_filtersLoaded) return;
        _filtersLoaded = true;
        const { offices, states } = await M.fetchTaxpayerFilters();
        V.renderTaxpayerFilters(offices, states);
    }

    function _readTaxpayerFilter() {
        const ids = id => {
            const el = document.getElementById(id);
            return el ? Array.from(el.selectedOptions).map(o => parseInt(o.value, 10)).filter(n => n > 0) : [];
        };
        const nationwide = !!document.getElementById('se-tax-nationwide')?.checked;
        return {
            officeIds:       nationwide ? [] : ids('se-tax-offices'),
            stateIds:        nationwide ? [] : ids('se-tax-states'),
            exceptOfficeIds: ids('se-except-offices'),
            exceptStateIds:  ids('se-except-states'),
            exceptTaxIds:    M.parseTaxIds(document.getElementById('se-except-taxids')?.value || ''),
        };
    }

    function _loadTaxIdsFile(file) {
        const reader = new FileReader();
        reader.onload = ev => {
            const ta = document.getElementById('se-taxids-input');
            if (ta) ta.value = String(ev.target.result || '');
            const ids = M.parseTaxIds(ta?.value || '');
            _toast(`${ids.length.toLocaleString()} tax ID${ids.length !== 1 ? 's' : ''} loaded. Click “Resolve & add”.`, 'ok');
        };
        reader.readAsText(file);
    }

    async function _resolveTaxIds() {
        const ta  = document.getElementById('se-taxids-input');
        const ids = M.parseTaxIds(ta?.value || '');
        if (!ids.length)            { _toast('Paste or upload at least one tax ID.', 'warn'); return; }
        if (ids.length > M.MAX_TAXIDS) { _toast(`Too many tax IDs — max ${M.MAX_TAXIDS}. You have ${ids.length.toLocaleString()}.`, 'warn'); return; }

        const btn = document.getElementById('se-taxids-resolve-btn');
        if (btn) btn.disabled = true;
        const res = await M.resolveByTaxIds(ids);
        if (btn) btn.disabled = false;

        V.renderTaxIdsResult(res);
        if (!res.success) { _toast(res.message || 'Resolve failed.', 'error'); return; }

        const { added, skipped } = M.addRecipients(res.taxpayers);
        V.renderChips(M.get('stagedRecipients'));
        let msg = `${added.toLocaleString()} taxpayer${added !== 1 ? 's' : ''} added`;
        if (res.exempted.length) msg += ` · ${res.exempted.length.toLocaleString()} exempted`;
        if (skipped)             msg += ` · ${skipped.toLocaleString()} skipped`;
        _toast(msg, (res.exempted.length || skipped) ? 'warn' : 'ok');
    }

    async function _previewFilter() {
        const btn = document.getElementById('se-tax-preview-btn');
        if (btn) btn.disabled = true;
        const { taxpayers, total } = await M.resolveTaxpayers(_readTaxpayerFilter(), 50);
        if (btn) btn.disabled = false;
        V.renderTaxpayerPreview(taxpayers, total);
        const addBtn = document.getElementById('se-tax-add-btn');
        if (addBtn) addBtn.disabled = total === 0;
    }

    async function _addFilter() {
        const addBtn = document.getElementById('se-tax-add-btn');
        if (addBtn) addBtn.disabled = true;
        // Pull the whole audience (capped server-side at 5000 per request).
        const { taxpayers, total } = await M.resolveTaxpayers(_readTaxpayerFilter(), 5000);
        const { added, noEmail }   = M.addRecipients(taxpayers);
        V.renderChips(M.get('stagedRecipients'));
        if (addBtn) addBtn.disabled = false;

        let msg = `${added.toLocaleString()} taxpayer${added !== 1 ? 's' : ''} added.`;
        if (noEmail) msg += ` ${noEmail.toLocaleString()} skipped (no email).`;
        if (total > taxpayers.length) {
            msg += ` Added the first ${taxpayers.length.toLocaleString()} of ${total.toLocaleString()} — narrow the filter to reach the rest.`;
        }
        _toast(msg, (noEmail || total > taxpayers.length) ? 'warn' : 'ok');
    }

    // ── Step 3: compose ────────────────────────────────────────────────
    function _bindStep3() {
        document.getElementById('se-compose-from-tpl')?.addEventListener('click', () => _setComposeSource('template'));
        document.getElementById('se-compose-new')?.addEventListener('click',      () => _setComposeSource('new'));

        document.getElementById('se-tpl-search')?.addEventListener('input', e => {
            V.renderTemplateList(M.get('templates'), M.get('selectedTemplateId'), e.target.value);
        });

        document.getElementById('se-tpl-list')?.addEventListener('click', e => {
            const item = e.target.closest('.se-tpl-item');
            if (!item) return;
            const id  = item.dataset.tplId;
            const tpl = M.get('templates').find(t => String(t.id || t.ID) === String(id));
            if (!tpl) return;
            M.set('selectedTemplateId', id);
            M.set('subject', tpl.subject || '');
            M.set('bodyHtml', tpl.body || '');
            const subEl = document.getElementById('se-subject');
            if (subEl) subEl.value = tpl.subject || '';
            V.setBodyHTML(tpl.body || '');
            V.renderTemplateList(M.get('templates'), id, document.getElementById('se-tpl-search')?.value || '');
            _schedulePreview();
        });

        document.getElementById('se-subject')?.addEventListener('input', e => {
            M.set('subject', e.target.value);
            _schedulePreview();
        });

        document.getElementById('se-body-editor')?.addEventListener('input', () => {
            M.set('bodyHtml', V.getBodyHTML());
            _schedulePreview();
        });
        document.getElementById('se-body-source')?.addEventListener('input', () => {
            M.set('bodyHtml', V.getBodyHTML());
            _schedulePreview();
        });

        document.getElementById('se-toggle-source-btn')?.addEventListener('click', () => {
            const editor = document.getElementById('se-body-editor');
            const source = document.getElementById('se-body-source');
            const btn    = document.getElementById('se-toggle-source-btn');
            if (!editor || !source) return;
            if (source.style.display === 'none' || !source.style.display) {
                source.value = editor.innerHTML;
                editor.style.display = 'none';
                source.style.display = '';
                btn?.classList.add('active');
            } else {
                editor.innerHTML = source.value;
                source.style.display = 'none';
                editor.style.display = '';
                btn?.classList.remove('active');
            }
        });

        // Insert the NRS logo (absolute URL so it renders in mail clients).
        document.getElementById('se-insert-logo-btn')?.addEventListener('click', () => {
            _insertIntoBody(`<img src="${M.NRS_LOGO_URL}" alt="NRS" style="max-width:160px;height:auto;">`);
        });

        // Click-to-insert taxpayer variables (into subject if focused, else body).
        document.getElementById('se-fields-ref-strip')?.addEventListener('click', e => {
            const pill = e.target.closest('.se-field-pill');
            if (pill) _insertToken(pill.dataset.fieldKey);
        });

        // Single shared attachment (≤5 MB).
        document.getElementById('se-attach-input')?.addEventListener('change', e => {
            const file = e.target.files[0];
            if (file) _addAttachment(file);
            e.target.value = '';
        });
        _wireDrop('se-attach-zone', files => { if (files[0]) _addAttachment(files[0]); });
        document.getElementById('se-attach-list')?.addEventListener('click', e => {
            if (!e.target.closest('[data-remove-attach]')) return;
            M.removeAttachment();
            V.renderAttachment(null, M.MAX_ATTACH_BYTES);
        });

        // Preview: re-roll the sample taxpayer.
        document.getElementById('se-preview-try-another')?.addEventListener('click', () => {
            _sample = M.randomRecipient();
            _updatePreview();
        });

        document.getElementById('se-step3-next')?.addEventListener('click', () => {
            const subject = (document.getElementById('se-subject')?.value || '').trim();
            const body    = V.getBodyHTML().trim();
            if (!subject) { _toast('Please enter an email subject.', 'warn'); return; }
            if (!body)    { _toast('Please write the email body.', 'warn'); return; }
            M.set('subject', subject);
            M.set('bodyHtml', body);
            V.goToStep(4);
            V.renderReviewSummary(M);
            V.renderReviewList(M.get('stagedRecipients'), M);
            _setScheduleMin();
        });
    }

    function _setComposeSource(src) {
        M.set('composeSource', src);
        document.getElementById('se-compose-from-tpl')?.classList.toggle('active', src === 'template');
        document.getElementById('se-compose-new')?.classList.toggle('active', src === 'new');
        document.getElementById('se-template-picker')?.classList.toggle('hidden', src !== 'template');
        if (src === 'new') {
            M.set('subject', '');
            M.set('bodyHtml', '');
            M.set('selectedTemplateId', null);
            const subEl = document.getElementById('se-subject');
            if (subEl) subEl.value = '';
            V.setBodyHTML('');
            V.renderTemplateList(M.get('templates'), null, '');
            _schedulePreview();
        }
    }

    function _enterCompose() {
        _sample = M.randomRecipient();
        _updatePreview();
    }

    function _addAttachment(file) {
        const res = M.setAttachment(file);
        if (!res.ok) { _toast(res.reason, 'warn'); return; }
        V.renderAttachment(M.get('attachment'), M.MAX_ATTACH_BYTES);
    }

    // Insert raw HTML at the cursor in the body (or append in HTML-source mode).
    // The source textarea is shown by setting display:'' and hidden with display:'none',
    // so an empty display string means HTML-source mode is active.
    function _insertIntoBody(html) {
        const editor = document.getElementById('se-body-editor');
        const source = document.getElementById('se-body-source');
        if (source && source.style.display === '') {
            source.value += html;
        } else if (editor) {
            editor.focus();
            document.execCommand('insertHTML', false, html);
        }
        M.set('bodyHtml', V.getBodyHTML());
        _schedulePreview();
    }

    // Insert a @variable token — into the subject input when it has focus, else body.
    function _insertToken(key) {
        if (!key) return;
        const subject = document.getElementById('se-subject');
        if (document.activeElement === subject && subject) {
            const s = subject.selectionStart ?? subject.value.length;
            const e = subject.selectionEnd   ?? subject.value.length;
            subject.value = subject.value.slice(0, s) + key + subject.value.slice(e);
            subject.selectionStart = subject.selectionEnd = s + key.length;
            M.set('subject', subject.value);
            _schedulePreview();
            return;
        }
        const source = document.getElementById('se-body-source');
        if (source && source.style.display === '') {
            const s = source.selectionStart ?? source.value.length;
            const e = source.selectionEnd   ?? source.value.length;
            source.value = source.value.slice(0, s) + key + source.value.slice(e);
            source.selectionStart = source.selectionEnd = s + key.length;
            M.set('bodyHtml', V.getBodyHTML());
            _schedulePreview();
            return;
        }
        const editor = document.getElementById('se-body-editor');
        if (editor) {
            editor.focus();
            document.execCommand('insertText', false, key);
            M.set('bodyHtml', V.getBodyHTML());
            _schedulePreview();
        }
    }

    function _schedulePreview() {
        clearTimeout(_previewTimer);
        _previewTimer = setTimeout(_updatePreview, 300);
    }

    function _updatePreview() {
        const rawSub  = document.getElementById('se-subject')?.value || M.get('subject') || '';
        const rawBody = V.getBodyHTML() || M.get('bodyHtml') || '';
        V.updatePreview(M.applyVars(rawSub, _sample), M.applyVars(rawBody, _sample), _sample);
    }

    // ── Step 4: review & send ──────────────────────────────────────────
    function _bindStep4() {
        document.getElementById('se-review-search')?.addEventListener('input', e => {
            const q   = e.target.value.toLowerCase().trim();
            const all = M.get('stagedRecipients');
            const filtered = q ? all.filter(r =>
                (r.name || '').toLowerCase().includes(q) ||
                (r.email || '').toLowerCase().includes(q) ||
                (r.tin || '').toLowerCase().includes(q) ||
                (r.taxpayer_id || '').toLowerCase().includes(q)
            ) : all;
            V.renderReviewList(filtered, M);
        });

        document.getElementById('se-review-list')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-remove-review]');
            if (!btn) return;
            M.removeRecipient(btn.dataset.removeReview);
            V.renderReviewList(M.get('stagedRecipients'), M);
            V.renderReviewSummary(M);
        });

        // Schedule now / later.
        const toggleWhen = () => {
            const later = document.getElementById('se-schedule-later')?.checked;
            document.getElementById('se-schedule-when')?.classList.toggle('hidden', !later);
            if (later) _setScheduleMin();
        };
        document.getElementById('se-schedule-now')?.addEventListener('change', toggleWhen);
        document.getElementById('se-schedule-later')?.addEventListener('change', toggleWhen);

        document.getElementById('se-send-btn')?.addEventListener('click', _handleSend);
    }

    function _setScheduleMin() {
        const dt = document.getElementById('se-schedule-datetime');
        if (!dt) return;
        const now = new Date(Date.now() + 5 * 60000); // earliest = now + 5 min
        const pad = n => String(n).padStart(2, '0');
        dt.min = `${now.getFullYear()}-${pad(now.getMonth()+1)}-${pad(now.getDate())}T${pad(now.getHours())}:${pad(now.getMinutes())}`;
    }

    // Resolve the schedule choice into an ISO (RFC3339) string, or null for "send now".
    function _computeScheduledAt() {
        if (!document.getElementById('se-schedule-later')?.checked) return { ok: true, iso: null };
        const val = document.getElementById('se-schedule-datetime')?.value;
        if (!val) return { ok: false, reason: 'Pick a date and time to schedule.' };
        const when = new Date(val);
        if (isNaN(when.getTime()))            return { ok: false, reason: 'Invalid schedule time.' };
        if (when.getTime() <= Date.now())     return { ok: false, reason: 'Schedule time must be in the future.' };
        return { ok: true, iso: when.toISOString() };
    }

    // ── Attachment upload (single shared file) ─────────────────────────
    async function _uploadAttachment(jobId) {
        const att = M.get('attachment');
        if (!att || !att.file) return [];
        const fd = new FormData();
        fd.append('files[]', att.file);
        if (jobId) fd.append('job_id', jobId);
        try {
            const res  = await AuthManager.authUpload('/api/v1/send-email/upload-attachments', fd);
            const json = await res.json();
            if (!json.success) { _toast('Attachment upload failed: ' + (json.message || 'unknown error'), 'error'); return []; }
            return (json.attachments || []).map(a => a.id);
        } catch (err) {
            console.error('[SendEmail] attachment upload error:', err);
            _toast('Failed to upload attachment. ' + err.message, 'error');
            return [];
        }
    }

    // ── Dispatch ──────────────────────────────────────────────────────
    async function _handleSend() {
        const recipients = M.get('stagedRecipients');
        if (!recipients.length) { _toast('No recipients to send to.', 'warn'); return; }

        const subject = (M.get('subject') || '').trim();
        const body    = (M.get('bodyHtml') || '').trim();
        if (!subject || !body) { _toast('Subject and body are required.', 'warn'); return; }

        const sender = M.get('selectedSender');
        if (!sender) { _toast('Select a sender address on Step 1.', 'warn'); return; }

        const sched = _computeScheduledAt();
        if (!sched.ok) { _toast(sched.reason, 'warn'); return; }
        M.set('scheduledAt', sched.iso);

        const jobId = `job_${Date.now().toString(36)}_${Math.random().toString(36).slice(2,7)}`;
        M.set('jobId', jobId);
        M.set('jobTotal', recipients.length);

        V.showDispatch();
        M.set('currentStep', 4);

        const attachmentIds = await _uploadAttachment(jobId);

        const res = await M.dispatch({
            sender_id:      sender.id,
            sender_address: sender.address,
            reply_to:       M.get('replyTo') || sender.address || '',
            subject,
            body,
            mode:           recipients.length > 1 ? 'bulk' : 'single',
            job_id:         jobId,
            total:          recipients.length,
            recipient_type: M.get('recipientType'),
            recipients,
            scheduled_at:   sched.iso,    // null → send now
            attachment_ids: attachmentIds,
        });

        if (!res.success) {
            _toast('Dispatch failed: ' + (res.message || 'please try again'), 'error');
            document.getElementById('se-dispatch')?.classList.add('hidden');
            document.getElementById('se-send-action')?.classList.remove('hidden');
            document.getElementById('se-step4-footer')?.classList.remove('hidden');
            return;
        }

        if (res.scheduled) {
            V.showScheduledBanner(recipients.length, res.scheduled_at || sched.iso);
            return;
        }

        const sseUrl = res.sse_url || `/api/v1/send-email/stream/${jobId}?total=${recipients.length}`;
        _streamSSE(sseUrl);
    }

    function _streamSSE(url) {
        const sep = url.includes('?') ? '&' : '?';
        const es  = new EventSource(url + sep + 'token=' + encodeURIComponent(AuthManager.getAccessToken()));
        const stats = M.get('sseStats');
        let _doneReceived = false;

        es.onmessage = e => {
            let data;
            try { data = JSON.parse(e.data); } catch { return; }

            if (data.type === 'start') {
                M.set('jobTotal', data.total);
            } else if (data.type === 'progress') {
                const status = data.status;
                if (stats[status] !== undefined) {
                    stats[status]++;
                    V.updateStatusCounter(status, stats[status]);
                }
                V.updateProgress(data.index, data.total);
                V.appendLogEntry(data);
            } else if (data.type === 'done') {
                _doneReceived = true;
                es.close();
                V.updateProgress(data.total, data.total);
                V.showDoneBanner(stats);
            }
        };

        es.onerror = () => {
            es.close();
            if (!_doneReceived) _toast('Connection lost. Check server logs.', 'error');
        };
    }

    // ── Utilities ──────────────────────────────────────────────────────
    function _wireDrop(zoneId, onFiles) {
        const zone = document.getElementById(zoneId);
        if (!zone) return;
        zone.addEventListener('dragover', e => { e.preventDefault(); zone.classList.add('drag'); });
        zone.addEventListener('dragleave', () => zone.classList.remove('drag'));
        zone.addEventListener('drop', e => {
            e.preventDefault();
            zone.classList.remove('drag');
            if (e.dataTransfer?.files?.length) onFiles(e.dataTransfer.files);
        });
    }

    function _toast(msg, type = 'info') {
        if (typeof ToastManager !== 'undefined') {
            ToastManager[type === 'ok' ? 'success' : type === 'warn' ? 'warning' : type === 'error' ? 'error' : 'info']?.(msg);
        } else {
            console.warn('[SE toast]', msg);
        }
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', SendEmailController.init);
window.SendEmailController = SendEmailController;
