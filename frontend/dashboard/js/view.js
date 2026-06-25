/* dashboard/js/view.js — MailService Dashboard Rendering Layer (summary-only) */
'use strict';

const DashboardView = (() => {
    const mount = () => document.getElementById('app');

    /* ── Helpers ────────────────────────────────────────────────── */
    function fmt(n) {
        if (n == null) return '—';
        return Number(n).toLocaleString();
    }

    function pct(r) {
        if (r == null) return '—';
        return Number(r).toFixed(1) + '%';
    }

    /* ── Loading ────────────────────────────────────────────────── */
    function renderLoading() {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
            <div class="dashboard-root">
                <div class="dashboard-container ms-container">
                    <div class="loading-spinner">
                        <div class="spinner"></div>
                        <span>Loading dashboard…</span>
                    </div>
                </div>
            </div>
        `;
    }

    /* ── Summary card / section builders ────────────────────────── */
    function card(c) {
        return `
            <div class="metric-card metric-card--${c.mod}">
                <div class="metric-badge">
                    <span class="metric-badge-dot"></span>
                    ${c.label}
                </div>
                <div class="metric-value">${c.value}</div>
                <div class="metric-footer">${c.footer}</div>
            </div>
        `;
    }

    function section(label, cards) {
        return `
            <div class="metrics-section">
                <div class="section-head">
                    <span class="section-label">${label}</span>
                    <div class="section-line"></div>
                </div>
                <div class="metrics-grid">${cards.map(card).join('')}</div>
            </div>
        `;
    }

    /* ── Main Render — all-time summary only ────────────────────── */
    function renderDashboard({ metrics, senderCount }) {
        const el = mount();
        if (!el) return;

        const s = metrics.summary;
        const r = metrics.rates;

        const overview = [
            { mod: 'sent',    label: 'Emails Sent', value: fmt(s.sent),     footer: '<span>All-time</span>' },
            { mod: 'sms',     label: 'SMS Sent',    value: fmt(s.sms_sent), footer: '<span>All-time</span>' },
            { mod: 'senders', label: 'Senders',     value: fmt(senderCount), footer: '<span>Configured</span>' },
        ];

        const delivery = [
            {
                mod: 'delivered', label: 'Delivered', value: fmt(s.delivered),
                footer: `<span class="metric-rate rate-good">${pct(r.delivery_rate)}</span><span>delivery rate</span>`
            },
            {
                mod: 'bounced', label: 'Bounced', value: fmt(s.bounced),
                footer: `<span class="metric-rate rate-bad">${pct(r.bounce_rate)}</span><span>bounce rate</span>`
            },
            {
                mod: 'failed', label: 'Failed', value: fmt(s.failed),
                footer: `<span>Permanent failures</span>`
            },
        ];

        el.innerHTML = `
            <div class="dashboard-root">
                <div class="dashboard-container ms-container">

                    <div class="dashboard-header">
                        <div class="dashboard-header-left">
                            <span class="dashboard-eyebrow">MailService</span>
                            <h1>Dashboard</h1>
                            <p class="dashboard-subtitle">All-time delivery &amp; messaging summary</p>
                        </div>
                    </div>

                    ${section('Overview', overview)}
                    ${section('Delivery', delivery)}

                </div>
            </div>
        `;
    }

    return { renderLoading, renderDashboard };
})();

window.DashboardView = DashboardView;
