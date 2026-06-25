/* ============================================================
   contacts/js/view.js  —  MailService CRM
   Pure DOM rendering — no business logic, no API calls.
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

    function initials(name) {
        if (!name) return '?';
        return name.trim().split(/\s+/).slice(0, 2).map(w => w[0]).join('').toUpperCase();
    }

    function fmtDate(iso) {
        if (!iso) return '—';
        const d = new Date(iso);
        if (isNaN(d)) return '—';
        return d.toLocaleDateString(undefined, { day: '2-digit', month: 'short', year: 'numeric' });
    }

    function fmtDateTime(iso) {
        if (!iso) return '—';
        const d = new Date(iso);
        if (isNaN(d)) return '—';
        return d.toLocaleString(undefined, { day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });
    }

    function relTime(iso) {
        if (!iso) return '';
        const d = new Date(iso);
        if (isNaN(d)) return '';
        const diff = (Date.now() - d.getTime()) / 1000;
        if (diff < 60)      return 'just now';
        if (diff < 3600)    return `${Math.floor(diff / 60)}m ago`;
        if (diff < 86400)   return `${Math.floor(diff / 3600)}h ago`;
        if (diff < 604800)  return `${Math.floor(diff / 86400)}d ago`;
        return fmtDate(iso);
    }

    function statusBadge(status) {
        const s = (status || '').toLowerCase();
        const lbl = s ? s[0].toUpperCase() + s.slice(1) : 'Unknown';
        return `<span class="cr-badge cr-badge--${esc(s)}"><span class="cr-badge__dot"></span>${esc(lbl)}</span>`;
    }

    function tagChip(name, color, removable) {
        const c = color || '#6b7280';
        return `<span class="cr-tag" style="--tag-color:${esc(c)}" data-tag="${esc(name)}">
            <span class="cr-tag__dot"></span>${esc(name)}${removable ? `<button class="cr-tag__x" data-remove-tag="${esc(name)}" aria-label="Remove ${esc(name)}">&times;</button>` : ''}
        </span>`;
    }

    function channelIcon(ch) {
        const c = (ch || '').toLowerCase();
        if (c === 'sms') return '📱';
        if (c === 'rcs') return '💬';
        return '📧';
    }

    /* ── page shell (toolbar + table container) ───────────────────────── */
    function renderShell() {
        const app = document.getElementById('app');
        app.innerHTML = `
        <div class="ms-container cr-wrap">
            <header class="cr-page-head">
                <div>
                    <h1 class="cr-page-title">Contacts</h1>
                    <p class="cr-page-sub">Your taxpayer & stakeholder directory — search, segment and act.</p>
                </div>
                <div class="cr-page-head__actions">
                    <button class="cr-btn cr-btn--ghost" id="cr-import-btn">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>
                        Import
                    </button>
                    <button class="cr-btn cr-btn--primary" id="cr-add-btn">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                        Add contact
                    </button>
                </div>
            </header>

            <div class="cr-toolbar">
                <div class="cr-search">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                    <input type="search" id="cr-search-input" class="cr-search__input" placeholder="Search name, email, phone, TIN, company…" autocomplete="off">
                </div>
                <select class="cr-select" id="cr-filter-status">
                    <option value="">All statuses</option>
                    ${M().STATUSES.map(s => `<option value="${s}">${s[0].toUpperCase() + s.slice(1)}</option>`).join('')}
                </select>
                <select class="cr-select" id="cr-filter-type">
                    <option value="">All types</option>
                    ${M().CONTACT_TYPES.map(s => `<option value="${s}">${s[0].toUpperCase() + s.slice(1)}</option>`).join('')}
                </select>
                <select class="cr-select" id="cr-filter-channel">
                    <option value="">Any channel</option>
                    ${M().CHANNELS.map(s => `<option value="${s}">${s.toUpperCase()}</option>`).join('')}
                </select>
                <div class="cr-tagfilter" id="cr-tagfilter-anchor">
                    <button class="cr-select cr-tagfilter__btn" id="cr-tagfilter-btn" type="button">
                        <span id="cr-tagfilter-label">Tags</span>
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9"/></svg>
                    </button>
                    <div class="cr-tagfilter__menu" id="cr-tagfilter-menu" role="menu"></div>
                </div>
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
        if (r) r.innerHTML = `<div class="cr-loading"><span class="cr-spinner"></span> Loading contacts…</div>`;
    }

    function showTableError(msg) {
        const r = document.getElementById('cr-table-region');
        if (r) r.innerHTML = `<div class="cr-empty"><div class="cr-empty__icon">⚠️</div><p>${esc(msg || 'Failed to load contacts.')}</p></div>`;
    }

    /* ── table ─────────────────────────────────────────────────────────── */
    function renderTable(contacts, pagination, selectedId) {
        const r = document.getElementById('cr-table-region');
        if (!r) return;

        if (!contacts.length) {
            r.innerHTML = `<div class="cr-empty">
                <div class="cr-empty__icon">👥</div>
                <p class="cr-empty__title">No contacts found</p>
                <p class="cr-empty__sub">Try adjusting your filters, or add your first contact.</p>
            </div>`;
            return;
        }

        const rows = contacts.map(c => {
            const tags = (c.tags || []).slice(0, 3).map(t => tagChip(typeof t === 'string' ? t : t.name, typeof t === 'object' ? t.color : null, false)).join('');
            const extra = (c.tags || []).length > 3 ? `<span class="cr-tag-more">+${c.tags.length - 3}</span>` : '';
            return `<tr class="cr-row${selectedId === c.id ? ' cr-row--active' : ''}" data-id="${esc(c.id)}" tabindex="0">
                <td>
                    <div class="cr-cell-name">
                        <span class="cr-avatar" aria-hidden="true">${esc(initials(c.full_name))}</span>
                        <div class="cr-cell-name__text">
                            <span class="cr-cell-name__primary">${esc(c.full_name || '—')}</span>
                            <span class="cr-cell-name__secondary">${esc(c.title || c.contact_type || '')}</span>
                        </div>
                    </div>
                </td>
                <td><span class="cr-mono">${esc(c.email || '—')}</span></td>
                <td><span class="cr-mono">${esc(c.phone || '—')}</span></td>
                <td>${esc(c.company || '—')}</td>
                <td>${esc(c.tax_office || '—')}</td>
                <td>${statusBadge(c.status)}</td>
                <td><div class="cr-cell-tags">${tags}${extra || ''}</div></td>
                <td class="cr-cell-muted">${esc(fmtDate(c.last_contacted_at))}</td>
            </tr>`;
        }).join('');

        r.innerHTML = `
            <div class="cr-table-scroll">
                <table class="cr-table">
                    <thead>
                        <tr>
                            <th>Name</th><th>Email</th><th>Phone</th><th>Company</th>
                            <th>Tax office</th><th>Status</th><th>Tags</th><th>Last contacted</th>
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
                <span class="cr-pagination__info">Showing ${start}–${end} of ${total.toLocaleString()} contacts</span>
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
        const labelMap = { status: 'Status', contact_type: 'Type', channel: 'Channel', state: 'State', tax_office: 'Tax office' };
        Object.entries(labelMap).forEach(([k, lbl]) => {
            if (filters[k]) chips.push(`<span class="cr-fchip">${lbl}: <b>${esc(filters[k])}</b><button data-clear-filter="${k}" aria-label="Clear">&times;</button></span>`);
        });
        (filters.tags || []).forEach(t => {
            chips.push(`<span class="cr-fchip">Tag: <b>${esc(t)}</b><button data-clear-tag="${esc(t)}" aria-label="Clear">&times;</button></span>`);
        });
        wrap.innerHTML = chips.join('');
        wrap.style.display = chips.length ? 'flex' : 'none';
    }

    function renderTagFilterMenu(tags, selected) {
        const menu = document.getElementById('cr-tagfilter-menu');
        if (!menu) return;
        if (!tags.length) {
            menu.innerHTML = `<div class="cr-tagfilter__empty">No tags yet</div>`;
            return;
        }
        menu.innerHTML = tags.map(t => {
            const on = selected.includes(t.name);
            return `<label class="cr-tagfilter__item">
                <input type="checkbox" data-tagopt="${esc(t.name)}" ${on ? 'checked' : ''}>
                <span class="cr-tag__dot" style="background:${esc(t.color || '#6b7280')}"></span>
                <span class="cr-tagfilter__name">${esc(t.name)}</span>
                <span class="cr-tagfilter__count">${t.usage_count != null ? t.usage_count : ''}</span>
            </label>`;
        }).join('');
    }

    function updateTagFilterLabel(count) {
        const el = document.getElementById('cr-tagfilter-label');
        if (el) el.textContent = count ? `Tags (${count})` : 'Tags';
    }

    function toggleTagFilterMenu(force) {
        const menu = document.getElementById('cr-tagfilter-menu');
        if (!menu) return;
        const open = force != null ? force : !menu.classList.contains('open');
        menu.classList.toggle('open', open);
    }

    function setClearVisible(v) {
        const b = document.getElementById('cr-clear-filters');
        if (b) b.style.display = v ? 'inline-flex' : 'none';
    }

    /* ── contact form (shared by create + edit) ───────────────────────── */
    function contactFormHtml(c) {
        c = c || {};
        const opt = (arr, val) => arr.map(o => `<option value="${o}"${val === o ? ' selected' : ''}>${o[0].toUpperCase() + o.slice(1)}</option>`).join('');
        return `
        <div class="cr-form-grid">
            <div class="cr-field cr-field--full">
                <label class="cr-label">Full name <span class="cr-req">*</span></label>
                <input class="cr-input" name="full_name" value="${esc(c.full_name)}" placeholder="Jane Doe">
            </div>
            <div class="cr-field">
                <label class="cr-label">Email</label>
                <input class="cr-input" name="email" type="email" value="${esc(c.email)}" placeholder="jane@example.com">
            </div>
            <div class="cr-field">
                <label class="cr-label">Phone</label>
                <input class="cr-input" name="phone" value="${esc(c.phone)}" placeholder="+234…">
            </div>
            <div class="cr-field">
                <label class="cr-label">TIN</label>
                <input class="cr-input" name="tin" value="${esc(c.tin)}" placeholder="Tax ID number">
            </div>
            <div class="cr-field">
                <label class="cr-label">Company</label>
                <input class="cr-input" name="company" value="${esc(c.company)}">
            </div>
            <div class="cr-field">
                <label class="cr-label">Title</label>
                <input class="cr-input" name="title" value="${esc(c.title)}">
            </div>
            <div class="cr-field">
                <label class="cr-label">Tax office</label>
                <input class="cr-input" name="tax_office" value="${esc(c.tax_office)}">
            </div>
            <div class="cr-field">
                <label class="cr-label">State</label>
                <input class="cr-input" name="state" value="${esc(c.state)}">
            </div>
            <div class="cr-field">
                <label class="cr-label">Contact type</label>
                <select class="cr-input" name="contact_type">
                    <option value="">—</option>
                    ${opt(M().CONTACT_TYPES, c.contact_type)}
                </select>
            </div>
            <div class="cr-field">
                <label class="cr-label">Status</label>
                <select class="cr-input" name="status">
                    ${opt(M().STATUSES, c.status || 'active')}
                </select>
            </div>
            <div class="cr-field">
                <label class="cr-label">Preferred channel</label>
                <select class="cr-input" name="preferred_channel">
                    <option value="">—</option>
                    ${M().CHANNELS.map(o => `<option value="${o}"${c.preferred_channel === o ? ' selected' : ''}>${o.toUpperCase()}</option>`).join('')}
                </select>
            </div>
            <div class="cr-field cr-field--full">
                <label class="cr-label">Address</label>
                <input class="cr-input" name="address" value="${esc(c.address)}">
            </div>
            <div class="cr-field cr-field--full">
                <label class="cr-label">Summary</label>
                <textarea class="cr-input cr-textarea" name="summary" rows="2" placeholder="Short note about this contact…">${esc(c.summary)}</textarea>
            </div>
        </div>`;
    }

    function openContactModal(mode, contact) {
        document.getElementById('cr-modal-title').textContent = mode === 'edit' ? 'Edit Contact' : 'New Contact';
        document.getElementById('cr-modal-body').innerHTML = contactFormHtml(contact);
        document.getElementById('cr-modal-save').textContent = mode === 'edit' ? 'Save Changes' : 'Create Contact';
        _show('cr-contact-modal', 'cr-modal-backdrop');
    }

    function closeContactModal() { _hide('cr-contact-modal', 'cr-modal-backdrop'); }

    function readContactForm() {
        const body = document.getElementById('cr-modal-body');
        const data = {};
        body.querySelectorAll('[name]').forEach(el => {
            const v = el.value.trim();
            if (v !== '') data[el.name] = v;
        });
        return data;
    }

    /* ── import modal ──────────────────────────────────────────────────── */
    function openImportModal() {
        document.getElementById('cr-import-body').innerHTML = `
            <p class="cr-hint">Paste contacts below — one per line. Either include a header row with known field
            names (<code>full_name, email, phone, tin, company, tax_office, state, contact_type, status</code>)
            or paste plain <code>full_name, email, phone</code> rows.</p>
            <textarea class="cr-input cr-textarea" id="cr-import-text" rows="10"
                placeholder="full_name,email,phone&#10;Jane Doe,jane@example.com,+2348012345678&#10;John Smith,john@example.com,+2348087654321"></textarea>
            <div class="cr-import-preview" id="cr-import-preview"></div>`;
        document.getElementById('cr-import-run').disabled = true;
        _show('cr-import-modal', 'cr-import-backdrop');
    }

    function renderImportPreview(rows) {
        const wrap = document.getElementById('cr-import-preview');
        if (!wrap) return;
        if (!rows.length) { wrap.innerHTML = ''; document.getElementById('cr-import-run').disabled = true; return; }
        document.getElementById('cr-import-run').disabled = false;
        const head = rows.slice(0, 5).map(r =>
            `<tr><td>${esc(r.full_name || '—')}</td><td>${esc(r.email || '—')}</td><td>${esc(r.phone || '—')}</td></tr>`
        ).join('');
        wrap.innerHTML = `
            <div class="cr-import-preview__head">${rows.length} contact(s) detected${rows.length > 5 ? ' — showing first 5' : ''}</div>
            <table class="cr-mini-table"><thead><tr><th>Name</th><th>Email</th><th>Phone</th></tr></thead><tbody>${head}</tbody></table>`;
    }

    function closeImportModal() { _hide('cr-import-modal', 'cr-import-backdrop'); }
    function getImportText() { const t = document.getElementById('cr-import-text'); return t ? t.value : ''; }

    /* ── detail drawer ─────────────────────────────────────────────────── */
    function openDrawer() { _show('cr-drawer', 'cr-drawer-backdrop'); document.getElementById('cr-drawer').classList.add('cr-drawer--open'); }
    function closeDrawer() { _hide('cr-drawer', 'cr-drawer-backdrop'); document.getElementById('cr-drawer').classList.remove('cr-drawer--open'); }

    function drawerLoading() {
        const el = document.getElementById('cr-drawer-inner');
        if (el) el.innerHTML = `<div class="cr-loading"><span class="cr-spinner"></span> Loading…</div>`;
    }

    function renderDrawer(c) {
        const el = document.getElementById('cr-drawer-inner');
        if (!el) return;
        const field = (lbl, val, mono) => `
            <div class="cr-detail-row">
                <span class="cr-detail-row__label">${esc(lbl)}</span>
                <span class="cr-detail-row__val${mono ? ' cr-mono' : ''}">${val || '—'}</span>
            </div>`;
        el.innerHTML = `
        <div class="cr-drawer__head">
            <div class="cr-drawer__id">
                <span class="cr-avatar cr-avatar--lg" aria-hidden="true">${esc(initials(c.full_name))}</span>
                <div>
                    <h2 class="cr-drawer__name" id="cr-drawer-title">${esc(c.full_name || '—')}</h2>
                    <p class="cr-drawer__meta">${channelIcon(c.preferred_channel)} ${esc(c.contact_type || 'contact')} · ${statusBadge(c.status)}</p>
                </div>
            </div>
            <button class="cr-icon-btn" id="cr-drawer-close" aria-label="Close">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
            </button>
        </div>

        <div class="cr-drawer__actions">
            <button class="cr-btn cr-btn--ghost cr-btn--sm" id="cr-drawer-edit">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
                Edit
            </button>
            <button class="cr-btn cr-btn--ghost cr-btn--sm cr-btn--danger" id="cr-drawer-delete">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                Delete
            </button>
        </div>

        <div class="cr-tabs" id="cr-drawer-tabs">
            <button class="cr-tab active" data-tab="details">Details</button>
            <button class="cr-tab" data-tab="notes">Notes</button>
            <button class="cr-tab" data-tab="activity">Activity</button>
        </div>

        <div class="cr-tabpanel active" data-panel="details">
            <div class="cr-detail-tags-block">
                <span class="cr-detail-row__label">Tags</span>
                <div class="cr-cell-tags">${(c.tags || []).length ? (c.tags).map(t => tagChip(typeof t === 'string' ? t : t.name, typeof t === 'object' ? t.color : null, false)).join('') : '<span class="cr-detail-row__val">—</span>'}</div>
            </div>
            ${field('Email', esc(c.email), true)}
            ${field('Phone', esc(c.phone), true)}
            ${field('TIN', esc(c.tin), true)}
            ${field('Company', esc(c.company))}
            ${field('Title', esc(c.title))}
            ${field('Tax office', esc(c.tax_office))}
            ${field('State', esc(c.state))}
            ${field('Address', esc(c.address))}
            ${field('Preferred channel', esc((c.preferred_channel || '').toUpperCase()))}
            ${field('Source', esc(c.source))}
            ${field('Last contacted', esc(fmtDateTime(c.last_contacted_at)))}
            ${field('Created by', esc(c.created_by))}
            ${c.summary ? `<div class="cr-detail-summary"><span class="cr-detail-row__label">Summary</span><p>${esc(c.summary)}</p></div>` : ''}
        </div>

        <div class="cr-tabpanel" data-panel="notes">
            <div class="cr-note-compose">
                <textarea class="cr-input cr-textarea" id="cr-note-input" rows="2" placeholder="Add a note…"></textarea>
                <div class="cr-note-compose__row">
                    <label class="cr-check"><input type="checkbox" id="cr-note-pin"> Pin to top</label>
                    <button class="cr-btn cr-btn--primary cr-btn--sm" id="cr-note-add">Add note</button>
                </div>
            </div>
            <div id="cr-notes-list" class="cr-notes-list"><div class="cr-loading"><span class="cr-spinner"></span> Loading notes…</div></div>
        </div>

        <div class="cr-tabpanel" data-panel="activity">
            <div id="cr-activity-list" class="cr-activity-list"><div class="cr-loading"><span class="cr-spinner"></span> Loading activity…</div></div>
        </div>`;
    }

    function renderNotes(notes) {
        const wrap = document.getElementById('cr-notes-list');
        if (!wrap) return;
        if (!notes.length) { wrap.innerHTML = `<div class="cr-empty cr-empty--sm"><p>No notes yet.</p></div>`; return; }
        const sorted = [...notes].sort((a, b) => (b.pinned - a.pinned) || (new Date(b.created_at) - new Date(a.created_at)));
        wrap.innerHTML = sorted.map(n => `
            <div class="cr-note${n.pinned ? ' cr-note--pinned' : ''}">
                ${n.pinned ? '<span class="cr-note__pin" title="Pinned">📌</span>' : ''}
                <div class="cr-note__body">${esc(n.body)}</div>
                <div class="cr-note__foot">
                    <span>${esc(n.author_tag || 'agent')} · ${esc(relTime(n.created_at))}</span>
                    <button class="cr-note__del" data-del-note="${esc(n.id)}" aria-label="Delete note">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/></svg>
                    </button>
                </div>
            </div>`).join('');
    }

    function renderActivity(items) {
        const wrap = document.getElementById('cr-activity-list');
        if (!wrap) return;
        if (!items.length) { wrap.innerHTML = `<div class="cr-empty cr-empty--sm"><p>No activity recorded.</p></div>`; return; }
        const iconFor = (type) => {
            const t = (type || '').toLowerCase();
            if (t.includes('email'))   return '📧';
            if (t.includes('sms'))     return '📱';
            if (t.includes('rcs'))     return '💬';
            if (t.includes('call'))    return '📞';
            if (t.includes('ticket'))  return '🎫';
            if (t.includes('note'))    return '📝';
            if (t.includes('tag'))     return '🏷️';
            if (t.includes('create'))  return '✨';
            if (t.includes('update'))  return '✏️';
            return '•';
        };
        const sorted = [...items].sort((a, b) => new Date(b.occurred_at) - new Date(a.occurred_at));
        wrap.innerHTML = `<div class="cr-timeline">${sorted.map(a => `
            <div class="cr-timeline__item">
                <span class="cr-timeline__icon" aria-hidden="true">${iconFor(a.type)}</span>
                <div class="cr-timeline__body">
                    <div class="cr-timeline__title">${esc(a.title || a.type || 'Activity')}${a.channel ? ` <span class="cr-timeline__chan">${esc(a.channel)}</span>` : ''}</div>
                    ${a.description ? `<div class="cr-timeline__desc">${esc(a.description)}</div>` : ''}
                    <div class="cr-timeline__meta">${esc(a.actor_tag || 'system')} · ${esc(fmtDateTime(a.occurred_at))}</div>
                </div>
            </div>`).join('')}</div>`;
    }

    function switchTab(name) {
        document.querySelectorAll('#cr-drawer-tabs .cr-tab').forEach(t => t.classList.toggle('active', t.dataset.tab === name));
        document.querySelectorAll('#cr-drawer-inner .cr-tabpanel').forEach(p => p.classList.toggle('active', p.dataset.panel === name));
    }

    /* ── generic show/hide ─────────────────────────────────────────────── */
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
        renderShell, showTableLoading, showTableError,
        renderTable, renderActiveFilters, renderTagFilterMenu, updateTagFilterLabel,
        toggleTagFilterMenu, setClearVisible,
        openContactModal, closeContactModal, readContactForm,
        openImportModal, renderImportPreview, closeImportModal, getImportText,
        openDrawer, closeDrawer, drawerLoading, renderDrawer, renderNotes, renderActivity, switchTab,
    };
})();

window.ContactsView = ContactsView;
