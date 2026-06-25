/* ============================================================
   past-emails/js/view.js — E-mailing Client
   Pure DOM rendering — zero business logic.
   ============================================================ */
'use strict';

const PastEmailsView = (() => {

    // ── SVG Icons ─────────────────────────────────────────────────────
    const I = {
        send:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/></svg>`,
        check:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6L9 17l-5-5"/></svg>`,
        bounce:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><circle cx="12" cy="16" r="0.5" fill="currentColor"/></svg>`,
        fail:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>`,
        eye:     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>`,
        click:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M9 3H5a2 2 0 00-2 2v4m6-6h10a2 2 0 012 2v4M9 3v18m0 0h10a2 2 0 002-2v-4M9 21H5a2 2 0 01-2-2v-4m0 0h18"/></svg>`,
        log:     `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 00-2 2v16a2 2 0 002 2h12a2 2 0 002-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/></svg>`,
        group:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>`,
        export:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>`,
        attach:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48"/></svg>`,
        chevron: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 18 15 12 9 6"/></svg>`,
        sort:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><polyline points="19 12 12 19 5 12"/></svg>`,
        prev:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 18 9 12 15 6"/></svg>`,
        next:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 18 15 12 9 6"/></svg>`,
        filter:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><polygon points="22 3 2 3 10 12.46 10 19 14 21 14 12.46 22 3"/></svg>`,
    };

    function _esc(s) {
        if (s == null) return '—';
        return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
    }

    function _fmt(n) {
        if (n == null) return '—';
        return Number(n).toLocaleString();
    }

    function _pct(num, den) {
        if (!den) return '0%';
        return (num / den * 100).toFixed(1) + '%';
    }

    function _fmtDate(ts) {
        if (!ts) return '—';
        try {
            const d = new Date(ts);
            return d.toLocaleDateString('en-GB', { day:'2-digit', month:'short', year:'numeric' })
                + ' ' + d.toLocaleTimeString('en-GB', { hour:'2-digit', minute:'2-digit', second:'2-digit' });
        } catch { return ts; }
    }

    function _badge(status) {
        const labels = { sent:'Sent', delivered:'Delivered', bounced:'Bounced', failed:'Failed', viewed:'Viewed', clicked:'Clicked', deferred:'Deferred' };
        const lbl = labels[status] || status;
        return `<span class="pe-badge pe-badge--${status}"><span class="pe-badge__dot"></span>${lbl}</span>`;
    }

    function _boolBadge(val) {
        return val
            ? `<span class="pe-badge pe-badge--yes"><span class="pe-badge__dot"></span>Yes</span>`
            : `<span class="pe-badge pe-badge--no"><span class="pe-badge__dot"></span>No</span>`;
    }

    // ── Page scaffold ──────────────────────────────────────────────────
    function renderPage() {
        const app = document.getElementById('app');
        if (!app) return;
        app.innerHTML = `
<div class="pe-page">

  <!-- Page header -->
  <div class="pe-page-header">
    <div class="ms-container">
      <div class="pe-page-header__inner">
        <div class="pe-page-header__left">
          <span class="pe-eyebrow">E-mailing Client</span>
          <h1>Past Emails</h1>
          <p>Full delivery log, grouped view, and performance analytics</p>
        </div>
        <div class="pe-page-header__right">
          <div class="pe-view-tabs" id="pe-view-tabs">
            <button class="pe-view-tab active" data-view="logs">
              ${I.log} Delivery Logs
            </button>
            <button class="pe-view-tab" data-view="groups">
              ${I.group} By Subject
            </button>
          </div>
          <button class="pe-btn" id="pe-export-btn">${I.export} Export CSV</button>
        </div>
      </div>
    </div>
  </div>

  <!-- Summary strip -->
  <div class="pe-summary" id="pe-summary">
    <div class="ms-container">
      <div class="pe-summary-grid" id="pe-summary-grid">
        ${_summarySkeletons()}
      </div>
    </div>
  </div>

  <!-- Filters -->
  <div class="pe-filters-bar" id="pe-filters-bar">
    <div class="ms-container">
      <div class="pe-filters-row">
        <div class="pe-filter-group">
          <span class="pe-filter-label">From</span>
          <input class="pe-input" type="text" id="pe-filter-from" placeholder="from@address.com" autocomplete="off">
        </div>
        <div class="pe-filter-group">
          <span class="pe-filter-label">To</span>
          <input class="pe-input" type="text" id="pe-filter-to" placeholder="recipient@address.com" autocomplete="off">
        </div>
        <div class="pe-filter-group">
          <span class="pe-filter-label">Subject</span>
          <input class="pe-input" type="text" id="pe-filter-subject" placeholder="contains…" autocomplete="off">
        </div>
        <div class="pe-filter-group" style="max-width:140px;">
          <span class="pe-filter-label">Status</span>
          <select class="pe-select" id="pe-filter-status">
            <option value="">All</option>
            <option value="sent">Sent</option>
            <option value="delivered">Delivered</option>
            <option value="bounced">Bounced</option>
            <option value="failed">Failed</option>
            <option value="viewed">Viewed</option>
            <option value="clicked">Clicked</option>
            <option value="deferred">Deferred</option>
          </select>
        </div>
        <div class="pe-filter-group" style="max-width:140px;">
          <span class="pe-filter-label">Attachment</span>
          <select class="pe-select" id="pe-filter-attachment">
            <option value="">Any</option>
            <option value="true">Yes</option>
            <option value="false">No</option>
          </select>
        </div>
        <div class="pe-filter-group" style="max-width:140px;">
          <span class="pe-filter-label">From Date</span>
          <input class="pe-input" type="date" id="pe-filter-date-from">
        </div>
        <div class="pe-filter-group" style="max-width:140px;">
          <span class="pe-filter-label">To Date</span>
          <input class="pe-input" type="date" id="pe-filter-date-to">
        </div>
        <div class="pe-filter-group" style="max-width:150px;">
          <span class="pe-filter-label">Office</span>
          <select class="pe-select" id="pe-filter-office">
            <option value="">All Offices</option>
          </select>
        </div>
        <div class="pe-filters-actions">
          <button class="pe-filter-clear" id="pe-filter-clear">Clear</button>
        </div>
      </div>
    </div>
  </div>

  <!-- Main content -->
  <div class="pe-content">
    <div class="ms-container">
      <div class="pe-section-head">
        <span class="pe-section-label" id="pe-section-label">Delivery Logs</span>
        <div class="pe-section-line"></div>
        <span class="pe-section-count" id="pe-section-count"></span>
      </div>
      <div id="pe-main-content">
        <div class="pe-loading"><div class="pe-spinner"></div><span>Loading logs…</span></div>
      </div>
    </div>
  </div>

</div>`;
    }

    function _summarySkeletons() {
        return Array.from({ length: 6 }, (_, i) => `
            <div class="pe-stat-card" style="animation:peUp 0.3s ease ${i * 0.04}s both">
                <div style="height:10px;width:50%;background:var(--bg-tertiary);border-radius:4px;margin-bottom:8px;"></div>
                <div style="height:24px;width:70%;background:var(--bg-tertiary);border-radius:4px;"></div>
            </div>`).join('');
    }

    // ── Summary strip ──────────────────────────────────────────────────
    function renderSummary(s) {
        const total = s.sent || 1;
        const cards = [
            { key:'sent',      label:'Sent',      icon: I.send,   val: s.sent,      rate: null, cls:'sent' },
            { key:'delivered', label:'Delivered', icon: I.check,  val: s.delivered, rate: _pct(s.delivered, total), cls:'delivered' },
            { key:'bounced',   label:'Bounced',   icon: I.bounce, val: s.bounced,   rate: _pct(s.bounced, total),   cls:'bounced' },
            { key:'failed',    label:'Failed',    icon: I.fail,   val: s.failed,    rate: _pct(s.failed, total),    cls:'failed' },
            { key:'viewed',    label:'Viewed',    icon: I.eye,    val: s.viewed,    rate: _pct(s.viewed, total),    cls:'viewed' },
            { key:'clicked',   label:'Clicked',   icon: I.click,  val: s.clicked,   rate: _pct(s.clicked, total),   cls:'clicked' },
        ];
        document.getElementById('pe-summary-grid').innerHTML = cards.map((c, i) => `
            <div class="pe-stat-card pe-stat-card--${c.cls}" style="animation:peUp 0.3s ease ${i * 0.04}s both">
                <div class="pe-stat-badge">${c.icon} ${c.label}</div>
                <div class="pe-stat-value">${_fmt(c.val)}</div>
                ${c.rate ? `<div class="pe-stat-rate"><span>${c.rate}</span> of sent</div>` : '<div class="pe-stat-rate">total dispatched</div>'}
            </div>`).join('');
    }

    // ── Logs table ─────────────────────────────────────────────────────
    function renderLogs(rows, model) {
        const M = model;
        const cols = [
            { key: 'email_id',        label: 'Email ID' },
            { key: 'timestamp',       label: 'Sent At' },
            { key: 'from_address',    label: 'From' },
            { key: 'to_address',      label: 'To' },
            { key: 'subject',         label: 'Subject' },
            { key: 'status',          label: 'Status' },
            { key: 'delivered',       label: 'Delivered' },
            { key: 'has_attachment',  label: 'Attach.' },
            { key: 'smtp_code',       label: 'SMTP' },
        ];

        const sortCol = M.getSortCol();
        const sortDir = M.getSortDir();

        const thead = cols.map(c => {
            const sorted = sortCol === c.key ? 'sorted' : '';
            const arrow  = sortCol === c.key ? (sortDir === 'asc' ? '↑' : '↓') : '';
            return `<th class="${sorted}" data-sort="${c.key}">${c.label}<span class="sort-icon">${arrow}</span></th>`;
        }).join('');

        const tbody = rows.length ? rows.map(log => `
            <tr data-log-id="${_esc(log.email_id)}">
                <td class="mono">${_esc(log.email_id)}</td>
                <td class="mono">${_fmtDate(log.timestamp)}</td>
                <td class="email-cell mono">${_esc(log.from_address)}</td>
                <td class="email-cell mono">${_esc(log.to_address)}</td>
                <td class="subject-cell">${_esc(log.subject)}</td>
                <td>${_badge(log.status)}</td>
                <td>${_boolBadge(log.delivered)}</td>
                <td>${_boolBadge(log.has_attachment)}</td>
                <td class="mono">${log.smtp_code || '—'}</td>
            </tr>`).join('')
            : `<tr><td colspan="9" style="text-align:center;padding:3rem;color:var(--text-muted);font-style:italic;">No logs match the current filters</td></tr>`;

        document.getElementById('pe-main-content').innerHTML = `
            <div class="pe-logs-wrap">
                <div class="pe-logs-table-wrap">
                    <table class="pe-logs-table" id="pe-logs-table">
                        <thead><tr>${thead}</tr></thead>
                        <tbody>${tbody}</tbody>
                    </table>
                </div>
                ${_renderPagination(M)}
            </div>`;
    }

    function _renderPagination(M) {
        const cur   = M.getCurrentPage();
        const total = M.getTotalPages();
        const count = M.getTotalFiltered();
        const ps    = M.PAGE_SIZE;
        const start = (cur - 1) * ps + 1;
        const end   = Math.min(cur * ps, count);

        // Page numbers to show
        const pages = [];
        if (total <= 7) {
            for (let i = 1; i <= total; i++) pages.push(i);
        } else {
            pages.push(1);
            if (cur > 3) pages.push('…');
            for (let i = Math.max(2, cur - 1); i <= Math.min(total - 1, cur + 1); i++) pages.push(i);
            if (cur < total - 2) pages.push('…');
            pages.push(total);
        }

        const btns = pages.map(p =>
            p === '…'
                ? `<span class="pe-page-ellipsis">…</span>`
                : `<button class="pe-page-btn ${p === cur ? 'active' : ''}" data-page="${p}">${p}</button>`
        ).join('');

        return `
            <div class="pe-pagination">
                <span class="pe-pagination__info">Showing ${count ? start : 0}–${end} of ${_fmt(count)} entries</span>
                <div class="pe-pagination__controls">
                    <button class="pe-page-btn" data-page="${cur - 1}" ${cur === 1 ? 'disabled' : ''}>${I.prev}</button>
                    ${btns}
                    <button class="pe-page-btn" data-page="${cur + 1}" ${cur === total ? 'disabled' : ''}>${I.next}</button>
                </div>
            </div>`;
    }

    function updatePagination(M) {
        // Re-render just pagination inside existing wrapper
        const wrap = document.querySelector('.pe-logs-wrap');
        if (!wrap) return;
        const existing = wrap.querySelector('.pe-pagination');
        if (existing) existing.outerHTML = _renderPagination(M);
    }

    // ── Groups view ────────────────────────────────────────────────────
    function renderGroups(groups) {
        if (!groups.length) {
            document.getElementById('pe-main-content').innerHTML = `
                <div class="pe-empty">
                    ${I.group}
                    <p>No email groups match the current filters.</p>
                </div>`;
            return;
        }
        document.getElementById('pe-main-content').innerHTML = `
            <div class="pe-groups" id="pe-groups-list">
                ${groups.map((g, gi) => _renderGroup(g, gi)).join('')}
            </div>`;
    }

    function _renderGroup(g, gi) {
        const rate = g.sent ? _pct(g.delivered, g.sent) : '0%';
        const rows = g.logs.slice(0, 200).map(log => `
            <tr data-log-id="${_esc(log.email_id)}">
                <td class="mono">${_esc(log.email_id)}</td>
                <td class="mono">${_fmtDate(log.timestamp)}</td>
                <td class="email-cell mono">${_esc(log.to_address)}</td>
                <td>${_badge(log.status)}</td>
                <td>${_boolBadge(log.delivered)}</td>
                <td class="mono">${log.smtp_code || '—'}</td>
                <td>${log.error_reason ? _esc(log.error_reason) : '—'}</td>
            </tr>`).join('');

        return `
        <div class="pe-group-card" style="animation:peUp 0.3s ease ${gi * 0.03}s both">
            <div class="pe-group-header" data-group-idx="${gi}">
                <span class="pe-group-chevron">${I.chevron}</span>
                <span class="pe-group-subject">${_esc(g.subject)}</span>
                <div class="pe-group-meta">
                    <span class="pe-group-sender">${_esc(g.from_address)}</span>
                    <span class="pe-group-pill pe-group-pill--count">${_fmt(g.sent)} emails</span>
                    <span class="pe-group-pill pe-group-pill--rate">${rate} delivered</span>
                </div>
            </div>
            <div class="pe-group-body">
                <div class="pe-group-table-wrap">
                    <table class="pe-group-table">
                        <thead><tr>
                            <th>Email ID</th><th>Sent At</th><th>To</th>
                            <th>Status</th><th>Delivered</th><th>SMTP</th><th>Reason</th>
                        </tr></thead>
                        <tbody>${rows}</tbody>
                    </table>
                </div>
                ${g.logs.length > 200 ? `<div class="pe-group-footer">
                    <span class="pe-group-footer-text">Showing first 200 of ${_fmt(g.logs.length)} — use the Logs view for full data</span>
                    <button class="pe-btn pe-btn--sm" data-export-group="${gi}">${I.export} Export this group</button>
                </div>` : `<div class="pe-group-footer">
                    <span class="pe-group-footer-text">${_fmt(g.logs.length)} emails in this group</span>
                    <button class="pe-btn pe-btn--sm" data-export-group="${gi}">${I.export} Export CSV</button>
                </div>`}
            </div>
        </div>`;
    }

    // ── Section label ──────────────────────────────────────────────────
    function setSectionLabel(view, count) {
        const lbl = document.getElementById('pe-section-label');
        const cnt = document.getElementById('pe-section-count');
        if (lbl) lbl.textContent = view === 'logs' ? 'Delivery Logs' : 'Email Groups by Subject';
        if (cnt) cnt.textContent = view === 'logs' ? `${_fmt(count)} entries` : `${_fmt(count)} groups`;
    }

    // ── Log detail modal ───────────────────────────────────────────────
    function openLogModal(log) {
        document.getElementById('pe-modal-email-id').textContent = log.email_id || '';
        document.getElementById('pe-modal-title').textContent = 'Email Log Detail';

        const hasError = log.error_reason || log.smtp_code;

        document.getElementById('pe-modal-body').innerHTML = `
        <div class="pe-modal-grid">
            <div class="pe-modal-section">
                <div class="pe-modal-section__title">Addresses</div>
                ${_mrow('From',     log.from_address)}
                ${_mrow('Reply-To', log.reply_to || log.from_address)}
                ${_mrow('To',       log.to_address)}
            </div>
            <div class="pe-modal-section">
                <div class="pe-modal-section__title">Message</div>
                ${_mrow('Subject',    log.subject, true)}
                ${_mrow('Attachment', log.has_attachment ? 'Yes' : 'No')}
                ${_mrow('SMTP Code',  log.smtp_code || '—')}
            </div>
            <div class="pe-modal-section">
                <div class="pe-modal-section__title">Delivery Timeline</div>
                <div class="pe-modal-timeline">
                    ${_timelineItem('sent',      'Sent',      log.sent_at)}
                    ${log.delivered_at ? _timelineItem('delivered', 'Delivered', log.delivered_at) : ''}
                    ${log.viewed_at    ? _timelineItem('viewed',    'Viewed',    log.viewed_at)    : ''}
                    ${log.clicked_at   ? _timelineItem('clicked',   'Clicked',   log.clicked_at)   : ''}
                    ${log.bounced      ? _timelineItem('bounced',   'Bounced',   log.timestamp)     : ''}
                    ${log.failed       ? _timelineItem('failed',    'Failed',    log.timestamp)     : ''}
                </div>
            </div>
            <div class="pe-modal-section">
                <div class="pe-modal-section__title">Status</div>
                ${_mrow('Current Status', `<span style="display:inline">${_badge(log.status)}</span>`)}
                ${_mrow('Delivered',  log.delivered  ? 'Yes' : 'No')}
                ${_mrow('Bounced',    log.bounced    ? 'Yes' : 'No')}
                ${_mrow('Failed',     log.failed     ? 'Yes' : 'No')}
                ${_mrow('Viewed',     log.viewed     ? 'Yes' : 'No')}
                ${_mrow('Clicked',    log.clicked    ? 'Yes' : 'No')}
                ${hasError ? _mrow('Error', log.error_reason || '—', true) : ''}
            </div>
        </div>
        <div class="pe-modal-actions">
            <button class="pe-btn" id="pe-modal-export-btn">${I.export} Export this record</button>
        </div>`;

        document.getElementById('pe-modal-backdrop').classList.add('open');
        document.getElementById('pe-log-modal').classList.add('open');
        document.getElementById('pe-log-modal').setAttribute('aria-hidden', 'false');

        document.getElementById('pe-modal-export-btn').addEventListener('click', () => {
            PastEmailsModel.exportCSV([log]);
        });
    }

    function _mrow(key, val, normal) {
        return `<div class="pe-modal-row">
            <span class="pe-modal-row__key">${_esc(key)}</span>
            <span class="pe-modal-row__val${normal ? ' normal' : ''}">${val != null ? val : '—'}</span>
        </div>`;
    }

    function _timelineItem(status, label, ts) {
        return `<div class="pe-timeline-item">
            <div class="pe-timeline-dot pe-timeline-dot--${status}"></div>
            <span class="pe-timeline-label">${label}</span>
            <span class="pe-timeline-time">${_fmtDate(ts)}</span>
        </div>`;
    }

    function closeLogModal() {
        document.getElementById('pe-modal-backdrop').classList.remove('open');
        document.getElementById('pe-log-modal').classList.remove('open');
        document.getElementById('pe-log-modal').setAttribute('aria-hidden', 'true');
    }

    // ── Loading ────────────────────────────────────────────────────────
    function showLoading() {
        document.getElementById('pe-main-content').innerHTML =
            `<div class="pe-loading"><div class="pe-spinner"></div><span>Loading…</span></div>`;
    }

    return {
        renderPage,
        renderSummary,
        renderLogs,
        renderGroups,
        setSectionLabel,
        updatePagination,
        openLogModal,
        closeLogModal,
        showLoading,
        I,
    };
})();

window.PastEmailsView = PastEmailsView;