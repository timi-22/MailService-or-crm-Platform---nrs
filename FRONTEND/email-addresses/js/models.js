/* email-addresses/js/models.js — MailService */
'use strict';

const EmailAddressesModel = (() => {
    let _data = [];

    // All requests go through AuthManager.authRequest which:
    //   1. Attaches Authorization: Bearer <token> automatically
    //   2. On 401 → silent refresh → retry once
    //   3. On second 401 → clears storage → redirects to /login
    //   4. Throws if !res.ok or !json.success
    async function apiFetch(url, options) {
        return AuthManager.authRequest(url, options);
    }

    /* Fetch full list */
    async function fetchEmailAddresses() {
        const json = await apiFetch('/api/v1/dashboard/email-addresses?limit=50');
        _data = json.data || [];
        return _data;
    }

    /* Fetch a single address by id */
    async function fetchEmailAddress(id) {
        const json = await apiFetch(`/api/v1/dashboard/email-addresses/${id}`);
        return json.data;
    }

    /* Add new address — tests SMTP before saving */
    async function testAndAddEmailAddress(senderName, email, smtpPassword, mailServer, submissionPort) {
        const json = await apiFetch('/api/v1/dashboard/email-addresses/test-and-add', {
            method:  'POST',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify({
                sender_name:     senderName,
                address:         email,
                smtp_password:   smtpPassword,
                mail_server:     mailServer,
                submission_port: parseInt(submissionPort, 10),
            }),
        });
        await fetchEmailAddresses();
        return json;
    }

    /* Edit existing address — password optional (empty = keep existing) */
    async function updateEmailAddress(id, senderName, email, smtpPassword, mailServer, submissionPort) {
        const payload = {
            sender_name:     senderName,
            address:         email,
            mail_server:     mailServer,
            submission_port: parseInt(submissionPort, 10),
        };
        if (smtpPassword) payload.smtp_password = smtpPassword;

        const json = await apiFetch(`/api/v1/dashboard/email-addresses/${id}`, {
            method:  'PUT',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify(payload),
        });
        await fetchEmailAddresses();
        return json;
    }

    function getData()    { return _data; }

    function getStats() {
        return {
            total: _data.length,
            sent:  _data.reduce((s, e) => s + (e.sent_count || 0), 0),
        };
    }

    function getMaxSent() {
        if (!_data.length) return 0;
        return Math.max(..._data.map(e => e.sent_count || 0));
    }

    return {
        fetchEmailAddresses,
        fetchEmailAddress,
        testAndAddEmailAddress,
        updateEmailAddress,
        getData,
        getStats,
        getMaxSent,
    };
})();

window.EmailAddressesModel = EmailAddressesModel;