/* ============================================================
   globals/ui.js  —  NRS Campaign Tool shared UI helpers (window.MSUI)
   Formatting, page-size dropdown, CSV export, phone cleaning, status
   badges, and a singleton modal. Loaded after global.js on every
   authenticated page; consumed by every page controller/view so the
   look & behaviour stay consistent.
   ============================================================ */
'use strict';

const MSUI = (() => {

    /* ── Escaping ────────────────────────────────────────────────────── */
    function esc(s) {
        return String(s == null ? '' : s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }
    function escAttr(s) { return esc(s); }

    /* ── Formatting ──────────────────────────────────────────────────── */
    function _parseDate(v) {
        if (!v) return null;
        if (typeof v === 'string' && v.indexOf('0001-01-01') === 0) return null;
        const d = new Date(v);
        return isNaN(d.getTime()) ? null : d;
    }
    function fmtDate(v) {
        const d = _parseDate(v);
        return d ? d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' }) : '—';
    }
    function fmtDateTime(v) {
        const d = _parseDate(v);
        return d ? d.toLocaleString(undefined, { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }) : '—';
    }
    function fmtNum(n) { return (n == null || n === '') ? '—' : Number(n).toLocaleString(); }
    function fmtPct(r) { return (r == null || r === '') ? '—' : Number(r).toFixed(1) + '%'; }
    function truncate(s, n) {
        s = String(s == null ? '' : s);
        n = n || 80;
        return s.length > n ? s.slice(0, n - 1) + '…' : s;
    }

    function debounce(fn, ms) {
        let t;
        return function (...a) { clearTimeout(t); t = setTimeout(() => fn.apply(this, a), ms || 300); };
    }

    /* ── Page-size dropdown (README ladder: 50/100/200/500/1000) ─────── */
    const PAGE_SIZES = [50, 100, 200, 500, 1000];
    function pageSizeSelectHTML(current, attrs) {
        current = Number(current) || 50;
        const opts = PAGE_SIZES.map(n =>
            `<option value="${n}"${n === current ? ' selected' : ''}>${n} / page</option>`).join('');
        return `<select class="ms-select ms-page-size" ${attrs || ''}>${opts}</select>`;
    }

    /* ── CSV export ──────────────────────────────────────────────────── */
    function _csvCell(v) {
        const s = v == null ? '' : String(v);
        return /[",\r\n]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s;
    }
    // columns: [{ label, key } | { label, value: row => any }]
    function toCSV(rows, columns) {
        const head = columns.map(c => _csvCell(c.label)).join(',');
        const body = (rows || []).map(r =>
            columns.map(c => _csvCell(typeof c.value === 'function' ? c.value(r) : r[c.key])).join(',')
        ).join('\r\n');
        return head + '\r\n' + body;
    }
    function downloadCSV(filename, csv) {
        const blob = new Blob(['﻿' + csv], { type: 'text/csv;charset=utf-8;' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url; a.download = filename;
        document.body.appendChild(a); a.click(); a.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
    }

    /* ── Phone cleaning (README: digits + a single leading +) ────────── */
    function cleanPhone(raw) {
        const s = String(raw == null ? '' : raw).trim();
        const plus = s.charAt(0) === '+';
        return (plus ? '+' : '') + s.replace(/\D/g, '');
    }

    /* ── Status badge ────────────────────────────────────────────────── */
    const STATUS_TONE = {
        scheduled: 'info', queued: 'info', sending: 'info', retrying: 'info',
        sent: 'good', delivered: 'good', active: 'good',
        clicked: 'accent',
        failed: 'bad', bounced: 'bad', suppressed: 'bad', disabled: 'muted',
    };
    function statusBadge(status) {
        const k = String(status || '').toLowerCase();
        const tone = STATUS_TONE[k] || 'muted';
        return `<span class="ms-badge ms-badge--${tone}">${esc(status || '—')}</span>`;
    }
    function badge(text, tone) { return `<span class="ms-badge ms-badge--${tone || 'muted'}">${esc(text)}</span>`; }

    /* ── State fragments ─────────────────────────────────────────────── */
    function spinner(label) {
        return `<div class="ms-loading"><div class="ms-spinner"></div><span>${esc(label || 'Loading…')}</span></div>`;
    }
    function emptyState(title, sub) {
        return `<div class="ms-empty"><div class="ms-empty__title">${esc(title || 'Nothing here yet')}</div>${sub ? `<div class="ms-empty__sub">${esc(sub)}</div>` : ''}</div>`;
    }
    function errorState(msg, retryAttr) {
        return `<div class="ms-empty ms-empty--error"><div class="ms-empty__title">Something went wrong</div><div class="ms-empty__sub">${esc(msg || 'Please try again.')}</div>${retryAttr ? `<button class="ms-btn ms-btn--ghost" ${retryAttr}>Retry</button>` : ''}</div>`;
    }

    /* ── Singleton modal ─────────────────────────────────────────────── */
    const modal = (() => {
        let _host = null, _onClose = null;

        function _ensure() {
            if (_host) return _host;
            _host = document.createElement('div');
            _host.className = 'ms-modal-host no-print';
            _host.id = 'ms-modal-host';
            _host.innerHTML =
                '<div class="ms-modal-backdrop"></div>' +
                '<div class="ms-modal" role="dialog" aria-modal="true" aria-labelledby="ms-modal-title">' +
                  '<div class="ms-modal__head">' +
                    '<h2 class="ms-modal__title" id="ms-modal-title"></h2>' +
                    '<button class="ms-modal__close no-print" aria-label="Close">&times;</button>' +
                  '</div>' +
                  '<div class="ms-modal__body" id="ms-modal-body"></div>' +
                  '<div class="ms-modal__foot no-print" id="ms-modal-foot"></div>' +
                '</div>';
            document.body.appendChild(_host);
            _host.querySelector('.ms-modal-backdrop').addEventListener('click', close);
            _host.querySelector('.ms-modal__close').addEventListener('click', close);
            document.addEventListener('keydown', e => {
                if (e.key === 'Escape' && _host.classList.contains('is-open')) close();
            });
            return _host;
        }

        // opts: { title, body, footer, size('sm'|'lg'|'xl'), onClose }
        function open(opts) {
            opts = opts || {};
            const h = _ensure();
            h.querySelector('#ms-modal-title').innerHTML = opts.title || '';
            const body = h.querySelector('#ms-modal-body');
            body.innerHTML = opts.body || '';
            const foot = h.querySelector('#ms-modal-foot');
            foot.innerHTML = opts.footer || '';
            foot.style.display = opts.footer ? '' : 'none';
            const panel = h.querySelector('.ms-modal');
            panel.className = 'ms-modal' + (opts.size ? ' ms-modal--' + opts.size : '');
            _onClose = opts.onClose || null;
            h.classList.add('is-open');
            document.body.classList.add('ms-modal-locked');
            return { close, host: h, body, foot };
        }

        function close() {
            if (!_host) return;
            _host.classList.remove('is-open');
            document.body.classList.remove('ms-modal-locked');
            const cb = _onClose; _onClose = null;
            if (cb) { try { cb(); } catch (_) {} }
        }

        function isOpen() { return !!_host && _host.classList.contains('is-open'); }

        return { open, close, isOpen };
    })();

    return {
        esc, escAttr,
        fmtDate, fmtDateTime, fmtNum, fmtPct, truncate, debounce,
        PAGE_SIZES, pageSizeSelectHTML,
        toCSV, downloadCSV,
        cleanPhone,
        statusBadge, badge,
        spinner, emptyState, errorState,
        modal,
    };
})();

window.MSUI = MSUI;
