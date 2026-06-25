/* ============================================================
   messaging/js/models.js  —  MailService multi-channel sender
   State · GSM segment math · payload assembly · API (AuthManager).
   ============================================================ */
'use strict';

const MessagingModel = (() => {

    // GSM 03.38 basic + extension character sets (for encoding detection).
    const GSM_BASIC = '@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞ ÆæßÉ !"#¤%&\'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà';
    const GSM_EXT   = '^{}\\[~]|€';

    const _s = {
        channel: 'sms',            // 'sms' | 'rcs'
        sender:  '',
        recipients: [],            // normalised phone strings
        rawRecipients: '',

        smsText: '',

        rcsType: 'text',           // 'text' | 'rich_card' | 'carousel'
        rcsText: '',
        rcsSuggestions: [],        // [{type:'reply'|'action', text, postback_data?, action?{type,url|dial}}]
        richCard: { title: '', description: '', media: { url: '', height: 'MEDIUM', alt_text: '' }, suggestions: [] },
        carousel: [],              // array of rich_card-like objects

        templates: [],
        segments:  [],

        jobId: null,
        jobTotal: 0,
        sseStats: { sent: 0, failed: 0 },
    };

    const get = k => _s[k];
    const set = (k, v) => { _s[k] = v; };

    function _get(url)        { return AuthManager.authRequest(url); }
    function _post(url, body) { return AuthManager.authRequest(url, { method: 'POST', body: JSON.stringify(body) }); }

    /* ── Recipients ────────────────────────────────────────────────────── */
    function parseRecipients(raw) {
        _s.rawRecipients = raw;
        const parts = (raw || '').split(/[\s,;]+/).map(s => s.trim()).filter(Boolean);
        const seen = new Set();
        const valid = [], invalid = [];
        parts.forEach(p => {
            const cleaned = p.replace(/[()\-.]/g, '');
            // Accept an optional leading + and 7–15 digits (E.164-ish).
            if (/^\+?\d{7,15}$/.test(cleaned)) {
                if (!seen.has(cleaned)) { seen.add(cleaned); valid.push(cleaned); }
            } else {
                invalid.push(p);
            }
        });
        _s.recipients = valid;
        return { valid, invalid };
    }

    /* ── GSM segment math ──────────────────────────────────────────────── */
    function isGsm(text) {
        for (const ch of text) {
            if (GSM_BASIC.indexOf(ch) === -1 && GSM_EXT.indexOf(ch) === -1) return false;
        }
        return true;
    }

    // Count "GSM units" — extension chars cost 2.
    function gsmUnits(text) {
        let n = 0;
        for (const ch of text) n += GSM_EXT.indexOf(ch) !== -1 ? 2 : 1;
        return n;
    }

    function smsStats(text) {
        text = text || '';
        const gsm = isGsm(text);
        const encoding = gsm ? 'GSM-7' : 'UCS-2';
        const single = gsm ? 160 : 70;
        const multi  = gsm ? 153 : 67;
        const length = gsm ? gsmUnits(text) : [...text].length;
        let segments;
        if (length === 0)        segments = 0;
        else if (length <= single) segments = 1;
        else                       segments = Math.ceil(length / multi);
        return { encoding, length, segments, single, multi };
    }

    /* ── RCS suggestions ───────────────────────────────────────────────── */
    function _defaultSuggestion() {
        return { type: 'reply', text: '', postback_data: '', action: { type: 'url', url: '' } };
    }
    // Backend caps: a text bubble allows up to 11 suggestion chips, a card up to 4.
    function suggestionCap(target) { return target === 'card' ? 4 : 11; }
    function addSuggestion(target) {
        const list = target === 'card' ? _s.richCard.suggestions : _s.rcsSuggestions;
        if (list.length >= suggestionCap(target)) return false;
        list.push(_defaultSuggestion());
        return true;
    }
    function removeSuggestion(target, idx) {
        const list = target === 'card' ? _s.richCard.suggestions : _s.rcsSuggestions;
        list.splice(idx, 1);
    }
    function updateSuggestion(target, idx, patch) {
        const list = target === 'card' ? _s.richCard.suggestions : _s.rcsSuggestions;
        if (list[idx]) Object.assign(list[idx], patch);
    }

    /* ── Carousel cards ────────────────────────────────────────────────── */
    function newCard() {
        return { title: '', description: '', media: { url: '', height: 'MEDIUM', alt_text: '' }, suggestions: [] };
    }
    function addCard() {
        if (_s.carousel.length >= 10) return false;
        _s.carousel.push(newCard());
        return true;
    }
    function removeCard(idx) { _s.carousel.splice(idx, 1); }
    function updateCard(idx, patch) { if (_s.carousel[idx]) Object.assign(_s.carousel[idx], patch); }
    function updateCardMedia(idx, patch) { if (_s.carousel[idx]) Object.assign(_s.carousel[idx].media, patch); }
    function addCardSuggestion(idx) {
        const c = _s.carousel[idx]; if (!c) return false;
        if (c.suggestions.length >= 4) return false;
        c.suggestions.push(_defaultSuggestion());
        return true;
    }
    function removeCardSuggestion(idx, sidx) { const c = _s.carousel[idx]; if (c) c.suggestions.splice(sidx, 1); }
    function updateCardSuggestion(idx, sidx, patch) { const c = _s.carousel[idx]; if (c && c.suggestions[sidx]) Object.assign(c.suggestions[sidx], patch); }

    /* ── Build outgoing suggestion (strip empties, shape action) ─────────
       The internal action shape is {type:'url'|'dial', url, dial}; the backend
       RCSAction contract is {kind:'open_url'|'dial', url|phone_number}. Translate
       on the way out so the gateway receives a valid action chip. */
    function _shapeSuggestion(s) {
        const out = { type: s.type, text: s.text };
        if (s.type === 'reply') {
            if (s.postback_data) out.postback_data = s.postback_data;
        } else { // action
            const a = s.action || {};
            if (a.type === 'dial') out.action = { kind: 'dial', phone_number: a.dial || a.url || '' };
            else                   out.action = { kind: 'open_url', url: a.url || '' };
            if (s.postback_data) out.postback_data = s.postback_data;
        }
        return out;
    }
    function _shapeCard(c) {
        const card = { title: c.title, description: c.description };
        if (c.media && c.media.url) {
            card.media = { url: c.media.url, height: c.media.height || 'MEDIUM' };
            if (c.media.alt_text) card.media.alt_text = c.media.alt_text;
        }
        const sugg = (c.suggestions || []).filter(s => s.text).map(_shapeSuggestion);
        if (sugg.length) card.suggestions = sugg;
        return card;
    }

    /* ── Payload assembly ──────────────────────────────────────────────── */
    function buildPayload(jobId) {
        if (_s.channel === 'sms') {
            return {
                channel: 'sms',
                sender: _s.sender,
                text: _s.smsText,
                recipients: _s.recipients,
                job_id: jobId,
            };
        }
        // RCS
        const rcs = { content_type: _s.rcsType };
        if (_s.rcsType === 'text') {
            rcs.text = _s.rcsText;
            const sugg = _s.rcsSuggestions.filter(s => s.text).map(_shapeSuggestion);
            if (sugg.length) rcs.suggestions = sugg;
        } else if (_s.rcsType === 'rich_card') {
            rcs.rich_card = _shapeCard(_s.richCard);
        } else { // carousel
            rcs.carousel = _s.carousel.map(_shapeCard);
        }
        return {
            channel: 'rcs',
            sender: _s.sender,
            rcs,
            recipients: _s.recipients,
            job_id: jobId,
        };
    }

    /* ── Validation before send ────────────────────────────────────────── */
    function validate() {
        const errs = [];
        if (!_s.sender.trim()) errs.push('Sender is required.');
        if (!_s.recipients.length) errs.push('Add at least one valid recipient.');
        if (_s.channel === 'sms') {
            if (!_s.smsText.trim()) errs.push('Message text is empty.');
        } else {
            if (_s.rcsType === 'text' && !_s.rcsText.trim()) errs.push('RCS message text is empty.');
            // Backend hard-requires a non-empty title on every card (rich_card and
            // each carousel card), so block here rather than 400 at dispatch.
            if (_s.rcsType === 'rich_card' && !_s.richCard.title.trim()) errs.push('Rich card needs a title.');
            if (_s.rcsType === 'carousel') {
                if (_s.carousel.length < 2) errs.push('A carousel needs at least 2 cards.');
                else if (_s.carousel.length > 10) errs.push('A carousel can have at most 10 cards.');
                else if (_s.carousel.some(c => !(c.title || '').trim())) errs.push('Every carousel card needs a title.');
            }
        }
        return errs;
    }

    /* ── API ───────────────────────────────────────────────────────────── */
    async function fetchTemplates(channel) {
        try {
            // NOTE: legacy shape — read json.templates (not json.data).
            const json = await _get(`/api/v1/templates/by-channel?scope=all&channel=${encodeURIComponent(channel)}`);
            _s.templates = json.templates || [];
        } catch (err) {
            console.error('[Messaging] templates failed:', err);
            _s.templates = [];
        }
        return _s.templates;
    }

    async function fetchSegments() {
        try {
            const json = await _get('/api/v1/crm/segments');
            _s.segments = json.data || [];
        } catch (err) {
            console.error('[Messaging] segments failed:', err);
            _s.segments = [];
        }
        return _s.segments;
    }

    // Collect every member's phone across all pages of a segment.
    async function fetchSegmentPhones(segmentId) {
        const phones = [];
        let page = 1, totalPages = 1;
        do {
            const json = await _get(`/api/v1/crm/segments/${segmentId}/contacts?page=${page}&limit=200`);
            (json.data || []).forEach(c => { if (c.phone) phones.push(c.phone); });
            const p = json.pagination || {};
            totalPages = p.totalPages || 1;
            page++;
        } while (page <= totalPages && page <= 50); // hard cap on pages
        return phones;
    }

    async function dispatch(payload) {
        // Returns 202 { success, job_id, total, sse_url, message }
        return _post('/api/v1/send-message/dispatch', payload);
    }

    // Message logs are scoped to a campaign (the batch produced by one dispatch).
    // campaignId comes back in the dispatch response; without it there is nothing
    // to read, so the caller shows an empty state instead of calling the API.
    async function fetchLogs(campaignId, page) {
        if (!campaignId) return { logs: [], pagination: { page: 1, totalPages: 1, total: 0, limit: 25 } };
        const json = await _get(`/api/v1/messages?campaign_id=${encodeURIComponent(campaignId)}&page=${page || 1}&limit=25`);
        return { logs: json.data || [], pagination: json.pagination || { page: 1, totalPages: 1, total: 0, limit: 25 } };
    }

    return {
        get, set,
        parseRecipients, isGsm, smsStats,
        addSuggestion, removeSuggestion, updateSuggestion, suggestionCap,
        addCard, removeCard, updateCard, updateCardMedia,
        addCardSuggestion, removeCardSuggestion, updateCardSuggestion, newCard,
        buildPayload, validate,
        fetchTemplates, fetchSegments, fetchSegmentPhones, dispatch, fetchLogs,
    };
})();

window.MessagingModel = MessagingModel;
