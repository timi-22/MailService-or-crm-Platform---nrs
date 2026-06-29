/* audit/js/view.js — NRS Campaign Tool audit log rendering layer */
'use strict';

const AuditView = (() => {
    const mount = () => document.getElementById('app');
    const { esc, fmtDateTime, truncate, badge, spinner, emptyState, errorState, pageSizeSelectHTML } = MSUI;

    // Map action strings to badge tones
    function _actionTone(action) {
        const a = String(action || '').toLowerCase();
        if (/delete|remove|revoke|ban/.test(a)) return 'bad';
        if (/create|add|send|launch/.test(a)) return 'good';
        if (/update|edit|change|set/.test(a)) return 'info';
        if (/login|auth|access/.test(a)) return 'accent';
        return 'muted';
    }

    function _actionBadge(action) {
        return badge(action || '—', _actionTone(action));
    }

    // Render the full page shell (called once on init)
    function renderShell(state) {
        const el = mount();
        if (!el) return;

        el.innerHTML = `
            <div class="ms-container ms-page">
                <div class="ms-page-head">
                    <div class="ms-page-head__left">
                        <span class="ms-eyebrow">NRS Campaign Tool</span>
                        <h1 class="ms-page-title">Audit Log</h1>
                        <p class="ms-page-sub">Read-only feed of system events. Admin access only.</p>
                    </div>
                    <div class="ms-page-head__actions">
                        <button class="ms-btn ms-btn--ghost" id="audit-export-btn" title="Exports currently loaded rows">
                            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                                <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>
                                <polyline points="7 10 12 15 17 10"/>
                                <line x1="12" y1="15" x2="12" y2="3"/>
                            </svg>
                            Export CSV
                        </button>
                    </div>
                </div>

                <div class="audit-toolbar">
                    <input
                        class="ms-input"
                        id="audit-filter-action"
                        type="search"
                        placeholder="Filter by action…"
                        value="${esc(state.filters.action)}"
                        aria-label="Filter by action"
                    >
                    <input
                        class="ms-input"
                        id="audit-filter-actor"
                        type="search"
                        placeholder="Filter by actor IR…"
                        value="${esc(state.filters.actor)}"
                        aria-label="Filter by actor IR"
                    >
                    ${pageSizeSelectHTML(state.limit, 'id="audit-limit-select" aria-label="Page size"')}
                </div>

                <div class="audit-body" id="audit-body">
                    ${spinner('Loading audit log…')}
                </div>

                <div class="audit-footer" id="audit-footer" style="display:none">
                    <span class="audit-count" id="audit-count"></span>
                    <button class="ms-btn ms-btn--ghost ms-btn--sm" id="audit-load-more" style="display:none">
                        Load more
                    </button>
                </div>
            </div>`;
    }

    // Render loading state inside the body slot
    function renderLoading() {
        const body = document.getElementById('audit-body');
        if (body) body.innerHTML = spinner('Loading…');
        _setFooterVisible(false);
    }

    // Render error state inside the body slot
    function renderError(msg) {
        const body = document.getElementById('audit-body');
        if (body) body.innerHTML = `<div class="ms-table-wrap">${errorState(msg, 'data-audit-retry')}</div>`;
        _setFooterVisible(false);
    }

    // Render a fresh table (replaces body content)
    function renderTable(rows) {
        const body = document.getElementById('audit-body');
        if (!body) return;
        if (!rows || !rows.length) {
            body.innerHTML = `<div class="ms-table-wrap">${emptyState('No audit events', 'Try adjusting the filters or check back later.')}</div>`;
            _setFooterVisible(false);
            return;
        }
        body.innerHTML = `
            <div class="ms-table-wrap">
                <table class="ms-table" id="audit-table">
                    <thead>
                        <tr>
                            <th>When</th>
                            <th>Actor</th>
                            <th>Action</th>
                            <th>Target</th>
                            <th>IP</th>
                            <th></th>
                        </tr>
                    </thead>
                    <tbody id="audit-tbody">
                        ${rows.map(_rowHTML).join('')}
                    </tbody>
                </table>
            </div>`;
    }

    // Append additional rows to existing tbody
    function appendRows(rows) {
        const tbody = document.getElementById('audit-tbody');
        if (!tbody || !rows || !rows.length) return;
        tbody.insertAdjacentHTML('beforeend', rows.map(_rowHTML).join(''));
    }

    function _rowHTML(log) {
        const hasMeta = log.meta != null && log.meta !== '';
        return `
            <tr data-log-id="${esc(log.id)}">
                <td class="ms-mono">${esc(fmtDateTime(log.at))}</td>
                <td>
                    <div class="audit-actor__tag">${esc(log.actor_tag || '—')}</div>
                    <div class="audit-actor__ir ms-mono">${esc(log.actor_ir || '')}</div>
                </td>
                <td>${_actionBadge(log.action)}</td>
                <td><div class="audit-target" title="${esc(log.target || '')}">${esc(truncate(log.target || '—', 48))}</div></td>
                <td class="ms-mono">${esc(log.ip || '—')}</td>
                <td>
                    ${hasMeta
                ? `<button class="ms-btn ms-btn--ghost ms-btn--sm" data-audit-meta data-log-id="${esc(log.id)}">Details</button>`
                : ''}
                </td>
            </tr>`;
    }

    // Update footer visibility, count label, and load-more button
    function updateFooter(loadedCount, hasMore) {
        _setFooterVisible(true);
        const countEl = document.getElementById('audit-count');
        if (countEl) countEl.textContent = loadedCount + ' loaded';
        const moreBtn = document.getElementById('audit-load-more');
        if (moreBtn) moreBtn.style.display = hasMore ? '' : 'none';
    }

    function setLoadMoreBusy(busy) {
        const btn = document.getElementById('audit-load-more');
        if (!btn) return;
        btn.disabled = busy;
        btn.textContent = busy ? 'Loading…' : 'Load more';
    }

    function _setFooterVisible(visible) {
        const footer = document.getElementById('audit-footer');
        if (footer) footer.style.display = visible ? '' : 'none';
    }

    // _prettyMeta renders the meta column for display: a JSON string/object is
    // pretty-printed; anything else (e.g. "POST /api/v1/…") is shown verbatim.
    function _prettyMeta(meta) {
        if (meta == null || meta === '') return '';
        if (typeof meta === 'object') {
            try { return JSON.stringify(meta, null, 2); } catch (_) { return String(meta); }
        }
        const s = String(meta);
        const t = s.trim();
        if (t && (t[0] === '{' || t[0] === '[')) {
            try { return JSON.stringify(JSON.parse(t), null, 2); } catch (_) { /* not JSON */ }
        }
        return s;
    }

    function _dlRow(label, valueHTML) {
        return `<dt>${esc(label)}</dt><dd>${valueHTML}</dd>`;
    }

    // Open the detail modal for a given log row (pass the raw log object). Shows the
    // ENTIRE audit row — every column the backend sends — not just meta.
    function openDetailModal(log) {
        const mono = s => `<span class="ms-mono">${esc(s)}</span>`;
        const rows = [
            _dlRow('When', esc(fmtDateTime(log.at))),
            _dlRow('Action', _actionBadge(log.action)),
            _dlRow('Actor', esc(log.actor_tag || '—')),
            _dlRow('Actor IR', log.actor_ir ? mono(log.actor_ir) : '—'),
            _dlRow('Actor ID', mono(log.actor_id || 'system')),
            _dlRow('Target', log.target ? mono(log.target) : '—'),
            _dlRow('IP', log.ip ? mono(log.ip) : '—'),
            _dlRow('Event ID', mono(log.id || '—')),
            _dlRow('Recorded', esc(fmtDateTime(log.created_at))),
        ].join('');

        const metaPretty = _prettyMeta(log.meta);
        const metaBlock = metaPretty
            ? `<div class="audit-detail-meta">
                 <div class="audit-detail-meta__label">Meta</div>
                 <pre class="audit-meta-pre">${esc(metaPretty)}</pre>
               </div>`
            : '';

        MSUI.modal.open({
            title: 'Audit event — ' + esc(log.action || log.id),
            body: `<dl class="ms-dl audit-detail-dl">${rows}</dl>${metaBlock}`,
            size: 'lg',
        });
    }

    return {
        renderShell,
        renderLoading,
        renderError,
        renderTable,
        appendRows,
        updateFooter,
        setLoadMoreBusy,
        openDetailModal,
    };
})();

window.AuditView = AuditView;
