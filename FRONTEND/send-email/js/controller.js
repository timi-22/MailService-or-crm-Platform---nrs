/* ============================================================
   send-email/js/controller.js  —  MailService
   Orchestrates the 5-step send-email workflow.
   ============================================================ */
'use strict';

const SendEmailController = (() => {

    const M = SendEmailModel;
    const V = SendEmailView;

    let _previewIdx    = 0;   // which recipient is previewed in step 4
    let _previewTimer  = null;
    let _editingEmail  = null; // which recipient is being edited in step 5

    // ─────────────────────────────────────────────────────────────────
    // INIT
    // ─────────────────────────────────────────────────────────────────
    async function init() {
        V.goToStep(1);

        // Populate date format select with today's real dates
        _populateDateFormats();

        // Parallel data load
        const [senders, templates, fields] = await Promise.all([
            M.fetchSenders(), M.fetchTemplates(), M.fetchMergeFields(),
        ]);

        V.renderSenders(senders, null);
        V.renderTemplateList(templates, null, '');
        V.renderMergeFields(fields);

        _bindAll();
    }

    function _populateDateFormats() {
        const sel = document.getElementById('se-date-format');
        if (!sel) return;
        const d = new Date();
        const moA = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'];
        const moF = ['January','February','March','April','May','June','July','August','September','October','November','December'];
        const dd = String(d.getDate()).padStart(2,'0');
        const mm = String(d.getMonth()+1).padStart(2,'0');
        const yyyy = String(d.getFullYear());
        const mon  = d.getMonth();
        function fmt(layout) {
            let r = '', i = 0;
            while (i < layout.length) {
                if      (layout.startsWith('January',i)) { r += moF[mon]; i+=7; }
                else if (layout.startsWith('Jan',i))     { r += moA[mon]; i+=3; }
                else if (layout.startsWith('2006',i))    { r += yyyy;     i+=4; }
                else if (layout.startsWith('01',i))      { r += mm;       i+=2; }
                else if (layout.startsWith('02',i))      { r += dd;       i+=2; }
                else                                     { r += layout[i]; i++; }
            }
            return r;
        }
        const formats = [
            ['02 Jan 2006','dd Mon yyyy'],['02 January 2006','dd Month yyyy'],
            ['02/01/2006','dd/mm/yyyy'],['01/02/2006','mm/dd/yyyy'],
            ['2006-01-02','yyyy-mm-dd'],['January 02, 2006','Month dd, yyyy'],
        ];
        sel.innerHTML = formats.map((f, i) =>
            `<option value="${f[0]}"${i===0?' selected':''}>${fmt(f[0])} (${f[1]})</option>`
        ).join('');
    }

    // ─────────────────────────────────────────────────────────────────
    // BINDINGS
    // ─────────────────────────────────────────────────────────────────
    function _bindAll() {
        _bindStep1();
        _bindStep2();
        _bindStep3();
        _bindStep4();
        _bindStep5();
        _bindEditModal();
    }

    // ── Step 1 ────────────────────────────────────────────────────────
    function _bindStep1() {
        // Mode cards
        document.getElementById('se-mode-single')?.addEventListener('click', () => _setMode('single'));
        document.getElementById('se-mode-bulk')?.addEventListener('click',   () => _setMode('bulk'));

        // Sender selection (event delegation on list)
        document.getElementById('se-sender-list')?.addEventListener('click', e => {
            const item = e.target.closest('.se-sender-item');
            if (!item) return;
            const id = item.dataset.senderId;
            const sender = M.get('senders').find(s => s.id === id);
            M.set('selectedSender', sender || null);
            document.querySelectorAll('.se-sender-item').forEach(el =>
                el.classList.toggle('active', el.dataset.senderId === id)
            );
        });

        // Next
        document.getElementById('se-step1-next')?.addEventListener('click', () => {
            if (!M.get('selectedSender')) { _toast('Please select a sender address.', 'warn'); return; }
            // Capture optional reply-to
            const replyTo = document.getElementById('se-reply-to')?.value.trim() || '';
            M.set('replyTo', replyTo);
            V.goToStep(2);
        });
    }

    function _setMode(mode) {
        M.set('mode', mode);
        document.getElementById('se-mode-single')?.classList.toggle('active', mode === 'single');
        document.getElementById('se-mode-bulk')?.classList.toggle('active',   mode === 'bulk');
    }

    // ── Step 2 ────────────────────────────────────────────────────────
    let _searchResultsCache = {}; // email → full recipient object

    function _bindStep2() {
        // Tab switching
        document.getElementById('se-input-tabs')?.addEventListener('click', e => {
            const tab = e.target.closest('.se-input-tab');
            if (!tab) return;
            document.querySelectorAll('.se-input-tab').forEach(t => t.classList.remove('active'));
            document.querySelectorAll('.se-input-panel').forEach(p => p.classList.add('hidden'));
            tab.classList.add('active');
            document.getElementById(`se-tab-${tab.dataset.inputTab}`)?.classList.remove('hidden');
        });

        // Search with debounce — stores full objects in cache
        let _searchTimer;
        document.getElementById('se-recipient-search')?.addEventListener('input', e => {
            clearTimeout(_searchTimer);
            const q = e.target.value.trim();
            if (!q) { document.getElementById('se-search-results').innerHTML = ''; return; }
            _searchTimer = setTimeout(async () => {
                const results = await M.searchRecipients(q);
                // Cache full objects so we can use all params when adding
                results.forEach(r => { _searchResultsCache[r.email] = r; });
                V.renderSearchResults(results);
            }, 300);
        });

        // Add from search results — use full cached object
        document.getElementById('se-search-results')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-add-recipient]');
            if (!btn) return;
            const email = btn.dataset.addRecipient;
            // Use full cached object (has all params), fall back to email-only
            const fullRecipient = _searchResultsCache[email] || { email };
            if (M.addRecipient(fullRecipient)) {
                btn.textContent = '✓ Added';
                btn.disabled = true;
                V.renderChips(M.get('stagedRecipients'));
            }
        });

        // Manual entry
        document.getElementById('se-add-manual-row')?.addEventListener('click', _addManualRow);
        document.getElementById('se-add-manual-col')?.addEventListener('click', _addManualCol);
        document.getElementById('se-collect-manual-btn')?.addEventListener('click', _collectManualRows);

        // CSV upload
        document.getElementById('se-file-input')?.addEventListener('change', e => {
            const file = e.target.files[0];
            if (!file) return;
            const reader = new FileReader();
            reader.onload = ev => {
                const rows = M.parseCSV(ev.target.result);
                rows.forEach(r => M.addRecipient(r));
                V.renderChips(M.get('stagedRecipients'));
                _toast(`${rows.length} recipients imported from CSV.`, 'ok');
                // Preview
                const prev = document.getElementById('se-upload-preview');
                if (prev) {
                    prev.classList.remove('hidden');
                    prev.innerHTML = `<div class="se-upload-preview__count">${rows.length} rows parsed</div>`;
                }
            };
            reader.readAsText(file);
        });

        // Upload zone drag-drop
        const zone = document.getElementById('se-upload-zone');
        zone?.addEventListener('dragover', e => { e.preventDefault(); zone.classList.add('drag'); });
        zone?.addEventListener('dragleave', () => zone.classList.remove('drag'));
        zone?.addEventListener('drop', e => {
            e.preventDefault(); zone.classList.remove('drag');
            const file = e.dataTransfer.files[0];
            if (file) document.getElementById('se-file-input').dispatchEvent(
                Object.assign(new Event('change'), { target: { files: [file] } })
            );
        });

        // Chips: remove
        document.getElementById('se-chips')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-remove-chip]');
            if (!btn) return;
            M.removeRecipient(btn.dataset.removeChip);
            V.renderChips(M.get('stagedRecipients'));
        });

        // Clear all
        document.getElementById('se-clear-staged')?.addEventListener('click', () => {
            M.clearStaged();
            V.renderChips([]);
        });

        // Back / Next
        document.querySelector('[data-go-step="1"]')?.addEventListener('click', () => V.goToStep(1));
        document.getElementById('se-step2-next')?.addEventListener('click', async () => {
            const staged = M.get('stagedRecipients');
            if (!staged.length) { _toast('Add at least one recipient.', 'warn'); return; }
            V.goToStep(3);
            V.showValidating();
            const emails = staged.map(r => r.email);
            const result = await M.validateRecipients(emails);
            if (result.success) {
                V.renderValidationResults(result.valid || [], result.invalid || []);
            } else {
                _toast('Validation failed. Please try again.', 'error');
            }
        });
    }

    function _addManualRow() {
        const rows    = document.getElementById('se-manual-rows');
        const header  = document.getElementById('se-manual-header');
        if (!rows || !header) return;
        const colCount = header.querySelectorAll('.se-manual-col:not(.se-manual-col--action)').length;
        const row = document.createElement('div');
        row.className = 'se-manual-row';
        let inputs = `<input class="se-manual-input" data-field="email" placeholder="email@address.com" type="email">`;
        for (let i = 1; i < colCount; i++) {
            inputs += `<input class="se-manual-input" data-field="${PARAM_ORDINALS[i]}param" placeholder="@${PARAM_ORDINALS[i]}param">`;
        }
        inputs += `<button class="se-manual-remove" title="Remove row">${V.I.close}</button>`;
        row.innerHTML = inputs;
        row.querySelector('.se-manual-remove')?.addEventListener('click', () => row.remove());
        rows.appendChild(row);
    }

    function _addManualCol() {
        const header = document.getElementById('se-manual-header');
        const rows   = document.getElementById('se-manual-rows');
        if (!header) return;
        const currentCols = header.querySelectorAll('.se-manual-col:not(.se-manual-col--action)').length;
        if (currentCols >= 31) { _toast('Maximum 30 param columns reached.', 'warn'); return; }
        const ordinal = PARAM_ORDINALS[currentCols];
        if (!ordinal) return;

        // Add header col
        const actionCol = header.querySelector('.se-manual-col--action');
        const hCol = document.createElement('div');
        hCol.className = 'se-manual-col';
        hCol.textContent = `@${ordinal}param`;
        header.insertBefore(hCol, actionCol);

        // Add input to each row
        rows?.querySelectorAll('.se-manual-row').forEach(row => {
            const removeBtn = row.querySelector('.se-manual-remove');
            const inp = document.createElement('input');
            inp.className = 'se-manual-input';
            inp.dataset.field = `${ordinal}param`;
            inp.placeholder = `@${ordinal}param`;
            row.insertBefore(inp, removeBtn);
        });
    }

    function _collectManualRows() {
        const rows = document.getElementById('se-manual-rows')?.querySelectorAll('.se-manual-row') || [];
        let added = 0;
        rows.forEach(row => {
            const inputs = row.querySelectorAll('[data-field]');
            const r = {};
            inputs.forEach(inp => { r[inp.dataset.field] = inp.value.trim(); });
            if (r.email && M.addRecipient(r)) added++;
        });
        V.renderChips(M.get('stagedRecipients'));
        if (added) _toast(`${added} row${added !== 1 ? 's' : ''} added.`, 'ok');
    }

    // ── Step 3 ────────────────────────────────────────────────────────
    function _bindStep3() {
        document.querySelector('[data-go-step="2"]')?.addEventListener('click', () => V.goToStep(2));

        // Delete invalid from validation list
        document.getElementById('se-val-invalid-list')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-delete-invalid]');
            if (!btn) return;
            M.removeRecipient(btn.dataset.deleteInvalid);
            btn.closest('.se-val-item')?.remove();
            V.renderChips(M.get('stagedRecipients'));
            const newCount = document.querySelectorAll('.se-val-item--invalid').length;
            const el = document.getElementById('se-val-invalid-count');
            if (el) el.textContent = newCount;
        });

        // Override toggle
        document.getElementById('se-override-toggle')?.addEventListener('change', e => {
            M.set('overrideInvalid', e.target.checked);
            document.getElementById('se-override-warn')?.style.setProperty(
                'display', e.target.checked ? '' : 'none'
            );
        });

        // Continue to compose
        document.getElementById('se-step3-next')?.addEventListener('click', () => {
            M.buildFinalRecipients();
            _previewIdx = 0;
            V.goToStep(4);
            _schedulePreview();
            V.updateRecipientNav(_previewIdx, M.get('finalRecipients').length);
        });
    }

    // ── Step 4 ────────────────────────────────────────────────────────
    function _bindStep4() {
        document.querySelector('[data-go-step="3"]')?.addEventListener('click', () => V.goToStep(3));

        // Template source toggle
        document.getElementById('se-compose-from-tpl')?.addEventListener('click', () => _setComposeSource('template'));
        document.getElementById('se-compose-new')?.addEventListener('click',       () => _setComposeSource('new'));

        // Template search
        document.getElementById('se-tpl-search')?.addEventListener('input', e => {
            V.renderTemplateList(M.get('templates'), M.get('selectedTemplateId'), e.target.value);
        });

        // Template selection
        document.getElementById('se-tpl-list')?.addEventListener('click', e => {
            const item = e.target.closest('.se-tpl-item');
            if (!item) return;
            const id  = item.dataset.tplId;
            const tpl = M.get('templates').find(t => (t.id || t.ID) === id);
            if (!tpl) return;
            M.set('selectedTemplateId', id);
            M.set('subject', tpl.subject || '');
            document.getElementById('se-subject').value = tpl.subject || '';
            V.setBodyHTML(tpl.body || '');
            M.set('bodyHtml', tpl.body || '');
            V.renderTemplateList(M.get('templates'), id, '');
            _schedulePreview();
        });

        // Subject input
        document.getElementById('se-subject')?.addEventListener('input', e => {
            M.set('subject', e.target.value);
            _schedulePreview();
        });

        // Body editor
        document.getElementById('se-body-editor')?.addEventListener('input', () => {
            M.set('bodyHtml', V.getBodyHTML());
            _schedulePreview();
        });

        // HTML source toggle
        document.getElementById('se-toggle-source-btn')?.addEventListener('click', () => {
            const editor = document.getElementById('se-body-editor');
            const source = document.getElementById('se-body-source');
            const btn    = document.getElementById('se-toggle-source-btn');
            if (!editor || !source) return;
            if (source.style.display === 'none') {
                source.value = editor.innerHTML;
                editor.style.display = 'none';
                source.style.display = '';
                btn.classList.add('active');
            } else {
                editor.innerHTML = source.value;
                source.style.display = 'none';
                editor.style.display = '';
                btn.classList.remove('active');
            }
        });

        // Field pill insert
        document.getElementById('se-fields-ref-strip')?.addEventListener('click', e => {
            const pill = e.target.closest('.se-field-pill');
            if (!pill) return;
            const key     = pill.dataset.fieldKey;
            const subject = document.getElementById('se-subject');
            const editor  = document.getElementById('se-body-editor');
            if (document.activeElement === subject) {
                const s = subject.selectionStart, end = subject.selectionEnd;
                subject.value = subject.value.slice(0,s) + key + subject.value.slice(end);
                subject.selectionStart = subject.selectionEnd = s + key.length;
                M.set('subject', subject.value);
            } else {
                editor?.focus();
                document.execCommand('insertText', false, key);
                M.set('bodyHtml', V.getBodyHTML());
            }
            _schedulePreview();
        });

        // Date format change
        document.getElementById('se-date-format')?.addEventListener('change', e => {
            M.set('dateFormat', e.target.value);
            _schedulePreview();
        });

        // Global attachments
        document.getElementById('se-attach-input')?.addEventListener('change', e => {
            Array.from(e.target.files).forEach(file => {
                const result = M.addGlobalAttachment(file);
                if (!result.ok) { _toast(result.reason, 'warn'); return; }
            });
            V.renderGlobalAttachments(M.get('globalAttachments'), M.MAX_GLOBAL_BYTES);
            e.target.value = '';
        });

        document.getElementById('se-attach-list')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-remove-global]');
            if (!btn) return;
            M.removeGlobalAttachment(btn.dataset.removeGlobal);
            V.renderGlobalAttachments(M.get('globalAttachments'), M.MAX_GLOBAL_BYTES);
        });

        // Preview nav
        document.getElementById('se-prev-recipient')?.addEventListener('click', () => {
            const list = _previewList();
            if (!list.length) return;
            _previewIdx = (_previewIdx - 1 + list.length) % list.length;
            _updatePreview();
            V.updateRecipientNav(_previewIdx, list.length);
        });
        document.getElementById('se-next-recipient')?.addEventListener('click', () => {
            const list = _previewList();
            if (!list.length) return;
            _previewIdx = (_previewIdx + 1) % list.length;
            _updatePreview();
            V.updateRecipientNav(_previewIdx, list.length);
        });

        // Next: Review & Send
        document.getElementById('se-step4-next')?.addEventListener('click', () => {
            const subject = (document.getElementById('se-subject')?.value || '').trim();
            const body    = V.getBodyHTML().trim();
            if (!subject) { _toast('Please enter an email subject.', 'warn'); return; }
            if (!body)    { _toast('Please write the email body.', 'warn'); return; }
            M.set('subject', subject);
            M.set('bodyHtml', body);
            V.goToStep(5);
            V.renderReviewSummary(M);
            V.renderReviewList(M.get('finalRecipients'), M);
        });
    }

    function _setComposeSource(src) {
        M.set('composeSource', src);
        document.getElementById('se-compose-from-tpl')?.classList.toggle('active', src === 'template');
        document.getElementById('se-compose-new')?.classList.toggle('active', src === 'new');
        document.getElementById('se-template-picker')?.classList.toggle('hidden', src !== 'template');
        if (src === 'new') {
            V.setBodyHTML('');
            M.set('subject', '');
            document.getElementById('se-subject').value = '';
            M.set('selectedTemplateId', null);
        }
    }

    function _previewList() {
        const final  = M.get('finalRecipients');
        const staged = M.get('stagedRecipients');
        return final.length ? final : staged;
    }

    function _schedulePreview() {
        clearTimeout(_previewTimer);
        _previewTimer = setTimeout(_updatePreview, 350);
    }

    function _updatePreview() {
        const list      = _previewList();
        const recipient = list[_previewIdx] || list[0] || {};
        const dateFmt   = document.getElementById('se-date-format')?.value || '02 Jan 2006';
        const rawSub    = document.getElementById('se-subject')?.value || M.get('subject') || '';
        const rawBody   = V.getBodyHTML() || M.get('bodyHtml') || '';
        const subject   = M.applyTokens(rawSub,   recipient, dateFmt);
        const body      = M.applyTokens(rawBody,  recipient, dateFmt);
        V.updatePreview(subject, body, recipient);
        V.updateRecipientNav(_previewIdx, list.length);
    }

    // ── Step 5 ────────────────────────────────────────────────────────
    function _bindStep5() {
        document.querySelector('[data-go-step="4"]')?.addEventListener('click', () => V.goToStep(4));

        // New Dispatch — reset everything and go back to step 1
        document.getElementById('se-new-dispatch-btn')?.addEventListener('click', () => {
            // Reset all model state
            M.set('mode', 'single');
            M.set('selectedSender', null);
            M.set('replyTo', '');
            M.set('stagedRecipients', []);
            M.set('validatedEmails', []);
            M.set('invalidEmails', []);
            M.set('overrideInvalid', false);
            M.set('finalRecipients', []);
            M.set('selectedTemplateId', null);
            M.set('composeSource', 'template');
            M.set('subject', '');
            M.set('bodyHtml', '');
            M.set('globalAttachments', []);
            M.set('perRecipientAttachments', {});
            M.set('recipientOverrides', {});
            M.set('jobId', null);
            M.set('jobTotal', 0);
            M.set('sseStats', { sent:0, deferred:0, bounced_hard:0, bounced_soft:0, rejected:0 });

            // Reset UI state
            document.getElementById('se-reply-to') && (document.getElementById('se-reply-to').value = '');
            document.getElementById('se-subject') && (document.getElementById('se-subject').value = '');
            document.getElementById('se-recipient-search') && (document.getElementById('se-recipient-search').value = '');
            document.getElementById('se-search-results') && (document.getElementById('se-search-results').innerHTML = '');
            document.getElementById('se-sse-log') && (document.getElementById('se-sse-log').innerHTML = '');
            document.getElementById('se-done-banner')?.classList.add('hidden');
            document.getElementById('se-dispatch')?.classList.add('hidden');
            document.getElementById('se-send-action')?.classList.remove('hidden');
            document.getElementById('se-step5-footer')?.classList.remove('hidden');

            // Re-render senders with nothing selected
            V.renderSenders(M.get('senders'), null);
            V.renderChips([]);

            V.goToStep(1);
        });

        // Review search filter
        document.getElementById('se-review-search')?.addEventListener('input', e => {
            const q = e.target.value.toLowerCase();
            const all = M.get('finalRecipients');
            const filtered = q ? all.filter(r =>
                r.email.toLowerCase().includes(q) ||
                (r['1stparam'] || '').toLowerCase().includes(q) ||
                (r['2ndparam'] || '').toLowerCase().includes(q)
            ) : all;
            V.renderReviewList(filtered, M);
        });

        // Review list: edit / remove / per-recipient attachment
        document.getElementById('se-review-list')?.addEventListener('click', e => {
            // Edit
            const editBtn = e.target.closest('[data-edit-email]');
            if (editBtn) {
                const email = editBtn.dataset.editEmail;
                const ov    = M.getRecipientOverride(email);
                const r     = M.get('finalRecipients').find(r => r.email === email) || {};
                const dateFmt = document.getElementById('se-date-format')?.value;
                const subject = ov?.subject  || M.applyTokens(M.get('subject'),  r, dateFmt);
                const body    = ov?.bodyHtml || M.applyTokens(M.get('bodyHtml'), r, dateFmt);
                _editingEmail = email;
                V.openEditModal(email, subject, body);
                return;
            }
            // Remove from list
            const removeBtn = e.target.closest('[data-remove-review]');
            if (removeBtn) {
                M.removeFinalRecipient(removeBtn.dataset.removeReview);
                V.renderReviewList(M.get('finalRecipients'), M);
                V.renderReviewSummary(M);
                return;
            }
            // Remove per-recipient attachment chip
            const removeAtt = e.target.closest('[data-remove-recip-att]');
            if (removeAtt) {
                M.removeRecipientAttachment(removeAtt.dataset.removeRecipAtt, removeAtt.dataset.attName);
                V.renderReviewList(M.get('finalRecipients'), M);
                return;
            }
        });

        // Per-recipient file upload (delegated)
        document.getElementById('se-review-list')?.addEventListener('change', e => {
            const input = e.target.closest('.se-recip-file-input');
            if (!input) return;
            const email = input.dataset.recipientEmail;
            Array.from(e.target.files).forEach(file => {
                const result = M.addRecipientAttachment(email, file);
                if (!result.ok) { _toast(result.reason, 'warn'); return; }
            });
            V.renderReviewList(M.get('finalRecipients'), M);
            input.value = '';
        });

        // Send button
        document.getElementById('se-send-btn')?.addEventListener('click', _handleSend);

        // Date format change in review re-renders list
        document.getElementById('se-date-format')?.addEventListener('change', () => {
            if (M.get('currentStep') === 5) {
                V.renderReviewList(M.get('finalRecipients'), M);
            }
        });
    }

    async function _handleSend() {
        const final = M.get('finalRecipients');
        if (!final.length) { _toast('No recipients to send to.', 'warn'); return; }

        const subject = M.get('subject');
        const body    = M.get('bodyHtml');
        if (!subject || !body) { _toast('Subject and body are required.', 'warn'); return; }

        // Generate job ID client-side
        const jobId = `job_${Date.now().toString(36)}_${Math.random().toString(36).slice(2,7)}`;
        M.set('jobId', jobId);
        M.set('jobTotal', final.length);

        // Build batches
        const batches = M.buildBatches(jobId);

        // Transition to sending UI
        V.showDispatch();
        M.set('currentStep', 5);

        // Dispatch first batch to get SSE URL, then open SSE stream
        const firstBatch = batches[0];
        const dispatchResult = await M.dispatch({
            ...firstBatch,
            reply_to: M.get('replyTo') || M.get('selectedSender')?.address || '',
        });

        if (!dispatchResult.success) {
            _toast('Dispatch failed. Please try again.', 'error');
            return;
        }

        // SSE stream
        const sseUrl = dispatchResult.sse_url ||
            `/api/v1/send-email/stream/${jobId}?total=${final.length}`;
        _streamSSE(sseUrl);
    }

    function _streamSSE(url) {
        const es  = new EventSource(url);
        const stats = M.get('sseStats');

        es.onmessage = e => {
            let data;
            try { data = JSON.parse(e.data); } catch { return; }

            if (data.type === 'start') {
                M.set('jobTotal', data.total);
            }
            else if (data.type === 'progress') {
                const status = data.status;
                if (stats[status] !== undefined) {
                    stats[status]++;
                    V.updateStatusCounter(status, stats[status]);
                }
                V.updateProgress(data.index, data.total);
                V.appendLogEntry(data);
            }
            else if (data.type === 'done') {
                es.close();
                V.updateProgress(data.total, data.total);
                V.showDoneBanner(stats);
            }
        };

        es.onerror = () => {
            es.close();
            _toast('Connection lost. Check server logs.', 'error');
        };
    }

    // ── Edit modal ────────────────────────────────────────────────────
    function _bindEditModal() {
        document.getElementById('se-edit-modal-close')?.addEventListener('click', V.closeEditModal);
        document.getElementById('se-edit-cancel')?.addEventListener('click',      V.closeEditModal);
        document.getElementById('se-edit-backdrop')?.addEventListener('click',    V.closeEditModal);

        document.getElementById('se-edit-save')?.addEventListener('click', () => {
            const { subject, bodyHtml } = V.getEditModalValues();
            if (_editingEmail) {
                M.setRecipientOverride(_editingEmail, subject, bodyHtml);
                V.renderReviewList(M.get('finalRecipients'), M);
            }
            V.closeEditModal();
            _editingEmail = null;
        });
    }

    // ── Utilities ──────────────────────────────────────────────────────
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