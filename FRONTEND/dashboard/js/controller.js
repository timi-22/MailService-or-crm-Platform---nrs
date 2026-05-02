/* dashboard/js/controller.js — MailService Dashboard Controller */
'use strict';

const DashboardController = (() => {

    async function loadDashboard(days) {
        DashboardView.renderLoading();
        DashboardModel.setCurrentDateRange(days);

        try {
            const [metrics, emailAddresses, userProfile, eventLogs] = await Promise.all([
                DashboardModel.fetchMetrics(days),
                DashboardModel.fetchEmailAddresses(5),
                DashboardModel.fetchUserProfile(),
                DashboardModel.fetchEventLogs(days, 20)
            ]);

            DashboardView.renderDashboard({
                metrics,
                emailAddresses,
                userProfile,
                eventLogs,
                dateRange: days
            });
        } catch (err) {
            console.error('Dashboard load error:', err);
            if (typeof ToastManager !== 'undefined') {
                ToastManager.error('Failed to load dashboard data. Please try again.');
            }
        }
    }

    function onDateRangeChange(days) {
        loadDashboard(days);
    }

    function init() {
        loadDashboard(30);
    }

    return { init, onDateRangeChange, loadDashboard };
})();

document.addEventListener('DOMContentLoaded', () => {
    DashboardController.init();
});

window.DashboardController = DashboardController;