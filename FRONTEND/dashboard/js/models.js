/* dashboard/js/models.js — MailService Dashboard Data Layer */
'use strict';

const DashboardModel = (() => {
    let currentDateRange = 30;

    const API = {
        METRICS:         '/api/v1/dashboard/metrics',
        EMAIL_ADDRESSES: '/api/v1/dashboard/email-addresses',
        USER_PROFILE:    '/api/v1/dashboard/user-profile',
        EVENT_LOGS:      '/api/v1/dashboard/event-logs',
    };

    // Single internal helper — uses AuthManager.authRequest which:
    //   1. Attaches Authorization: Bearer <token> header automatically
    //   2. On 401 → silently refreshes token → retries once
    //   3. On second 401 → clears tokens and redirects to /login
    //   4. Throws if !res.ok or !json.success
    // Returns json.data directly.
    async function apiFetch(url) {
        const json = await AuthManager.authRequest(url);
        return json.data;
    }

    async function fetchMetrics(days) {
        return apiFetch(`${API.METRICS}?days=${days}`);
    }

    async function fetchEmailAddresses(limit = 5) {
        return apiFetch(`${API.EMAIL_ADDRESSES}?limit=${limit}`);
    }

    async function fetchUserProfile() {
        return apiFetch(API.USER_PROFILE);
    }

    async function fetchEventLogs(days, limit = 20) {
        return apiFetch(`${API.EVENT_LOGS}?days=${days}&limit=${limit}`);
    }

    return {
        fetchMetrics,
        fetchEmailAddresses,
        fetchUserProfile,
        fetchEventLogs,
        getCurrentDateRange: () => currentDateRange,
        setCurrentDateRange: (days) => { currentDateRange = days; },
    };
})();

window.DashboardModel = DashboardModel;