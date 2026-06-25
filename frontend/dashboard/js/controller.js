/* dashboard/js/controller.js — E-mailing Client Dashboard Controller (summary-only) */
'use strict';

const DashboardController = (() => {

    async function loadDashboard() {
        DashboardView.renderLoading();

        try {
            const [metrics, senderCount] = await Promise.all([
                DashboardModel.fetchMetrics(),
                DashboardModel.fetchSenderCount(),
            ]);

            DashboardView.renderDashboard({ metrics, senderCount });
        } catch (err) {
            console.error('Dashboard load error:', err);
            if (typeof ToastManager !== 'undefined') {
                ToastManager.error('Failed to load dashboard data. Please try again.');
            }
        }
    }

    function init() {
        loadDashboard();
    }

    return { init, loadDashboard };
})();

document.addEventListener('DOMContentLoaded', () => {
    DashboardController.init();
});

window.DashboardController = DashboardController;
