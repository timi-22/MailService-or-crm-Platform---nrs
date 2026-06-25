/* email-deliverability/js/view.js — E-mailing Client */
'use strict';

const EmailDeliverabilityView = (() => {
    const mount = () => document.getElementById('app');

    function _esc(str) {
        const d = document.createElement('div');
        d.textContent = String(str ?? '');
        return d.innerHTML;
    }

    function _fmt(n) {
        return Number(n || 0).toLocaleString();
    }

    // Go marshals a never-failed/zero time as 0001-01-01T…; treat anything before 2000
    // as "no date" so the column reads cleanly.
    function _fmtDate(iso) {
        if (!iso) return '—';
        const d = new Date(iso);
        if (isNaN(d.getTime()) || d.getFullYear() < 2000) return '—';
        return d.toLocaleString(undefined, {
            year: 'numeric', month: 'short', day: 'numeric',
            hour: '2-digit', minute: '2-digit',
        });
    }

    // Recipient-type tag → label. Unknown/blank falls back to a neutral dash.
    function _typeLabel(t) {
        switch (t) {
            case 'taxpayer':   return 'Taxpayer';
            case 'staff':      return 'Staff';
            case 'consultant': return 'Consultant';
            default:           return t ? t : '—';
        }
    }

    /* ── Shell: rendered ONCE so the search box keeps focus across refreshes ── */
    function renderShell() {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
            <div class="ed-page">
                <div class="ed-container ms-container">
                    <div class="ed-header">
                        <div class="ed-header__left">
                            <span class="ed-header__eyebrow">E-mailing Client</span>
                            <h1 class="ed-header__title">Email Deliverability</h1>
                            <p class="ed-header__sub">Addresses that have bounced — searchable by email or recipient id. An address is suppressed once its failures exceed the threshold.</p>
                        </div>
                        <div class="ed-search">
                            <svg class="ed-search__icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                                <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
                            </svg>
                            <input class="ed-search__input" type="search" id="ed-search"
                                   placeholder="Search email or recipient id…" autocomplete="off" spellcheck="false">
                        </div>
                    </div>

                    <div id="ed-stats"></div>
                    <div id="ed-table-mount"></div>

                    <div class="ed-pager" id="ed-pager" style="display:none">
                        <button class="ed-btn ed-btn--ghost" id="ed-prev" type="button">‹ Prev</button>
                        <span class="ed-pager__info" id="ed-page-info">—</span>
                        <button class="ed-btn ed-btn--ghost" id="ed-next" type="button">Next ›</button>
                    </div>
                </div>
            </div>
        `;
    }

    /* Stats strip — tracked total + the active suppression threshold. */
    function renderStats() {
        const host = document.getElementById('ed-stats');
        if (!host) return;
        const total     = EmailDeliverabilityModel.getTotal();
        const threshold = EmailDeliverabilityModel.getThreshold();
        host.innerHTML = `
            <div class="ed-stats">
                <div class="ed-stat">
                    <div class="ed-stat__label">Tracked Addresses</div>
                    <div class="ed-stat__value">${_fmt(total)}</div>
                </div>
                <div class="ed-stat">
                    <div class="ed-stat__label">Suppress Threshold</div>
                    <div class="ed-stat__value">${_fmt(threshold)}</div>
                    <div class="ed-stat__hint">failures &gt; ${_fmt(threshold)} → not sent</div>
                </div>
            </div>
        `;
    }

    /* Table of ledger rows for the current page. */
    function renderTable(items) {
        const host = document.getElementById('ed-table-mount');
        if (!host) return;
        const offset = (EmailDeliverabilityModel.getPage() - 1) * EmailDeliverabilityModel.getLimit();

        const rows = items.map((item, idx) => {
            const suppressed = !!item.suppressed;
            const statusCls  = suppressed ? 'ed-badge--suppressed' : 'ed-badge--active';
            const statusTxt  = suppressed ? 'Suppressed' : 'Active';
            const countCls   = suppressed ? 'ed-count--bad' : 'ed-count';
            const typeTag    = item.recipient_type ? _esc(item.recipient_type) : 'none';
            return `
                <tr class="${suppressed ? 'ed-row--suppressed' : ''}">
                    <td class="td-idx">${offset + idx + 1}</td>
                    <td><span class="ed-email">${_esc(item.email_address)}</span></td>
                    <td>
                        <div class="ed-recipient">
                            <span class="ed-recipient__id">${_esc(item.recipient_id || '—')}</span>
                            <span class="ed-type ed-type--${typeTag}">${_esc(_typeLabel(item.recipient_type))}</span>
                        </div>
                    </td>
                    <td><span class="${countCls}">${_fmt(item.failure_count)}</span></td>
                    <td><span class="ed-reason" title="${_esc(item.last_reason || '')}">${_esc(item.last_reason || '—')}</span></td>
                    <td><span class="ed-date">${_esc(_fmtDate(item.last_failed_at))}</span></td>
                    <td><span class="ed-badge ${statusCls}">${statusTxt}</span></td>
                </tr>
            `;
        }).join('');

        host.innerHTML = `
            <div class="ed-table-section">
                <div class="ed-section-head">
                    <span class="ed-section-label">Ledger</span>
                    <div class="ed-section-line"></div>
                </div>
                <div class="ed-table-card">
                    <div class="ed-table-wrap">
                        <table class="ed-table">
                            <thead>
                                <tr>
                                    <th>#</th>
                                    <th>Email Address</th>
                                    <th>Recipient</th>
                                    <th>Failures</th>
                                    <th>Last Reason</th>
                                    <th>Last Failed</th>
                                    <th>Status</th>
                                </tr>
                            </thead>
                            <tbody>${rows}</tbody>
                        </table>
                    </div>
                </div>
            </div>
        `;
    }

    function renderLoading() {
        const host = document.getElementById('ed-table-mount');
        if (!host) return;
        host.innerHTML = `
            <div class="ed-loading">
                <div class="ed-loading__spinner"></div>
                <span>Loading ledger&hellip;</span>
            </div>
        `;
    }

    function renderEmpty() {
        const host = document.getElementById('ed-table-mount');
        if (!host) return;
        const searching = !!EmailDeliverabilityModel.getSearch();
        host.innerHTML = `
            <div class="ed-empty">
                ${searching
                    ? 'No addresses match your search.'
                    : 'No delivery failures recorded yet. Every address is deliverable.'}
            </div>
        `;
    }

    function renderError(message) {
        const host = document.getElementById('ed-table-mount');
        if (!host) return;
        host.innerHTML = `<div class="ed-error">${_esc(message || 'Something went wrong.')}</div>`;
    }

    /* Pager — visible only when there is more than one page. */
    function updatePager() {
        const pager = document.getElementById('ed-pager');
        const info  = document.getElementById('ed-page-info');
        const prev  = document.getElementById('ed-prev');
        const next  = document.getElementById('ed-next');
        if (!pager || !info || !prev || !next) return;

        const page  = EmailDeliverabilityModel.getPage();
        const pages = EmailDeliverabilityModel.totalPages();

        pager.style.display = pages > 1 ? 'flex' : 'none';
        info.textContent    = `Page ${page} of ${pages}`;
        prev.disabled       = page <= 1;
        next.disabled       = page >= pages;
    }

    function getSearchValue() {
        return document.getElementById('ed-search')?.value || '';
    }

    function showToast(message, type) {
        if (typeof ToastManager !== 'undefined') {
            type === 'success' ? ToastManager.success(message) : ToastManager.error(message);
        }
    }

    return {
        renderShell, renderStats, renderTable,
        renderLoading, renderEmpty, renderError,
        updatePager, getSearchValue, showToast,
    };
})();

window.EmailDeliverabilityView = EmailDeliverabilityView;
