/* ============================================================
   saved-templates/js/view.js  —  MailService
   Pure DOM rendering — zero business logic.
   ============================================================ */
'use strict';

const TemplatesView = (() => {

    // ── SVG icon library (no emojis) ─────────────────────────────────
    const ICONS = {
        template: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><polyline points="10 9 9 9 8 9"/></svg>`,
        eye:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>`,
        edit:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>`,
        trash: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6"/><path d="M14 11v6"/><path d="M9 6V4h6v2"/></svg>`,
        up:    `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="17 11 12 6 7 11"/><polyline points="17 18 12 13 7 18"/></svg>`,
        lock:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>`,
        use:   `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><line x1="22" y1="2" x2="11" y2="13"/><polygon points="22 2 15 22 11 13 2 9 22 2"/></svg>`,
        clock: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`,
        users: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>`,
        plus:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>`,
        search:`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>`,
        info:  `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>`,
    };

    // ── Scope meta ────────────────────────────────────────────────────
    const SCOPE_LABEL = { system: 'System', personal: 'Personal' };

    // ── Default email body — full document, NRS-branded ──────────────
    const DEFAULT_BODY = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="X-UA-Compatible" content="IE=edge">
<title>Email — Nigeria Revenue Service</title>
</head>
<body style="margin:0;padding:0;background:#f0f0f0;">

<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background:#f0f0f0;">
<tr><td align="center" style="padding:24px 12px;">

<table role="presentation" width="600" cellpadding="0" cellspacing="0" border="0" style="width:600px;max-width:600px;background:#ffffff;border-collapse:collapse;">

<!-- RED TOP BAR -->
<tr><td style="height:5px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr>

<!-- LETTERHEAD -->
<tr>
<td style="padding:20px 32px 16px;background:#ffffff;border-bottom:1px solid #e5e7eb;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr>
<td style="font-family:Arial,Helvetica,sans-serif;">
<p style="margin:0;font-size:15px;font-weight:700;color:#b91c1c;letter-spacing:0.04em;text-transform:uppercase;">Nigeria Revenue Service</p>
<p style="margin:3px 0 0;font-size:11px;color:#6b7280;">Office of the Executive Chairman</p>
</td>
<td style="text-align:right;vertical-align:middle;white-space:nowrap;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;">Date: @today</td>
</tr></table>
</td>
</tr>

<!-- BODY -->
<tr>
<td style="padding:32px 32px 8px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.7;">
<p style="margin:0 0 20px;">Dear @1stparam,</p>
<p style="margin:0 0 20px;">Your message here.</p>
</td>
</tr>

<!-- SIGNATURE -->
<tr>
<td style="padding:0 32px 28px;font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#374151;line-height:1.6;">
<p style="margin:0 0 4px;">Yours faithfully,</p>
<p style="margin:0;font-size:14px;font-weight:700;color:#111827;">Nigeria Revenue Service</p>
</td>
</tr>

<!-- FOOTER -->
<tr>
<td style="padding:14px 32px;background:#f9fafb;border-top:1px solid #e5e7eb;font-family:Arial,Helvetica,sans-serif;font-size:11px;color:#9ca3af;text-align:center;line-height:1.5;">
This is an official communication from the Nigeria Revenue Service. Do not reply to this email.
</td>
</tr>

<!-- BOTTOM RED BAR -->
<tr><td style="height:3px;background:#b91c1c;font-size:0;line-height:0;">&nbsp;</td></tr>

</table>

</td></tr>
</table>

</body>
</html>`;

    // ── Page scaffold ──────────────────────────────────────────────────
    function renderPage() {
        const app = document.getElementById('app');
        if (!app) return;
        app.innerHTML = `
<div class="st-page">

  <!-- ── Page header ── -->
  <div class="st-page-header">
    <div class="ms-container">
      <div class="st-page-header__inner">
        <div class="st-page-header__left">
          <span class="st-eyebrow">MailService</span>
          <h1>Saved Templates</h1>
          <p>Manage and compose reusable HTML email templates</p>
        </div>
        <div class="st-page-header__right">
          <div class="st-scope-tabs" role="tablist" id="st-scope-tabs">
            <button class="st-scope-tab active" role="tab" data-scope="all">All <span class="st-scope-tab__count" id="st-count-all">—</span></button>
            <button class="st-scope-tab" role="tab" data-scope="system">System <span class="st-scope-tab__count" id="st-count-system">—</span></button>
            <button class="st-scope-tab" role="tab" data-scope="personal">Personal <span class="st-scope-tab__count" id="st-count-personal">—</span></button>
          </div>
          <button class="st-btn st-btn--primary" id="st-new-btn">${ICONS.plus} New Template</button>
        </div>
      </div>
    </div>
  </div>

  <!-- ── Search + filters ── -->
  <div class="st-search-bar">
    <div class="ms-container">
      <div class="st-search-wrap">
        ${ICONS.search}
        <input class="st-search-input" type="search" id="st-search" placeholder="Search by name, subject, tag…" autocomplete="off">
      </div>
      <div class="st-tags-bar" id="st-tags-row"></div>
    </div>
  </div>

  <!-- ── Template grid ── -->
  <div class="st-content">
    <div class="ms-container">
      <div class="st-section-head">
        <span class="st-section-label">Templates</span>
        <div class="st-section-line"></div>
        <span class="st-results-count" id="st-results-count"></span>
      </div>
      <div class="st-grid" id="st-grid">
        ${renderSkeletons(6)}
      </div>
    </div>
  </div>

</div>`;
    }

    // ── Skeleton cards ─────────────────────────────────────────────────
    function renderSkeletons(n) {
        return Array.from({ length: n }, () => `
            <div class="st-skeleton">
                <div style="height:4px;background:var(--border-color);"></div>
                <div class="st-skeleton__inner">
                    <div style="display:flex;justify-content:space-between;margin-bottom:12px;">
                        <div class="st-skel-line st-skel-title"></div>
                        <div class="st-skel-line st-skel-badge"></div>
                    </div>
                    <div class="st-skel-line st-skel-sub"></div>
                    <div class="st-skel-line st-skel-sub-sm" style="margin-top:4px;"></div>
                    <div class="st-skel-line" style="width:40%;margin-top:16px;"></div>
                </div>
            </div>`).join('');
    }

    // ── Template cards ─────────────────────────────────────────────────
    function renderGrid(templates, allTags, activeTag) {
        _renderTagsRow(allTags, activeTag);
        _renderResultsCount(templates.length);

        const grid = document.getElementById('st-grid');
        if (!grid) return;

        if (!templates.length) {
            grid.innerHTML = `
                <div class="st-empty">
                    <svg class="st-empty__icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><polyline points="10 9 9 9 8 9"/></svg>
                    <div class="st-empty__title">No templates found</div>
                    <p class="st-empty__desc">Try a different filter or search term, or create a new template.</p>
                    <button class="st-btn st-btn--primary" id="st-empty-new-btn">${ICONS.plus} New Template</button>
                </div>`;
            document.getElementById('st-empty-new-btn')?.addEventListener('click', () => {
                window.TemplatesController && TemplatesController.openNewEditor();
            });
            return;
        }

        grid.innerHTML = templates.map((t, i) => _renderCard(t, i)).join('');
    }

    function _renderCard(t, index) {
        const id    = t.ID || t.id;
        const scope = t.scope || 'personal';
        const isSystem = scope === 'system';

        const updatedAt = t.updated_at
            ? new Date(t.updated_at).toLocaleDateString('en-GB', { day:'2-digit', month:'short', year:'numeric' })
            : '—';

        const tagsHtml = (t.tags || []).slice(0, 4).map(tag =>
            `<span class="st-card__tag">${_esc(tag)}</span>`
        ).join('');

        const editAction = isSystem
            ? `<button class="st-card__action st-card__action--locked" disabled title="Super admin only">${ICONS.lock} Admin only</button>`
            : `<button class="st-card__action" data-action="edit" data-id="${id}">${ICONS.edit} Edit</button>`;

        const deleteAction = isSystem
            ? `<button class="st-card__action st-card__action--locked" disabled title="Super admin only">${ICONS.lock} Protected</button>`
            : `<button class="st-card__action st-card__action--danger" data-action="delete" data-id="${id}">${ICONS.trash} Delete</button>`;

        return `
        <div class="st-card st-card--${scope}" style="animation-delay:${index * 0.04}s" data-id="${id}">
            <div class="st-card__body">
                <div class="st-card__header">
                    <div class="st-card__name">${_esc(t.name)}</div>
                    <span class="st-card__scope-badge">${SCOPE_LABEL[scope] || scope}</span>
                </div>
                <div class="st-card__subject">${_esc(t.subject || '—')}</div>
                ${tagsHtml ? `<div class="st-card__tags">${tagsHtml}</div>` : ''}
                <div class="st-card__meta">
                    <span class="st-card__meta-item">${ICONS.clock} ${updatedAt}</span>
                    <span class="st-card__meta-item">${ICONS.use} ${(t.usage_count || 0).toLocaleString()} sent</span>
                </div>
            </div>
            <div class="st-card__actions">
                <button class="st-card__action" data-action="preview" data-id="${id}">${ICONS.eye} Preview</button>
                ${editAction}
                ${deleteAction}
            </div>
        </div>`;
    }

    function _renderTagsRow(tags, activeTag) {
        const row = document.getElementById('st-tags-row');
        if (!row) return;

        if (!tags.length) {
            row.innerHTML = '';
            return;
        }

        const clearBtn = activeTag
            ? `<button class="st-filter-tag-clear" data-clear-tag title="Clear tag filter">
                   <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" style="width:10px;height:10px;flex-shrink:0;"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
                   Clear
               </button>`
            : '';

        const tagPills = tags.map(tag =>
            `<button class="st-filter-tag ${tag === activeTag ? 'active' : ''}" data-tag="${tag}">${tag}</button>`
        ).join('');

        row.innerHTML = clearBtn + tagPills;
    }

    function _renderResultsCount(n) {
        const el = document.getElementById('st-results-count');
        if (el) el.textContent = `${n} template${n !== 1 ? 's' : ''}`;
    }

    // ── Scope tab counts ───────────────────────────────────────────────
    function updateCounts(model) {
        ['all', 'system', 'personal'].forEach(scope => {
            const el = document.getElementById(`st-count-${scope}`);
            if (el) el.textContent = model.getCountByScope(scope);
        });
    }

    // ── Scope tab active state ─────────────────────────────────────────
    function setActiveTab(scope) {
        document.querySelectorAll('.st-scope-tab').forEach(btn => {
            btn.classList.toggle('active', btn.dataset.scope === scope);
        });
    }

    // ── Editor modal ───────────────────────────────────────────────────
    function openEditor(template, mergeFields) {
        const isNew   = !template;
        const scope   = template?.scope || 'personal';
        const isSystem = scope === 'system';

        document.getElementById('st-modal-title').textContent = isNew ? 'New Template' : `Edit: ${template.name}`;
        const badge = document.getElementById('st-modal-scope-badge');
        badge.textContent = isNew ? 'Personal' : SCOPE_LABEL[scope] || scope;
        badge.style.cssText = isNew
            ? 'background:var(--bg-secondary);border:1px solid var(--border-color);color:var(--text-muted);'
            : (scope === 'system'
                ? 'background:#fef2f2;border:1px solid #fca5a5;color:#b91c1c;'
                : 'background:#eff6ff;border:1px solid #bfdbfe;color:#2563eb;');

        _setVal('st-tpl-name',    template?.name    || '');
        _setVal('st-tpl-subject', template?.subject || '');
        _setVal('st-tpl-tags',    (template?.tags || []).join(', '));
        _setSelVal('st-tpl-scope', isNew ? 'personal' : (scope === 'system' ? 'personal' : scope));

        const canvas = document.getElementById('st-canvas');
        const source = document.getElementById('st-source');
        const btn    = document.getElementById('st-source-btn');
        const bodyContent = template?.body || DEFAULT_BODY;

        const isFullDocument = /^\s*<!doctype/i.test(bodyContent) || /^\s*<html/i.test(bodyContent);

        if (isFullDocument) {
            if (source) { source.value = bodyContent; source.style.display = ''; }
            if (canvas) { canvas.innerHTML = ''; canvas.style.display = 'none'; }
            btn?.classList.add('active');
        } else {
            if (canvas) { canvas.innerHTML = bodyContent; canvas.style.display = ''; }
            if (source) { source.value = bodyContent; source.style.display = 'none'; }
            btn?.classList.remove('active');
        }

        if (isSystem) {
            document.getElementById('st-tpl-name')?.setAttribute('disabled', 'true');
            document.getElementById('st-tpl-subject')?.setAttribute('disabled', 'true');
        } else {
            document.getElementById('st-tpl-name')?.removeAttribute('disabled');
            document.getElementById('st-tpl-subject')?.removeAttribute('disabled');
        }

        _renderMergeFieldsReference(mergeFields);
        _renderMergeFieldsDropdown(mergeFields);
        _updatePreviewSubject(document.getElementById('st-tpl-subject')?.value || '');
        _openModal();
    }

    function closeEditor() { _closeModal(); }

    // ── Preview ────────────────────────────────────────────────────────
    function updatePreview(htmlWithTokens) {
        const el = document.getElementById('st-preview-body');
        if (!el) return;
        if (!htmlWithTokens || htmlWithTokens.trim() === '') {
            el.innerHTML = `<div class="st-preview-placeholder">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" style="width:2.5rem;height:2.5rem;opacity:0.3;margin-bottom:8px;"><path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"/><polyline points="22,6 12,13 2,6"/></svg>
                <p>Start typing in the editor to see your email preview here</p></div>`;
            return;
        }
        el.innerHTML = htmlWithTokens;
    }

    function updatePreviewSubjectFromInput() {
        const val = document.getElementById('st-tpl-subject')?.value || '';
        _updatePreviewSubject(val);
    }

    function updatePreviewSubject(resolved) {
        _updatePreviewSubject(resolved || document.getElementById('st-tpl-subject')?.value || '');
    }

    function _updatePreviewSubject(val) {
        const el = document.getElementById('st-chrome-subject');
        if (el) el.textContent = val || 'Subject line';
    }

    // ── Merge fields UI ────────────────────────────────────────────────
    function _renderMergeFieldsDropdown(fields) {
        const el = document.getElementById('st-fields-dropdown');
        if (!el) return;
        const params  = fields.filter(f => f.category === 'params');
        const dates   = fields.filter(f => f.category === 'date');
        const months  = fields.filter(f => f.category === 'month');
        const years   = fields.filter(f => f.category === 'year');
        el.innerHTML = `
            <div class="st-fields-category">Parameters — click to insert</div>
            <div class="st-fields-param-grid">
                ${params.map(f => `
                <button class="st-field-btn" data-field-key="${f.key}">
                    <span class="st-field-btn__key">${f.key}</span>
                </button>`).join('')}
            </div>
            ${dates.length ? `
            <div class="st-fields-category" style="margin-top:var(--sp-3);">Date Tokens — click to insert</div>
            <div class="st-fields-param-grid st-fields-date-grid">
                ${dates.map(f => `
                <button class="st-field-btn st-field-btn--date" data-field-key="${f.key}" title="${f.label}: ${f.example}">
                    <span class="st-field-btn__key">${f.key}</span>
                </button>`).join('')}
            </div>` : ''}
            ${months.length ? `
            <div class="st-fields-category" style="margin-top:var(--sp-3);">Month Tokens — click to insert</div>
            <div class="st-fields-param-grid st-fields-date-grid">
                ${months.map(f => `
                <button class="st-field-btn st-field-btn--month" data-field-key="${f.key}" title="${f.label}: ${f.example}">
                    <span class="st-field-btn__key">${f.key}</span>
                </button>`).join('')}
            </div>` : ''}
            ${years.length ? `
            <div class="st-fields-category" style="margin-top:var(--sp-3);">Year Tokens — click to insert</div>
            <div class="st-fields-param-grid st-fields-date-grid">
                ${years.map(f => `
                <button class="st-field-btn st-field-btn--year" data-field-key="${f.key}" title="${f.label}: ${f.example}">
                    <span class="st-field-btn__key">${f.key}</span>
                </button>`).join('')}
            </div>` : ''}`;
    }

    function _renderMergeFieldsReference(fields) {
        const el = document.getElementById('st-fields-ref-list');
        if (!el) return;
        const params  = fields.filter(f => f.category === 'params');
        const dates   = fields.filter(f => f.category === 'date');
        const months  = fields.filter(f => f.category === 'month');
        const years   = fields.filter(f => f.category === 'year');
        el.innerHTML = `
            <div class="st-fields-ref-grid">
                ${params.map(f => `
                <div class="st-fields-ref-item" data-field-key="${f.key}" title="Insert ${f.key}">
                    <span class="st-fields-ref-key">${f.key}</span>
                    <span class="st-fields-ref-label">${f.label}</span>
                </div>`).join('')}
            </div>
            ${dates.length ? `
            <div class="st-fields-ref-title" style="margin-top:var(--sp-3);">Date Tokens</div>
            <div class="st-fields-ref-grid">
                ${dates.map(f => `
                <div class="st-fields-ref-item" data-field-key="${f.key}" title="${f.label} — e.g. ${f.example}">
                    <span class="st-fields-ref-key" style="color:#2563eb;">${f.key}</span>
                    <span class="st-fields-ref-label">${f.label}</span>
                </div>`).join('')}
            </div>` : ''}
            ${months.length ? `
            <div class="st-fields-ref-title" style="margin-top:var(--sp-3);">Month Tokens</div>
            <div class="st-fields-ref-grid">
                ${months.map(f => `
                <div class="st-fields-ref-item" data-field-key="${f.key}" title="${f.label} — e.g. ${f.example}">
                    <span class="st-fields-ref-key" style="color:#059669;">${f.key}</span>
                    <span class="st-fields-ref-label">${f.label}</span>
                </div>`).join('')}
            </div>` : ''}
            ${years.length ? `
            <div class="st-fields-ref-title" style="margin-top:var(--sp-3);">Year Tokens</div>
            <div class="st-fields-ref-grid">
                ${years.map(f => `
                <div class="st-fields-ref-item" data-field-key="${f.key}" title="${f.label} — e.g. ${f.example}">
                    <span class="st-fields-ref-key" style="color:#7c3aed;">${f.key}</span>
                    <span class="st-fields-ref-label">${f.label}</span>
                </div>`).join('')}
            </div>` : ''}`;
    }

    // ── @todays_date_plus_intdays detector ────────────────────────────
    function toggleIntDaysRow(html) {
        const show = html.includes('@todays_date_plus_intdays');
        document.getElementById('st-intdays-row') && (document.getElementById('st-intdays-row').style.display = show ? '' : 'none');
        const previewLabel = document.getElementById('st-preview-intdays-label');
        if (previewLabel) previewLabel.style.display = show ? '' : 'none';
    }

    // ── Source / visual toggle ─────────────────────────────────────────
    function getEditorMode() {
        const src = document.getElementById('st-source');
        return src && src.style.display !== 'none' ? 'source' : 'visual';
    }

    function toggleSourceMode() {
        const canvas = document.getElementById('st-canvas');
        const source = document.getElementById('st-source');
        const btn    = document.getElementById('st-source-btn');
        if (!canvas || !source) return;
        const inSource = source.style.display !== 'none';
        if (inSource) {
            canvas.innerHTML = source.value;
            source.style.display  = 'none';
            canvas.style.display  = '';
            btn?.classList.remove('active');
        } else {
            source.value         = canvas.innerHTML;
            canvas.style.display = 'none';
            source.style.display = '';
            btn?.classList.add('active');
        }
    }

    function getBodyHTML() {
        if (getEditorMode() === 'source') {
            return document.getElementById('st-source')?.value || '';
        }
        return document.getElementById('st-canvas')?.innerHTML || '';
    }

    // ── Autosave indicator ─────────────────────────────────────────────
    function setAutosaveIndicator(text) {
        const el = document.getElementById('st-autosave-indicator');
        if (el) el.textContent = text;
    }

    // ── Delete confirm modal ───────────────────────────────────────────
    function openDeleteConfirm(name) {
        const desc = document.getElementById('st-confirm-desc');
        if (desc) desc.textContent = `"${name}" will be permanently deleted. This cannot be undone.`;
        document.getElementById('st-confirm-modal')?.classList.add('open');
    }

    function closeDeleteConfirm() {
        document.getElementById('st-confirm-modal')?.classList.remove('open');
    }

    // ── Merge fields dropdown toggle ───────────────────────────────────
    function toggleFieldsDropdown() {
        document.getElementById('st-fields-dropdown')?.classList.toggle('open');
    }

    function closeFieldsDropdown() {
        document.getElementById('st-fields-dropdown')?.classList.remove('open');
    }

    // ── Internal helpers ───────────────────────────────────────────────
    function _openModal() {
        document.getElementById('st-modal-backdrop')?.classList.add('open');
        document.getElementById('st-editor-modal')?.classList.add('open');
        document.getElementById('st-editor-modal')?.setAttribute('aria-hidden', 'false');
        document.body.style.overflow = 'hidden';
    }

    function _closeModal() {
        document.getElementById('st-modal-backdrop')?.classList.remove('open');
        document.getElementById('st-editor-modal')?.classList.remove('open');
        document.getElementById('st-editor-modal')?.setAttribute('aria-hidden', 'true');
        document.body.style.overflow = '';
    }

    function _setVal(id, val) {
        const el = document.getElementById(id);
        if (el) el.value = val;
    }

    function _setSelVal(id, val) {
        const el = document.getElementById(id);
        if (!el) return;
        [...el.options].forEach(opt => { opt.selected = opt.value === val; });
    }

    function _esc(str) {
        return str.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
    }

    // ── Public ────────────────────────────────────────────────────────
    return {
        renderPage,
        renderGrid,
        updateCounts,
        setActiveTab,
        openEditor,
        closeEditor,
        updatePreview,
        updatePreviewSubjectFromInput,
        updatePreviewSubject,
        toggleIntDaysRow,
        toggleSourceMode,
        getBodyHTML,
        getEditorMode,
        setAutosaveIndicator,
        openDeleteConfirm,
        closeDeleteConfirm,
        toggleFieldsDropdown,
        closeFieldsDropdown,
        ICONS,
    };
})();

window.TemplatesView = TemplatesView;