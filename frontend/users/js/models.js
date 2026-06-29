/* users/js/models.js — NRS Campaign Tool user management data layer */
'use strict';

const UsersModel = (() => {
    const BASE = '/api/v1/users';

    async function list(params) {
        const qs = new URLSearchParams({
            search: params.search || '',
            page:   params.page  || 1,
            limit:  params.limit || 50,
        });
        return AuthManager.authRequest(`${BASE}?${qs}`);
    }

    async function add(body) {
        return AuthManager.authRequest(BASE, {
            method: 'POST',
            body:   JSON.stringify(body),
        });
    }

    async function setRole(id, isSuperAdmin) {
        return AuthManager.authRequest(`${BASE}/${id}/role`, {
            method: 'PUT',
            body:   JSON.stringify({ is_superadmin: isSuperAdmin }),
        });
    }

    async function remove(id, message) {
        return AuthManager.authRequest(`${BASE}/${id}`, {
            method: 'DELETE',
            body:   JSON.stringify({ message: message || '' }),
        });
    }

    return { list, add, setRole, remove };
})();

window.UsersModel = UsersModel;
