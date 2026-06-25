/* ============================================================
   contacts/js/view.js  —  E-mailing Client CRM
   Pure DOM rendering for the READ-ONLY unified directory
   (taxpayer_details ∪ consultants). No create / edit / import /
   notes — the directory is a projection; each source owns its
   own writes (the 2h taxpayer sync · the consultant CRUD).
   ============================================================ */
'use strict';

const ContactsView = (() => {

    const M = () => window.ContactsModel;

    /* ── helpers ──────────────────────────────────────────────────────── */
    function esc(s) {
        if (s == null) return '';
        return String(s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }

    const cap = s => (s ? s[0].toUpperCase() + s.slice(1) : '');

    function initials(name) {
        if (!name) return '?';
        return name.trim().split(/\s+/).slice(0, 2).map(w => w[0]).join('').toUpperCase();
    }

    function statusBadge(status) {
        const s = (status || '').toLowerCase();
        const lbl = s ? cap(s) : 'Unknown';
        return `<span class="cr-badge cr-badge--${esc(s)}"><span class="cr-badge__dot"></span>${esc(lbl)}</span>`;
    }

    // Source tag — which roll the row came from (taxpayer | consultant).
    function typeBadge(type) {
        const t = (type || '').toLowerCase();
        const lbl = t === 'consultant' ? 'Consultant' : 'Taxpayer';
        return `<span class="cr-badge cr-badge--${esc(t)}"><span class="cr-badge__dot"></span>${lbl}</span>`;
    }

    /* ── page shell (toolbar + table container) ───────────────────────── */
    function renderShell() {
        const app = document.getElementById('app');
        app.innerHTML = `
        <div class="ms-container cr-wrap">
            <header class="cr-page-head">
                <div>
                    <span class="cr-eyebrow">E-mailing Client</span>
                    <h1 class="cr-page-title">Contacts</h1>
                    <p class="cr-page-sub">Unified directory — taxpayers &amp; consultants. Search, filter and review.</p>
                </div>
            </header>

            <div class="cr-toolbar">
                <div class="cr-search">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                    <input type="search" id="cr-search-input" class="cr-search__input" placeholder="Search name, email or TIN…" autocomplete="off">
                </div>
                <select class="cr-select" id="cr-filter-type">
                    <option value="">All sources</option>
                    ${M().TYPES.map(t => `<option value="${t}">${cap(t)}</option>`).join('')}
                </select>
                <select class="cr-select" id="cr-filter-status">
                    <option value="">All statuses</option>
                    ${M().STATUSES.map(s => `<option value="${s}">${cap(s)}</option>`).join('')}
                </select>
                <input class="cr-select" id="cr-filter-state" placeholder="State" autocomplete="off">
                <input class="cr-select" id="cr-filter-office" placeholder="Tax office" autocomplete="off">
                <button class="cr-btn cr-btn--ghost cr-btn--sm" id="cr-clear-filters" style="display:none">Clear</button>
            </div>

            <div class="cr-active-filters" id="cr-active-filters"></div>

            <div class="cr-table-card">
                <div id="cr-table-region"></div>
            </div>
        </div>`;
    }

    function showTableLoading() {
        const r = document.getElementById('cr-table-region');
        if (r) r.innerHTML = `<div class="cr-loading"><span class="cr-spinner"></span> Loading directory…</div>`;
    }

    function showTableError(msg) {
        const r = document.getElementById('cr-table-region');
        if (r) r.innerHTML = `<div class="cr-empty"><div class="cr-empty__icon">⚠️</div><p>${esc(msg || 'Failed to load directory.')}</p></div>`;
    }

    /* ── table ─────────────────────────────────────────────────────────── */
    function renderTable(entries, pagination, selectedKey) {
        const r = document.getElementById('cr-table-region');
        if (!r) return;

        if (!entries.length) {
            r.innerHTML = `<div class="cr-empty">
                <div class="cr-empty__icon">👥</div>
                <p class="cr-empty__title">No records found</p>
                <p class="cr-empty__sub">Try adjusting your search or filters.</p>
            </div>`;
            return;
        }

        const rows = entries.map(e => {
            const key = `${e.type}:${e.id}`;
            return `<tr class="cr-row${selectedKey === key ? ' cr-row--active' : ''}" data-type="${esc(e.type)}" data-id="${esc(e.id)}" tabindex="0">
                <td>
                    <div class="cr-cell-name">
                        <span class="cr-avatar" aria-hidden="true">${esc(initials(e.name))}</span>
                        <div class="cr-cell-name__text">
                            <span class="cr-cell-name__primary">${esc(e.name || '—')}</span>
                            ${e.firm ? `<span class="cr-cell-name__secondary">${esc(e.firm)}</span>` : ''}
                        </div>
                    </div>
                </td>
                <td>${typeBadge(e.type)}</td>
                <td><span class="cr-mono">${esc(e.email || '—')}</span></td>
                <td><span class="cr-mono">${esc(e.phone || '—')}</span></td>
                <td><span class="cr-mono">${esc(e.tin || '—')}</span></td>
                <td>${esc(e.office || '—')}</td>
                <td>${esc(e.state || '—')}</td>
                <td>${statusBadge(e.status)}</td>
            </tr>`;
        }).join('');

        r.innerHTML = `
            <div class="cr-table-scroll">
                <table class="cr-table">
                    <thead>
                        <tr>
                            <th>Name</th><th>Source</th><th>Email</th><th>Phone</th>
                            <th>TIN</th><th>Office</th><th>State</th><th>Status</th>
                        </tr>
                    </thead>
                    <tbody>${rows}</tbody>
                </table>
            </div>
            ${renderPagination(pagination)}`;
    }

    function renderPagination(p) {
        const page  = p.page || 1;
        const total = p.total || 0;
        const pages = p.totalPages || 1;
        const limit = p.limit || M().PAGE_SIZE;
        const start = total ? (page - 1) * limit + 1 : 0;
        const end   = Math.min(page * limit, total);
        return `
            <div class="cr-pagination">
                <span class="cr-pagination__info">Showing ${start}–${end} of ${total.toLocaleString()} records</span>
                <div class="cr-pagination__ctrls">
                    <button class="cr-btn cr-btn--ghost cr-btn--sm" id="cr-page-prev" ${page <= 1 ? 'disabled' : ''}>Prev</button>
                    <span class="cr-pagination__page">Page ${page} of ${pages}</span>
                    <button class="cr-btn cr-btn--ghost cr-btn--sm" id="cr-page-next" ${page >= pages ? 'disabled' : ''}>Next</button>
                </div>
            </div>`;
    }

    /* ── active filters strip ─────────────────────────────────────────── */
    function renderActiveFilters(filters) {
        const wrap = document.getElementById('cr-active-filters');
        if (!wrap) return;
        const chips = [];
        const labelMap = { type: 'Source', status: 'Status', state: 'State', tax_office: 'Tax office' };
        Object.entries(labelMap).forEach(([k, lbl]) => {
            if (filters[k]) chips.push(`<span class="cr-fchip">${lbl}: <b>${esc(filters[k])}</b><button data-clear-filter="${k}" aria-label="Clear">&times;</button></span>`);
        });
        wrap.innerHTML = chips.join('');
        wrap.style.display = chips.length ? 'flex' : 'none';
    }

    function setClearVisible(v) {
        const b = document.getElementById('cr-clear-filters');
        if (b) b.style.display = v ? 'inline-flex' : 'none';
    }

    /* ── read-only detail drawer ──────────────────────────────────────── */
    function openDrawer() {
        const b = document.getElementById('cr-drawer-backdrop');
        const d = document.getElementById('cr-drawer');
        if (b) b.classList.add('open');
        if (d) { d.classList.add('open', 'cr-drawer--open'); d.setAttribute('aria-hidden', 'false'); }
    }

    function closeDrawer() {
        const b = document.getElementById('cr-drawer-backdrop');
        const d = document.getElementById('cr-drawer');
        if (b) b.classList.remove('open');
        if (d) { d.classList.remove('open', 'cr-drawer--open'); d.setAttribute('aria-hidden', 'true'); }
    }

    function renderDrawer(e) {
        const el = document.getElementById('cr-drawer-inner');
        if (!el) return;
        const field = (lbl, val, mono) => {
            if (val == null || val === '') return '';
            return `<div class="cr-detail-row">
                <span class="cr-detail-row__label">${esc(lbl)}</span>
                <span class="cr-detail-row__val${mono ? ' cr-mono' : ''}">${val}</span>
            </div>`;
        };
        el.innerHTML = `
        <div class="cr-drawer__head">
            <div class="cr-drawer__id">
                <span class="cr-avatar cr-avatar--lg" aria-hidden="true">${esc(initials(e.name))}</span>
                <div>
                    <h2 class="cr-drawer__name" id="cr-drawer-title">${esc(e.name || '—')}</h2>
                    <p class="cr-drawer__meta">${typeBadge(e.type)} · ${statusBadge(e.status)}</p>
                </div>
            </div>
            <button class="cr-icon-btn" id="cr-drawer-close" aria-label="Close">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
            </button>
        </div>

        <div class="cr-tabpanel active" data-panel="details">
            ${field('Email', esc(e.email), true)}
            ${field('Phone', esc(e.phone), true)}
            ${field('TIN', esc(e.tin), true)}
            ${e.type === 'consultant' ? field('Firm', esc(e.firm)) : ''}
            ${field('Tax office', esc(e.office))}
            ${field('State', esc(e.state))}
            ${field('Address', esc(e.address))}
        </div>`;
    }

    return {
        esc,
        renderShell, showTableLoading, showTableError,
        renderTable, renderActiveFilters, setClearVisible,
        openDrawer, closeDrawer, renderDrawer,
    };
})();

window.ContactsView = ContactsView;
