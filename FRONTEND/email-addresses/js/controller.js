/* email-addresses/js/controller.js — MailService */
'use strict';

const EmailAddressesController = (() => {

    async function init() {
        EmailAddressesView.renderLoading();
        await _load();
        _bindModal();
    }

    async function _load() {
        try {
            const data = await EmailAddressesModel.fetchEmailAddresses();
            data.length
                ? EmailAddressesView.render(data)
                : EmailAddressesView.renderEmpty();
        } catch (err) {
            console.error('EmailAddresses load error:', err);
            EmailAddressesView.renderError(err.message || 'Failed to load email addresses');
        }
    }

    function _bindModal() {
        document.getElementById('ea-modal-close')
            ?.addEventListener('click', EmailAddressesView.hideModal);

        document.getElementById('ea-modal-cancel')
            ?.addEventListener('click', EmailAddressesView.hideModal);

        document.getElementById('ea-modal')
            ?.addEventListener('click', (e) => {
                if (e.target === e.currentTarget) EmailAddressesView.hideModal();
            });

        document.getElementById('ea-add-form')
            ?.addEventListener('submit', async (e) => {
                e.preventDefault();
                const v = EmailAddressesView.getModalValues();
                v.mode === 'edit' ? await _handleEdit(v) : await _handleAdd(v);
            });
    }

    async function _handleAdd(v) {
        if (!v.senderName || !v.email) {
            EmailAddressesView.showModalError('Sender name and email address are required.');
            return;
        }
        if (!v.smtpPassword) {
            EmailAddressesView.showModalError('SMTP password is required.');
            return;
        }

        EmailAddressesView.setModalLoading(true);
        try {
            const result = await EmailAddressesModel.testAndAddEmailAddress(
                v.senderName, v.email, v.smtpPassword, v.mailServer, v.submissionPort
            );
            EmailAddressesView.hideModal();
            const msg = result.test_result
                ? `${result.test_result} — Address added.`
                : 'Address added successfully.';
            EmailAddressesView.showToast(msg, 'success');
            _rerender();
        } catch (err) {
            const msg = err.message || 'Failed to add email address';
            EmailAddressesView.showModalError(msg);
            EmailAddressesView.showToast(msg, 'error');
        } finally {
            EmailAddressesView.setModalLoading(false);
        }
    }

    async function _handleEdit(v) {
        if (!v.senderName || !v.email) {
            EmailAddressesView.showModalError('Sender name and email address are required.');
            return;
        }
        // Password is optional on edit — empty means keep existing

        EmailAddressesView.setModalLoading(true);
        try {
            const result = await EmailAddressesModel.updateEmailAddress(
                v.editId, v.senderName, v.email, v.smtpPassword, v.mailServer, v.submissionPort
            );
            EmailAddressesView.hideModal();
            const pwdNote = result.password_changed ? '' : ' (existing credentials retained)';
            const msg = result.test_result
                ? `${result.test_result}${pwdNote} — Changes saved.`
                : `Address updated successfully.${pwdNote}`;
            EmailAddressesView.showToast(msg, 'success');
            _rerender();
        } catch (err) {
            const msg = err.message || 'Failed to update email address';
            EmailAddressesView.showModalError(msg);
            EmailAddressesView.showToast(msg, 'error');
        } finally {
            EmailAddressesView.setModalLoading(false);
        }
    }

    function _rerender() {
        const data = EmailAddressesModel.getData();
        data.length
            ? EmailAddressesView.render(data)
            : EmailAddressesView.renderEmpty();
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', EmailAddressesController.init);
window.EmailAddressesController = EmailAddressesController;