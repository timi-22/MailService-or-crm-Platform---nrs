/* senders/js/models.js — NRS Campaign Tool senders data layer */
'use strict';

const SendersModel = (() => {

    const BASE = '/api/v1/senders';

    async function list(channel, provider) {
        const params = new URLSearchParams();
        if (channel)  params.set('channel',  channel);
        if (provider) params.set('provider', provider);
        const qs = params.toString();
        const json = await AuthManager.authRequest(BASE + (qs ? '?' + qs : ''));
        return json.senders || [];
    }

    // POST /api/v1/senders/test-and-add  → 201 { success, message, test_result, data }
    // 422 = SMTP test failed (show message, keep modal open); 400 = bad body
    async function testAndAdd(payload) {
        const res  = await AuthManager.authFetch(BASE + '/test-and-add', {
            method: 'POST',
            body:   JSON.stringify(payload),
        });
        const json = await res.json();
        if (!json.success) throw Object.assign(new Error(json.message || 'Request failed'), { status: res.status, json });
        return json;
    }

    // POST /api/v1/senders  → 201 { success, message, data:Sender }
    // 409 duplicate; 422 validation
    async function addSimple(payload) {
        const res  = await AuthManager.authFetch(BASE, {
            method: 'POST',
            body:   JSON.stringify(payload),
        });
        const json = await res.json();
        if (!json.success) throw Object.assign(new Error(json.message || 'Request failed'), { status: res.status, json });
        return json;
    }

    // PUT /api/v1/senders/:id/default  → { success, message, data:Sender }
    async function setDefault(id, replyTo) {
        const body = {};
        if (replyTo) body.reply_to = replyTo;
        return AuthManager.authRequest(BASE + '/' + id + '/default', {
            method: 'PUT',
            body:   JSON.stringify(body),
        });
    }

    // DELETE /api/v1/senders/:id  → { success, message }
    async function remove(id) {
        return AuthManager.authRequest(BASE + '/' + id, { method: 'DELETE' });
    }

    return { list, testAndAdd, addSimple, setDefault, remove };
})();

window.SendersModel = SendersModel;
