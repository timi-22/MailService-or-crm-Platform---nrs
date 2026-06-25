/* ============================================================
   settings/js/controller.js  —  E-mailing Client channel & provider settings
   Wires SettingsModel ↔ SettingsView.
   ============================================================ */
'use strict';

const SettingsController = (() => {

    const M = SettingsModel;
    const V = SettingsView;

    async function init() {
        if (!AuthManager.requireAuth()) return;
        document.getElementById('st-refresh-btn')?.addEventListener('click', _load);
        // delegated retry button (re-rendered on error)
        document.getElementById('st-region')?.addEventListener('click', e => {
            if (e.target.closest('#st-error-retry')) _load();
        });
        await _load();
    }

    async function _load() {
        V.renderLoading();
        try {
            const channels = await M.fetchChannels();
            V.renderChannels(channels);
        } catch (err) {
            console.error('[Settings] load failed:', err);
            V.renderError(err.message);
        }
    }

    return { init };
})();

document.addEventListener('DOMContentLoaded', SettingsController.init);
window.SettingsController = SettingsController;
