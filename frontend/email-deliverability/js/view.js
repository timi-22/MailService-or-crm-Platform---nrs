/* email-deliverability/js/view.js — NRS Campaign Tool suppression ledger */
'use strict';

const DeliverView = (() => {
    const mount = () => document.getElementById('app');
    const { esc, fmtNum, fmtDateTime, truncate, badge, pageSizeSelectHTML, spinner, emptyState, errorState, modal } = MSUI;

    /* ── Full-page loading (before shell is rendered) ───────────────── */
    function renderLoading() {
        const el = mount();
        if (el) el.innerHTML = `<div class="ms-container">${spinner('Loading ledger…')}</div>`;
    }

    /* ── Full-page error (before shell is rendered) ──────────────────── */
    function renderError(msg) {
        const el = mount();
        if (el) el.innerHTML = `<div class="ms-container">${errorState(msg, 'data-dlv-retry')}</div>`;
    }

    /* ── Shell — rendered ONCE so search box keeps focus on refresh ──── */
    function renderShell() {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
            <div class="ms-container ms-page">
                <div class="ms-page-head">
                    <div class="ms-page-head__left">
                        <span class="ms-eyebrow">NRS Campaign Tool</span>
                        <h1 class="ms-page-title">Deliverability</h1>
                        <p class="ms-page-sub">Admin suppression ledger — addresses that have failed repeatedly and may be auto-suppressed.</p>
                    </div>
                </div>

                <div class="dlv-meta" id="dlv-meta"></div>

                <div class="ms-toolbar dlv-toolbar">
                    <div class="ms-search">
                        <svg class="ms-search__icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                            <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
                        </svg>
                        <input class="ms-input" type="search" id="dlv-search"
                               placeholder="Search by email…" autocomplete="off" spellcheck="false" aria-label="Search by email">
                    </div>
                    <div id="dlv-page-size-wrap"></div>
                </div>

                <div id="dlv-table"></div>
                <div id="dlv-pagination"></div>
            </div>
        `;
    }

    /* ── Meta strip: threshold info + total count ────────────────────── */
    function renderMeta(state) {
        const host = document.getElementById('dlv-meta');
        if (!host) return;
        host.innerHTML = `
            <span class="dlv-meta__item">
                <span class="dlv-meta__label">Total tracked</span>
                <span class="dlv-meta__value">${esc(fmtNum(state.total))}</span>
            </span>
            <span class="dlv-meta__sep" aria-hidden="true"></span>
            <span class="dlv-meta__item">
                <span class="dlv-meta__label">Auto-suppressed after</span>
                <span class="dlv-meta__value">${esc(fmtNum(state.threshold))}</span>
                <span style="font-size:0.72rem">failures</span>
            </span>
        `;
    }

    /* ── Page-size select ────────────────────────────────────────────── */
    function renderPageSizeSelect(current) {
        const host = document.getElementById('dlv-page-size-wrap');
        if (!host) return;
        host.innerHTML = pageSizeSelectHTML(current, 'id="dlv-limit" aria-label="Rows per page"');
    }

    /* ── Table ───────────────────────────────────────────────────────── */
    function renderTable(items, state) {
        const host = document.getElementById('dlv-table');
        if (!host) return;

        if (!items.length) {
            host.innerHTML = emptyState(
                state.q ? 'No results' : 'No suppressed addresses',
                state.q ? `No entries match "${esc(state.q)}".` : 'No delivery failures have been recorded.'
            );
            return;
        }

        const offset = (state.page - 1) * state.limit;
        const rows = items.map((item, i) => {
            const atThreshold = item.failure_count >= state.threshold && state.threshold > 0;
            const countHtml = atThreshold
                ? `<span class="dlv-count--warn">${esc(fmtNum(item.failure_count))}</span>`
                : `<span class="dlv-count">${esc(fmtNum(item.failure_count))}</span>`;
            const statusHtml = item.suppressed
                ? badge('Suppressed', 'bad')
                : badge('Monitoring', 'muted');
            const reasonTxt = item.last_reason ? truncate(item.last_reason, 60) : '—';

            return `
                <tr>
                    <td class="ms-mono" style="color:var(--text-muted);width:3rem;text-align:right">${offset + i + 1}</td>
                    <td><span class="dlv-email">${esc(item.email_address)}</span></td>
                    <td>${esc(item.recipient_type || '—')}</td>
                    <td>${countHtml}</td>
                    <td><span class="dlv-reason" title="${esc(item.last_reason || '')}">${esc(reasonTxt)}</span></td>
                    <td class="ms-mono">${esc(fmtDateTime(item.last_failed_at))}</td>
                    <td>${statusHtml}</td>
                    <td class="ms-cell-actions">
                        <button class="ms-btn ms-btn--danger ms-btn--sm"
                                data-dlv-remove="${esc(item.email_address)}"
                                title="Remove ${esc(item.email_address)} from suppression ledger">
                            Remove
                        </button>
                    </td>
                </tr>`;
        }).join('');

        host.innerHTML = `
            <div class="ms-table-wrap">
                <table class="ms-table">
                    <thead>
                        <tr>
                            <th style="width:3rem;text-align:right">#</th>
                            <th>Email</th>
                            <th>Type</th>
                            <th>Failures</th>
                            <th>Last Reason</th>
                            <th>Last Failed</th>
                            <th>Status</th>
                            <th></th>
                        </tr>
                    </thead>
                    <tbody>${rows}</tbody>
                </table>
            </div>`;
    }

    /* ── Table-region loading spinner (keeps shell intact) ───────────── */
    function renderTableLoading() {
        const host = document.getElementById('dlv-table');
        if (host) host.innerHTML = spinner('Loading…');
    }

    /* ── Pagination ──────────────────────────────────────────────────── */
    function renderPagination(state) {
        const host = document.getElementById('dlv-pagination');
        if (!host) return;
        const pages = DeliverModel.totalPages();
        if (pages <= 1 && state.total === 0) { host.innerHTML = ''; return; }

        host.innerHTML = `
            <div class="ms-pagination">
                <span class="ms-pagination__info">
                    Page ${esc(String(state.page))} of ${esc(String(pages))} &mdash; ${esc(fmtNum(state.total))} total
                </span>
                <div class="ms-pagination__controls">
                    <button class="ms-btn ms-btn--ghost ms-btn--sm" id="dlv-prev"
                            ${state.page <= 1 ? 'disabled' : ''}>&#8249; Prev</button>
                    <button class="ms-btn ms-btn--ghost ms-btn--sm" id="dlv-next"
                            ${state.page >= pages ? 'disabled' : ''}>Next &#8250;</button>
                </div>
            </div>`;
    }

    /* ── Confirm-remove modal ────────────────────────────────────────── */
    function openRemoveModal(emailAddress, onConfirm) {
        const { close } = modal.open({
            title: 'Remove from suppression ledger',
            size:  'sm',
            body: `<p style="font-size:0.875rem;color:var(--text-secondary);line-height:1.6;margin:0">
                Remove <strong>${esc(emailAddress)}</strong> from the suppression ledger?
                They'll be eligible to receive mail again.
            </p>`,
            footer: `
                <button class="ms-btn ms-btn--ghost" id="dlv-modal-cancel">Cancel</button>
                <button class="ms-btn ms-btn--danger" id="dlv-modal-confirm">Remove</button>
            `,
        });

        document.getElementById('dlv-modal-cancel').addEventListener('click', close);
        const confirmBtn = document.getElementById('dlv-modal-confirm');
        confirmBtn.addEventListener('click', async () => {
            confirmBtn.disabled = true;
            confirmBtn.textContent = 'Removing…';
            try {
                await onConfirm();
            } finally {
                close();
            }
        });
    }

    return {
        renderLoading,
        renderError,
        renderShell,
        renderMeta,
        renderPageSizeSelect,
        renderTable,
        renderTableLoading,
        renderPagination,
        openRemoveModal,
    };
})();

window.DeliverView = DeliverView;
