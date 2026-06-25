/* ============================================================
   past-emails/js/models.js — E-mailing Client
   Data layer: fetches past email logs from API.
   All API calls use AuthManager (Bearer token + auto-refresh).
   ============================================================ */
'use strict';

const PastEmailsModel = (() => {

    const PAGE_SIZE = 50;

    let _logs        = [];
    let _filtered    = [];
    let _currentPage = 1;
    let _sortCol     = 'timestamp';
    let _sortDir     = 'desc';

    let _filters = {
        fromAddress:   '',
        toAddress:     '',
        subject:       '',
        dateFrom:      '',
        dateTo:        '',
        status:        '',
        hasAttachment: '',
        office:        '',
    };

    // ── Internal API helper ───────────────────────────────────────────
    // AuthManager.authFetch: attaches Bearer token, handles 401 refresh,
    // redirects to /login on persistent 401. Returns raw Response.
    // We use authFetch (not authRequest) here because we want to handle
    // the json parsing ourselves and gracefully handle non-success bodies.

    async function _get(url) {
        const res  = await AuthManager.authFetch(url);
        const data = await res.json();
        return data;
    }

    // ── API ───────────────────────────────────────────────────────────

    async function fetchLogs(params = {}) {
        const qs   = new URLSearchParams(params).toString();
        const data = await _get(`/api/v1/past-emails/logs?${qs}`);
        if (data.success) {
            _logs = data.logs || [];
            applyFilters();
        }
        return data;
    }

    async function fetchSummary(params = {}) {
        const qs   = new URLSearchParams(params).toString();
        const data = await _get(`/api/v1/past-emails/summary?${qs}`);
        return data.success ? data.summary : null;
    }

    async function fetchGrouped(params = {}) {
        const qs   = new URLSearchParams(params).toString();
        const data = await _get(`/api/v1/past-emails/grouped?${qs}`);
        return data.success ? data.groups : [];
    }

    // ── Filtering & sorting ───────────────────────────────────────────

    function setFilter(key, val) {
        _filters[key] = val;
        _currentPage  = 1;
        applyFilters();
    }

    function getFilters()  { return { ..._filters }; }

    function clearFilters() {
        _filters = {
            fromAddress: '', toAddress: '', subject: '',
            dateFrom: '', dateTo: '', status: '', hasAttachment: '', office: '',
        };
        _currentPage = 1;
        applyFilters();
    }

    // Distinct office ids present in the loaded logs, ascending — the option set
    // for the Office filter. A NATIONAL/REGIONAL officer sees every office that has
    // sent mail within their coverage; an OFFICE officer sees only their own.
    function getOfficeOptions() {
        const set = new Set();
        _logs.forEach(l => { if (l.office_id) set.add(l.office_id); });
        return [...set].sort((a, b) => a - b);
    }

    function applyFilters() {
        _filtered = _logs.filter(log => {
            if (_filters.fromAddress && !log.from_address.toLowerCase().includes(_filters.fromAddress.toLowerCase())) return false;
            if (_filters.toAddress   && !log.to_address.toLowerCase().includes(_filters.toAddress.toLowerCase()))     return false;
            if (_filters.subject     && !log.subject.toLowerCase().includes(_filters.subject.toLowerCase()))           return false;
            if (_filters.status      && log.status !== _filters.status)                                                return false;
            if (_filters.office      && String(log.office_id) !== _filters.office)                                     return false;
            if (_filters.hasAttachment !== '' && String(log.has_attachment) !== _filters.hasAttachment)                return false;
            if (_filters.dateFrom) {
                if (new Date(log.timestamp) < new Date(_filters.dateFrom)) return false;
            }
            if (_filters.dateTo) {
                if (new Date(log.timestamp) > new Date(_filters.dateTo + 'T23:59:59')) return false;
            }
            return true;
        });
        _applySort();
    }

    function setSort(col) {
        _sortDir = (_sortCol === col && _sortDir === 'asc') ? 'desc' : 'asc';
        if (_sortCol !== col) { _sortCol = col; _sortDir = 'desc'; }
        _applySort();
    }

    function _applySort() {
        _filtered.sort((a, b) => {
            let av = a[_sortCol], bv = b[_sortCol];
            if (typeof av === 'string') av = av.toLowerCase();
            if (typeof bv === 'string') bv = bv.toLowerCase();
            if (av < bv) return _sortDir === 'asc' ? -1 : 1;
            if (av > bv) return _sortDir === 'asc' ?  1 : -1;
            return 0;
        });
    }

    // ── Pagination ────────────────────────────────────────────────────

    function getPage(page) {
        _currentPage  = Math.max(1, Math.min(page, getTotalPages()));
        const start   = (_currentPage - 1) * PAGE_SIZE;
        return _filtered.slice(start, start + PAGE_SIZE);
    }

    function getCurrentPage()   { return _currentPage; }
    function getTotalPages()    { return Math.max(1, Math.ceil(_filtered.length / PAGE_SIZE)); }
    function getTotalFiltered() { return _filtered.length; }
    function getTotalAll()      { return _logs.length; }
    function getSortCol()       { return _sortCol; }
    function getSortDir()       { return _sortDir; }
    function getFiltered()      { return _filtered; }

    // ── Summary from filtered data ────────────────────────────────────

    function computeSummary(source) {
        const list = source || _filtered;
        const s = { sent: 0, delivered: 0, bounced: 0, failed: 0, viewed: 0, clicked: 0 };
        list.forEach(log => {
            s.sent++;
            if (log.delivered) s.delivered++;
            if (log.bounced)   s.bounced++;
            if (log.failed)    s.failed++;
            if (log.viewed)    s.viewed++;
            if (log.clicked)   s.clicked++;
        });
        return s;
    }

    // ── Group by subject ──────────────────────────────────────────────

    function getGroupedFiltered() {
        const map = new Map();
        _filtered.forEach(log => {
            const key = log.subject;
            if (!map.has(key)) {
                map.set(key, {
                    subject:      key,
                    from_address: log.from_address,
                    logs:         [],
                    sent:         0,
                    delivered:    0,
                });
            }
            const g = map.get(key);
            g.logs.push(log);
            g.sent++;
            if (log.delivered) g.delivered++;
        });
        return [...map.values()].sort((a, b) => b.sent - a.sent);
    }

    // ── Export CSV ────────────────────────────────────────────────────

    function exportCSV(rows) {
        const cols = [
            'email_id','from_address','reply_to','to_address','subject','has_attachment',
            'timestamp','sent_at','delivered_at','status','delivered','bounced','failed',
            'viewed','clicked','error_reason','smtp_code',
        ];
        const header = cols.join(',');
        const lines  = rows.map(r =>
            cols.map(c => {
                const v = r[c] == null ? '' : String(r[c]);
                return (v.includes(',') || v.includes('"'))
                    ? `"${v.replace(/"/g, '""')}"`
                    : v;
            }).join(',')
        );
        const csv  = [header, ...lines].join('\n');
        const blob = new Blob([csv], { type: 'text/csv' });
        const url  = URL.createObjectURL(blob);
        const a    = document.createElement('a');
        a.href     = url;
        a.download = `nrs-email-logs-${new Date().toISOString().slice(0, 10)}.csv`;
        a.click();
        URL.revokeObjectURL(url);
    }

    function exportAll() { exportCSV(_filtered); }

    // ── Public ────────────────────────────────────────────────────────

    return {
        fetchLogs,
        fetchSummary,
        fetchGrouped,
        setFilter,
        getFilters,
        clearFilters,
        getOfficeOptions,
        applyFilters,
        setSort,
        getPage,
        getCurrentPage,
        getTotalPages,
        getTotalFiltered,
        getTotalAll,
        getSortCol,
        getSortDir,
        getFiltered,
        computeSummary,
        getGroupedFiltered,
        exportAll,
        exportCSV,
        PAGE_SIZE,
    };
})();

window.PastEmailsModel = PastEmailsModel;