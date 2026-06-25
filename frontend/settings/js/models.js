/* ============================================================
   settings/js/models.js  —  E-mailing Client channel & provider settings
   Reads channel configuration; normalises a forgiving response shape.
   ============================================================ */
'use strict';

const SettingsModel = (() => {

    const _s = {
        raw: null,
        channels: null,   // normalised { email:{...}, sms:{...}, rcs:{...} }
    };

    const get = k => _s[k];

    function _get(url) { return AuthManager.authRequest(url); }

    // Coerce a variety of truthy server encodings to a real boolean.
    function _bool(v) {
        if (v === true) return true;
        if (typeof v === 'string') return ['true', 'configured', 'enabled', 'active', 'on', 'yes'].includes(v.toLowerCase());
        return false;
    }

    // The backend may return data:{email:{smtp,mailgun}, sms:{configured}, rcs:{configured}}
    // or a flatter shape. Normalise everything the view needs here.
    function _normalize(data) {
        data = data || {};
        const email = data.email || {};
        const sms   = data.sms   || {};
        const rcs   = data.rcs   || {};

        const smtp    = _bool(email.smtp != null ? email.smtp : email.smtp_configured);
        const mailgun = _bool(email.mailgun != null ? email.mailgun : email.mailgun_configured);

        return {
            email: {
                smtp,
                mailgun,
                configured: smtp || mailgun || _bool(email.configured),
                provider: smtp && mailgun ? 'SMTP + Mailgun' : smtp ? 'SMTP' : mailgun ? 'Mailgun' : null,
                from_address: email.from_address || email.from || null,
            },
            sms: {
                configured: _bool(sms.configured != null ? sms.configured : sms.enabled),
                provider: sms.provider || sms.gateway || null,
                sender_id: sms.sender_id || sms.sender || null,
            },
            rcs: {
                configured: _bool(rcs.configured != null ? rcs.configured : rcs.enabled),
                provider: rcs.provider || rcs.agent || null,
                agent_id: rcs.agent_id || rcs.agent || null,
            },
        };
    }

    async function fetchChannels() {
        const json = await _get('/api/v1/settings/channels');
        _s.raw = json.data || json.channels || {};
        _s.channels = _normalize(_s.raw);
        return _s.channels;
    }

    return { get, fetchChannels };
})();

window.SettingsModel = SettingsModel;
