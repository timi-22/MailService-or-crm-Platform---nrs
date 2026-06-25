/* dashboard/js/models.js — E-mailing Client Dashboard Data Layer (summary-only) */
'use strict';

const DashboardModel = (() => {
    const API = {
        METRICS: '/api/v1/dashboard/metrics',
        SENDERS: '/api/v1/senders',
    };

    // AuthManager.authRequest attaches the Bearer token, refreshes-and-retries on
    // 401, and returns the parsed JSON envelope.

    // All-time email + SMS summary: { summary, rates }.
    async function fetchMetrics() {
        const json = await AuthManager.authRequest(API.METRICS);
        return json.data;
    }

    // Sender count — read from the scope-correct senders directory (across every
    // channel), which returns { success, senders:[…] }.
    async function fetchSenderCount() {
        const json = await AuthManager.authRequest(API.SENDERS);
        return Array.isArray(json.senders) ? json.senders.length : 0;
    }

    return { fetchMetrics, fetchSenderCount };
})();

window.DashboardModel = DashboardModel;
