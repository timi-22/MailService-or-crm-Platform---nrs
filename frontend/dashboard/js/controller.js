/* dashboard/js/controller.js — NRS Campaign Tool dashboard controller */
'use strict';

const DashboardController = (() => {

    async function load() {
        DashboardView.renderLoading();
        try {
            const [data, profile] = await Promise.all([
                DashboardModel.fetchMetrics(),
                AuthNavModel.fetchProfile(),
            ]);
            DashboardView.renderDashboard(data, !!(profile && profile.is_superadmin));
        } catch (err) {
            console.error('Dashboard load error:', err);
            DashboardView.renderError(err.message);
            if (window.ToastManager) ToastManager.error('Failed to load dashboard.');
        }
    }

    function init() {
        if (!AuthManager.requireAuth()) return;
        load();
        // Retry button (rendered by errorState)
        document.addEventListener('click', e => {
            if (e.target.closest('[data-dash-retry]')) load();
        });
    }

    return { init, load };
})();

document.addEventListener('DOMContentLoaded', DashboardController.init);
window.DashboardController = DashboardController;
