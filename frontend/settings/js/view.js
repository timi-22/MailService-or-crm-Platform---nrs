/* ============================================================
   settings/js/view.js  —  E-mailing Client channel & provider settings
   Pure DOM rendering: status cards with Configured / Not configured.
   ============================================================ */
'use strict';

const SettingsView = (() => {

    function esc(s) {
        if (s == null) return '';
        return String(s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }

    /* ── icons (inline SVG, stroke = currentColor) ─────────────────────── */
    const ICONS = {
        email: '<path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"/><polyline points="22,6 12,13 2,6"/>',
        sms:   '<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>',
        rcs:   '<path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z"/>',
    };

    /* ── states ────────────────────────────────────────────────────────── */
    function renderLoading() {
        const r = document.getElementById('st-region');
        if (r) r.innerHTML = `<div class="st-loading"><span class="st-spinner"></span> Loading channel settings…</div>`;
    }

    function renderError(msg) {
        const r = document.getElementById('st-region');
        if (!r) return;
        r.innerHTML = `
            <div class="st-error">
                <div class="st-error__icon">⚠️</div>
                <div class="st-error__title">Could not load settings</div>
                <div class="st-error__sub">${esc(msg || 'Please try again.')}</div>
                <button class="st-btn st-btn--ghost" id="st-error-retry">Retry</button>
            </div>`;
    }

    /* ── badge ─────────────────────────────────────────────────────────── */
    function _badge(on) {
        return on
            ? `<span class="st-badge st-badge--on"><span class="st-badge__dot"></span>Configured</span>`
            : `<span class="st-badge st-badge--off"><span class="st-badge__dot"></span>Not configured</span>`;
    }

    function _row(label, value) {
        if (!value) return '';
        return `<div class="st-meta-row"><span class="st-meta-row__k">${esc(label)}</span><span class="st-meta-row__v">${esc(value)}</span></div>`;
    }

    function _card({ key, icon, title, on, explainer, metaRows, sub, action }) {
        return `
        <section class="st-card st-card--${esc(key)} ${on ? 'is-on' : 'is-off'}">
            <div class="st-card__head">
                <div class="st-card__icon">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${icon}</svg>
                </div>
                <div class="st-card__heading">
                    <h2 class="st-card__title">${esc(title)}</h2>
                    ${sub ? `<p class="st-card__sub">${esc(sub)}</p>` : ''}
                </div>
                ${_badge(on)}
            </div>
            <p class="st-card__explainer">${esc(explainer)}</p>
            ${metaRows && metaRows.length ? `<div class="st-meta">${metaRows.join('')}</div>` : ''}
            ${action || ''}
        </section>`;
    }

    function renderChannels(c) {
        const r = document.getElementById('st-region');
        if (!r) return;

        // Email — composite of SMTP + Mailgun sub-providers.
        const emailMeta = [
            _subProvider('SMTP relay', c.email.smtp),
            _subProvider('Mailgun API', c.email.mailgun),
            _row('Default from', c.email.from_address),
        ];
        const emailCard = _card({
            key: 'email',
            icon: ICONS.email,
            title: 'Email',
            sub: c.email.provider || 'No provider configured',
            on: c.email.configured,
            explainer: 'Transactional and bulk email delivery. At least one provider (SMTP relay or the Mailgun API) must be configured for email campaigns to send.',
            metaRows: emailMeta,
            action: `<a class="st-btn st-btn--ghost st-card__action" href="/senders">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"/><polyline points="22,6 12,13 2,6"/></svg>
                        Manage sender addresses
                     </a>`,
        });

        // SMS
        const smsCard = _card({
            key: 'sms',
            icon: ICONS.sms,
            title: 'SMS',
            sub: c.sms.provider || 'No gateway configured',
            on: c.sms.configured,
            explainer: 'Plain-text messaging over the SMS gateway. Required for SMS broadcasts once the SMS channel goes live in the send composer.',
            metaRows: [_row('Gateway', c.sms.provider), _row('Sender ID', c.sms.sender_id)],
        });

        // RCS
        const rcsCard = _card({
            key: 'rcs',
            icon: ICONS.rcs,
            title: 'RCS',
            sub: c.rcs.provider || 'No agent configured',
            on: c.rcs.configured,
            explainer: 'Rich Communication Services — branded agent with rich cards, carousels and suggested actions. Requires a verified RCS agent with the carrier.',
            metaRows: [_row('Agent', c.rcs.provider), _row('Agent ID', c.rcs.agent_id)],
        });

        r.innerHTML = `
            <div class="st-grid">
                ${emailCard}
                ${smsCard}
                ${rcsCard}
            </div>
            <p class="st-footnote">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="16" x2="12" y2="12"/><line x1="12" y1="8" x2="12.01" y2="8"/></svg>
                These settings are read-only here. Provider credentials are managed server-side by your administrator. Contact your system administrator to enable or change a channel.
            </p>`;
    }

    function _subProvider(label, on) {
        return `<div class="st-meta-row st-meta-row--prov">
            <span class="st-meta-row__k">${esc(label)}</span>
            <span class="st-prov-status st-prov-status--${on ? 'on' : 'off'}">${on ? 'Connected' : 'Off'}</span>
        </div>`;
    }

    return { esc, renderLoading, renderError, renderChannels };
})();

window.SettingsView = SettingsView;
