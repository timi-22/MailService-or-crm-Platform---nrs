/* senders/js/view.js — NRS Campaign Tool senders rendering layer */
'use strict';

const SendersView = (() => {
    const mount = () => document.getElementById('app');
    const { esc, fmtNum, fmtDateTime, statusBadge, badge, spinner, emptyState, errorState, modal } = MSUI;

    const CHANNEL_TONE = { email: 'accent', sms: 'info', rcs: 'muted' };
    const PROVIDER_TONE = { smtp: 'good', mailgun: 'info', sms_http: 'accent', rcs_http: 'muted' };

    function channelBadge(ch) {
        const label = ch ? ch.toUpperCase() : '—';
        return badge(label, CHANNEL_TONE[ch] || 'muted');
    }
    function providerBadge(p) {
        const labels = { smtp: 'SMTP', mailgun: 'Mailgun', sms_http: 'SMS HTTP', rcs_http: 'RCS HTTP' };
        return badge(labels[p] || (p ? p : '—'), PROVIDER_TONE[p] || 'muted');
    }

    /* ── Page shell (rendered once) ─────────────────────────────────── */
    function renderShell() {
        const el = mount();
        if (!el) return;
        el.innerHTML = `
        <div class="ms-container ms-page">
            <div class="ms-page-head">
                <div class="ms-page-head__left">
                    <span class="ms-eyebrow">NRS Campaign Tool</span>
                    <h1 class="ms-page-title">Senders</h1>
                    <p class="ms-page-sub">From-addresses and channels campaigns send through. Admin-managed.</p>
                </div>
                <div class="ms-page-head__actions">
                    <button class="ms-btn ms-btn--primary" id="snd-add-btn">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
                        Add sender
                    </button>
                </div>
            </div>

            <div class="ms-toolbar snd-toolbar">
                <select class="ms-select" id="snd-filter-channel" style="min-width:10rem;">
                    <option value="">All channels</option>
                    <option value="email">Email</option>
                    <option value="sms">SMS</option>
                    <option value="rcs">RCS</option>
                </select>
                <select class="ms-select" id="snd-filter-provider" style="min-width:10rem;">
                    <option value="">All providers</option>
                    <option value="smtp">SMTP</option>
                    <option value="mailgun">Mailgun</option>
                    <option value="sms_http">SMS HTTP</option>
                    <option value="rcs_http">RCS HTTP</option>
                </select>
            </div>

            <div class="snd-table-area" id="snd-table-area"></div>
        </div>`;
    }

    /* ── Table area states ───────────────────────────────────────────── */
    function renderLoading() {
        const el = document.getElementById('snd-table-area');
        if (el) el.innerHTML = spinner('Loading senders…');
    }

    function renderError(msg) {
        const el = document.getElementById('snd-table-area');
        if (el) el.innerHTML = errorState(msg, 'data-snd-retry');
    }

    function renderEmpty() {
        const el = document.getElementById('snd-table-area');
        if (el) el.innerHTML = emptyState('No senders yet', 'Add your first sender using the button above.');
    }

    function renderTable(senders) {
        const el = document.getElementById('snd-table-area');
        if (!el) return;
        if (!senders.length) { renderEmpty(); return; }

        const rows = senders.map(s => `
            <tr>
                <td>
                    <div class="snd-addr">${esc(s.address)}</div>
                    ${s.display_name ? `<div class="snd-addr-sub">${esc(s.display_name)}</div>` : ''}
                </td>
                <td>${channelBadge(s.channel)}</td>
                <td>${providerBadge(s.provider)}</td>
                <td class="ms-mono">${s.reply_to ? esc(s.reply_to) : '—'}</td>
                <td>
                    ${s.is_default
                        ? badge('Default', 'good')
                        : (s.status === 'active'
                            ? `<button class="ms-btn ms-btn--ghost ms-btn--sm" data-snd-setdefault="${esc(s.id)}" data-snd-replyto="${esc(s.reply_to || '')}">Set default</button>`
                            : '—')
                    }
                </td>
                <td>${statusBadge(s.status)}</td>
                <td class="ms-mono">${fmtNum(s.sent_count)}</td>
                <td class="ms-cell-actions">
                    <button class="ms-btn ms-btn--danger ms-btn--sm" data-snd-delete="${esc(s.id)}" data-snd-addr="${esc(s.address)}">Delete</button>
                </td>
            </tr>`).join('');

        el.innerHTML = `
            <div class="ms-table-wrap">
                <table class="ms-table">
                    <thead>
                        <tr>
                            <th>Address</th>
                            <th>Channel</th>
                            <th>Provider</th>
                            <th>Reply-to</th>
                            <th>Default</th>
                            <th>Status</th>
                            <th>Sent</th>
                            <th></th>
                        </tr>
                    </thead>
                    <tbody>${rows}</tbody>
                </table>
            </div>`;
    }

    /* ── Add-sender modal ────────────────────────────────────────────── */

    // State maintained by the modal between open calls
    let _modalChannel  = 'email';
    let _modalProvider = 'smtp';

    function _providerOpts(channel) {
        const map = {
            email: [['smtp', 'SMTP'], ['mailgun', 'Mailgun']],
            sms:   [['sms_http', 'SMS HTTP']],
            rcs:   [['rcs_http', 'RCS HTTP']],
        };
        return (map[channel] || []).map(([v, l]) =>
            `<option value="${v}">${l}</option>`).join('');
    }

    // Returns the form HTML for the current channel+provider combination
    function _formFields(channel, provider) {
        const isSmtp = channel === 'email' && provider === 'smtp';

        if (isSmtp) {
            return `
            <div class="snd-form-grid">
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-name">Sender name</label>
                    <input class="ms-input" type="text" id="snd-f-name" placeholder="e.g. NRS Support Team" autocomplete="off" required>
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-addr">Email address</label>
                    <input class="ms-input" type="email" id="snd-f-addr" placeholder="support@example.org" autocomplete="off" required>
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-replyto">Reply-to <span style="font-weight:400;color:var(--text-muted)">(optional)</span></label>
                    <input class="ms-input" type="email" id="snd-f-replyto" placeholder="replies@example.org" autocomplete="off">
                </div>
                <div class="snd-form-row">
                    <div class="ms-field">
                        <label class="ms-label" for="snd-f-server">Mail server</label>
                        <input class="ms-input" type="text" id="snd-f-server" placeholder="smtp-mail.outlook.com" value="smtp-mail.outlook.com" autocomplete="off" required>
                    </div>
                    <div class="ms-field">
                        <label class="ms-label" for="snd-f-port">Submission port</label>
                        <input class="ms-input" type="number" id="snd-f-port" placeholder="587" value="587" min="1" max="65535" required>
                    </div>
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-tls">TLS mode</label>
                    <select class="ms-select" id="snd-f-tls" required>
                        <option value="STARTTLS">STARTTLS (port 587, recommended)</option>
                        <option value="SSL">SSL / Implicit TLS (port 465)</option>
                        <option value="NONE">None — plaintext (port 25, internal relay)</option>
                    </select>
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-user">Username</label>
                    <input class="ms-input" type="text" id="snd-f-user" placeholder="your@email.com" autocomplete="off" required>
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-pass">SMTP password</label>
                    <input class="ms-input" type="password" id="snd-f-pass" placeholder="••••••••" required>
                </div>
                <div class="ms-field" style="flex-direction:row;align-items:center;gap:var(--sp-2);">
                    <input type="checkbox" id="snd-f-default" style="width:auto;accent-color:var(--ms-red);">
                    <label class="ms-label" for="snd-f-default" style="cursor:pointer;margin:0;">Set as default email sender</label>
                </div>
            </div>`;
        }

        // Non-SMTP simple form
        return `
            <div class="snd-form-grid">
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-addr">Address / identifier</label>
                    <input class="ms-input" type="text" id="snd-f-addr" placeholder="${channel === 'sms' ? '+2348012345678' : 'sender@example.org'}" autocomplete="off" required>
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-name">Display name <span style="font-weight:400;color:var(--text-muted)">(optional)</span></label>
                    <input class="ms-input" type="text" id="snd-f-name" placeholder="e.g. NRS Alerts" autocomplete="off">
                </div>
                <div class="ms-field">
                    <label class="ms-label" for="snd-f-replyto">Reply-to <span style="font-weight:400;color:var(--text-muted)">(optional)</span></label>
                    <input class="ms-input" type="text" id="snd-f-replyto" placeholder="replies@example.org" autocomplete="off">
                </div>
                <p class="ms-hint" style="margin:0;">Credentials for this provider are configured separately. The sender will be saved as <strong>inactive</strong> until the backend confirms the channel is ready.</p>
            </div>`;
    }

    function _modalBody() {
        return `
        <div class="snd-picker">
            <div class="ms-field">
                <label class="ms-label" for="snd-m-channel">Channel</label>
                <select class="ms-select" id="snd-m-channel">
                    <option value="email"${_modalChannel === 'email' ? ' selected' : ''}>Email</option>
                    <option value="sms"${_modalChannel === 'sms' ? ' selected' : ''}>SMS</option>
                    <option value="rcs"${_modalChannel === 'rcs' ? ' selected' : ''}>RCS</option>
                </select>
            </div>
            <div class="ms-field">
                <label class="ms-label" for="snd-m-provider">Provider</label>
                <select class="ms-select" id="snd-m-provider">${_providerOpts(_modalChannel)}</select>
            </div>
        </div>
        <div id="snd-m-fields">${_formFields(_modalChannel, _modalProvider)}</div>
        <div id="snd-m-err" style="display:none;" class="snd-modal-err"></div>
        <div id="snd-m-testing" style="display:none;" class="snd-test-note">
            <div class="ms-spinner"></div>
            <span>Testing SMTP connection… this may take a moment.</span>
        </div>`;
    }

    function _modalFooter(isSmtp) {
        return `
        <button class="ms-btn ms-btn--ghost" id="snd-m-cancel">Cancel</button>
        <button class="ms-btn ms-btn--primary" id="snd-m-submit">
            ${isSmtp ? 'Test &amp; add sender' : 'Add sender'}
        </button>`;
    }

    function openAddModal(onSubmit) {
        _modalChannel  = 'email';
        _modalProvider = 'smtp';

        const { body, foot } = modal.open({
            title:  'Add sender',
            body:   _modalBody(),
            footer: _modalFooter(true),
            size:   'sm',
        });

        // Wire channel/provider pickers to re-render form fields
        function _rebindPickers() {
            const chSel = document.getElementById('snd-m-channel');
            const prSel = document.getElementById('snd-m-provider');
            if (!chSel || !prSel) return;

            chSel.addEventListener('change', () => {
                _modalChannel = chSel.value;
                prSel.innerHTML = _providerOpts(_modalChannel);
                _modalProvider = prSel.value;
                document.getElementById('snd-m-fields').innerHTML = _formFields(_modalChannel, _modalProvider);
                foot.innerHTML = _modalFooter(_modalChannel === 'email' && _modalProvider === 'smtp');
                _bindSubmit(onSubmit);
            });
            prSel.addEventListener('change', () => {
                _modalProvider = prSel.value;
                document.getElementById('snd-m-fields').innerHTML = _formFields(_modalChannel, _modalProvider);
                foot.innerHTML = _modalFooter(_modalChannel === 'email' && _modalProvider === 'smtp');
                _bindSubmit(onSubmit);
            });
        }

        _rebindPickers();
        _bindSubmit(onSubmit);

        document.getElementById('snd-m-cancel').addEventListener('click', modal.close);
    }

    function _bindSubmit(onSubmit) {
        const btn = document.getElementById('snd-m-submit');
        if (!btn) return;
        // Assign onclick (not addEventListener with { once: true }): a self-removing
        // listener fired only the FIRST time, so after a failed Test & add the
        // re-enabled button had no handler and a corrected resubmit silently did
        // nothing. onclick keeps exactly one handler on the button across rebinds and
        // leaves it in place for retries; double-submit is prevented by the handler
        // calling setModalBusy(true) — which disables the button — before its first await.
        btn.onclick = () => onSubmit(_modalChannel, _modalProvider);
    }

    function getModalValues() {
        const get = id => { const el = document.getElementById(id); return el ? el.value.trim() : ''; };
        const getCheck = id => { const el = document.getElementById(id); return el ? el.checked : false; };
        return {
            channel:    _modalChannel,
            provider:   _modalProvider,
            address:    get('snd-f-addr'),
            senderName: get('snd-f-name'),
            replyTo:    get('snd-f-replyto'),
            mailServer: get('snd-f-server') || 'smtp-mail.outlook.com',
            port:       parseInt(get('snd-f-port') || '587', 10),
            tlsMode:    get('snd-f-tls'),
            username:   get('snd-f-user'),
            password:   get('snd-f-pass'),
            isDefault:  getCheck('snd-f-default'),
        };
    }

    function setModalBusy(on) {
        const btn = document.getElementById('snd-m-submit');
        const can = document.getElementById('snd-m-cancel');
        const testing = document.getElementById('snd-m-testing');
        if (btn) btn.disabled = on;
        if (can) can.disabled = on;
        if (testing) testing.style.display = (_modalChannel === 'email' && _modalProvider === 'smtp' && on) ? 'flex' : 'none';
    }

    function showModalError(msg) {
        const el = document.getElementById('snd-m-err');
        if (!el) return;
        el.textContent   = msg;
        el.style.display = 'block';
    }

    function clearModalError() {
        const el = document.getElementById('snd-m-err');
        if (el) el.style.display = 'none';
    }

    /* ── Delete confirm modal ────────────────────────────────────────── */
    function openDeleteModal(id, address, onConfirm) {
        const { foot } = modal.open({
            title:  'Delete sender',
            body:   `<p style="font-size:0.9rem;color:var(--text-secondary);margin:0;">
                        Are you sure you want to delete <strong>${esc(address)}</strong>?
                        This cannot be undone.
                     </p>`,
            footer: `<button class="ms-btn ms-btn--ghost" id="snd-del-cancel">Cancel</button>
                     <button class="ms-btn ms-btn--danger" id="snd-del-confirm">Delete</button>`,
            size:   'sm',
        });

        document.getElementById('snd-del-cancel').addEventListener('click', modal.close);
        document.getElementById('snd-del-confirm').addEventListener('click', () => {
            document.getElementById('snd-del-confirm').disabled = true;
            onConfirm(id);
        });
    }

    return {
        renderShell, renderLoading, renderError, renderTable,
        openAddModal, getModalValues, setModalBusy, showModalError, clearModalError,
        openDeleteModal,
    };
})();

window.SendersView = SendersView;
