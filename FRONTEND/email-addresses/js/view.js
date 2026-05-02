/* email-addresses/js/view.js — MailService */
'use strict';

const EmailAddressesView = (() => {
    const mount = () => document.getElementById('app');

    function _esc(str) {
        const d = document.createElement('div');
        d.textContent = String(str ?? '');
        return d.innerHTML;
    }

    function _fmt(n) {
        return Number(n || 0).toLocaleString();
    }

    /* Header */
    function _renderHeader() {
        return `
            <div class="ea-header">
                <div class="ea-header__left">
                    <span class="ea-header__eyebrow">MailService</span>
                    <h1 class="ea-header__title">Email Addresses</h1>
                    <p class="ea-header__sub">Sender addresses and their usage statistics</p>
                </div>
                <button class="ea-btn ea-btn--primary" id="ea-add-btn">+ Add Address</button>
            </div>
        `;
    }

    /* Stats */
    function _renderStats(stats) {
        return `
            <div class="ea-stats">
                <div class="ea-stat">
                    <div class="ea-stat__label">Addresses</div>
                    <div class="ea-stat__value">${stats.total}</div>
                </div>
                <div class="ea-stat">
                    <div class="ea-stat__label">Total Sent</div>
                    <div class="ea-stat__value">${_fmt(stats.sent)}</div>
                </div>
            </div>
        `;
    }

    /* Table — each row has an Edit button */
    function _renderTable(data) {
        const max = EmailAddressesModel.getMaxSent();

        const rows = data.map((item, idx) => {
            const pct = max > 0 ? ((item.sent_count || 0) / max) * 100 : 0;
            return `
                <tr>
                    <td class="td-idx">${idx + 1}</td>
                    <td><span class="ea-table__sender">${_esc(item.sender_name || '—')}</span></td>
                    <td><span class="ea-table__email">${_esc(item.address)}</span></td>
                    <td><span class="ea-table__count">${_fmt(item.sent_count)}</span></td>
                    <td>
                        <div class="ea-table__usage">
                            <div class="ea-usage-bar">
                                <div class="ea-usage-bar__fill" style="width:${pct.toFixed(1)}%"></div>
                            </div>
                            <span class="ea-usage-pct">${Math.round(pct)}%</span>
                        </div>
                    </td>
                    <td>
                        <button class="ea-btn ea-btn--edit"
                                data-id="${_esc(item.id)}"
                                data-idx="${idx}"
                                title="Edit this address">
                            Edit
                        </button>
                    </td>
                </tr>
            `;
        }).join('');

        return `
            <div class="ea-table-section">
                <div class="ea-section-head">
                    <span class="ea-section-label">All Addresses</span>
                    <div class="ea-section-line"></div>
                </div>
                <div class="ea-table-card">
                    <div class="ea-table-wrap">
                        <table class="ea-table">
                            <thead>
                                <tr>
                                    <th>#</th>
                                    <th>Sender Name</th>
                                    <th>Address</th>
                                    <th>Sent</th>
                                    <th>Usage</th>
                                    <th></th>
                                </tr>
                            </thead>
                            <tbody>${rows}</tbody>
                        </table>
                    </div>
                </div>
            </div>
        `;
    }

    /* Page shell */
    function _page(bodyHtml) {
        return `
            <div class="ea-page">
                <div class="ea-container ms-container">
                    ${_renderHeader()}
                    ${bodyHtml}
                </div>
            </div>
        `;
    }

    /* Public render states */
    function renderLoading() {
        const el = mount();
        if (!el) return;
        el.innerHTML = _page(`
            <div class="ea-loading">
                <div class="ea-loading__spinner"></div>
                <span>Loading addresses&hellip;</span>
            </div>
        `);
        _bindAddBtn();
    }

    function renderError(message) {
        const el = mount();
        if (!el) return;
        el.innerHTML = _page(`<div class="ea-error">${_esc(message || 'Something went wrong.')}</div>`);
        _bindAddBtn();
    }

    function renderEmpty() {
        const el = mount();
        if (!el) return;
        const stats = EmailAddressesModel.getStats();
        el.innerHTML = _page(`
            ${_renderStats(stats)}
            <div class="ea-empty">No email addresses yet. Add one above.</div>
        `);
        _bindAddBtn();
    }

    function render(data) {
        const el = mount();
        if (!el) return;
        const stats = EmailAddressesModel.getStats();
        el.innerHTML = _page(`
            ${_renderStats(stats)}
            ${_renderTable(data)}
        `);
        _bindAddBtn();
        _bindEditBtns();
    }

    function _bindAddBtn() {
        document.getElementById('ea-add-btn')
            ?.addEventListener('click', () => showModal('add'));
    }

    function _bindEditBtns() {
        document.querySelectorAll('.ea-btn--edit').forEach(btn => {
            btn.addEventListener('click', () => {
                const id = btn.dataset.id;
                if (id) showModal('edit', id);
            });
        });
    }

    /* ── Modal ─────────────────────────────────────────────────────
       mode: 'add' | 'edit'
       In edit mode we fetch the address from the backend and pre-fill.
    ────────────────────────────────────────────────────────────── */
    async function showModal(mode, id) {
        const overlay  = document.getElementById('ea-modal');
        const titleEl  = document.getElementById('ea-modal-title');
        const submitEl = document.getElementById('ea-submit-text');
        const pwdField = document.getElementById('ea-pwd-field');
        const pwdHint  = document.getElementById('ea-pwd-hint');
        const pwdInput = document.getElementById('ea-smtp-password');
        const modeInput = document.getElementById('ea-modal-mode');
        const idInput   = document.getElementById('ea-modal-edit-id');

        if (!overlay) return;

        // Reset the form first
        _clearModal();

        if (mode === 'edit') {
            titleEl.textContent  = 'Edit Email Address';
            submitEl.textContent = 'Save Changes';
            pwdHint.style.display = 'block';
            pwdInput.required     = false;
            pwdInput.placeholder  = 'Leave blank to keep existing password';
            modeInput.value = 'edit';
            idInput.value   = id;

            // Show overlay immediately, then load data
            overlay.style.display = 'flex';
            setModalLoading(true);

            try {
                const ea = await EmailAddressesModel.fetchEmailAddress(id);
                document.getElementById('ea-sender-name').value   = ea.sender_name   || '';
                document.getElementById('ea-email').value          = ea.address        || '';
                document.getElementById('ea-mail-server').value   = ea.mail_server    || 'smtp-mail.outlook.com';
                document.getElementById('ea-submission-port').value = ea.submission_port || 587;
            } catch (err) {
                showModalError(`Failed to load address details: ${err.message}`);
            } finally {
                setModalLoading(false);
            }
        } else {
            titleEl.textContent  = 'Add Email Address';
            submitEl.textContent = 'Add Address';
            pwdHint.style.display = 'none';
            pwdInput.required     = true;
            pwdInput.placeholder  = '••••••••';
            modeInput.value = 'add';
            idInput.value   = '';
            overlay.style.display = 'flex';
        }
    }

    function hideModal() {
        const el = document.getElementById('ea-modal');
        if (el) el.style.display = 'none';
        _clearModal();
    }

    function _clearModal() {
        ['ea-sender-name', 'ea-email', 'ea-smtp-password'].forEach(id => {
            const el = document.getElementById(id);
            if (el) el.value = '';
        });
        const err = document.getElementById('ea-modal-error');
        if (err) err.style.display = 'none';
    }

    function setModalLoading(on) {
        const text    = document.getElementById('ea-submit-text');
        const spinner = document.getElementById('ea-submit-spinner');
        const btn     = document.getElementById('ea-modal-submit');
        if (text)    text.style.display    = on ? 'none' : 'inline';
        if (spinner) spinner.style.display = on ? 'inline-block' : 'none';
        if (btn)     btn.disabled          = on;
    }

    function showModalError(msg) {
        const el = document.getElementById('ea-modal-error');
        if (!el) return;
        el.textContent = msg;
        el.style.display = 'block';
    }

    function getModalValues() {
        return {
            mode:           document.getElementById('ea-modal-mode')?.value    || 'add',
            editId:         document.getElementById('ea-modal-edit-id')?.value || '',
            senderName:    (document.getElementById('ea-sender-name')?.value   || '').trim(),
            email:         (document.getElementById('ea-email')?.value         || '').trim(),
            smtpPassword:   document.getElementById('ea-smtp-password')?.value || '',
            mailServer:    (document.getElementById('ea-mail-server')?.value   || 'smtp-mail.outlook.com').trim(),
            submissionPort: document.getElementById('ea-submission-port')?.value || '587'
        };
    }

    /* Toast */
    function showToast(message, type) {
        if (typeof ToastManager !== 'undefined') {
            type === 'success' ? ToastManager.success(message) : ToastManager.error(message);
            return;
        }
        const existing = document.querySelector('.ea-toast');
        if (existing) existing.remove();
        const t = document.createElement('div');
        t.style.cssText = `
            position:fixed;bottom:1.5rem;right:1.5rem;z-index:3000;
            padding:0.5rem 1rem;border-radius:8px;font-size:0.75rem;font-weight:600;
            color:#fff;box-shadow:0 8px 24px rgba(0,0,0,0.18);
            background:${type === 'success' ? '#16a34a' : '#b91c1c'};
        `;
        t.textContent = message;
        document.body.appendChild(t);
        setTimeout(() => t.remove(), 5000);
    }

    return {
        render, renderLoading, renderError, renderEmpty,
        showModal, hideModal, setModalLoading, showModalError,
        getModalValues, showToast
    };
})();

window.EmailAddressesView = EmailAddressesView;