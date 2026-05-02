/* profile/js/models.js — MailService */
'use strict';

const ProfileModel = (() => {
    let _profile      = null;
    let _isSuperAdmin = false;

    // All requests go through AuthManager.authRequest which:
    //   1. Attaches Authorization: Bearer <token> automatically
    //   2. On 401 → silent refresh → retry once
    //   3. On second 401 → clears storage → redirects to /login
    //   4. Throws if !res.ok or !json.success
    async function apiFetch(url, options) {
        return AuthManager.authRequest(url, options);
    }

    /* Fetch current user profile */
    async function fetchProfile() {
        const json = await apiFetch('/api/v1/profile');
        _profile = json.data;
        return _profile;
    }

    /* Fetch super-admin status */
    async function fetchSuperAdminStatus() {
        const json = await apiFetch('/api/v1/auth/is-superadmin');
        _isSuperAdmin = !!json.is_superadmin;
        return _isSuperAdmin;
    }

    /* Edit profile — name and email are NOT editable */
    async function updateProfile(payload) {
        const json = await apiFetch('/api/v1/profile/update', {
            method:  'PUT',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify(payload),
        });
        _profile = json.data;
        return json;
    }

    /* Invite new user */
    async function inviteUser(payload) {
        return apiFetch('/api/v1/profile/invite', {
            method:  'POST',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify(payload),
        });
    }

    /* Delete account — requires typed confirmation phrase */
    async function deleteAccount(confirmation) {
        return apiFetch('/api/v1/profile/delete', {
            method:  'DELETE',
            headers: { 'Content-Type': 'application/json' },
            body:    JSON.stringify({ confirmation }),
        });
    }

    function getProfile()   { return _profile; }
    function isSuperAdmin() { return _isSuperAdmin; }

    function buildDeletePhrase() {
        return 'YES, DELETE MY ACCOUNT';
    }

    return {
        fetchProfile,
        fetchSuperAdminStatus,
        updateProfile,
        inviteUser,
        deleteAccount,
        getProfile,
        isSuperAdmin,
        buildDeletePhrase,
    };
})();

window.ProfileModel = ProfileModel;