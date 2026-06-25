/* ============================================================
   senders/js/controller.js — MailService
   Self-contained MVC for the unified Senders Directory.

   Reads GET /api/v1/senders (office-scoped on the server by the
   caller's coverage) and lets the user narrow by channel
   (email / sms / rcs) and provider (smtp / mailgun / …) entirely
   client-side. Every sender the user is allowed to see across all
   four channels lives here — the multi-channel companion to the
   SMTP-only Email Addresses page.
   ============================================================ */
'use strict';

const SendersController = (() => {

    let _all      = [];   // every sender returned for the caller's coverage
    let _channel  = '';   // '' | 'email' | 'sms' | 'rcs'
    let _provider = '';   // '' | 'smtp' | 'mailgun' | …

    const CHANNELS = [
        { id: '',      label: 'All Channels' },
        { id: 'email', label: 'Email' },
        { id: 'sms',   label: 'SMS' },
        { id: 'rcs',   label: 'RCS' },
    ];

    // ── helpers ───────────────────────────────────────────────────────
    const esc = (s) => String(s == null ? '' : s)
        .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');

    function labelFor(v) {
        const map = { email: 'Email', sms: 'SMS', rcs: 'RCS',
                      smtp: 'SMTP', mailgun: 'Mailgun',
                      sms_http: 'SMS HTTP', rcs_http: 'RCS HTTP' };
        if (!v) return '';
        return map[v] || v.toUpperCase();
    }

    function filtered() {
        return _all.filter(s =>
            (!_channel  || s.channel  === _channel) &&
            (!_provider || s.provider === _provider));
    }

    // Distinct providers present in the channel-filtered data, for the select.
    function providerOptions() {
        const set = new Set();
        _all.forEach(s => {
            if (_channel && s.channel !== _channel) return;
            if (s.provider) set.add(s.provider);
        });
        return [...set].sort();
    }

    // ── render ────────────────────────────────────────────────────────
    function renderShell() {
        document.getElementById('app').innerHTML = `
        <div class="sd-page-header">
          <div class="ms-container">
            <span class="sd-eyebrow">MailService</span>
            <h1>Senders</h1>
            <p>All sending identities across email, SMS and RCS — scoped to your offices</p>
          </div>
        </div>

        <div class="sd-filters">
          <div class="ms-container sd-filters__inner">
            <div class="sd-tabs" id="sd-tabs">
              ${CHANNELS.map(c => `
                <button class="sd-tab${c.id === _channel ? ' active' : ''}" data-channel="${c.id}">${c.label}</button>
              `).join('')}
            </div>
            <div class="sd-filter-group">
              <span class="sd-filter-label">Provider</span>
              <select class="sd-select" id="sd-provider"><option value="">All</option></select>
            </div>
          </div>
        </div>

        <div class="sd-content">
          <div class="ms-container">
            <div class="sd-section-head">
              <span class="sd-section-label">Directory</span>
              <div class="sd-section-line"></div>
              <span class="sd-section-count" id="sd-count"></span>
            </div>
            <div id="sd-body">
              <div class="sd-loading"><div class="sd-spinner"></div><span>Loading senders…</span></div>
            </div>
          </div>
        </div>`;
    }

    function renderProviderSelect() {
        const sel = document.getElementById('sd-provider');
        if (!sel) return;
        const opts = providerOptions();
        sel.innerHTML = '<option value="">All</option>' +
            opts.map(p => `<option value="${esc(p)}">${esc(labelFor(p))}</option>`).join('');
        // drop a provider selection that the new channel no longer offers
        sel.value = opts.includes(_provider) ? _provider : '';
        if (sel.value !== _provider) _provider = sel.value;
    }

    function renderTable() {
        const rows  = filtered();
        const count = document.getElementById('sd-count');
        if (count) count.textContent = `${rows.length} sender${rows.length === 1 ? '' : 's'}`;

        const body = document.getElementById('sd-body');
        if (!rows.length) {
            body.innerHTML = `<div class="sd-empty"><p>No senders match the current filters.</p></div>`;
            return;
        }
        body.innerHTML = `
        <div class="sd-table-wrap">
          <table class="sd-table">
            <thead>
              <tr>
                <th>Channel</th><th>Provider</th><th>Name</th><th>Address</th>
                <th>Office</th><th>Default</th><th>Status</th><th class="sd-num">Sent</th>
              </tr>
            </thead>
            <tbody>
              ${rows.map(s => `
                <tr>
                  <td><span class="sd-badge sd-badge--${esc(s.channel)}">${esc(labelFor(s.channel))}</span></td>
                  <td>${esc(labelFor(s.provider))}</td>
                  <td class="sd-strong">${esc(s.display_name) || '—'}</td>
                  <td class="sd-mono">${esc(s.address)}</td>
                  <td>${s.office_id ? 'Office ' + esc(s.office_id) : '—'}</td>
                  <td>${s.is_default ? '<span class="sd-default">Default</span>' : ''}</td>
                  <td><span class="sd-status sd-status--${esc(s.status)}">${esc(s.status) || 'unknown'}</span></td>
                  <td class="sd-num">${Number(s.sent_count || 0).toLocaleString()}</td>
                </tr>`).join('')}
            </tbody>
          </table>
        </div>`;
    }

    // ── events ────────────────────────────────────────────────────────
    function bind() {
        document.getElementById('sd-tabs')?.addEventListener('click', e => {
            const tab = e.target.closest('.sd-tab');
            if (!tab) return;
            _channel = tab.dataset.channel;
            document.querySelectorAll('.sd-tab').forEach(t =>
                t.classList.toggle('active', t.dataset.channel === _channel));
            renderProviderSelect();
            renderTable();
        });
        document.getElementById('sd-provider')?.addEventListener('change', e => {
            _provider = e.target.value;
            renderTable();
        });
    }

    // ── boot ──────────────────────────────────────────────────────────
    async function load() {
        try {
            const json = await AuthManager.authRequest('/api/v1/senders');
            _all = (json && json.senders) || [];
        } catch (err) {
            console.error('[Senders] load error:', err);
            if (window.ToastManager) ToastManager.error('Failed to load senders.');
            const body = document.getElementById('sd-body');
            if (body) body.innerHTML = `<div class="sd-empty"><p>Failed to load senders. Please try again.</p></div>`;
            return;
        }
        renderProviderSelect();
        renderTable();
    }

    async function init() {
        renderShell();
        bind();
        await load();
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', SendersController.init);
window.SendersController = SendersController;
