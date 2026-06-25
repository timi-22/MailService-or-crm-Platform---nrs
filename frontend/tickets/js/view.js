/* ============================================================
   tickets/js/view.js  —  E-mailing Client Support Desk
   Pure DOM rendering.
   ============================================================ */
'use strict';

const TicketsView = (() => {

    const M = () => window.TicketsModel;

    function esc(s) {
        if (s == null) return '';
        return String(s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }

    function fmtDateTime(iso) {
        if (!iso) return '—';
        const d = new Date(iso); if (isNaN(d)) return '—';
        return d.toLocaleString(undefined, { day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });
    }
    function relTime(iso) {
        if (!iso) return '';
        const d = new Date(iso); if (isNaN(d)) return '';
        const diff = (Date.now() - d.getTime()) / 1000;
        const fut = diff < 0; const ad = Math.abs(diff);
        let s;
        if (ad < 60) s = 'just now';
        else if (ad < 3600) s = `${Math.floor(ad / 60)}m`;
        else if (ad < 86400) s = `${Math.floor(ad / 3600)}h`;
        else s = `${Math.floor(ad / 86400)}d`;
        if (s === 'just now') return s;
        return fut ? `in ${s}` : `${s} ago`;
    }

    function statusLabel(s) { return (s || '').replace(/_/g, ' ').toLowerCase().replace(/\b\w/g, c => c.toUpperCase()); }
    function statusKey(s)   { return (s || '').toLowerCase(); }

    function statusBadge(s) {
        return `<span class="tk-badge tk-badge--status tk-st--${esc(statusKey(s))}"><span class="tk-badge__dot"></span>${esc(statusLabel(s))}</span>`;
    }
    function priorityBadge(p) {
        const k = (p || '').toLowerCase();
        return `<span class="tk-badge tk-pri--${esc(k)}">${esc(k ? k[0].toUpperCase() + k.slice(1) : '—')}</span>`;
    }

    /* ── stat cards + filters + list shell ────────────────────────────── */
    function renderShell() {
        const app = document.getElementById('app');
        app.innerHTML = `
        <div class="ms-container tk-wrap">
            <header class="tk-page-head">
                <div>
                    <span class="tk-eyebrow">E-mailing Client</span>
                    <h1 class="tk-page-title">Support Tickets</h1>
                    <p class="tk-page-sub">Track, triage and resolve taxpayer enquiries.</p>
                </div>
                <button class="tk-btn tk-btn--primary" id="tk-new-btn">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                    New ticket
                </button>
            </header>

            <div class="tk-stats" id="tk-stats"></div>

            <div class="tk-toolbar">
                <div class="tk-search">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                    <input type="search" id="tk-search-input" class="tk-search__input" placeholder="Search subject, reference, contact…" autocomplete="off">
                </div>
                <select class="tk-select" id="tk-filter-status">
                    <option value="">All statuses</option>
                    ${M().STATUSES.map(s => `<option value="${s}">${statusLabel(s)}</option>`).join('')}
                </select>
                <select class="tk-select" id="tk-filter-priority">
                    <option value="">Any priority</option>
                    ${M().PRIORITIES.map(p => `<option value="${p}">${p[0].toUpperCase() + p.slice(1)}</option>`).join('')}
                </select>
                <input class="tk-select tk-assignee-input" id="tk-filter-assignee" placeholder="Assignee…" autocomplete="off">
                <button class="tk-btn tk-btn--ghost tk-btn--sm" id="tk-clear-filters" style="display:none">Clear</button>
            </div>

            <div class="tk-table-card">
                <div id="tk-list-region"></div>
            </div>
        </div>`;
    }

    function renderStats(stats) {
        const wrap = document.getElementById('tk-stats');
        if (!wrap) return;
        const cards = [
            { key: 'open',        label: 'Open',        accent: 'open' },
            { key: 'in_progress', label: 'In Progress', accent: 'progress' },
            { key: 'on_hold',     label: 'On Hold',     accent: 'hold' },
            { key: 'resolved',    label: 'Resolved',    accent: 'resolved' },
            { key: 'overdue',     label: 'Overdue',     accent: 'overdue' },
            { key: 'total',       label: 'Total',       accent: 'total' },
        ];
        wrap.innerHTML = cards.map(c => `
            <div class="tk-stat tk-stat--${c.accent}" data-stat="${c.key}">
                <div class="tk-stat__val">${stats && stats[c.key] != null ? stats[c.key] : 0}</div>
                <div class="tk-stat__label">${c.label}</div>
            </div>`).join('');
    }

    function showListLoading() {
        const r = document.getElementById('tk-list-region');
        if (r) r.innerHTML = `<div class="tk-loading"><span class="tk-spinner"></span> Loading tickets…</div>`;
    }
    function showListError(msg) {
        const r = document.getElementById('tk-list-region');
        if (r) r.innerHTML = `<div class="tk-empty"><div class="tk-empty__icon">⚠️</div><p>${esc(msg || 'Failed to load tickets.')}</p></div>`;
    }

    function renderList(tickets, pagination) {
        const r = document.getElementById('tk-list-region');
        if (!r) return;
        if (!tickets.length) {
            r.innerHTML = `<div class="tk-empty"><div class="tk-empty__icon">🎫</div><p class="tk-empty__title">No tickets found</p><p class="tk-empty__sub">Adjust filters or raise a new ticket.</p></div>`;
            return;
        }
        const rows = tickets.map(t => {
            const overdue = M().isOverdue(t);
            return `<tr class="tk-row" data-id="${esc(t.id)}" tabindex="0">
                <td><span class="tk-ref">${esc(t.reference_no || ('#' + t.id))}</span></td>
                <td>
                    <div class="tk-cell-subject">
                        <span class="tk-cell-subject__title">${esc(t.subject || '—')}</span>
                        <span class="tk-cell-subject__cat">${esc(t.category || '')}</span>
                    </div>
                </td>
                <td>
                    <div class="tk-cell-contact">
                        <span>${esc(t.contact_name || '—')}</span>
                        ${t.tin ? `<span class="tk-cell-contact__tin">TIN ${esc(t.tin)}</span>` : ''}
                    </div>
                </td>
                <td>${priorityBadge(t.priority)}</td>
                <td>${statusBadge(t.status)}</td>
                <td class="${overdue ? 'tk-sla tk-sla--over' : 'tk-sla'}">
                    ${t.sla_due ? `${overdue ? '⚠ ' : ''}${esc(relTime(t.sla_due))}` : '—'}
                </td>
                <td>${t.assigned_to_name ? `<span class="tk-assignee-chip">${esc(t.assigned_to_name)}</span>` : '<span class="tk-unassigned">Unassigned</span>'}</td>
            </tr>`;
        }).join('');
        r.innerHTML = `
            <div class="tk-table-scroll">
                <table class="tk-table">
                    <thead><tr>
                        <th>Ref</th><th>Subject</th><th>Contact</th><th>Priority</th><th>Status</th><th>SLA</th><th>Assignee</th>
                    </tr></thead>
                    <tbody>${rows}</tbody>
                </table>
            </div>
            ${renderPagination(pagination)}`;
    }

    function renderPagination(p) {
        const page = p.page || 1, total = p.total || 0, pages = p.totalPages || 1, limit = p.limit || M().PAGE_SIZE;
        const start = total ? (page - 1) * limit + 1 : 0;
        const end = Math.min(page * limit, total);
        return `
            <div class="tk-pagination">
                <span class="tk-pagination__info">Showing ${start}–${end} of ${total.toLocaleString()} tickets</span>
                <div class="tk-pagination__ctrls">
                    <button class="tk-btn tk-btn--ghost tk-btn--sm" id="tk-page-prev" ${page <= 1 ? 'disabled' : ''}>Prev</button>
                    <span class="tk-pagination__page">Page ${page} of ${pages}</span>
                    <button class="tk-btn tk-btn--ghost tk-btn--sm" id="tk-page-next" ${page >= pages ? 'disabled' : ''}>Next</button>
                </div>
            </div>`;
    }

    function setClearVisible(v) {
        const b = document.getElementById('tk-clear-filters');
        if (b) b.style.display = v ? 'inline-flex' : 'none';
    }
    function setActiveStat(key) {
        document.querySelectorAll('#tk-stats .tk-stat').forEach(s => s.classList.toggle('tk-stat--active', s.dataset.stat === key));
    }

    /* ── detail view (full-page replacement of list) ──────────────────── */
    function renderDetailLoading() {
        document.getElementById('app').innerHTML = `<div class="ms-container tk-wrap"><div class="tk-loading"><span class="tk-spinner"></span> Loading ticket…</div></div>`;
    }

    function renderDetail(t) {
        const overdue = M().isOverdue(t);
        const isResolved = ['RESOLVED', 'CLOSED'].includes(t.status);
        const app = document.getElementById('app');
        app.innerHTML = `
        <div class="ms-container tk-wrap">
            <button class="tk-back" id="tk-back-btn">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="19" y1="12" x2="5" y2="12"/><polyline points="12 19 5 12 12 5"/></svg>
                Back to tickets
            </button>

            <div class="tk-detail">
                <div class="tk-detail__main">
                    <div class="tk-detail__head">
                        <div>
                            <div class="tk-detail__ref">${esc(t.reference_no || ('#' + t.id))}</div>
                            <h1 class="tk-detail__subject">${esc(t.subject || '—')}</h1>
                            <div class="tk-detail__badges">
                                ${statusBadge(t.status)} ${priorityBadge(t.priority)}
                                ${t.category ? `<span class="tk-chip">${esc(t.category)}</span>` : ''}
                                ${t.channel ? `<span class="tk-chip tk-chip--muted">${esc(t.channel)}</span>` : ''}
                                ${overdue ? `<span class="tk-chip tk-chip--danger">⚠ Overdue</span>` : ''}
                            </div>
                        </div>
                    </div>

                    <div class="tk-section">
                        <div class="tk-section__title">Description</div>
                        <div class="tk-description">${t.description ? esc(t.description) : '<span class="tk-muted">No description provided.</span>'}</div>
                    </div>

                    ${isResolved ? `
                    <div class="tk-section">
                        <div class="tk-section__title">Resolution</div>
                        <div class="tk-description tk-resolution">${t.resolution_notes ? esc(t.resolution_notes) : '<span class="tk-muted">No resolution notes.</span>'}</div>
                        ${t.resolved_at ? `<div class="tk-resolved-at">Resolved ${esc(fmtDateTime(t.resolved_at))}</div>` : ''}
                        ${t.rating != null ? `<div class="tk-rating">Rating: ${_stars(t.rating)}</div>` : ''}
                    </div>` : ''}

                    <div class="tk-section">
                        <div class="tk-section__title">Conversation</div>
                        <div class="tk-comment-compose">
                            <textarea class="tk-input tk-textarea" id="tk-comment-input" rows="3" placeholder="Write a reply or internal note…"></textarea>
                            <div class="tk-comment-compose__row">
                                <label class="tk-toggle-internal">
                                    <input type="checkbox" id="tk-comment-internal">
                                    <span class="tk-toggle-internal__txt">🔒 Internal note (not visible to taxpayer)</span>
                                </label>
                                <button class="tk-btn tk-btn--primary tk-btn--sm" id="tk-comment-send">Send</button>
                            </div>
                        </div>
                        <div class="tk-comments" id="tk-comments"><div class="tk-loading"><span class="tk-spinner"></span> Loading conversation…</div></div>
                    </div>
                </div>

                <aside class="tk-detail__side">
                    <div class="tk-side-card">
                        <div class="tk-side-card__title">Manage</div>

                        <div class="tk-control">
                            <label class="tk-label">Status</label>
                            <select class="tk-input" id="tk-ctl-status">
                                ${M().STATUSES.map(s => `<option value="${s}"${t.status === s ? ' selected' : ''}>${statusLabel(s)}</option>`).join('')}
                            </select>
                        </div>

                        <div class="tk-control" id="tk-resolution-wrap" style="${['RESOLVED', 'CLOSED'].includes(t.status) ? '' : 'display:none'}">
                            <label class="tk-label">Resolution notes</label>
                            <textarea class="tk-input tk-textarea" id="tk-ctl-resolution" rows="3" placeholder="What was done to resolve this?">${esc(t.resolution_notes)}</textarea>
                        </div>

                        <div class="tk-control">
                            <label class="tk-label">Priority</label>
                            <select class="tk-input" id="tk-ctl-priority">
                                ${M().PRIORITIES.map(p => `<option value="${p}"${t.priority === p ? ' selected' : ''}>${p[0].toUpperCase() + p.slice(1)}</option>`).join('')}
                            </select>
                        </div>

                        <div class="tk-control">
                            <label class="tk-label">Category</label>
                            <select class="tk-input" id="tk-ctl-category">
                                ${M().CATEGORIES.map(c => `<option value="${c}"${t.category === c ? ' selected' : ''}>${c[0].toUpperCase() + c.slice(1)}</option>`).join('')}
                            </select>
                        </div>

                        <div class="tk-control">
                            <label class="tk-label">Assignee</label>
                            <input class="tk-input" id="tk-ctl-assignee" value="${esc(t.assigned_to_name)}" placeholder="Agent name…">
                        </div>

                        <button class="tk-btn tk-btn--primary tk-btn--block" id="tk-save-changes">Save changes</button>
                    </div>

                    <div class="tk-side-card">
                        <div class="tk-side-card__title">Requester</div>
                        ${_sideRow('Name', esc(t.contact_name))}
                        ${_sideRow('Email', esc(t.contact_email), true)}
                        ${_sideRow('Phone', esc(t.contact_phone), true)}
                        ${_sideRow('TIN', esc(t.tin), true)}
                        ${_sideRow('Tax office', esc(t.tax_office))}
                    </div>

                    <div class="tk-side-card">
                        <div class="tk-side-card__title">Details</div>
                        ${_sideRow('Opened', esc(fmtDateTime(t.created_at)))}
                        ${_sideRow('Opened by', esc(t.created_by_name))}
                        ${_sideRow('SLA due', t.sla_due ? `<span class="${overdue ? 'tk-sla--over' : ''}">${esc(fmtDateTime(t.sla_due))}</span>` : '—')}
                    </div>
                </aside>
            </div>
        </div>`;
    }

    function _sideRow(label, val, mono) {
        return `<div class="tk-side-row"><span class="tk-side-row__label">${label}</span><span class="tk-side-row__val${mono ? ' tk-mono' : ''}">${val || '—'}</span></div>`;
    }
    function _stars(rating) {
        const n = Math.max(0, Math.min(5, Math.round(rating)));
        return `<span class="tk-stars">${'★'.repeat(n)}${'☆'.repeat(5 - n)}</span>`;
    }

    function renderComments(comments) {
        const wrap = document.getElementById('tk-comments');
        if (!wrap) return;
        if (!comments.length) { wrap.innerHTML = `<div class="tk-empty tk-empty--sm"><p>No messages yet.</p></div>`; return; }
        const sorted = [...comments].sort((a, b) => new Date(a.created_at) - new Date(b.created_at));
        wrap.innerHTML = sorted.map(c => {
            const internal = c.is_internal;
            const who = (c.author_type || '').toLowerCase();
            const side = who === 'contact' || who === 'customer' || who === 'taxpayer' ? 'in' : 'out';
            return `<div class="tk-comment tk-comment--${side}${internal ? ' tk-comment--internal' : ''}">
                <div class="tk-comment__head">
                    <span class="tk-comment__author">${esc(c.author_name || 'Agent')}</span>
                    ${internal ? '<span class="tk-comment__intbadge">🔒 Internal</span>' : ''}
                    <span class="tk-comment__time">${esc(relTime(c.created_at))}</span>
                </div>
                <div class="tk-comment__body">${esc(c.body)}</div>
            </div>`;
        }).join('');
        wrap.scrollTop = wrap.scrollHeight;
    }

    /* ── new ticket modal ──────────────────────────────────────────────── */
    function openNewModal() {
        document.getElementById('tk-new-body').innerHTML = `
        <div class="tk-control tk-contact-search-wrap">
            <label class="tk-label">Find existing contact (optional)</label>
            <input class="tk-input" id="tk-contact-search" placeholder="Search name / email / TIN to prefill…" autocomplete="off">
            <div class="tk-contact-results" id="tk-contact-results"></div>
        </div>
        <div class="tk-form-grid">
            <div class="tk-field tk-field--full">
                <label class="tk-label">Subject <span class="tk-req">*</span></label>
                <input class="tk-input" name="subject" placeholder="Brief summary of the issue">
            </div>
            <div class="tk-field tk-field--full">
                <label class="tk-label">Description</label>
                <textarea class="tk-input tk-textarea" name="description" rows="3" placeholder="Full details…"></textarea>
            </div>
            <div class="tk-field">
                <label class="tk-label">Category</label>
                <select class="tk-input" name="category">${M().CATEGORIES.map(c => `<option value="${c}">${c[0].toUpperCase() + c.slice(1)}</option>`).join('')}</select>
            </div>
            <div class="tk-field">
                <label class="tk-label">Priority</label>
                <select class="tk-input" name="priority">${M().PRIORITIES.map(p => `<option value="${p}"${p === 'medium' ? ' selected' : ''}>${p[0].toUpperCase() + p.slice(1)}</option>`).join('')}</select>
            </div>
            <div class="tk-field">
                <label class="tk-label">Channel</label>
                <select class="tk-input" name="channel">${M().CHANNELS.map(c => `<option value="${c}">${c[0].toUpperCase() + c.slice(1)}</option>`).join('')}</select>
            </div>
            <div class="tk-field">
                <label class="tk-label">Tax office</label>
                <input class="tk-input" name="tax_office">
            </div>
            <div class="tk-field">
                <label class="tk-label">Contact name</label>
                <input class="tk-input" name="contact_name">
            </div>
            <div class="tk-field">
                <label class="tk-label">Contact email</label>
                <input class="tk-input" name="contact_email" type="email">
            </div>
            <div class="tk-field">
                <label class="tk-label">Contact phone</label>
                <input class="tk-input" name="contact_phone">
            </div>
            <div class="tk-field">
                <label class="tk-label">TIN</label>
                <input class="tk-input" name="tin">
            </div>
        </div>`;
        _show('tk-new-modal', 'tk-modal-backdrop');
    }
    function closeNewModal() { _hide('tk-new-modal', 'tk-modal-backdrop'); }

    function readNewForm() {
        const body = document.getElementById('tk-new-body');
        const data = {};
        body.querySelectorAll('[name]').forEach(el => { const v = el.value.trim(); if (v !== '') data[el.name] = v; });
        return data;
    }

    function prefillContact(c) {
        const set = (name, val) => { const el = document.querySelector(`#tk-new-body [name="${name}"]`); if (el && val) el.value = val; };
        set('contact_name', c.full_name);
        set('contact_email', c.email);
        set('contact_phone', c.phone);
        set('tin', c.tin);
        set('tax_office', c.tax_office);
    }

    function renderContactResults(contacts) {
        const wrap = document.getElementById('tk-contact-results');
        if (!wrap) return;
        if (!contacts.length) { wrap.classList.remove('open'); wrap.innerHTML = ''; return; }
        wrap.innerHTML = contacts.map(c => `
            <button class="tk-contact-opt" data-cid="${esc(c.id)}" type="button">
                <span class="tk-contact-opt__name">${esc(c.full_name)}</span>
                <span class="tk-contact-opt__meta">${esc(c.email || c.phone || '')}${c.tin ? ' · TIN ' + esc(c.tin) : ''}</span>
            </button>`).join('');
        wrap.classList.add('open');
    }
    function hideContactResults() { const w = document.getElementById('tk-contact-results'); if (w) { w.classList.remove('open'); w.innerHTML = ''; } }

    function _show(modalId, backdropId) {
        const m = document.getElementById(modalId), b = document.getElementById(backdropId);
        if (b) b.classList.add('open');
        if (m) { m.classList.add('open'); m.setAttribute('aria-hidden', 'false'); }
    }
    function _hide(modalId, backdropId) {
        const m = document.getElementById(modalId), b = document.getElementById(backdropId);
        if (b) b.classList.remove('open');
        if (m) { m.classList.remove('open'); m.setAttribute('aria-hidden', 'true'); }
    }

    return {
        esc,
        renderShell, renderStats, showListLoading, showListError, renderList,
        setClearVisible, setActiveStat,
        renderDetailLoading, renderDetail, renderComments,
        openNewModal, closeNewModal, readNewForm, prefillContact, renderContactResults, hideContactResults,
    };
})();

window.TicketsView = TicketsView;
