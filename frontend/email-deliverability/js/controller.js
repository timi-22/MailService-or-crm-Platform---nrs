/* email-deliverability/js/controller.js — E-mailing Client */
'use strict';

const EmailDeliverabilityController = (() => {
    let _searchTimer = null;

    async function init() {
        EmailDeliverabilityView.renderShell();
        _bindControls();
        await _load();
    }

    function _bindControls() {
        // Debounced search — re-query 300ms after the last keystroke (resets to page 1).
        const search = document.getElementById('ed-search');
        if (search) {
            search.addEventListener('input', () => {
                clearTimeout(_searchTimer);
                _searchTimer = setTimeout(() => {
                    if (EmailDeliverabilityModel.setSearch(EmailDeliverabilityView.getSearchValue())) {
                        _load();
                    }
                }, 300);
            });
        }

        document.getElementById('ed-prev')?.addEventListener('click', () => {
            if (EmailDeliverabilityModel.prevPage()) _load();
        });
        document.getElementById('ed-next')?.addEventListener('click', () => {
            if (EmailDeliverabilityModel.nextPage()) _load();
        });
    }

    async function _load() {
        EmailDeliverabilityView.renderLoading();
        try {
            const items = await EmailDeliverabilityModel.fetchPage();
            EmailDeliverabilityView.renderStats();
            items.length
                ? EmailDeliverabilityView.renderTable(items)
                : EmailDeliverabilityView.renderEmpty();
            EmailDeliverabilityView.updatePager();
        } catch (err) {
            console.error('EmailDeliverability load error:', err);
            EmailDeliverabilityView.renderError(err.message || 'Failed to load deliverability ledger');
            EmailDeliverabilityView.showToast(err.message || 'Failed to load deliverability ledger', 'error');
        }
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', EmailDeliverabilityController.init);
window.EmailDeliverabilityController = EmailDeliverabilityController;
