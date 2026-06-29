/* senders/js/controller.js — NRS Campaign Tool senders controller */
'use strict';

const SendersController = (() => {

    // ── state ─────────────────────────────────────────────────────────
    let _filterChannel  = '';
    let _filterProvider = '';

    // ── load ──────────────────────────────────────────────────────────
    async function load() {
        SendersView.renderLoading();
        try {
            const senders = await SendersModel.list(_filterChannel, _filterProvider);
            SendersView.renderTable(senders);
        } catch (err) {
            console.error('[Senders] load error:', err);
            SendersView.renderError(err.message);
        }
    }

    // ── add sender ───────────────────────────────────────────────────
    function openAdd() {
        SendersView.openAddModal(async (channel, provider) => {
            const v = SendersView.getModalValues();
            SendersView.clearModalError();
            SendersView.setModalBusy(true);

            try {
                if (channel === 'email' && provider === 'smtp') {
                    if (!v.address || !v.senderName || !v.mailServer || !v.username || !v.password) {
                        SendersView.showModalError('All SMTP fields are required.');
                        SendersView.setModalBusy(false);
                        return;
                    }
                    const json = await SendersModel.testAndAdd({
                        sender_name:     v.senderName,
                        address:         v.address,
                        reply_to:        v.replyTo,
                        mail_server:     v.mailServer,
                        submission_port: v.port,
                        tls_mode:        v.tlsMode,
                        username:        v.username,
                        smtp_password:   v.password,
                        is_default:      v.isDefault,
                    });
                    MSUI.modal.close();
                    ToastManager.success(json.message || 'Sender added and verified.');
                } else {
                    if (!v.address) {
                        SendersView.showModalError('Address / identifier is required.');
                        SendersView.setModalBusy(false);
                        return;
                    }
                    const json = await SendersModel.addSimple({
                        channel:      channel,
                        provider:     provider,
                        address:      v.address,
                        display_name: v.senderName,
                        reply_to:     v.replyTo,
                    });
                    MSUI.modal.close();
                    if (json.message) ToastManager.warning(json.message);
                    else ToastManager.success('Sender added.');
                }
                await load();
            } catch (err) {
                SendersView.setModalBusy(false);
                SendersView.showModalError(err.message || 'Failed to add sender.');
            }
        });
    }

    // ── set default ──────────────────────────────────────────────────
    async function setDefault(id, replyTo) {
        try {
            const json = await SendersModel.setDefault(id, replyTo);
            ToastManager.success(json.message || 'Default sender updated.');
            await load();
        } catch (err) {
            ToastManager.error(err.message || 'Could not update default sender.');
        }
    }

    // ── delete ───────────────────────────────────────────────────────
    function confirmDelete(id, address) {
        SendersView.openDeleteModal(id, address, async (senderId) => {
            try {
                const json = await SendersModel.remove(senderId);
                MSUI.modal.close();
                ToastManager.success(json.message || 'Sender deleted.');
                await load();
            } catch (err) {
                MSUI.modal.close();
                ToastManager.error(err.message || 'Could not delete sender.');
            }
        });
    }

    // ── event wiring ──────────────────────────────────────────────────
    function bind() {
        const app = document.getElementById('app');

        // Add button (inside page shell rendered by view)
        app.addEventListener('click', e => {
            if (e.target.closest('#snd-add-btn')) { openAdd(); return; }

            // Set default
            const defBtn = e.target.closest('[data-snd-setdefault]');
            if (defBtn) {
                setDefault(defBtn.dataset.sndSetdefault, defBtn.dataset.sndReplyto || '');
                return;
            }

            // Delete
            const delBtn = e.target.closest('[data-snd-delete]');
            if (delBtn) {
                confirmDelete(delBtn.dataset.sndDelete, delBtn.dataset.sndAddr || '');
                return;
            }

            // Retry on error state
            if (e.target.closest('[data-snd-retry]')) { load(); }
        });

        // Filter selects (re-fetch from API with updated params)
        app.addEventListener('change', e => {
            if (e.target.id === 'snd-filter-channel') {
                _filterChannel = e.target.value;
                load();
            } else if (e.target.id === 'snd-filter-provider') {
                _filterProvider = e.target.value;
                load();
            }
        });
    }

    // ── init ──────────────────────────────────────────────────────────
    function init() {
        if (!AuthManager.requireAuth()) return;
        SendersView.renderShell();
        bind();
        load();
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', SendersController.init);
window.SendersController = SendersController;
