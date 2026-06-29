/* audit/js/models.js — NRS Campaign Tool audit log data layer */
'use strict';

const AuditModel = (() => {
    const BASE = '/api/v1/audit';

    // Fetch one page of audit logs.
    // params: { action, actor, limit, cursor } — cursor omitted on first request.
    async function fetchLogs(params) {
        const qs = new URLSearchParams();
        if (params.action) qs.set('action', params.action);
        if (params.actor)  qs.set('actor',  params.actor);
        if (params.limit)  qs.set('limit',  String(params.limit));
        if (params.cursor) qs.set('cursor', params.cursor);
        const url = BASE + (qs.toString() ? '?' + qs.toString() : '');
        const json = await AuthManager.authRequest(url);
        // json: { success, logs, count, next_cursor }
        return json;
    }

    return { fetchLogs };
})();

window.AuditModel = AuditModel;
