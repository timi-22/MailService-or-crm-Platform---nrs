/* ============================================================
   recently-contacted/js/controller.js — E-mailing Client
   Self-contained MVC for the Recently Contacted view.

   Reads GET /api/v1/recently-contacted (office-scoped on the
   server by the caller's coverage), most-recent first, and lets
   the user narrow by office and a free-text search over the
   recipient email / TIN — all client-side.
   ============================================================ */
'use strict';

const RecentlyContactedController = (() => {

    let _all    = [];   // every recipient returned for the caller's coverage
    let _office = '';   // '' | office id as string
    let _q      = '';   // free-text over email / tin
    let _debounce = null;

    // ── helpers ───────────────────────────────────────────────────────
    const esc = (s) => String(s == null ? '' : s)
        .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');

    function fmtDate(v) {
        if (!v) return '—';
        const d = new Date(v);
        return isNaN(d.getTime()) ? esc(v) : d.toLocaleString();
    }

    function officeOptions() {
        const set = new Set();
        _all.forEach(r => { if (r.office_id) set.add(r.office_id); });
        return [...set].sort((a, b) => a - b);
    }

    function filtered() {
        const q = _q.toLowerCase();
        return _all.filter(r => {
            if (_office && String(r.office_id) !== _office) return false;
            if (q) {
                const hay = `${r.recipient_email || ''} ${r.recipient_tax_id || ''}`.toLowerCase();
                if (!hay.includes(q)) return false;
            }
            return true;
        });
    }

    // ── render ────────────────────────────────────────────────────────
    function renderShell() {
        document.getElementById('app').innerHTML = `
        <div class="rc-page-header">
          <div class="ms-container">
            <span class="rc-eyebrow">E-mailing Client</span>
            <h1>Recently Contacted</h1>
            <p>Recipients you've messaged, most recent first — scoped to your offices</p>
          </div>
        </div>

        <div class="rc-filters">
          <div class="ms-container rc-filters__inner">
            <div class="rc-filter-group rc-grow">
              <span class="rc-filter-label">Search</span>
              <input class="rc-input" type="text" id="rc-search" placeholder="email or TIN…" autocomplete="off">
            </div>
            <div class="rc-filter-group">
              <span class="rc-filter-label">Office</span>
              <select class="rc-select" id="rc-office"><option value="">All Offices</option></select>
            </div>
          </div>
        </div>

        <div class="rc-content">
          <div class="ms-container">
            <div class="rc-section-head">
              <span class="rc-section-label">Recipients</span>
              <div class="rc-section-line"></div>
              <span class="rc-section-count" id="rc-count"></span>
            </div>
            <div id="rc-body">
              <div class="rc-loading"><div class="rc-spinner"></div><span>Loading recipients…</span></div>
            </div>
          </div>
        </div>`;
    }

    function renderOfficeSelect() {
        const sel = document.getElementById('rc-office');
        if (!sel) return;
        const ids = officeOptions();
        const cur = sel.value;
        sel.innerHTML = '<option value="">All Offices</option>' +
            ids.map(id => `<option value="${id}">Office ${id}</option>`).join('');
        sel.value = cur;
    }

    function renderTable() {
        const rows  = filtered();
        const count = document.getElementById('rc-count');
        if (count) count.textContent = `${rows.length} recipient${rows.length === 1 ? '' : 's'}`;

        const body = document.getElementById('rc-body');
        if (!rows.length) {
            body.innerHTML = `<div class="rc-empty"><p>No recipients match the current filters.</p></div>`;
            return;
        }
        body.innerHTML = `
        <div class="rc-table-wrap">
          <table class="rc-table">
            <thead>
              <tr>
                <th>Recipient</th><th>TIN</th><th>Office</th>
                <th>Last Contacted</th><th class="rc-num">Times Sent</th>
              </tr>
            </thead>
            <tbody>
              ${rows.map(r => `
                <tr>
                  <td class="rc-strong">${esc(r.recipient_email) || '—'}</td>
                  <td class="rc-mono">${esc(r.recipient_tax_id) || '—'}</td>
                  <td>${r.office_id ? 'Office ' + esc(r.office_id) : '—'}</td>
                  <td>${fmtDate(r.last_contacted_at)}</td>
                  <td class="rc-num">${Number(r.sent_count || 0).toLocaleString()}</td>
                </tr>`).join('')}
            </tbody>
          </table>
        </div>`;
    }

    // ── events ────────────────────────────────────────────────────────
    function bind() {
        document.getElementById('rc-search')?.addEventListener('input', e => {
            clearTimeout(_debounce);
            const v = e.target.value.trim();
            _debounce = setTimeout(() => { _q = v; renderTable(); }, 250);
        });
        document.getElementById('rc-office')?.addEventListener('change', e => {
            _office = e.target.value;
            renderTable();
        });
    }

    // ── boot ──────────────────────────────────────────────────────────
    async function load() {
        try {
            const json = await AuthManager.authRequest('/api/v1/recently-contacted?limit=500');
            _all = (json && json.contacts) || [];
        } catch (err) {
            console.error('[RecentlyContacted] load error:', err);
            if (window.ToastManager) ToastManager.error('Failed to load recently contacted.');
            const body = document.getElementById('rc-body');
            if (body) body.innerHTML = `<div class="rc-empty"><p>Failed to load recipients. Please try again.</p></div>`;
            return;
        }
        renderOfficeSelect();
        renderTable();
    }

    async function init() {
        renderShell();
        bind();
        await load();
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', RecentlyContactedController.init);
window.RecentlyContactedController = RecentlyContactedController;
