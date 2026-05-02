/* ============================================================
   saved-templates/js/controller.js  —  MailService
   Wires TemplatesModel ↔ TemplatesView.
   ============================================================ */
'use strict';

const TemplatesController = (() => {

    let _deleteTargetId   = null;
    let _previewDebounce  = null;
    let _autosaveDebounce = null;

    // ── Boot ──────────────────────────────────────────────────────────
    async function init() {
        TemplatesView.renderPage();

        // Load data in parallel (including superadmin check)
        const [templates, mergeFields, adminRes] = await Promise.all([
            TemplatesModel.fetchTemplates('all'),
            TemplatesModel.fetchMergeFields(),
            fetch('/api/v1/auth/is-superadmin', { credentials: 'include' }).then(r => r.json()).catch(() => ({ is_superadmin: false })),
        ]);

        // Show system scope option if superadmin
        const isSuperAdmin = adminRes?.is_superadmin === true;
        TemplatesModel.setIsSuperAdmin(isSuperAdmin);
        const systemOpt = document.getElementById('st-scope-system-opt');
        if (systemOpt && isSuperAdmin) {
            systemOpt.style.display = '';
        }

        // Populate date format dropdown with today's real date
        _populateDateFormatDropdown();

        _renderList();
        TemplatesView.updateCounts(TemplatesModel);
        _bindPageEvents();
    }

    // ── Populate date format select with today's actual date as labels ─────
    function _populateDateFormatDropdown() {
        const sel = document.getElementById('st-date-format');
        if (!sel) return;

        // Format today in a given Go layout — piggy-back on applyTokensPlain
        function fmt(layout) {
            return TemplatesModel.applyTokensPlain('@today', { '@today': _fmtDateLayout(new Date(), layout) });
        }

        // Simple date formatter: takes a JS Date and a Go layout string → formatted string
        function _fmtDateLayout(d, layout) {
            const moAbbr = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'];
            const moFull = ['January','February','March','April','May','June','July','August',
                            'September','October','November','December'];
            const dd   = String(d.getDate()).padStart(2, '0');
            const mm   = String(d.getMonth() + 1).padStart(2, '0');
            const yyyy = String(d.getFullYear());
            const yy   = yyyy.slice(2);
            const mon  = d.getMonth();
            let result = '', i = 0;
            while (i < layout.length) {
                if (layout.startsWith('January', i))  { result += moFull[mon]; i += 7; }
                else if (layout.startsWith('Jan', i)) { result += moAbbr[mon]; i += 3; }
                else if (layout.startsWith('2006', i)){ result += yyyy;        i += 4; }
                else if (layout.startsWith('01', i))  { result += mm;          i += 2; }
                else if (layout.startsWith('02', i))  { result += dd;          i += 2; }
                else if (layout.startsWith('06', i))  { result += yy;          i += 2; }
                else { result += layout[i]; i++; }
            }
            return result;
        }

        const today = new Date();
        const formats = [
            { value: '02 Jan 2006',      label: `${_fmtDateLayout(today, '02 Jan 2006')} (dd Mon yyyy)` },
            { value: '02 January 2006',  label: `${_fmtDateLayout(today, '02 January 2006')} (dd Month yyyy)` },
            { value: '02/01/2006',       label: `${_fmtDateLayout(today, '02/01/2006')} (dd/mm/yyyy)` },
            { value: '01/02/2006',       label: `${_fmtDateLayout(today, '01/02/2006')} (mm/dd/yyyy)` },
            { value: '2006-01-02',       label: `${_fmtDateLayout(today, '2006-01-02')} (yyyy-mm-dd)` },
            { value: 'January 02, 2006', label: `${_fmtDateLayout(today, 'January 02, 2006')} (Month dd, yyyy)` },
        ];

        const currentVal = sel.value;
        sel.innerHTML = formats.map(f =>
            `<option value="${f.value}"${f.value === currentVal ? ' selected' : ''}>${f.label}</option>`
        ).join('');
    }

    // ── Re-render list ────────────────────────────────────────────────
    function _renderList() {
        const filtered = TemplatesModel.getFiltered();
        const allTags  = TemplatesModel.getAllTags();
        const activeTag = TemplatesModel.getActiveTag();
        TemplatesView.renderGrid(filtered, allTags, activeTag);
        _bindCardEvents();
    }

    // ── Page-level event bindings ─────────────────────────────────────
    function _bindPageEvents() {
        // Scope tabs
        document.getElementById('st-scope-tabs')?.addEventListener('click', e => {
            const btn = e.target.closest('.st-scope-tab');
            if (!btn) return;
            const scope = btn.dataset.scope;
            TemplatesModel.setScope(scope);
            TemplatesView.setActiveTab(scope);
            _renderList();
        });

        // Search
        document.getElementById('st-search')?.addEventListener('input', e => {
            TemplatesModel.setSearch(e.target.value);
            _renderList();
        });

        // Tag filter (delegated — re-bound when grid re-renders)
        document.addEventListener('click', e => {
            // Clear filter button
            if (e.target.closest('[data-clear-tag]')) {
                TemplatesModel.setTag(''); // pass empty string → resets active tag
                _renderList();
                return;
            }
            const tagBtn = e.target.closest('.st-filter-tag');
            if (!tagBtn) return;
            TemplatesModel.setTag(tagBtn.dataset.tag);
            _renderList();
        });

        // New template button (header)
        document.getElementById('st-new-btn')?.addEventListener('click', openNewEditor);

        // Modal close
        document.getElementById('st-modal-close')?.addEventListener('click', _closeEditor);
        document.getElementById('st-cancel-btn')?.addEventListener('click', _closeEditor);
        document.getElementById('st-modal-backdrop')?.addEventListener('click', _closeEditor);

        // Escape key
        document.addEventListener('keydown', e => {
            if (e.key === 'Escape') {
                _closeEditor();
                TemplatesView.closeDeleteConfirm();
                TemplatesView.closeFieldsDropdown();
            }
        });

        // Save
        document.getElementById('st-save-btn')?.addEventListener('click', _handleSave);

        // Delete confirm
        document.getElementById('st-confirm-cancel')?.addEventListener('click', () => {
            TemplatesView.closeDeleteConfirm();
            _deleteTargetId = null;
        });
        document.getElementById('st-confirm-delete')?.addEventListener('click', _handleDeleteConfirmed);

        // Toolbar: formatting commands (bold/italic/underline/justify)
        document.getElementById('st-toolbar')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-cmd]');
            if (!btn) return;
            document.execCommand(btn.dataset.cmd, false, null);
            document.getElementById('st-canvas')?.focus();
        });

        // ── Case transforms ──────────────────────────────────────────────
        document.getElementById('st-toolbar')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-case]');
            if (!btn) return;
            const mode = btn.dataset.case;
            const sel = window.getSelection();
            if (!sel || sel.rangeCount === 0 || sel.isCollapsed) return;
            const range = sel.getRangeAt(0);
            const text = range.toString();
            if (!text) return;
            let transformed;
            if (mode === 'upper') transformed = text.toUpperCase();
            else if (mode === 'lower') transformed = text.toLowerCase();
            else transformed = text.replace(/\b\w/g, c => c.toUpperCase());
            range.deleteContents();
            range.insertNode(document.createTextNode(transformed));
            _schedulePreview();
            _scheduleAutosave();
        });

        // Font size
        document.getElementById('st-font-size')?.addEventListener('change', e => {
            if (e.target.value) document.execCommand('fontSize', false, e.target.value);
            document.getElementById('st-canvas')?.focus();
        });

        // Font family
        document.getElementById('st-font-family')?.addEventListener('change', e => {
            if (e.target.value) document.execCommand('fontName', false, e.target.value);
            document.getElementById('st-canvas')?.focus();
        });

        // ── Color pickers — save selection BEFORE picker opens, restore AFTER ──
        let _savedRange = null;

        function _saveSelection() {
            const sel = window.getSelection();
            if (sel && sel.rangeCount > 0) {
                _savedRange = sel.getRangeAt(0).cloneRange();
            }
        }

        function _restoreSelection() {
            if (!_savedRange) return;
            const sel = window.getSelection();
            sel.removeAllRanges();
            sel.addRange(_savedRange);
        }

        function _applyTextColor(color) {
            _restoreSelection();
            document.execCommand('foreColor', false, color);
            const swatch = document.getElementById('st-text-color-swatch');
            if (swatch) swatch.style.background = color;
            const picker = document.getElementById('st-text-color');
            if (picker && color !== 'transparent') picker.value = color;
            _schedulePreview();
        }

        function _applyBgColor(color) {
            _restoreSelection();
            try { document.execCommand('hiliteColor', false, color === 'transparent' ? 'rgba(0,0,0,0)' : color); }
            catch (_) { document.execCommand('backColor', false, color === 'transparent' ? 'rgba(0,0,0,0)' : color); }
            const swatch = document.getElementById('st-bg-color-swatch');
            if (swatch) swatch.style.background = color;
            const picker = document.getElementById('st-bg-color');
            if (picker && color !== 'transparent') picker.value = color;
            _schedulePreview();
        }

        // Toggle palette on button click
        document.getElementById('st-text-color-btn')?.addEventListener('mousedown', e => {
            e.preventDefault();
            _saveSelection();
            const palette = document.getElementById('st-text-palette');
            const bgPalette = document.getElementById('st-bg-palette');
            if (bgPalette) bgPalette.classList.remove('open');
            palette?.classList.toggle('open');
        });

        document.getElementById('st-bg-color-btn')?.addEventListener('mousedown', e => {
            e.preventDefault();
            _saveSelection();
            const palette = document.getElementById('st-bg-palette');
            const textPalette = document.getElementById('st-text-palette');
            if (textPalette) textPalette.classList.remove('open');
            palette?.classList.toggle('open');
        });

        // Swatch clicks (text and bg)
        document.addEventListener('click', e => {
            const swatch = e.target.closest('[data-color-type]');
            if (swatch) {
                const type  = swatch.dataset.colorType;
                const color = swatch.dataset.color;
                if (type === 'text') {
                    _applyTextColor(color);
                    document.getElementById('st-text-palette')?.classList.remove('open');
                } else {
                    _applyBgColor(color);
                    document.getElementById('st-bg-palette')?.classList.remove('open');
                }
            }
            // Close palettes on outside click
            if (!e.target.closest('#st-text-color-wrap')) {
                document.getElementById('st-text-palette')?.classList.remove('open');
            }
            if (!e.target.closest('#st-bg-color-wrap')) {
                document.getElementById('st-bg-palette')?.classList.remove('open');
            }
        });

        // Custom color inputs in palette
        document.getElementById('st-text-color-custom')?.addEventListener('input', e => {
            _applyTextColor(e.target.value);
        });
        document.getElementById('st-bg-color-custom')?.addEventListener('input', e => {
            _applyBgColor(e.target.value);
        });

        // Legacy hidden inputs (kept for compatibility)
        document.getElementById('st-text-color')?.addEventListener('input', e => {
            _applyTextColor(e.target.value);
        });
        document.getElementById('st-bg-color')?.addEventListener('input', e => {
            _applyBgColor(e.target.value);
        });

        // Also save selection whenever user is typing/selecting in canvas
        document.getElementById('st-canvas')?.addEventListener('mouseup', _saveSelection);
        document.getElementById('st-canvas')?.addEventListener('keyup', _saveSelection);

        // ── Inline image upload ──────────────────────────────────────────
        document.getElementById('st-img-upload')?.addEventListener('change', e => {
            const file = e.target.files[0];
            if (!file) return;
            const reader = new FileReader();
            reader.onload = ev => {
                _restoreSelection();
                const canvas = document.getElementById('st-canvas');
                if (canvas) canvas.focus();
                // Insert as a block-level wrapper so it can be centered
                document.execCommand('insertHTML', false,
                    `<div class="st-img-block" style="display:block;text-align:left;margin:8px 0;" contenteditable="false">` +
                    `<img src="${ev.target.result}" alt="inline image" class="st-inserted-img" ` +
                    `style="max-width:100%;height:auto;display:inline-block;cursor:pointer;" ` +
                    `data-orig-src="${ev.target.result}">` +
                    `</div><p></p>`
                );
                _schedulePreview();
                _scheduleAutosave();
            };
            reader.readAsDataURL(file);
            e.target.value = '';
        });

        // ── Image click → show edit popover ─────────────────────────────
        let _selectedImg = null;
        let _selectedDivider = null;

        document.getElementById('st-canvas')?.addEventListener('click', e => {
            const img = e.target.closest('img.st-inserted-img, img');
            const hr  = e.target.closest('hr, .st-divider-block');

            if (img) {
                e.preventDefault();
                _selectedImg = img;
                _selectedDivider = null;
                _hideDividerPopover();
                _showImgPopover(img);
                return;
            }
            if (hr) {
                e.preventDefault();
                _selectedDivider = hr;
                _selectedImg = null;
                _hideImgPopover();
                _showDividerPopover(hr);
                return;
            }
            // Click elsewhere — close both popovers
            _hideImgPopover();
            _hideDividerPopover();
        });

        function _showDividerPopover(hr) {
            const popover = document.getElementById('st-divider-popover');
            if (!popover) return;
            // Sync controls to current divider state
            const currentColor = hr.style.borderTopColor || hr.style.borderColor || '#e5e7eb';
            const currentWidth = hr.style.borderTopWidth || hr.style.borderWidth || '1px';
            const widthNum = parseInt(currentWidth) || 1;
            const thickSel = document.getElementById('st-divider-thickness');
            const customColor = document.getElementById('st-divider-custom-color');
            if (thickSel) thickSel.value = String(widthNum);
            if (customColor) customColor.value = currentColor.startsWith('#') ? currentColor : '#e5e7eb';
            popover.style.display = '';
        }

        function _hideDividerPopover() {
            document.getElementById('st-divider-popover').style.display = 'none';
        }

        function _showImgPopover(img) {
            const popover = document.getElementById('st-img-popover');
            if (!popover) return;

            // Populate current values
            const w = img.style.width  || img.getAttribute('width')  || '';
            const h = img.style.height || img.getAttribute('height') || '';
            document.getElementById('st-img-width').value  = w;
            document.getElementById('st-img-height').value = h;

            // Determine current alignment from parent wrapper or img float
            const wrapper = img.closest('.st-img-block');
            const align = wrapper
                ? (wrapper.style.textAlign || 'left')
                : (img.style.float || 'none');

            document.querySelectorAll('.st-img-align-btn').forEach(btn => {
                btn.classList.toggle('active', btn.dataset.imgAlign === align);
            });

            // Highlight the image
            img.style.outline = '2px solid var(--ms-red)';
            popover.style.display = 'block';
        }

        function _hideImgPopover() {
            const popover = document.getElementById('st-img-popover');
            if (popover) popover.style.display = 'none';
            if (_selectedImg) {
                _selectedImg.style.outline = '';
                _selectedImg = null;
            }
        }

        // Apply image settings
        document.getElementById('st-img-apply-btn')?.addEventListener('click', () => {
            if (!_selectedImg) return;
            const w = document.getElementById('st-img-width').value.trim();
            const h = document.getElementById('st-img-height').value.trim();

            if (w) _selectedImg.style.width  = w;
            if (h) _selectedImg.style.height = h;
            else   _selectedImg.style.height = 'auto';

            // Apply alignment via wrapper
            const wrapper = _selectedImg.closest('.st-img-block');
            const activeAlign = document.querySelector('.st-img-align-btn.active');
            const align = activeAlign?.dataset.imgAlign || 'none';

            if (wrapper) {
                if (align === 'left') {
                    wrapper.style.textAlign = 'left';
                    _selectedImg.style.float  = '';
                    wrapper.style.overflow = '';
                } else if (align === 'center') {
                    wrapper.style.textAlign = 'center';
                    _selectedImg.style.float = '';
                    wrapper.style.overflow = '';
                } else if (align === 'right') {
                    wrapper.style.textAlign = 'right';
                    _selectedImg.style.float = '';
                    wrapper.style.overflow = '';
                } else {
                    wrapper.style.textAlign = '';
                    _selectedImg.style.float = '';
                }
            } else {
                // No wrapper — apply inline float
                _selectedImg.style.float = align === 'none' ? '' : align;
                _selectedImg.style.display = 'block';
                if (align === 'center') {
                    _selectedImg.style.marginLeft  = 'auto';
                    _selectedImg.style.marginRight = 'auto';
                    _selectedImg.style.float = '';
                }
            }

            _selectedImg.style.outline = '';
            _hideImgPopover();
            _schedulePreview();
            _scheduleAutosave();
        });

        // Alignment button toggle
        document.getElementById('st-img-popover')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-img-align]');
            if (!btn) return;
            document.querySelectorAll('.st-img-align-btn').forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
        });

        // Remove image
        document.getElementById('st-img-remove-btn')?.addEventListener('click', () => {
            if (!_selectedImg) return;
            const wrapper = _selectedImg.closest('.st-img-block');
            if (wrapper) wrapper.remove();
            else _selectedImg.remove();
            _hideImgPopover();
            _schedulePreview();
            _scheduleAutosave();
        });

        // ── Divider line insert + edit ───────────────────────────────────
        document.getElementById('st-insert-divider-btn')?.addEventListener('click', () => {
            const canvas = document.getElementById('st-canvas');
            if (canvas) canvas.focus();
            _restoreSelection();
            document.execCommand('insertHTML', false,
                `<div class="st-divider-block" contenteditable="false" style="margin:16px 0;padding:0;line-height:0;cursor:pointer;" title="Click to edit divider">` +
                `<hr style="border:none;border-top:2px solid #e5e7eb;margin:0;">` +
                `</div><p></p>`
            );
            _schedulePreview();
            _scheduleAutosave();
        });

        // Divider swatch clicks in popover
        document.getElementById('st-divider-popover')?.addEventListener('click', e => {
            const swatch = e.target.closest('[data-divider-color]');
            if (swatch && _selectedDivider) {
                const color = swatch.dataset.dividerColor;
                const hr = _selectedDivider.tagName === 'HR' ? _selectedDivider : _selectedDivider.querySelector('hr');
                if (hr) hr.style.borderTopColor = color;
                const customColor = document.getElementById('st-divider-custom-color');
                if (customColor && color.startsWith('#')) customColor.value = color;
            }
        });

        // Divider custom color
        document.getElementById('st-divider-custom-color')?.addEventListener('input', e => {
            if (!_selectedDivider) return;
            const hr = _selectedDivider.tagName === 'HR' ? _selectedDivider : _selectedDivider.querySelector('hr');
            if (hr) hr.style.borderTopColor = e.target.value;
        });

        // Divider apply
        document.getElementById('st-divider-apply-btn')?.addEventListener('click', () => {
            if (!_selectedDivider) return;
            const hr = _selectedDivider.tagName === 'HR' ? _selectedDivider : _selectedDivider.querySelector('hr');
            const color = document.getElementById('st-divider-custom-color')?.value || '#e5e7eb';
            const thick = document.getElementById('st-divider-thickness')?.value || '1';
            if (hr) {
                hr.style.borderTop = `${thick}px solid ${color}`;
            }
            _hideDividerPopover();
            _schedulePreview();
            _scheduleAutosave();
        });

        // Divider remove
        document.getElementById('st-divider-remove-btn')?.addEventListener('click', () => {
            if (!_selectedDivider) return;
            _selectedDivider.remove();
            _selectedDivider = null;
            _hideDividerPopover();
            _schedulePreview();
            _scheduleAutosave();
        });

        // Insert link
        document.getElementById('st-insert-link-btn')?.addEventListener('click', () => {
            _saveSelection();
            const url = prompt('Enter URL (include https://):');
            if (url && url.trim()) {
                _restoreSelection();
                document.execCommand('createLink', false, url.trim());
                _schedulePreview();
            }
        });

        // Source toggle
        document.getElementById('st-source-btn')?.addEventListener('click', () => {
            TemplatesView.toggleSourceMode();
        });

        // Merge fields dropdown toggle (toolbar button)
        // Save selection on mousedown so clicking the button doesn't lose it
        document.getElementById('st-fields-btn')?.addEventListener('mousedown', e => {
            e.preventDefault(); // keep canvas focus + selection
            _saveSelection();
        });
        document.getElementById('st-fields-btn')?.addEventListener('click', e => {
            e.stopPropagation();
            TemplatesView.toggleFieldsDropdown();
        });

        // Merge field insert from dropdown
        // mousedown: prevent focus leaving canvas; click: do the insert
        document.getElementById('st-fields-dropdown')?.addEventListener('mousedown', e => {
            e.preventDefault(); // don't blur canvas
        });
        document.getElementById('st-fields-dropdown')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-field-key]');
            if (!btn) return;
            _insertFieldAtCursor(btn.dataset.fieldKey);
            TemplatesView.closeFieldsDropdown();
        });

        // Merge field insert from reference panel (right side)
        document.getElementById('st-fields-ref-list')?.addEventListener('mousedown', e => {
            e.preventDefault(); // don't blur canvas
        });
        document.getElementById('st-fields-ref-list')?.addEventListener('click', e => {
            const item = e.target.closest('[data-field-key]');
            if (!item) return;
            _saveSelection(); // ref panel is always visible, re-save before insert
            _insertFieldAtCursor(item.dataset.fieldKey);
        });

        // Close merge fields dropdown on outside click
        document.addEventListener('click', e => {
            if (!e.target.closest('.st-merge-fields-group')) {
                TemplatesView.closeFieldsDropdown();
            }
        });

        // Canvas input → schedule preview + autosave
        document.getElementById('st-canvas')?.addEventListener('input', () => {
            _schedulePreview();
            _scheduleAutosave();
            const html = TemplatesView.getBodyHTML();
            TemplatesView.toggleIntDaysRow(html);
        });

        // Source textarea input → same
        document.getElementById('st-source')?.addEventListener('input', () => {
            _schedulePreview();
            _scheduleAutosave();
        });

        // Subject input → update preview chrome
        document.getElementById('st-tpl-subject')?.addEventListener('input', () => {
            TemplatesView.updatePreviewSubjectFromInput();
            _schedulePreview();
        });

        // Scope change → update modal badge
        document.getElementById('st-tpl-scope')?.addEventListener('change', e => {
            const badge = document.getElementById('st-modal-scope-badge');
            const labels = { personal: 'Personal', system: 'System (Admin)' };
            if (badge) badge.textContent = labels[e.target.value] || e.target.value;
        });

        // Refresh preview button
        document.getElementById('st-refresh-preview-btn')?.addEventListener('click', _doPreview);

        // Date format change → re-preview immediately
        document.getElementById('st-date-format')?.addEventListener('change', _doPreview);
    }

    // ── Card-level events (re-bound on every render) ──────────────────
    function _bindCardEvents() {
        document.getElementById('st-grid')?.addEventListener('click', e => {
            const btn = e.target.closest('[data-action]');
            if (!btn) return;
            const action = btn.dataset.action;
            const id     = btn.dataset.id;
            if (btn.classList.contains('st-card__action--locked')) return;
            switch (action) {
                case 'edit':    _handleEdit(id);          break;
                case 'delete':  _handleDeleteRequest(id); break;
                case 'preview': _handlePreviewCard(id);   break;
            }
        });
    }

    // ── CRUD handlers ─────────────────────────────────────────────────

    function openNewEditor() {
        TemplatesModel.setEditingId(null);
        TemplatesView.openEditor(null, TemplatesModel.getMergeFields());
    }

    function _handleEdit(id) {
        const tpl = TemplatesModel.getById(id);
        if (!tpl) return;
        TemplatesModel.setEditingId(tpl.ID || tpl.id);
        TemplatesView.openEditor(tpl, TemplatesModel.getMergeFields());
    }

    async function _handleSave() {
        const name      = document.getElementById('st-tpl-name')?.value.trim();
        const subject   = document.getElementById('st-tpl-subject')?.value.trim();
        const body      = TemplatesView.getBodyHTML().trim();
        const scope     = document.getElementById('st-tpl-scope')?.value || 'personal';
        const tagsRaw   = document.getElementById('st-tpl-tags')?.value || '';
        const tags      = tagsRaw.split(',').map(t => t.trim()).filter(Boolean);

        if (!name || !subject || !body) {
            if (window.ToastManager) ToastManager.warning('Please fill in name, subject, and body.');
            return;
        }

        // Frontend guard: non-superadmin cannot set system scope
        if (scope === 'system' && !TemplatesModel.getIsSuperAdmin()) {
            if (window.ToastManager) ToastManager.error('Only super admins can save system templates.');
            return;
        }

        const payload = { name, subject, body, scope, tags };

        const editingId = TemplatesModel.getEditingId();
        let result;
        try {
            result = editingId
                ? await TemplatesModel.updateTemplate(editingId, payload)
                : await TemplatesModel.createTemplate(payload);

            if (result.success) {
                TemplatesView.closeEditor();
                TemplatesView.setAutosaveIndicator('');
                await TemplatesModel.fetchTemplates('all');
                _renderList();
                TemplatesView.updateCounts(TemplatesModel);
                if (window.ToastManager) ToastManager.success(editingId ? 'Template updated.' : 'Template created.');
            } else {
                if (window.ToastManager) ToastManager.error(result.message || 'Save failed.');
            }
        } catch (err) {
            console.error('[Templates] Save error:', err);
            if (window.ToastManager) ToastManager.error('Network error. Please try again.');
        }
    }

    function _handleDeleteRequest(id) {
        const tpl = TemplatesModel.getById(id);
        if (!tpl) return;
        _deleteTargetId = tpl.ID || tpl.id;
        TemplatesView.openDeleteConfirm(tpl.name);
    }

    async function _handleDeleteConfirmed() {
        if (!_deleteTargetId) return;
        try {
            const result = await TemplatesModel.deleteTemplate(_deleteTargetId);
            TemplatesView.closeDeleteConfirm();
            if (result.success) {
                await TemplatesModel.fetchTemplates('all');
                _renderList();
                TemplatesView.updateCounts(TemplatesModel);
                if (window.ToastManager) ToastManager.success('Template deleted.');
            } else {
                if (window.ToastManager) ToastManager.error(result.message || 'Delete failed.');
            }
        } catch {
            if (window.ToastManager) ToastManager.error('Network error.');
        } finally {
            _deleteTargetId = null;
        }
    }

    function _handlePreviewCard(id) {
        const tpl = TemplatesModel.getById(id);
        if (!tpl) return;
        TemplatesModel.setEditingId(tpl.ID || tpl.id);
        TemplatesView.openEditor(tpl, TemplatesModel.getMergeFields());
        setTimeout(_doPreview, 100);
    }

    // ── Preview logic ─────────────────────────────────────────────────
    function _schedulePreview() {
        clearTimeout(_previewDebounce);
        _previewDebounce = setTimeout(_doPreview, 400);
    }

    async function _doPreview() {
        const html = TemplatesView.getBodyHTML();
        const dateFormat = document.getElementById('st-date-format')?.value || '02 Jan 2006';
        const sample     = await TemplatesModel.fetchPreviewSampleData(dateFormat);

        // Apply tokens to body
        if (!html.trim()) {
            TemplatesView.updatePreview('');
        } else {
            const replaced = TemplatesModel.applyTokens(html, sample);
            TemplatesView.updatePreview(replaced);
        }

        // Apply tokens to subject too — pass sample so @params get replaced in chrome
        const rawSubject = document.getElementById('st-tpl-subject')?.value || '';
        const resolvedSubject = TemplatesModel.applyTokensPlain(rawSubject, sample);
        TemplatesView.updatePreviewSubject(resolvedSubject);
    }

    // ── Autosave indicator ─────────────────────────────────────────────
    function _scheduleAutosave() {
        TemplatesView.setAutosaveIndicator('Unsaved changes');
        clearTimeout(_autosaveDebounce);
        _autosaveDebounce = setTimeout(() => {
            TemplatesView.setAutosaveIndicator('Draft saved locally');
        }, 2000);
    }

    // ── Insert field at cursor ─────────────────────────────────────────
    function _insertFieldAtCursor(fieldKey) {
        const canvas = document.getElementById('st-canvas');
        const source = document.getElementById('st-source');

        if (TemplatesView.getEditorMode() === 'source') {
            // Textarea — straightforward string splice
            if (!source) return;
            const start = source.selectionStart;
            const end   = source.selectionEnd;
            source.value = source.value.slice(0, start) + fieldKey + source.value.slice(end);
            source.selectionStart = source.selectionEnd = start + fieldKey.length;
            source.focus();
        } else {
            // contenteditable canvas
            if (!canvas) return;

            canvas.focus();

            // Restore the saved range (from before the dropdown was opened)
            // If nothing saved, fall back to end of canvas
            let range;
            if (_savedRange) {
                // Verify the saved range is still inside the canvas
                try {
                    const sel = window.getSelection();
                    sel.removeAllRanges();
                    sel.addRange(_savedRange);
                    range = _savedRange;
                } catch (_) {
                    range = null;
                }
            }

            if (!range) {
                // No valid saved range — place cursor at very end of canvas
                const sel = window.getSelection();
                sel.removeAllRanges();
                const r = document.createRange();
                r.selectNodeContents(canvas);
                r.collapse(false);
                sel.addRange(r);
                range = r;
            }

            // Delete any current selection, then insert the text node
            range.deleteContents();
            const textNode = document.createTextNode(fieldKey);
            range.insertNode(textNode);

            // Move cursor to after the inserted text
            range.setStartAfter(textNode);
            range.setEndAfter(textNode);
            const sel = window.getSelection();
            sel.removeAllRanges();
            sel.addRange(range);

            // Update saved range to new position
            _savedRange = range.cloneRange();
        }

        _schedulePreview();
        _scheduleAutosave();
        TemplatesView.toggleIntDaysRow(TemplatesView.getBodyHTML());
    }

    // ── Close editor ───────────────────────────────────────────────────
    function _closeEditor() {
        TemplatesView.closeEditor();
        TemplatesModel.setEditingId(null);
        TemplatesView.setAutosaveIndicator('');
    }

    return { init, openNewEditor };
})();

document.addEventListener('DOMContentLoaded', TemplatesController.init);
window.TemplatesController = TemplatesController;