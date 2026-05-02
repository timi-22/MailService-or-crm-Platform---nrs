/* login/js/models.js — MailService */
'use strict';

const LoginModel = (() => {

    /* After SSO callback, backend redirects to /login?token=abcd&refresh=qwiue&...
       This reads those params and saves them to localStorage via AuthManager. */
    function handleCallbackParams() {
        const p = new URLSearchParams(window.location.search);
        const access  = p.get('token');
        const refresh = p.get('refresh');
        const user    = {
            id:         p.get('id')         || '',
            name:       p.get('name')        || '',
            email:      p.get('email')       || '',
            rank:       p.get('rank')        || '',
            is_head:    p.get('is_head')     || '',
            unit:       p.get('unit')        || '',
            tax_office: p.get('tax_office')  || '',
        };

        if (access) {
            AuthManager.saveTokens(access, refresh, user);
            // Clean the URL so tokens don't sit in history
            window.history.replaceState({}, '', '/login');
            return true;
        }
        return false;
    }

    return { handleCallbackParams };
})();

window.LoginModel = LoginModel;