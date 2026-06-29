/* dashboard/js/view.js — NRS Campaign Tool dashboard rendering layer */
'use strict';

const DashboardView = (() => {
    const mount = () => document.getElementById('app');
    const { esc, fmtNum, fmtPct, fmtDateTime, truncate, statusBadge } = MSUI;

    const CHANNEL = {
        email: { label: 'Email', tone: 'info' },
        sms:   { label: 'SMS',   tone: 'accent' },
        rcs:   { label: 'RCS',   tone: 'muted' },
    };
    function channelBadge(ch) {
        const c = CHANNEL[String(ch || '').toLowerCase()] || { label: ch || '—', tone: 'muted' };
        return `<span class="ms-badge ms-badge--${c.tone}">${esc(c.label)}</span>`;
    }

    function renderLoading() {
        const el = mount();
        if (el) el.innerHTML = `<div class="ms-container">${MSUI.spinner('Loading dashboard…')}</div>`;
    }

    function renderError(msg) {
        const el = mount();
        if (el) el.innerHTML = `<div class="ms-container">${MSUI.errorState(msg, 'data-dash-retry')}</div>`;
    }

    /* ── Card / section builders ────────────────────────────────────── */
    function metricCard(c) {
        return `
            <div class="metric-card metric-card--${c.mod}">
                <div class="metric-badge"><span class="metric-badge-dot"></span>${esc(c.label)}</div>
                <div class="metric-value">${c.value}</div>
                <div class="metric-footer">${c.footer || ''}</div>
            </div>`;
    }

    function section(label, inner, action) {
        return `
            <div class="dash-section">
                <div class="section-head">
                    <span class="section-label">${esc(label)}</span>
                    <div class="section-line"></div>
                    ${action || ''}
                </div>
                ${inner}
            </div>`;
    }

    /* ── Top campaigns by deliverability ────────────────────────────── */
    function topCampaigns(rows) {
        if (!rows || !rows.length) {
            return `<div class="ms-card">${MSUI.emptyState('No campaigns yet', 'Send your first campaign to see deliverability rankings here.')}</div>`;
        }
        const body = rows.map((r, i) => `
            <tr data-campaign-id="${esc(r.id)}">
                <td class="dash-rank">${i + 1}</td>
                <td>
                    <div class="dash-camp-tag">${esc(r.campaign_tag || '—')}</div>
                    <div class="dash-camp-sub">${esc(truncate(r.subject, 64) || '—')}</div>
                </td>
                <td>${channelBadge(r.channel)}</td>
                <td class="ms-mono">${fmtNum(r.sent)}</td>
                <td class="ms-mono">${fmtNum(r.delivered)}</td>
                <td><span class="ms-badge ms-badge--good">${fmtPct(r.delivery_rate)}</span></td>
            </tr>`).join('');
        return `
            <div class="ms-table-wrap">
                <table class="ms-table">
                    <thead><tr><th>#</th><th>Campaign</th><th>Channel</th><th>Sent</th><th>Delivered</th><th>Delivery</th></tr></thead>
                    <tbody>${body}</tbody>
                </table>
            </div>`;
    }

    /* ── Recent activity ────────────────────────────────────────────── */
    function recentActivity(rows) {
        if (!rows || !rows.length) {
            return `<div class="ms-card">${MSUI.emptyState('No recent activity', 'Your latest campaigns will appear here.')}</div>`;
        }
        const items = rows.map(r => {
            const pct = r.total > 0 ? Math.min(100, Math.round((r.sent_count / r.total) * 100)) : 0;
            return `
            <div class="dash-activity" data-campaign-id="${esc(r.id)}">
                <div class="dash-activity__main">
                    <div class="dash-activity__head">
                        <span class="dash-camp-tag">${esc(r.campaign_tag || '—')}</span>
                        ${channelBadge(r.channel)}
                        ${statusBadge(r.status)}
                    </div>
                    <div class="dash-camp-sub">${esc(truncate(r.subject, 80) || '—')}</div>
                </div>
                <div class="dash-activity__side">
                    <div class="dash-progress"><div class="dash-progress__bar" style="width:${pct}%"></div></div>
                    <div class="dash-activity__meta">
                        <span class="ms-mono">${fmtNum(r.sent_count)} / ${fmtNum(r.total)}</span>
                        <span>${esc(fmtDateTime(r.created_at))}</span>
                    </div>
                </div>
            </div>`;
        }).join('');
        return `<div class="ms-card ms-card--pad-0 dash-activity-list">${items}</div>`;
    }

    /* ── Main render ────────────────────────────────────────────────── */
    function renderDashboard(data, isAdmin) {
        const el = mount();
        if (!el) return;
        const h = data.headline || {};

        const headlineCards = [
            { mod: 'campaigns', label: 'Campaigns', value: fmtNum(h.campaigns), footer: '<span>All-time</span>' },
            { mod: 'sent',      label: 'Emails Sent', value: fmtNum(h.sent),    footer: '<span>All-time</span>' },
            { mod: 'delivered', label: 'Delivered', value: fmtNum(h.delivered),
              footer: `<span class="metric-rate rate-good">${fmtPct(h.delivery_rate)}</span><span>delivery rate</span>` },
            { mod: 'clicked',   label: 'Clicked', value: fmtNum(h.clicked),
              footer: `<span class="metric-rate rate-accent">${fmtPct(h.click_rate)}</span><span>click rate</span>` },
        ];
        // SMS is admin-only — regular email users never see SMS capability.
        if (isAdmin) {
            headlineCards.push({ mod: 'sms', label: 'SMS Sent', value: fmtNum(h.sms_sent), footer: '<span>All-time</span>' });
        }

        el.innerHTML = `
            <div class="ms-container ms-page">
                <div class="ms-page-head">
                    <div class="ms-page-head__left">
                        <span class="ms-eyebrow">NRS Campaign Tool</span>
                        <h1 class="ms-page-title">Dashboard</h1>
                        <p class="ms-page-sub">Campaign performance at a glance — sends, deliverability and recent activity.</p>
                    </div>
                    <div class="ms-page-head__actions">
                        <a class="ms-btn ms-btn--primary" href="/send-email">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/></svg>
                            New Campaign
                        </a>
                    </div>
                </div>

                ${section('Overview', `<div class="metrics-grid">${headlineCards.map(metricCard).join('')}</div>`)}

                <div class="dash-cols">
                    ${section('Top campaigns by deliverability', topCampaigns(data.top_campaigns))}
                    ${section('Recent activity', recentActivity(data.recent_activity), '<a class="section-action" href="/past-campaigns">View all →</a>')}
                </div>
            </div>`;

        // Row → open the campaign in Past Campaigns (clickable affordance).
        el.querySelectorAll('[data-campaign-id]').forEach(row => {
            row.addEventListener('click', () => {
                const id = row.getAttribute('data-campaign-id');
                if (id) window.location.href = '/past-campaigns?campaign_id=' + encodeURIComponent(id);
            });
        });
    }

    return { renderLoading, renderError, renderDashboard };
})();

window.DashboardView = DashboardView;
