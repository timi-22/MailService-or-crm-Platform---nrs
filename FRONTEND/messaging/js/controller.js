/* ============================================================
   messaging/js/controller.js  —  MailService multi-channel sender
   Wires MessagingModel ↔ MessagingView.
   ============================================================ */
'use strict';

const MessagingController = (() => {

    const M = MessagingModel;
    const V = MessagingView;

    let _recipTimer  = null;
    let _tplTimer    = null;
    let _templatesLoaded = { sms: false, rcs: false };
    let _logsLoaded  = false;
    let _lastCampaignId = null; // set from the dispatch response; scopes the logs panel

    function _toast(msg, type = 'info') {
        if (window.ToastManager) (ToastManager[type] || ToastManager.info)(msg);
    }

    /* ── Boot ──────────────────────────────────────────────────────────── */
    function init() {
        if (!AuthManager.requireAuth()) return;
        V.setChannel(M.get('channel'));
        V.renderRcsBuilder();
        V.renderPreview();
        _bind();
        _refreshSendState();
        // open logs straight away if landing on #logs
        if (location.hash === '#logs') _openLogs();
    }

    /* ── Bindings ──────────────────────────────────────────────────────── */
    function _bind() {
        // Channel switch
        document.getElementById('mg-channel-switch')?.addEventListener('click', e => {
            const btn = e.target.closest('.mg-channel'); if (!btn) return;
            const ch = btn.dataset.channel;
            if (ch === M.get('channel')) return;
            M.set('channel', ch);
            V.setChannel(ch);
            _templatesLoaded = { sms: false, rcs: false }; // templates are channel-scoped
            V.toggleTemplatePicker(false);
            V.renderPreview();
            _refreshSendState();
        });

        // Sender
        document.getElementById('mg-sender')?.addEventListener('input', e => {
            M.set('sender', e.target.value);
            V.renderPreview();
            _refreshSendState();
        });

        // Recipients (debounced parse)
        document.getElementById('mg-recipients')?.addEventListener('input', e => {
            clearTimeout(_recipTimer);
            const raw = e.target.value;
            _recipTimer = setTimeout(() => {
                const { valid, invalid } = M.parseRecipients(raw);
                V.renderRecipientStatus(valid.length, invalid);
                _refreshSmsMeter();
                _refreshSendState();
            }, 250);
        });

        // Load-from-segment toggle
        document.getElementById('mg-load-segment-btn')?.addEventListener('click', _toggleSegments);
        document.getElementById('mg-segment-list')?.addEventListener('click', _onSegmentPick);

        // Template picker
        document.getElementById('mg-template-toggle')?.addEventListener('click', _toggleTemplates);
        document.getElementById('mg-template-search')?.addEventListener('input', e => {
            clearTimeout(_tplTimer);
            const q = e.target.value;
            _tplTimer = setTimeout(() => V.filterTemplates(q), 150);
        });
        document.getElementById('mg-template-list')?.addEventListener('click', _onTemplatePick);

        // SMS text
        document.getElementById('mg-sms-text')?.addEventListener('input', e => {
            M.set('smsText', e.target.value);
            _refreshSmsMeter();
            V.renderPreview();
            _refreshSendState();
        });

        // RCS type switch
        document.getElementById('mg-rcs-type')?.addEventListener('click', e => {
            const btn = e.target.closest('.mg-rcs-type__btn'); if (!btn) return;
            const type = btn.dataset.rcsType;
            if (type === M.get('rcsType')) return;
            M.set('rcsType', type);
            // carousel needs a sensible starting point
            if (type === 'carousel' && M.get('carousel').length === 0) { M.addCard(); M.addCard(); }
            V.setRcsType(type);
            V.renderRcsBuilder();
            V.renderPreview();
            _refreshSendState();
        });

        // RCS builder — delegated input/change + click
        const builder = document.getElementById('mg-rcs-builder');
        if (builder) {
            builder.addEventListener('input', _onBuilderInput);
            builder.addEventListener('change', _onBuilderInput);
            builder.addEventListener('click', _onBuilderClick);
        }

        // Send
        document.getElementById('mg-send-btn')?.addEventListener('click', _handleSend);

        // Logs panel
        document.getElementById('mg-logs-link')?.addEventListener('click', () => setTimeout(_openLogs, 0));
        document.getElementById('mg-view-logs')?.addEventListener('click', () => setTimeout(_openLogs, 0));
        document.getElementById('mg-logs-refresh')?.addEventListener('click', () => _loadLogs(true));
        window.addEventListener('hashchange', () => { if (location.hash === '#logs') _openLogs(); });
    }

    /* ── Segments ──────────────────────────────────────────────────────── */
    let _segmentsLoaded = false;
    async function _toggleSegments() {
        const picker = document.getElementById('mg-segment-picker');
        const willOpen = picker ? picker.hidden : true;
        V.toggleSegmentPicker(willOpen);
        if (willOpen && !_segmentsLoaded) {
            _segmentsLoaded = true;
            const list = document.getElementById('mg-segment-list');
            if (list) list.innerHTML = '<div class="mg-mini-empty">Loading segments…</div>';
            try {
                V.renderSegments(await M.fetchSegments());
            } catch (err) {
                _segmentsLoaded = false;
                if (list) list.innerHTML = '<div class="mg-mini-empty">Could not load segments.</div>';
            }
        }
    }

    async function _onSegmentPick(e) {
        const btn = e.target.closest('.mg-segment-item'); if (!btn) return;
        const id = btn.dataset.segId;
        if (btn.classList.contains('loading')) return;
        V.setSegmentLoading(id, true);
        try {
            const phones = await M.fetchSegmentPhones(id);
            if (!phones.length) { _toast('That segment has no contactable phone numbers.', 'warning'); return; }
            // Merge with whatever is already typed, dedupe via parseRecipients.
            const existing = document.getElementById('mg-recipients')?.value || '';
            const merged = (existing.trim() ? existing.trim() + '\n' : '') + phones.join('\n');
            const { valid, invalid } = M.parseRecipients(merged);
            V.setRecipientsText(valid.join('\n'));
            V.renderRecipientStatus(valid.length, invalid);
            _refreshSmsMeter();
            _refreshSendState();
            _toast(`Added ${phones.length} number${phones.length === 1 ? '' : 's'} from segment.`, 'success');
            V.toggleSegmentPicker(false);
        } catch (err) {
            _toast('Could not load segment members. ' + err.message, 'error');
        } finally {
            V.setSegmentLoading(id, false);
        }
    }

    /* ── Templates ─────────────────────────────────────────────────────── */
    async function _toggleTemplates() {
        const picker = document.getElementById('mg-template-picker');
        const willOpen = picker ? picker.hidden : true;
        V.toggleTemplatePicker(willOpen);
        const channel = M.get('channel');
        if (willOpen && !_templatesLoaded[channel]) {
            _templatesLoaded[channel] = true;
            const list = document.getElementById('mg-template-list');
            if (list) list.innerHTML = '<div class="mg-mini-empty">Loading…</div>';
            try {
                V.renderTemplates(await M.fetchTemplates(channel), channel);
            } catch (err) {
                _templatesLoaded[channel] = false;
                if (list) list.innerHTML = '<div class="mg-mini-empty">Could not load templates.</div>';
            }
        }
    }

    function _onTemplatePick(e) {
        const btn = e.target.closest('.mg-template-item'); if (!btn) return;
        const tpl = (M.get('templates') || []).find(t => String(t.id) === String(btn.dataset.tplId));
        if (!tpl) return;
        if (M.get('channel') === 'sms') {
            const body = tpl.body || tpl.subject || '';
            M.set('smsText', body);
            const ta = document.getElementById('mg-sms-text'); if (ta) ta.value = body;
            _refreshSmsMeter();
        } else {
            // RCS template → drop into text mode body
            const body = tpl.rcs_body || tpl.body || tpl.subject || '';
            M.set('rcsType', 'text');
            M.set('rcsText', body);
            V.setRcsType('text');
            V.renderRcsBuilder();
        }
        V.renderPreview();
        V.toggleTemplatePicker(false);
        _refreshSendState();
        _toast('Template applied.', 'success');
    }

    /* ── RCS builder events ────────────────────────────────────────────── */
    // Resolve which suggestion list a target string points at:
    //   'text'        → top-level rcsSuggestions
    //   'card'        → richCard.suggestions
    //   'carousel:N'  → carousel[N].suggestions
    function _suggTargetKind(target) {
        if (target === 'card') return { kind: 'card' };
        if (target && target.startsWith('carousel:')) return { kind: 'carousel', idx: parseInt(target.slice(9), 10) };
        return { kind: 'text' };
    }

    function _onBuilderInput(e) {
        const el = e.target;

        // top-level RCS text
        if (el.id === 'mg-rcs-text') { M.set('rcsText', el.value); V.renderPreview(); _refreshSendState(); return; }

        // suggestion field
        const suggField = el.dataset.suggField;
        if (suggField) {
            const box = el.closest('[data-sugg-target]'); if (!box) return;
            const target = box.dataset.suggTarget;
            const idx = parseInt(box.dataset.suggIdx, 10);
            _applySuggestionPatch(target, idx, suggField, el.value);
            // type change toggles the action/postback row → re-render builder
            if (suggField === 'type' || suggField === 'actionType') V.renderRcsBuilder();
            V.renderPreview();
            _refreshSendState();
            return;
        }

        // card field
        const cardField = el.dataset.cardField;
        if (cardField) {
            const scopeEl = el.closest('[data-card-scope]'); if (!scopeEl) return;
            const scope = scopeEl.dataset.cardScope;
            const idx = scope === 'carousel' ? parseInt(scopeEl.dataset.cardIdx, 10) : null;
            _applyCardPatch(scope, idx, cardField, el.value);
            V.renderPreview();
            _refreshSendState();
            return;
        }
    }

    function _applySuggestionPatch(target, idx, field, value) {
        const { kind, idx: cIdx } = _suggTargetKind(target);
        // Build the model patch from the flat field name.
        let patch = {};
        if (field === 'type') patch = { type: value };
        else if (field === 'text') patch = { text: value };
        else if (field === 'postback') patch = { postback_data: value };
        else if (field === 'actionType') patch = { action: _mergeAction(kind, cIdx, idx, { type: value }) };
        else if (field === 'actionValue') {
            // value lands in url or dial depending on current action type
            const cur = _currentSuggestion(kind, cIdx, idx);
            const at = (cur && cur.action && cur.action.type) || 'url';
            patch = { action: _mergeAction(kind, cIdx, idx, at === 'dial' ? { dial: value, url: value } : { url: value, dial: value }) };
        }
        if (kind === 'card') M.updateSuggestion('card', idx, patch);
        else if (kind === 'carousel') M.updateCardSuggestion(cIdx, idx, patch);
        else M.updateSuggestion('text', idx, patch);
    }

    function _currentSuggestion(kind, cIdx, idx) {
        if (kind === 'card') return M.get('richCard').suggestions[idx];
        if (kind === 'carousel') { const c = M.get('carousel')[cIdx]; return c && c.suggestions[idx]; }
        return M.get('rcsSuggestions')[idx];
    }
    function _mergeAction(kind, cIdx, idx, delta) {
        const cur = _currentSuggestion(kind, cIdx, idx);
        return Object.assign({ type: 'url', url: '', dial: '' }, cur && cur.action, delta);
    }

    function _applyCardPatch(scope, idx, field, value) {
        const mediaFields = { mediaUrl: 'url', mediaHeight: 'height', mediaAlt: 'alt_text' };
        if (scope === 'card') {
            if (mediaFields[field]) M.get('richCard').media[mediaFields[field]] = value;
            else M.updateCard ? _patchRichCard(field, value) : null;
        } else { // carousel card
            if (mediaFields[field]) M.updateCardMedia(idx, { [mediaFields[field]]: value });
            else M.updateCard(idx, { [field]: value });
        }
    }
    function _patchRichCard(field, value) {
        // richCard has no dedicated updater in the model; mutate directly.
        M.get('richCard')[field] = value;
    }

    function _onBuilderClick(e) {
        // Add suggestion
        const addSugg = e.target.closest('[data-add-sugg]');
        if (addSugg) {
            e.preventDefault();
            const target = addSugg.dataset.addSugg;
            const { kind, idx } = _suggTargetKind(target);
            let ok;
            if (kind === 'card') ok = M.addSuggestion('card');
            else if (kind === 'carousel') ok = M.addCardSuggestion(idx);
            else ok = M.addSuggestion('text');
            if (!ok) { const cap = kind === 'text' ? 11 : 4; _toast(`This supports at most ${cap} suggestions.`, 'warning'); return; }
            V.renderRcsBuilder(); V.renderPreview(); _refreshSendState();
            return;
        }

        // Remove suggestion
        const rmSugg = e.target.closest('[data-sugg-remove]');
        if (rmSugg) {
            e.preventDefault();
            const box = rmSugg.closest('[data-sugg-target]'); if (!box) return;
            const target = box.dataset.suggTarget;
            const idx = parseInt(box.dataset.suggIdx, 10);
            const { kind, idx: cIdx } = _suggTargetKind(target);
            if (kind === 'card') M.removeSuggestion('card', idx);
            else if (kind === 'carousel') M.removeCardSuggestion(cIdx, idx);
            else M.removeSuggestion('text', idx);
            V.renderRcsBuilder(); V.renderPreview(); _refreshSendState();
            return;
        }

        // Add carousel card
        if (e.target.closest('#mg-add-card')) {
            e.preventDefault();
            if (!M.addCard()) { _toast('A carousel can have at most 10 cards.', 'warning'); return; }
            V.renderRcsBuilder(); V.renderPreview(); _refreshSendState();
            return;
        }

        // Remove carousel card
        const rmCard = e.target.closest('[data-card-remove]');
        if (rmCard) {
            e.preventDefault();
            M.removeCard(parseInt(rmCard.dataset.cardRemove, 10));
            V.renderRcsBuilder(); V.renderPreview(); _refreshSendState();
            return;
        }
    }

    /* ── Meters / summary ──────────────────────────────────────────────── */
    function _refreshSmsMeter() {
        if (M.get('channel') !== 'sms') return;
        const stats = M.smsStats(M.get('smsText'));
        V.renderSmsMeter(stats, M.get('recipients').length);
    }

    function _refreshSendState() {
        const errs = M.validate();
        const recips = M.get('recipients').length;
        V.setSendEnabled(errs.length === 0);
        if (errs.length) {
            V.setSendSummary(errs[0]);
        } else if (M.get('channel') === 'sms') {
            const s = M.smsStats(M.get('smsText'));
            V.setSendSummary(`${recips} recipient${recips === 1 ? '' : 's'} · ${s.segments} segment${s.segments === 1 ? '' : 's'} each · ${s.segments * recips} total.`);
        } else {
            V.setSendSummary(`${recips} recipient${recips === 1 ? '' : 's'} · RCS ${M.get('rcsType').replace('_', ' ')}.`);
        }
    }

    /* ── Send + SSE ────────────────────────────────────────────────────── */
    async function _handleSend() {
        const errs = M.validate();
        if (errs.length) { _toast(errs[0], 'warning'); return; }

        const jobId = `msg_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 7)}`;
        M.set('jobId', jobId);
        M.set('jobTotal', M.get('recipients').length);
        M.set('sseStats', { sent: 0, failed: 0 });

        V.setSendEnabled(false);
        V.showDispatch();

        let res;
        try {
            res = await M.dispatch(M.buildPayload(jobId));
        } catch (err) {
            _toast('Dispatch failed. ' + err.message, 'error');
            V.setSendEnabled(true);
            document.getElementById('mg-send-bar').hidden = false;
            document.getElementById('mg-dispatch').hidden = true;
            return;
        }

        const total = res.total || M.get('jobTotal');
        M.set('jobTotal', total);
        _lastCampaignId = res.campaign_id || null; // scope the logs panel to this batch
        V.updateProgress(0, total, 0);

        // The dispatch use-case reuses the email SSE relay, so the only registered
        // stream route is /api/v1/send-email/stream/:job_id. res.sse_url already
        // points there; the fallback must match it (never /send-message/stream).
        const sseUrl = res.sse_url || `/api/v1/send-email/stream/${jobId}?total=${total}`;
        _streamSSE(sseUrl, total);
    }

    function _streamSSE(url, total) {
        const sep = url.includes('?') ? '&' : '?';
        const es = new EventSource(url + sep + 'token=' + encodeURIComponent(AuthManager.getAccessToken()));
        const stats = M.get('sseStats');
        let jobTotal = total || 0;
        let _doneReceived = false;

        es.onmessage = e => {
            let data;
            try { data = JSON.parse(e.data); } catch { return; }

            if (data.type === 'start') {
                jobTotal = data.total || jobTotal;
                M.set('jobTotal', jobTotal);
                V.updateProgress(0, jobTotal, 0);
            } else if (data.type === 'progress') {
                const status = (data.status || '').toLowerCase();
                // Worker status vocabulary: queued|sent|delivered|read|failed|undelivered.
                // Bucket every terminal tick so sent+failed reconciles to the job total
                // (read = RCS receipt → success; undelivered → failure).
                if (status === 'sent' || status === 'delivered' || status === 'read') stats.sent++;
                else if (status === 'failed' || status === 'undelivered' || status === 'error') stats.failed++;
                V.updateProgress(stats.sent, jobTotal, stats.failed);
                V.appendSseLog(data);
            } else if (data.type === 'done') {
                _doneReceived = true;
                es.close();
                const finalSent = data.sent != null ? data.sent : stats.sent;
                const finalFailed = data.failed != null ? data.failed : stats.failed;
                V.updateProgress(finalSent, jobTotal || finalSent + finalFailed, finalFailed);
                V.showDoneBanner(finalSent, finalFailed);
                _logsLoaded = false; // logs are now stale
            }
        };

        es.onerror = () => {
            es.close();
            if (!_doneReceived) _toast('Connection lost during send. Check message logs.', 'error');
        };
    }

    /* ── Logs ──────────────────────────────────────────────────────────── */
    function _openLogs() {
        V.showLogsPanel(true);
        document.getElementById('mg-logs-panel')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
        if (!_logsLoaded) _loadLogs();
    }

    async function _loadLogs(force) {
        if (_logsLoaded && !force) return;
        // Logs are per-campaign; until something has been dispatched this session
        // there is no campaign to read, so show a friendly empty state.
        if (!_lastCampaignId) {
            const r = document.getElementById('mg-logs-region');
            if (r) r.innerHTML = '<div class="mg-mini-empty">Send a message to see its delivery log here.</div>';
            _logsLoaded = true;
            return;
        }
        V.renderLogsLoading();
        try {
            const { logs } = await M.fetchLogs(_lastCampaignId, 1);
            V.renderLogs(logs);
            _logsLoaded = true;
        } catch (err) {
            const r = document.getElementById('mg-logs-region');
            if (r) r.innerHTML = `<div class="mg-mini-empty">Could not load message logs. ${V.esc(err.message)}</div>`;
        }
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', MessagingController.init);
window.MessagingController = MessagingController;
