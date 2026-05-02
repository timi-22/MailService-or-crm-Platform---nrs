/* dashboard/js/view.js — MailService Dashboard Rendering Layer */
'use strict';

const DashboardView = (() => {
    const mount = () => document.getElementById('app');

    /* ── Icons ──────────────────────────────────────────────────── */
    const I = {
        sent: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M22 2L11 13M22 2l-7 20-4-9-9-4 20-7z"/>
        </svg>`,

        delivered: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M20 6L9 17l-5-5"/>
        </svg>`,

        bounced: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="12" cy="12" r="10"/>
            <line x1="12" y1="8" x2="12" y2="12"/>
            <circle cx="12" cy="16" r="0.5" fill="currentColor"/>
        </svg>`,

        failed: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="12" cy="12" r="10"/>
            <line x1="15" y1="9" x2="9" y2="15"/>
            <line x1="9" y1="9" x2="15" y2="15"/>
        </svg>`,

        open: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/>
            <circle cx="12" cy="12" r="3"/>
        </svg>`,

        click: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M9 3H5a2 2 0 00-2 2v4m6-6h10a2 2 0 012 2v4M9 3v18m0 0h10a2 2 0 002-2v-4M9 21H5a2 2 0 01-2-2v-4m0 0h18"/>
        </svg>`,

        email: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <rect x="2" y="4" width="20" height="16" rx="2"/>
            <polyline points="22,7 12,13 2,7"/>
        </svg>`,

        user: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M20 21v-2a4 4 0 00-4-4H8a4 4 0 00-4 4v2"/>
            <circle cx="12" cy="7" r="4"/>
        </svg>`,

        logs: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z"/>
            <polyline points="14 2 14 8 20 8"/>
            <line x1="16" y1="13" x2="8" y2="13"/>
            <line x1="16" y1="17" x2="8" y2="17"/>
        </svg>`,

        arrow: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">
            <line x1="5" y1="12" x2="19" y2="12"/>
            <polyline points="12 5 19 12 12 19"/>
        </svg>`
    };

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

    /* ── Date Range ─────────────────────────────────────────────── */
    function renderDateRange(active) {
        const opts = [
            { label: '7d',   days: 7 },
            { label: '30d',  days: 30 },
            { label: '90d',  days: 90 },
            { label: '1yr',  days: 365 }
        ];
        return `
            <div class="date-range-toolbar">
                ${opts.map(o => `
                    <button class="range-btn ${active === o.days ? 'active' : ''}"
                            data-days="${o.days}">${o.label}</button>
                `).join('')}
            </div>
        `;
    }

    /* ── Metrics ────────────────────────────────────────────────── */
    function renderMetrics(metrics) {
        const s = metrics.summary;
        const r = metrics.rates;

        const cards = [
            {
                mod: 'sent',
                icon: I.sent,
                label: 'Total Sent',
                value: fmt(s.sent),
                footer: `<span>Last ${metrics.time_period} days</span>`
            },
            {
                mod: 'delivered',
                icon: I.delivered,
                label: 'Delivered',
                value: fmt(s.delivered),
                footer: `<span class="metric-rate rate-good">${pct(r.delivery_rate)}</span><span>delivery rate</span>`
            },
            {
                mod: 'bounced',
                icon: I.bounced,
                label: 'Bounced',
                value: fmt(s.bounced),
                footer: `<span class="metric-rate rate-bad">${pct(r.bounce_rate)}</span><span>bounce rate</span>`
            },
            {
                mod: 'failed',
                icon: I.failed,
                label: 'Failed',
                value: fmt(s.failed),
                footer: `<span>Permanent failures</span>`
            }
        ];

        return `
            <div class="metrics-section">
                <div class="section-head">
                    <span class="section-label">Delivery Metrics</span>
                    <div class="section-line"></div>
                </div>
                <div class="metrics-grid">
                    ${cards.map(c => `
                        <div class="metric-card metric-card--${c.mod}">
                            <div class="metric-badge">
                                <span class="metric-badge-dot"></span>
                                ${c.label}
                            </div>
                            <div class="metric-value">${c.value}</div>
                            <div class="metric-footer">${c.footer}</div>
                        </div>
                    `).join('')}
                </div>
            </div>
        `;
    }

    /* ── Engagement (Opens + Clicks) ───────────────────────────── */
    function renderEngagement(metrics) {
        const s = metrics.summary;
        const r = metrics.rates;

        const cards = [
            {
                icon: I.open,
                value: fmt(s.opened),
                label: 'Opens',
                rate: pct(r.open_rate)
            },
            {
                icon: I.click,
                value: fmt(s.clicked),
                label: 'Clicks',
                rate: pct(r.click_rate)
            }
        ];

        // third card: delivered vs sent ratio visual
        const deliverabilityScore = r.delivery_rate != null
            ? Math.round(r.delivery_rate)
            : null;

        return `
            <div class="engagement-section">
                <div class="section-head">
                    <span class="section-label">Engagement</span>
                    <div class="section-line"></div>
                </div>
                <div class="engagement-grid">
                    ${cards.map(c => `
                        <div class="engagement-card">
                            <div class="engagement-icon-wrap">${c.icon}</div>
                            <div class="engagement-body">
                                <div class="engagement-value">${c.value}</div>
                                <div class="engagement-label">${c.label}</div>
                            </div>
                            <span class="engagement-rate">${c.rate}</span>
                        </div>
                    `).join('')}
                    ${deliverabilityScore != null ? `
                        <div class="engagement-card">
                            <div class="engagement-icon-wrap">${I.delivered}</div>
                            <div class="engagement-body">
                                <div class="engagement-value">${deliverabilityScore}%</div>
                                <div class="engagement-label">Deliverability</div>
                            </div>
                            <span class="engagement-rate">${fmt(s.delivered)} / ${fmt(s.sent)}</span>
                        </div>
                    ` : ''}
                </div>
            </div>
        `;
    }

    /* ── Email Addresses ────────────────────────────────────────── */
    function renderEmailAddresses(addresses) {
        const items = (addresses && addresses.length)
            ? addresses.map(a => `
                <div class="email-item">
                    <span class="email-address">${a.address}</span>
                    <span class="email-pill">${fmt(a.sent_count)}</span>
                </div>
            `).join('')
            : `<div class="email-item"><span class="email-address" style="color:var(--text-muted)">No addresses found</span></div>`;

        return `
            <div class="ms-card">
                <div class="ms-card__head">
                    ${I.email}
                    <span class="ms-card__title">Sender Addresses</span>
                </div>
                <div class="email-list">${items}</div>
                <a href="/email-addresses" class="view-all-link">
                    View all ${I.arrow}
                </a>
            </div>
        `;
    }

    /* ── User Profile ───────────────────────────────────────────── */
    function renderProfile(profile) {
        const rows = [
            { label: 'Name',        value: profile.name },
            { label: 'Email',       value: profile.email },
            { label: 'Rank',        value: profile.rank },
            { label: 'Head of Unit',value: null, badge: profile.is_head },
            { label: 'Unit',        value: profile.unit },
            { label: 'Tax Office',  value: profile.tax_office }
        ];

        return `
            <div class="ms-card">
                <div class="ms-card__head">
                    ${I.user}
                    <span class="ms-card__title">User Profile</span>
                </div>
                <div class="profile-list">
                    ${rows.map(row => `
                        <div class="profile-row">
                            <span class="profile-label">${row.label}</span>
                            ${row.badge != null
                                ? `<span class="profile-badge ${row.badge === 'YES' ? 'badge-yes' : 'badge-no'}">${row.badge === 'YES' ? '✓ Yes' : '✗ No'}</span>`
                                : `<span class="profile-value">${row.value || '—'}</span>`
                            }
                        </div>
                    `).join('')}
                </div>
            </div>
        `;
    }

    /* ── Event Logs ─────────────────────────────────────────────── */
    function statusBadge(event) {
        const map = {
            delivered:  'status-delivered',
            opened:     'status-opened',
            bounced:    'status-bounced',
            failed:     'status-failed',
            complained: 'status-complained'
        };
        const cls = map[event] || 'status-delivered';
        return `<span class="status-badge ${cls}"><span class="status-dot"></span>${event}</span>`;
    }

    function renderEventLogs(logs) {
        const rows = (logs && logs.length)
            ? logs.map(log => `
                <tr>
                    <td class="ts">${log.timestamp}</td>
                    <td class="recipient">${log.recipient}</td>
                    <td>${statusBadge(log.event)}</td>
                    <td class="details">${log.details || '—'}</td>
                </tr>
            `).join('')
            : `<tr class="empty-row"><td colspan="4">No events in this period</td></tr>`;

        return `
            <div class="logs-section">
                <div class="section-head">
                    <span class="section-label">Event Logs</span>
                    <div class="section-line"></div>
                </div>
                <div class="ms-card">
                    <div class="event-table-wrap">
                        <table class="event-table">
                            <thead>
                                <tr>
                                    <th>Timestamp</th>
                                    <th>Recipient</th>
                                    <th>Event</th>
                                    <th>Details</th>
                                </tr>
                            </thead>
                            <tbody>${rows}</tbody>
                        </table>
                    </div>
                </div>
            </div>
        `;
    }

    /* ── Main Render ────────────────────────────────────────────── */
    function renderDashboard({ metrics, emailAddresses, userProfile, eventLogs, dateRange }) {
        const el = mount();
        if (!el) return;

        el.innerHTML = `
            <div class="dashboard-root">
                <div class="dashboard-container ms-container">

                    <div class="dashboard-header">
                        <div class="dashboard-header-left">
                            <span class="dashboard-eyebrow">MailService</span>
                            <h1>Dashboard</h1>
                            <p class="dashboard-subtitle">Mail delivery analytics &amp; account overview</p>
                        </div>
                        ${renderDateRange(dateRange)}
                    </div>

                    ${renderMetrics(metrics)}
                    ${renderEngagement(metrics)}

                    <div class="info-section">
                        ${renderEmailAddresses(emailAddresses)}
                        ${renderProfile(userProfile)}
                    </div>

                    ${renderEventLogs(eventLogs)}

                </div>
            </div>
        `;

        // Bind date range buttons
        el.querySelectorAll('.range-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                const days = parseInt(btn.dataset.days, 10);
                if (days && window.DashboardController) {
                    window.DashboardController.onDateRangeChange(days);
                }
            });
        });
    }

    return { renderLoading, renderDashboard };
})();

window.DashboardView = DashboardView;