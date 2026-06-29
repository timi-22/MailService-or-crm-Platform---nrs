/* past-campaigns/js/view.js — NRS Campaign Tool past-campaigns rendering layer */
'use strict';

const PastView = (() => {
    const mount = () => document.getElementById('app');
    const { esc, fmtDateTime, fmtNum, truncate, statusBadge } = MSUI;

    /* ── Static selects ─────────────────────────────────────────────────── */
    const CHANNELS = ['email', 'sms', 'rcs'];
    const STATUSES = ['queued', 'sending', 'sent', 'delivered', 'clicked', 'failed', 'bounced'];

    const CHANNEL = {
        email: { label: 'Email', tone: 'info' },
        sms:   { label: 'SMS',   tone: 'accent' },
        rcs:   { label: 'RCS',   tone: 'muted' },
    };
    function channelBadge(ch) {
        const c = CHANNEL[String(ch || '').toLowerCase()] || { label: ch || '—', tone: 'muted' };
        return `<span class="ms-badge ms-badge--${c.tone}">${esc(c.label)}</span>`;
    }

    function _optionList(values, current, placeholder) {
        const head = `<option value="">${esc(placeholder)}</option>`;
        const body = (values || []).map(v => {
            const val = typeof v === 'string' ? v : v.value;
            const lbl = typeof v === 'string' ? v : v.label;
            return `<option value="${esc(val)}"${String(val) === String(current || '') ? ' selected' : ''}>${esc(lbl)}</option>`;
        }).join('');
        return head + body;
    }

    /* ── Page scaffold (rendered once) ──────────────────────────────────── */
    function renderShell(activeTab) {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
            <div class="ms-container ms-page">
                <div class="ms-page-head">
                    <div class="ms-page-head__left">
                        <span class="ms-eyebrow">NRS Campaign Tool</span>
                        <h1 class="ms-page-title">Past Campaigns</h1>
                        <p class="ms-page-sub">Browse, filter and inspect every send — exactly as delivered.</p>
                    </div>
                    <div class="ms-page-head__actions">
                        <div class="ms-tabs" role="tablist">
                            <button class="ms-tab${activeTab === 'list' ? ' is-active' : ''}" data-tab="list" role="tab">List</button>
                            <button class="ms-tab${activeTab === 'tags' ? ' is-active' : ''}" data-tab="tags" role="tab">Group by tag</button>
                        </div>
                    </div>
                </div>
                <div id="pc-panel"></div>
            </div>`;
    }

    function panel() { return document.getElementById('pc-panel'); }

    /* ════════════════════════════ LIST TAB ═══════════════════════════════ */

    function renderListLayout(state, options) {
        const p = panel();
        if (!p) return;
        const f = state.filters;
        const actorVals = (options.actors || []).map(a => ({ value: a.ir_no, label: a.name ? `${a.name} (${a.ir_no})` : a.ir_no }));
        // SMS/RCS are hidden from non-admins — regular users only filter Email.
        const channelVals = (state.isAdmin ? CHANNELS : ['email']).map(c => ({ value: c, label: (CHANNEL[c] || { label: c }).label }));

        p.innerHTML = `
            <div class="ms-toolbar">
                <div class="ms-search">
                    <svg class="ms-search__icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
                    <input type="search" class="ms-input" id="pc-search" placeholder="Search subject, tag, email or serial…" value="${esc(f.search || '')}" autocomplete="off">
                </div>
                <select class="ms-select" id="pc-f-actor" aria-label="Actor">${_optionList(actorVals, f.actor, 'All actors')}</select>
                <select class="ms-select" id="pc-f-tag" aria-label="Tag">${_optionList(options.tags, f.campaign_tag, 'All tags')}</select>
                <select class="ms-select" id="pc-f-channel" aria-label="Channel">${_optionList(channelVals, f.channel, 'All channels')}</select>
                <select class="ms-select" id="pc-f-sender" aria-label="Sender">${_optionList(options.senders, f.sender, 'All senders')}</select>
                <select class="ms-select" id="pc-f-status" aria-label="Status">${_optionList(STATUSES.map(s => ({ value: s, label: s.charAt(0).toUpperCase() + s.slice(1) })), f.status, 'All statuses')}</select>
                <input type="text" class="ms-input pc-provider" id="pc-f-provider" placeholder="Provider" value="${esc(f.provider || '')}" autocomplete="off">
                <input type="date" class="ms-input pc-date" id="pc-f-from" aria-label="From date" value="${esc(f.date_from || '')}">
                <span class="pc-date-sep">→</span>
                <input type="date" class="ms-input pc-date" id="pc-f-to" aria-label="To date" value="${esc(f.date_to || '')}">
                <button class="ms-btn ms-btn--ghost ms-btn--sm" id="pc-clear" title="Clear all filters">Clear</button>
            </div>
            <div id="pc-chips" class="pc-chips"></div>
            <div id="pc-list-body"></div>`;
        renderChips(state);
    }

    // Removable filter chip — currently the campaign_id pre-filter (from ?campaign_id or a drill-down click).
    function renderChips(state) {
        const host = document.getElementById('pc-chips');
        if (!host) return;
        const cid = state.filters.campaign_id;
        host.innerHTML = cid
            ? `<span class="pc-chip">Campaign <span class="ms-mono">${esc(truncate(cid, 24))}</span><button class="pc-chip__x" id="pc-chip-campaign" aria-label="Remove campaign filter">&times;</button></span>`
            : '';
    }

    function renderListLoading() {
        const b = document.getElementById('pc-list-body');
        if (b) b.innerHTML = MSUI.spinner('Loading campaigns…');
    }

    function renderListError(msg) {
        const b = document.getElementById('pc-list-body');
        if (b) b.innerHTML = MSUI.errorState(msg, 'data-pc-retry');
    }

    function _sortAttr(state, key) {
        return state.filters.sort_by === key ? ` data-dir="${esc(state.filters.sort_dir || 'desc')}"` : '';
    }

    function renderList(state, rows, pagination) {
        const b = document.getElementById('pc-list-body');
        if (!b) return;

        if (!rows.length) {
            b.innerHTML = `<div class="ms-card">${MSUI.emptyState('No campaigns found', 'Try adjusting your search or filters.')}</div>`;
            return;
        }

        const body = rows.map(r => {
            const failed = r.failed === true || String(r.status || '').toLowerCase() === 'failed';
            const subject = r.subject || r.preview || '—';
            return `
            <tr data-id="${esc(r.id)}" data-channel="${esc(r.channel)}" data-status="${esc(r.status)}">
                <td class="ms-mono">${esc(r.serial_number || '—')}</td>
                <td>${esc(truncate(r.to_address, 36) || '—')}</td>
                <td>${esc(r.campaign_tag || '—')}</td>
                <td><div class="pc-subject">${esc(truncate(subject, 56))}</div></td>
                <td>${channelBadge(r.channel)}</td>
                <td>${esc(truncate(r.sender, 28) || '—')}</td>
                <td>${statusBadge(r.status)}</td>
                <td>
                    <div class="pc-actor">${esc(r.actor_name || '—')}</div>
                    <div class="pc-actor-sub ms-mono">${esc(r.actor_ir || '')}</div>
                </td>
                <td class="pc-nowrap">${esc(fmtDateTime(r.sent_at))}</td>
                <td>
                    <div class="ms-cell-actions">
                        ${failed ? `<button class="ms-btn ms-btn--sm ms-btn--danger" data-retry title="Re-queue this failed send">Retry</button>` : ''}
                        <button class="ms-btn ms-btn--sm ms-btn--ghost" data-view title="View detail">View</button>
                    </div>
                </td>
            </tr>`;
        }).join('');

        b.innerHTML = `
            <div class="ms-table-wrap">
                <table class="ms-table">
                    <thead><tr>
                        <th class="ms-sortable" data-sort="serial"${_sortAttr(state, 'serial')}>Serial</th>
                        <th>To</th>
                        <th>Tag</th>
                        <th>Subject</th>
                        <th>Channel</th>
                        <th>Sender</th>
                        <th>Status</th>
                        <th class="ms-sortable" data-sort="actor"${_sortAttr(state, 'actor')}>Actor</th>
                        <th>Sent</th>
                        <th class="pc-th-actions">Actions</th>
                    </tr></thead>
                    <tbody>${body}</tbody>
                </table>
            </div>
            ${paginationBar(pagination, 'list')}`;
    }

    // Update one row's status cell in place (after a successful retry).
    function updateRowStatus(id, channel, status) {
        const tr = document.querySelector(`#pc-list-body tr[data-id="${CSS.escape(id)}"][data-channel="${CSS.escape(channel)}"]`);
        if (!tr) return;
        tr.setAttribute('data-status', status);
        const cells = tr.querySelectorAll('td');
        // Status is the 7th column (index 6).
        if (cells[6]) cells[6].innerHTML = statusBadge(status);
        const retryBtn = tr.querySelector('[data-retry]');
        if (retryBtn) retryBtn.remove();
    }

    /* ════════════════════════════ TAGS TAB ═══════════════════════════════ */

    function renderTagsLoading() {
        const p = panel();
        if (p) p.innerHTML = MSUI.spinner('Loading tags…');
    }

    function renderTagsError(msg) {
        const p = panel();
        if (p) p.innerHTML = MSUI.errorState(msg, 'data-pc-tags-retry');
    }

    function renderTagGroups(groups) {
        const p = panel();
        if (!p) return;
        if (!groups || !groups.length) {
            p.innerHTML = `<div class="ms-card">${MSUI.emptyState('No tags yet', 'Send a campaign with a tag to see it grouped here.')}</div>`;
            return;
        }
        const cards = groups.map(g => `
            <button class="pc-tag-card" data-tag="${esc(g.campaign_tag)}">
                <div class="pc-tag-card__head">
                    <span class="pc-tag-card__name">${esc(g.campaign_tag || '—')}</span>
                    <span class="ms-badge ms-badge--muted">${fmtNum(g.campaign_count)} ${g.campaign_count === 1 ? 'campaign' : 'campaigns'}</span>
                </div>
                <div class="pc-tag-card__stats">
                    <div class="pc-stat"><span class="pc-stat__v ms-mono">${fmtNum(g.recipients)}</span><span class="pc-stat__l">Recipients</span></div>
                    <div class="pc-stat"><span class="pc-stat__v ms-mono">${fmtNum(g.sent)}</span><span class="pc-stat__l">Sent</span></div>
                </div>
                <div class="pc-tag-card__foot">Last sent ${esc(fmtDateTime(g.last_sent_at))}</div>
            </button>`).join('');
        p.innerHTML = `<div class="pc-tag-grid">${cards}</div>`;
    }

    /* ── Tag drill-down ─────────────────────────────────────────────────── */
    function renderDrilldownLoading(tag) {
        const p = panel();
        if (p) p.innerHTML = drilldownHeader(tag) + MSUI.spinner('Loading campaigns…');
    }

    function renderDrilldownError(tag, msg) {
        const p = panel();
        if (p) p.innerHTML = drilldownHeader(tag) + MSUI.errorState(msg, 'data-pc-drill-retry');
    }

    function drilldownHeader(tag) {
        return `
            <div class="pc-drill-head">
                <button class="ms-btn ms-btn--ghost ms-btn--sm" id="pc-back-tags">← Back to tags</button>
                <span class="pc-drill-title">Tag <strong>${esc(tag)}</strong></span>
            </div>`;
    }

    function renderDrilldown(tag, rows, pagination) {
        const p = panel();
        if (!p) return;
        if (!rows || !rows.length) {
            p.innerHTML = drilldownHeader(tag) + `<div class="ms-card">${MSUI.emptyState('No campaigns under this tag')}</div>`;
            return;
        }
        const body = rows.map(r => {
            const total = Number(r.total) || 0;
            const sent = Number(r.sent_count) || 0;
            const pct = total > 0 ? Math.min(100, Math.round((sent / total) * 100)) : 0;
            return `
            <tr data-campaign-id="${esc(r.id)}">
                <td><div class="pc-subject">${esc(truncate(r.subject, 52) || '—')}</div></td>
                <td>${channelBadge(r.channel)}</td>
                <td>${esc(truncate(r.sender_address, 28) || '—')}</td>
                <td>${esc(r.mode || '—')}</td>
                <td>
                    <div class="pc-prog-meta"><span class="ms-mono">${fmtNum(sent)} / ${fmtNum(total)}</span></div>
                    <div class="pc-prog"><div class="pc-prog__bar" style="width:${pct}%"></div></div>
                </td>
                <td>${statusBadge(r.status)}</td>
                <td class="pc-nowrap">${esc(fmtDateTime(r.created_at))}</td>
            </tr>`;
        }).join('');
        p.innerHTML = drilldownHeader(tag) + `
            <div class="ms-table-wrap">
                <table class="ms-table">
                    <thead><tr>
                        <th>Subject</th><th>Channel</th><th>Sender</th><th>Mode</th>
                        <th>Progress</th><th>Status</th><th>Created</th>
                    </tr></thead>
                    <tbody>${body}</tbody>
                </table>
            </div>
            ${paginationBar(pagination, 'drill')}`;
    }

    /* ── Pagination bar ─────────────────────────────────────────────────── */
    function paginationBar(pg, scope) {
        const page = Number(pg.page) || 1;
        const total = Number(pg.total) || 0;
        const totalPages = Number(pg.totalPages) || 0;
        const limit = Number(pg.limit) || 50;
        const info = total === 0
            ? 'No results'
            : `Page ${fmtNum(page)} of ${fmtNum(Math.max(totalPages, 1))} · ${fmtNum(total)} total`;
        const prevDis = page <= 1 ? ' disabled' : '';
        const nextDis = (totalPages && page >= totalPages) ? ' disabled' : '';
        return `
            <div class="ms-pagination" data-scope="${esc(scope)}">
                <div class="ms-pagination__info">${info}</div>
                <div class="ms-pagination__controls">
                    ${MSUI.pageSizeSelectHTML(limit, 'data-page-size')}
                    <button class="ms-btn ms-btn--sm" data-page-prev${prevDis}>← Prev</button>
                    <button class="ms-btn ms-btn--sm" data-page-next${nextDis}>Next →</button>
                </div>
            </div>`;
    }

    /* ════════════════════════════ DETAIL MODAL ═══════════════════════════ */

    function _row(label, valueHTML) {
        return `<dt>${esc(label)}</dt><dd>${valueHTML}</dd>`;
    }

    function openDetail(d) {
        const failed = d.failed === true || String(d.status || '').toLowerCase() === 'failed';
        const chanProv = [d.channel, d.provider].filter(Boolean).map(esc).join(' / ') || '—';

        const rows = [
            _row('Subject', esc(d.subject || d.preview || '—')),
            _row('Sender', esc(d.sender || '—')),
            _row('To', `<span class="ms-mono">${esc(d.to_address || '—')}</span>`),
            _row('Serial', `<span class="ms-mono">${esc(d.serial_number || '—')}</span>`),
            _row('Tag', esc(d.campaign_tag || '—')),
            _row('Channel / Provider', chanProv),
            _row('Status', statusBadge(d.status)),
            _row('Actor', esc(d.actor_name ? `${d.actor_name} (${d.actor_ir || '—'})` : (d.actor_ir || '—'))),
            _row('Created', esc(fmtDateTime(d.created_at))),
            _row('Sent', esc(fmtDateTime(d.sent_at))),
            _row('Delivered', esc(fmtDateTime(d.delivered_at))),
            _row('Clicked', esc(fmtDateTime(d.clicked_at))),
        ];
        if (failed && d.error_reason) {
            rows.push(_row('Error', `<span class="pc-error">${esc(d.error_reason)}</span>`));
        }

        // Render the body exactly as sent, isolated in a sandboxed iframe so it
        // cannot touch the app's DOM/CSS/JS. srcdoc carries the escaped HTML.
        const bodyHTML = d.body
            ? `<div class="pc-body-frame"><div class="pc-body-label">Message body — exactly as sent</div>
                 <iframe class="pc-body-iframe" sandbox="" title="Message body" srcdoc="${esc(d.body)}"></iframe></div>`
            : `<div class="pc-body-frame pc-body-frame--empty">No body recorded for this ${esc(d.channel || 'message')}.</div>`;

        const modalBody = `
            <dl class="ms-dl pc-detail-dl">${rows.join('')}</dl>
            ${bodyHTML}`;

        const footer = `
            ${failed ? `<button class="ms-btn ms-btn--danger" id="pc-modal-retry" data-channel="${esc(d.channel)}" data-id="${esc(d.id)}">Retry send</button>` : ''}
            <button class="ms-btn" id="pc-modal-print">Print / Save PDF</button>`;

        return MSUI.modal.open({
            title: esc(truncate(d.subject || d.preview || 'Campaign detail', 64)),
            body: modalBody,
            footer,
            size: 'lg',
        });
    }

    /* ════════════════════════ PRINT / SAVE PDF ═══════════════════════════ */
    // The on-screen modal isn't what we print. Instead we render a standalone,
    // self-styled "Campaign Message Report" into a hidden iframe and print just
    // that document — so the PDF carries a designed report (never the app chrome)
    // and the body shows inline rather than trapped in a sandboxed screen iframe.

    // Status → inline badge colours (the app's CSS isn't loaded in the print doc).
    function _printChip(status) {
        const map = {
            delivered: ['#dcfce7', '#166534'], sent: ['#dcfce7', '#166534'],
            clicked: ['#e0e7ff', '#3730a3'],
            queued: ['#fef9c3', '#854d0e'], sending: ['#fef9c3', '#854d0e'],
            failed: ['#fee2e2', '#991b1b'], bounced: ['#fee2e2', '#991b1b'],
        };
        const [bg, fg] = map[String(status || '').toLowerCase()] || ['#f1f5f9', '#334155'];
        const label = esc(String(status || '—').toUpperCase());
        return `<span style="display:inline-block;padding:3px 10px;border-radius:999px;`
            + `background:${bg};color:${fg};font-size:11px;font-weight:700;letter-spacing:.04em;">${label}</span>`;
    }

    // Drop the open pixel (printing must never fire a false "delivered") and any
    // <script> (the print doc must be inert) before inlining the stored body.
    function _sanitizeBody(html) {
        return String(html || '')
            .replace(/<img[^>]*track-email\/open[^>]*>/gi, '')
            .replace(/<script[\s\S]*?<\/script>/gi, '');
    }

    function _kv(label, value) {
        return `<div class="kv"><span class="k">${esc(label)}</span><span class="v">${value}</span></div>`;
    }

    // buildPrintDoc returns a full <!doctype html> string for one detail record.
    function buildPrintDoc(d) {
        const failed = d.failed === true || String(d.status || '').toLowerCase() === 'failed';
        const subject = esc(d.subject || d.preview || 'Campaign message');
        const chanProv = [d.channel, d.provider].filter(Boolean).map(esc).join(' / ') || '—';
        const actor = esc(d.actor_name ? `${d.actor_name} (${d.actor_ir || '—'})` : (d.actor_ir || '—'));

        const details = [
            _kv('Sender', esc(d.sender || '—')),
            _kv('To', esc(d.to_address || '—')),
            _kv('Serial number', esc(d.serial_number || '—')),
            _kv('Campaign tag', esc(d.campaign_tag || '—')),
            _kv('Channel / Provider', chanProv),
            _kv('Actor', actor),
        ].join('');

        const timeline = [
            _kv('Created', esc(fmtDateTime(d.created_at))),
            _kv('Sent', esc(fmtDateTime(d.sent_at))),
            _kv('Delivered', esc(fmtDateTime(d.delivered_at))),
            _kv('Clicked', esc(fmtDateTime(d.clicked_at))),
        ].join('');

        const errorBlock = (failed && d.error_reason)
            ? `<div class="err"><div class="err-h">Failure reason</div><div class="err-b">${esc(d.error_reason)}</div></div>`
            : '';

        const bodyBlock = d.body
            ? `<div class="emailbody">${_sanitizeBody(d.body)}</div>`
            : `<div class="emailbody emailbody--empty">No body recorded for this ${esc(d.channel || 'message')}.</div>`;

        const generated = esc(fmtDateTime(new Date().toISOString()));

        return `<!doctype html><html lang="en"><head><meta charset="utf-8">`
            + `<title>${subject} — Campaign Message Report</title><style>`
            + `@page{size:A4;margin:16mm}*{box-sizing:border-box}html,body{margin:0;padding:0}`
            + `body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Arial,sans-serif;color:#0f172a;font-size:12px;line-height:1.5}`
            + `.head{display:flex;justify-content:space-between;align-items:baseline}`
            + `.brand{font-size:11px;font-weight:800;letter-spacing:.08em;text-transform:uppercase;color:#b91c1c}`
            + `.doctype{font-size:11px;letter-spacing:.04em;text-transform:uppercase;color:#64748b}`
            + `.rule{height:3px;background:#b91c1c;margin:6px 0 16px}`
            + `h1{font-size:19px;line-height:1.3;margin:0 0 8px;word-break:break-word}`
            + `.meta-top{display:flex;align-items:center;gap:12px;margin-bottom:20px}.gen{font-size:11px;color:#64748b}`
            + `.section{margin:0 0 18px;page-break-inside:avoid}`
            + `.section-h{font-size:11px;font-weight:700;letter-spacing:.06em;text-transform:uppercase;color:#475569;border-bottom:1px solid #e2e8f0;padding-bottom:4px;margin-bottom:10px}`
            + `.grid{display:grid;grid-template-columns:1fr 1fr;gap:6px 28px}`
            + `.kv{display:flex;gap:10px;padding:3px 0;border-bottom:1px dotted #eef2f7}`
            + `.kv .k{flex:0 0 130px;color:#64748b}.kv .v{flex:1;color:#0f172a;word-break:break-word}`
            + `.err{margin:0 0 18px;border:1px solid #fecaca;background:#fef2f2;border-radius:6px;padding:10px 12px;page-break-inside:avoid}`
            + `.err-h{font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:.04em;color:#991b1b;margin-bottom:4px}`
            + `.err-b{color:#7f1d1d;font-family:ui-monospace,Menlo,monospace;font-size:11px;word-break:break-word}`
            + `.emailbody{border:1px solid #e2e8f0;border-radius:6px;padding:16px}.emailbody--empty{color:#94a3b8;font-style:italic}`
            + `.emailbody img{max-width:100%;height:auto}`
            + `.foot{margin-top:22px;padding-top:8px;border-top:1px solid #e2e8f0;font-size:10px;color:#94a3b8;display:flex;justify-content:space-between}`
            + `</style></head><body>`
            + `<div class="head"><span class="brand">NRS Campaign Tool</span><span class="doctype">Campaign Message Report</span></div>`
            + `<div class="rule"></div><h1>${subject}</h1>`
            + `<div class="meta-top">${_printChip(d.status)}<span class="gen">Generated ${generated}</span></div>`
            + `<div class="section"><div class="section-h">Delivery details</div><div class="grid">${details}</div></div>`
            + `<div class="section"><div class="section-h">Timeline</div><div class="grid">${timeline}</div></div>`
            + errorBlock
            + `<div class="section"><div class="section-h">Message body — exactly as sent</div>${bodyBlock}</div>`
            + `<div class="foot"><span>NRS Campaign Tool</span><span>${esc(d.id || '')}</span></div>`
            + `</body></html>`;
    }

    // printDetail renders the report into a throwaway hidden iframe and prints
    // that iframe's own document. A 0×0 off-flow iframe still paginates its full
    // content for print, so the PDF is the report and nothing else.
    function printDetail(d) {
        if (!d) return;
        const iframe = document.createElement('iframe');
        iframe.setAttribute('aria-hidden', 'true');
        iframe.style.cssText = 'position:fixed;right:0;bottom:0;width:0;height:0;border:0';
        document.body.appendChild(iframe);

        let done = false;
        const cleanup = () => { if (done) return; done = true; setTimeout(() => iframe.remove(), 500); };

        iframe.onload = () => {
            const win = iframe.contentWindow;
            win.onafterprint = cleanup;
            setTimeout(() => {
                try { win.focus(); win.print(); }
                catch (err) { console.error('Print failed:', err); iframe.remove(); return; }
                setTimeout(cleanup, 60000); // safety net if onafterprint never fires
            }, 50);
        };
        iframe.srcdoc = buildPrintDoc(d);
    }

    return {
        CHANNELS, STATUSES,
        renderShell, panel,
        renderListLayout, renderChips, renderListLoading, renderListError, renderList, updateRowStatus,
        renderTagsLoading, renderTagsError, renderTagGroups,
        renderDrilldownLoading, renderDrilldownError, renderDrilldown,
        openDetail, printDetail,
    };
})();

window.PastView = PastView;
