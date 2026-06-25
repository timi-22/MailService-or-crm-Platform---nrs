/* ============================================================
   senders/js/controller.js — E-mailing Client
   Self-contained MVC for the unified Senders Directory.

   Reads GET /api/v1/senders (office-scoped on the server by the
   caller's coverage) and lets the user narrow by channel
   (email / sms / rcs) and provider (smtp / mailgun / …) entirely
   client-side. Every sender the user is allowed to see across all
   four channels lives here.

   This page is also where senders are CREATED and EDITED. The add /
   edit modal drives an SMTP email sender through the credential
   endpoints (POST /senders/test-and-add probes the server before
   saving; GET/PUT /senders/:id load + update one), and the credential-
   create path mirrors a row into the senders table this list reads.
   SMS / RCS senders are planned — their channel tiles are shown
   disabled until those transports land.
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
    const el  = (id) => document.getElementById(id);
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

    function toast(msg, type) {
        if (window.ToastManager) (type === 'error' ? ToastManager.error(msg) : ToastManager.success(msg));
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
        el('app').innerHTML = `
        <div class="sd-page-header">
          <div class="ms-container sd-header-inner">
            <div>
              <span class="sd-eyebrow">E-mailing Client</span>
              <h1>Senders</h1>
              <p>All sending identities across email, SMS and RCS — scoped to your offices</p>
            </div>
            <button class="sd-btn sd-btn--primary" id="sd-add-btn">+ Add Sender</button>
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
        const sel = el('sd-provider');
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
        const count = el('sd-count');
        if (count) count.textContent = `${rows.length} sender${rows.length === 1 ? '' : 's'}`;

        const body = el('sd-body');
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
                <th class="sd-actions-col"></th>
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
                  <td class="sd-actions-col">${s.credential_id
                      ? `<button class="sd-btn sd-btn--edit" data-cred="${esc(s.credential_id)}">Edit</button>`
                      : ''}</td>
                </tr>`).join('')}
            </tbody>
          </table>
        </div>`;
    }

    // ── add / edit modal ──────────────────────────────────────────────
    // The modal markup is static in index.html (a sibling of #app) so it
    // survives the #app re-renders. Email is the only live channel today.
    function openAddModal() {
        clearModal();
        el('sd-mode').value    = 'add';
        el('sd-cred-id').value = '';
        el('sd-modal-title').textContent  = 'Add Sender';
        el('sd-submit-text').textContent  = 'Add Sender';
        el('sd-pwd-hint').style.display    = 'none';
        const pwd = el('sd-password');
        pwd.required    = true;
        pwd.placeholder = '••••••••';
        el('sd-modal').style.display = 'flex';
    }

    async function openEditModal(credId) {
        if (!credId) return;
        clearModal();
        el('sd-mode').value    = 'edit';
        el('sd-cred-id').value = credId;
        el('sd-modal-title').textContent = 'Edit Sender';
        el('sd-submit-text').textContent = 'Save Changes';
        el('sd-pwd-hint').style.display  = 'block';
        const pwd = el('sd-password');
        pwd.required    = false;          // blank keeps the existing password
        pwd.placeholder = 'Leave blank to keep existing password';
        el('sd-modal').style.display = 'flex';

        setModalLoading(true);
        try {
            const json = await AuthManager.authRequest(`/api/v1/senders/${credId}`);
            const c = json.data || {};
            el('sd-sender-name').value = c.sender_name || '';
            el('sd-address').value     = c.address     || '';
            el('sd-mail-server').value = c.mail_server || 'smtp-mail.outlook.com';
            el('sd-port').value        = c.submission_port || 587;
        } catch (err) {
            showModalError(`Failed to load sender details: ${err.message}`);
        } finally {
            setModalLoading(false);
        }
    }

    function closeModal() {
        const m = el('sd-modal');
        if (m) m.style.display = 'none';
        clearModal();
    }

    function clearModal() {
        ['sd-sender-name', 'sd-address', 'sd-password'].forEach(id => {
            const e = el(id);
            if (e) e.value = '';
        });
        el('sd-mail-server').value = 'smtp-mail.outlook.com';
        el('sd-port').value        = '587';
        const err = el('sd-modal-error');
        if (err) err.style.display = 'none';
    }

    function modalValues() {
        return {
            mode:       el('sd-mode')?.value        || 'add',
            credId:     el('sd-cred-id')?.value     || '',
            senderName: (el('sd-sender-name')?.value || '').trim(),
            address:    (el('sd-address')?.value     || '').trim(),
            password:   el('sd-password')?.value     || '',
            mailServer: (el('sd-mail-server')?.value || 'smtp-mail.outlook.com').trim(),
            port:       parseInt(el('sd-port')?.value || '587', 10),
        };
    }

    function setModalLoading(on) {
        const t = el('sd-submit-text'), s = el('sd-submit-spinner'), b = el('sd-modal-submit');
        if (t) t.style.display = on ? 'none' : 'inline';
        if (s) s.style.display = on ? 'inline-block' : 'none';
        if (b) b.disabled = on;
    }

    function showModalError(msg) {
        const e = el('sd-modal-error');
        if (!e) return;
        e.textContent   = msg;
        e.style.display = 'block';
    }

    async function submitModal(ev) {
        ev.preventDefault();
        const v = modalValues();
        if (!v.senderName || !v.address) { showModalError('Sender name and email address are required.'); return; }
        if (v.mode === 'add' && !v.password) { showModalError('SMTP password is required.'); return; }

        setModalLoading(true);
        try {
            let json;
            if (v.mode === 'edit') {
                const body = {
                    sender_name:     v.senderName,
                    address:         v.address,
                    mail_server:     v.mailServer,
                    submission_port: v.port,
                };
                if (v.password) body.smtp_password = v.password;   // blank = keep existing
                json = await AuthManager.authRequest(`/api/v1/senders/${v.credId}`, {
                    method:  'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body:    JSON.stringify(body),
                });
                closeModal();
                const note = json.password_changed ? '' : ' (existing credentials retained)';
                toast(json.test_result ? `${json.test_result}${note} — Changes saved.` : `Sender updated.${note}`, 'success');
            } else {
                const body = {
                    sender_name:     v.senderName,
                    address:         v.address,
                    smtp_password:   v.password,
                    mail_server:     v.mailServer,
                    submission_port: v.port,
                };
                json = await AuthManager.authRequest('/api/v1/senders/test-and-add', {
                    method:  'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body:    JSON.stringify(body),
                });
                closeModal();
                toast(json.test_result ? `${json.test_result} — Sender added.` : 'Sender added.', 'success');
            }
            await load();   // refresh the directory from the senders table mirror
        } catch (err) {
            const msg = err.message || 'Save failed';
            showModalError(msg);
            toast(msg, 'error');
        } finally {
            setModalLoading(false);
        }
    }

    // ── events ────────────────────────────────────────────────────────
    function bind() {
        el('sd-tabs')?.addEventListener('click', e => {
            const tab = e.target.closest('.sd-tab');
            if (!tab) return;
            _channel = tab.dataset.channel;
            document.querySelectorAll('.sd-tab').forEach(t =>
                t.classList.toggle('active', t.dataset.channel === _channel));
            renderProviderSelect();
            renderTable();
        });
        el('sd-provider')?.addEventListener('change', e => {
            _provider = e.target.value;
            renderTable();
        });

        // Add / Edit — the Add button lives in the header (rendered once); the
        // Edit buttons live inside #sd-body (re-rendered), so delegate from it.
        el('sd-add-btn')?.addEventListener('click', openAddModal);
        el('sd-body')?.addEventListener('click', e => {
            const btn = e.target.closest('.sd-btn--edit');
            if (btn) openEditModal(btn.dataset.cred);
        });

        // Modal (static in index.html — bound once).
        el('sd-modal-close')?.addEventListener('click', closeModal);
        el('sd-modal-cancel')?.addEventListener('click', closeModal);
        el('sd-modal')?.addEventListener('click', e => { if (e.target === e.currentTarget) closeModal(); });
        el('sd-form')?.addEventListener('submit', submitModal);
    }

    // ── boot ──────────────────────────────────────────────────────────
    async function load() {
        try {
            const json = await AuthManager.authRequest('/api/v1/senders');
            _all = (json && json.senders) || [];
        } catch (err) {
            console.error('[Senders] load error:', err);
            if (window.ToastManager) ToastManager.error('Failed to load senders.');
            const body = el('sd-body');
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
