/* past-campaigns/js/models.js — NRS Campaign Tool past-campaigns data layer */
'use strict';

const PastModel = (() => {
    const API = {
        LOGS:       '/api/v1/past-campaigns/logs',
        OPTIONS:    '/api/v1/past-campaigns/options',
        TAG_GROUPS: '/api/v1/past-campaigns/tag-groups',
        BY_TAG:     '/api/v1/past-campaigns/by-tag',
        DETAIL:     '/api/v1/past-campaigns/logs',   // + /:channel/:id
        RETRY:      '/api/v1/past-campaigns/retry',   // + /:channel/:id
    };

    // Build a query string from a plain object, skipping empty values.
    function _qs(params) {
        const u = new URLSearchParams();
        Object.keys(params || {}).forEach(k => {
            const v = params[k];
            if (v !== '' && v != null) u.set(k, v);
        });
        const s = u.toString();
        return s ? '?' + s : '';
    }

    // List tab — one filtered/sorted/paginated page of UnifiedLog rows.
    // authRequest attaches the Bearer token, refreshes-and-retries on 401, and
    // returns the parsed envelope: { data:[UnifiedLog], pagination:{...} }.
    async function fetchLogs(params) {
        const json = await AuthManager.authRequest(API.LOGS + _qs(params));
        return { rows: json.data || [], pagination: json.pagination || {} };
    }

    // Filter dropdown option-lists: { tags:[string], actors:[{ir_no,name}], senders:[string] }.
    async function fetchOptions() {
        const json = await AuthManager.authRequest(API.OPTIONS);
        return json.data || { tags: [], actors: [], senders: [] };
    }

    // Group-by-tag tab — up to 1000 distinct tags with rollups.
    async function fetchTagGroups() {
        const json = await AuthManager.authRequest(API.TAG_GROUPS);
        return json.data || [];
    }

    // Drill-down — one tag's campaigns (paginated).
    async function fetchByTag(tag, page, limit) {
        const json = await AuthManager.authRequest(API.BY_TAG + _qs({ tag, page, limit }));
        return { rows: json.data || [], pagination: json.pagination || {} };
    }

    // Detail modal — one row's full record incl. the body exactly as sent.
    async function fetchDetail(channel, id) {
        const json = await AuthManager.authRequest(
            API.DETAIL + '/' + encodeURIComponent(channel) + '/' + encodeURIComponent(id));
        return json.data || null;
    }

    // Retry a single FAILED row (empty body). 409 → "only failed rows can be retried".
    async function retry(channel, id) {
        const json = await AuthManager.authRequest(
            API.RETRY + '/' + encodeURIComponent(channel) + '/' + encodeURIComponent(id),
            { method: 'POST' });
        return json.data || { id, status: 'queued' };
    }

    return { fetchLogs, fetchOptions, fetchTagGroups, fetchByTag, fetchDetail, retry };
})();

window.PastModel = PastModel;
