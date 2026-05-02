/* profile/js/controller.js — MailService */
'use strict';

const ProfileController = (() => {

    async function init() {
        ProfileView.renderLoading();

        try {
            const [profile, isSuperAdmin] = await Promise.all([
                ProfileModel.fetchProfile(),
                ProfileModel.fetchSuperAdminStatus()
            ]);
            ProfileView.renderProfile(profile, isSuperAdmin);
        } catch (err) {
            console.error('Profile load error:', err);
            if (typeof ToastManager !== 'undefined') {
                ToastManager.error('Failed to load profile. Please refresh.');
            }
        }

        _bindModals();
    }

    function _bindModals() {
        /* ── Edit modal ────────────────────────────────────────── */
        document.getElementById('pf-edit-close')
            ?.addEventListener('click', ProfileView.hideEditModal);
        document.getElementById('pf-edit-cancel')
            ?.addEventListener('click', ProfileView.hideEditModal);
        document.getElementById('pf-edit-modal')
            ?.addEventListener('click', (e) => {
                if (e.target === e.currentTarget) ProfileView.hideEditModal();
            });
        document.getElementById('pf-edit-form')
            ?.addEventListener('submit', async (e) => {
                e.preventDefault();
                await _handleEditSubmit();
            });

        /* ── Invite modal ──────────────────────────────────────── */
        document.getElementById('pf-invite-close')
            ?.addEventListener('click', ProfileView.hideInviteModal);
        document.getElementById('pf-invite-cancel')
            ?.addEventListener('click', ProfileView.hideInviteModal);
        document.getElementById('pf-invite-modal')
            ?.addEventListener('click', (e) => {
                if (e.target === e.currentTarget) ProfileView.hideInviteModal();
            });
        document.getElementById('pf-invite-form')
            ?.addEventListener('submit', async (e) => {
                e.preventDefault();
                await _handleInviteSubmit();
            });

        /* ── Delete modal ──────────────────────────────────────── */
        document.getElementById('pf-delete-close')
            ?.addEventListener('click', ProfileView.hideDeleteModal);
        document.getElementById('pf-delete-cancel')
            ?.addEventListener('click', ProfileView.hideDeleteModal);
        document.getElementById('pf-delete-modal')
            ?.addEventListener('click', (e) => {
                if (e.target === e.currentTarget) ProfileView.hideDeleteModal();
            });
        document.getElementById('pf-delete-submit')
            ?.addEventListener('click', async () => {
                await _handleDeleteSubmit();
            });
    }

    /* ── Edit handler ─────────────────────────────────────────── */
    async function _handleEditSubmit() {
        const v = ProfileView.getEditValues();

        if (!v.rank && !v.unit && !v.tax_office) {
            ProfileView.showEditError('Please fill in at least one field.');
            return;
        }

        ProfileView.setEditLoading(true);
        try {
            const result = await ProfileModel.updateProfile(v);
            ProfileView.hideEditModal();
            ProfileView.showToast('Profile updated successfully.', 'success');
            // Re-render with fresh data
            ProfileView.renderProfile(result.data, ProfileModel.isSuperAdmin());
            _bindModals();
        } catch (err) {
            ProfileView.showEditError(err.message || 'Failed to update profile.');
        } finally {
            ProfileView.setEditLoading(false);
        }
    }

    /* ── Invite handler ───────────────────────────────────────── */
    async function _handleInviteSubmit() {
        const v = ProfileView.getInviteValues();

        if (!v.name) {
            ProfileView.showInviteError('Full name is required.');
            return;
        }
        if (!v.email) {
            ProfileView.showInviteError('Email address is required.');
            return;
        }
        if (!v.tax_office) {
            ProfileView.showInviteError('Tax office is required.');
            return;
        }

        ProfileView.setInviteLoading(true);
        try {
            const result = await ProfileModel.inviteUser(v);
            ProfileView.hideInviteModal();
            ProfileView.showToast(
                result.message || `Invite sent to ${v.email}. They will receive SSO login instructions.`,
                'success'
            );
        } catch (err) {
            ProfileView.showInviteError(err.message || 'Failed to send invitation.');
        } finally {
            ProfileView.setInviteLoading(false);
        }
    }

    /* ── Delete handler ───────────────────────────────────────── */
    async function _handleDeleteSubmit() {
        const confirmation = ProfileView.getDeleteConfirmation();

        // Button is only enabled when prefix + IR number are present,
        // so this is just a safety net.
        if (!confirmation) return;

        ProfileView.setDeleteLoading(true);
        try {
            await ProfileModel.deleteAccount(confirmation);
            ProfileView.hideDeleteModal();
            ProfileView.showToast('Account deletion recorded. Redirecting…', 'success');
            setTimeout(() => { window.location.href = '/home'; }, 1800);
        } catch (err) {
            ProfileView.showDeleteError(err.message || 'Failed to record deletion. Please try again.');
            // Re-enable the submit button so user can retry
            const btn = document.getElementById('pf-delete-submit');
            if (btn) btn.disabled = false;
        } finally {
            ProfileView.setDeleteLoading(false);
        }
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', ProfileController.init);
window.ProfileController = ProfileController;