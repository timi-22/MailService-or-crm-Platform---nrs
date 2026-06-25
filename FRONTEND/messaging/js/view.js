/* ============================================================
   messaging/js/view.js  —  MailService multi-channel sender
   Pure DOM rendering: RCS builder, live phone preview, meters,
   SSE progress, message logs.
   ============================================================ */
'use strict';

const MessagingView = (() => {

    const M = () => window.MessagingModel;

    function esc(s) {
        if (s == null) return '';
        return String(s)
            .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
    }

    /* ── channel switch ────────────────────────────────────────────────── */
    function setChannel(channel) {
        document.querySelectorAll('#mg-channel-switch .mg-channel').forEach(b => {
            const on = b.dataset.channel === channel;
            b.classList.toggle('active', on);
            b.setAttribute('aria-selected', on ? 'true' : 'false');
        });
        document.getElementById('mg-sms-pane').hidden = channel !== 'sms';
        document.getElementById('mg-rcs-pane').hidden = channel !== 'rcs';
    }

    /* ── recipients ────────────────────────────────────────────────────── */
    function renderRecipientStatus(validCount, invalidList) {
        const cnt = document.getElementById('mg-recip-count');
        if (cnt) cnt.textContent = `${validCount} number${validCount === 1 ? '' : 's'}`;
        const inv = document.getElementById('mg-recip-invalid');
        if (inv) {
            if (invalidList && invalidList.length) {
                inv.textContent = `${invalidList.length} skipped (invalid)`;
                inv.style.display = 'inline';
            } else {
                inv.textContent = '';
                inv.style.display = 'none';
            }
        }
    }

    function setRecipientsText(text) {
        const ta = document.getElementById('mg-recipients');
        if (ta) ta.value = text;
    }

    /* ── SMS meter ─────────────────────────────────────────────────────── */
    function renderSmsMeter(stats, recipientCount) {
        const set = (id, v) => { const e = document.getElementById(id); if (e) e.textContent = v; };
        set('mg-sms-chars', stats.length);
        set('mg-sms-segments', stats.segments);
        set('mg-sms-encoding', stats.encoding);
        set('mg-sms-total', stats.segments * Math.max(recipientCount, 0));
    }

    /* ── templates ─────────────────────────────────────────────────────── */
    function toggleTemplatePicker(force) {
        const el = document.getElementById('mg-template-picker');
        if (!el) return;
        el.hidden = force != null ? !force : !el.hidden;
    }
    function renderTemplates(templates, channel) {
        const list = document.getElementById('mg-template-list');
        if (!list) return;
        if (!templates.length) { list.innerHTML = `<div class="mg-mini-empty">No ${esc(channel)} templates found.</div>`; return; }
        list.innerHTML = templates.map(t => `
            <button class="mg-template-item" data-tpl-id="${esc(t.id)}" type="button">
                <span class="mg-template-item__name">${esc(t.name || 'Untitled')}</span>
                <span class="mg-template-item__preview">${esc((t.body || t.rcs_body || t.subject || '').slice(0, 80))}</span>
            </button>`).join('');
    }
    function filterTemplates(q) {
        const ql = (q || '').toLowerCase();
        document.querySelectorAll('#mg-template-list .mg-template-item').forEach(it => {
            const txt = it.textContent.toLowerCase();
            it.style.display = txt.includes(ql) ? '' : 'none';
        });
    }

    /* ── segments ──────────────────────────────────────────────────────── */
    function toggleSegmentPicker(force) {
        const el = document.getElementById('mg-segment-picker');
        if (!el) return;
        el.hidden = force != null ? !force : !el.hidden;
    }
    function renderSegments(segments) {
        const list = document.getElementById('mg-segment-list');
        if (!list) return;
        if (!segments.length) { list.innerHTML = `<div class="mg-mini-empty">No segments available.</div>`; return; }
        list.innerHTML = segments.map(s => `
            <button class="mg-segment-item" data-seg-id="${esc(s.id)}" type="button">
                <span class="mg-segment-item__name">${esc(s.name)}</span>
                <span class="mg-segment-item__meta">${esc(s.type || 'static')}${s.member_count != null ? ' · ' + s.member_count + ' members' : ''}</span>
            </button>`).join('');
    }
    function setSegmentLoading(id, loading) {
        const btn = document.querySelector(`.mg-segment-item[data-seg-id="${CSS.escape(String(id))}"]`);
        if (btn) btn.classList.toggle('loading', loading);
    }

    /* ── RCS builder ───────────────────────────────────────────────────── */
    function setRcsType(type) {
        document.querySelectorAll('#mg-rcs-type .mg-rcs-type__btn').forEach(b => b.classList.toggle('active', b.dataset.rcsType === type));
    }

    function _suggestionRows(list, target) {
        if (!list.length) return '<div class="mg-mini-empty mg-mini-empty--inline">No suggestions yet (max 4).</div>';
        return list.map((s, i) => `
            <div class="mg-sugg" data-sugg-target="${target}" data-sugg-idx="${i}">
                <div class="mg-sugg__row">
                    <select class="mg-input mg-input--sm" data-sugg-field="type">
                        <option value="reply"${s.type === 'reply' ? ' selected' : ''}>Reply</option>
                        <option value="action"${s.type === 'action' ? ' selected' : ''}>Action</option>
                    </select>
                    <input class="mg-input mg-input--sm" data-sugg-field="text" placeholder="Button label" value="${esc(s.text)}">
                    <button class="mg-icon-x" data-sugg-remove aria-label="Remove suggestion">&times;</button>
                </div>
                ${s.type === 'action' ? `
                <div class="mg-sugg__row mg-sugg__action">
                    <select class="mg-input mg-input--sm" data-sugg-field="actionType">
                        <option value="url"${(s.action && s.action.type) === 'url' ? ' selected' : ''}>Open URL</option>
                        <option value="dial"${(s.action && s.action.type) === 'dial' ? ' selected' : ''}>Dial number</option>
                    </select>
                    <input class="mg-input mg-input--sm" data-sugg-field="actionValue" placeholder="${(s.action && s.action.type) === 'dial' ? '+234…' : 'https://…'}" value="${esc(s.action ? (s.action.url || s.action.dial || '') : '')}">
                </div>` : `
                <div class="mg-sugg__row">
                    <input class="mg-input mg-input--sm" data-sugg-field="postback" placeholder="Postback data (optional)" value="${esc(s.postback_data)}">
                </div>`}
            </div>`).join('');
    }

    function _cardFields(prefix, card, target) {
        const heights = ['SHORT', 'MEDIUM', 'TALL'];
        return `
        <div class="mg-field">
            <label class="mg-label">Title</label>
            <input class="mg-input" data-card-field="title" placeholder="Card title" value="${esc(card.title)}">
        </div>
        <div class="mg-field">
            <label class="mg-label">Description</label>
            <textarea class="mg-input mg-textarea" data-card-field="description" rows="2" placeholder="Card description">${esc(card.description)}</textarea>
        </div>
        <div class="mg-field-row">
            <div class="mg-field mg-field--grow">
                <label class="mg-label">Media URL</label>
                <input class="mg-input" data-card-field="mediaUrl" placeholder="https://…/image.jpg" value="${esc(card.media.url)}">
            </div>
            <div class="mg-field">
                <label class="mg-label">Height</label>
                <select class="mg-input" data-card-field="mediaHeight">
                    ${heights.map(h => `<option value="${h}"${card.media.height === h ? ' selected' : ''}>${h}</option>`).join('')}
                </select>
            </div>
        </div>
        <div class="mg-field">
            <label class="mg-label">Media alt text</label>
            <input class="mg-input" data-card-field="mediaAlt" placeholder="Accessible description" value="${esc(card.media.alt_text)}">
        </div>
        <div class="mg-sugg-block">
            <div class="mg-sugg-block__head">
                <span>Suggestions</span>
                <button class="mg-btn mg-btn--ghost mg-btn--xs" data-add-sugg="${target}">+ Add</button>
            </div>
            ${_suggestionRows(card.suggestions, target)}
        </div>`;
    }

    function renderRcsBuilder() {
        const wrap = document.getElementById('mg-rcs-builder');
        if (!wrap) return;
        const s = M().get('rcsType');

        if (s === 'text') {
            const st = M();
            wrap.innerHTML = `
                <div class="mg-field">
                    <label class="mg-label">Message text</label>
                    <textarea class="mg-input mg-textarea" id="mg-rcs-text" rows="4" placeholder="Type your RCS message…">${esc(st.get('rcsText'))}</textarea>
                </div>
                <div class="mg-sugg-block">
                    <div class="mg-sugg-block__head">
                        <span>Suggested replies / actions</span>
                        <button class="mg-btn mg-btn--ghost mg-btn--xs" data-add-sugg="text">+ Add</button>
                    </div>
                    ${_suggestionRows(st.get('rcsSuggestions'), 'text')}
                </div>`;
        } else if (s === 'rich_card') {
            wrap.innerHTML = `<div class="mg-card-edit" data-card-scope="card">${_cardFields('card', M().get('richCard'), 'card')}</div>`;
        } else { // carousel
            const cards = M().get('carousel');
            wrap.innerHTML = `
                <div class="mg-carousel-edit" id="mg-carousel-edit">
                    ${cards.map((c, i) => `
                        <div class="mg-card-edit" data-card-scope="carousel" data-card-idx="${i}">
                            <div class="mg-card-edit__head">
                                <span>Card ${i + 1}</span>
                                <button class="mg-icon-x" data-card-remove="${i}" aria-label="Remove card">&times;</button>
                            </div>
                            ${_cardFields('carousel', c, 'carousel:' + i)}
                        </div>`).join('')}
                </div>
                <button class="mg-btn mg-btn--ghost mg-btn--sm" id="mg-add-card" ${cards.length >= 10 ? 'disabled' : ''}>
                    + Add card (${cards.length}/10)
                </button>
                ${cards.length < 2 ? '<p class="mg-hint mg-hint--warn">A carousel needs at least 2 cards.</p>' : ''}`;
        }
    }

    /* ── live phone preview ────────────────────────────────────────────── */
    function renderPreview() {
        const thread = document.getElementById('mg-phone-thread');
        const senderEl = document.getElementById('mg-phone-sender');
        if (!thread) return;
        const st = M();
        const channel = st.get('channel');
        if (senderEl) senderEl.textContent = st.get('sender') || (channel === 'rcs' ? 'RCS Agent' : 'SMS');

        if (channel === 'sms') {
            const txt = st.get('smsText');
            thread.innerHTML = txt
                ? `<div class="mg-bubble mg-bubble--in">${esc(txt).replace(/\n/g, '<br>')}</div>`
                : _previewEmpty('Your SMS will appear here');
            return;
        }

        // RCS
        const type = st.get('rcsType');
        if (type === 'text') {
            const txt = st.get('rcsText');
            const sugg = st.get('rcsSuggestions').filter(s => s.text);
            thread.innerHTML = (txt || sugg.length)
                ? `<div class="mg-bubble mg-bubble--in mg-bubble--rcs">${esc(txt).replace(/\n/g, '<br>') || '<span class="mg-dim">(no text)</span>'}</div>${_chips(sugg)}`
                : _previewEmpty('Your RCS message will appear here');
        } else if (type === 'rich_card') {
            thread.innerHTML = _cardPreview(st.get('richCard'));
        } else {
            const cards = st.get('carousel');
            thread.innerHTML = cards.length
                ? `<div class="mg-carousel-preview">${cards.map(_cardPreview).join('')}</div>`
                : _previewEmpty('Add cards to preview the carousel');
        }
    }

    function _previewEmpty(msg) {
        return `<div class="mg-preview-empty">${esc(msg)}</div>`;
    }
    function _chips(sugg) {
        if (!sugg.length) return '';
        return `<div class="mg-chips-preview">${sugg.map(s => {
            const icon = s.type === 'action' ? (s.action && s.action.type === 'dial' ? '📞 ' : '🔗 ') : '↩ ';
            return `<span class="mg-chip-preview">${icon}${esc(s.text)}</span>`;
        }).join('')}</div>`;
    }
    function _cardPreview(card) {
        if (!card) return '';
        const hasMedia = card.media && card.media.url;
        const heightClass = `mg-card-media--${(card.media && card.media.height || 'MEDIUM').toLowerCase()}`;
        const sugg = (card.suggestions || []).filter(s => s.text);
        return `<div class="mg-card-preview">
            ${hasMedia
                ? `<div class="mg-card-media ${heightClass}" style="background-image:url('${encodeURI(card.media.url)}')"><span class="mg-card-media__fallback">🖼️</span></div>`
                : `<div class="mg-card-media ${heightClass} mg-card-media--empty"><span>🖼️ media</span></div>`}
            <div class="mg-card-preview__body">
                ${card.title ? `<div class="mg-card-preview__title">${esc(card.title)}</div>` : ''}
                ${card.description ? `<div class="mg-card-preview__desc">${esc(card.description)}</div>` : ''}
            </div>
            ${_chips(sugg)}
        </div>`;
    }

    /* ── send + dispatch ───────────────────────────────────────────────── */
    function setSendSummary(text) {
        const el = document.getElementById('mg-send-summary');
        if (el) el.textContent = text;
    }
    function setSendEnabled(enabled) {
        const btn = document.getElementById('mg-send-btn');
        if (btn) btn.disabled = !enabled;
    }
    function showDispatch() {
        document.getElementById('mg-send-bar').hidden = true;
        const d = document.getElementById('mg-dispatch');
        if (d) d.hidden = false;
        const banner = document.getElementById('mg-done-banner'); if (banner) banner.hidden = true;
        const log = document.getElementById('mg-sse-log'); if (log) log.innerHTML = '';
        updateProgress(0, 0, 0);
    }
    function updateProgress(sent, total, failed) {
        const pct = total > 0 ? Math.round((sent / total) * 100) : 0;
        const inner = document.getElementById('mg-progress-inner'); if (inner) inner.style.width = pct + '%';
        const sEl = document.getElementById('mg-progress-sent'); if (sEl) sEl.textContent = `${sent} sent`;
        const pEl = document.getElementById('mg-progress-pct'); if (pEl) pEl.textContent = pct + '%';
        const fEl = document.getElementById('mg-progress-failed'); if (fEl) fEl.textContent = `${failed} failed`;
    }
    function appendSseLog(data) {
        const log = document.getElementById('mg-sse-log');
        if (!log) return;
        const s = (data.status || '').toLowerCase();
        const ok = s === 'sent' || s === 'delivered' || s === 'read';
        const row = document.createElement('div');
        row.className = `mg-sse-row mg-sse-row--${ok ? 'ok' : 'err'}`;
        const to = esc(data.to || data.to_address || data.recipient || '');
        const detail = esc(data.error_reason || data.status || '');
        row.innerHTML = `<span class="mg-sse-row__icon">${ok ? '✓' : '✗'}</span><span class="mg-sse-row__to">${to}</span><span class="mg-sse-row__detail">${detail}</span>`;
        log.appendChild(row);
        log.scrollTop = log.scrollHeight;
    }
    function showDoneBanner(sent, failed) {
        const banner = document.getElementById('mg-done-banner');
        const sum = document.getElementById('mg-done-summary');
        if (sum) sum.textContent = `${sent} sent, ${failed} failed.`;
        if (banner) banner.hidden = false;
    }

    /* ── message logs ──────────────────────────────────────────────────── */
    function showLogsPanel(show) {
        const p = document.getElementById('mg-logs-panel');
        if (p) p.hidden = !show;
    }
    function renderLogsLoading() {
        const r = document.getElementById('mg-logs-region');
        if (r) r.innerHTML = `<div class="mg-loading"><span class="mg-spinner"></span> Loading…</div>`;
    }
    function renderLogs(logs) {
        const r = document.getElementById('mg-logs-region');
        if (!r) return;
        if (!logs.length) { r.innerHTML = `<div class="mg-mini-empty">No messages logged yet.</div>`; return; }
        const fmt = iso => { if (!iso) return '—'; const d = new Date(iso); return isNaN(d) ? '—' : d.toLocaleString(undefined, { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' }); };
        const rows = logs.map(l => {
            const ok = (l.status || '').toLowerCase();
            const cls = ok === 'sent' || ok === 'delivered' || ok === 'read' ? 'ok' : (ok === 'failed' || ok === 'undelivered' || ok === 'error' ? 'err' : 'pending');
            return `<tr>
                <td class="mg-mono">${esc(l.to_address || '—')}</td>
                <td><span class="mg-chan-tag">${esc((l.channel || '').toUpperCase())}</span></td>
                <td><span class="mg-log-status mg-log-status--${cls}">${esc(l.status || '—')}</span></td>
                <td>${l.segments != null ? esc(l.segments) : '—'}</td>
                <td class="mg-log-preview">${esc((l.preview || l.error_reason || '').slice(0, 60))}</td>
                <td class="mg-mono">${esc(fmt(l.sent_at))}</td>
            </tr>`;
        }).join('');
        r.innerHTML = `<div class="mg-table-scroll"><table class="mg-table">
            <thead><tr><th>To</th><th>Channel</th><th>Status</th><th>Seg</th><th>Preview</th><th>Sent</th></tr></thead>
            <tbody>${rows}</tbody></table></div>`;
    }

    return {
        esc,
        setChannel, renderRecipientStatus, setRecipientsText, renderSmsMeter,
        toggleTemplatePicker, renderTemplates, filterTemplates,
        toggleSegmentPicker, renderSegments, setSegmentLoading,
        setRcsType, renderRcsBuilder, renderPreview,
        setSendSummary, setSendEnabled, showDispatch, updateProgress, appendSseLog, showDoneBanner,
        showLogsPanel, renderLogsLoading, renderLogs,
    };
})();

window.MessagingView = MessagingView;
