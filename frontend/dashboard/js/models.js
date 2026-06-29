/* dashboard/js/models.js — NRS Campaign Tool dashboard data layer */
'use strict';

const DashboardModel = (() => {
    const API = { METRICS: '/api/v1/dashboard/metrics' };

    // Campaign-framed summary: { headline, top_campaigns, recent_activity }.
    // AuthManager.authRequest attaches the Bearer token, refreshes-and-retries
    // on 401, and returns the parsed envelope; SendSuccess wraps under `data`.
    async function fetchMetrics() {
        const json = await AuthManager.authRequest(API.METRICS);
        return json.data;
    }

    return { fetchMetrics };
})();

window.DashboardModel = DashboardModel;
