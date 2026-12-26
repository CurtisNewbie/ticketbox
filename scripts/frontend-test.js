'use strict';

// Seam: pure frontend logic exported by internal/static/static/ticket-logic.js and static CSS/markup contracts in internal/static/static/index.htm.

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const logic = require('../internal/static/static/ticket-logic.js');

test('browser global exposes TicketboxTicketLogic and not DtcTicketLogic without CommonJS', () => {
  const source = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/ticket-logic.js'),
    'utf8'
  );
  const sandbox = {};
  vm.runInNewContext(source, sandbox);
  assert.equal(sandbox.DtcTicketLogic, undefined);
  assert.equal(typeof sandbox.TicketboxTicketLogic, 'object');
  assert.equal(typeof sandbox.TicketboxTicketLogic.resolveTheme, 'function');
  assert.equal(sandbox.TicketboxTicketLogic.THEME_KEY, 'ticketbox.theme');
});

test('embedded frontend uses ticketbox storage keys and no dtc storage key literals', () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const logicSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/ticket-logic.js'),
    'utf8'
  );
  const indexKeys = [
    'ticketbox.ticket-edit.',
    'ticketbox.ticket-edit-del',
    'ticketbox.new-ticket-edit.',
    'ticketbox.new-ticket-edit-del',
    'ticketbox.draft.new',
    'ticketbox.draft.ticket.'
  ];
  indexKeys.forEach((key) => {
    assert.ok(indexSource.includes("'" + key + "'"), key);
  });
  assert.ok(logicSource.includes("'ticketbox.theme'"));
  assert.equal(/['"]dtc\./.test(indexSource), false);
  assert.equal(/['"]dtc\./.test(logicSource), false);
});

test('embedded page links favicon to embedded SVG asset without inline data URI', () => {
  const staticDir = path.join(__dirname, '..', 'internal/static/static');
  const indexSource = fs.readFileSync(path.join(staticDir, 'index.htm'), 'utf8');
  const linkMatch = indexSource.match(/<link\b[^>]*\brel=["']icon["'][^>]*>/i);
  assert.ok(linkMatch, 'missing <link rel="icon"> in index.htm');
  assert.equal(/data:/i.test(linkMatch[0]), false, 'favicon link must not be an inline data URI');
  assert.equal(indexSource.includes('data:image/svg+xml'), false, 'inline data URI favicon must be removed');
  const hrefMatch = linkMatch[0].match(/\bhref=["']([^"']+)["']/i);
  assert.ok(hrefMatch, 'favicon link missing href');
  assert.equal(hrefMatch[1], 'icon.svg');
  assert.ok(fs.existsSync(path.join(staticDir, hrefMatch[1])), 'favicon target missing from embedded static assets');
});

test('embedded icon asset is valid SVG markup', () => {
  const svgPath = path.join(__dirname, '..', 'internal/static/static/icon.svg');
  assert.ok(fs.existsSync(svgPath), 'missing embedded icon asset icon.svg');
  const svg = fs.readFileSync(svgPath, 'utf8');
  assert.match(svg, /^\s*<svg\b[^>]*\bxmlns=["']http:\/\/www\.w3\.org\/2000\/svg["']/);
  assert.match(svg, /\bviewBox=["']0 0 1024 1024["']/);
  assert.match(svg, /<\/svg>\s*$/);
  assert.equal(/<script\b/i.test(svg), false, 'icon SVG must not contain scripts');
  assert.equal(/\b(?:href|xlink:href)=["']https?:\/\//i.test(svg), false, 'icon SVG must not reference external resources');
});

test('single embedded SVG source drives both favicon and app icon build', () => {
  const staticDir = path.join(__dirname, '..', 'internal/static/static');
  const svgs = fs.readdirSync(staticDir).filter((name) => name.toLowerCase().endsWith('.svg'));
  assert.deepEqual(svgs, ['icon.svg']);
  const buildScript = fs.readFileSync(path.join(__dirname, 'build-app.sh'), 'utf8');
  const refs = [...buildScript.matchAll(/[A-Za-z0-9_./-]+\.svg\b/g)].map((match) => match[0]);
  assert.ok(refs.length > 0, 'build script must reference the icon SVG');
  refs.forEach((ref) => assert.equal(path.basename(ref), 'icon.svg', ref));
});

test('embedded ticket table passes item.tooltip to cutCell and titleCell and they set cell.title from tooltip with text fallback', () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  assert.match(
    indexSource,
    /if \(item\.kind === TicketboxTicketLogic\.CELL_KIND_TEXT\) \{\s*if \(item\.unreadBadge\) \{\s*return titleCell\(item\.value, item\.tooltip, item\.unreadBadge, item\.agentStatus\);\s*\}\s*return cutCell\(item\.value, item\.tooltip\);\s*\}/
  );
  assert.match(
    indexSource,
    /function cutCell\(text, tooltip\) \{[\s\S]*?cell\.title = tooltip == null \? text : tooltip;[\s\S]*?\}/
  );
  assert.match(
    indexSource,
    /function titleCell\(text, tooltip, badge, agentStatus\) \{[\s\S]*?cell\.title = tooltip == null \? text : tooltip;[\s\S]*?\}/
  );
});

test('default list page size is 10 and URL builders emit it', () => {
  assert.equal(logic.DEFAULT_LIST_PAGE_SIZE, 10);
  assert.equal(
    logic.ticketListUrl(logic.TAB_TICKETS, 1, logic.DEFAULT_LIST_PAGE_SIZE, '', [], ''),
    '/ticket/list?page=1&size=10'
  );
  assert.equal(
    logic.ticketListUrl(logic.TAB_DELETED, 1, logic.DEFAULT_LIST_PAGE_SIZE, '', [], ''),
    '/ticket/deleted?page=1&size=10'
  );
  assert.equal(
    logic.homeOptionListUrl(1, logic.DEFAULT_LIST_PAGE_SIZE, ''),
    '/home-option/list?page=1&size=10'
  );
});

test('splitLines handles empty and multiline text', () => {
  assert.deepEqual(logic.splitLines(''), []);
  assert.deepEqual(logic.splitLines('a\nb'), ['a', 'b']);
});

test('lineOps reports removed and added lines with line numbers', () => {
  const ops = logic.lineOps('a\nb', 'a\nc');
  assert.deepEqual(ops, [
    { type: logic.OP_EQ, text: 'a', oldNo: 1, newNo: 1 },
    { type: logic.OP_DEL, text: 'b', oldNo: 2 },
    { type: logic.OP_INS, text: 'c', newNo: 2 }
  ]);
});

test('hunks emits a git-style header with context for a multiline change', () => {
  const oldText = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'].join('\n');
  const newText = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'H', 'i'].join('\n');
  const ops = logic.lineOps(oldText, newText);
  const result = logic.hunks(ops);
  assert.equal(result.length, 1);
  assert.equal(result[0].header, '@@ -5,5 +5,5 @@');
  assert.deepEqual(ops.slice(result[0].start, result[0].end + 1).map((op) => op.text), [
    'e', 'f', 'g', 'h', 'H', 'i'
  ]);
});

test('fieldRows renders single-line fields as one removed and one added line', () => {
  const title = logic.FIELDS.find((field) => field.key === 'title');
  assert.deepEqual(logic.fieldRows(title, 'Old title', 'New title'), [
    { type: logic.OP_DEL, text: 'Old title', oldNo: 1 },
    { type: logic.OP_INS, text: 'New title', newNo: 1 }
  ]);
});

test('fieldRows renders multiline hunks and diffs an emptied field', () => {
  const description = logic.FIELDS.find((field) => field.key === 'description');
  const rows = logic.fieldRows(description, '', 'x');
  assert.deepEqual(rows, [
    { hunk: true, text: '@@ -0,0 +1,1 @@' },
    { type: logic.OP_INS, text: 'x', newNo: 1 }
  ]);
});

test('saveAction routes edit, review, no-change, and pending states', () => {
  assert.equal(logic.saveAction(false, true, false), 'review');
  assert.equal(logic.saveAction(false, false, false), 'noop');
  assert.equal(logic.saveAction(true, true, false), 'save');
  assert.equal(logic.saveAction(true, false, false), 'save');
  assert.equal(logic.saveAction(true, true, true), 'ignore');
  assert.equal(logic.saveAction(true, false, true), 'ignore');
});

test('readyButtonVisible shows only for an editable draft with an offered ready transition outside review', () => {
  assert.equal(logic.readyButtonVisible(true, 'draft', false, ['ready']), true);
  assert.equal(logic.readyButtonVisible(true, 'draft', false, []), false);
  assert.equal(logic.readyButtonVisible(true, 'draft', false, ['done']), false);
  assert.equal(logic.readyButtonVisible(true, 'ready', false, ['ready']), false);
  assert.equal(logic.readyButtonVisible(true, 'done', false, ['ready']), false);
  assert.equal(logic.readyButtonVisible(true, 'draft', true, ['ready']), false);
  assert.equal(logic.readyButtonVisible(false, 'draft', false, ['ready']), false);
  assert.equal(logic.readyButtonVisible(true, 'draft', false, null), false);
});

test('diffToggleVisible shows only for an editable ticket with changes outside review', () => {
  assert.equal(logic.diffToggleVisible(true, true, false), true);
  assert.equal(logic.diffToggleVisible(true, false, false), false);
  assert.equal(logic.diffToggleVisible(false, true, false), false);
  assert.equal(logic.diffToggleVisible(true, true, true), false);
});

test('saveButtonVisible shows only for an editable ticket with changes outside review', () => {
  assert.equal(logic.saveButtonVisible(true, true, false), true);
  assert.equal(logic.saveButtonVisible(true, false, false), false);
  assert.equal(logic.saveButtonVisible(false, true, false), false);
  assert.equal(logic.saveButtonVisible(true, true, true), false);
});

test('fieldsMatch compares Title, Home and Description only', () => {
  const saved = { title: 'Title', home: 'Home', description: 'Description', status: 'draft' };
  assert.equal(logic.fieldsMatch({ title: 'Title', home: 'Home', description: 'Description' }, saved), true);
  assert.equal(logic.fieldsMatch({ title: 'Changed', home: 'Home', description: 'Description' }, saved), false);
  assert.equal(logic.fieldsMatch({ title: 'Title', home: 'Changed', description: 'Description' }, saved), false);
  assert.equal(logic.fieldsMatch({ title: 'Title', home: 'Home', description: 'Changed' }, saved), false);
});

test('statusChangeOutcome closes only when Title, Home and Description match the saved ticket', () => {
  const saved = { title: 'Title', home: 'Home', description: 'Description' };
  assert.equal(logic.statusChangeOutcome({ title: 'Title', home: 'Home', description: 'Description' }, saved), 'close');
  assert.equal(logic.statusChangeOutcome({ title: 'Changed', home: 'Home', description: 'Description' }, saved), 'stay');
  assert.equal(logic.statusChangeOutcome({ title: 'Title', home: 'Changed', description: 'Description' }, saved), 'stay');
  assert.equal(logic.statusChangeOutcome({ title: 'Title', home: 'Home', description: 'Changed' }, saved), 'stay');
});

test('rowActions shows Edit only on every live row', () => {
  assert.deepEqual(logic.rowActions({ editable: true }, false), ['edit']);
  assert.deepEqual(logic.rowActions({ editable: false }, false), ['edit']);
});

test('rowActions offers Restore only on restorable deleted rows and no action otherwise', () => {
  assert.deepEqual(logic.rowActions({ editable: true, restorable: true }, true), ['restore']);
  assert.deepEqual(logic.rowActions({ editable: false, restorable: true }, true), ['restore']);
  assert.deepEqual(logic.rowActions({ editable: true, restorable: false }, true), []);
  assert.deepEqual(logic.rowActions({ editable: false }, true), []);
  assert.deepEqual(logic.rowActions(null, true), []);
});

test('field descriptors keep Title, Home and Description ordering', () => {
  assert.deepEqual(logic.FIELDS, [
    { key: 'title', label: 'Title', multiline: false },
    { key: 'home', label: 'Home', multiline: false },
    { key: 'description', label: 'Description', multiline: true }
  ]);
});

test('commentPanel shows the panel and composer for empty non-deleted comments and hides a deleted empty panel', () => {
  assert.deepEqual(logic.commentPanel([], false), { visible: true, composerVisible: true, items: [] });
  assert.deepEqual(logic.commentPanel(null, false), { visible: true, composerVisible: true, items: [] });
  assert.deepEqual(logic.commentPanel(undefined, false), { visible: true, composerVisible: true, items: [] });
  assert.deepEqual(logic.commentPanel([], true), { visible: false, composerVisible: false, items: [] });
  assert.deepEqual(logic.commentPanel(null, true), { visible: false, composerVisible: false, items: [] });
});

test('commentPanel keeps server newest-first order, including equal timestamps', () => {
  const newer = new Date(1700000060000).toLocaleString();
  const older = new Date(1700000000000).toLocaleString();
  const panel = logic.commentPanel([
    { id: 'c1', content: 'later append', time: 1700000060000, source: 'agent', sourceLabel: 'Agent' },
    { id: 'c2', content: 'earlier append', time: 1700000060000, source: 'agent', sourceLabel: 'Agent' },
    { id: 'c3', content: 'older', time: 1700000000000, source: 'agent', sourceLabel: 'Agent' }
  ]);
  assert.deepEqual(panel, {
    visible: true,
    composerVisible: true,
    items: [
      { id: 'c1', time: newer, content: 'later append', source: 'agent', badge: 'Agent', images: [] },
      { id: 'c2', time: newer, content: 'earlier append', source: 'agent', badge: 'Agent', images: [] },
      { id: 'c3', time: older, content: 'older', source: 'agent', badge: 'Agent', images: [] }
    ]
  });
});

test('commentPanel preserves the order returned by the server', () => {
  const first = new Date(1700000000000).toLocaleString();
  const second = new Date(1700000060000).toLocaleString();
  const panel = logic.commentPanel([
    { id: 'first-id', content: 'first', time: 1700000000000, source: 'user', sourceLabel: 'User' },
    { id: 'second-id', content: 'second', time: 1700000060000, source: 'agent', sourceLabel: 'Agent' }
  ]);
  assert.deepEqual(panel, {
    visible: true,
    composerVisible: true,
    items: [
      { id: 'first-id', time: first, content: 'first', source: 'user', badge: 'User', images: [] },
      { id: 'second-id', time: second, content: 'second', source: 'agent', badge: 'Agent', images: [] }
    ]
  });
});

test('commentPanel maps ordered comment images into thumbnails and returns an empty array when absent', () => {
  const time = new Date(1700000000000).toLocaleString();
  const panel = logic.commentPanel([
    {
      id: 'c1',
      content: 'with image',
      time: 1700000000000,
      source: 'user',
      sourceLabel: 'User',
      images: [
        { id: 'img-b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=img-b' },
        { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' }
      ]
    },
    { id: 'c2', content: 'plain', time: 1700000000000, source: 'agent', sourceLabel: 'Agent' }
  ]);
  assert.deepEqual(panel.items, [
    {
      id: 'c1',
      time,
      content: 'with image',
      source: 'user',
      badge: 'User',
      images: [
        { id: 'img-b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=img-b' },
        { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' }
      ]
    },
    { id: 'c2', time, content: 'plain', source: 'agent', badge: 'Agent', images: [] }
  ]);
});

test('commentPanel renders server sourceLabel and falls back to the raw source', () => {
  const time = new Date(1700000000000).toLocaleString();
  const panel = logic.commentPanel([
    { id: 'u1', content: 'from user', time: 1700000000000, source: 'user', sourceLabel: 'User' },
    { id: 'a1', content: 'from agent', time: 1700000000000, source: 'agent', sourceLabel: 'Agent' },
    { id: 'x1', content: 'custom label', time: 1700000000000, source: 'agent', sourceLabel: 'Helper' },
    { id: 'b1', content: 'unknown source', time: 1700000000000, source: 'bot' },
    { content: 'legacy', time: 1700000000000 }
  ]);
  assert.deepEqual(panel.items, [
    { id: 'u1', time, content: 'from user', source: 'user', badge: 'User', images: [] },
    { id: 'a1', time, content: 'from agent', source: 'agent', badge: 'Agent', images: [] },
    { id: 'x1', time, content: 'custom label', source: 'agent', badge: 'Helper', images: [] },
    { id: 'b1', time, content: 'unknown source', source: 'bot', badge: 'bot', images: [] },
    { id: '', time, content: 'legacy', source: '', badge: '', images: [] }
  ]);
});

test('commentAppendPayload sends user source with trimmed content', () => {
  assert.deepEqual(logic.commentAppendPayload('t1', '  hello  '), { id: 't1', content: 'hello', source: 'user', imageIds: [] });
  assert.deepEqual(logic.commentAppendPayload('t1', null), { id: 't1', content: '', source: 'user', imageIds: [] });
  assert.deepEqual(logic.commentAppendPayload('t1', undefined), { id: 't1', content: '', source: 'user', imageIds: [] });
});

test('commentAppendPayload sends user source, trimmed content and ordered imageIds', () => {
  const a = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  const b = { id: 'img-b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=img-b' };
  assert.deepEqual(logic.commentAppendPayload('t1', '  hello  ', [b, a]), {
    id: 't1',
    content: 'hello',
    source: 'user',
    imageIds: ['img-b', 'img-a']
  });
  assert.deepEqual(logic.commentAppendPayload('t1', '', [a]), {
    id: 't1',
    content: '',
    source: 'user',
    imageIds: ['img-a']
  });
});

test('imageLimitMessage formats the server image cap message and stays blank without a cap', () => {
  assert.equal(logic.imageLimitMessage(20), 'At most 20 images are allowed');
  assert.equal(logic.imageLimitMessage(3), 'At most 3 images are allowed');
  assert.equal(logic.imageLimitMessage(2.9), 'At most 2 images are allowed');
  assert.equal(logic.imageLimitMessage(0), '');
  assert.equal(logic.imageLimitMessage(-1), '');
  assert.equal(logic.imageLimitMessage(null), '');
  assert.equal(logic.imageLimitMessage('20'), '');
});

test('commentComposerCheck consumes the server maxImages and invents no cap when absent', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  const twenty = Array.from({ length: 20 }, (_, i) => image('img-' + i));
  const twentyOne = Array.from({ length: 21 }, (_, i) => image('img-' + i));
  assert.equal(logic.COMMENT_MAX_IMAGES, undefined);
  assert.deepEqual(logic.commentComposerCheck('  hello  ', [], 20), { valid: true, error: '' });
  assert.deepEqual(logic.commentComposerCheck('   ', [image('a')], 20), { valid: true, error: '' });
  assert.deepEqual(logic.commentComposerCheck('hello', twenty, 20), { valid: true, error: '' });
  assert.deepEqual(logic.commentComposerCheck('   ', [], 20), { valid: false, error: 'Content is required' });
  assert.deepEqual(logic.commentComposerCheck(null, null, 20), { valid: false, error: 'Content is required' });
  assert.deepEqual(logic.commentComposerCheck('hello', twentyOne, 20), {
    valid: false,
    error: 'At most 20 images are allowed'
  });
  assert.deepEqual(logic.commentComposerCheck('hello', twentyOne, 3), {
    valid: false,
    error: 'At most 3 images are allowed'
  });
  assert.deepEqual(logic.commentComposerCheck('hello', twentyOne), { valid: true, error: '' });
  assert.deepEqual(logic.commentComposerCheck('hello', twentyOne, 0), { valid: true, error: '' });
  assert.deepEqual(logic.commentComposerCheck('hello', twentyOne, null), { valid: true, error: '' });
});

test('commentImageLimitExceeded accounts for staged, pending and incoming images against the server maxImages', () => {
  const images = (count) => Array.from({ length: count }, (_, i) => ({
    id: 'img-' + i, filename: 'img-' + i + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-' + i
  }));
  assert.equal(logic.commentImageLimitExceeded(images(19), 0, 1, 20), false);
  assert.equal(logic.commentImageLimitExceeded(images(20), 0, 1, 20), true);
  assert.equal(logic.commentImageLimitExceeded(images(19), 1, 0, 20), false);
  assert.equal(logic.commentImageLimitExceeded(images(19), 1, 1, 20), true);
  assert.equal(logic.commentImageLimitExceeded(null, 0, 21, 20), true);
  assert.equal(logic.commentImageLimitExceeded(null, 'x', 0, 20), false);
  assert.equal(logic.commentImageLimitExceeded(null, 0, 21), false);
  assert.equal(logic.commentImageLimitExceeded(null, 0, 21, 0), false);
});

test('frontend comment composer reuses image attach controls, staged thumbnails and posted comment thumbnails', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const comments = index.match(/<aside id="v-comments"[\s\S]*?<\/aside>/);
  assert.ok(comments, 'missing comments aside');
  assert.match(comments[0], /id="v-comment-form"/);
  assert.match(comments[0], /id="v-comment-image-pick"/);
  const fileInput = comments[0].match(/<input[^>]*id="v-comment-image-file"[^>]*>/);
  assert.ok(fileInput, 'missing comment image file input');
  assert.match(fileInput[0], /type="file"/);
  assert.match(fileInput[0], /accept="image\/\*"/);
  assert.match(fileInput[0], /\bmultiple\b/);
  assert.match(comments[0], /id="v-comment-images"/);
  assert.match(index, /function renderCommentImages\(\)/);
  assert.match(index, /commentAppendPayload\(ticket\.id, typed, commentImages\)/);
  assert.match(index, /commentComposerCheck\(typed, commentImages, viewCommentMaxImages\)/);
  assert.match(index, /commentImageLimitExceeded\(commentImages, commentImageState\.pending, count, viewCommentMaxImages\)/);
  assert.match(index, /viewCommentMaxImages = maxImages/);
  assert.match(index, /badge\.textContent = item\.badge/);
  assert.match(index, /onImagePaste\(event, commentImageFlow\)/);
  assert.match(index, /onImageDrop\(event, commentImageFlow, commentInput\)/);
  assert.match(index, /function renderViewComments\(comments\) \{[\s\S]*?item\.images\.forEach\([\s\S]*?imageThumbNode\([\s\S]*?\}/);
  assert.match(index, /imageThumbNode\(image, image\.filename \|\| 'Ticket Image', null\)/);
});

test('frontend comments expose Edit and Delete actions, inline edit composer, confirmation, refetch and edited tooltip', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const comments = index.match(/<aside id="v-comments"[\s\S]*?<\/aside>/);
  assert.ok(comments, 'missing comments aside');
  assert.match(comments[0], /<template id="v-comment-edit-template">[\s\S]*id="v-comment-edit-input"[\s\S]*id="v-comment-edit-images"[\s\S]*id="v-comment-edit-image-pick"[\s\S]*id="v-comment-edit-image-file"[\s\S]*id="v-comment-edit-cancel"[\s\S]*id="v-comment-edit-save"[\s\S]*<\/template>/);
  const editInput = comments[0].match(/<textarea[^>]*id="v-comment-edit-input"[^>]*>/);
  assert.ok(editInput, 'missing inline edit textarea');
  assert.match(editInput[0], /autocorrect="off"/);
  assert.match(editInput[0], /autocapitalize="off"/);
  assert.match(editInput[0], /spellcheck="false"/);
  assert.match(editInput[0], /autocomplete="off"/);
  assert.match(index, /function renderCommentEditImages\(\)/);
  assert.match(index, /editCommentImageFlow/);
  assert.match(index, /commentComposerCheck\(content, images, viewCommentMaxImages\)/);
  assert.match(index, /commentUpdatePayload\(ticket\.id, commentId, content, images\)/);
  assert.match(index, /postJson\('\/ticket\/comment\/update'/);
  assert.match(index, /commentEditResult\(/);
  assert.match(index, /function startCommentEdit\(item\)/);
  assert.match(index, /function cancelCommentEdit\(\)/);
  assert.match(index, /function saveCommentEdit\(/);
  assert.match(index, /function deleteComment\(item\)/);
  assert.match(index, /commentDeleteConfirm\(\)/);
  assert.match(index, /askConfirm\(confirm\.title, confirm\.message, confirm\.okLabel, true\)/);
  assert.match(index, /commentDeletePayload\(ticket\.id, /);
  assert.match(index, /postJson\('\/ticket\/comment\/delete'/);
  assert.match(index, /item\.editedLabel/);
  assert.match(index, /item\.editedAt/);
  assert.match(index, /if \(!deleted && !editing && item\.id !== ''\) \{[\s\S]*?editButton\.textContent = 'Edit';[\s\S]*?deleteButton\.textContent = 'Delete';[\s\S]*?toggleButton\.setAttribute\('aria-label', 'Comment Actions'\);[\s\S]*?actions\.appendChild\(toggleButton\);/);
  assert.match(index, /function saveCommentEdit\([\s\S]*?loadViewComments\(/);
  assert.match(index, /commentEditResult\(saveError\)/);
  assert.match(index, /function deleteComment\(item\) \{[\s\S]*?deleteCommentPending = true;[\s\S]*?refresh\(state\.page\);[\s\S]*?loadViewComments\(/);
  assert.equal(/row\.unreadCommentCount\s*=/.test(index), false);
});

test('frontend comment rows expose an icon-only Comment Actions toggle with inline three-dot SVG and hover, focus, touch and open visibility', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const comments = index.match(/<aside id="v-comments"[\s\S]*?<\/aside>/);
  assert.ok(comments, 'missing comments aside');
  const iconTemplate = comments[0].match(/<template id="v-comment-actions-icon-template">([\s\S]*?)<\/template>/);
  assert.ok(iconTemplate, 'missing comment actions icon template');
  assert.match(iconTemplate[1], /<svg\b[^>]*aria-hidden="true"/);
  const circles = [...iconTemplate[1].matchAll(/<circle\b[^>]*\bcx="([^"]+)"[^>]*\bcy="([^"]+)"/g)];
  assert.equal(circles.length, 3, 'icon must have three dots');
  assert.equal(new Set(circles.map((match) => match[2])).size, 1, 'dots must sit on one horizontal line');
  assert.equal(new Set(circles.map((match) => match[1])).size, 3, 'dots must be distinct horizontally');

  assert.match(index, /toggleButton\.className = 'copy-icon-button comment-actions-toggle';/);
  assert.match(index, /toggleButton\.setAttribute\('aria-label', 'Comment Actions'\);/);
  assert.match(index, /toggleButton\.title = 'Comment Actions';/);
  assert.match(index, /var actionButtons = document\.createElement\('div'\);\s*actionButtons\.className = 'comment-action-buttons';/);
  assert.match(index, /editButton\.textContent = 'Edit';/);
  assert.match(index, /deleteButton\.textContent = 'Delete';/);
  assert.match(index, /toggleButton\.disabled = editingCommentId !== '' \|\| commentMutationPending\(\);/);
  assert.match(index, /Array\.prototype\.forEach\.call\(list\.querySelectorAll\('\.comment-actions button'\), function \(button\) \{\s*button\.disabled = disabled;\s*\}\);/);

  const hoverMedia = index.match(/\n  @media \(hover: hover\) \{([\s\S]*?)\n  \}/);
  assert.ok(hoverMedia, 'missing @media (hover: hover) reveal rules');
  assert.match(hoverMedia[1], /\.comment-actions-toggle\s*\{[^}]*opacity:\s*0/);
  assert.match(hoverMedia[1], /\.comment:hover \.comment-actions-toggle/);
  assert.match(hoverMedia[1], /\.comment:focus-within \.comment-actions-toggle/);
  assert.match(hoverMedia[1], /\.comment\.comment-actions-open \.comment-actions-toggle/);
  assert.ok(index.includes('@media (hover: hover)'), 'no-hover devices must keep the icon outside the hidden rule');

  const actionsRule = index.match(/\.comment-actions \{([^}]*)\}/);
  assert.ok(actionsRule, 'missing .comment-actions rule');
  assert.match(actionsRule[1], /gap:\s*6px/);
  const buttonsRule = index.match(/\.comment-action-buttons \{([^}]*)\}/);
  assert.ok(buttonsRule, 'missing .comment-action-buttons rule');
  assert.match(buttonsRule[1], /gap:\s*6px/);
  const actionButtonRule = index.match(/\.comment-actions \.comment-action-buttons button \{([^}]*)\}/);
  assert.ok(actionButtonRule, 'missing Edit/Delete button styling rule');
  assert.match(actionButtonRule[1], /padding:\s*2px 8px/);
  assert.match(actionButtonRule[1], /font-size:\s*12px/);
  const activeRule = index.match(/\.comment-actions \.comment-actions-toggle\[aria-expanded="true"\] \{([^}]*)\}/);
  assert.ok(activeRule, 'missing expanded toggle active style');
  assert.match(activeRule[1], /color:\s*var\(--text\)/);
  assert.match(index, /\.copy-icon-button:focus-visible \{ outline: 2px solid var\(--accent\); outline-offset: 2px; \}/);
});

test('frontend comment actions project open state through one entry helper used by render and sync', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const helper = index.match(/function applyCommentActionsEntryOpen\(entry, open\) \{[\s\S]*?\n  \}/);
  assert.ok(helper, 'missing applyCommentActionsEntryOpen');
  assert.match(helper[0], /entry\.classList\.toggle\('comment-actions-open', open\);/);
  assert.match(helper[0], /toggle\.setAttribute\('aria-expanded', String\(open\)\);/);
  assert.match(helper[0], /buttons\.hidden = !open;/);
  const syncFn = index.match(/function syncCommentActionsOpen\(\) \{[\s\S]*?\n  \}/);
  assert.ok(syncFn, 'missing syncCommentActionsOpen');
  assert.match(syncFn[0], /applyCommentActionsEntryOpen\(entry, open\);/);
  assert.equal(/entry\.classList\.toggle\(|setAttribute\('aria-expanded'|buttons\.hidden/.test(syncFn[0].replace(/applyCommentActionsEntryOpen\(entry, open\);/, '')), false, 'sync must not duplicate open projection');
  const renderFn = index.match(/function renderViewComments\(comments\) \{[\s\S]*?\n  \}/);
  assert.ok(renderFn, 'missing renderViewComments');
  assert.match(renderFn[0], /applyCommentActionsEntryOpen\(entry, item\.id !== '' && item\.id === openCommentActionsId\);/);
  assert.equal(/actionButtons\.hidden =|toggleButton\.setAttribute\('aria-expanded'/.test(renderFn[0]), false, 'render must not duplicate open projection');
});

test('frontend comment actions toggle ignores pointer events at rest and restores them on hover, focus and open', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const hoverMedia = index.match(/\n  @media \(hover: hover\) \{([\s\S]*?)\n  \}/);
  assert.ok(hoverMedia, 'missing @media (hover: hover) reveal rules');
  const restRule = hoverMedia[1].match(/\.comment-actions-toggle\s*\{([^}]*)\}/);
  assert.ok(restRule, 'missing hidden toggle rest rule');
  assert.match(restRule[1], /opacity:\s*0/);
  assert.match(restRule[1], /pointer-events:\s*none/);
  const revealRule = hoverMedia[1].match(/\.comment:hover \.comment-actions-toggle,\s*\.comment:focus-within \.comment-actions-toggle,\s*\.comment\.comment-actions-open \.comment-actions-toggle\s*\{([^}]*)\}/);
  assert.ok(revealRule, 'missing hover, focus and open reveal rule');
  assert.match(revealRule[1], /opacity:\s*1/);
  assert.match(revealRule[1], /pointer-events:\s*auto/);
  assert.equal(/visibility:\s*hidden|display:\s*none/.test(restRule[1]), false, 'hidden toggle must stay keyboard focusable');
});

test('commentActionsEscapeAction closes open comments only on Escape while the view dialog is topmost', () => {
  assert.equal(logic.commentActionsEscapeAction(true, false, 'c1', true, false), 'close');
  assert.equal(logic.commentActionsEscapeAction(true, false, '', true, false), 'ignore');
  assert.equal(logic.commentActionsEscapeAction(false, false, 'c1', true, false), 'ignore');
  assert.equal(logic.commentActionsEscapeAction(true, true, 'c1', true, false), 'ignore');
  assert.equal(logic.commentActionsEscapeAction(true, false, 'c1', false, false), 'ignore');
  assert.equal(logic.commentActionsEscapeAction(true, false, 'c1', true, true), 'ignore');
});

test('frontend comment actions dismiss on outside click and Escape and return focus to the reveal icon', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function toggleCommentActions\(item\) \{[\s\S]*?openCommentActionsId = TicketboxTicketLogic\.commentActionsOpenId\(openCommentActionsId, item\.id\);[\s\S]*?syncCommentActionsOpen\(\);/);
  assert.match(index, /document\.addEventListener\('click', function \(event\) \{[\s\S]*?if \(openCommentActionsId === '' \|\| editingCommentId !== ''\) \{\s*return;\s*\}[\s\S]*?var topmost = topmostOpenDialog\(\);[\s\S]*?if \(!topmost \|\| topmost\.id !== 'view-dialog'\) \{\s*return;\s*\}[\s\S]*?var targetDialog = event\.target && event\.target\.closest \? event\.target\.closest\('dialog'\) : null;[\s\S]*?if \(targetDialog && targetDialog\.id !== 'view-dialog'\) \{\s*return;\s*\}[\s\S]*?var entry = commentActionsEntry\(openCommentActionsId\);[\s\S]*?querySelector\('\.comment-actions'\)[\s\S]*?contains\(event\.target\)[\s\S]*?closeCommentActions\(\);/);
  assert.match(index, /var commentAction = TicketboxTicketLogic\.commentActionsEscapeAction\(\s*event\.key === 'Escape',\s*event\.defaultPrevented,\s*openCommentActionsId,\s*!!topmost && topmost\.id === 'view-dialog',\s*editingCommentId !== ''\s*\);/);
  assert.match(index, /if \(commentAction === 'close'\) \{[\s\S]*?var focusInActions = !!\(group && active && group\.contains\(active\)\);[\s\S]*?event\.preventDefault\(\);\s*closeCommentActions\(\);[\s\S]*?if \(focusInActions\) \{[\s\S]*?querySelector\('\.comment-actions-toggle'\)[\s\S]*?\.focus\(\);[\s\S]*?\}\s*return;\s*\}/);
});

test('frontend comment rows render no actions block for deleted tickets or legacy comments without an id', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const renderFn = index.match(/function renderViewComments\(comments\) \{[\s\S]*?\n  \}/);
  assert.ok(renderFn, 'missing renderViewComments');
  const gate = renderFn[0].match(/if \(!deleted && !editing && item\.id !== ''\) \{([\s\S]*?)\n      \}/);
  assert.ok(gate, 'missing deleted, editing and empty-id guard for comment actions');
  assert.match(gate[1], /var actions = document\.createElement\('div'\);/);
  assert.match(gate[1], /actions\.className = 'comment-actions';/);
  assert.match(gate[1], /toggleButton\.className = 'copy-icon-button comment-actions-toggle';/);
  assert.match(gate[1], /editButton\.textContent = 'Edit';/);
  assert.match(gate[1], /deleteButton\.textContent = 'Delete';/);
  const outside = renderFn[0].replace(gate[0], '');
  assert.equal(/comment-actions/.test(outside), false, 'no comment action controls may render outside the guard');
});

test('frontend comment actions reset on comment reload, edit start/cancel/save and successful delete while delete cancel and failure keep them open', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const loadFn = index.match(/async function loadViewComments\(ticketId\) \{[\s\S]*?\n  \}/);
  assert.ok(loadFn, 'missing loadViewComments');
  assert.match(loadFn[0], /openCommentActionsId = '';[\s\S]*?renderViewComments\(\[\]\);/);
  const clearFn = index.match(/function clearCommentEdit\(\) \{[\s\S]*?\n  \}/);
  assert.ok(clearFn, 'missing clearCommentEdit');
  assert.match(clearFn[0], /openCommentActionsId = '';/);
  const startFn = index.match(/function startCommentEdit\(item\) \{[\s\S]*?\n  \}/);
  assert.ok(startFn, 'missing startCommentEdit');
  assert.match(startFn[0], /openCommentActionsId = '';[\s\S]*?editingCommentId = state\.commentId;[\s\S]*?renderViewComments\(currentViewComments\);/);
  const cancelFn = index.match(/function cancelCommentEdit\(\) \{[\s\S]*?\n  \}/);
  assert.ok(cancelFn, 'missing cancelCommentEdit');
  assert.match(cancelFn[0], /clearCommentEdit\(\);[\s\S]*?renderViewComments\(currentViewComments\);/);
  const saveFn = index.match(/async function saveCommentEdit\(\) \{[\s\S]*?\n  \}/);
  assert.ok(saveFn, 'missing saveCommentEdit');
  assert.match(saveFn[0], /clearCommentEdit\(\);[\s\S]*?renderViewComments\(currentViewComments\);/);
  const deleteFn = index.match(/async function deleteComment\(item\) \{[\s\S]*?\n  \}/);
  assert.ok(deleteFn, 'missing deleteComment');
  assert.equal(/openCommentActionsId\s*=/.test(deleteFn[0]), false, 'delete cancel and failure must leave open actions alone');
  assert.match(deleteFn[0], /if \(!\(await askConfirm\([\s\S]*?\)\)\) \{\s*return;\s*\}[\s\S]*?await loadViewComments\(ticket\.id\);/);
  assert.match(index, /function toggleCommentActions\(item\) \{[\s\S]*?!canComment\(\)[\s\S]*?editingCommentId !== ''/);
});

test('frontend comment mutations guard double-submit and block conflicting controls while pending', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /var commentSubmitPending = false;/);
  assert.match(index, /var deleteCommentPending = false;/);
  assert.match(index, /function syncCommentMutationState\(\)/);
  assert.match(index, /function syncCommentControls\(\)/);
  assert.match(index, /button\.disabled = !TicketboxTicketLogic\.saveEligible\(commentImageState\.pending, commentMutationPending\(\)\)/);
  assert.match(index, /if \(commentMutationPending\(\) \|\| button\.disabled\) \{\s*return;/);
  assert.match(index, /function saveCommentEdit\(\) \{[\s\S]*?if \(!ticket \|\| ticket\.restorable \|\| !editingCommentId \|\| commentMutationPending\(\)\) \{[\s\S]*?var commentId = editingCommentId;[\s\S]*?var content = editingCommentContent;[\s\S]*?var images = editingCommentImages;[\s\S]*?await postJson\('\/ticket\/comment\/update', TicketboxTicketLogic\.commentUpdatePayload\(ticket\.id, commentId, content, images\)\)/);
  assert.match(index, /function startCommentEdit\(item\) \{[\s\S]*?editingCommentId !== ''[\s\S]*?return;[\s\S]*?editingCommentId = state\.commentId;/);
  assert.match(index, /if \(!deleted && !editing && item\.id !== ''\) \{/);
  assert.match(index, /function deleteComment\(item\) \{[\s\S]*?commentMutationPending\(\) \|\| editingCommentId !== ''/);
  assert.match(index, /deleteCommentPending = true;[\s\S]*?await postJson\('\/ticket\/comment\/delete'/);
  assert.match(index, /commentSubmitPending = true;[\s\S]*?await postJson\('\/ticket\/comment'/);
});

test('commentComposerResult reports clear and error message without echoing typed text', () => {
  assert.deepEqual(logic.commentComposerResult(null), { clear: true, error: '' });
  assert.deepEqual(logic.commentComposerResult(new Error('Content is required')), {
    clear: false,
    error: 'Content is required'
  });
  assert.deepEqual(logic.commentComposerResult({}), { clear: false, error: 'Comment failed' });
  assert.match(fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8'), /commentComposerResult\(postError\)/);
});

test('frontend comment composer action rows keep their button gap', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const actions = index.match(/\.comment-composer-actions \{([^}]*)\}/);
  assert.ok(actions, 'missing .comment-composer-actions rule');
  assert.match(actions[1], /display:\s*flex/);
  assert.match(actions[1], /gap:\s*8px/);
});

test('frontend comment edit success re-enables the comment composer', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function saveCommentEdit\(\) \{[\s\S]*?clearCommentEdit\(\);\s*renderViewComments\(currentViewComments\);\s*syncCommentMutationState\(\);\s*if \(byId\('view-dialog'\)\.open/);
});

test('commentPanel maps an editedAt into an Edited label with formatted edit time and omits it when unedited', () => {
  const time = new Date(1700000000000).toLocaleString();
  const edited = new Date(1700000090000).toLocaleString();
  const panel = logic.commentPanel([
    { id: 'c1', content: 'edited text', time: 1700000000000, source: 'user', sourceLabel: 'User', editedAt: 1700000090000 },
    { id: 'c2', content: 'plain text', time: 1700000000000, source: 'agent', sourceLabel: 'Agent' }
  ]);
  assert.deepEqual(panel.items, [
    {
      id: 'c1',
      time,
      content: 'edited text',
      source: 'user',
      badge: 'User',
      images: [],
      edited: true,
      editedLabel: 'Edited',
      editedAt: edited
    },
    { id: 'c2', time, content: 'plain text', source: 'agent', badge: 'Agent', images: [] }
  ]);
  assert.equal(Object.prototype.hasOwnProperty.call(panel.items[1], 'editedAt'), false);
});

test('commentUpdatePayload sends trimmed content and ordered replacement imageIds', () => {
  const a = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  const b = { id: 'img-b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=img-b' };
  assert.deepEqual(logic.commentUpdatePayload('t1', 'c1', '  edited  ', [b, a]), {
    id: 't1',
    commentId: 'c1',
    content: 'edited',
    imageIds: ['img-b', 'img-a']
  });
  assert.deepEqual(logic.commentUpdatePayload('t1', 'c1', null, []), {
    id: 't1',
    commentId: 'c1',
    content: '',
    imageIds: []
  });
  assert.deepEqual(logic.commentUpdatePayload(null, undefined, 'x'), {
    id: '',
    commentId: '',
    content: 'x',
    imageIds: []
  });
});

test('commentDeletePayload names the ticket and comment and commentDeleteConfirm states the consequence', () => {
  assert.deepEqual(logic.commentDeletePayload('t1', 'c1'), { id: 't1', commentId: 'c1' });
  assert.deepEqual(logic.commentDeletePayload(null, null), { id: '', commentId: '' });
  const confirm = logic.commentDeleteConfirm();
  assert.equal(confirm.title, 'Delete Comment');
  assert.equal(confirm.okLabel, 'Delete');
  assert.match(confirm.message, /permanently/);
  assert.match(confirm.message, /images/);
});

test('commentEditStart copies the comment into editable state and commentEditResult reports close and error', () => {
  const a = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  const edit = logic.commentEditStart({
    id: 'c1', content: 'original', images: [a]
  });
  assert.deepEqual(edit, { commentId: 'c1', content: 'original', images: [a] });
  assert.deepEqual(logic.commentEditStart(null), { commentId: '', content: '', images: [] });

  const failure = logic.commentEditResult(new Error('Comment is empty'));
  assert.deepEqual(failure, { close: false, error: 'Comment is empty' });
  assert.equal(Object.prototype.hasOwnProperty.call(failure, 'edit'), false);

  const fallback = logic.commentEditResult({});
  assert.deepEqual(fallback, { close: false, error: 'Comment failed' });

  const success = logic.commentEditResult(null);
  assert.deepEqual(success, { close: true, error: '' });
});

test('commentActionsOpenId opens one comment at a time and closes on the same id or reset', () => {
  assert.equal(logic.commentActionsOpenId('', 'c1'), 'c1');
  assert.equal(logic.commentActionsOpenId('c1', 'c1'), '');
  assert.equal(logic.commentActionsOpenId('c1', 'c2'), 'c2');
  assert.equal(logic.commentActionsOpenId('c2', ''), '');
  assert.equal(logic.commentActionsOpenId(null, 'c1'), 'c1');
  assert.equal(logic.commentActionsOpenId('c1', null), '');
});

test('resolveTheme keeps dark and falls back to light for missing or invalid values', () => {
  assert.equal(logic.resolveTheme('dark'), 'dark');
  assert.equal(logic.resolveTheme('light'), 'light');
  assert.equal(logic.resolveTheme(null), 'light');
  assert.equal(logic.resolveTheme(undefined), 'light');
  assert.equal(logic.resolveTheme(''), 'light');
  assert.equal(logic.resolveTheme('blue'), 'light');
});

test('toggleTheme switches between light and dark', () => {
  assert.equal(logic.toggleTheme('light'), 'dark');
  assert.equal(logic.toggleTheme('dark'), 'light');
});

test('themeLabel names the next action for the current theme', () => {
  assert.equal(logic.themeLabel('light'), 'Dark Mode');
  assert.equal(logic.themeLabel('dark'), 'Light Mode');
});

test('themeIcon shows the target mode icon for the current theme', () => {
  assert.equal(logic.themeIcon('dark'), 'sun');
  assert.equal(logic.themeIcon('light'), 'moon');
  assert.equal(logic.themeIcon(null), 'moon');
  assert.equal(logic.themeIcon('unknown'), 'moon');
});

test('statusTone maps the five statuses and falls back to gray', () => {
  assert.equal(logic.statusTone('draft'), 'gray');
  assert.equal(logic.statusTone('ready'), 'green');
  assert.equal(logic.statusTone('followed'), 'blue');
  assert.equal(logic.statusTone('done'), 'purple');
  assert.equal(logic.statusTone('closed'), 'red');
  assert.equal(logic.statusTone('unknown'), 'gray');
  assert.equal(logic.statusTone(''), 'gray');
  assert.equal(logic.statusTone(null), 'gray');
  assert.equal(logic.statusTone(undefined), 'gray');
});

test('statusGroups lists non-empty groups in metadata order with page-local counts and preserved ticket order', () => {
  const statuses = [
    { value: 'draft', label: 'Draft' },
    { value: 'ready', label: 'Ready' },
    { value: 'followed', label: 'Followed' },
    { value: 'done', label: 'Done' },
    { value: 'closed', label: 'Closed' }
  ];
  const readyFirst = { id: 'r1', status: 'ready' };
  const done = { id: 'd1', status: 'done' };
  const readySecond = { id: 'r2', status: 'ready' };
  const closed = { id: 'c1', status: 'closed' };
  assert.deepEqual(logic.statusGroups([readyFirst, done, readySecond, closed], statuses), [
    { status: 'ready', tickets: [readyFirst, readySecond], count: 2 },
    { status: 'done', tickets: [done], count: 1 },
    { status: 'closed', tickets: [closed], count: 1 }
  ]);
  assert.deepEqual(logic.statusGroups([], statuses), []);
  assert.deepEqual(logic.statusGroups([readyFirst], null), [
    { status: 'ready', tickets: [readyFirst], count: 1 }
  ]);
});

test('statusGroups appends unknown statuses in first-appearance order after known statuses', () => {
  const statuses = [
    { value: 'draft', label: 'Draft' },
    { value: 'ready', label: 'Ready' }
  ];
  const unknownA = { id: 'a1', status: 'blocked' };
  const unknownB = { id: 'b1', status: 'archived' };
  const unknownA2 = { id: 'a2', status: 'blocked' };
  const ready = { id: 'r1', status: 'ready' };
  assert.deepEqual(logic.statusGroups([unknownA, unknownB, ready, unknownA2], statuses), [
    { status: 'ready', tickets: [ready], count: 1 },
    { status: 'blocked', tickets: [unknownA, unknownA2], count: 2 },
    { status: 'archived', tickets: [unknownB], count: 1 }
  ]);
});

test('formatShortTime omits the year for the current year and includes it for other years', () => {
  const now = new Date(2026, 5, 15, 12, 0).getTime();
  const sameYear = new Date(2026, 4, 3, 9, 5).getTime();
  const otherYear = new Date(2025, 11, 31, 23, 59).getTime();
  assert.equal(
    logic.formatShortTime(sameYear, now),
    new Date(sameYear).toLocaleString(undefined, { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
  );
  assert.equal(
    logic.formatShortTime(otherYear, now),
    new Date(otherYear).toLocaleString(undefined, { month: 'numeric', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit' })
  );
});

test('formatShortTime falls back to formatTime for invalid values', () => {
  assert.equal(logic.formatShortTime('not-a-date'), logic.formatTime('not-a-date'));
});

test('homeOptionSearchKeyword trims input and treats missing values as empty', () => {
  assert.equal(logic.homeOptionSearchKeyword('  TICKETBOX  '), 'TICKETBOX');
  assert.equal(logic.homeOptionSearchKeyword('   '), '');
  assert.equal(logic.homeOptionSearchKeyword(''), '');
  assert.equal(logic.homeOptionSearchKeyword(null), '');
  assert.equal(logic.homeOptionSearchKeyword(undefined), '');
});

test('homeOptionSearchEligible fires only for a non-empty trimmed keyword', () => {
  assert.equal(logic.homeOptionSearchEligible('ticketbox'), true);
  assert.equal(logic.homeOptionSearchEligible('  ticketbox  '), true);
  assert.equal(logic.homeOptionSearchEligible(''), false);
  assert.equal(logic.homeOptionSearchEligible('   '), false);
  assert.equal(logic.homeOptionSearchEligible(null), false);
  assert.equal(logic.homeOptionSearchEligible(undefined), false);
});

test('homeOptionListUrl encodes paging and only includes a trimmed non-empty keyword', () => {
  assert.equal(logic.homeOptionListUrl(1, 20, ''), '/home-option/list?page=1&size=20');
  assert.equal(logic.homeOptionListUrl(1, 20, '   '), '/home-option/list?page=1&size=20');
  assert.equal(logic.homeOptionListUrl(2, 50, '  TICKETBOX  '), '/home-option/list?page=2&size=50&q=TICKETBOX');
  assert.equal(logic.homeOptionListUrl(1, 20, '100%_\\'), '/home-option/list?page=1&size=20&q=100%25_%5C');
});

test('homeOptionListData normalizes the page payload and keeps entries as an array', () => {
  const entries = [{ id: 'a', name: 'ticketbox', createdAt: 1, updatedAt: 2 }];
  assert.deepEqual(logic.homeOptionListData({
    page: 2,
    size: 50,
    total: 21,
    maxNameLen: 600,
    homeOptions: entries
  }), {
    page: 2,
    size: 50,
    total: 21,
    maxNameLen: 600,
    homeOptions: entries
  });
  assert.deepEqual(logic.homeOptionListData(null), {
    page: 1,
    size: 0,
    total: 0,
    maxNameLen: 0,
    homeOptions: []
  });
});

test('homeOptionRenameConfirm names the target and consequence', () => {
  const confirm = logic.homeOptionRenameConfirm('ticketbox', 'portal');
  assert.equal(confirm.title, 'Rename Home Option');
  assert.equal(confirm.okLabel, 'Rename');
  assert.match(confirm.message, /"ticketbox"/);
  assert.match(confirm.message, /"portal"/);
  assert.match(confirm.message, /existing tickets/i);
});

test('homeOptionDeleteConfirm names the target and permanent consequence', () => {
  const confirm = logic.homeOptionDeleteConfirm('ticketbox');
  assert.equal(confirm.title, 'Delete Home Option');
  assert.equal(confirm.okLabel, 'Delete');
  assert.match(confirm.message, /"ticketbox"/);
  assert.match(confirm.message, /permanently/i);
  assert.match(confirm.message, /existing tickets/i);
});

test('homeOptionPayload trims fields and builds create and update payloads', () => {
  assert.deepEqual(
    logic.homeOptionPayload('', '  TICKETBOX  ', '  /Users/me/ticketbox  ', '  line one\nline two  '),
    { name: 'TICKETBOX', absolutePath: '/Users/me/ticketbox', extraPrompt: 'line one\nline two' }
  );
  assert.deepEqual(logic.homeOptionPayload('id1', 'TICKETBOX', '', '   '), {
    id: 'id1',
    name: 'TICKETBOX',
    absolutePath: '',
    extraPrompt: ''
  });
  assert.deepEqual(logic.homeOptionPayload('', null, null, undefined), {
    name: '',
    absolutePath: '',
    extraPrompt: ''
  });
});

test('homeOptionFormUnchanged compares trimmed fields against the stored option', () => {
  const entry = { name: 'ticketbox', absolutePath: '/Users/me/ticketbox', extraPrompt: 'line one\nline two' };
  assert.equal(logic.homeOptionFormUnchanged(entry, ' ticketbox ', ' /Users/me/ticketbox ', ' line one\nline two '), true);
  assert.equal(logic.homeOptionFormUnchanged(entry, 'portal', '/Users/me/ticketbox', 'line one\nline two'), false);
  assert.equal(logic.homeOptionFormUnchanged(entry, 'ticketbox', '/other', 'line one\nline two'), false);
  assert.equal(logic.homeOptionFormUnchanged(entry, 'ticketbox', '/Users/me/ticketbox', ''), false);
  assert.equal(logic.homeOptionFormUnchanged(null, 'ticketbox', '', ''), false);
  assert.equal(logic.homeOptionFormUnchanged({ name: 'ticketbox' }, 'ticketbox', ' ', ''), true);
});

test('homeOptionAbsolutePath returns the stored path or a blank string', () => {
  assert.equal(logic.homeOptionAbsolutePath({ absolutePath: '/Users/me/ticketbox' }), '/Users/me/ticketbox');
  assert.equal(logic.homeOptionAbsolutePath({ absolutePath: '' }), '');
  assert.equal(logic.homeOptionAbsolutePath({}), '');
  assert.equal(logic.homeOptionAbsolutePath(null), '');
});

test('homeOptionExtraPrompt returns the stored prompt or a blank string', () => {
  assert.equal(logic.homeOptionExtraPrompt({ extraPrompt: 'line one\nline two' }), 'line one\nline two');
  assert.equal(logic.homeOptionExtraPrompt({ extraPrompt: '' }), '');
  assert.equal(logic.homeOptionExtraPrompt({}), '');
  assert.equal(logic.homeOptionExtraPrompt(null), '');
});

test('homeOptionCopyPrefill clears Name and copies Absolute Path and Extra Prompt', () => {
  assert.deepEqual(logic.homeOptionCopyPrefill({
    name: 'ticketbox',
    absolutePath: '/Users/me/ticketbox',
    extraPrompt: 'line one\nline two'
  }), {
    name: '',
    absolutePath: '/Users/me/ticketbox',
    extraPrompt: 'line one\nline two'
  });
  assert.deepEqual(logic.homeOptionCopyPrefill({ name: 'minimal' }), {
    name: '',
    absolutePath: '',
    extraPrompt: ''
  });
  assert.deepEqual(logic.homeOptionCopyPrefill({
    name: 'bad',
    absolutePath: 42,
    extraPrompt: ['line']
  }), {
    name: '',
    absolutePath: '',
    extraPrompt: ''
  });
  assert.deepEqual(logic.homeOptionCopyPrefill({
    name: 'nulls',
    absolutePath: null,
    extraPrompt: undefined
  }), {
    name: '',
    absolutePath: '',
    extraPrompt: ''
  });
  assert.deepEqual(logic.homeOptionCopyPrefill(null), {
    name: '',
    absolutePath: '',
    extraPrompt: ''
  });
});

test('homeAutocompleteUrl returns no request for empty trimmed input and one bounded page otherwise', () => {
  assert.equal(logic.homeAutocompleteUrl(''), '');
  assert.equal(logic.homeAutocompleteUrl('   '), '');
  assert.equal(logic.homeAutocompleteUrl(null), '');
  assert.equal(logic.homeAutocompleteUrl(undefined), '');
  assert.equal(logic.homeAutocompleteUrl('  TICKETBOX  '), '/home-option/list?page=1&size=10&q=TICKETBOX');
  assert.equal(logic.homeAutocompleteUrl('100%_\\'), '/home-option/list?page=1&size=10&q=100%25_%5C');
});

test('homeAutocompleteSuggestions extracts non-empty names in server order', () => {
  assert.deepEqual(logic.homeAutocompleteSuggestions({
    homeOptions: [
      { id: 'b', name: 'portal' },
      { id: 'a', name: 'ticketbox' }
    ]
  }), ['portal', 'ticketbox']);
  assert.deepEqual(logic.homeAutocompleteSuggestions({
    homeOptions: [
      { id: 'a', name: '' },
      { id: 'b', name: 'ticketbox' },
      null
    ]
  }), ['ticketbox']);
  assert.deepEqual(logic.homeAutocompleteSuggestions(null), []);
  assert.deepEqual(logic.homeAutocompleteSuggestions({}), []);
});

test('homeAutocompleteKeyAction maps keyboard navigation and selection', () => {
  assert.equal(logic.homeAutocompleteKeyAction('ArrowDown', -1, 2), 'next');
  assert.equal(logic.homeAutocompleteKeyAction('ArrowUp', 0, 2), 'prev');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', 0, 2), 'select');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', 1, 2), 'select');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', -1, 2), 'none');
  assert.equal(logic.homeAutocompleteKeyAction('Enter', 2, 2), 'none');
  assert.equal(logic.homeAutocompleteKeyAction('Escape', -1, 2), 'close');
  assert.equal(logic.homeAutocompleteKeyAction('ArrowDown', -1, 0), 'none');
  assert.equal(logic.homeAutocompleteKeyAction('a', 0, 2), 'none');
});

test('homeAutocompleteIndex moves through suggestions with wrap-around', () => {
  assert.equal(logic.homeAutocompleteIndex(-1, 1, 3), 0);
  assert.equal(logic.homeAutocompleteIndex(0, 1, 3), 1);
  assert.equal(logic.homeAutocompleteIndex(2, 1, 3), 0);
  assert.equal(logic.homeAutocompleteIndex(-1, -1, 3), 2);
  assert.equal(logic.homeAutocompleteIndex(0, -1, 3), 2);
  assert.equal(logic.homeAutocompleteIndex(1, 1, 0), -1);
});

test('homeAutocompleteSelected returns the suggestion name only for an active index', () => {
  assert.equal(logic.homeAutocompleteSelected(['portal', 'ticketbox'], 0), 'portal');
  assert.equal(logic.homeAutocompleteSelected(['portal', 'ticketbox'], 1), 'ticketbox');
  assert.equal(logic.homeAutocompleteSelected(['portal', 'ticketbox'], -1), '');
  assert.equal(logic.homeAutocompleteSelected(['portal', 'ticketbox'], 2), '');
  assert.equal(logic.homeAutocompleteSelected(null, 0), '');
});

test('autoRefreshEligible limits auto refresh to the Tickets tab on events and open/reconnect', () => {
  assert.equal(logic.TAB_TICKETS, 'tickets');
  assert.equal(logic.TAB_DELETED, 'deleted');
  assert.equal(logic.TAB_HOMES, 'homes');
  assert.equal(logic.TRIGGER_EVENT, 'event');
  assert.equal(logic.TRIGGER_OPEN, 'open');
  assert.equal(logic.autoRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_EVENT), true);
  assert.equal(logic.autoRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_OPEN), true);
  assert.equal(logic.autoRefreshEligible(logic.TAB_DELETED, logic.TRIGGER_EVENT), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_DELETED, logic.TRIGGER_OPEN), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_HOMES, logic.TRIGGER_EVENT), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_HOMES, logic.TRIGGER_OPEN), false);
  assert.equal(logic.autoRefreshEligible(logic.TAB_TICKETS, 'unknown'), false);
});

test('refreshErrorVisible keeps background failures silent and manual failures visible', () => {
  assert.equal(logic.refreshErrorVisible(false), true);
  assert.equal(logic.refreshErrorVisible(undefined), true);
  assert.equal(logic.refreshErrorVisible(true), false);
});

test('ticket table columns omit createdAt and keep select, title, status, home, updatedAt, actions in order', () => {
  assert.equal(logic.CELL_KIND_TEXT, 'text');
  assert.equal(logic.CELL_KIND_STATUS, 'status');
  assert.equal(logic.CELL_KIND_TIME, 'time');
  assert.equal(logic.CELL_KIND_ACTIONS, 'actions');
  assert.equal(logic.CELL_KIND_SELECT, 'select');
  assert.deepEqual(logic.TICKET_TABLE_COLUMNS, [
    { key: 'select', label: '', field: null, kind: logic.CELL_KIND_SELECT },
    { key: 'title', label: 'Title', field: 'title', kind: logic.CELL_KIND_TEXT },
    { key: 'status', label: 'Status', field: 'status', kind: logic.CELL_KIND_STATUS },
    { key: 'home', label: 'Home', field: 'home', kind: logic.CELL_KIND_TEXT },
    { key: 'updatedAt', label: 'Updated At', field: 'updatedAt', kind: logic.CELL_KIND_TIME },
    { key: 'actions', label: 'Actions', field: null, kind: logic.CELL_KIND_ACTIONS }
  ]);
});

test('ticket table rows map updatedAt to the Updated At cell and omit createdAt', () => {
  const ticket = {
    id: 't-1',
    title: 'Title',
    status: 'draft',
    home: 'ticketbox',
    createdAt: 1700000000000,
    updatedAt: 1700000060000
  };
  const expected = [
    { key: 'select', kind: logic.CELL_KIND_SELECT, value: null },
    { key: 'title', kind: logic.CELL_KIND_TEXT, value: 'Title', tooltip: 'Title \u00b7 t-1', unreadBadge: { visible: false, count: 0 }, agentStatus: null },
    { key: 'status', kind: logic.CELL_KIND_STATUS, value: 'draft' },
    { key: 'home', kind: logic.CELL_KIND_TEXT, value: 'ticketbox' },
    { key: 'updatedAt', kind: logic.CELL_KIND_TIME, value: 1700000060000 },
    { key: 'actions', kind: logic.CELL_KIND_ACTIONS, value: null }
  ];
  assert.deepEqual(logic.ticketTableRow(ticket), expected);
  assert.deepEqual(logic.ticketTableRow(Object.assign({}, ticket, { restorable: true })), expected);
});

test('ticket table title tooltip appends the last 8 record id chars and leaves other cells unchanged', () => {
  const row = logic.ticketTableRow({
    id: '201M9SR9ZX1ACCWSRVHM6MMWX122',
    title: 'Fix login bug',
    status: 'draft',
    home: 'ticketbox',
    updatedAt: 1700000060000
  });
  assert.deepEqual(row[0], { key: 'select', kind: logic.CELL_KIND_SELECT, value: null });
  assert.deepEqual(row[1], {
    key: 'title',
    kind: logic.CELL_KIND_TEXT,
    value: 'Fix login bug',
    tooltip: 'Fix login bug \u00b7 6MMWX122',
    unreadBadge: { visible: false, count: 0 },
    agentStatus: null
  });
  assert.deepEqual(row[2], { key: 'status', kind: logic.CELL_KIND_STATUS, value: 'draft' });
  assert.deepEqual(row[3], { key: 'home', kind: logic.CELL_KIND_TEXT, value: 'ticketbox' });
  assert.deepEqual(row[4], { key: 'updatedAt', kind: logic.CELL_KIND_TIME, value: 1700000060000 });
  assert.deepEqual(row[5], { key: 'actions', kind: logic.CELL_KIND_ACTIONS, value: null });
});

test('ticket table title tooltip uses the short id alone when the title is empty and whole ids of 8 chars or fewer', () => {
  const emptyTitle = logic.ticketTableRow({
    id: '201M9SR9ZX1ACCWSRVHM6MMWX122',
    title: '',
    status: 'draft',
    home: 'ticketbox',
    updatedAt: 1700000060000
  });
  assert.equal(emptyTitle[0].kind, logic.CELL_KIND_SELECT);
  assert.equal(emptyTitle[1].tooltip, '6MMWX122');
  const shortId = logic.ticketTableRow({
    id: '201MA0TN',
    title: 'Fix login bug',
    status: 'draft',
    home: 'ticketbox',
    updatedAt: 1700000060000
  });
  assert.equal(shortId[1].tooltip, 'Fix login bug \u00b7 201MA0TN');
});

test('narrow ticket rows omit Created At and keep Updated At', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const start = index.indexOf('function narrowRow(ticket, tickets, deleted) {');
  const end = index.indexOf('function narrowHomeChip(ticket)', start);
  assert.ok(start !== -1 && end !== -1, 'missing narrowRow function');
  const body = index.slice(start, end);
  assert.equal(body.includes("narrowTime('Created'"), false, 'narrow row must not render Created At');
  assert.match(body, /narrowTime\('Updated', ticket\.updatedAt\)/);
});

test('ticketListUrl sends home only when selected for live and deleted lists', () => {
  assert.equal(
    logic.ticketListUrl('tickets', 2, 20, '  ticketbox  ', ['ready', 'draft'], ''),
    '/ticket/list?page=2&size=20&q=ticketbox&status=ready&status=draft'
  );
  assert.equal(
    logic.ticketListUrl('tickets', 3, 20, 'bug', ['ready'], 'ticketbox'),
    '/ticket/list?page=3&size=20&q=bug&home=ticketbox&status=ready'
  );
  assert.equal(
    logic.ticketListUrl('deleted', 1, 20, '', [], ''),
    '/ticket/deleted?page=1&size=20'
  );
  assert.equal(
    logic.ticketListUrl('deleted', 2, 20, '', [], 'portal'),
    '/ticket/deleted?page=2&size=20&home=portal'
  );
});

test('ticket filters count a home selection as active and reset clears every filter', () => {
  assert.equal(logic.ticketFiltersActive('', [], ''), false);
  assert.equal(logic.ticketFiltersActive('   ', [], ''), false);
  assert.equal(logic.ticketFiltersActive('ticketbox', [], ''), true);
  assert.equal(logic.ticketFiltersActive('', ['ready'], ''), true);
  assert.equal(logic.ticketFiltersActive('', [], 'ticketbox'), true);
  const reset = logic.resetTicketFilters();
  assert.deepEqual(reset, { keyword: '', statuses: [], home: '' });
  assert.equal(logic.ticketFiltersActive(reset.keyword, reset.statuses, reset.home), false);
});

test('ticketSearchPlaceholder switches to title and description when a home is selected', () => {
  assert.equal(logic.ticketSearchPlaceholder(''), 'Search title, home, description');
  assert.equal(logic.ticketSearchPlaceholder(null), 'Search title, home, description');
  assert.equal(logic.ticketSearchPlaceholder('   '), 'Search title, home, description');
  assert.equal(logic.ticketSearchPlaceholder('ticketbox'), 'Search title, description');
});

test('homeFilterOptions puts All homes first and keeps active Home Option names in response order', () => {
  assert.deepEqual(logic.homeFilterOptions({
    homeOptions: [
      { id: 'b', name: 'portal' },
      { id: 'a', name: 'ticketbox' }
    ]
  }), [
    { value: '', label: 'All homes' },
    { value: 'portal', label: 'portal' },
    { value: 'ticketbox', label: 'ticketbox' }
  ]);
  assert.deepEqual(logic.homeFilterOptions({
    homeOptions: [
      { id: 'a', name: '' },
      null,
      { id: 'b', name: 'ticketbox' }
    ]
  }), [
    { value: '', label: 'All homes' },
    { value: 'ticketbox', label: 'ticketbox' }
  ]);
  assert.deepEqual(logic.homeFilterOptions(null), [
    { value: '', label: 'All homes' }
  ]);
});

test('reconcileHomeFilter clears a selection that disappeared from the options', () => {
  const options = [
    { value: '', label: 'All homes' },
    { value: 'portal', label: 'portal' },
    { value: 'ticketbox', label: 'ticketbox' }
  ];
  assert.equal(logic.reconcileHomeFilter('ticketbox', options), 'ticketbox');
  assert.equal(logic.reconcileHomeFilter('old', options), '');
  assert.equal(logic.reconcileHomeFilter('', options), '');
  assert.equal(logic.reconcileHomeFilter('ticketbox', [{ value: '', label: 'All homes' }]), '');
  assert.equal(logic.reconcileHomeFilter(null, options), '');
  assert.equal(logic.reconcileHomeFilter('ticketbox', null), '');
});

test('backdropCloseEligible accepts only a press and release that both target the dialog element', () => {
  const dialog = { tagName: 'DIALOG' };
  const card = { tagName: 'FORM' };
  const child = { tagName: 'INPUT' };
  assert.equal(logic.backdropCloseEligible(dialog, dialog, dialog), true);
  assert.equal(logic.backdropCloseEligible(child, dialog, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, child, dialog), false);
  assert.equal(logic.backdropCloseEligible(card, dialog, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, card, dialog), false);
  assert.equal(logic.backdropCloseEligible(null, dialog, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, null, dialog), false);
  assert.equal(logic.backdropCloseEligible(null, null, dialog), false);
  assert.equal(logic.backdropCloseEligible(dialog, dialog, null), false);
});

test('escapeKeyAction ignores non-Escape, consumes handled or unclosable Escape, and closes only a closable dialog', () => {
  assert.equal(logic.escapeKeyAction(false, false, true, false), 'ignore');
  assert.equal(logic.escapeKeyAction(true, true, true, false), 'consume');
  assert.equal(logic.escapeKeyAction(true, false, false, false), 'consume');
  assert.equal(logic.escapeKeyAction(true, false, true, true), 'consume');
  assert.equal(logic.escapeKeyAction(true, false, true, false), 'close');
});

function fakeDialog(id) {
  return {
    id,
    open: false,
    showCalls: 0,
    closeCalls: 0,
    showModal() {
      this.open = true;
      this.showCalls++;
    },
    close() {
      this.open = false;
      this.closeCalls++;
    }
  };
}

function makeDialogStackHarness(initialScrollY) {
  let currentScrollY = initialScrollY;
  let locked = false;
  let lockCalls = 0;
  let unlockCalls = 0;
  const scrollCalls = [];
  const stack = logic.createDialogStack({
    lock() {
      locked = true;
      lockCalls++;
    },
    unlock() {
      locked = false;
      unlockCalls++;
    },
    getScrollY() {
      return currentScrollY;
    },
    scrollTo(y) {
      scrollCalls.push(y);
      currentScrollY = y;
    }
  });
  return {
    stack,
    get locked() { return locked; },
    get scrollY() { return currentScrollY; },
    get lockCalls() { return lockCalls; },
    get unlockCalls() { return unlockCalls; },
    scrollCalls,
    setScrollY(y) { currentScrollY = y; }
  };
}

test('dialog stack captures scroll and locks on open, stays locked through nested opens and inner close, then unlocks and restores on last close', () => {
  const harness = makeDialogStackHarness(120);
  const create = fakeDialog('create-dialog');
  const picker = fakeDialog('new-picker-dialog');

  harness.stack.show(create);
  assert.equal(create.open, true);
  assert.equal(create.showCalls, 1);
  assert.equal(harness.locked, true);
  assert.equal(harness.lockCalls, 1);
  assert.equal(harness.stack.topmost(), create);

  harness.setScrollY(40);
  harness.stack.show(picker);
  assert.equal(picker.open, true);
  assert.equal(harness.locked, true);
  assert.equal(harness.unlockCalls, 0);
  assert.deepEqual(harness.scrollCalls, []);
  assert.equal(harness.stack.topmost(), picker);

  harness.stack.close(picker);
  assert.equal(picker.open, false);
  assert.equal(harness.locked, true);
  assert.equal(harness.unlockCalls, 0);
  assert.deepEqual(harness.scrollCalls, []);
  assert.equal(harness.stack.topmost(), create);

  harness.stack.close(create);
  assert.equal(create.open, false);
  assert.equal(harness.locked, false);
  assert.equal(harness.unlockCalls, 1);
  assert.deepEqual(harness.scrollCalls, [120]);
  assert.equal(harness.stack.topmost(), null);

  harness.setScrollY(260);
  const view = fakeDialog('view-dialog');
  harness.stack.show(view);
  assert.equal(harness.locked, true);
  assert.deepEqual(harness.scrollCalls, [120]);
  harness.stack.close(view);
  assert.equal(harness.locked, false);
  assert.deepEqual(harness.scrollCalls, [120, 260]);
});

test('dialog stack ignores show and close calls that would duplicate state changes', () => {
  const harness = makeDialogStackHarness(50);
  const dialog = fakeDialog('confirm-dialog');
  harness.stack.show(dialog);
  harness.stack.show(dialog);
  assert.equal(dialog.showCalls, 1);
  harness.stack.close(dialog);
  harness.stack.close(dialog);
  assert.equal(dialog.closeCalls, 1);
  assert.equal(harness.locked, false);
  assert.deepEqual(harness.scrollCalls, [50]);
});

test('Escape closes the topmost dialog only when closable and leaves it open when blocked or already handled', () => {
  const harness = makeDialogStackHarness(80);
  const create = fakeDialog('create-dialog');
  const picker = fakeDialog('new-picker-dialog');
  harness.stack.show(create);
  harness.stack.show(picker);

  function pressEscape(handled, blocksCancel) {
    const topmost = harness.stack.topmost();
    const action = logic.escapeKeyAction(true, handled, !!topmost, topmost ? blocksCancel : false);
    if (action === 'close') {
      harness.stack.close(topmost);
    }
    return action;
  }

  assert.equal(pressEscape(false, false), 'close');
  assert.equal(picker.open, false);
  assert.equal(create.open, true);
  assert.equal(harness.stack.topmost(), create);
  assert.equal(harness.locked, true);

  assert.equal(pressEscape(false, true), 'consume');
  assert.equal(create.open, true);
  assert.equal(pressEscape(true, false), 'consume');
  assert.equal(create.open, true);

  harness.stack.close(create);
  assert.equal(pressEscape(false, false), 'consume');
  assert.equal(harness.locked, false);
});

test('dialogBlocksCancel blocks only pending Home Option, Create, Edit and View dialogs', () => {
  const pending = {
    homeOptionPending: true,
    createSubmitPending: true,
    ticketSavePending: true,
    viewActionPending: true
  };
  assert.equal(logic.dialogBlocksCancel('home-option-dialog', pending), true);
  assert.equal(logic.dialogBlocksCancel('create-dialog', pending), true);
  assert.equal(logic.dialogBlocksCancel('edit-dialog', pending), true);
  assert.equal(logic.dialogBlocksCancel('view-dialog', pending), true);
  assert.equal(logic.dialogBlocksCancel('confirm-dialog', pending), false);
  assert.equal(logic.dialogBlocksCancel('new-picker-dialog', pending), false);
  assert.equal(logic.dialogBlocksCancel('image-preview-dialog', pending), false);
  assert.equal(logic.dialogBlocksCancel('unknown-dialog', pending), false);
  assert.equal(logic.dialogBlocksCancel(null, pending), false);
});

test('dialogBlocksCancel applies only the pending flags that belong to each dialog', () => {
  const flags = (overrides) => Object.assign({
    homeOptionPending: false,
    createSubmitPending: false,
    ticketSavePending: false,
    viewActionPending: false
  }, overrides);
  assert.equal(logic.dialogBlocksCancel('home-option-dialog', flags({ homeOptionPending: true })), true);
  assert.equal(logic.dialogBlocksCancel('home-option-dialog', flags({ createSubmitPending: true })), false);
  assert.equal(logic.dialogBlocksCancel('create-dialog', flags({ createSubmitPending: true })), true);
  assert.equal(logic.dialogBlocksCancel('create-dialog', flags({ homeOptionPending: true })), false);
  assert.equal(logic.dialogBlocksCancel('edit-dialog', flags({ ticketSavePending: true })), true);
  assert.equal(logic.dialogBlocksCancel('edit-dialog', flags({ viewActionPending: true })), true);
  assert.equal(logic.dialogBlocksCancel('edit-dialog', flags({ createSubmitPending: true })), false);
  assert.equal(logic.dialogBlocksCancel('view-dialog', flags({ viewActionPending: true })), true);
  assert.equal(logic.dialogBlocksCancel('view-dialog', flags({ ticketSavePending: true })), false);
  assert.equal(logic.dialogBlocksCancel('home-option-dialog', null), false);
  assert.equal(logic.dialogBlocksCancel('create-dialog', undefined), false);
  assert.equal(logic.dialogBlocksCancel('edit-dialog', null), false);
  assert.equal(logic.dialogBlocksCancel('view-dialog', null), false);
});

function makeEditOpenHarness(indexSource) {
  const source = extractEmbeddedFunction(indexSource, 'function openEdit(ticket) {');
  const documentRef = { activeElement: null };
  const statusSelect = {
    id: 't-status-select',
    focus() {
      documentRef.activeElement = statusSelect;
    }
  };
  const dialog = {
    id: 'edit-dialog',
    open: false,
    focus() {
      documentRef.activeElement = dialog;
    }
  };
  const sandbox = {
    byId(id) {
      return id === 'edit-dialog' ? dialog : statusSelect;
    },
    document: {
      get activeElement() {
        return documentRef.activeElement;
      }
    },
    showError() {},
    setTicketDiff() {},
    setTicketReview() {},
    renderEditTicket() {},
    showDialog(target) {
      target.open = true;
      statusSelect.focus();
    },
    autoGrowDescription() {},
    mergeTicketEditForOpen() {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#edit-open' });
  return { sandbox, dialog, statusSelect, documentRef };
}

test('Edit Ticket opens with focus on the dialog and no field focused', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeEditOpenHarness(index);
  harness.sandbox.openEdit({ id: 'ticket-1', title: 'Title', home: 'ticketbox', description: '', status: 'ready', images: [] });
  assert.equal(harness.dialog.open, true);
  assert.equal(harness.documentRef.activeElement, harness.dialog);
  const markup = index.match(/<dialog id="edit-dialog"[^>]*>/);
  assert.ok(markup, 'missing edit dialog');
  assert.match(markup[0], /\btabindex="-1"/);
});

test('ticketImages normalizes metadata, preserves order and skips invalid entries', () => {
  const raw = [
    { id: 'img-1', filename: 'one.png', contentType: 'image/png', size: 12, url: '/ticket/image?id=img-1' },
    null,
    { id: '' },
    { id: 'img-2', filename: 'two.jpg' },
    { id: 'img-3', filename: 'three.gif', contentType: 'image/gif', size: 9, url: '/custom' }
  ];
  assert.deepEqual(logic.ticketImages(raw), [
    { id: 'img-1', filename: 'one.png', contentType: 'image/png', size: 12, url: '/ticket/image?id=img-1' },
    { id: 'img-2', filename: 'two.jpg', contentType: '', size: 0, url: '/ticket/image?id=img-2' },
    { id: 'img-3', filename: 'three.gif', contentType: 'image/gif', size: 9, url: '/custom' }
  ]);
  assert.deepEqual(logic.ticketImages(null), []);
  assert.deepEqual(logic.ticketImages(undefined), []);
  assert.deepEqual(logic.ticketImages({}), []);
});

test('addStagedImage appends in addition order without mutating the input', () => {
  const first = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const second = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const input = [first];
  const added = logic.addStagedImage(input, second);
  assert.deepEqual(added, [first, second]);
  assert.deepEqual(input, [first]);
  assert.deepEqual(logic.addStagedImage(null, second), [second]);
  assert.deepEqual(logic.addStagedImage(input, { id: '' }), [first]);
});

test('removeStagedImage removes one id and preserves remaining order', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const c = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  assert.deepEqual(logic.removeStagedImage([a, b, c], 'b'), [a, c]);
  assert.deepEqual(logic.removeStagedImage([a, b, c], 'missing'), [a, b, c]);
  assert.deepEqual(logic.removeStagedImage(null, 'a'), []);
});

test('stagedImageIds returns normalized ids in staged order', () => {
  const images = [
    { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' },
    null,
    { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' }
  ];
  assert.deepEqual(logic.stagedImageIds(images), ['b', 'a']);
  assert.deepEqual(logic.stagedImageIds(null), []);
});

test('imageUploadInFlight blocks create save while uploads are pending', () => {
  assert.equal(logic.imageUploadInFlight(0), false);
  assert.equal(logic.imageUploadInFlight(2), true);
  assert.equal(logic.imageUploadInFlight(null), false);
  assert.equal(logic.imageUploadInFlight(undefined), false);
  assert.equal(logic.saveEligible(0, false), true);
  assert.equal(logic.saveEligible(2, false), false);
  assert.equal(logic.saveEligible(null, false), true);
});

test('imageEditingEligible blocks description edits and image actions while uploads are pending or the ticket is read-only', () => {
  assert.equal(logic.imageEditingEligible(true, 0), true);
  assert.equal(logic.imageEditingEligible(true, 2), false);
  assert.equal(logic.imageEditingEligible(false, 0), false);
  assert.equal(logic.imageEditingEligible(false, 2), false);
  assert.equal(logic.imageEditingEligible(true, null), true);
  assert.equal(logic.imageEditingEligible(true, undefined), true);
  assert.equal(logic.imageEditingEligible(undefined, 0), false);
});

test('ticketImagesEqual compares ordered image ids and ignores other metadata', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const aOther = { id: 'a', filename: 'renamed.png', contentType: 'image/jpeg', size: 9, url: '/other' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.equal(logic.ticketImagesEqual([a, b], [aOther, b]), true);
  assert.equal(logic.ticketImagesEqual([a, b], [b, a]), false);
  assert.equal(logic.ticketImagesEqual([a], [a, b]), false);
  assert.equal(logic.ticketImagesEqual([], []), true);
  assert.equal(logic.ticketImagesEqual(null, []), true);
  assert.equal(logic.ticketImagesEqual([a], null), false);
});

test('imageChanges reports removed and added images in their own order', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const c = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  const d = { id: 'd', filename: 'd.png', contentType: 'image/png', size: 4, url: '/ticket/image?id=d' };
  assert.deepEqual(logic.imageChanges([a, b], [b, c, d]), {
    added: [c, d],
    removed: [a]
  });
  assert.deepEqual(logic.imageChanges([a, b], [a, b]), { added: [], removed: [] });
  assert.deepEqual(logic.imageChanges(null, [a]), { added: [a], removed: [] });
  assert.deepEqual(logic.imageChanges([a], null), { added: [], removed: [a] });
});

test('saveEligible blocks save while image uploads are pending or a save is in flight', () => {
  assert.equal(logic.saveEligible(0, false), true);
  assert.equal(logic.saveEligible(null, false), true);
  assert.equal(logic.saveEligible(undefined, false), true);
  assert.equal(logic.saveEligible(1, false), false);
  assert.equal(logic.saveEligible(3, false), false);
  assert.equal(logic.saveEligible(0, true), false);
});

test('edit image list merges existing and uploaded images in addition order and removes either', () => {
  const existingA = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const existingB = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const uploadedC = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  const uploadedD = { id: 'd', filename: 'd.png', contentType: 'image/png', size: 4, url: '/ticket/image?id=d' };

  const initial = logic.ticketImages([existingA, existingB]);
  const merged = logic.addStagedImage(logic.addStagedImage(initial, uploadedC), uploadedD);
  assert.deepEqual(logic.stagedImageIds(merged), ['a', 'b', 'c', 'd']);

  const afterRemoveExisting = logic.removeStagedImage(merged, 'a');
  assert.deepEqual(logic.stagedImageIds(afterRemoveExisting), ['b', 'c', 'd']);

  const afterRemoveStaged = logic.removeStagedImage(afterRemoveExisting, 'd');
  assert.deepEqual(logic.stagedImageIds(afterRemoveStaged), ['b', 'c']);
});

test('unsavedEditImages restores ordered metadata from stored images and imageIds', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.deepEqual(logic.unsavedEditImages([a, b], ['b', 'a']), [b, a]);
  assert.deepEqual(logic.unsavedEditImages([a, b], null), [a, b]);
  assert.deepEqual(logic.unsavedEditImages(null, ['a']), [
    { id: 'a', filename: '', contentType: '', size: 0, url: '/ticket/image?id=a' }
  ]);
});

test('unsavedEditImages keeps imageIds order, skips invalid ids and fills missing metadata with a fallback url', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.deepEqual(logic.unsavedEditImages([a], ['b', 'missing', 'a', 'b', '', null]), [
    { id: 'b', filename: '', contentType: '', size: 0, url: '/ticket/image?id=b' },
    { id: 'missing', filename: '', contentType: '', size: 0, url: '/ticket/image?id=missing' },
    a
  ]);
  assert.deepEqual(logic.unsavedEditImages([a, b], []), [a, b]);
});

test('unsavedEditImageData stores ordered imageIds alongside metadata for local unsaved edit restore', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.deepEqual(logic.unsavedEditImageData([b, null, a]), {
    imageIds: ['b', 'a'],
    images: [b, a]
  });
  assert.deepEqual(logic.unsavedEditImageData(null), { imageIds: [], images: [] });
});

test('staged unsaved edit images restore, remove and keep remaining metadata', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const c = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  const restored = logic.unsavedEditImages([a, b, c], ['c', 'a', 'b']);
  assert.deepEqual(logic.stagedImageIds(restored), ['c', 'a', 'b']);
  const afterRemove = logic.removeStagedImage(restored, 'a');
  assert.deepEqual(logic.unsavedEditImageData(afterRemove), {
    imageIds: ['c', 'b'],
    images: [c, b]
  });
});

test('saveEligible blocks while either uploads or a save request are pending', () => {
  assert.equal(logic.saveEligible(0, false), true);
  assert.equal(logic.saveEligible(null, false), true);
  assert.equal(logic.saveEligible(undefined, false), true);
  assert.equal(logic.saveEligible(1, false), false);
  assert.equal(logic.saveEligible(0, true), false);
  assert.equal(logic.saveEligible(2, true), false);
});

test('newTicketUnsavedEditEligible persists title-only, image-only, or title-plus-image unsaved edits', () => {
  const image = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  assert.equal(logic.newTicketUnsavedEditEligible('Title', []), true);
  assert.equal(logic.newTicketUnsavedEditEligible('', []), false);
  assert.equal(logic.newTicketUnsavedEditEligible('   ', []), false);
  assert.equal(logic.newTicketUnsavedEditEligible('', [image]), true);
  assert.equal(logic.newTicketUnsavedEditEligible('Title', [image]), true);
});

test('clipboardFiles forwards any file item and ignores text items', () => {
  const textFile = { name: 'note.txt', type: 'text/plain' };
  const pngFile = { name: 'shot.png', type: 'image/png' };
  assert.deepEqual(logic.clipboardFiles({
    items: [
      { kind: 'string', getAsFile: () => null },
      { kind: 'file', getAsFile: () => textFile },
      { kind: 'file', getAsFile: () => pngFile }
    ],
    files: [textFile, pngFile]
  }), [textFile, pngFile]);
  assert.deepEqual(logic.clipboardFiles({ items: [{ kind: 'string' }], files: [textFile] }), [textFile]);
  assert.deepEqual(logic.clipboardFiles({ items: [{ kind: 'string' }], files: [] }), []);
  assert.deepEqual(logic.clipboardFiles(null), []);
});

test('imageUrl centralizes the Ticket Image download URL fallback', () => {
  assert.equal(logic.imageUrl('img-1'), '/ticket/image?id=img-1');
});

test('terminalEditError includes TICKET_IMAGE_NOT_FOUND and the other terminal edit error codes', () => {
  for (const code of ['VALIDATION_FAILED', 'TICKET_NOT_FOUND', 'TICKET_READ_ONLY', 'TICKET_IMAGE_NOT_FOUND']) {
    assert.equal(logic.terminalEditError(code), true, code);
  }
  for (const code of ['', 'SOMETHING_ELSE', null, undefined]) {
    assert.equal(logic.terminalEditError(code), false, String(code));
  }
});

test('editResponseApplies matches only the sent editedAt so newer local edits are kept', () => {
  assert.equal(logic.editResponseApplies(100, 100), true);
  assert.equal(logic.editResponseApplies(100, 101), false);
  assert.equal(logic.editResponseApplies(100, null), false);
  assert.equal(logic.editResponseApplies(100, undefined), false);
});

test('editRequestResolvesPending clears pending deletions for ok and terminal responses', () => {
  assert.equal(logic.editRequestResolvesPending({ ok: true, terminal: false }), true);
  assert.equal(logic.editRequestResolvesPending({ ok: false, terminal: true }), true);
  assert.equal(logic.editRequestResolvesPending({ ok: false, terminal: false }), false);
  assert.equal(logic.editRequestResolvesPending(null), false);
});

test('insertImagePlaceholders inserts at the caret or replaces the selection without extra spaces', () => {
  const caret = logic.insertImagePlaceholders('ab', { start: 1, end: 1 }, [1]);
  assert.equal(caret.description, 'a[image1]b');
  const selection = logic.insertImagePlaceholders('abcd', { start: 1, end: 3 }, [1]);
  assert.equal(selection.description, 'a[image1]d');
});

test('insertImagePlaceholders appends at the end when there is no caret state', () => {
  assert.equal(logic.insertImagePlaceholders('hello', null, [1]).description, 'hello[image1]');
  assert.equal(logic.insertImagePlaceholders('', undefined, [2]).description, '[image2]');
});

test('imageSelectionInsertion captures the caret or selection for a queued image batch', () => {
  assert.deepEqual(logic.imageSelectionInsertion(2, 4), { start: 2, end: 4, inserted: 0 });
  assert.deepEqual(logic.imageSelectionInsertion(3, 3), { start: 3, end: 3, inserted: 0 });
  assert.equal(logic.imageSelectionInsertion(null, 1), null);
  assert.equal(logic.imageSelectionInsertion(1, undefined), null);
});

test('insertImagePlaceholders inserts multiple placeholders space-separated in image order', () => {
  const together = logic.insertImagePlaceholders('', { start: 0, end: 0 }, [1, 2]);
  assert.equal(together.description, '[image1] [image2]');
  const first = logic.insertImagePlaceholders('ab', { start: 1, end: 1 }, [3]);
  const second = logic.insertImagePlaceholders(first.description, first, [4]);
  assert.equal(second.description, 'a[image3] [image4]b');
});

test('imagePlaceholderLabels numbers thumbnails from the current image order', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  assert.deepEqual(logic.imagePlaceholderLabels([b, null, a]), ['[image1]', '[image2]']);
  assert.deepEqual(logic.imagePlaceholderLabels(null), []);
});

test('imagePlaceholder formats only positive integer image numbers', () => {
  assert.equal(logic.imagePlaceholder(1), '[image1]');
  assert.equal(logic.imagePlaceholder(12), '[image12]');
  for (const value of [0, -1, 1.5, NaN, Infinity, '1', null, undefined]) {
    assert.equal(logic.imagePlaceholder(value), '', String(value));
  }
});

test('removeImagePlaceholder removes every occurrence of the removed image placeholder and leaves other text and spacing unchanged', () => {
  assert.equal(logic.removeImagePlaceholder('a [image1] b [image1] c', 1), 'a  b  c');
  assert.equal(
    logic.removeImagePlaceholder('x [IMAGE1] [image01] [image0] [image1x] [image 1] [image1] y', 1),
    'x [IMAGE1] [image01] [image0] [image1x] [image 1]  y'
  );
  assert.equal(logic.removeImagePlaceholder('[image1]', 0), '[image1]');
});

test('removeImagePlaceholder renumbers every later placeholder exactly once across repeated occurrences', () => {
  assert.equal(
    logic.removeImagePlaceholder('[image1] x [image2] [image2] [image3] [image1]', 1),
    ' x [image1] [image1] [image2] '
  );
  assert.equal(
    logic.removeImagePlaceholder('[image1] [image2] [image3] [image4]', 2),
    '[image1]  [image2] [image3]'
  );
  assert.equal(logic.removeImagePlaceholder('[image1] [image3]', 2), '[image1] [image2]');
});

test('removing a staged image renumbers remaining labels and restored draft keeps matching image order and labels', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const c = { id: 'c', filename: 'c.png', contentType: 'image/png', size: 3, url: '/ticket/image?id=c' };
  const removed = logic.removeStagedImageWithPlaceholder('x [image1] [image2] [image3] end', [a, b, c], 'b');
  assert.equal(removed.description, 'x [image1]  [image2] end');
  assert.deepEqual(logic.stagedImageIds(removed.images), ['a', 'c']);
  assert.deepEqual(logic.imagePlaceholderLabels(removed.images), ['[image1]', '[image2]']);
  const imageData = logic.unsavedEditImageData(removed.images);
  const restored = logic.unsavedEditImages(imageData.images, imageData.imageIds);
  assert.deepEqual(logic.stagedImageIds(restored), ['a', 'c']);
  const restoredLabels = logic.imagePlaceholderLabels(restored);
  assert.deepEqual(restoredLabels, ['[image1]', '[image2]']);
  restoredLabels.forEach((label) => {
    assert.ok(removed.description.includes(label), label);
  });
  const missing = logic.removeStagedImageWithPlaceholder('x [image1] [image2]', [a, b], 'missing');
  assert.equal(missing.description, 'x [image1] [image2]');
  assert.deepEqual(logic.stagedImageIds(missing.images), ['a', 'b']);
});

test('Agent Chat image lists insert, label and remove Image Placeholders in staged order', () => {
  const a = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const b = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const images = logic.addStagedImage(logic.addStagedImage([], a), b);
  assert.deepEqual(logic.imagePlaceholderLabels(images), ['[image1]', '[image2]']);
  const inserted = logic.insertImagePlaceholders('hi', logic.imageSelectionInsertion(1, 1), [images.length]);
  assert.equal(inserted.description, 'h[image2]i');
  assert.deepEqual(inserted, { description: 'h[image2]i', start: 9, end: 9, inserted: 1 });
  const removed = logic.removeStagedImageWithPlaceholder('hi [image1] [image2]', images, 'a');
  assert.equal(removed.description, 'hi  [image1]');
  assert.deepEqual(logic.stagedImageIds(removed.images), ['b']);
  assert.deepEqual(logic.imagePlaceholderLabels(removed.images), ['[image1]']);
});

function makeImageFlowHarness(overrides) {
  const calls = [];
  const state = { generation: 0, pending: 0, queue: [], running: false };
  let images = [];
  const config = Object.assign({
    state,
    syncSaveState: () => calls.push(['syncSaveState']),
    getImages: () => images,
    setImages: (value) => {
      images = value;
      calls.push(['setImages', value]);
    },
    render: () => calls.push(['render']),
    editable: () => true,
    onChanged: () => calls.push(['onChanged'])
  }, overrides || {});
  const hooks = {
    captureInsertion: () => {
      calls.push(['captureInsertion']);
      return { start: 1, end: 2, inserted: 0 };
    },
    resetFileInput: () => calls.push(['resetFileInput']),
    insertPlaceholder: (number, task) => calls.push(['insertPlaceholder', number, task]),
    clearError: () => calls.push(['clearError']),
    showError: (message) => calls.push(['showError', message]),
    restoreFocus: (task) => calls.push(['restoreFocus', task])
  };
  return {
    flow: logic.imageFlow(config, hooks),
    state,
    calls,
    getImages: () => images
  };
}

test('imageFlow exposes render and refreshes the configured image UI', () => {
  const harness = makeImageFlowHarness();
  assert.equal(typeof harness.flow.render, 'function');
  harness.flow.render();
  assert.deepEqual(harness.calls, [['render']]);
});

test('imageFlow exposes state and syncSaveState', () => {
  const harness = makeImageFlowHarness();
  assert.equal(harness.flow.state, harness.state);
  harness.flow.syncSaveState();
  assert.deepEqual(harness.calls, [['syncSaveState']]);
});

test('imageFlow canEnqueue requires an editable target and no pending uploads', () => {
  const harness = makeImageFlowHarness();
  assert.equal(harness.flow.canEnqueue(), true);
  harness.state.pending = 1;
  assert.equal(harness.flow.canEnqueue(), false);
  harness.state.pending = 0;
  const readonly = makeImageFlowHarness({ editable: () => false });
  assert.equal(readonly.flow.canEnqueue(), false);
});

test('imageFlow canAccept defaults to true and delegates to a configured image limit check', () => {
  const harness = makeImageFlowHarness();
  assert.equal(harness.flow.canAccept(5), true);
  const limited = makeImageFlowHarness({ canAccept: (count) => count <= 2 });
  assert.equal(limited.flow.canAccept(2), true);
  assert.equal(limited.flow.canAccept(3), false);
});

test('imageFlow captureInsertion delegates to the textarea selection hook', () => {
  const harness = makeImageFlowHarness();
  assert.deepEqual(harness.flow.captureInsertion(), { start: 1, end: 2, inserted: 0 });
  assert.deepEqual(harness.calls, [['captureInsertion']]);
});

test('imageFlow restoreFocus delegates to the focus restoration hook', () => {
  const harness = makeImageFlowHarness();
  const task = { file: {}, batch: { insertion: { start: 2, end: 2, inserted: 1 }, focus: {} } };
  harness.flow.restoreFocus(task);
  assert.deepEqual(harness.calls, [['restoreFocus', task]]);
});

test('imageFlow reset cancels generation, clears pending queue, resets the file input, normalizes images and rerenders', () => {
  const harness = makeImageFlowHarness();
  harness.state.generation = 2;
  harness.state.pending = 3;
  harness.state.queue = [{ file: {}, batch: {} }];
  harness.state.running = true;
  const image = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 4, url: '/ticket/image?id=a' };
  harness.flow.reset([image, null, { id: '' }]);
  assert.equal(harness.state.generation, 3);
  assert.equal(harness.state.pending, 0);
  assert.deepEqual(harness.state.queue, []);
  assert.equal(harness.state.running, false);
  assert.deepEqual(harness.getImages(), [image]);
  assert.deepEqual(harness.calls, [
    ['resetFileInput'],
    ['setImages', [image]],
    ['render'],
    ['syncSaveState']
  ]);
});

test('imageFlow onUploaded appends the staged image, inserts its placeholder, rerenders, clears the error and notifies change', () => {
  const harness = makeImageFlowHarness();
  const existing = { id: 'a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=a' };
  const added = { id: 'b', filename: 'b.png', contentType: 'image/png', size: 2, url: '/ticket/image?id=b' };
  const task = { file: {}, batch: { insertion: { start: 0, end: 0, inserted: 0 } } };
  harness.flow.reset([existing]);
  harness.calls.length = 0;
  harness.flow.onUploaded(added, task);
  assert.deepEqual(harness.getImages(), [existing, added]);
  assert.deepEqual(harness.calls, [
    ['setImages', [existing, added]],
    ['insertPlaceholder', 2, task],
    ['render'],
    ['clearError'],
    ['onChanged']
  ]);
});

test('imageFlow onError shows the upload error message with a fallback', () => {
  const harness = makeImageFlowHarness();
  harness.flow.onError(new Error('Upload failed: too large'));
  harness.flow.onError({});
  harness.flow.onError(null);
  assert.deepEqual(harness.calls, [
    ['showError', 'Upload failed: too large'],
    ['showError', 'Upload failed'],
    ['showError', 'Upload failed']
  ]);
});

test('insertNewline inserts a newline at the caret, including empty text and end of text', () => {
  assert.deepEqual(logic.insertNewline('ab', 1, 1), { text: 'a\nb', start: 2, end: 2 });
  assert.deepEqual(logic.insertNewline('', 0, 0), { text: '\n', start: 1, end: 1 });
  assert.deepEqual(logic.insertNewline('ab', 2, 2), { text: 'ab\n', start: 3, end: 3 });
});

test('insertNewline replaces the selection and places the caret after the newline', () => {
  assert.deepEqual(logic.insertNewline('abcd', 1, 3), { text: 'a\nd', start: 2, end: 2 });
  assert.deepEqual(logic.insertNewline('abcd', 1, 4), { text: 'a\n', start: 2, end: 2 });
});

test('shouldRestoreDescriptionFocus restores from body, dialog, description or unchanged enqueue focus', () => {
  const description = { tagName: 'TEXTAREA', id: 'f-description' };
  const pickButton = { tagName: 'BUTTON', id: 'f-image-pick' };
  const homeInput = { tagName: 'INPUT', id: 'f-home' };
  const titleInput = { tagName: 'INPUT', id: 'f-title' };
  assert.equal(logic.shouldRestoreDescriptionFocus({ tagName: 'BODY' }, description, homeInput), true);
  assert.equal(logic.shouldRestoreDescriptionFocus({ tagName: 'DIALOG' }, description, pickButton), true);
  assert.equal(logic.shouldRestoreDescriptionFocus(description, description, description), true);
  assert.equal(logic.shouldRestoreDescriptionFocus(pickButton, description, pickButton), true);
  assert.equal(logic.shouldRestoreDescriptionFocus(homeInput, description, homeInput), true);
  assert.equal(logic.shouldRestoreDescriptionFocus(titleInput, description, pickButton), false);
  assert.equal(logic.shouldRestoreDescriptionFocus(homeInput, description, pickButton), false);
  assert.equal(logic.shouldRestoreDescriptionFocus(pickButton, description, homeInput), false);
  assert.equal(logic.shouldRestoreDescriptionFocus({ tagName: 'SELECT' }, description, pickButton), false);
  assert.equal(logic.shouldRestoreDescriptionFocus({ tagName: 'TEXTAREA', id: 'other' }, description, pickButton), false);
  assert.equal(logic.shouldRestoreDescriptionFocus(titleInput, description), false);
});

test('matchesCtrlJ matches only Control+J without Meta, Alt or Shift', () => {
  assert.equal(logic.matchesCtrlJ({ key: 'j', ctrlKey: true }), true);
  assert.equal(logic.matchesCtrlJ({ key: 'J', ctrlKey: true }), true);
  assert.equal(logic.matchesCtrlJ({ key: 'j', ctrlKey: true, metaKey: true }), false);
  assert.equal(logic.matchesCtrlJ({ key: 'j', ctrlKey: true, altKey: true }), false);
  assert.equal(logic.matchesCtrlJ({ key: 'j', ctrlKey: true, shiftKey: true }), false);
  assert.equal(logic.matchesCtrlJ({ key: 'j', ctrlKey: false }), false);
  assert.equal(logic.matchesCtrlJ({ key: 'k', ctrlKey: true }), false);
  assert.equal(logic.matchesCtrlJ(null), false);
});

test('matchesCtrlC matches only literal Control+C without Meta, Alt, Shift or IME composition', () => {
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true }), true);
  assert.equal(logic.matchesCtrlC({ key: 'C', ctrlKey: true }), true);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true, metaKey: true }), false);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true, altKey: true }), false);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true, shiftKey: true }), false);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: false }), false);
  assert.equal(logic.matchesCtrlC({ key: 'c', metaKey: true }), false);
  assert.equal(logic.matchesCtrlC({ key: 'v', ctrlKey: true }), false);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true, isComposing: true }), false);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true, keyCode: 229 }), false);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true, isComposing: false }), true);
  assert.equal(logic.matchesCtrlC({ key: 'c', ctrlKey: true, keyCode: 0 }), true);
  assert.equal(logic.matchesCtrlC(null), false);
  assert.equal(logic.matchesCtrlC(undefined), false);
  assert.equal(logic.matchesCtrlC({}), false);
});

test('spawnControlVisible shows only for a ready ticket without Agent Attachment and not deleted', () => {
  assert.equal(logic.spawnControlVisible('ready', false), true);
  assert.equal(logic.spawnControlVisible('ready', false, null), true);
  assert.equal(logic.spawnControlVisible('ready', false, undefined), true);
  assert.equal(logic.spawnControlVisible('ready', false, { agent: 'opencode' }), false);
  assert.equal(logic.spawnControlVisible('ready', false, { agent: 'opencode', running: false }), false);
  assert.equal(logic.spawnControlVisible('draft', false), false);
  assert.equal(logic.spawnControlVisible('followed', false), false);
  assert.equal(logic.spawnControlVisible('done', false), false);
  assert.equal(logic.spawnControlVisible('closed', false), false);
  assert.equal(logic.spawnControlVisible('ready', true), false);
  assert.equal(logic.spawnControlVisible(undefined, false), false);
});

test('spawn defaults to opencode without an Agent select', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.equal(logic.SPAWN_DEFAULT_AGENT, 'opencode');
  assert.equal(logic.SPAWN_AGENT_OPTIONS, undefined);
  assert.equal(/<select id="bulk-agent"/.test(index), false);
  assert.equal(/<select id="v-agent"/.test(index), false);
  assert.match(index, /TicketboxTicketLogic\.spawnPayload\(\[ticket\.id\]\)/);
});

test('spawnPayload sends ticket ids with opencode as the agent', () => {
  assert.deepEqual(logic.spawnPayload(['201MA0TN']), { ticketIds: ['201MA0TN'], agent: 'opencode' });
  assert.deepEqual(logic.spawnPayload([]), { ticketIds: [], agent: 'opencode' });
  assert.deepEqual(logic.spawnPayload(null), { ticketIds: [], agent: 'opencode' });
});

test('pruneSpawnSelection keeps eligible selected rows across Homes in table order', () => {
  const tickets = [
    { id: 'draft', status: 'draft', home: 'ticketbox' },
    { id: 'a', status: 'ready', home: 'Ticketbox' },
    { id: 'other', status: 'ready', home: 'portal' },
    { id: 'b', status: 'ready', home: ' ticketbox ' },
    { id: 'deleted', status: 'ready', home: 'ticketbox', restorable: true },
    { id: 'attached', status: 'ready', home: 'ticketbox', agentAttachment: { agent: 'opencode', running: true } }
  ];
  assert.deepEqual(logic.pruneSpawnSelection(tickets, ['b', 'draft', 'deleted', 'attached', 'a', 'other', 'gone']), ['a', 'other', 'b']);
  assert.deepEqual(logic.pruneSpawnSelection(tickets, ['b', 'b', 'a', 'a']), ['a', 'b']);
  assert.deepEqual(logic.pruneSpawnSelection(tickets, ['other', 'a']), ['a', 'other']);
  assert.deepEqual(logic.pruneSpawnSelection(tickets, ['attached']), []);
  assert.deepEqual(logic.pruneSpawnSelection(tickets, []), []);
  assert.deepEqual(logic.pruneSpawnSelection(tickets, ['gone']), []);
  assert.deepEqual(logic.pruneSpawnSelection(null, ['a']), []);
});

test('spawnRowSelection shows enabled checkboxes on every eligible row regardless of Home', () => {
  const tickets = [
    { id: 'a', status: 'ready', home: 'ticketbox' },
    { id: 'b', status: 'ready', home: 'ticketbox' },
    { id: 'c', status: 'ready', home: 'portal' },
    { id: 'd', status: 'draft', home: 'ticketbox' },
    { id: 'e', status: 'ready', home: 'ticketbox', agentAttachment: { agent: 'opencode', running: false } }
  ];
  assert.deepEqual(logic.spawnRowSelection(tickets[0], tickets, []), { visible: true, checked: false, disabled: false });
  assert.deepEqual(logic.spawnRowSelection(tickets[0], tickets, ['a']), { visible: true, checked: true, disabled: false });
  assert.deepEqual(logic.spawnRowSelection(tickets[2], tickets, ['a']), { visible: true, checked: false, disabled: false });
  assert.deepEqual(logic.spawnRowSelection(tickets[2], tickets, ['c']), { visible: true, checked: true, disabled: false });
  assert.deepEqual(logic.spawnRowSelection(tickets[3], tickets, ['a']), { visible: false, checked: false, disabled: false });
  assert.deepEqual(logic.spawnRowSelection(tickets[4], tickets, ['a']), { visible: false, checked: false, disabled: false });
  assert.deepEqual(logic.spawnRowSelection(tickets[4], tickets, ['e']), { visible: false, checked: false, disabled: false });
  assert.deepEqual(logic.spawnRowSelection({ id: 'x', status: 'ready', home: 'ticketbox', restorable: true }, tickets, []),
    { visible: false, checked: false, disabled: false });
});

test('spawnBulkState labels Spawn Batch with the unique Home group count and Spawn Each with the ticket count', () => {
  const tickets = [
    { id: 'a', status: 'ready', home: 'ticketbox' },
    { id: 'b', status: 'ready', home: ' Portal ' },
    { id: 'c', status: 'ready', home: 'TICKETBOX' },
    { id: 'd', status: 'ready', home: 'portal' },
    { id: 'draft', status: 'draft', home: 'ticketbox' }
  ];
  assert.deepEqual(logic.spawnBulkState(tickets, ['a', 'b', 'c']), {
    visible: true,
    spawnLabel: 'Spawn',
    batchVisible: true,
    batchLabel: 'Spawn Batch (2)',
    batchShortLabel: 'Batch (2)',
    eachVisible: true,
    eachLabel: 'Spawn Each (3)',
    eachShortLabel: 'Each (3)'
  });
  assert.deepEqual(logic.spawnBulkState(tickets, ['a', 'c', 'draft']), {
    visible: true,
    spawnLabel: 'Spawn',
    batchVisible: true,
    batchLabel: 'Spawn Batch (1)',
    batchShortLabel: 'Batch (1)',
    eachVisible: true,
    eachLabel: 'Spawn Each (2)',
    eachShortLabel: 'Each (2)'
  });
  assert.deepEqual(logic.spawnBulkState(tickets, ['a']), {
    visible: true,
    spawnLabel: 'Spawn',
    batchVisible: false,
    batchLabel: '',
    batchShortLabel: '',
    eachVisible: true,
    eachLabel: 'Spawn Each (1)',
    eachShortLabel: 'Each (1)'
  });
  assert.deepEqual(logic.spawnBulkState(tickets, []), {
    visible: false,
    spawnLabel: '',
    batchVisible: false,
    batchLabel: '',
    batchShortLabel: '',
    eachVisible: false,
    eachLabel: '',
    eachShortLabel: ''
  });
});

test('spawnBatchRequests groups selected tickets by trimmed case-insensitive Home in first-seen order', () => {
  const tickets = [
    { id: 'a', status: 'ready', home: ' Ticketbox ' },
    { id: 'b', status: 'ready', home: 'portal' },
    { id: 'c', status: 'ready', home: 'ticketbox' },
    { id: 'd', status: 'ready', home: 'Other' },
    { id: 'e', status: 'ready', home: 'PORTAL' },
    { id: 'attached', status: 'ready', home: 'ticketbox', agentAttachment: { agent: 'opencode' } },
    { id: 'draft', status: 'draft', home: 'portal' }
  ];
  assert.deepEqual(
    logic.spawnBatchRequests(tickets, ['e', 'c', 'attached', 'draft', 'a', 'd', 'b', 'gone']),
    [
      { ticketIds: ['a', 'c'], agent: 'opencode' },
      { ticketIds: ['b', 'e'], agent: 'opencode' },
      { ticketIds: ['d'], agent: 'opencode' }
    ]
  );
  assert.deepEqual(logic.spawnBatchRequests(tickets, []), []);
});

test('spawnEachRequests builds one payload per selected ticket in table order', () => {
  const tickets = [
    { id: 'a', status: 'ready', home: ' Ticketbox ' },
    { id: 'b', status: 'ready', home: 'portal' },
    { id: 'c', status: 'ready', home: 'ticketbox' },
    { id: 'd', status: 'ready', home: 'Other' },
    { id: 'e', status: 'ready', home: 'PORTAL' },
    { id: 'attached', status: 'ready', home: 'ticketbox', agentAttachment: { agent: 'opencode' } },
    { id: 'draft', status: 'draft', home: 'portal' }
  ];
  assert.deepEqual(
    logic.spawnEachRequests(tickets, ['e', 'c', 'attached', 'draft', 'a', 'd', 'b', 'gone']),
    [
      { ticketIds: ['a'], agent: 'opencode' },
      { ticketIds: ['b'], agent: 'opencode' },
      { ticketIds: ['c'], agent: 'opencode' },
      { ticketIds: ['d'], agent: 'opencode' },
      { ticketIds: ['e'], agent: 'opencode' }
    ]
  );
  assert.deepEqual(logic.spawnEachRequests(tickets, []), []);
});

test('runSpawnRequests runs requests sequentially and stops at the first failure', async () => {
  const requests = [
    { ticketIds: ['a'], agent: 'opencode' },
    { ticketIds: ['b'], agent: 'opencode' },
    { ticketIds: ['c'], agent: 'opencode' }
  ];
  const sent = [];
  let inFlight = 0;
  let maxInFlight = 0;
  const result = await logic.runSpawnRequests(requests, async (payload) => {
    inFlight++;
    maxInFlight = Math.max(maxInFlight, inFlight);
    await Promise.resolve();
    sent.push(payload);
    inFlight--;
    if (payload.ticketIds[0] === 'b') {
      throw new Error('boom');
    }
  });
  assert.deepEqual(sent, [requests[0], requests[1]]);
  assert.equal(maxInFlight, 1);
  assert.equal(result.ok, false);
  assert.equal(result.error.message, 'boom');
});

test('runSpawnRequests completes every step in order when all requests succeed', async () => {
  const requests = [
    { ticketIds: ['a'], agent: 'opencode' },
    { ticketIds: ['b'], agent: 'opencode' }
  ];
  const sent = [];
  const result = await logic.runSpawnRequests(requests, async (payload) => {
    await Promise.resolve();
    sent.push(payload);
  });
  assert.deepEqual(sent, requests);
  assert.equal(result.ok, true);
  assert.equal(result.error, null);
});

test('spawnRequestAction ignores pending or non-spawnable tickets and spawns otherwise', () => {
  assert.equal(logic.spawnRequestAction({ status: 'ready', restorable: false }, false), 'spawn');
  assert.equal(logic.spawnRequestAction({ status: 'ready', restorable: false }, true), 'ignore');
  assert.equal(logic.spawnRequestAction({ status: 'draft', restorable: false }, false), 'ignore');
  assert.equal(logic.spawnRequestAction({ status: 'ready', restorable: true }, false), 'ignore');
  assert.equal(logic.spawnRequestAction({ status: 'ready', restorable: false, agentAttachment: { agent: 'opencode', running: true } }, false), 'ignore');
  assert.equal(logic.spawnRequestAction(null, false), 'ignore');
});

test('frontend hides Spawn controls and excludes attached Tickets from bulk spawn submission', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /TicketboxTicketLogic\.spawnControlVisible\(ticket\.status, ticket\.restorable, ticket\.agentAttachment\)/);
  assert.match(index, /function syncViewSpawnControls\(ticket\) \{[\s\S]*?spawnControlVisible\(ticket\.status, ticket\.restorable, ticket\.agentAttachment\)/);
  assert.match(index, /TicketboxTicketLogic\.spawnRowSelection\(ticket, tickets, spawnSelection\)/);
  assert.match(index, /if \(!selection\.visible\) \{\s*return cell;\s*\}/);
  assert.match(index, /spawnSelection = TicketboxTicketLogic\.pruneSpawnSelection\(currentTickets, spawnSelection\);/);
  assert.match(index, /spawnSelection = TicketboxTicketLogic\.pruneSpawnSelection\(tickets, spawnSelection\);/);
});

test('embedded bulk bar has no Agent select and Spawn Batch comes before Spawn Each', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const bar = index.match(/<div id="bulk-spawn-bar"[\s\S]*?<\/div>/);
  assert.ok(bar, 'missing bulk spawn bar');
  assert.equal(/<select/.test(bar[0]), false);
  const batchPos = bar[0].indexOf('id="bulk-spawn-batch"');
  const eachPos = bar[0].indexOf('id="bulk-spawn-each"');
  assert.ok(batchPos !== -1, 'missing Spawn Batch button');
  assert.ok(eachPos !== -1, 'missing Spawn Each button');
  assert.ok(batchPos < eachPos, 'Spawn Batch must come before Spawn Each');
  assert.match(index, /function renderBulkSpawnBar\(\) \{[\s\S]*?var bulk = TicketboxTicketLogic\.spawnBulkState\(currentTickets, spawnSelection\);/);
  assert.match(index, /byId\('bulk-spawn-bar'\)\.hidden = !bulk\.visible;/);
  assert.match(index, /byId\('bulk-spawn-label'\)\.textContent = bulk\.spawnLabel;/);
  assert.match(index, /byId\('bulk-spawn-batch'\)\.hidden = !bulk\.batchVisible;/);
  assert.match(index, /byId\('bulk-spawn-batch-full'\)\.textContent = bulk\.batchLabel;/);
  assert.match(index, /byId\('bulk-spawn-batch-short'\)\.textContent = bulk\.batchShortLabel;/);
  assert.match(index, /byId\('bulk-spawn-each'\)\.hidden = !bulk\.eachVisible;/);
  assert.match(index, /byId\('bulk-spawn-each-full'\)\.textContent = bulk\.eachLabel;/);
  assert.match(index, /byId\('bulk-spawn-each-short'\)\.textContent = bulk\.eachShortLabel;/);
  assert.match(bar[0], /id="bulk-spawn-label"/);
  assert.match(bar[0], /<button id="bulk-spawn-clear" type="button">Clear<\/button>/);
  assert.match(bar[0], /id="bulk-spawn-batch-full"[^>]*><\/span><span id="bulk-spawn-batch-short"/);
  assert.match(bar[0], /id="bulk-spawn-each-full"[^>]*><\/span><span id="bulk-spawn-each-short"/);
  assert.match(index, /byId\('bulk-spawn-clear'\)\.disabled = spawnPending;/);
  assert.match(index, /byId\('bulk-spawn-clear'\)\.addEventListener\('click', clearBulkSpawnSelection\);/);
  assert.match(
    index,
    /function clearBulkSpawnSelection\(\) \{[\s\S]*?if \(spawnPending\) \{[\s\S]*?return;[\s\S]*?\}[\s\S]*?spawnSelection = \[\];[\s\S]*?showError\('bulk-spawn-error', ''\);[\s\S]*?renderTable\(currentTickets\);\s*\}/
  );
});

test('narrow tickets moves bulk spawn actions into a fixed bottom dock with compact labels', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const dock = rules.find((rule) => rule.selectors.includes('#bulk-spawn-dock'));
  assert.ok(dock, 'missing narrow bulk spawn dock rule');
  assert.match(dock.body, /position:\s*fixed/);
  assert.match(dock.body, /left:\s*calc\(12px \+ env\(safe-area-inset-left/);
  assert.match(dock.body, /right:\s*calc\(12px \+ env\(safe-area-inset-right/);
  assert.match(dock.body, /bottom:\s*calc\(12px \+ env\(safe-area-inset-bottom/);
  assert.ok(rules.some((rule) => rule.selectors.includes('#bulk-spawn-dock .bulk-spawn-label') && /display:\s*inline/.test(rule.body)));
  assert.ok(rules.some((rule) => rule.selectors.includes('#bulk-spawn-dock #bulk-spawn-clear') && /flex:\s*0 0 auto/.test(rule.body)));
  assert.ok(rules.some((rule) => rule.selectors.includes('#bulk-spawn-dock .bulk-label-full') && /display:\s*none/.test(rule.body)));
  assert.ok(rules.some((rule) => rule.selectors.includes('#bulk-spawn-dock .bulk-label-short') && /display:\s*inline/.test(rule.body)));
  assert.ok(rules.some((rule) => rule.selectors.includes('html.narrow-list-mode #tickets-view') && /padding-bottom:\s*calc\(84px \+ env\(safe-area-inset-bottom/.test(rule.body)));
  assert.match(index, /id="bulk-spawn-dock" class="bulk-spawn-dock">\s*<div id="bulk-spawn-bar"/);
});

test('embedded bulk spawn error sits outside the hidden bulk bar', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const bar = index.match(/<div id="bulk-spawn-bar"[\s\S]*?<\/div>/);
  assert.ok(bar, 'missing bulk spawn bar');
  assert.equal(bar[0].includes('bulk-spawn-error'), false);
  assert.match(
    index,
    /<div id="bulk-spawn-dock" class="bulk-spawn-dock">\s*<div id="bulk-spawn-bar"[\s\S]*?<\/div>\s*<p id="bulk-spawn-error" class="error" hidden><\/p>\s*<\/div>\s*<div id="ticket-table-wrap"/
  );
});

test('embedded bulk selection has no Home lock or auto Home-filter switch', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /box\.disabled = selection\.disabled \|\| spawnPending;/);
  assert.equal(/setHomeFilterForTicket/.test(index), false);
  assert.equal(/spawnHomeFilterValue/.test(index), false);
  assert.equal(/Tickets must share one Home/.test(index), false);
});

test('embedded bulk spawn disables visible buttons while pending', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function renderBulkSpawnBar\(\) \{[\s\S]*?byId\('bulk-spawn-batch'\)\.disabled = spawnPending/);
  assert.match(index, /function renderBulkSpawnBar\(\) \{[\s\S]*?byId\('bulk-spawn-each'\)\.disabled = spawnPending/);
  assert.match(index, /if \(spawnPending \|\| spawnSelection\.length === 0\)/);
});

test('embedded bulk spawn uses the sequential runner for Spawn Batch and Spawn Each', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /async function spawnBulkSelected\(buildRequests\) \{/);
  assert.match(index, /var requests = buildRequests\(currentTickets, spawnSelection\);/);
  assert.match(
    index,
    /var result = await TicketboxTicketLogic\.runSpawnRequests\(requests, function \(payload\) \{\s*return postJson\('\/ticket\/spawn', payload\);\s*\}\);/
  );
  assert.match(
    index,
    /byId\('bulk-spawn-batch'\)\.addEventListener\('click', function \(\) \{\s*spawnBulkSelected\(TicketboxTicketLogic\.spawnBatchRequests\);\s*\}\);/
  );
  assert.match(
    index,
    /byId\('bulk-spawn-each'\)\.addEventListener\('click', function \(\) \{\s*spawnBulkSelected\(TicketboxTicketLogic\.spawnEachRequests\);\s*\}\);/
  );
});

test('embedded bulk spawn resets Home filter and refreshes on success, and refreshes without resetting on failure', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const handler = index.match(/async function spawnBulkSelected\(buildRequests\) \{[\s\S]*?await refresh\(hadHomeFilter \? 1 : state\.page\);\s*\}/);
  assert.ok(handler, 'missing bulk spawn handler body');
  const body = handler[0];
  assert.match(body, /spawnPending = false;\s*if \(!result\.ok\) \{/);
  assert.match(
    body,
    /if \(!result\.ok\) \{[\s\S]*?showError\('bulk-spawn-error', TicketboxTicketLogic\.spawnErrorMessage\(result\.error\)\);[\s\S]*?renderTable\(currentTickets\);[\s\S]*?await refresh\(state\.page\);[\s\S]*?return;\s*\}/
  );
  assert.match(body, /spawnSelection = \[\];\s*var hadHomeFilter = resetHomeFilter\(\);\s*renderTable\(currentTickets\);\s*await refresh\(hadHomeFilter \? 1 : state\.page\);/);
});

test('spawnErrorMessage keeps the endpoint message and falls back when missing', () => {
  assert.equal(logic.spawnErrorMessage(new Error('No active tmux session')), 'No active tmux session');
  assert.equal(logic.spawnErrorMessage({ message: 'SPAWN_HOME_NOT_FOUND' }), 'SPAWN_HOME_NOT_FOUND');
  assert.equal(logic.spawnErrorMessage({}), 'Spawn failed');
  assert.equal(logic.spawnErrorMessage(null), 'Spawn failed');
  assert.equal(logic.spawnErrorMessage(undefined), 'Spawn failed');
});

test('creatableStatusOptions keeps only creatable statuses in server order', () => {
  const statuses = [
    { value: 'draft', label: 'Draft', creatable: true },
    { value: 'followed', label: 'Followed', creatable: false },
    { value: 'ready', label: 'Ready', creatable: true }
  ];
  assert.deepEqual(logic.creatableStatusOptions(statuses), [statuses[0], statuses[2]]);
  assert.deepEqual(logic.creatableStatusOptions(null), []);
  assert.deepEqual(logic.creatableStatusOptions(undefined), []);
});

test('defaultNewTicketStatus selects the server-marked default among creatable statuses with first-creatable fallback', () => {
  const statuses = [
    { value: 'draft', label: 'Draft', creatable: true, default: false },
    { value: 'ready', label: 'Ready', creatable: true, default: true },
    { value: 'followed', label: 'Followed', creatable: false, default: false }
  ];
  assert.equal(logic.defaultNewTicketStatus(statuses), 'ready');
  assert.equal(logic.defaultNewTicketStatus([
    { value: 'draft', label: 'Draft', creatable: true, default: false },
    { value: 'ready', label: 'Ready', creatable: true, default: false }
  ]), 'draft');
  assert.equal(logic.defaultNewTicketStatus([{ value: 'followed', label: 'Followed', creatable: false, default: false }]), '');
  assert.equal(logic.defaultNewTicketStatus([]), '');
  assert.equal(logic.defaultNewTicketStatus(null), '');
});

test('embedded frontend routes dialog open and close through the shared dialog stack helper', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /html\.dialog-scroll-locked\s*\{[^}]*overflow:\s*hidden/);
  assert.match(index, /html\.dialog-scroll-locked body\s*\{[^}]*overflow:\s*hidden/);
  assert.match(index, /\.dialog-body\s*\{[^}]*overflow-y:\s*auto/);
  assert.match(index, /TicketboxTicketLogic\.createDialogStack\(/);
  assert.match(index, /dialogStack\.show\(dialog\)/);
  assert.match(index, /dialogStack\.close\(dialog\)/);
  assert.equal(/\.showModal\(\)/.test(index), false, 'dialog showModal must go through createDialogStack');
  assert.match(index, /ticketEvents\.close\(\)/);
  const withoutEventStreamClose = index.replace(/ticketEvents\.close\(\)/g, '');
  assert.equal(/\.close\(\)/.test(withoutEventStreamClose), false, 'only ticketEvents.close() may bypass createDialogStack dialog close');
  assert.match(index, /dialog\.addEventListener\('close', syncDialogScrollLock\)/);
});

test('View record ID detail shrinks to fit narrow dialogs without horizontal overflow', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const cssRule = (selector) => {
    const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const match = index.match(new RegExp(escaped + '\\s*\\{([^}]*)\\}'));
    assert.ok(match, 'missing CSS rule for ' + selector);
    return match[1];
  };
  assert.match(cssRule('.detail'), /grid-template-columns:\s*max-content\s+minmax\(0,\s*1fr\)/);
  assert.match(cssRule('.detail dd'), /min-width:\s*0/);
  assert.match(cssRule('.record-id-detail'), /min-width:\s*0/);
  const valueRule = cssRule('.record-id-value');
  assert.match(valueRule, /min-width:\s*0/);
  assert.match(valueRule, /overflow:\s*hidden/);
  assert.match(valueRule, /text-overflow:\s*ellipsis/);
  assert.match(valueRule, /white-space:\s*nowrap/);
});

test('embedded frontend uses the shared cancel helper and captures Escape globally with preventDefault', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /TicketboxTicketLogic\.dialogBlocksCancel\(/);
  assert.match(index, /window\.addEventListener\('keydown', function \(event\) \{[\s\S]*?TicketboxTicketLogic\.escapeKeyAction\(/);
  assert.match(index, /window\.addEventListener\('keydown', function \(event\) \{[\s\S]*?event\.preventDefault\(\);[\s\S]*?closeDialogElement\(topmost\)/);
});

test('embedded frontend reuses dialogBlocksCancel for the home option cancel guard', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(
    index,
    /byId\('home-option-dialog'\)\.addEventListener\('cancel',[\s\S]*?dialogBlocksCancel\(byId\('home-option-dialog'\)\)[\s\S]*?event\.preventDefault\(\)/
  );
  assert.match(
    index,
    /bindBackdropClose\('home-option-dialog', closeHomeOptionDialog, function \(\) \{[\s\S]*?!dialogBlocksCancel\(byId\('home-option-dialog'\)\)/
  );
});

test('embedded frontend keeps existing Escape consumers ahead of dialog closing', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(
    index,
    /document\.addEventListener\('keydown', function \(event\) \{\s*if \(event\.key !== 'Escape' \|\| byId\('status-menu'\)\.hidden\) \{\s*return;\s*\}\s*event\.preventDefault\(\);\s*event\.stopPropagation\(\);\s*setStatusMenu\(false\);\s*byId\('status-toggle'\)\.focus\(\);\s*\}\);/
  );
  assert.match(
    index,
    /function onCreateStatusTriggerKeydown\(event\) \{\s*if \(event\.key === 'Escape'\) \{\s*if \(byId\('f-status-options'\)\.hidden\) \{\s*return;\s*\}\s*event\.preventDefault\(\);\s*event\.stopPropagation\(\);\s*setCreateStatusMenu\(false\);\s*byId\('f-status-trigger'\)\.focus\(\);\s*return;\s*\}/
  );
  assert.match(
    index,
    /if \(action === 'close'\) \{\s*if \(instance\.list\.hidden\) \{\s*return;\s*\}\s*event\.preventDefault\(\);\s*event\.stopPropagation\(\);\s*closeHomeAutocomplete\(instance\);\s*return;\s*\}/
  );
});

test('View description fits text from a one-line floor without 16rem minimum while Create and Edit keep 16rem minimum', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const viewDescription = index.match(/<textarea[^>]*id="v-description"[^>]*>/);
  assert.ok(viewDescription, 'missing View description textarea');
  const rows = viewDescription[0].match(/\brows="(\d+)"/);
  assert.ok(rows, 'View description should declare rows');
  assert.equal(rows[1], '1', 'View description must not reserve multiline rows');
  assert.match(viewDescription[0], /\breadonly\b/);
  const cssRule = (selector) => {
    const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const match = index.match(new RegExp(escaped + '\\s*\\{([^}]*)\\}'));
    assert.ok(match, 'missing CSS rule for ' + selector);
    return match[1];
  };
  assert.match(cssRule('#f-description, #t-edit-description'), /min-height:\s*16rem/);
  const viewRule = cssRule('#v-description');
  assert.equal(/min-height:\s*16rem/.test(viewRule), false);
  assert.match(viewRule, /resize:\s*none/);
  assert.match(viewRule, /overflow-y:\s*hidden/);
  [...index.matchAll(/#[^{}]*\{[^}]*\}/g)].forEach((match) => {
    if (match[0].includes('16rem')) {
      assert.equal(/#v-description\b/.test(match[0]), false, 'View description must not inherit the 16rem rule');
    }
  });
});

test('frontend auto-grows the View description on open, comment render and resize while Create and Edit keep auto-grow', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const autoGrow = index.match(/function autoGrowTextarea\([^)]*\) \{[\s\S]*?\n  \}/);
  assert.ok(autoGrow, 'missing autoGrowTextarea');
  assert.match(autoGrow[0], /textarea\.style\.height = 'auto'/);
  assert.match(autoGrow[0], /textarea\.style\.height = textarea\.scrollHeight \+ border \+ 'px'/);
  const openDescriptions = index.match(/function autoGrowOpenDescriptions\(\) \{[\s\S]*?\n  \}/);
  assert.ok(openDescriptions, 'missing autoGrowOpenDescriptions');
  assert.match(openDescriptions[0], /byId\('create-dialog'\)\.open[\s\S]*?autoGrowDescription\('f-description'\)/);
  assert.match(openDescriptions[0], /byId\('view-dialog'\)\.open[\s\S]*?autoGrowDescription\('v-description'\)/);
  assert.match(openDescriptions[0], /byId\('edit-dialog'\)\.open[\s\S]*?autoGrowDescription\('t-edit-description'\)/);
  assert.match(index, /window\.addEventListener\('resize', autoGrowOpenDescriptions\)/);
  assert.match(index, /function openView\(ticket\) \{[\s\S]*?autoGrowDescription\('v-description'\);[\s\S]*?\}/);
  assert.match(index, /function renderViewComments\(comments\) \{[\s\S]*?if \(byId\('view-dialog'\)\.open\) \{\s*autoGrowDescription\('v-description'\);\s*\}[\s\S]*?\}/);
  assert.match(index, /createDescription\.addEventListener\('input', function \(\) \{\s*autoGrowTextarea\(createDescription\);\s*\}\)/);
  assert.match(index, /editDescription\.addEventListener\('input', function \(\) \{\s*autoGrowTextarea\(editDescription\);\s*\}\)/);
  const createDescription = index.match(/<textarea[^>]*id="f-description"[^>]*>/);
  assert.ok(createDescription, 'missing Create description textarea');
  assert.match(createDescription[0], /\brows="1"/);
  const editDescription = index.match(/<textarea[^>]*id="t-edit-description"[^>]*>/);
  assert.ok(editDescription, 'missing Edit description textarea');
  assert.match(editDescription[0], /\brows="1"/);
});

test('frontend captures enqueue focus and restores description focus after successful image upload', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /var batch = \{ insertion: flow\.captureInsertion\(\), focus: document\.activeElement \};/);
  assert.match(index, /function imageTaskBatch\(task\) \{[\s\S]*?task && task\.batch[\s\S]*?\}/);
  assert.match(index, /function restoreDescriptionFocus\(textarea, insertion, enqueueFocus\) \{[\s\S]*?TicketboxTicketLogic\.shouldRestoreDescriptionFocus\(document\.activeElement, textarea, enqueueFocus\)[\s\S]*?textarea\.focus\(\);[\s\S]*?textarea\.setSelectionRange\(insertion\.start, insertion\.end\);/);
  assert.match(index, /restoreFocus: function \(task\) \{[\s\S]*?imageTaskBatch\(task\)[\s\S]*?restoreDescriptionFocus\(/);
  assert.match(index, /flow\.onUploaded\(image, task\);[\s\S]*?uploadedImage = image;/);
  assert.match(index, /if \(uploadedImage\) \{\s*flow\.restoreFocus\(task\);\s*\}/);
  assert.equal(/flow\.restoreDescriptionFocus =/.test(index), false, 'focus restoration should be a flow hook, not an attached method');
});

test('New Ticket dialog orders Home, Title, Status, Description and leaves Description optional', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="create-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing create-dialog markup');
  const markup = dialog[1];
  const home = markup.indexOf('id="f-home"');
  const title = markup.indexOf('id="f-title"');
  const status = markup.indexOf('id="f-status-dropdown"');
  const description = markup.indexOf('id="f-description"');
  assert.ok(home >= 0 && title >= 0 && status >= 0 && description >= 0, 'missing a New Ticket field');
  assert.ok(home < title && title < status && status < description,
    'New Ticket field order should be Home, Title, Status, Description');
  const descriptionTag = markup.match(/<textarea[^>]*id="f-description"[^>]*>/);
  assert.ok(descriptionTag, 'missing Description textarea');
  assert.equal(/\brequired\b/.test(descriptionTag[0]), false, 'Description must not be required');
});

test('Home autocomplete fields establish a stacking context above following Ticket form fields', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const fieldRule = index.match(/\.home-field\s*\{([^}]*)\}/);
  assert.ok(fieldRule, 'missing .home-field style');
  assert.match(fieldRule[1], /position:\s*relative\s*;/);
  const zIndex = fieldRule[1].match(/z-index:\s*(-?\d+)\s*;/);
  assert.ok(zIndex, 'missing .home-field z-index');
  assert.ok(Number(zIndex[1]) > 0, 'Home field z-index must be positive');
  const statusOptions = index.match(/\.status-dropdown-options\s*\{([^}]*)\}/);
  assert.ok(statusOptions, 'missing .status-dropdown-options style');
  const statusZIndex = statusOptions[1].match(/z-index:\s*(-?\d+)\s*;/);
  assert.ok(statusZIndex, 'missing .status-dropdown-options z-index');
  assert.ok(Number(zIndex[1]) > Number(statusZIndex[1]),
    'Home field z-index must outrank the Status dropdown options');
  const createDialog = index.match(/<dialog id="create-dialog">([\s\S]*?)<\/dialog>/)[1];
  assert.match(createDialog, /<label[^>]*class="[^"]*\bhome-field\b[^"]*"[^>]*>\s*Home[\s\S]*?id="f-home"[\s\S]*?<\/label>/);
  const editDialog = index.match(/<dialog id="edit-dialog"[^>]*>([\s\S]*?)<\/dialog>/)[1];
  assert.match(editDialog, /<label[^>]*class="[^"]*\bhome-field\b[^"]*"[^>]*>\s*Home[\s\S]*?id="t-edit-home"[\s\S]*?<\/label>/);
  const suggestions = index.match(/\.home-suggestions\s*\{([^}]*)\}/);
  assert.ok(suggestions, 'missing .home-suggestions style');
  assert.match(suggestions[1], /position:\s*absolute\s*;/);
  assert.match(suggestions[1], /background:\s*var\(--surface\)\s*;/);
});

test('New Ticket uses a custom Status dropdown with a hidden value, while Edit Ticket keeps its native Status select', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const createDialog = index.match(/<dialog id="create-dialog">([\s\S]*?)<\/dialog>/)[1];
  assert.match(createDialog, /id="f-status-dropdown"/);
  assert.match(createDialog, /id="f-status-trigger"/);
  assert.match(createDialog, /id="f-status-options"/);
  assert.match(createDialog, /role="listbox"/);
  const hiddenStatus = createDialog.match(/<input[^>]*id="f-status"[^>]*>/);
  assert.ok(hiddenStatus);
  assert.match(hiddenStatus[0], /type="hidden"/);
  assert.equal(/\brequired\b/.test(hiddenStatus[0]), false, 'hidden status input must not carry required');
  assert.equal(/<select[^>]*id="f-status"/.test(createDialog), false);
  const editDialog = index.match(/<dialog id="edit-dialog"[^>]*>([\s\S]*?)<\/dialog>/)[1];
  assert.match(editDialog, /<select id="t-status-select"/);
});

test('agentAttachmentView hides the section when absent and exposes details, status and Show Agent visibility', () => {
  assert.deepEqual(logic.agentAttachmentView(null), {
    visible: false,
    agent: '',
    tmuxSession: '',
    tmuxWindow: '',
    running: false,
    stateLabel: '',
    tooltip: '',
    showButtonVisible: false
  });
  assert.deepEqual(logic.agentAttachmentView(undefined).visible, false);
  assert.deepEqual(logic.agentAttachmentView({
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'ticketbox-title',
    running: true
  }), {
    visible: true,
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'ticketbox-title',
    running: true,
    stateLabel: 'Status Unavailable',
    tooltip: 'opencode \u00b7 dev:ticketbox-title',
    showButtonVisible: true
  });
  assert.deepEqual(logic.agentAttachmentView({
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'ticketbox-title',
    running: false
  }), {
    visible: true,
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'ticketbox-title',
    running: false,
    stateLabel: 'Not Running',
    tooltip: 'opencode \u00b7 dev:ticketbox-title',
    showButtonVisible: false
  });
  assert.deepEqual(logic.agentAttachmentView({
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'ticketbox-title',
    running: true,
    sessionStatus: 'waiting',
    sessionStatusLabel: 'Waiting'
  }), {
    visible: true,
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'ticketbox-title',
    running: true,
    stateLabel: 'Waiting',
    tooltip: 'opencode \u00b7 dev:ticketbox-title',
    showButtonVisible: true
  });
});

test('agentAttachmentView joins only present tooltip parts', () => {
  assert.equal(logic.agentAttachmentView({ agent: 'opencode' }).tooltip, 'opencode');
  assert.equal(logic.agentAttachmentView({ agent: 'opencode', tmuxSession: 'dev' }).tooltip, 'opencode \u00b7 dev');
  assert.equal(logic.agentAttachmentView({ agent: 'opencode', tmuxWindow: 'win' }).tooltip, 'opencode \u00b7 win');
  assert.equal(logic.agentAttachmentView({ agent: 'opencode', tmuxSession: 'dev', tmuxWindow: 'win' }).tooltip, 'opencode \u00b7 dev:win');
  assert.equal(logic.agentAttachmentView({ tmuxSession: 'dev', tmuxWindow: 'win' }).tooltip, 'dev:win');
  assert.equal(logic.agentAttachmentView({ tmuxSession: 'dev' }).tooltip, 'dev');
  assert.equal(logic.agentAttachmentView({ tmuxWindow: 'win' }).tooltip, 'win');
  assert.equal(logic.agentAttachmentView({}).tooltip, 'agent');
});

test('agentShowButtonState shows only while running and disables while a request is pending', () => {
  const running = { agent: 'opencode', tmuxSession: 'dev', tmuxWindow: 'win', running: true };
  const stopped = { agent: 'opencode', tmuxSession: 'dev', tmuxWindow: 'win', running: false };
  assert.deepEqual(logic.agentShowButtonState(running, false), { visible: true, disabled: false });
  assert.deepEqual(logic.agentShowButtonState(running, true), { visible: true, disabled: true });
  assert.deepEqual(logic.agentShowButtonState(stopped, false), { visible: false, disabled: true });
  assert.deepEqual(logic.agentShowButtonState(null, false), { visible: false, disabled: true });
});

test('agentShowRequestAction ignores pending or unattached or stopped agents and shows running ones', () => {
  const ticket = { id: 't1', agentAttachment: { running: true } };
  assert.equal(logic.agentShowRequestAction(ticket, false), 'show');
  assert.equal(logic.agentShowRequestAction(ticket, true), 'ignore');
  assert.equal(logic.agentShowRequestAction({ id: 't1' }, false), 'ignore');
  assert.equal(logic.agentShowRequestAction({ id: 't1', agentAttachment: { running: false } }, false), 'ignore');
  assert.equal(logic.agentShowRequestAction(null, false), 'ignore');
});

test('agentShowErrorMessage keeps the endpoint message and falls back when missing', () => {
  assert.equal(logic.agentShowErrorMessage(new Error('Failed to select tmux window')), 'Failed to select tmux window');
  assert.equal(logic.agentShowErrorMessage({ message: 'AGENT_NOT_RUNNING' }), 'AGENT_NOT_RUNNING');
  assert.equal(logic.agentShowErrorMessage({}), 'Show Agent failed');
  assert.equal(logic.agentShowErrorMessage(null), 'Show Agent failed');
  assert.equal(logic.agentShowErrorMessage(undefined), 'Show Agent failed');
});

test('agentAttachmentsChangedTicketIds parses SSE event data and ignores malformed payloads', () => {
  assert.deepEqual(logic.agentAttachmentsChangedTicketIds('{"ticketIds":["a","b"]}'), ['a', 'b']);
  assert.deepEqual(logic.agentAttachmentsChangedTicketIds({ ticketIds: ['c'] }), ['c']);
  assert.deepEqual(logic.agentAttachmentsChangedTicketIds('{"ticketIds":["a", "", null, 3]}'), ['a']);
  assert.deepEqual(logic.agentAttachmentsChangedTicketIds('{"ticketIds":"a"}'), []);
  assert.deepEqual(logic.agentAttachmentsChangedTicketIds('not json'), []);
  assert.deepEqual(logic.agentAttachmentsChangedTicketIds(''), []);
  assert.deepEqual(logic.agentAttachmentsChangedTicketIds(null), []);
});

test('View dialog markup carries the Agent Attachment section and Show Agent button hidden by default', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const viewDialog = index.match(/<dialog id="view-dialog">([\s\S]*?)<\/dialog>/)[1];
  assert.match(viewDialog, /id="v-agent-attachment"[^>]*\bhidden\b/);
  assert.match(viewDialog, /id="v-agent-name"/);
  assert.match(viewDialog, /id="v-agent-tmux-session"/);
  assert.match(viewDialog, /id="v-agent-tmux-window"/);
  assert.match(viewDialog, /id="v-agent-running"/);
  const showButton = viewDialog.match(/<button[^>]*id="v-agent-show"[^>]*>/);
  assert.ok(showButton, 'missing Show Agent button');
  assert.match(showButton[0], /\bhidden\b/);
  assert.equal(/id="v-agent-attachment"[\s\S]*Show Agent/.test(viewDialog), true);
  assert.equal(viewDialog.includes('Show Agent'), true);
});

test('frontend wires Agent Attachment rendering, Show Agent request and SSE event handling', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function renderViewAgentAttachment\(attachment\)/);
  assert.match(index, /byId\('v-agent-attachment'\)\.hidden = !view\.visible/);
  assert.match(index, /byId\('v-agent-show'\)\.hidden = !state\.visible/);
  assert.match(index, /function showAgent\(\)/);
  assert.match(index, /postJson\('\/ticket\/agent\/show', \{ id: ticket\.id \}\)/);
  assert.match(index, /byId\('v-agent-show'\)\.addEventListener\('click', showAgent\)/);
  assert.match(index, /ticketEvents\.addEventListener\('agent-attachments-changed'/);
  assert.match(index, /TicketboxTicketLogic\.agentAttachmentsChangedTicketIds\(event\.data\)/);
  assert.match(index, /renderViewAgentAttachment\(openedViewTicket\.agentAttachment\)/);
});

test('ticket table Title cell carries unread badge visibility and count', () => {
  const base = { id: 't1', title: 'Title', status: 'ready', home: 'ticketbox', updatedAt: 1700000060000 };
  assert.deepEqual(logic.ticketTableRow(base)[1].unreadBadge, { visible: false, count: 0 });
  assert.deepEqual(logic.ticketTableRow(Object.assign({}, base, { unreadCommentCount: 3 }))[1].unreadBadge, { visible: true, count: 3 });
  assert.deepEqual(logic.ticketTableRow(Object.assign({}, base, { unreadCommentCount: 0 }))[1].unreadBadge, { visible: false, count: 0 });
  assert.deepEqual(logic.ticketTableRow(Object.assign({}, base, { unreadCommentCount: -2 }))[1].unreadBadge, { visible: false, count: 0 });
  assert.deepEqual(logic.ticketTableRow(Object.assign({}, base, { unreadCommentCount: '2' }))[1].unreadBadge, { visible: false, count: 0 });
});

test('ticketTableRow exposes the Title cell Agent status pill only for running non-deleted attachments', () => {
  const base = { id: 't1', title: 'Title', status: 'followed', home: 'ticketbox', updatedAt: 1700000060000 };
  assert.equal(logic.ticketTableRow(base)[1].agentStatus, null);
  assert.equal(logic.ticketTableRow(Object.assign({}, base, {
    agentAttachment: { running: false, sessionStatus: 'waiting', sessionStatusLabel: 'Waiting' }
  }))[1].agentStatus, null);
  assert.deepEqual(logic.ticketTableRow(Object.assign({}, base, {
    agentAttachment: {
      agent: 'opencode',
      tmuxSession: 'dev',
      tmuxWindow: 'win',
      running: true,
      sessionStatus: 'waiting',
      sessionStatusLabel: 'Waiting'
    }
  }))[1].agentStatus, {
    visible: true,
    kind: 'pill',
    value: 'waiting',
    label: 'Waiting',
    tone: 'waiting',
    icon: 'alert',
    glyph: '!',
    iconOnly: true,
    accessibleLabel: 'Waiting \u00b7 opencode \u00b7 dev:win',
    tooltip: 'Waiting \u00b7 opencode \u00b7 dev:win'
  });
  const unknownRunning = logic.ticketTableRow(Object.assign({}, base, {
    agentAttachment: { agent: 'opencode', running: true, sessionStatus: '', sessionStatusLabel: '' }
  }))[1].agentStatus;
  assert.equal(unknownRunning.kind, 'attached');
  assert.equal(unknownRunning.label, 'Agent Attached');
  assert.equal(unknownRunning.tone, '');
  assert.equal(unknownRunning.icon, '');
  assert.equal(logic.ticketTableRow(Object.assign({}, base, {
    agentAttachment: { running: true, sessionStatus: 'working', sessionStatusLabel: 'Working' }
  }), true)[1].agentStatus, null);
});

test('frontend styles the session state pill, its state tones and icons, and keeps the working spinner under reduced motion', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /\.session-pill\s*\{[^}]*display:\s*inline-flex/);
  assert.match(index, /\.session-pill\s*\{[^}]*border-radius:\s*999px/);
  assert.match(index, /\.session-tone-waiting\s*\{[^}]*--session-bg:\s*var\(--session-waiting-bg\)/);
  assert.match(index, /\.session-tone-working\s*\{[^}]*--session-bg:\s*var\(--status-blue-bg\)/);
  assert.match(index, /\.session-tone-idle\s*\{[^}]*--session-bg:\s*var\(--status-green-bg\)/);
  assert.match(index, /\.session-tone-error\s*\{[^}]*--session-bg:\s*var\(--status-red-bg\)/);
  assert.match(index, /\.session-pill\.session-tone-waiting\s*\{[^}]*font-weight:\s*600/);
  assert.match(index, /\.session-spinner\s*\{[^}]*border-radius:\s*50%/);
  assert.match(index, /\.session-spinner\s*\{[^}]*animation:\s*agent-spinner/);
  assert.match(index, /@keyframes agent-spinner\s*\{[\s\S]*?rotate\(360deg\)/);
  assert.match(index, /@media \(prefers-reduced-motion: reduce\) \{\s*\.session-spinner\s*\{[^}]*animation:\s*none/);
  assert.match(index, /function agentSessionIconNode\(status\) \{[\s\S]*?status\.icon === 'spinner'[\s\S]*?status\.icon === 'check'[\s\S]*?session-icon session-check[\s\S]*?textContent = status\.glyph[\s\S]*?status\.icon === 'alert'[\s\S]*?status\.glyph[\s\S]*?\}/);
  assert.equal(/session-dot/.test(index), false, 'Idle check icon replaces the solid dot');
  assert.match(index, /\.session-icon\s*\{[^}]*border-radius:\s*50%[^}]*background:\s*var\(--session-text\)[^}]*color:\s*var\(--session-bg\)/);
  assert.match(index, /function agentSessionPillNode\(status\) \{[\s\S]*?session-pill session-tone-/);
  assert.match(index, /function agentAttachedNode\(status\) \{[\s\S]*?agent-attached/);
  assert.match(index, /spinner\.setAttribute\('aria-hidden', 'true'\)/);
});

test('loadTicketComments loads Comments, renders them and only then marks the Ticket read', async () => {
  const events = [];
  let resolveLoad;
  const loaded = new Promise((resolve) => { resolveLoad = resolve; });
  const pending = logic.loadTicketComments(
    't1',
    async (id) => {
      events.push(['load', id]);
      return loaded;
    },
    async (id) => { events.push(['markRead', id]); },
    () => true,
    (comments, maxImages) => { events.push(['render', comments, maxImages]); }
  );
  await Promise.resolve();
  assert.deepEqual(events, [['load', 't1']]);
  const comments = [{ content: 'note', time: 1700000000000 }];
  resolveLoad({ comments, maxImages: 20 });
  const result = await pending;
  assert.deepEqual(events, [['load', 't1'], ['render', comments, 20], ['markRead', 't1']]);
  assert.deepEqual(result, { loaded: true, marked: true });

  const absentEvents = [];
  await logic.loadTicketComments(
    't1',
    async () => ({ comments: [] }),
    async () => {},
    () => true,
    (rendered, maxImages) => { absentEvents.push([rendered, maxImages]); }
  );
  assert.deepEqual(absentEvents, [[[], 0]]);
});

test('loadTicketComments skips render and mark read when stale or load fails', async () => {
  const events = [];
  const stale = await logic.loadTicketComments(
    't1',
    async () => ({ comments: [{ content: 'note' }] }),
    async () => { events.push('markRead'); },
    () => false,
    () => { events.push('render'); }
  );
  assert.deepEqual(stale, { loaded: false, marked: false });
  assert.deepEqual(events, []);

  const failedEvents = [];
  await assert.rejects(() => logic.loadTicketComments(
    't1',
    async () => { throw new Error('boom'); },
    async () => { failedEvents.push('markRead'); },
    () => true,
    () => { failedEvents.push('render'); }
  ));
  assert.deepEqual(failedEvents, []);
});

test('frontend markup and wiring show the unread badge beside Title and mark Comments read after loading them', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /\.title-cell\s*\{[^}]*display:\s*flex/);
  assert.match(index, /\.title-cell-text\s*\{[^}]*text-overflow:\s*ellipsis/);
  assert.match(index, /\.unread-badge\s*\{[^}]*border-radius:\s*999px/);
  assert.match(index, /function titleCell\(text, tooltip, badge, agentStatus\) \{[\s\S]*?cell\.title = tooltip == null \? text : tooltip;[\s\S]*?\}/);
  assert.match(index, /circle\.className = 'unread-badge'/);
  assert.match(index, /titleCell\(item\.value, item\.tooltip, item\.unreadBadge, item\.agentStatus\)/);
  assert.match(index, /TicketboxTicketLogic\.loadTicketComments\(/);
  assert.match(index, /postJson\('\/ticket\/comments\/read', \{ id: id \}\)/);
});

test('agentAttachmentsChangedTicketIds warns when SSE event data is not valid JSON', () => {
  const originalWarn = console.warn;
  const warnings = [];
  console.warn = (...args) => warnings.push(args);
  try {
    assert.deepEqual(logic.agentAttachmentsChangedTicketIds('not json'), []);
  } finally {
    console.warn = originalWarn;
  }
  assert.equal(warnings.length, 1);
});

test('ticketTableRow hides the unread badge for rows rendered in the Deleted view', () => {
  const ticket = { id: 't1', title: 'Title', status: 'ready', home: 'ticketbox', updatedAt: 1700000060000, unreadCommentCount: 3 };
  assert.deepEqual(logic.ticketTableRow(ticket)[1].unreadBadge, { visible: true, count: 3 });
  assert.deepEqual(logic.ticketTableRow(ticket, true)[1].unreadBadge, { visible: false, count: 0 });
});

test('loadTicketComments renders Comments for a deleted Ticket without marking them read', async () => {
  const events = [];
  const comments = [{ content: 'note', time: 1700000000000 }];
  const result = await logic.loadTicketComments(
    't1',
    async (id) => {
      events.push(['load', id]);
      return { comments };
    },
    async (id) => { events.push(['markRead', id]); },
    () => true,
    (loaded) => { events.push(['render', loaded]); },
    true
  );
  assert.deepEqual(events, [['load', 't1'], ['render', comments]]);
  assert.deepEqual(result, { loaded: true, marked: false });
});

test('frontend hides Deleted view unread badges and skips mark-read for deleted Tickets', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /TicketboxTicketLogic\.ticketTableRow\(ticket, deleted\)/);
  assert.match(index, /var deleted = !!\(openedViewTicket && openedViewTicket\.restorable\);/);
  assert.match(index, /TicketboxTicketLogic\.loadTicketComments\([\s\S]*?renderViewComments\(comments\);\s*\},\s*deleted\s*\)/);
});

test('frontend refreshes an open View dialog attachment from the Ticket Attachment endpoint on SSE events', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /requestData\('\/ticket\/attachment\?id=' \+ encodeURIComponent\(ticketId\)\)/);
  assert.match(index, /openedViewTicket\.agentAttachment = data && data\.agentAttachment \? data\.agentAttachment : null;/);
  assert.match(index, /loadViewAgentAttachment\(openedViewTicket\.id\)/);
});

test('sessionStatusPresentation maps each known session status to its tone, icon and highlight and rejects unknown values', () => {
  assert.deepEqual(logic.sessionStatusPresentation('waiting'), { tone: 'waiting', icon: 'alert', glyph: '!', highlight: true });
  assert.deepEqual(logic.sessionStatusPresentation('working'), { tone: 'working', icon: 'spinner', glyph: '', highlight: false });
  assert.deepEqual(logic.sessionStatusPresentation('idle'), { tone: 'idle', icon: 'check', glyph: '\u2713', highlight: false });
  assert.deepEqual(logic.sessionStatusPresentation('error'), { tone: 'error', icon: 'cross', glyph: '\u00d7', highlight: false });
  assert.equal(logic.sessionStatusPresentation(''), null);
  assert.equal(logic.sessionStatusPresentation('confused'), null);
  assert.equal(logic.sessionStatusPresentation(null), null);
  assert.equal(logic.sessionStatusPresentation(undefined), null);
});

test('agentSummaryBarView is null outside the Tickets tab or for missing summary data', () => {
  const data = {
    attached: 2,
    states: [
      { value: 'waiting', label: 'Waiting', count: 1 },
      { value: 'working', label: 'Working', count: 1 },
      { value: 'idle', label: 'Idle', count: 0 },
      { value: 'error', label: 'Error', count: 0 }
    ]
  };
  assert.equal(logic.agentSummaryBarView(logic.TAB_DELETED, data), null);
  assert.equal(logic.agentSummaryBarView(logic.TAB_HOMES, data), null);
  assert.equal(logic.agentSummaryBarView(logic.TAB_TICKETS, null), null);
  assert.equal(logic.agentSummaryBarView(logic.TAB_TICKETS, {}), null);
  assert.equal(logic.agentSummaryBarView(logic.TAB_TICKETS, { attached: 0, states: [] }), null);
});

test('agentSummaryBarView keeps server order and labels, maps tone and icon, and highlights only non-zero waiting', () => {
  const data = {
    attached: 6,
    states: [
      { value: 'waiting', label: 'Waiting', count: 2 },
      { value: 'working', label: 'Working', count: 1 },
      { value: 'idle', label: 'Idle', count: 2 },
      { value: 'error', label: 'Error', count: 1 }
    ]
  };
  assert.deepEqual(logic.agentSummaryBarView(logic.TAB_TICKETS, data), {
    attached: 6,
    attachedLabel: '6 Agents Attached',
    attachedCaption: 'Agents Attached',
    states: [
      { value: 'waiting', label: 'Waiting', count: 2, tone: 'waiting', icon: 'alert', glyph: '!', highlight: true, accessibleLabel: 'Waiting: 2' },
      { value: 'working', label: 'Working', count: 1, tone: 'working', icon: 'spinner', glyph: '', highlight: false, accessibleLabel: 'Working: 1' },
      { value: 'idle', label: 'Idle', count: 2, tone: 'idle', icon: 'check', glyph: '\u2713', highlight: false, accessibleLabel: 'Idle: 2' },
      { value: 'error', label: 'Error', count: 1, tone: 'error', icon: 'cross', glyph: '\u00d7', highlight: false, accessibleLabel: 'Error: 1' }
    ]
  });
  const reversed = Object.assign({}, data, { states: data.states.slice().reverse() });
  assert.deepEqual(logic.agentSummaryBarView(logic.TAB_TICKETS, reversed).states.map((state) => state.value), [
    'error', 'idle', 'working', 'waiting'
  ]);
});

test('agentSummaryBarView hides the entire bar when all four state counts are zero', () => {
  const data = {
    attached: 0,
    states: [
      { value: 'waiting', label: 'Waiting', count: 0 },
      { value: 'working', label: 'Working', count: 0 },
      { value: 'idle', label: 'Idle', count: 0 },
      { value: 'error', label: 'Error', count: 0 }
    ]
  };
  assert.equal(logic.agentSummaryBarView(logic.TAB_TICKETS, data), null);
  assert.equal(logic.agentSummaryBarView(logic.TAB_TICKETS, Object.assign({}, data, { attached: 3 })), null);
});

test('agentSummaryBarView omits zero-count states and keeps non-zero states in server order with labels, tone and waiting highlight', () => {
  const data = {
    attached: 3,
    states: [
      { value: 'waiting', label: 'Waiting', count: 0 },
      { value: 'working', label: 'Working', count: 2 },
      { value: 'idle', label: 'Idle', count: 0 },
      { value: 'error', label: 'Error', count: 1 }
    ]
  };
  assert.deepEqual(logic.agentSummaryBarView(logic.TAB_TICKETS, data), {
    attached: 3,
    attachedLabel: '3 Agents Attached',
    attachedCaption: 'Agents Attached',
    states: [
      { value: 'working', label: 'Working', count: 2, tone: 'working', icon: 'spinner', glyph: '', highlight: false, accessibleLabel: 'Working: 2' },
      { value: 'error', label: 'Error', count: 1, tone: 'error', icon: 'cross', glyph: '\u00d7', highlight: false, accessibleLabel: 'Error: 1' }
    ]
  });
  const waitingOnly = {
    attached: 2,
    states: [
      { value: 'waiting', label: 'Waiting', count: 2 },
      { value: 'working', label: 'Working', count: 0 },
      { value: 'idle', label: 'Idle', count: 0 },
      { value: 'error', label: 'Error', count: 0 }
    ]
  };
  assert.deepEqual(logic.agentSummaryBarView(logic.TAB_TICKETS, waitingOnly).states, [
    { value: 'waiting', label: 'Waiting', count: 2, tone: 'waiting', icon: 'alert', glyph: '!', highlight: true, accessibleLabel: 'Waiting: 2' }
  ]);
});

test('agentSummaryBarView omits malformed and non-positive counts while keeping non-zero server entries', () => {
  const model = logic.agentSummaryBarView(logic.TAB_TICKETS, {
    attached: -3,
    states: [
      { value: 'waiting', label: '', count: -1 },
      { value: 'working', label: 'Working', count: '2' },
      { value: 'idle', label: 'Idle', count: 0 },
      { value: 'mystery', label: 'Mystery', count: 4 },
      null
    ]
  });
  assert.equal(model.attached, 0);
  assert.deepEqual(model.states.map((state) => [state.value, state.label, state.count, state.tone, state.icon]), [
    ['mystery', 'Mystery', 4, 'gray', '']
  ]);
});

test('loadAgentSummary degrades a failed summary request to no data and skips non-Tickets tabs', async () => {
  const originalWarn = console.warn;
  const warnings = [];
  console.warn = (...args) => warnings.push(args);
  try {
    const failed = await logic.loadAgentSummary(logic.TAB_TICKETS, async () => {
      throw new Error('summary unavailable');
    });
    assert.equal(failed, null);
  } finally {
    console.warn = originalWarn;
  }
  assert.equal(warnings.length, 1);

  let called = false;
  const outside = await logic.loadAgentSummary(logic.TAB_DELETED, async () => {
    called = true;
    return { attached: 1, states: [] };
  });
  assert.equal(outside, null);
  assert.equal(called, false);

  const data = { attached: 0, states: [] };
  assert.equal(await logic.loadAgentSummary(logic.TAB_TICKETS, async () => data), data);
});

test('agentSessionStatusView renders a running known session state as a labeled state pill', () => {
  const base = {
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'ticketbox-title',
    running: true
  };
  assert.deepEqual(logic.agentSessionStatusView(Object.assign({}, base, {
    sessionStatus: 'waiting',
    sessionStatusLabel: 'Waiting'
  })), {
    visible: true,
    kind: 'pill',
    value: 'waiting',
    label: 'Waiting',
    tone: 'waiting',
    icon: 'alert',
    glyph: '!',
    accessibleLabel: 'Waiting',
    tooltip: 'Waiting \u00b7 opencode \u00b7 dev:ticketbox-title'
  });
  assert.deepEqual(logic.agentSessionStatusView(Object.assign({}, base, {
    sessionStatus: 'working',
    sessionStatusLabel: 'Working'
  })).icon, 'spinner');
  assert.deepEqual(logic.agentSessionStatusView(Object.assign({}, base, {
    sessionStatus: 'idle',
    sessionStatusLabel: 'Idle'
  })).icon, 'check');
  assert.deepEqual(logic.agentSessionStatusView(Object.assign({}, base, {
    sessionStatus: 'error',
    sessionStatusLabel: 'Error'
  })), {
    visible: true,
    kind: 'pill',
    value: 'error',
    label: 'Error',
    tone: 'error',
    icon: 'cross',
    glyph: '\u00d7',
    accessibleLabel: 'Error',
    tooltip: 'Error \u00b7 opencode \u00b7 dev:ticketbox-title'
  });
  assert.equal(logic.agentSessionStatusView(Object.assign({}, base, {
    sessionStatus: 'working',
    sessionStatusLabel: ''
  })).label, 'working');
});

test('agentSessionStatusView keeps a plain Agent Attached indicator for running unknown status and none for stopped or deleted', () => {
  const runningUnknown = {
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'win',
    running: true,
    sessionStatus: '',
    sessionStatusLabel: ''
  };
  assert.deepEqual(logic.agentSessionStatusView(runningUnknown), {
    visible: true,
    kind: 'attached',
    value: '',
    label: 'Agent Attached',
    tone: '',
    icon: '',
    glyph: '',
    accessibleLabel: 'Agent Attached',
    tooltip: 'opencode \u00b7 dev:win'
  });
  assert.equal(logic.agentSessionStatusView(Object.assign({}, runningUnknown, { sessionStatus: 'mystery' })).kind, 'attached');
  const none = {
    visible: false,
    kind: 'none',
    value: '',
    label: '',
    tone: '',
    icon: '',
    glyph: '',
    accessibleLabel: '',
    tooltip: ''
  };
  assert.deepEqual(logic.agentSessionStatusView({
    agent: 'opencode',
    running: false,
    sessionStatus: 'waiting',
    sessionStatusLabel: 'Waiting'
  }), none);
  assert.deepEqual(logic.agentSessionStatusView({
    agent: 'opencode',
    running: true,
    sessionStatus: 'waiting',
    sessionStatusLabel: 'Waiting'
  }, true), none);
  assert.deepEqual(logic.agentSessionStatusView(null), none);
  assert.deepEqual(logic.agentSessionStatusView(undefined), none);
});

test('embedded frontend renders the Summary Bar above Tickets filters only and refreshes it alongside list requests', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(
    index,
    /<section id="tickets-view">\s*<div id="agent-summary" class="agent-summary" role="status" aria-live="polite" aria-label="Agent summary" hidden><\/div>\s*<div class="filters">/
  );
  assert.match(index, /requestData\('\/ticket\/agent-summary'\)/);
  assert.match(index, /TicketboxTicketLogic\.loadAgentSummary\(state\.tab, function \(\) \{[\s\S]*?requestData\('\/ticket\/agent-summary'\)/);
  assert.match(index, /TicketboxTicketLogic\.agentSummaryBarView\(state\.tab, agentSummary\)/);
  assert.match(index, /function loadList\(page\) \{\s*var seq = \+\+listSeq;\s*loadAgentSummary\(\);/);
  assert.match(index, /function renderTab\(\) \{[\s\S]*?renderAgentSummary\(\);[\s\S]*?\}/);
  assert.match(index, /function renderAgentSummary\(\) \{[\s\S]*?root\.hidden = !model;[\s\S]*?\}/);
  assert.match(index, /\.agent-summary-item\.has-count\.is-waiting\s*\{[^}]*background:\s*var\(--session-bg\)/);
  assert.match(index, /function agentSummaryBarNode\(model\) \{[\s\S]*?model\.states\.forEach\([\s\S]*?var icon = agentSessionIconNode\(state\);[\s\S]*?agentSummaryItem\.appendChild\(icon\);[\s\S]*?agentSummaryItem\.appendChild\(num\);[\s\S]*?agentSummaryItem\.appendChild\(label\);/);
  assert.doesNotMatch(index, /if \(state\.count > 0\) \{\s*var icon = agentSessionIconNode\(state\)/);
  assert.match(index, /agentSummaryItem\.setAttribute\('aria-label', state\.accessibleLabel\)/);
  assert.match(index, /total\.setAttribute\('aria-label', model\.attachedLabel\)/);
});

test('embedded frontend clears cached Agent summary on tab switch before rendering', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(
    index,
    /async function switchTab\(tab\) \{[\s\S]*?state\.tab = tab;[\s\S]*?agentSummary = null;[\s\S]*?renderTab\(\);[\s\S]*?\}/
  );
});

test('embedded frontend renders state pills and plain Agent Attached indicators in wide rows, narrow rows, and the View dialog', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /TicketboxTicketLogic\.agentRowSessionStatusView\(ticket\.agentAttachment, deleted\)/);
  assert.match(index, /function agentStatusIndicatorNode\(status\) \{[\s\S]*?status\.kind === 'pill'[\s\S]*?agentAttachedNode\(status\)[\s\S]*?\}/);
  assert.match(index, /wrap\.appendChild\(indicator\);/);
  assert.match(index, /function narrowAgentIndicator\(ticket, deleted\) \{[\s\S]*?TicketboxTicketLogic\.agentRowSessionStatusView\(ticket\.agentAttachment, deleted\)/);
  assert.match(index, /function renderViewAgentStatus\(attachment, view\) \{[\s\S]*?TicketboxTicketLogic\.agentSessionStatusView\(attachment\)[\s\S]*?dd\.appendChild\(agentSessionPillNode\(status\)\)[\s\S]*?dd\.textContent = view\.stateLabel/);
  assert.match(index, /renderViewAgentStatus\(attachment, view\);/);
});

test('remoteViewState hides the Remote tab for remote sessions and for missing status', () => {
  assert.equal(logic.TAB_REMOTE, 'remote');
  const hidden = logic.remoteViewState({ local: false, remoteListening: true, baseUrl: 'https://192.168.1.20:7788', candidates: ['https://192.168.1.20:7788'] });
  assert.equal(hidden.visible, false);
  assert.equal(hidden.disabled, true);
  assert.deepEqual(logic.remoteViewState(null).visible, false);
  assert.deepEqual(logic.remoteViewState({}).visible, false);
});

test('remoteViewState disables the Remote tab with a server.host hint when the server is bound to loopback', () => {
  const state = logic.remoteViewState({
    local: true,
    remoteListening: false,
    baseUrl: 'https://192.168.1.20:7788',
    candidates: ['https://192.168.1.20:7788']
  });
  assert.equal(state.visible, true);
  assert.equal(state.listening, false);
  assert.equal(state.disabled, true);
  assert.ok(state.hint.includes('server.host'));
  assert.deepEqual(state.candidates, ['https://192.168.1.20:7788']);
});

test('remoteViewState is enabled only when listening with at least one candidate', () => {
  const enabled = logic.remoteViewState({
    local: true,
    remoteListening: true,
    enabled: true,
    baseUrl: 'https://192.168.1.20:7788',
    candidates: ['https://192.168.1.20:7788', 'https://10.0.0.2:7788', 'https://192.168.1.20:7788', '', 7]
  });
  assert.equal(enabled.visible, true);
  assert.equal(enabled.listening, true);
  assert.equal(enabled.enabled, true);
  assert.equal(enabled.disabled, false);
  assert.equal(enabled.hint, '');
  assert.deepEqual(enabled.candidates, ['https://192.168.1.20:7788', 'https://10.0.0.2:7788']);

  const off = logic.remoteViewState({
    local: true,
    remoteListening: true,
    enabled: false,
    baseUrl: 'https://192.168.1.20:7788',
    candidates: ['https://192.168.1.20:7788']
  });
  assert.equal(off.visible, true);
  assert.equal(off.listening, true);
  assert.equal(off.enabled, false);
  assert.equal(off.disabled, false);
  assert.equal(off.hint, '');

  const noCandidates = logic.remoteViewState({ local: true, remoteListening: true, enabled: true, candidates: [] });
  assert.equal(noCandidates.visible, true);
  assert.equal(noCandidates.enabled, false);
  assert.equal(noCandidates.disabled, true);
  assert.notEqual(noCandidates.hint, '');
});

test('remoteSelectedBaseUrl keeps a valid selection and falls back to the first candidate', () => {
  const candidates = ['https://192.168.1.20:7788', 'https://10.0.0.2:7788'];
  assert.equal(logic.remoteSelectedBaseUrl(candidates, ''), candidates[0]);
  assert.equal(logic.remoteSelectedBaseUrl(candidates, candidates[1]), candidates[1]);
  assert.equal(logic.remoteSelectedBaseUrl(candidates, 'https://other:7788'), candidates[0]);
  assert.equal(logic.remoteSelectedBaseUrl([], candidates[0]), '');
});

test('remoteLinkPayload sends baseUrl only when selected', () => {
  assert.deepEqual(logic.remoteLinkPayload(''), {});
  assert.deepEqual(logic.remoteLinkPayload('https://192.168.1.20:7788'), { baseUrl: 'https://192.168.1.20:7788' });
});

test('remoteReissueNeeded detects address selection changes while a link issue is pending', () => {
  assert.equal(logic.remoteReissueNeeded('https://192.168.1.20:7788', 'https://192.168.1.20:7788'), false);
  assert.equal(logic.remoteReissueNeeded('https://192.168.1.20:7788', 'https://10.0.0.2:7788'), true);
  assert.equal(logic.remoteReissueNeeded('', 'https://10.0.0.2:7788'), true);
  assert.equal(logic.remoteReissueNeeded('https://192.168.1.20:7788', ''), true);
});

test('remote retry delay is bounded and positive after a failed link issue', () => {
  assert.ok(typeof logic.REMOTE_RETRY_MS === 'number' && isFinite(logic.REMOTE_RETRY_MS));
  assert.ok(logic.REMOTE_RETRY_MS > 0 && logic.REMOTE_RETRY_MS <= 60000);
});

test('remoteLinkUsedRefreshEligible refreshes only an active enabled local Remote tab', () => {
  const enabled = { visible: true, disabled: false, enabled: true };
  assert.equal(logic.remoteLinkUsedRefreshEligible(logic.TAB_REMOTE, enabled, false), true);
  assert.equal(logic.remoteLinkUsedRefreshEligible(logic.TAB_REMOTE, enabled, true), false);
  assert.equal(logic.remoteLinkUsedRefreshEligible(logic.TAB_REMOTE, { visible: true, disabled: false, enabled: false }, false), false);
  assert.equal(logic.remoteLinkUsedRefreshEligible(logic.TAB_REMOTE, { visible: true, disabled: true, enabled: true }, false), false);
  assert.equal(logic.remoteLinkUsedRefreshEligible(logic.TAB_REMOTE, { visible: false, disabled: false, enabled: true }, false), false);
  assert.equal(logic.remoteLinkUsedRefreshEligible(logic.TAB_TICKETS, enabled, false), false);
  assert.equal(logic.remoteLinkUsedRefreshEligible(logic.TAB_REMOTE, null, false), false);
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const handler = index.match(/ticketEvents\.addEventListener\('remote-link-used', function \(\) \{([\s\S]*?)\}\);/);
  assert.ok(handler, 'missing remote-link-used event listener');
  assert.match(handler[1], /issueRemoteLink\(remoteState\.seq\)/);
  assert.match(handler[1], /loadRemoteSessions\(remoteState\.seq\)/);
});

test('remoteLinkValidationFailed matches the server VALIDATION_FAILED error code', () => {
  assert.equal(logic.REMOTE_VALIDATION_FAILED_CODE, 'VALIDATION_FAILED');
  assert.equal(logic.remoteLinkValidationFailed({ code: 'VALIDATION_FAILED' }), true);
  assert.equal(logic.remoteLinkValidationFailed({ code: 'REMOTE_UNAVAILABLE', message: 'VALIDATION_FAILED' }), false);
  assert.equal(logic.remoteLinkValidationFailed(new Error('baseUrl must be one of the candidate origins')), false);
  assert.equal(logic.remoteLinkValidationFailed(null), false);
  assert.equal(logic.remoteLinkValidationFailed(undefined), false);
});

test('remoteLinkRecoveryEligible retries only for an active enabled Remote tab with refreshed candidates', () => {
  const enabled = { visible: true, disabled: false, enabled: true, candidates: ['https://10.0.0.2:7788'] };
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_REMOTE, enabled, false), true);
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_REMOTE, enabled, true), false);
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_TICKETS, enabled, false), false);
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_REMOTE, { ...enabled, candidates: [] }, false), false);
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_REMOTE, { ...enabled, enabled: false }, false), false);
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_REMOTE, { ...enabled, disabled: true }, false), false);
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_REMOTE, { ...enabled, visible: false }, false), false);
  assert.equal(logic.remoteLinkRecoveryEligible(logic.TAB_REMOTE, null, false), false);
});

test('remoteToggleConfirm asks before enabling or disabling Remote access', () => {
  const enable = logic.remoteToggleConfirm(true);
  assert.equal(enable.title, 'Enable Remote Access');
  assert.equal(enable.okLabel, 'Enable');
  assert.ok(enable.message.includes('local network'));
  const disable = logic.remoteToggleConfirm(false);
  assert.equal(disable.title, 'Disable Remote Access');
  assert.equal(disable.okLabel, 'Disable');
  assert.ok(disable.message.includes('revoked'));
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /id="remote-enabled-toggle"/);
  assert.match(index, /remote-enabled-toggle'\)\.addEventListener\('change', toggleRemoteAccess\)/);
});

test('embedded Remote panel starts with the QR hidden behind a Show QR Code toggle button', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const remotePanel = index.slice(index.indexOf('<div id="remote-panel"'), index.indexOf('<section id="remote-sessions-section"'));
  assert.ok(remotePanel.includes('id="remote-qr-toggle"'), 'QR toggle must sit inside the Remote panel');
  const toggle = remotePanel.match(/<button[^>]*id="remote-qr-toggle"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(toggle, 'missing QR toggle button');
  assert.match(toggle[0], /type="button"/);
  assert.match(toggle[0], /aria-expanded="false"/);
  assert.equal(toggle[1].trim(), 'Show QR Code');
  const qr = remotePanel.match(/<div[^>]*id="remote-qr"[^>]*>/);
  assert.ok(qr, 'missing QR area');
  assert.match(qr[0], /\bhidden\b/, 'QR area must start hidden');
  assert.ok(remotePanel.indexOf('id="remote-qr-toggle"') < remotePanel.indexOf('id="remote-qr"'), 'QR toggle must sit above the QR area');
});

test('embedded Remote QR stays hidden until Show fetches it and Hide issues no fetch', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeRemoteQrHarness(index);
  const { sandbox, elements, fetchCalls, linkRequests } = harness;

  await sandbox.issueRemoteLink(1);
  assert.equal(linkRequests.filter((call) => call.url === '/remote/link').length, 1);
  assert.equal(fetchCalls.length, 0, 'hidden QR must not fetch');
  assert.equal(elements['remote-qr-toggle'].textContent, 'Show QR Code');
  assert.equal(elements['remote-qr-toggle'].getAttribute('aria-expanded'), 'false');
  assert.equal(elements['remote-qr'].hidden, true);

  await sandbox.toggleRemoteQr();
  assert.deepEqual(fetchCalls.map((call) => call.url), ['/remote/link/qr']);
  assert.equal(elements['remote-qr-toggle'].textContent, 'Hide QR Code');
  assert.equal(elements['remote-qr-toggle'].getAttribute('aria-expanded'), 'true');
  assert.equal(elements['remote-qr'].hidden, false);
  assert.equal(elements['remote-qr'].innerHTML, '<svg>qr</svg>');

  await sandbox.toggleRemoteQr();
  assert.equal(fetchCalls.length, 1, 'Hide must not fetch');
  assert.equal(elements['remote-qr-toggle'].textContent, 'Show QR Code');
  assert.equal(elements['remote-qr-toggle'].getAttribute('aria-expanded'), 'false');
  assert.equal(elements['remote-qr'].hidden, true);
});

test('embedded Remote QR refetches after link refresh only while unfolded', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  let responseCount = 0;
  const harness = makeRemoteQrHarness(index, {
    fetch() {
      responseCount += 1;
      return Promise.resolve({
        ok: true,
        headers: { get: () => 'image/svg+xml' },
        text: () => Promise.resolve('<svg>qr' + responseCount + '</svg>')
      });
    }
  });
  const { sandbox, elements, fetchCalls, linkRequests } = harness;

  await sandbox.issueRemoteLink(1);
  await sandbox.toggleRemoteQr();
  assert.equal(fetchCalls.length, 1);
  assert.equal(elements['remote-qr'].innerHTML, '<svg>qr1</svg>');

  await sandbox.issueRemoteLink(1);
  assert.equal(linkRequests.filter((call) => call.url === '/remote/link').length, 2);
  assert.equal(fetchCalls.length, 2, 'unfolded QR must refetch after link refresh');
  assert.equal(elements['remote-qr'].innerHTML, '<svg>qr2</svg>');
  assert.equal(elements['remote-qr'].hidden, false);
  assert.equal(elements['remote-qr-toggle'].textContent, 'Hide QR Code');

  await sandbox.toggleRemoteQr();
  await sandbox.issueRemoteLink(1);
  assert.equal(fetchCalls.length, 2, 'hidden QR must not fetch after link refresh');
  assert.equal(elements['remote-qr'].hidden, true);
});

test('embedded Remote QR resets to hidden and clears content on tab reset', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeRemoteQrHarness(index);
  const { sandbox, elements } = harness;

  await sandbox.issueRemoteLink(1);
  await sandbox.toggleRemoteQr();
  assert.equal(elements['remote-qr'].hidden, false);
  assert.equal(elements['remote-qr'].innerHTML, '<svg>qr</svg>');

  sandbox.resetRemoteTabState();
  assert.equal(elements['remote-qr'].hidden, true);
  assert.equal(elements['remote-qr'].innerHTML, '');
  assert.equal(elements['remote-qr-toggle'].textContent, 'Show QR Code');
  assert.equal(elements['remote-qr-toggle'].getAttribute('aria-expanded'), 'false');
  assert.equal(elements['remote-qr-toggle'].disabled, false);
});

test('embedded Remote QR disables the toggle while fetching and drops superseded renders', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = deferredPromise();
  const harness = makeRemoteQrHarness(index, {
    fetch() {
      return pending.promise;
    }
  });
  const { sandbox, elements, fetchCalls } = harness;

  const show = sandbox.toggleRemoteQr();
  assert.equal(fetchCalls.length, 1);
  assert.equal(elements['remote-qr-toggle'].disabled, true);
  assert.equal(elements['remote-qr-toggle'].textContent, 'Hide QR Code');
  assert.equal(elements['remote-qr'].hidden, false);
  await sandbox.toggleRemoteQr();
  assert.equal(fetchCalls.length, 1, 'toggle must ignore clicks while QR fetch is in flight');
  pending.resolve(harness.qrResponse('<svg>qr</svg>'));
  await show;
  assert.equal(elements['remote-qr-toggle'].disabled, false);
  assert.equal(elements['remote-qr'].innerHTML, '<svg>qr</svg>');

  const stale = deferredPromise();
  let staleSignal;
  const staleHarness = makeRemoteQrHarness(index, {
    fetch(url, options) {
      staleSignal = options && options.signal;
      return stale.promise;
    }
  });
  const staleShow = staleHarness.sandbox.toggleRemoteQr();
  staleHarness.sandbox.resetRemoteTabState();
  assert.equal(staleSignal.aborted, true, 'reset must abort the in-flight QR fetch');
  stale.resolve(staleHarness.qrResponse('<svg>stale</svg>'));
  await staleShow;
  assert.equal(staleHarness.elements['remote-qr'].hidden, true);
  assert.equal(staleHarness.elements['remote-qr'].innerHTML, '');
  assert.equal(staleHarness.elements['remote-qr-toggle'].textContent, 'Show QR Code');
  assert.equal(staleHarness.elements['remote-qr-toggle'].disabled, false);
});

test('embedded Remote QR shows fetch errors in the Remote error area and retries via the toggle', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  let fail = true;
  const harness = makeRemoteQrHarness(index, {
    fetch() {
      if (fail) {
        return Promise.resolve({ ok: false, headers: { get: () => '' }, text: () => Promise.resolve('') });
      }
      return Promise.resolve({
        ok: true,
        headers: { get: () => 'image/svg+xml' },
        text: () => Promise.resolve('<svg>retry</svg>')
      });
    }
  });
  const { sandbox, elements, fetchCalls } = harness;

  await sandbox.issueRemoteLink(1);
  await sandbox.toggleRemoteQr();
  assert.equal(elements['remote-qr-toggle'].disabled, false);
  assert.equal(elements['remote-qr-toggle'].textContent, 'Hide QR Code');
  assert.equal(elements['remote-qr'].hidden, false);
  assert.equal(elements['remote-qr'].innerHTML || '', '');
  assert.equal(elements['remote-error'].hidden, false);
  assert.equal(elements['remote-error'].textContent, 'Failed to load One-time Link QR code');

  fail = false;
  await sandbox.toggleRemoteQr();
  await sandbox.toggleRemoteQr();
  assert.equal(fetchCalls.length, 2, 'unfold after failure must retry the QR fetch');
  assert.equal(elements['remote-error'].hidden, true);
  assert.equal(elements['remote-error'].textContent, '');
  assert.equal(elements['remote-qr'].innerHTML, '<svg>retry</svg>');
});

test('embedded Remote QR keeps link errors across QR fetches and clears only prior QR errors', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  let failLink = true;
  let failQr = false;
  const harness = makeRemoteQrHarness(index, {
    issueLink() {
      if (failLink) {
        return Promise.reject(new Error('Failed to create One-time Link'));
      }
      return Promise.resolve({
        url: 'https://192.168.1.20:7788/remote/connect?token=t',
        expiresAt: Date.now() + 60000
      });
    },
    fetch() {
      if (failQr) {
        return Promise.resolve({ ok: false, headers: { get: () => '' }, text: () => Promise.resolve('') });
      }
      return Promise.resolve({
        ok: true,
        headers: { get: () => 'image/svg+xml' },
        text: () => Promise.resolve('<svg>qr</svg>')
      });
    }
  });
  const { sandbox, elements } = harness;

  await sandbox.issueRemoteLink(1);
  assert.equal(elements['remote-error'].textContent, 'Failed to create One-time Link');
  await sandbox.toggleRemoteQr();
  assert.equal(elements['remote-error'].textContent, 'Failed to create One-time Link', 'QR fetch must not clear a link error');
  assert.equal(elements['remote-qr'].innerHTML, '<svg>qr</svg>');

  await sandbox.toggleRemoteQr();
  failQr = true;
  await sandbox.toggleRemoteQr();
  assert.equal(elements['remote-error'].textContent, 'Failed to load One-time Link QR code');
  assert.equal(elements['remote-error'].hidden, false);

  await sandbox.toggleRemoteQr();
  failQr = false;
  await sandbox.toggleRemoteQr();
  assert.equal(elements['remote-error'].textContent, '');
  assert.equal(elements['remote-error'].hidden, true);
});

test('embedded Remote QR clears stale hidden content when the link changes and never reveals it after a failed Show', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  let failQr = false;
  const harness = makeRemoteQrHarness(index, {
    fetch() {
      if (failQr) {
        return Promise.resolve({ ok: false, headers: { get: () => '' }, text: () => Promise.resolve('') });
      }
      return Promise.resolve({
        ok: true,
        headers: { get: () => 'image/svg+xml' },
        text: () => Promise.resolve('<svg>old-link</svg>')
      });
    }
  });
  const { sandbox, elements } = harness;

  await sandbox.issueRemoteLink(1);
  await sandbox.toggleRemoteQr();
  assert.equal(elements['remote-qr'].innerHTML, '<svg>old-link</svg>');

  await sandbox.toggleRemoteQr();
  failQr = true;
  await sandbox.issueRemoteLink(1);
  assert.equal(elements['remote-qr'].hidden, true);
  assert.equal(elements['remote-qr'].innerHTML, '', 'hidden QR content must clear when the link changes');

  await sandbox.toggleRemoteQr();
  assert.equal(elements['remote-qr'].hidden, false);
  assert.equal(elements['remote-qr'].innerHTML, '', 'failed Show must not reveal the old link QR');
  assert.equal(elements['remote-error'].textContent, 'Failed to load One-time Link QR code');
});

test('embedded Remote link recovers from a stale candidate validation failure', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  let linkAttempt = 0;
  const harness = makeRemoteQrHarness(index, {
    issueLink(url, options) {
      if (url === '/remote/status') {
        return Promise.resolve({
          local: true,
          remoteListening: true,
          enabled: true,
          baseUrl: 'https://10.0.0.2:7788',
          candidates: ['https://10.0.0.2:7788', 'https://10.0.0.3:7788']
        });
      }
      linkAttempt += 1;
      const body = JSON.parse(options.body);
      if (linkAttempt === 1) {
        const err = new Error('baseUrl must be one of the candidate origins');
        err.code = 'VALIDATION_FAILED';
        return Promise.reject(err);
      }
      return Promise.resolve({
        url: body.baseUrl + '/remote/connect?token=new',
        expiresAt: Date.now() + 60000
      });
    }
  });
  const { sandbox, elements, linkRequests, retryCalls } = harness;

  assert.equal(sandbox.remoteState.selectedBaseUrl, 'https://192.168.1.20:7788');
  await sandbox.issueRemoteLink(1);

  const links = linkRequests.filter((call) => call.url === '/remote/link');
  assert.equal(links.length, 2);
  assert.deepEqual(JSON.parse(links[0].options.body), { baseUrl: 'https://192.168.1.20:7788' });
  assert.equal(linkRequests.filter((call) => call.url === '/remote/status').length, 1);
  assert.deepEqual(JSON.parse(links[1].options.body), { baseUrl: 'https://10.0.0.2:7788' });
  assert.equal(sandbox.remoteState.selectedBaseUrl, 'https://10.0.0.2:7788');
  assert.equal(elements['remote-address'].value, 'https://10.0.0.2:7788');
  assert.deepEqual(
    elements['remote-address'].children.map((option) => option.value),
    ['https://10.0.0.2:7788', 'https://10.0.0.3:7788']
  );
  assert.equal(elements['remote-link-url'].value, 'https://10.0.0.2:7788/remote/connect?token=new');
  assert.equal(elements['remote-error'].hidden, true);
  assert.equal(elements['remote-error'].textContent, '');
  assert.equal(retryCalls.length, 0);
});

test('embedded Remote link recovery retries only once when the refreshed candidate still fails validation', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  let statusCalls = 0;
  let linkCalls = 0;
  const harness = makeRemoteQrHarness(index, {
    issueLink(url) {
      if (url === '/remote/status') {
        statusCalls += 1;
        if (statusCalls === 1) {
          return Promise.resolve({
            local: true,
            remoteListening: true,
            enabled: true,
            baseUrl: 'https://10.0.0.2:7788',
            candidates: ['https://10.0.0.2:7788']
          });
        }
        return Promise.resolve({ local: true, remoteListening: true, enabled: true, candidates: [] });
      }
      linkCalls += 1;
      const err = new Error(linkCalls === 1 ? 'first validation failure' : 'second validation failure');
      err.code = 'VALIDATION_FAILED';
      return Promise.reject(err);
    }
  });
  const { sandbox, elements, linkRequests, retryCalls } = harness;

  await sandbox.issueRemoteLink(1);

  const links = linkRequests.filter((call) => call.url === '/remote/link');
  assert.equal(links.length, 2);
  assert.equal(linkRequests.filter((call) => call.url === '/remote/status').length, 1, 'automatic recovery must not refresh twice in one attempt');
  assert.deepEqual(JSON.parse(links[1].options.body), { baseUrl: 'https://10.0.0.2:7788' });
  assert.equal(sandbox.remoteState.selectedBaseUrl, 'https://10.0.0.2:7788');
  assert.equal(retryCalls.length, 1);
  assert.equal(elements['remote-error'].hidden, false);
  assert.equal(elements['remote-error'].textContent, 'second validation failure');
});

test('embedded Remote link recovery keeps the error and retry schedule when refreshed status has no usable Remote access', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const scenarios = [
    { name: 'no candidates', status: { local: true, remoteListening: true, enabled: true, candidates: [] }, selectedBaseUrl: '' },
    { name: 'not listening', status: { local: true, remoteListening: false, enabled: true, candidates: ['https://10.0.0.2:7788'] }, selectedBaseUrl: 'https://10.0.0.2:7788' },
    { name: 'not enabled', status: { local: true, remoteListening: true, enabled: false, candidates: ['https://10.0.0.2:7788'] }, selectedBaseUrl: 'https://10.0.0.2:7788' }
  ];
  for (const scenario of scenarios) {
    const harness = makeRemoteQrHarness(index, {
      issueLink(url) {
        if (url === '/remote/status') {
          return Promise.resolve(scenario.status);
        }
        const err = new Error('baseUrl must be one of the candidate origins');
        err.code = 'VALIDATION_FAILED';
        return Promise.reject(err);
      }
    });
    const { sandbox, elements, linkRequests, retryCalls } = harness;
    await sandbox.issueRemoteLink(1);
    assert.equal(linkRequests.filter((call) => call.url === '/remote/link').length, 1, scenario.name + ': no immediate retry');
    assert.equal(linkRequests.filter((call) => call.url === '/remote/status').length, 1, scenario.name + ': status refreshed once');
    assert.equal(retryCalls.length, 1, scenario.name + ': existing retry delay scheduled');
    assert.equal(elements['remote-error'].hidden, false, scenario.name + ': error shown');
    assert.equal(elements['remote-error'].textContent, 'baseUrl must be one of the candidate origins', scenario.name);
    assert.deepEqual(sandbox.remoteState.status, scenario.status, scenario.name + ': status stored');
    assert.equal(
      sandbox.remoteState.selectedBaseUrl,
      scenario.selectedBaseUrl,
      scenario.name + ': selection follows refreshed candidates'
    );
  }
});

test('embedded Remote link recovery keeps the error and retry schedule when status refresh fails', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeRemoteQrHarness(index, {
    issueLink(url) {
      if (url === '/remote/status') {
        return Promise.reject(new Error('status unavailable'));
      }
      const err = new Error('baseUrl must be one of the candidate origins');
      err.code = 'VALIDATION_FAILED';
      return Promise.reject(err);
    }
  });
  const { sandbox, elements, linkRequests, retryCalls, warnings } = harness;

  await sandbox.issueRemoteLink(1);

  assert.equal(linkRequests.filter((call) => call.url === '/remote/link').length, 1);
  assert.equal(linkRequests.filter((call) => call.url === '/remote/status').length, 1);
  assert.equal(sandbox.remoteState.status, null);
  assert.equal(retryCalls.length, 1);
  assert.equal(elements['remote-error'].hidden, false);
  assert.equal(elements['remote-error'].textContent, 'baseUrl must be one of the candidate origins');
  assert.equal(warnings.length, 1);
  assert.equal(warnings[0][0], 'Failed to refresh Remote access status');
  assert.equal(warnings[0][1] && warnings[0][1].message, 'status unavailable');
});

test('remoteAutoRefreshDelay refreshes before expiry and immediately once inside the lead window', () => {
  assert.equal(logic.REMOTE_REFRESH_LEAD_MS, 5000);
  const expiresAt = 1700000120000;
  assert.equal(logic.remoteAutoRefreshDelay(expiresAt, expiresAt - 120000), 115000);
  assert.equal(logic.remoteAutoRefreshDelay(expiresAt, expiresAt - 5001), 1);
  assert.equal(logic.remoteAutoRefreshDelay(expiresAt, expiresAt - 5000), 0);
  assert.equal(logic.remoteAutoRefreshDelay(expiresAt, expiresAt + 1), 0);
  assert.equal(logic.remoteAutoRefreshDelay(null, 0), null);
  assert.equal(logic.remoteAutoRefreshDelay(undefined, 0), null);
});

test('remote countdown shows remaining time until link expiry', () => {
  assert.equal(logic.remoteRemainingSeconds(120000, 0), 120);
  assert.equal(logic.remoteRemainingSeconds(120000, 119001), 1);
  assert.equal(logic.remoteRemainingSeconds(120000, 120000), 0);
  assert.equal(logic.remoteRemainingSeconds(120000, 200000), 0);
  assert.equal(logic.remoteRemainingSeconds(null, 0), 0);
  assert.equal(logic.formatRemoteCountdown(120), '2:00');
  assert.equal(logic.formatRemoteCountdown(65), '1:05');
  assert.equal(logic.formatRemoteCountdown(0), '0:00');
  assert.equal(logic.formatRemoteCountdown(-3), '0:00');
});

test('remoteSignOutVisible shows Sign Out only for remote sessions', () => {
  assert.equal(logic.remoteSignOutVisible(null), false);
  assert.equal(logic.remoteSignOutVisible({}), false);
  assert.equal(logic.remoteSignOutVisible({ local: true }), false);
  assert.equal(logic.remoteSignOutVisible({ local: false }), true);
});

test('remoteSessionRows formats created, last seen, device and address in server order', () => {
  const rows = logic.remoteSessionRows({
    sessions: [
      { id: 's1', createdAt: 1700000000000, lastSeenAt: 1700000060000, userAgent: 'Phone A', remoteAddr: '192.168.1.50' },
      { id: 's2', createdAt: 1699990000000, lastSeenAt: 1699990060000, userAgent: '   ', remoteAddr: '' }
    ]
  });
  assert.deepEqual(rows, [
    {
      id: 's1',
      created: new Date(1700000000000).toLocaleString(),
      lastSeen: new Date(1700000060000).toLocaleString(),
      device: 'Phone A',
      address: '192.168.1.50'
    },
    {
      id: 's2',
      created: new Date(1699990000000).toLocaleString(),
      lastSeen: new Date(1699990060000).toLocaleString(),
      device: 'Unknown Device',
      address: 'Unknown Address'
    }
  ]);
  assert.deepEqual(logic.remoteSessionRows(null), []);
  assert.deepEqual(logic.remoteSessionRows({ sessions: [null, { userAgent: 'no id' }] }), []);
});

test('remoteRevokeConfirm names the session target and consequence', () => {
  const confirm = logic.remoteRevokeConfirm({ id: 's1', device: 'Phone A', address: '192.168.1.50' });
  assert.equal(confirm.title, 'Revoke Remote Session');
  assert.equal(confirm.okLabel, 'Revoke');
  assert.match(confirm.message, /Phone A/);
  assert.match(confirm.message, /192\.168\.1\.50/);
  assert.match(confirm.message, /loses access immediately/i);
});

test('remoteRevokeAllConfirm names the session count and consequence', () => {
  const many = logic.remoteRevokeAllConfirm(2);
  assert.equal(many.title, 'Revoke All Remote Sessions');
  assert.equal(many.okLabel, 'Revoke All');
  assert.match(many.message, /2 active Remote Sessions/);
  assert.match(many.message, /Every remote device loses access immediately/i);
  const one = logic.remoteRevokeAllConfirm(1);
  assert.match(one.message, /1 active Remote Session\b/);
  const none = logic.remoteRevokeAllConfirm(null);
  assert.match(none.message, /0 active Remote Sessions/);
});

test('remoteSignOutConfirm names revocation and lost access', () => {
  const confirm = logic.remoteSignOutConfirm();
  assert.equal(confirm.title, 'Sign Out');
  assert.equal(confirm.okLabel, 'Sign Out');
  assert.match(confirm.message, /Remote Session is revoked/i);
  assert.match(confirm.message, /loses access immediately/i);
});

test('remoteAuthTransition signs out on 401, sign-out and a 401 event-error probe only', () => {
  const active = { signedOut: false, showNotice: false, hideApp: false, closeEvents: false };
  const signedOut = { signedOut: true, showNotice: true, hideApp: true, closeEvents: true };
  assert.equal(logic.REMOTE_SIGNED_OUT_MESSAGE, 'Remote session ended. Scan a new QR code from the local Ticketbox app.');
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: false }, { type: 'request', status: 401 }), signedOut);
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: false }, { type: 'sign-out' }), signedOut);
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: false }, { type: 'event-error-probe', status: 401 }), signedOut);
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: false }, { type: 'request', status: 200 }), active);
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: false }, { type: 'request', status: 403 }), active);
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: false }, { type: 'event-error-probe', status: 200 }), active);
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: false }, { type: 'event-error-probe', status: null }), active);
  assert.deepEqual(logic.remoteAuthTransition({ signedOut: true }, { type: 'event-error-probe', status: null }), signedOut);
});

test('embedded page carries the themed signed-out notice and probes the event stream on error', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /id="signed-out-notice"[^>]*\bhidden\b/);
  assert.match(index, /Remote session ended\. Scan a new QR code from the local Ticketbox app\./);
  assert.match(index, /\.signed-out-notice\s*\{[^}]*var\(--surface\)/);
  assert.match(index, /function applyRemoteAuthEvent\(event\)/);
  assert.match(index, /function probeRemoteSessionAfterEventError\(\) \{[\s\S]*?fetch\('\/remote\/status'/);
  assert.match(index, /ticketEvents\.addEventListener\('error', probeRemoteSessionAfterEventError\)/);
});

test('agentChatView maps session status, unread, linked tickets and remove visibility', () => {
  assert.equal(logic.TAB_AGENTS, 'agents');
  const attached = logic.agentChatView({
    sessionId: 'ses_a',
    sessionName: 'Session A',
    agent: 'opencode',
    unread: true,
    attachedTicketIds: ['t1', 't2', 't1'],
    attachedTickets: [
      { id: 't1', title: 'First Ticket', home: 'home-a' },
      { id: 't2', title: 'Second Ticket', home: 'home-b' }
    ],
    running: true,
    sessionStatus: 'working',
    sessionStatusLabel: 'Working',
    createdAt: 1700000000000
  });
  assert.equal(attached.sessionId, 'ses_a');
  assert.equal(attached.sessionName, 'Session A');
  assert.equal(attached.agent, 'opencode');
  assert.equal(attached.unread, true);
  assert.deepEqual(attached.unreadDot, { visible: true });
  assert.equal('unreadLabel' in attached, false);
  assert.deepEqual(attached.attachedTicketIds, ['t1', 't2']);
  assert.equal(attached.attachedCount, 2);
  assert.equal(attached.attachedLabel, '2 tickets');
  assert.equal(attached.home, 'home-a, home-b');
  assert.equal(attached.attachedTickets, 'First Ticket, Second Ticket');
  assert.equal(attached.running, true);
  assert.equal(attached.stateLabel, 'Working');
  assert.equal(attached.status.kind, 'pill');
  assert.equal(attached.status.tone, 'working');
  assert.equal(attached.status.label, 'Working');
  assert.equal(attached.removeVisible, false);

  const detached = logic.agentChatView({
    sessionId: 'ses_b',
    agent: '',
    unread: false,
    attachedTicketIds: [],
    attachedTickets: [],
    running: false,
    sessionStatus: '',
    sessionStatusLabel: '',
    createdAt: 1700000000000
  });
  assert.equal(detached.sessionName, 'ses_b');
  assert.equal(detached.agent, 'opencode');
  assert.equal(detached.unread, false);
  assert.deepEqual(detached.unreadDot, { visible: false });
  assert.equal('unreadLabel' in detached, false);
  assert.equal(detached.attachedCount, 0);
  assert.equal(detached.attachedLabel, '0 tickets');
  assert.equal(detached.attachedTickets, '');
  assert.equal(detached.home, '');
  assert.equal(detached.running, false);
  assert.equal(detached.stateLabel, 'Not Running');
  assert.equal(detached.status, null);
  assert.equal(detached.removeVisible, true);

  const runningUnknown = logic.agentChatView({
    sessionId: 'ses_c',
    agent: 'opencode',
    unread: false,
    attachedTicketIds: ['t3'],
    attachedTickets: [{ id: 't3', title: 'Third Ticket', home: 'home-c' }],
    running: true,
    sessionStatus: ''
  });
  assert.equal(runningUnknown.stateLabel, 'Running');
  assert.equal(runningUnknown.attachedLabel, '1 ticket');
  assert.equal(runningUnknown.attachedTickets, 'Third Ticket');
  assert.equal(runningUnknown.home, 'home-c');
  assert.equal(runningUnknown.removeVisible, false);

  assert.equal(logic.agentChatView(null), null);
  assert.equal(logic.agentChatView({ sessionId: '' }), null);
});

test('agentChatView unread dot follows only a true unread boolean and has no text label', () => {
  const unread = logic.agentChatView({ sessionId: 'ses_a', unread: true });
  assert.deepEqual(unread.unreadDot, { visible: true });
  assert.equal('unreadLabel' in unread, false);
  assert.equal(Object.values(unread).some((value) => value === 'Unread'), false);

  const read = logic.agentChatView({ sessionId: 'ses_b', unread: false });
  assert.deepEqual(read.unreadDot, { visible: false });

  const missing = logic.agentChatView({ sessionId: 'ses_c' });
  assert.deepEqual(missing.unreadDot, { visible: false });

  const stringUnread = logic.agentChatView({ sessionId: 'ses_d', unread: 'true' });
  assert.deepEqual(stringUnread.unreadDot, { visible: false });
});

test('agentChatView displays session names, distinct ticket homes and comma-separated ticket titles', () => {
  const view = logic.agentChatView({
    sessionId: 'ses_a',
    sessionName: '  Fix login  ',
    attachedTicketIds: ['t1', 't2', 't3', 't4'],
    attachedTickets: [
      { id: 't1', title: 'First Ticket', home: 'home-a' },
      { id: 't2', title: 'Second Ticket', home: 'home-b' },
      { id: 't3', title: 'Third Ticket', home: 'home-a' },
      { id: 't4', title: '', home: 'home-c' }
    ],
    running: true,
    canCloseTmux: true
  });
  assert.equal(view.sessionName, 'Fix login');
  assert.equal(view.home, 'home-a, home-b, home-c');
  assert.equal(view.attachedTickets, 'First Ticket, Second Ticket, Third Ticket');
  assert.equal(view.attachedCount, 4);

  const fallback = logic.agentChatView({ sessionId: 'ses_b', sessionName: '   ', attachedTicketIds: [], attachedTickets: [] });
  assert.equal(fallback.sessionName, 'ses_b');
  assert.equal(fallback.home, '');
  assert.equal(fallback.attachedTickets, '');

  const noDetails = logic.agentChatView({ sessionId: 'ses_c', attachedTicketIds: ['t1', 't2'] });
  assert.equal(noDetails.attachedTickets, '');
  assert.equal(noDetails.home, '');
  assert.equal(noDetails.attachedCount, 2);
});

test('agentChatHeaderHome shows distinct attached-ticket homes from the list or opened entry and hides without one', () => {
  const page = {
    chats: [{
      sessionId: 'ses_a',
      attachedTickets: [
        { id: 't1', title: 'One', home: ' home-a ' },
        { id: 't2', title: 'Two', home: 'home-b' },
        { id: 't3', title: 'Three', home: 'home-a' }
      ]
    }]
  };
  assert.equal(logic.agentChatHeaderHome('ses_a', page, null), 'home-a, home-b');
  assert.equal(
    logic.agentChatHeaderHome('ses_a', { chats: [] }, {
      sessionId: 'ses_a',
      attachedTickets: [{ id: 't1', home: 'home-c' }]
    }),
    'home-c'
  );
  assert.equal(
    logic.agentChatHeaderHome('ses_a', { chats: [] }, {
      sessionId: 'ses_a',
      attachedTickets: [{ id: 't1', home: '   ' }]
    }),
    ''
  );
  assert.equal(logic.agentChatHeaderHome('ses_a', null, null), '');
  assert.equal(logic.agentChatHeaderHome('ses_a', page, { sessionId: 'ses_b', attachedTickets: [{ home: 'home-z' }] }), 'home-a, home-b');
  assert.equal(logic.agentChatHeaderHome('   ', page, null), '');
});

test('agentChatSubagentBadgeView shows positive counts with singular and plural accessible wording', () => {
  assert.deepEqual(logic.agentChatSubagentBadgeView(1), {
    text: '1',
    tooltip: '1 subagent running',
    accessibleLabel: '1 subagent running'
  });
  assert.deepEqual(logic.agentChatSubagentBadgeView(3), {
    text: '3',
    tooltip: '3 subagents running',
    accessibleLabel: '3 subagents running'
  });
});

test('agentChatView exposes the running Subagent badge only for running chats with positive counts', () => {
  assert.equal(logic.agentChatSubagentBadgeView(0), null);
  assert.equal(logic.agentChatSubagentBadgeView(-1), null);
  assert.equal(logic.agentChatSubagentBadgeView(undefined), null);
  assert.equal(logic.agentChatSubagentBadgeView(null), null);
  assert.equal(logic.agentChatSubagentBadgeView('2'), null);
  assert.equal(logic.agentChatSubagentBadgeView(1.5), null);

  const running = logic.agentChatView({ sessionId: 'ses_a', running: true, runningSubagentCount: 2 });
  assert.deepEqual(running.subagentBadge, logic.agentChatSubagentBadgeView(2));
  assert.equal(running.subagentBadge.accessibleLabel, '2 subagents running');

  const quiet = logic.agentChatView({ sessionId: 'ses_a', running: true, runningSubagentCount: 0 });
  assert.equal(quiet.subagentBadge, null);
  const nonRunning = logic.agentChatView({ sessionId: 'ses_a', running: false, runningSubagentCount: 2 });
  assert.equal(nonRunning.subagentBadge, null);
  const missing = logic.agentChatView({ sessionId: 'ses_a', running: true });
  assert.equal(missing.subagentBadge, null);
});

test('agentChatHeaderSubagentBadge prefers a matching opened entry over the list row and falls back when absent or different', () => {
  const page = { chats: [{ sessionId: 'ses_a', running: true, runningSubagentCount: 2 }] };
  const opened = { sessionId: 'ses_a', running: true, runningSubagentCount: 1 };
  assert.deepEqual(logic.agentChatHeaderSubagentBadge('ses_a', page, opened), logic.agentChatSubagentBadgeView(1));
  assert.deepEqual(logic.agentChatHeaderSubagentBadge(' ses_a ', page, opened), logic.agentChatSubagentBadgeView(1));
  assert.deepEqual(logic.agentChatHeaderSubagentBadge('ses_a', page, null), logic.agentChatSubagentBadgeView(2));
  assert.deepEqual(
    logic.agentChatHeaderSubagentBadge('ses_a', page, { sessionId: 'ses_b', running: true, runningSubagentCount: 9 }),
    logic.agentChatSubagentBadgeView(2)
  );
  assert.equal(
    logic.agentChatHeaderSubagentBadge('ses_a', page, { sessionId: 'ses_a', running: true, runningSubagentCount: 0 }),
    null
  );
  assert.equal(
    logic.agentChatHeaderSubagentBadge('ses_a', page, { sessionId: 'ses_a', running: false, runningSubagentCount: 3 }),
    null
  );
  assert.equal(logic.agentChatHeaderSubagentBadge('ses_a', { chats: [] }, null), null);
  assert.equal(logic.agentChatHeaderSubagentBadge('   ', page, opened), null);
});

test('agentChatListView normalizes chat rows and filters invalid entries', () => {
  const views = logic.agentChatListView({
    chats: [
      null,
      { sessionId: 'ses_a', agent: 'opencode', attachedTicketIds: ['t1'], running: true, sessionStatus: 'idle' },
      { sessionId: '' },
      { sessionId: 'ses_b', attachedTicketIds: [] }
    ]
  });
  assert.equal(views.length, 2);
  assert.equal(views[0].sessionId, 'ses_a');
  assert.equal(views[0].running, true);
  assert.equal(views[1].sessionId, 'ses_b');
  assert.equal(views[1].removeVisible, true);
  assert.deepEqual(logic.agentChatListView(null), []);
  assert.deepEqual(logic.agentChatListView({ chats: null }), []);
});

test('agentChatListView preserves server order without client-side sorting', () => {
  const views = logic.agentChatListView({
    chats: [
      { sessionId: 'ses_plain_detached', attachedTicketIds: [], running: false, unread: false },
      { sessionId: 'ses_attached_waiting', attachedTicketIds: ['t1'], running: true, sessionStatus: 'waiting', unread: true }
    ]
  });
  assert.deepEqual(views.map((view) => view.sessionId), ['ses_plain_detached', 'ses_attached_waiting']);
});

test('agentChatRemoveConfirm names the chat and opencode session consequence', () => {
  const confirm = logic.agentChatRemoveConfirm('ses_a');
  assert.equal(confirm.title, 'Remove Agent Chat');
  assert.equal(confirm.okLabel, 'Remove');
  assert.match(confirm.message, /"ses_a"/);
  assert.match(confirm.message, /opencode session stays untouched/i);
});

test('agentChatView exposes canCloseTmux from the server without requiring running', () => {
  const closable = logic.agentChatView({
    sessionId: 'ses_a',
    running: true,
    canCloseTmux: true,
    attachedTicketIds: ['t1']
  });
  assert.equal(closable.running, true);
  assert.equal(closable.canCloseTmux, true);

  const runningUnclosable = logic.agentChatView({
    sessionId: 'ses_b',
    running: true,
    canCloseTmux: false,
    attachedTicketIds: ['t1']
  });
  assert.equal(runningUnclosable.running, true);
  assert.equal(runningUnclosable.canCloseTmux, false);

  const stopped = logic.agentChatView({
    sessionId: 'ses_c',
    running: false,
    canCloseTmux: true,
    attachedTicketIds: ['t1']
  });
  assert.equal(stopped.running, false);
  assert.equal(stopped.canCloseTmux, true);
});

test('agentChatCloseTmuxState shows the row action for attached chats with running or closable tmux and disables when pending or unclosable', () => {
  const attached = { sessionId: 'ses_a', running: true, canCloseTmux: true, attachedTicketIds: ['t1'] };
  assert.deepEqual(logic.agentChatCloseTmuxState(attached, false), {
    visible: true,
    disabled: false
  });
  assert.deepEqual(logic.agentChatCloseTmuxState(attached, true), {
    visible: true,
    disabled: true
  });
  assert.deepEqual(logic.agentChatCloseTmuxState({ sessionId: 'ses_a', running: true, canCloseTmux: false, attachedTicketIds: ['t1'] }, false), {
    visible: true,
    disabled: true
  });
  assert.deepEqual(logic.agentChatCloseTmuxState({ sessionId: 'ses_a', running: true, canCloseTmux: true, attachedTicketIds: [] }, false), {
    visible: false,
    disabled: true
  });
  assert.deepEqual(logic.agentChatCloseTmuxState({ sessionId: 'ses_a', running: false, canCloseTmux: true, attachedTicketIds: ['t1'] }, false), {
    visible: true,
    disabled: false
  });
  assert.deepEqual(logic.agentChatCloseTmuxState({ sessionId: 'ses_a', running: false, canCloseTmux: false, attachedTicketIds: ['t1'] }, false), {
    visible: false,
    disabled: true
  });
  assert.deepEqual(logic.agentChatCloseTmuxState(null, false), {
    visible: false,
    disabled: true
  });
});

test('agentRowMenu exposes only applicable Close Tmux and Remove items and disables pending ones', () => {
  const attached = { sessionId: 'ses_a', running: true, canCloseTmux: true, attachedTicketIds: ['t1'] };
  assert.deepEqual(logic.agentRowMenu(attached, false, false), {
    visible: true,
    closeTmux: { visible: true, disabled: false },
    remove: { visible: false, disabled: true }
  });
  assert.deepEqual(logic.agentRowMenu(attached, true, false), {
    visible: true,
    closeTmux: { visible: true, disabled: true },
    remove: { visible: false, disabled: true }
  });
  assert.deepEqual(logic.agentRowMenu({ sessionId: 'ses_a', running: true, canCloseTmux: false, attachedTicketIds: ['t1'] }, false, false), {
    visible: true,
    closeTmux: { visible: true, disabled: true },
    remove: { visible: false, disabled: true }
  });

  assert.deepEqual(logic.agentRowMenu({ sessionId: 'ses_a', running: false, canCloseTmux: true, attachedTicketIds: ['t1'] }, false, false), {
    visible: true,
    closeTmux: { visible: true, disabled: false },
    remove: { visible: false, disabled: true }
  });
  assert.deepEqual(logic.agentRowMenu({ sessionId: 'ses_a', running: false, canCloseTmux: false, attachedTicketIds: ['t1'] }, false, false), {
    visible: false,
    closeTmux: { visible: false, disabled: true },
    remove: { visible: false, disabled: true }
  });

  const detached = { sessionId: 'ses_b', running: false, canCloseTmux: true, attachedTicketIds: [] };
  assert.deepEqual(logic.agentRowMenu(detached, false, false), {
    visible: true,
    closeTmux: { visible: false, disabled: true },
    remove: { visible: true, disabled: false }
  });
  assert.deepEqual(logic.agentRowMenu(detached, false, true), {
    visible: true,
    closeTmux: { visible: false, disabled: true },
    remove: { visible: true, disabled: true }
  });
  assert.deepEqual(logic.agentRowMenu({ sessionId: 'ses_c', running: true, canCloseTmux: true, attachedTicketIds: [] }, false, false), {
    visible: true,
    closeTmux: { visible: false, disabled: true },
    remove: { visible: true, disabled: false }
  });

  assert.deepEqual(logic.agentRowMenu({ sessionId: 'ses_d', running: false, canCloseTmux: false, attachedTicketIds: ['t1'] }, false, false), {
    visible: false,
    closeTmux: { visible: false, disabled: true },
    remove: { visible: false, disabled: true }
  });
  assert.deepEqual(logic.agentRowMenu(null, false, false), {
    visible: false,
    closeTmux: { visible: false, disabled: true },
    remove: { visible: false, disabled: true }
  });
});

test('headerRefreshVisible is true on every tab except Remote', () => {
  assert.equal(logic.headerRefreshVisible(logic.TAB_TICKETS), true);
  assert.equal(logic.headerRefreshVisible(logic.TAB_DELETED), true);
  assert.equal(logic.headerRefreshVisible(logic.TAB_HOMES), true);
  assert.equal(logic.headerRefreshVisible(logic.TAB_AGENTS), true);
  assert.equal(logic.headerRefreshVisible(logic.TAB_REMOTE), false);
});

test('agentChatCloseTmuxConfirm names the displayed session name and the consequence', () => {
  const confirm = logic.agentChatCloseTmuxConfirm('Fix Login Bug');
  assert.equal(confirm.title, 'Close Tmux Window');
  assert.equal(confirm.okLabel, 'Close Tmux');
  assert.equal(confirm.message, 'Close the tmux window for Agent Chat "Fix Login Bug"? The agent stops.');
});

test('agentChatCloseTmuxErrorMessage returns server messages with a fallback', () => {
  assert.equal(logic.agentChatCloseTmuxErrorMessage({ message: 'Agent is not running' }), 'Agent is not running');
  assert.equal(logic.agentChatCloseTmuxErrorMessage(null), 'Close Tmux failed');
});

test('agentChatAttachState shows Attach only for not running chats and disables while pending', () => {
  const stopped = { sessionId: 'ses_a', running: false };
  assert.deepEqual(logic.agentChatAttachState(stopped, false), {
    visible: true,
    disabled: false
  });
  assert.deepEqual(logic.agentChatAttachState({ sessionId: 'ses_a', running: false, attachedTicketIds: ['t1'] }, false), {
    visible: true,
    disabled: false
  });
  assert.deepEqual(logic.agentChatAttachState({ sessionId: 'ses_a', running: false, attachedTicketIds: [], homeAttached: false }, false), {
    visible: true,
    disabled: false
  });
  assert.deepEqual(logic.agentChatAttachState(stopped, true), {
    visible: true,
    disabled: true
  });
  assert.deepEqual(logic.agentChatAttachState({ sessionId: 'ses_a', running: true }, false), {
    visible: false,
    disabled: true
  });
  assert.deepEqual(logic.agentChatAttachState({ sessionId: 'ses_a', running: true }, true), {
    visible: false,
    disabled: true
  });
  assert.deepEqual(logic.agentChatAttachState({ sessionId: 'ses_a' }, false), {
    visible: true,
    disabled: false
  });
  assert.deepEqual(logic.agentChatAttachState(null, false), {
    visible: false,
    disabled: true
  });
  assert.deepEqual(logic.agentChatAttachState({ sessionId: '' }, false), {
    visible: false,
    disabled: true
  });
});

test('agentChatAttachErrorMessage returns server messages without trimming and a fallback', () => {
  assert.equal(logic.agentChatAttachErrorMessage({ message: 'No active Home Option matches Home "x"' }), 'No active Home Option matches Home "x"');
  assert.equal(logic.agentChatAttachErrorMessage({ message: '  Agent Chat ses_a already exists  ' }), '  Agent Chat ses_a already exists  ');
  assert.equal(logic.agentChatAttachErrorMessage({ message: '' }), 'Attach failed');
  assert.equal(logic.agentChatAttachErrorMessage(null), 'Attach failed');
});

test('unknownSessionsUrl and unknownSessionsData provide the endpoint and safe session list', () => {
  assert.equal(logic.unknownSessionsUrl(), '/ticket/agent-chats/unknown');
  assert.deepEqual(logic.unknownSessionsData(null), []);
  assert.deepEqual(logic.unknownSessionsData({}), []);
  assert.deepEqual(logic.unknownSessionsData({ sessions: 'bad' }), []);
  const sessions = [{ sessionId: 'ses_a' }, null, 'bad', { sessionId: 'ses_b' }];
  assert.deepEqual(logic.unknownSessionsData({ sessions }), [{ sessionId: 'ses_a' }, { sessionId: 'ses_b' }]);
});

test('unknownSessionView trims the title, falls back to session id and uses the server status label with raw fallback', () => {
  assert.deepEqual(logic.unknownSessionView({
    sessionId: '  ses_a  ',
    title: '  Fix Login  ',
    directory: '  /repo/a  ',
    status: 'waiting',
    statusLabel: 'Waiting'
  }), {
    sessionId: 'ses_a',
    title: 'Fix Login',
    directory: '/repo/a',
    status: 'waiting',
    statusLabel: 'Waiting',
    statusView: {
      kind: 'pill',
      value: 'waiting',
      label: 'Waiting',
      tone: 'waiting',
      icon: 'alert',
      glyph: '!',
      accessibleLabel: 'Waiting',
      tooltip: 'Waiting'
    }
  });
  const customLabel = logic.unknownSessionView({ sessionId: 'ses_custom', status: 'waiting', statusLabel: '  Awaiting You  ' });
  assert.equal(customLabel.statusLabel, 'Awaiting You');
  assert.equal(customLabel.statusView.label, 'Awaiting You');
  const fallback = logic.unknownSessionView({
    sessionId: 'ses_blank',
    title: '   ',
    directory: '/repo/b',
    status: 'working',
    statusLabel: ''
  });
  assert.equal(fallback.title, 'ses_blank');
  assert.equal(fallback.statusLabel, 'working');
  assert.equal(fallback.statusView.label, 'working');
  assert.equal(fallback.statusView.tone, 'working');
  const noLabel = logic.unknownSessionView({ sessionId: 'ses_c', status: 'error' });
  assert.equal(noLabel.statusLabel, 'error');
  assert.equal(logic.sessionStatusLabel, undefined);
  const empty = logic.unknownSessionView({ sessionId: 'ses_d', status: '', statusLabel: '' });
  assert.equal(empty.status, '');
  assert.equal(empty.statusLabel, '');
  assert.equal(empty.statusView, null);
  assert.equal(logic.unknownSessionView(null), null);
  assert.equal(logic.unknownSessionView({ sessionId: '   ' }), null);
});

test('unknownSessionListView keeps only valid rows in server order', () => {
  const views = logic.unknownSessionListView({
    sessions: [
      { sessionId: 'ses_first', title: 'First', directory: '/a', status: 'idle', statusLabel: 'Idle' },
      { sessionId: '', title: 'Blank', directory: '/b' },
      null,
      { sessionId: 'ses_second', title: '', directory: '/c', status: 'waiting', statusLabel: 'Waiting' }
    ]
  });
  assert.deepEqual(views.map((view) => view.sessionId), ['ses_first', 'ses_second']);
  assert.equal(views[1].title, 'ses_second');
  assert.deepEqual(logic.unknownSessionListView(null), []);
  assert.deepEqual(logic.unknownSessionListView({ sessions: [] }), []);
});

test('unknownSessionsDialogView maps loading, empty, error and row states', () => {
  assert.deepEqual(logic.unknownSessionsDialogView({ loading: true, error: 'ignored', sessions: [{ sessionId: 'ses_a' }] }), {
    loading: true,
    error: '',
    errorVisible: false,
    retryVisible: false,
    emptyVisible: false,
    rows: []
  });
  assert.deepEqual(logic.unknownSessionsDialogView({ loading: false, error: '', sessions: [] }), {
    loading: false,
    error: '',
    errorVisible: false,
    retryVisible: false,
    emptyVisible: true,
    rows: []
  });
  const errorView = logic.unknownSessionsDialogView({
    loading: false,
    error: 'OpenCode service is offline. Retry when the service is running.',
    sessions: [{ sessionId: 'ses_a' }]
  });
  assert.equal(errorView.loading, false);
  assert.equal(errorView.errorVisible, true);
  assert.equal(errorView.retryVisible, true);
  assert.equal(errorView.emptyVisible, false);
  assert.deepEqual(errorView.rows, []);
  const rowsView = logic.unknownSessionsDialogView({
    loading: false,
    error: '',
    sessions: [
      { sessionId: 'ses_a', title: 'A', directory: '/a', status: 'idle', statusLabel: 'Idle' },
      null
    ]
  });
  assert.equal(rowsView.emptyVisible, false);
  assert.equal(rowsView.errorVisible, false);
  assert.equal(rowsView.rows.length, 1);
  assert.equal(rowsView.rows[0].sessionId, 'ses_a');
  assert.deepEqual(logic.unknownSessionsDialogView(null), {
    loading: false,
    error: '',
    errorVisible: false,
    retryVisible: false,
    emptyVisible: true,
    rows: []
  });
});

test('unknownSessionsErrorMessage maps unavailable service and falls back', () => {
  assert.equal(
    logic.unknownSessionsErrorMessage({ code: 'AGENT_SERVICE_UNAVAILABLE', message: 'OpenCode service is unavailable' }),
    'OpenCode service is offline. Retry when the service is running.'
  );
  assert.equal(logic.unknownSessionsErrorMessage({ message: 'Failed to list OpenCode sessions' }), 'Failed to list OpenCode sessions');
  assert.equal(logic.unknownSessionsErrorMessage(null), 'Failed to load unknown sessions.');
});

test('Discover icon button lives in the header action cluster after Theme and before Sign Out and opens the Discover Sessions dialog', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');

  assert.equal(index.includes('agents-toolbar'), false, 'separate Agents toolbar row must not exist');

  const header = index.match(/<header class="main-header">([\s\S]*?)<\/header>/);
  assert.ok(header, 'missing main-header top bar');
  assert.match(
    header[1],
    /class="main-actions"[\s\S]*id="refresh"[\s\S]*id="theme-toggle"[\s\S]*id="agents-discover"[\s\S]*id="remote-sign-out"[\s\S]*<\/div>/,
    'Discover must sit after Theme and before Sign Out in the header action cluster'
  );
  const discover = header[1].match(/<button\b[^>]*\bid="agents-discover"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(discover, 'missing Discover button in header action cluster');
  assert.match(discover[0], /\btype="button"/);
  assert.match(discover[0], /\bhidden\b/);
  assert.match(discover[0], /aria-label="Discover Sessions"/);
  assert.match(discover[0], /title="Discover Sessions"/);
  assert.equal(/copy-icon-button/.test(discover[0]), false, 'Discover must not use the filter icon-button class');
  assert.equal(discover[1].replace(/<[^>]*>/g, '').trim(), '', 'Discover must be icon-only');
  const svg = discover[1].match(/<svg\b([^>]*)>([\s\S]*?)<\/svg>/);
  assert.ok(svg, 'Discover must use an inline SVG icon');
  assert.match(svg[1], /width="16"/);
  assert.match(svg[1], /height="16"/);
  assert.match(svg[1], /stroke="currentColor"/);
  assert.match(svg[1], /aria-hidden="true"/);
  assert.match(svg[1], /focusable="false"/);
  assert.ok((svg[2].match(/<circle\b/g) || []).length >= 2, 'radar icon must show concentric circles');
  assert.match(svg[2], /<line\b/, 'radar icon must show a sweep line');
  assert.match(desktopCss(index), /#home-option-add,\s*#remote-sessions-refresh\s*\{\s*margin-left:\s*auto;\s*\}/);
  assert.equal(/#home-option-add,\s*#remote-sessions-refresh,\s*#agents-discover/.test(desktopCss(index)), false, 'Discover must not keep the filter-row auto-margin rule');
  assert.match(
    index,
    /function renderTab\(\) \{[\s\S]*?var agents = state\.tab === TicketboxTicketLogic\.TAB_AGENTS;[\s\S]*?byId\('agents-discover'\)\.hidden = !agents;[\s\S]*?\}/
  );

  const agentsView = index.match(/<section id="agents-view"[^>]*>[\s\S]*?<\/section>/)[0];
  const row = agentsView.match(/<div class="filters agents-filters">([\s\S]*?)<\/div>/);
  assert.ok(row, 'missing Agents filter row');
  assert.equal(row[1].includes('id="agents-discover"'), false, 'Discover must not sit in the Agents filter row');
  assert.match(row[1], /id="agents-filter-home"/);
  assert.match(row[1], /id="agents-filter-reset"/);
  assert.equal((row[1].match(/<button\b/g) || []).length, 1, 'Agents filter row must hold only the Home filter and reset');

  const dialog = index.match(/<dialog id="discover-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing discover-dialog markup');
  assert.match(dialog[1], /<h2>Discover Sessions<\/h2>/);
  assert.match(dialog[1], /id="discover-loading"/);
  assert.match(dialog[1], /id="discover-empty"/);
  assert.match(dialog[1], /id="discover-error"/);
  assert.match(dialog[1], /<button id="discover-retry"[^>]*type="button"[^>]*hidden[^>]*>Retry<\/button>/);
  assert.match(dialog[1], /id="discover-sessions"/);
  assert.match(dialog[1], /<button id="discover-close"[^>]*type="button"[^>]*>Close<\/button>/);

  assert.match(index, /var discoverState = \{ loading: false, error: '', sessions: \[\] \};/);
  assert.match(index, /var discoverSeq = 0;/);

  const renderStart = index.indexOf('function renderDiscoverDialog() {');
  const renderEnd = index.indexOf('\n  function ', renderStart + 1);
  assert.ok(renderStart !== -1 && renderEnd !== -1, 'missing renderDiscoverDialog');
  const renderBody = index.slice(renderStart, renderEnd);
  assert.match(renderBody, /TicketboxTicketLogic\.unknownSessionsDialogView\(discoverState\)/);
  assert.match(renderBody, /byId\('discover-loading'\)\.hidden = !view\.loading;/);
  assert.match(renderBody, /byId\('discover-empty'\)\.hidden = !view\.emptyVisible;/);
  assert.match(renderBody, /byId\('discover-error-row'\)\.hidden = !view\.errorVisible;/);
  assert.match(renderBody, /byId\('discover-retry'\)\.hidden = !view\.retryVisible;/);
  assert.match(renderBody, /showError\('discover-error', view\.error\);/);
  assert.match(renderBody, /view\.rows\.forEach/);
  assert.match(renderBody, /row\.title/);
  assert.match(renderBody, /row\.sessionId/);
  assert.match(renderBody, /row\.directory/);
  assert.match(renderBody, /row\.statusView/);

  const openStart = index.indexOf('function openDiscoverDialog() {');
  const openEnd = index.indexOf('\n  function ', openStart + 1);
  assert.ok(openStart !== -1 && openEnd !== -1, 'missing openDiscoverDialog');
  const openBody = index.slice(openStart, openEnd);
  assert.match(openBody, /showDialog\(byId\('discover-dialog'\)\);/);
  assert.match(openBody, /loadUnknownSessions\(\);/);

  const loadStart = index.indexOf('async function loadUnknownSessions() {');
  const loadEnd = index.indexOf('\n  function ', loadStart + 1);
  assert.ok(loadStart !== -1 && loadEnd !== -1, 'missing loadUnknownSessions');
  const loadBody = index.slice(loadStart, loadEnd);
  assert.match(loadBody, /requestData\(TicketboxTicketLogic\.unknownSessionsUrl\(\)\)/);
  assert.match(loadBody, /TicketboxTicketLogic\.unknownSessionsData\(data\)/);
  assert.match(loadBody, /TicketboxTicketLogic\.unknownSessionsErrorMessage\(err\)/);
  assert.equal(loadBody.includes('postJson'), false, 'discovery must not write');

  const closeStart = index.indexOf('function closeDiscoverDialog() {');
  const closeEnd = index.indexOf('\n  function ', closeStart + 1);
  assert.ok(closeStart !== -1 && closeEnd !== -1, 'missing closeDiscoverDialog');
  const closeBody = index.slice(closeStart, closeEnd);
  assert.match(closeBody, /closeDialogElement\(byId\('discover-dialog'\)\);/);
  assert.equal(closeBody.includes('requestData'), false);
  assert.equal(closeBody.includes('postJson'), false);

  assert.match(index, /byId\('agents-discover'\)\.addEventListener\('click', openDiscoverDialog\);/);
  assert.match(index, /byId\('discover-close'\)\.addEventListener\('click', closeDiscoverDialog\);/);
  assert.match(index, /byId\('discover-retry'\)\.addEventListener\('click', loadUnknownSessions\);/);
  assert.match(index, /bindBackdropClose\('discover-dialog', closeDiscoverDialog\);/);
});

test('Discover Sessions dialog rows stack title, session id and full wrapping path with right-aligned Attach', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const css = desktopCss(index);

  const rowRule = css.match(/\n  \.discover-session-row\s*\{([^}]*)\}/);
  assert.ok(rowRule, 'missing .discover-session-row rule');
  assert.match(rowRule[1], /display:\s*flex/);
  assert.match(rowRule[1], /flex-direction:\s*row/);
  assert.match(rowRule[1], /align-items:\s*center/);
  assert.match(rowRule[1], /padding:\s*8px 12px/);
  assert.match(rowRule[1], /gap:\s*12px/);
  assert.match(rowRule[1], /min-width:\s*0/);

  const mainRule = css.match(/\.discover-session-main\s*\{([^}]*)\}/);
  assert.ok(mainRule, 'missing .discover-session-main rule');
  assert.match(mainRule[1], /flex:\s*1/);
  assert.match(mainRule[1], /min-width:\s*0/);
  assert.match(mainRule[1], /flex-direction:\s*column/);

  const titleLineRule = css.match(/\.discover-session-title-line\s*\{([^}]*)\}/);
  assert.ok(titleLineRule, 'missing .discover-session-title-line rule');
  assert.match(titleLineRule[1], /display:\s*flex/);
  assert.match(titleLineRule[1], /align-items:\s*center/);
  assert.match(titleLineRule[1], /min-width:\s*0/);

  const titleRule = css.match(/\.discover-session-title\s*\{([^}]*)\}/);
  assert.ok(titleRule, 'missing .discover-session-title rule');
  assert.match(titleRule[1], /font-weight:\s*600/);
  assert.match(titleRule[1], /white-space:\s*nowrap/);
  assert.match(titleRule[1], /overflow:\s*hidden/);
  assert.match(titleRule[1], /text-overflow:\s*ellipsis/);
  assert.match(titleRule[1], /min-width:\s*0/);

  assert.equal(/\.discover-session-meta\b/.test(css), false, 'id and directory must not share a side-by-side meta wrapper');

  const idRule = css.match(/\.discover-session-id\s*\{([^}]*)\}/);
  assert.ok(idRule, 'missing .discover-session-id rule');
  assert.match(idRule[1], /font-family:[^;]*monospace/);
  assert.match(idRule[1], /white-space:\s*nowrap/);
  assert.match(idRule[1], /color:\s*var\(--text-muted\)/);
  assert.match(idRule[1], /flex:\s*(?:0\s+0\s+auto|none)/);
  assert.doesNotMatch(idRule[1], /text-overflow:\s*ellipsis/);
  assert.doesNotMatch(idRule[1], /overflow:\s*hidden/);

  const dirRule = css.match(/\.discover-session-directory\s*\{([^}]*)\}/);
  assert.ok(dirRule, 'missing .discover-session-directory rule');
  assert.match(dirRule[1], /min-width:\s*0/);
  assert.match(dirRule[1], /white-space:\s*normal/);
  assert.match(dirRule[1], /overflow-wrap:\s*anywhere/);
  assert.match(dirRule[1], /color:\s*var\(--text-muted\)/);
  assert.doesNotMatch(dirRule[1], /text-overflow:\s*ellipsis/);
  assert.doesNotMatch(dirRule[1], /white-space:\s*nowrap/);
  assert.doesNotMatch(dirRule[1], /overflow:\s*hidden/);
  assert.doesNotMatch(dirRule[1], /overflow:\s*clip/);

  const attachRule = css.match(/\.discover-session-attach\s*\{([^}]*)\}/);
  assert.ok(attachRule, 'missing .discover-session-attach rule');
  assert.match(attachRule[1], /flex:\s*none/);
  assert.match(attachRule[1], /white-space:\s*nowrap/);
  assert.match(attachRule[1], /align-self:\s*center/);

  const renderStart = index.indexOf('function renderDiscoverDialog() {');
  const renderEnd = index.indexOf('\n  function ', renderStart + 1);
  assert.ok(renderStart !== -1 && renderEnd !== -1, 'missing renderDiscoverDialog');
  const renderBody = index.slice(renderStart, renderEnd);
  assert.match(renderBody, /var main = document\.createElement\('div'\);\s*main\.className = 'discover-session-main';/);
  assert.match(renderBody, /var titleLine = document\.createElement\('div'\);\s*titleLine\.className = 'discover-session-title-line';/);
  assert.match(renderBody, /titleLine\.appendChild\(title\);/);
  assert.match(renderBody, /titleLine\.appendChild\(agentSessionPillNode\(row\.statusView\)\);/);
  assert.equal(/discover-session-meta/.test(renderBody), false, 'render must not wrap session id and directory in a side-by-side meta row');
  assert.match(renderBody, /var id = document\.createElement\('span'\);\s*id\.className = 'discover-session-id';/);
  assert.match(renderBody, /var directory = document\.createElement\('span'\);\s*directory\.className = 'discover-session-directory';/);
  assert.match(renderBody, /main\.appendChild\(titleLine\);/);
  assert.match(renderBody, /main\.appendChild\(id\);/);
  assert.match(renderBody, /main\.appendChild\(directory\);/);
  const titleLineAppendIndex = renderBody.indexOf('main.appendChild(titleLine);');
  const idAppendIndex = renderBody.indexOf('main.appendChild(id);');
  const directoryAppendIndex = renderBody.indexOf('main.appendChild(directory);');
  assert.ok(titleLineAppendIndex !== -1 && idAppendIndex !== -1 && directoryAppendIndex !== -1, 'main must append title line, id and directory');
  assert.ok(titleLineAppendIndex < idAppendIndex && idAppendIndex < directoryAppendIndex, 'main must stack title line, then id, then directory');
  assert.match(renderBody, /item\.appendChild\(main\);/);
  const mainAttachIndex = renderBody.indexOf('item.appendChild(main);');
  const buttonAttachIndex = renderBody.indexOf('item.appendChild(button);');
  assert.ok(mainAttachIndex !== -1 && buttonAttachIndex !== -1, 'row must append main and Attach');
  assert.ok(buttonAttachIndex > mainAttachIndex, 'Attach must be appended to the row after main');
  assert.match(
    renderBody.slice(mainAttachIndex),
    /^item\.appendChild\(main\);[\s\S]*var button = document\.createElement\('button'\);[\s\S]*item\.appendChild\(button\);/
  );
  assert.match(renderBody, /title\.title = row\.title;/);
  assert.match(renderBody, /id\.title = row\.sessionId;/);
  assert.match(renderBody, /directory\.title = row\.directory;/);
});

test('unknownSessionAttachUrl, state and error message cover pending state and fallback', () => {
  assert.equal(logic.unknownSessionAttachUrl(), '/ticket/agent-chats/unknown/attach');
  assert.deepEqual(logic.unknownSessionAttachState({ sessionId: 'ses_a' }, false), { visible: true, disabled: false });
  assert.deepEqual(logic.unknownSessionAttachState({ sessionId: 'ses_a' }, true), { visible: true, disabled: true });
  assert.deepEqual(logic.unknownSessionAttachState(null, false), { visible: false, disabled: true });
  assert.deepEqual(logic.unknownSessionAttachState({ sessionId: '   ' }, false), { visible: false, disabled: true });
  assert.equal(logic.unknownSessionAttachErrorMessage({ message: '  Agent Chat ses_a already exists  ' }), 'Agent Chat ses_a already exists');
  assert.equal(logic.unknownSessionAttachErrorMessage({ message: '   ' }), 'Attach failed');
  assert.equal(logic.unknownSessionAttachErrorMessage(null), 'Attach failed');
});

test('unknownSessionsDialogView shows attach errors with refreshed rows and keeps attach errors over load errors', () => {
  const rows = [{ sessionId: 'ses_a', title: 'A' }, { sessionId: 'ses_b', title: 'B' }];
  const view = logic.unknownSessionsDialogView({ loading: false, error: '', attachError: '  Agent Chat ses_a already exists  ', sessions: rows });
  assert.equal(view.loading, false);
  assert.equal(view.error, 'Agent Chat ses_a already exists');
  assert.equal(view.errorVisible, true);
  assert.equal(view.retryVisible, false);
  assert.equal(view.emptyVisible, false);
  assert.deepEqual(view.rows.map((row) => row.sessionId), ['ses_a', 'ses_b']);
  const loadError = logic.unknownSessionsDialogView({ loading: false, error: 'OpenCode service is offline.', attachError: 'attach failed', sessions: rows });
  assert.equal(loadError.error, 'attach failed');
  assert.equal(loadError.errorVisible, true);
  assert.equal(loadError.retryVisible, true);
  assert.deepEqual(loadError.rows, []);
});

test('embedded Discover dialog rows render Attach buttons and wire attachUnknownSession', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const renderStart = index.indexOf('function renderDiscoverDialog() {');
  const renderEnd = index.indexOf('\n  function ', renderStart + 1);
  assert.ok(renderStart !== -1 && renderEnd !== -1, 'missing renderDiscoverDialog');
  const renderBody = index.slice(renderStart, renderEnd);
  assert.match(renderBody, /TicketboxTicketLogic\.unknownSessionAttachState\(row, /);
  assert.match(renderBody, /button\.textContent = 'Attach';/);
  assert.match(renderBody, /button\.disabled = attachState\.disabled;/);
  assert.match(renderBody, /attachUnknownSession\(row\.sessionId\)/);
  const attachStart = index.indexOf('async function attachUnknownSession(sessionId) {');
  const attachEnd = index.indexOf('\n  function ', attachStart + 1);
  assert.ok(attachStart !== -1 && attachEnd !== -1, 'missing attachUnknownSession');
  const attachBody = index.slice(attachStart, attachEnd);
  assert.match(attachBody, /postJson\(TicketboxTicketLogic\.unknownSessionAttachUrl\(\), \{ sessionId: id \}\)/);
  assert.match(attachBody, /discoverState\.pendingSessionId = id;/);
  assert.match(attachBody, /closeDiscoverDialog\(\);/);
  assert.match(attachBody, /refreshAgentChats\(false\)/);
  assert.match(attachBody, /loadUnknownSessions\(\)/);
  assert.match(attachBody, /discoverState\.attachError = TicketboxTicketLogic\.unknownSessionAttachErrorMessage\(err\)/);
});

test('attachUnknownSession disables pending row, closes and refreshes on success, and shows error with reload on failure', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = extractEmbeddedFunction(index, 'async function attachUnknownSession(sessionId) {');
  let resolvePost;
  const posts = [];
  const events = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    discoverState: { loading: false, error: '', attachError: '', pendingSessionId: '', sessions: [] },
    console: { warn() { events.push('warn'); } },
    postJson(url, body) {
      posts.push({ url, body });
      events.push('post:' + body.sessionId);
      return new Promise((resolve) => { resolvePost = resolve; });
    },
    renderDiscoverDialog() {
      events.push('render:' + sandbox.discoverState.pendingSessionId + ':' + sandbox.discoverState.attachError);
    },
    loadUnknownSessions() {
      events.push('reload');
      return Promise.resolve();
    },
    closeDiscoverDialog() { events.push('close'); },
    refreshAgentChats(quiet) { events.push('refresh:' + quiet); return Promise.resolve(); }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#discover-attach' });

  const pending = sandbox.attachUnknownSession(' ses_a ');
  assert.equal(sandbox.discoverState.pendingSessionId, 'ses_a');
  assert.equal(posts.length, 1);
  assert.equal(posts[0].url, '/ticket/agent-chats/unknown/attach');
  assert.equal(posts[0].body.sessionId, 'ses_a');
  await sandbox.attachUnknownSession('ses_a');
  assert.equal(posts.length, 1, 'repeated clicks while pending must not post twice');
  resolvePost({ sessionId: 'ses_a' });
  await pending;
  assert.equal(sandbox.discoverState.pendingSessionId, '');
  assert.equal(events.includes('close'), true);
  assert.equal(events.includes('refresh:false'), true);

  events.length = 0;
  posts.length = 0;
  let rejectPost;
  sandbox.postJson = (url, body) => {
    posts.push({ url, body });
    return new Promise((resolve, reject) => { rejectPost = reject; });
  };
  sandbox.loadUnknownSessions = () => {
    events.push('reload');
    return Promise.resolve();
  };
  const failing = sandbox.attachUnknownSession('ses_b');
  assert.equal(sandbox.discoverState.pendingSessionId, 'ses_b');
  rejectPost(new Error('  Agent Chat ses_b already exists  '));
  await failing;
  assert.equal(sandbox.discoverState.pendingSessionId, '');
  assert.equal(sandbox.discoverState.attachError, 'Agent Chat ses_b already exists');
  assert.equal(events.includes('reload'), true);
  assert.equal(events.includes('close'), false, 'failure keeps the dialog open');
  assert.equal(events.includes('warn'), true);
});

test('embedded Agent Chat error row shows an Attach failure before a load error', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = extractEmbeddedFunction(index, 'function renderAgentChatErrorRow() {');
  const elements = {
    'agent-chat-error-row': { hidden: true },
    'agent-chat-error': { textContent: '' },
    'agent-chat-retry': { hidden: true }
  };
  let controlsUpdated = 0;
  const sandbox = {
    TicketboxTicketLogic: logic,
    agentChatState: {
      loadErrorMessage: 'Failed to load messages',
      attachErrorMessage: 'tmux is unavailable',
      sendErrorMessage: ''
    },
    byId(id) {
      return elements[id];
    },
    showError(id, message) {
      elements[id].textContent = message;
    },
    updateAgentChatControls() {
      controlsUpdated += 1;
    }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-error-row' });

  sandbox.renderAgentChatErrorRow();
  assert.equal(elements['agent-chat-error-row'].hidden, false);
  assert.equal(elements['agent-chat-error'].textContent, 'tmux is unavailable');
  assert.equal(elements['agent-chat-retry'].hidden, false);
  assert.equal(controlsUpdated, 1);
});

test('attachAgentChat clears pending state and re-syncs the dialog after switching chats mid-request', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = extractEmbeddedFunction(index, 'async function attachAgentChat(sessionId) {');
  let resolvePost;
  const posts = [];
  const entryLoads = [];
  const listRefreshes = [];
  const errorRowRenders = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    agentChatAttachPending: false,
    openedAgentChatSessionId: 'ses_a',
    agentChatState: { attachErrorMessage: '' },
    agentChats: {
      chats: [
        { sessionId: 'ses_a', running: false },
        { sessionId: 'ses_b', running: false }
      ]
    },
    openedAgentChatEntry: null,
    postJson(url, body) {
      posts.push({ url, body });
      return new Promise((resolve) => {
        resolvePost = resolve;
      });
    },
    renderAgentChatErrorRow() {
      errorRowRenders.push(sandbox.openedAgentChatSessionId);
    },
    loadOpenedAgentChatEntry(id) {
      entryLoads.push(id);
      return Promise.resolve();
    },
    refreshAgentChats(quiet) {
      listRefreshes.push(quiet);
      return Promise.resolve();
    }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-attach' });

  const pending = sandbox.attachAgentChat('ses_a');
  assert.equal(sandbox.agentChatAttachPending, true);
  assert.equal(posts.length, 1);
  assert.equal(posts[0].url, '/ticket/agent-chats/tmux/attach');
  assert.equal(posts[0].body.sessionId, 'ses_a');
  await sandbox.attachAgentChat('ses_a');
  assert.equal(posts.length, 1);

  sandbox.openedAgentChatSessionId = 'ses_b';
  sandbox.agentChatState = { attachErrorMessage: '' };
  resolvePost({ sessionId: 'ses_a' });
  await pending;

  assert.equal(sandbox.agentChatAttachPending, false);
  assert.ok(errorRowRenders.includes('ses_b'), 'pending release must re-sync the open dialog');
  assert.deepEqual(entryLoads, []);
  assert.deepEqual(listRefreshes, [false]);
});

test('attachAgentChat logs a switched-chat failure and keeps the inline error only for the open chat', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = extractEmbeddedFunction(index, 'async function attachAgentChat(sessionId) {');
  let rejectPost;
  const warnings = [];
  const errorRowRenders = [];
  const listRefreshes = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    agentChatAttachPending: false,
    openedAgentChatSessionId: 'ses_a',
    agentChatState: { attachErrorMessage: '' },
    agentChats: {
      chats: [
        { sessionId: 'ses_a', running: false },
        { sessionId: 'ses_b', running: false }
      ]
    },
    openedAgentChatEntry: null,
    console: {
      warn() {
        warnings.push(Array.prototype.slice.call(arguments));
      }
    },
    postJson() {
      return new Promise((resolve, reject) => {
        rejectPost = reject;
      });
    },
    renderAgentChatErrorRow() {
      errorRowRenders.push(sandbox.openedAgentChatSessionId);
    },
    loadOpenedAgentChatEntry() {
      return Promise.resolve();
    },
    refreshAgentChats(quiet) {
      listRefreshes.push(quiet);
      return Promise.resolve();
    }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-attach' });

  const pending = sandbox.attachAgentChat('ses_a');
  sandbox.openedAgentChatSessionId = 'ses_b';
  const movedState = { attachErrorMessage: '' };
  sandbox.agentChatState = movedState;
  rejectPost(new Error('tmux is unavailable'));
  await pending;

  assert.equal(warnings.length, 1, 'switched-chat attach failure must be logged');
  assert.match(String(warnings[0][0]), /ses_a/);
  assert.equal(warnings[0][1].message, 'tmux is unavailable');
  assert.equal(movedState.attachErrorMessage, '', 'inline error belongs only to the still-open attached chat');
  assert.equal(sandbox.agentChatAttachPending, false);
  assert.ok(errorRowRenders.includes('ses_b'), 'pending release must re-sync the open dialog');
  assert.deepEqual(listRefreshes, [false], 'a failed attach still refreshes the Agents list');
});

test('attachAgentChat refreshes entry and list after a failed attach and keeps the inline error for retry', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = extractEmbeddedFunction(index, 'async function attachAgentChat(sessionId) {');
  let rejectPost;
  const warnings = [];
  const events = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    agentChatAttachPending: false,
    openedAgentChatSessionId: 'ses_a',
    agentChatState: { attachErrorMessage: '' },
    agentChats: { chats: [{ sessionId: 'ses_a', running: false }] },
    openedAgentChatEntry: null,
    console: {
      warn() {
        warnings.push(Array.prototype.slice.call(arguments));
        events.push('warn');
      }
    },
    postJson() {
      return new Promise((resolve, reject) => {
        rejectPost = reject;
      });
    },
    renderAgentChatErrorRow() {
      events.push('render:' + sandbox.agentChatState.attachErrorMessage);
    },
    loadOpenedAgentChatEntry(id) {
      events.push('entry:' + id);
      return Promise.resolve();
    },
    refreshAgentChats(quiet) {
      events.push('refresh:' + quiet);
      return Promise.resolve();
    }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-attach' });

  const pending = sandbox.attachAgentChat('ses_a');
  rejectPost(new Error('Agent Chat ses_a already has a live tmux window'));
  await pending;

  assert.equal(warnings.length, 1, 'attach failure must be logged');
  assert.equal(sandbox.agentChatState.attachErrorMessage, 'Agent Chat ses_a already has a live tmux window');
  assert.equal(events.includes('entry:ses_a'), true, 'still-open chat entry reloads after failure');
  assert.equal(events.includes('refresh:false'), true, 'Agents list refreshes after failure');
  const entryIndex = events.indexOf('entry:ses_a');
  const refreshIndex = events.indexOf('refresh:false');
  assert.ok(entryIndex < refreshIndex, 'entry reload runs before list refresh');
  assert.ok(
    events.lastIndexOf('render:Agent Chat ses_a already has a live tmux window') > refreshIndex,
    'error row renders the attach error after refresh'
  );
});

test('embedded Agent Chat footer adds Attach, wires direct pending-guarded attach and refreshes entry and list in place', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  const actions = dialog[1].match(/<div class="agent-chat-footer-actions">([\s\S]*?)<\/div>/);
  assert.ok(actions, 'missing right action group in footer');
  assert.match(actions[1], /<button id="agent-chat-attach"[^>]*type="button"[^>]*hidden[^>]*>Attach<\/button>/);
  assert.match(actions[1], /id="agent-chat-attach"[\s\S]*id="agent-chat-image-pick"[\s\S]*id="agent-chat-image-file"[\s\S]*id="agent-chat-close"/);

  assert.match(index, /var agentChatAttachPending = false;/);
  assert.match(index, /function newAgentChatState\(\) \{[\s\S]*?attachErrorMessage: ''/);
  assert.match(index, /agentChatState\.attachErrorMessage/);
  assert.match(index, /TicketboxTicketLogic\.agentChatAttachErrorMessage\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatAttachState\(/);
  assert.match(index, /byId\('agent-chat-attach'\)\.addEventListener\('click', function \(\) \{\s*attachAgentChat\(openedAgentChatSessionId\);\s*\}\);/);

  const start = index.indexOf('async function attachAgentChat(sessionId) {');
  const end = index.indexOf('\n  function ', start + 1);
  const body = index.slice(start, end);
  assert.ok(start !== -1 && end !== -1, 'missing attachAgentChat');
  assert.match(body, /var buttonState = TicketboxTicketLogic\.agentChatAttachState\(chat, agentChatAttachPending\);/);
  assert.match(body, /if \(agentChatAttachPending[\s\S]*?return;/);
  assert.match(body, /agentChatAttachPending = true;/);
  assert.match(body, /finally \{\s*agentChatAttachPending = false;/);
  assert.match(body, /await postJson\('\/ticket\/agent-chats\/tmux\/attach', \{ sessionId: id \}\);/);
  assert.match(body, /agentChatState\.attachErrorMessage = TicketboxTicketLogic\.agentChatAttachErrorMessage\(err\);/);
  assert.match(body, /await loadOpenedAgentChatEntry\(id\);/);
  assert.match(body, /await refreshAgentChats\(false\);/);
  assert.equal(body.includes('askConfirm'), false, 'Attach must fire without a confirmation dialog');
  assert.equal(body.includes('closeAgentChat('), false, 'Attach must keep the dialog open');
});

test('embedded Agent Chat dialog header omits the Close Tmux control', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.equal(index.includes('agent-chat-close-tmux'), false);
  assert.equal(index.includes('closeAgentChatTmux'), false);
});

test('embedded Agents row action wires Close Tmux and Remove menu handlers with confirm, pending guard, refresh and Agents error row', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /var items = TicketboxTicketLogic\.agentRowMenu\(view, agentChatClosePending, agentChatRemovePending\);/);
  assert.match(index, /function addMenuItem\(label, ariaLabel, disabled, onSelect\) \{/);
  assert.match(index, /addMenuItem\('Close Tmux', 'Close Tmux for ' \+ view\.sessionName, items\.closeTmux\.disabled, function \(\) \{\s*closeAgentRowTmux\(view\.sessionId\);\s*\}\);/);
  assert.match(index, /addMenuItem\('Remove', 'Remove Agent Chat ' \+ view\.sessionId, items\.remove\.disabled, function \(\) \{\s*removeAgentChat\(view\.sessionId\);\s*\}\);/);
  assert.match(index, /TicketboxTicketLogic\.agentChatCloseTmuxConfirm\(view\.sessionName\)/);
  const start = index.indexOf('async function closeAgentRowTmux(sessionId) {');
  const end = index.indexOf('function agentChatSettledFormNode(form)', start);
  assert.ok(start !== -1 && end !== -1, 'missing closeAgentRowTmux');
  const body = index.slice(start, end);
  assert.match(body, /try \{\s*await postJson\('\/ticket\/agent-chats\/tmux\/close', \{ sessionId: sessionId \}\);\s*\} catch \(err\) \{\s*showError\('agents-error', TicketboxTicketLogic\.agentChatCloseTmuxErrorMessage\(err\)\);\s*return;\s*\} finally \{\s*agentChatClosePending = false;\s*renderAgentChats\(\);\s*\}\s*await refreshAgentChats\(false\);/);
  assert.match(body, /showError\('agents-error', TicketboxTicketLogic\.agentChatCloseTmuxErrorMessage\(err\)\)/);
  assert.equal(body.includes('await loadAgentChats(false)'), false);
  assert.equal(body.includes('closeAgentChat('), false);
  assert.equal(body.includes('openAgentChat('), false);

  const removeStart = index.indexOf('async function removeAgentChat(sessionId) {');
  const removeEnd = index.indexOf('function renderAgentChatErrorRow()', removeStart);
  assert.ok(removeStart !== -1 && removeEnd !== -1, 'missing removeAgentChat');
  const removeBody = index.slice(removeStart, removeEnd);
  assert.match(removeBody, /var confirm = TicketboxTicketLogic\.agentChatRemoveConfirm\(sessionId\);/);
  assert.match(removeBody, /var ok = await askConfirm\(confirm\.title, confirm\.message, confirm\.okLabel, true, false\);/);
  assert.match(removeBody, /agentChatRemovePending = true;\s*renderAgentChats\(\);/);
  assert.match(removeBody, /try \{\s*await postJson\('\/ticket\/agent-chats\/remove', \{ sessionId: sessionId \}\);\s*await loadAgentChats\(false\);\s*\} catch \(err\) \{\s*showError\('agents-error', err && err\.message \? err\.message : 'Remove failed'\);\s*\} finally \{\s*agentChatRemovePending = false;\s*renderAgentChats\(\);/);
});

test('embedded Agents row context menu opens on context menu, long press and keyboard and closes on dismiss', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /<div id="agent-row-menu" class="context-menu" role="menu" aria-label="Agent Chat Actions" hidden><\/div>/);
  const menuRule = index.match(/\.context-menu \{([^}]*)\}/);
  assert.ok(menuRule, 'missing .context-menu rule');
  assert.match(menuRule[1], /position:\s*fixed/);
  assert.match(menuRule[1], /z-index:\s*\d+/);
  assert.match(menuRule[1], /background:\s*var\(--surface\)/);
  assert.match(menuRule[1], /border:\s*1px solid var\(--border\)/);
  assert.match(menuRule[1], /-webkit-user-select:\s*none/);
  assert.match(menuRule[1], /user-select:\s*none/);
  assert.match(menuRule[1], /-webkit-touch-callout:\s*none/);
  const rowRule = index.match(/\.agent-chat-row \{([^}]*)\}/);
  assert.ok(rowRule, 'missing .agent-chat-row rule');
  assert.match(rowRule[1], /-webkit-user-select:\s*none/);
  assert.match(rowRule[1], /user-select:\s*none/);
  assert.match(rowRule[1], /-webkit-touch-callout:\s*none/);

  assert.match(index, /tr\.addEventListener\('contextmenu', function \(event\) \{\s*if \(openAgentRowMenu\(view, event\.clientX, event\.clientY\)\) \{\s*event\.preventDefault\(\);\s*\}\s*\}\);/);
  assert.equal(/tr\.tabIndex/.test(index), false);
  assert.match(index, /tr\.addEventListener\('keydown', function \(event\) \{\s*if \(event\.key !== 'ContextMenu' && !\(event\.shiftKey && event\.key === 'F10'\)\) \{\s*return;\s*\}[\s\S]*?openAgentRowMenu\(view, rect\.left, rect\.bottom\)[\s\S]*?event\.preventDefault\(\);/);
  assert.match(index, /tr\.addEventListener\('touchstart', function \(event\) \{[\s\S]*?cancelAgentRowLongPress\(\);[\s\S]*?agentRowLongPressTimer = window\.setTimeout\(function \(\) \{[\s\S]*?if \(openAgentRowMenu\(view, touch\.clientX, touch\.clientY\)\) \{\s*longPressOpened = true;\s*\}\s*\}, 500\);\s*\}, \{ passive: true \}\);/);
  assert.match(index, /tr\.addEventListener\('touchmove', cancelAgentRowLongPress\);/);
  assert.match(index, /tr\.addEventListener\('touchend', cancelAgentRowLongPress\);/);
  assert.match(index, /tr\.addEventListener\('touchcancel', cancelAgentRowLongPress\);/);
  assert.match(index, /tr\.addEventListener\('click', function \(event\) \{\s*if \(longPressOpened\) \{\s*longPressOpened = false;\s*event\.preventDefault\(\);\s*return;\s*\}\s*if \(event\.target && event\.target\.closest && event\.target\.closest\('button'\)\) \{\s*return;\s*\}\s*openAgentChat\(view\.sessionId\);\s*\}\);/);

  assert.match(index, /document\.addEventListener\('click', function \(event\) \{\s*var menu = byId\('agent-row-menu'\);\s*if \(menu\.hidden \|\| menu\.contains\(event\.target\)\) \{\s*return;\s*\}\s*closeAgentRowMenu\(\);\s*\}\);/);
  assert.match(index, /document\.addEventListener\('keydown', function \(event\) \{\s*if \(event\.key !== 'Escape' \|\| byId\('agent-row-menu'\)\.hidden\) \{\s*return;\s*\}\s*event\.preventDefault\(\);\s*event\.stopPropagation\(\);\s*closeAgentRowMenu\(\);\s*restoreAgentRowMenuFocus\(\);\s*\}\);/);
  assert.match(index, /window\.addEventListener\('scroll', closeAgentRowMenu, true\);/);
  const switchStart = index.indexOf('async function switchTab(tab)');
  const switchEnd = index.indexOf('function refreshActiveTab()', switchStart);
  assert.ok(switchStart !== -1 && switchEnd !== -1, 'missing switchTab');
  assert.match(index.slice(switchStart, switchEnd), /if \(state\.tab === tab\) \{\s*return;\s*\}\s*closeAgentRowMenu\(\);/);
  const renderStart = index.indexOf('function renderAgentChats()');
  const renderEnd = index.indexOf('async function loadAgentChats(', renderStart);
  assert.ok(renderStart !== -1 && renderEnd !== -1, 'missing renderAgentChats');
  assert.match(index.slice(renderStart, renderEnd), /^function renderAgentChats\(\) \{\s*closeAgentRowMenu\(\);\s*renderAgentChatPager\(\);/);

  const source = [
    'var agentRowLongPressTimer = null;\nvar agentRowMenuReturnFocus = null;',
    extractEmbeddedFunction(index, 'function cancelAgentRowLongPress() {'),
    extractEmbeddedFunction(index, 'function closeAgentRowMenu() {'),
    extractEmbeddedFunction(index, 'function restoreAgentRowMenuFocus() {'),
    extractEmbeddedFunction(index, 'function openAgentRowMenu(view, clientX, clientY) {')
  ].join('\n\n');
  let focusedElement = null;
  function menuElement(tag) {
    const listeners = {};
    let text = '';
    const element = {
      tagName: String(tag || 'div').toUpperCase(),
      children: [],
      attributes: {},
      className: '',
      hidden: true,
      style: {},
      isConnected: true,
      focus() {
        focusedElement = element;
        activeElement = element;
      },
      appendChild(child) {
        element.children.push(child);
        return child;
      },
      setAttribute(name, value) {
        element.attributes[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
      },
      addEventListener(type, listener) {
        listeners[type] = listener;
      },
      click() {
        if (listeners.click) {
          listeners.click();
        }
      }
    };
    Object.defineProperty(element, 'textContent', {
      get() { return text; },
      set(value) {
        if (element.children.length > 0) {
          activeElement = body;
        }
        text = String(value);
        element.children = [];
      }
    });
    return element;
  }
  const menu = menuElement('div');
  menu.offsetWidth = 160;
  menu.offsetHeight = 90;
  const closeCalls = [];
  const removeCalls = [];
  let activeElement = null;
  const body = {
    focus() {
      focusedElement = body;
      activeElement = body;
    }
  };
  const origin = {
    isConnected: true,
    focus() {
      focusedElement = origin;
      activeElement = origin;
    }
  };
  activeElement = origin;
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: {
      createElement: menuElement,
      get activeElement() { return activeElement; },
      set activeElement(value) { activeElement = value; }
    },
    window: { innerWidth: 1000, innerHeight: 800 },
    byId(id) {
      return id === 'agent-row-menu' ? menu : null;
    },
    closeAgentRowTmux(id) { closeCalls.push(id); },
    removeAgentChat(id) { removeCalls.push(id); },
    agentChatClosePending: false,
    agentChatRemovePending: false
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-row-menu' });

  const attached = { sessionId: 'ses_a', sessionName: 'Chat A', running: true, canCloseTmux: true, attachedTicketIds: ['t1'] };
  assert.equal(sandbox.openAgentRowMenu(attached, 12, 34), true);
  assert.equal(menu.hidden, false);
  assert.equal(menu.style.left, '12px');
  assert.equal(menu.style.top, '34px');
  assert.equal(menu.children.length, 1);
  assert.equal(menu.children[0].textContent, 'Close Tmux');
  assert.equal(menu.children[0].className, 'danger');
  assert.equal(menu.children[0].getAttribute('role'), 'menuitem');
  assert.equal(menu.children[0].getAttribute('aria-label'), 'Close Tmux for Chat A');
  assert.equal(menu.children[0].disabled, false);
  assert.equal(focusedElement, menu.children[0]);
  menu.children[0].click();
  assert.equal(menu.hidden, true);
  assert.equal(menu.children.length, 0);
  assert.deepEqual(closeCalls, ['ses_a']);

  assert.equal(sandbox.openAgentRowMenu(attached, 990, 790), true);
  assert.equal(menu.style.left, '840px');
  assert.equal(menu.style.top, '710px');
  assert.equal(sandbox.openAgentRowMenu(attached, -20, -10), true);
  assert.equal(menu.style.left, '0px');
  assert.equal(menu.style.top, '0px');
  menu.offsetWidth = 1200;
  menu.offsetHeight = 900;
  assert.equal(sandbox.openAgentRowMenu(attached, 100, 100), true);
  assert.equal(menu.style.left, '0px');
  assert.equal(menu.style.top, '0px');
  menu.offsetWidth = 0;
  menu.offsetHeight = 0;
  sandbox.window.innerWidth = 0;
  sandbox.window.innerHeight = 0;
  assert.equal(sandbox.openAgentRowMenu(attached, 950, 750), true);
  assert.equal(menu.style.left, '950px');
  assert.equal(menu.style.top, '750px');
  menu.offsetWidth = 160;
  menu.offsetHeight = 90;
  sandbox.window.innerWidth = 1000;
  sandbox.window.innerHeight = 800;
  closeCalls.length = 0;

  sandbox.agentChatClosePending = true;
  assert.equal(sandbox.openAgentRowMenu(attached, 1, 2), true);
  assert.equal(menu.children.length, 1);
  assert.equal(menu.children[0].disabled, true);
  sandbox.agentChatClosePending = false;

  const detached = { sessionId: 'ses_b', sessionName: 'Chat B', running: false, attachedTicketIds: [] };
  assert.equal(sandbox.openAgentRowMenu(detached, 5, 6), true);
  assert.equal(menu.children.length, 1);
  assert.equal(menu.children[0].textContent, 'Remove');
  assert.equal(menu.children[0].className, 'danger');
  assert.equal(menu.children[0].getAttribute('role'), 'menuitem');
  assert.equal(menu.children[0].getAttribute('aria-label'), 'Remove Agent Chat ses_b');
  assert.equal(menu.children[0].disabled, false);
  sandbox.agentChatRemovePending = true;
  assert.equal(sandbox.openAgentRowMenu(detached, 5, 6), true);
  assert.equal(menu.children[0].disabled, true);
  sandbox.agentChatRemovePending = false;
  menu.children[0].click();
  assert.equal(menu.hidden, true);
  assert.deepEqual(removeCalls, ['ses_b']);

  const neither = { sessionId: 'ses_c', running: false, attachedTicketIds: ['t1'] };
  assert.equal(sandbox.openAgentRowMenu(neither, 0, 0), false);
  assert.equal(menu.hidden, true);
  assert.equal(menu.children.length, 0);

  focusedElement = null;
  sandbox.document.activeElement = origin;
  assert.equal(sandbox.openAgentRowMenu(attached, 12, 34), true);
  assert.equal(focusedElement, menu.children[0]);
  focusedElement = null;
  sandbox.closeAgentRowMenu();
  assert.equal(focusedElement, null);
  sandbox.restoreAgentRowMenuFocus();
  assert.equal(focusedElement, origin);

  focusedElement = null;
  origin.isConnected = false;
  sandbox.document.activeElement = origin;
  assert.equal(sandbox.openAgentRowMenu(attached, 12, 34), true);
  assert.equal(focusedElement, menu.children[0]);
  focusedElement = null;
  sandbox.closeAgentRowMenu();
  sandbox.restoreAgentRowMenuFocus();
  assert.equal(focusedElement, null);
  origin.isConnected = true;

  focusedElement = null;
  sandbox.document.activeElement = origin;
  assert.equal(sandbox.openAgentRowMenu(attached, 12, 34), true);
  assert.equal(focusedElement, menu.children[0]);
  sandbox.document.activeElement = origin;
  assert.equal(sandbox.openAgentRowMenu(detached, 20, 30), true);
  focusedElement = null;
  sandbox.closeAgentRowMenu();
  sandbox.restoreAgentRowMenuFocus();
  assert.equal(focusedElement, origin);

  focusedElement = null;
  sandbox.document.activeElement = origin;
  assert.equal(sandbox.openAgentRowMenu(attached, 12, 34), true);
  const otherOrigin = {
    isConnected: true,
    focus() {
      focusedElement = otherOrigin;
      activeElement = otherOrigin;
    }
  };
  sandbox.document.activeElement = otherOrigin;
  assert.equal(sandbox.openAgentRowMenu(neither, 0, 0), false);
  focusedElement = null;
  sandbox.restoreAgentRowMenuFocus();
  assert.equal(focusedElement, origin);
});

test('embedded Agents long press timer is cancelled when the menu closes, the list re-renders or the tab switches', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function cancelAgentRowLongPress\(\) \{\s*if \(agentRowLongPressTimer !== null\) \{\s*window\.clearTimeout\(agentRowLongPressTimer\);\s*agentRowLongPressTimer = null;\s*\}\s*\}/);
  assert.match(index, /function closeAgentRowMenu\(\) \{\s*cancelAgentRowLongPress\(\);/);
  assert.match(index, /tr\.addEventListener\('pointerdown', function \(\) \{\s*longPressOpened = false;\s*\}\);/);
  const switchStart = index.indexOf('async function switchTab(tab)');
  const switchEnd = index.indexOf('function refreshActiveTab()', switchStart);
  assert.ok(switchStart !== -1 && switchEnd !== -1, 'missing switchTab');
  assert.match(index.slice(switchStart, switchEnd), /if \(state\.tab === tab\) \{\s*return;\s*\}\s*closeAgentRowMenu\(\);/);
  const renderStart = index.indexOf('function renderAgentChats()');
  const renderEnd = index.indexOf('async function loadAgentChats(', renderStart);
  assert.ok(renderStart !== -1 && renderEnd !== -1, 'missing renderAgentChats');
  assert.match(index.slice(renderStart, renderEnd), /^function renderAgentChats\(\) \{\s*closeAgentRowMenu\(\);/);

  const source = [
    'var agentRowLongPressTimer = null;\nvar agentRowMenuReturnFocus = null;',
    extractEmbeddedFunction(index, 'function cancelAgentRowLongPress() {'),
    extractEmbeddedFunction(index, 'function closeAgentRowMenu() {'),
    extractEmbeddedFunction(index, 'function openAgentRowMenu(view, clientX, clientY) {'),
    extractEmbeddedFunction(index, 'function agentChatStatusNode(view) {'),
    extractEmbeddedFunction(index, 'function agentChatUnreadDotNode(view) {'),
    extractEmbeddedFunction(index, 'function renderAgentChats() {')
  ].join('\n\n');
  function interactiveElement(tag) {
    const element = fakeDomElement(tag);
    element.style = {};
    element.hidden = false;
    element.listeners = {};
    element.addEventListener = function (type, listener) {
      element.listeners[type] = listener;
    };
    return element;
  }
  const timers = new Map();
  let nextTimerId = 1;
  const openAgentChatCalls = [];
  const elements = { 'agent-row-menu': interactiveElement('div') };
  elements['agent-row-menu'].hidden = true;
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { hidden: false, createElement: interactiveElement },
    openedAgentChatSessionId: '',
    window: {
      innerWidth: 1024,
      innerHeight: 768,
      setTimeout(fn, delay) {
        const id = nextTimerId++;
        timers.set(id, { fn, delay });
        return id;
      },
      clearTimeout(id) {
        timers.delete(id);
      },
      addEventListener() {}
    },
    byId(id) {
      if (!elements[id]) {
        elements[id] = interactiveElement('div');
      }
      return elements[id];
    },
    renderAgentChatPager() {},
    agentChats: {
      page: 1,
      size: 10,
      total: 1,
      chats: [
        { sessionId: 'ses_long', sessionName: 'Long Press', running: true, canCloseTmux: true, attachedTicketIds: ['t1'] }
      ]
    },
    agentChatClosePending: false,
    agentChatRemovePending: false,
    openAgentChat(id) { openAgentChatCalls.push(id); },
    closeAgentRowTmux() {},
    removeAgentChat() {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agents-long-press' });

  sandbox.renderAgentChats();
  const tbody = elements['agent-chats'];
  const firstRow = tbody.children[0];
  firstRow.listeners.touchstart({ touches: [{ clientX: 10, clientY: 20 }] });
  assert.equal(timers.size, 1);
  sandbox.closeAgentRowMenu();
  assert.equal(timers.size, 0);
  assert.equal(elements['agent-row-menu'].hidden, true);

  const secondRow = tbody.children[0];
  secondRow.listeners.touchstart({ touches: [{ clientX: 30, clientY: 40 }] });
  assert.equal(timers.size, 1);
  sandbox.renderAgentChats();
  assert.equal(timers.size, 0);
  assert.equal(elements['agent-row-menu'].hidden, true);

  const thirdRow = tbody.children[0];
  thirdRow.listeners.touchstart({ touches: [{ clientX: 50, clientY: 60 }] });
  assert.equal(timers.size, 1);
  const pendingTimers = [...timers.values()];
  timers.clear();
  pendingTimers[0].fn();
  assert.equal(elements['agent-row-menu'].hidden, false);
  thirdRow.listeners.pointerdown({});
  let prevented = false;
  thirdRow.listeners.click({
    target: { closest() { return null; } },
    preventDefault() { prevented = true; }
  });
  assert.equal(prevented, false);
  assert.deepEqual(openAgentChatCalls, ['ses_long']);
});

test('agentChatsChangedSessionIds parses session ids and ignores invalid payloads', () => {
  assert.deepEqual(
    logic.agentChatsChangedSessionIds('{"sessionIds":["ses_a","","ses_b",null,42]}'),
    ['ses_a', 'ses_b']
  );
  assert.deepEqual(logic.agentChatsChangedSessionIds({ sessionIds: ['ses_c'] }), ['ses_c']);
  assert.deepEqual(logic.agentChatsChangedSessionIds('{bad json'), []);
  assert.deepEqual(logic.agentChatsChangedSessionIds({ sessionIds: 'nope' }), []);
  assert.deepEqual(logic.agentChatsChangedSessionIds(null), []);
});

test('Agents tab refresh helpers preserve existing tab behavior while adding live agents updates', () => {
  assert.equal(logic.agentChatsRefreshEligible(logic.TAB_AGENTS, logic.TRIGGER_EVENT), true);
  assert.equal(logic.agentChatsRefreshEligible(logic.TAB_AGENTS, logic.TRIGGER_OPEN), true);
  assert.equal(logic.agentChatsRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_EVENT), false);
  assert.equal(logic.agentChatsRefreshEligible(logic.TAB_AGENTS, 'unknown'), false);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_AGENTS, logic.TRIGGER_EVENT, false), true);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_AGENTS, logic.TRIGGER_OPEN, false), false);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_EVENT, false), true);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_DELETED, logic.TRIGGER_EVENT, false), false);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_HOMES, logic.TRIGGER_EVENT, false), false);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_HOMES, logic.TRIGGER_EVENT, true), false);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_REMOTE, logic.TRIGGER_EVENT, true), true);
  assert.equal(logic.agentAttachmentsRefreshEligible(logic.TAB_DELETED, logic.TRIGGER_EVENT, true), true);
});

test('agentSummaryRefreshEligible refreshes the Tickets tab summary on agent chat change events only', () => {
  assert.equal(logic.agentSummaryRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_EVENT), true);
  assert.equal(logic.agentSummaryRefreshEligible(logic.TAB_TICKETS, logic.TRIGGER_OPEN), false);
  assert.equal(logic.agentSummaryRefreshEligible(logic.TAB_DELETED, logic.TRIGGER_EVENT), false);
  assert.equal(logic.agentSummaryRefreshEligible(logic.TAB_HOMES, logic.TRIGGER_EVENT), false);
  assert.equal(logic.agentSummaryRefreshEligible(logic.TAB_AGENTS, logic.TRIGGER_EVENT), false);
  assert.equal(logic.agentSummaryRefreshEligible(logic.TAB_REMOTE, logic.TRIGGER_EVENT), false);
  assert.equal(logic.agentSummaryRefreshEligible(logic.TAB_TICKETS, 'unknown'), false);
});

test('embedded agent-chats-changed handler refreshes Tickets summary without reloading ticket list or breaking Agents refresh', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const start = index.indexOf("ticketEvents.addEventListener('agent-chats-changed'");
  const end = index.indexOf("ticketEvents.addEventListener('agent-chat', onAgentChatEvent)", start);
  assert.ok(start !== -1 && end !== -1, 'missing agent-chats-changed handler');
  const handler = index.slice(start, end);
  assert.match(handler, /if \(TicketboxTicketLogic\.agentSummaryRefreshEligible\(state\.tab, TicketboxTicketLogic\.TRIGGER_EVENT\)\) \{\s*loadAgentSummary\(\);\s*\}/);
  assert.match(handler, /if \(TicketboxTicketLogic\.agentChatsRefreshEligible\(state\.tab, TicketboxTicketLogic\.TRIGGER_EVENT\)\) \{\s*refreshAgentChats\(true\);\s*\}/);
  assert.equal(handler.includes('refresh(state.page'), false);
});

test('embedded Agents tab renders agent chats, refreshes live and removes detached entries with confirmation', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /id="tab-agents"[^>]*>Agents</);
  assert.match(index, /id="agents-view"[^>]*\bhidden\b/);
  assert.match(index, /id="agent-chats"/);
  assert.match(index, /function renderAgentChats\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatListView\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatRemoveConfirm\(/);
  assert.match(index, /postJson\('\/ticket\/agent-chats\/remove'/);
  assert.match(index, /ticketEvents\.addEventListener\('agent-chats-changed'/);
  assert.match(index, /TicketboxTicketLogic\.agentChatsChangedSessionIds\(event\.data\)/);
  assert.match(index, /TicketboxTicketLogic\.agentAttachmentsRefreshEligible\(state\.tab/);
  assert.match(index, /TicketboxTicketLogic\.agentChatsRefreshEligible\(state\.tab/);
  assert.match(index, /loadAgentChats\(/);
});

test('Agents columns show Session, Home, Status, Attached, Tickets with titles, home and session name', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const agentsView = index.match(/<section id="agents-view"[^>]*>[\s\S]*?<\/section>/)[0];
  assert.match(agentsView, /<th>Session<\/th>\s*<th>Home<\/th>\s*<th>Status<\/th>\s*<th>Attached<\/th>\s*<th>Tickets<\/th>\s*<\/tr>/);
  assert.equal(/<th>Actions<\/th>/.test(agentsView), false);
  assert.equal(/<th>Unread<\/th>/.test(index), false);
  assert.match(index, /cell\.colSpan = 5;/);
  assert.equal(/cell\.colSpan = 6;/.test(index), false);
  assert.equal(/cell\.colSpan = 7;/.test(index), false);
  assert.match(index, /sessionCell\.title = view\.sessionId;/);
  assert.match(index, /sessionButton\.textContent = view\.sessionName;/);
  assert.match(index, /sessionButton\.title = view\.sessionId;/);
  assert.match(index, /sessionButton\.setAttribute\('aria-label', 'Open Agent Chat ' \+ view\.sessionId\)/);
  assert.match(index, /var unreadDot = TicketboxTicketLogic\.agentChatUnreadDotVisible\(view, openedAgentChatSessionId, !document\.hidden\)\s*\?\s*agentChatUnreadDotNode\(view\)\s*:\s*null;\s*if \(unreadDot\) \{\s*sessionTitle\.appendChild\(unreadDot\);\s*\}/);
  assert.equal(/unreadCell/.test(index), false);
  assert.equal(/data-label', 'Unread'/.test(index), false);
  assert.match(index, /tr\.appendChild\(sessionCell\);[\s\S]*?var homeCell = document\.createElement\('td'\);[\s\S]*?homeCell\.setAttribute\('data-label', 'Home'\);[\s\S]*?homeCell\.textContent = view\.home;[\s\S]*?tr\.appendChild\(homeCell\);[\s\S]*?var statusCell = document\.createElement\('td'\);/);
  assert.match(index, /var attachedCell = document\.createElement\('td'\);[\s\S]*?view\.attachedLabel[\s\S]*?tr\.appendChild\(attachedCell\);[\s\S]*?var ticketsCell = document\.createElement\('td'\);[\s\S]*?view\.attachedTickets[\s\S]*?ticketsCell\.title = view\.attachedTickets;[\s\S]*?tr\.appendChild\(ticketsCell\);/);
  assert.match(index, /ticketsCell\.className = 'cut agent-chat-ticket-titles';/);
  assert.equal(/agent-chat-tickets/.test(index), false);
  assert.equal(/agent-chat-home/.test(extractEmbeddedFunction(index, 'function renderAgentChats() {')), false);
  assert.equal(/actionCell/.test(index), false);
  assert.equal(/data-label', 'Actions'/.test(extractEmbeddedFunction(index, 'function renderAgentChats() {')), false);
  assert.match(index, /#agent-chats-table \{ min-width: 57rem; \}/);
  assert.match(index, /#agent-chats-table th:nth-child\(1\), #agent-chats-table td:nth-child\(1\) \{ width: 29%; \}/);
  assert.match(index, /#agent-chats-table th:nth-child\(2\), #agent-chats-table td:nth-child\(2\) \{ width: 14%; \}/);
  assert.match(index, /#agent-chats-table th:nth-child\(3\), #agent-chats-table td:nth-child\(3\) \{ width: 14%; \}/);
  assert.match(index, /#agent-chats-table th:nth-child\(4\), #agent-chats-table td:nth-child\(4\) \{ width: 12%; \}/);
  assert.match(index, /#agent-chats-table th:nth-child\(5\), #agent-chats-table td:nth-child\(5\) \{ width: 31%; \}/);
  assert.equal(/#agent-chats-table th:nth-child\(6\)/.test(index), false);
  assert.match(index, /<div class="table-wrap">\s*<table id="agent-chats-table">/);
});

test('embedded Agents tab renders the unread dot beside only the unread Session title and omits the Unread column', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = [
    'var agentRowLongPressTimer = null;',
    extractEmbeddedFunction(index, 'function cancelAgentRowLongPress() {'),
    extractEmbeddedFunction(index, 'function closeAgentRowMenu() {'),
    extractEmbeddedFunction(index, 'function agentChatStatusNode(view) {'),
    extractEmbeddedFunction(index, 'function agentChatUnreadDotNode(view) {'),
    extractEmbeddedFunction(index, 'function renderAgentChats() {')
  ].join('\n\n');
  const tbody = fakeDomElement('tbody');
  const elements = { 'agent-chats': tbody };
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { hidden: false, createElement: fakeDomElement },
    openedAgentChatSessionId: '',
    byId(id) {
      if (!elements[id]) {
        elements[id] = fakeDomElement('div');
      }
      return elements[id];
    },
    renderAgentChatPager() {},
    agentChats: {
      page: 1,
      size: 10,
      total: 2,
      chats: [
        { sessionId: 'ses_unread', sessionName: 'First chat', unread: true, running: false, attachedTicketIds: ['t1'] },
        { sessionId: 'ses_read', sessionName: 'Second chat', unread: false, running: false, attachedTicketIds: [] }
      ]
    },
    agentChatClosePending: false,
    agentChatRemovePending: false,
    openAgentChat() {},
    closeAgentRowTmux() {},
    removeAgentChat() {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agents-list' });
  sandbox.renderAgentChats();

  assert.equal(tbody.children.length, 2);
  const unreadRow = tbody.children[0];
  assert.equal(unreadRow.children.length, 5);
  assert.deepEqual(unreadRow.children.map((cell) => cell.getAttribute('data-label')), ['Session', 'Home', 'Status', 'Attached', 'Tickets']);
  const sessionCell = unreadRow.children[0];
  const sessionNodes = flattenFakeDom(sessionCell);
  const sessionButton = sessionNodes.find((node) => node.tagName === 'BUTTON');
  assert.ok(sessionButton, 'missing Session title button');
  assert.equal(sessionButton.textContent, 'First chat');
  assert.equal(sessionButton.getAttribute('aria-label'), 'Open Agent Chat ses_unread');
  const unreadDots = sessionNodes.filter((node) => node.className === 'agent-chat-unread-dot');
  assert.equal(unreadDots.length, 1);
  const dot = unreadDots[0];
  assert.equal(dot.getAttribute('aria-label'), 'Unread agent activity');
  assert.equal(dot.title, 'Unread agent activity');
  assert.equal(dot.textContent, '');
  assert.ok(sessionNodes.indexOf(sessionButton) < sessionNodes.indexOf(dot), 'unread dot must follow the Session title button');
  assert.equal(/Unread/.test(unreadRow.children.map((cell) => cell.textContent || '').join(' ')), false);

  const readRow = tbody.children[1];
  assert.equal(readRow.children.length, 5);
  assert.equal(flattenFakeDom(readRow.children[0]).some((node) => node.className === 'agent-chat-unread-dot'), false);

  sandbox.openedAgentChatSessionId = 'ses_unread';
  sandbox.document.hidden = false;
  sandbox.renderAgentChats();
  assert.equal(
    flattenFakeDom(tbody.children[0].children[0]).some((node) => node.className === 'agent-chat-unread-dot'),
    false,
    'open visible chat must not show its unread dot'
  );
  sandbox.openedAgentChatSessionId = '';
  sandbox.document.hidden = true;
  sandbox.renderAgentChats();
  assert.equal(
    flattenFakeDom(tbody.children[0].children[0]).some((node) => node.className === 'agent-chat-unread-dot'),
    true,
    'hidden page must keep the server unread dot'
  );
  sandbox.openedAgentChatSessionId = '';
  sandbox.document.hidden = false;

  sandbox.agentChats = { page: 1, size: 10, total: 0, chats: [] };
  sandbox.renderAgentChats();
  assert.equal(tbody.children.length, 1);
  const emptyCell = tbody.children[0].children[0];
  assert.equal(emptyCell.colSpan, 5);
  assert.equal(emptyCell.className, 'empty');
});

test('embedded Agents table dot uses the danger token, has no Unread text label and keeps stacked card layout well-formed', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dotRule = index.match(/\.agent-chat-unread-dot\s*\{([^}]*)\}/);
  assert.ok(dotRule, 'missing .agent-chat-unread-dot rule');
  assert.match(dotRule[1], /flex:\s*none/);
  assert.match(dotRule[1], /width:\s*8px/);
  assert.match(dotRule[1], /height:\s*8px/);
  assert.match(dotRule[1], /border-radius:\s*50%/);
  assert.match(dotRule[1], /background:\s*var\(--danger\)/);
  assert.equal(/\.agent-chat-unread\s*\{/.test(index), false);
  assert.equal(index.includes("'Unread agent activity'"), true);
  assert.match(index, /@media \(max-width: 48rem\) \{[\s\S]*?#agent-chats-table \{ min-width: 0; display: block;[\s\S]*?#agent-chats-table thead \{ display: none; \}[\s\S]*?#agent-chats-table td\[data-label\] \{ width: auto; align-self: stretch; align-items: center; min-height: 22px; \}[\s\S]*?#agent-chats-table td\[data-label\]::before \{ content: attr\(data-label\);/);
  assert.match(index, /sessionCell\.setAttribute\('data-label', 'Session'\)/);
  assert.match(index, /homeCell\.setAttribute\('data-label', 'Home'\)/);
  assert.match(index, /ticketsCell\.setAttribute\('data-label', 'Tickets'\)/);
  assert.match(index, /#agent-chats-table td\.agent-chat-ticket-titles \{ overflow-wrap: anywhere; \}/);
  assert.match(index, /#agent-chats-table \.agent-chat-session-title \{ flex: 1 1 auto; \}/);
});

test('Agents desktop table rows keep a uniform height with clipped status badges, while narrow cards stay content-sized', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /\.session-pill-label\s*\{[^}]*text-overflow:\s*ellipsis/);
  assert.match(index, /#agent-chats-table tbody tr\s*\{[^}]*height:\s*44px/);
  assert.match(index, /#agent-chats-table tbody td\s*\{[^}]*vertical-align:\s*middle/);
  assert.match(index, /statusCell\.className = 'agent-chat-status-cell';/);
  assert.match(index, /#agent-chats-table td\.agent-chat-status-cell\s*\{[^}]*overflow:\s*hidden/);
  assert.match(index, /#agent-chats-table td\.agent-chat-status-cell \.session-pill\s*\{[^}]*max-width:\s*100%/);
  assert.match(index, /#remote-sessions-table \.row-actions button\s*\{[^}]*padding:\s*4px 10px/);
  assert.equal(/#agent-chats-table \.row-actions/.test(index), false);
  assert.match(index, /@media \(max-width: 48rem\) \{[\s\S]*?#agent-chats-table tbody tr \{[^}]*height:\s*auto/);
  assert.match(index, /@media \(max-width: 48rem\) \{[\s\S]*?#agent-chats-table td\.agent-chat-status-cell \{ overflow: visible; \}/);
});

test('Homes table becomes stacked labeled cards at the 48rem breakpoint while desktop layout stays unchanged', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const ruleBody = (selector) => {
    const rule = rules.find((candidate) => candidate.selectors.includes(selector));
    assert.ok(rule, 'missing narrow rule for ' + selector);
    return rule.body;
  };
  assert.match(ruleBody('#home-option-table'), /min-width:\s*0/);
  assert.match(ruleBody('#home-option-table'), /display:\s*block/);
  assert.match(ruleBody('#home-option-table thead'), /display:\s*none/);
  assert.match(ruleBody('#home-option-table tbody'), /display:\s*flex/);
  assert.match(ruleBody('#home-option-table tbody'), /flex-direction:\s*column/);
  assert.match(ruleBody('#home-option-table tbody tr'), /height:\s*auto/);
  assert.match(ruleBody('#home-option-table tbody tr'), /border:\s*1px solid var\(--border-soft\)/);
  assert.match(ruleBody('#home-option-table tbody tr'), /background:\s*var\(--surface\)/);
  assert.match(ruleBody('#home-option-table td'), /display:\s*flex/);
  assert.match(ruleBody('#home-option-table td[data-label]'), /width:\s*auto/);
  assert.match(ruleBody('#home-option-table td[data-label]'), /overflow-wrap:\s*anywhere/);
  assert.match(ruleBody('#home-option-table td[data-label]::before'), /content:\s*attr\(data-label\)/);
  assert.match(ruleBody('#home-option-table td.empty'), /display:\s*block/);
  assert.match(ruleBody('#home-option-table td.empty'), /text-align:\s*center/);
  assert.match(ruleBody('#home-option-table .row-actions'), /flex-wrap:\s*wrap/);
  const rowActions = index.match(/\n  \.row-actions\s*\{([^}]*)\}/);
  assert.ok(rowActions, 'missing .row-actions rule');
  assert.match(rowActions[1], /gap:\s*8px/);
  assert.match(index, /#home-option-table \{ min-width: 52rem; \}/);
  assert.match(index, /#home-option-table th:nth-child\(1\), #home-option-table td:nth-child\(1\) \{ width: 32%; \}/);
  assert.match(index, /#home-option-table th:nth-child\(2\), #home-option-table td:nth-child\(2\) \{ width: 19%; \}/);
  assert.match(index, /#home-option-table th:nth-child\(3\), #home-option-table td:nth-child\(3\) \{ width: 19%; \}/);
  assert.match(index, /#home-option-table th:nth-child\(4\), #home-option-table td:nth-child\(4\) \{ width: 30%; \}/);
  const renderHomeOptionTableBody = extractEmbeddedFunction(index, 'function renderHomeOptionTable(entries) {');
  ['Name', 'Created At', 'Updated At', 'Actions'].forEach((label) => {
    assert.match(renderHomeOptionTableBody, new RegExp("setAttribute\\('data-label', '" + label + "'\\)"));
  });
});

test('embedded Homes tab Home Option Actions trigger, menu and CSS keep hover, focus, touch, placement and danger contracts', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const homes = index.match(/<section id="homes-view"[\s\S]*?<\/section>/);
  assert.ok(homes, 'missing homes view');
  const iconTemplate = homes[0].match(/<template id="home-option-actions-icon-template">([\s\S]*?)<\/template>/);
  assert.ok(iconTemplate, 'missing home option actions icon template');
  assert.match(iconTemplate[1], /<svg\b[^>]*\bwidth="16"[^>]*\bheight="16"/);
  assert.match(iconTemplate[1], /<svg\b[^>]*\baria-hidden="true"/);
  assert.match(iconTemplate[1], /<svg\b[^>]*\bfocusable="false"/);
  const circles = [...iconTemplate[1].matchAll(/<circle\b[^>]*\bcx="([^"]+)"[^>]*\bcy="([^"]+)"/g)];
  assert.equal(circles.length, 3, 'icon must have three dots');
  assert.equal(new Set(circles.map((match) => match[2])).size, 1, 'dots must sit on one horizontal line');
  assert.equal(new Set(circles.map((match) => match[1])).size, 3, 'dots must be distinct horizontally');

  assert.match(index, /<div id="home-option-menu" class="context-menu" role="menu" aria-label="Home Option Actions" hidden><\/div>/);
  const menuRule = index.match(/\.context-menu \{([^}]*)\}/);
  assert.ok(menuRule, 'missing .context-menu rule');
  assert.match(menuRule[1], /position:\s*fixed/);
  assert.match(menuRule[1], /background:\s*var\(--surface\)/);
  assert.match(menuRule[1], /border:\s*1px solid var\(--border\)/);
  assert.match(index, /#home-option-menu button:focus-visible \{ outline: 2px solid var\(--accent\); outline-offset: 2px; \}/);

  assert.match(index, /triggerButton\.className = 'copy-icon-button home-option-actions-toggle';/);
  assert.match(index, /triggerButton\.setAttribute\('aria-label', 'Home Option Actions'\);/);
  assert.match(index, /triggerButton\.title = 'Home Option Actions';/);
  assert.match(index, /triggerButton\.setAttribute\('aria-haspopup', 'menu'\);/);
  assert.match(index, /triggerButton\.setAttribute\('aria-expanded', 'false'\);/);
  assert.match(index, /triggerButton\.disabled = homeOptionPending;/);
  assert.match(index, /triggerButton\.addEventListener\('click', function \(\) \{\s*toggleHomeOptionMenu\(entry, triggerButton\);\s*\}\);/);
  const actionsCellBody = extractEmbeddedFunction(index, 'function homeOptionActionsCell(entry) {');
  assert.equal(/mouseenter|mouseover|pointerenter/.test(actionsCellBody), false, 'hover alone must not open the Home Option Actions menu');

  assert.match(index, /function addMenuItem\(label, onSelect\) \{/);
  assert.match(index, /addMenuItem\('Copy', function \(\) \{\s*openHomeOptionDialog\(null, entry\);\s*\}\);/);
  assert.match(index, /addMenuItem\('Edit', function \(\) \{\s*openHomeOptionDialog\(entry\);\s*\}\);/);
  const openMenuBody = extractEmbeddedFunction(index, 'function openHomeOptionMenu(entry, trigger) {');
  assert.deepEqual(
    [...openMenuBody.matchAll(/addMenuItem\('([^']+)'/g)].map((match) => match[1]),
    ['Copy', 'Edit'],
    'Home Option Actions menu must contain only Copy and Edit in order'
  );
  assert.equal(/item\.className =/.test(openMenuBody), false, 'Home Option Actions menu items take no className');
  assert.match(index, /item\.setAttribute\('role', 'menuitem'\);/);
  assert.match(index, /button\.danger \{ background: var\(--danger\); border-color: var\(--danger\); color: var\(--on-solid\); \}/);

  const hoverMedia = index.match(/\n  @media \(hover: hover\) and \(pointer: fine\) \{([\s\S]*?)\n  \}/);
  assert.ok(hoverMedia, 'missing hover-capable reveal rules');
  const restRule = hoverMedia[1].match(/\.home-option-actions-toggle\s*\{([^}]*)\}/);
  assert.ok(restRule, 'missing hidden toggle rest rule');
  assert.match(restRule[1], /opacity:\s*0/);
  assert.match(restRule[1], /pointer-events:\s*none/);
  assert.equal(/visibility:\s*hidden|display:\s*none/.test(restRule[1]), false, 'hidden trigger must stay keyboard focusable');
  const revealRule = hoverMedia[1].match(/\.home-option-row:hover \.home-option-actions-toggle,\s*\.home-option-row:focus-within \.home-option-actions-toggle,\s*\.home-option-actions-toggle\[aria-expanded="true"\]\s*\{([^}]*)\}/);
  assert.ok(revealRule, 'missing hover, focus and open reveal rule');
  assert.match(revealRule[1], /opacity:\s*1/);
  assert.match(revealRule[1], /pointer-events:\s*auto/);
  assert.ok(index.includes('@media (hover: hover) and (pointer: fine)'), 'no-hover and coarse-pointer devices must keep the trigger visible');

  const triggerRule = index.match(/\n  \.home-option-actions-toggle \{([^}]*)\}/);
  assert.ok(triggerRule, 'missing .home-option-actions-toggle placement rule');
  assert.match(triggerRule[1], /position:\s*absolute/);
  assert.match(triggerRule[1], /top:\s*4px/);
  assert.match(triggerRule[1], /right:\s*8px/);
  assert.match(index, /\.copy-icon-button:focus-visible \{ outline: 2px solid var\(--accent\); outline-offset: 2px; \}/);
  const actionsCellRule = index.match(/\n  #home-option-table td\.home-option-actions-cell \{([^}]*)\}/);
  assert.ok(actionsCellRule, 'missing desktop Home Option actions cell rule');
  assert.match(actionsCellRule[1], /position:\s*relative/);
  assert.match(actionsCellRule[1], /padding-right:\s*44px/);
  const narrowRow = narrowRules(index).find((rule) => rule.selectors.includes('#home-option-table tbody tr.home-option-row'));
  assert.ok(narrowRow, 'missing narrow card Home Option row placement rule');
  assert.match(narrowRow.body, /position:\s*relative/);
  assert.match(narrowRow.body, /padding-right:\s*44px/);
  const narrowCell = narrowRules(index).find((rule) => rule.selectors.includes('#home-option-table td.home-option-actions-cell'));
  assert.ok(narrowCell, 'missing narrow Home Option actions cell reset');
  assert.match(narrowCell.body, /position:\s*static/);
  assert.match(narrowCell.body, /padding-right:\s*0/);
});

test('embedded Homes tab Home Option Actions menu opens, closes, restores focus and closes before actions', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const switchStart = index.indexOf('async function switchTab(tab)');
  const switchEnd = index.indexOf('function refreshActiveTab()', switchStart);
  assert.ok(switchStart !== -1 && switchEnd !== -1, 'missing switchTab');
  assert.match(index.slice(switchStart, switchEnd), /if \(state\.tab === tab\) \{\s*return;\s*\}\s*closeAgentRowMenu\(\);\s*closeHomeOptionMenu\(\);/);
  const renderHomeOptionTableBody = extractEmbeddedFunction(index, 'function renderHomeOptionTable(entries) {');
  assert.match(renderHomeOptionTableBody, /^function renderHomeOptionTable\(entries\) \{\s*closeHomeOptionMenu\(\);/);
  assert.match(index, /document\.addEventListener\('click', function \(event\) \{\s*var menu = byId\('home-option-menu'\);\s*if \(!menu \|\| menu\.hidden \|\| menu\.contains\(event\.target\)\) \{\s*return;\s*\}\s*var target = event\.target;\s*if \(target && target\.closest && target\.closest\('\.home-option-actions-toggle'\)\) \{\s*return;\s*\}\s*closeHomeOptionMenu\(\);\s*\}\);/);
  assert.match(index, /document\.addEventListener\('keydown', function \(event\) \{\s*if \(event\.key !== 'Escape' \|\| byId\('home-option-menu'\)\.hidden\) \{\s*return;\s*\}\s*event\.preventDefault\(\);\s*event\.stopPropagation\(\);\s*dismissHomeOptionMenu\(\);\s*\}\);/);
  assert.match(index, /window\.addEventListener\('scroll', closeHomeOptionMenu, true\);/);
  assert.match(index, /function setHomeOptionPending\(pending\) \{[\s\S]*?if \(homeOptionPending\) \{\s*closeHomeOptionMenu\(\);\s*\}/);

  const source = [
    'var homeOptionMenuTrigger = null;',
    extractEmbeddedFunction(index, 'function closeHomeOptionMenu() {'),
    extractEmbeddedFunction(index, 'function dismissHomeOptionMenu() {'),
    extractEmbeddedFunction(index, 'function positionHomeOptionMenu(menu, trigger) {'),
    extractEmbeddedFunction(index, 'function openHomeOptionMenu(entry, trigger) {'),
    extractEmbeddedFunction(index, 'function toggleHomeOptionMenu(entry, trigger) {'),
    extractEmbeddedFunction(index, 'function setHomeOptionPending(pending) {')
  ].join('\n\n');

  let activeElement = null;
  let focusedElement = null;
  function interactiveElement(tag) {
    const listeners = {};
    let text = '';
    const element = {
      tagName: String(tag || 'div').toUpperCase(),
      children: [],
      attributes: {},
      className: '',
      title: '',
      hidden: false,
      disabled: false,
      style: {},
      isConnected: true,
      offsetWidth: 0,
      offsetHeight: 0,
      rect: { left: 0, right: 0, top: 0, bottom: 0 },
      appendChild(child) {
        element.children.push(child);
        child.parentNode = element;
        return child;
      },
      setAttribute(name, value) {
        element.attributes[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
      },
      addEventListener(type, listener) {
        listeners[type] = listener;
      },
      contains(node) {
        if (node === element) {
          return true;
        }
        return element.children.some((child) => child === node || (child.contains && child.contains(node)));
      },
      focus() {
        focusedElement = element;
        activeElement = element;
      },
      getBoundingClientRect() {
        return element.rect;
      },
      click() {
        if (element.disabled) {
          return;
        }
        if (listeners.click) {
          listeners.click({ target: element });
        }
      }
    };
    Object.defineProperty(element, 'textContent', {
      get() { return text; },
      set(value) {
        text = String(value);
        element.children = [];
      }
    });
    return element;
  }

  const menu = interactiveElement('div');
  menu.hidden = true;
  menu.offsetWidth = 140;
  menu.offsetHeight = 120;
  const trigger = interactiveElement('button');
  trigger.setAttribute('aria-label', 'Home Option Actions');
  trigger.setAttribute('aria-expanded', 'false');
  trigger.rect = { left: 800, right: 980, top: 20, bottom: 44 };
  const trigger2 = interactiveElement('button');
  trigger2.setAttribute('aria-label', 'Home Option Actions');
  trigger2.setAttribute('aria-expanded', 'false');
  trigger2.rect = { left: 30, right: 230, top: 100, bottom: 124 };
  const triggers = [trigger, trigger2];
  const elements = {
    'home-option-menu': menu,
    'home-option-add': interactiveElement('button'),
    'home-option-cancel': interactiveElement('button'),
    'home-option-save': interactiveElement('button'),
    'home-option-delete': interactiveElement('button')
  };
  const actionCalls = [];
  function recordAction(name, args) {
    actionCalls.push({
      name,
      args,
      menuHidden: menu.hidden,
      menuItems: menu.children.length,
      expanded: triggers[0].getAttribute('aria-expanded')
    });
  }
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: {
      createElement: interactiveElement,
      get activeElement() { return activeElement; },
      set activeElement(value) { activeElement = value; },
      querySelectorAll(selector) {
        if (selector === '#home-options .row-actions button' || selector === '#home-options .home-option-actions-toggle') {
          return triggers;
        }
        return [];
      }
    },
    window: { innerWidth: 1000, innerHeight: 800 },
    byId(id) {
      return elements[id] || null;
    },
    openHomeOptionDialog() {
      recordAction('openHomeOptionDialog', Array.prototype.slice.call(arguments));
    },
    syncHomeOptionNewChatButtons() {},
    homeOptionPending: false
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#home-option-menu' });

  const entry = { id: 'h1', name: 'Alpha home' };
  const entry2 = { id: 'h2', name: 'Beta home' };

  sandbox.toggleHomeOptionMenu(entry, trigger);
  assert.equal(menu.hidden, false);
  assert.equal(trigger.getAttribute('aria-expanded'), 'true');
  assert.deepEqual(menu.children.map((item) => item.textContent), ['Copy', 'Edit']);
  assert.equal(menu.children.every((item) => item.getAttribute('role') === 'menuitem'), true);
  assert.equal(menu.children.every((item) => item.className === ''), true);
  assert.equal(menu.children.every((item) => item.disabled === false), true);
  assert.equal(focusedElement, menu.children[0]);
  assert.equal(menu.style.left, '840px');
  assert.equal(menu.style.top, '48px');

  trigger2.rect = { left: 30, right: 30, top: 790, bottom: 790 };
  sandbox.toggleHomeOptionMenu(entry2, trigger2);
  assert.equal(menu.hidden, false);
  assert.equal(trigger.getAttribute('aria-expanded'), 'false');
  assert.equal(trigger2.getAttribute('aria-expanded'), 'true');
  assert.equal(menu.style.left, '0px');
  assert.equal(menu.style.top, '680px');
  assert.equal(menu.children.length, 2);
  assert.equal(focusedElement, menu.children[0]);

  sandbox.toggleHomeOptionMenu(entry2, trigger2);
  assert.equal(menu.hidden, true);
  assert.equal(trigger2.getAttribute('aria-expanded'), 'false');
  assert.equal(menu.children.length, 0);

  trigger.rect = { left: 800, right: 980, top: 20, bottom: 44 };
  actionCalls.length = 0;
  sandbox.toggleHomeOptionMenu(entry, trigger);
  menu.children[0].click();
  assert.deepEqual(actionCalls[0], {
    name: 'openHomeOptionDialog',
    args: [null, entry],
    menuHidden: true,
    menuItems: 0,
    expanded: 'false'
  });
  sandbox.toggleHomeOptionMenu(entry, trigger);
  menu.children[1].click();
  assert.deepEqual(actionCalls[1], {
    name: 'openHomeOptionDialog',
    args: [entry],
    menuHidden: true,
    menuItems: 0,
    expanded: 'false'
  });

  sandbox.toggleHomeOptionMenu(entry, trigger);
  activeElement = menu.children[0];
  sandbox.dismissHomeOptionMenu();
  assert.equal(menu.hidden, true);
  assert.equal(trigger.getAttribute('aria-expanded'), 'false');
  assert.equal(activeElement, trigger);

  sandbox.toggleHomeOptionMenu(entry, trigger);
  sandbox.setHomeOptionPending(true);
  assert.equal(menu.hidden, true);
  assert.equal(menu.children.length, 0);
  assert.equal(trigger.getAttribute('aria-expanded'), 'false');
  assert.equal(trigger.disabled, true);
  assert.equal(trigger2.disabled, true);
  assert.equal(elements['home-option-add'].disabled, true);
  assert.equal(elements['home-option-delete'].disabled, true);
  sandbox.toggleHomeOptionMenu(entry, trigger);
  assert.equal(menu.hidden, true);
  sandbox.setHomeOptionPending(false);
  assert.equal(trigger.disabled, false);
  assert.equal(elements['home-option-delete'].disabled, false);
  sandbox.toggleHomeOptionMenu(entry, trigger);
  assert.equal(menu.hidden, false);
  assert.equal(menu.children.every((item) => item.disabled === false), true);
});

test('embedded Homes tab New Chat button uses compact sizing scoped to Home Option entries', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rule = index.match(/#home-option-table \.home-new-chat-button \{([^}]*)\}/);
  assert.ok(rule, 'missing Home Option New Chat compact sizing rule');
  assert.match(rule[1], /padding:\s*2px 8px/);
  assert.match(rule[1], /font-size:\s*12px/);
  assert.equal(index.match(/\.home-new-chat-button\s*\{/g).length, 1, 'only the scoped Home Option New Chat rule may size the button');
});

test('embedded Homes tab renders labeled card cells with New Chat and an actions trigger and keeps the empty state', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = [
    extractEmbeddedFunction(index, 'function renderHomeOptionTable(entries) {'),
    extractEmbeddedFunction(index, 'function homeOptionActionsCell(entry) {'),
    extractEmbeddedFunction(index, 'function cutCell(text, tooltip) {'),
    extractEmbeddedFunction(index, 'function timeCell(value) {')
  ].join('\n\n');
  const tbody = fakeDomElement('tbody');
  const elements = { 'home-options': tbody };
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { createElement: fakeDomElement },
    byId(id) {
      if (!elements[id]) {
        elements[id] = fakeDomElement('div');
      }
      return elements[id];
    },
    homeOptionPending: false,
    closeHomeOptionMenu() {},
    openHomeOptionDialog() {},
    deleteHomeOption() {},
    newHomeOptionChat() {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#home-options-list' });
  sandbox.renderHomeOptionTable([
    { id: 'h1', name: 'Alpha home', absolutePath: '/Users/me/alpha', createdAt: 1700000000000, updatedAt: 1700000001000 },
    { id: 'h2', name: 'Beta home', createdAt: 1700000002000, updatedAt: 1700000003000 }
  ]);

  assert.equal(tbody.children.length, 2);
  const firstRow = tbody.children[0];
  assert.equal(firstRow.className, 'home-option-row');
  assert.equal(firstRow.children.length, 4);
  assert.deepEqual(firstRow.children.map((cell) => cell.getAttribute('data-label')), ['Name', 'Created At', 'Updated At', 'Actions']);
  assert.equal(firstRow.children[0].textContent, 'Alpha home');
  assert.equal(firstRow.children[1].className, 'time');
  assert.equal(firstRow.children[2].className, 'time');
  const actionsCell = firstRow.children[3];
  assert.equal(actionsCell.className, 'home-option-actions-cell');
  assert.equal(actionsCell.children.length, 1);
  assert.equal(actionsCell.children[0].className, 'row-actions');
  const firstButtons = flattenFakeDom(actionsCell).filter((node) => node.tagName === 'BUTTON');
  assert.equal(firstButtons.some((button) => ['Copy', 'Edit', 'Delete'].includes(button.textContent)), false);
  const newChatButton = firstButtons.find((button) => button.textContent === 'New Chat');
  assert.ok(newChatButton, 'missing New Chat button for entry with an absolute path');
  assert.equal(newChatButton.className, 'home-new-chat-button');
  assert.equal(newChatButton.disabled, false);
  const firstTrigger = firstButtons.find((button) => button.getAttribute('aria-label') === 'Home Option Actions');
  assert.ok(firstTrigger, 'missing Home Option Actions trigger');
  assert.equal(firstTrigger.className, 'copy-icon-button home-option-actions-toggle');
  assert.equal(firstTrigger.title, 'Home Option Actions');
  assert.equal(firstTrigger.getAttribute('aria-label'), 'Home Option Actions');
  assert.equal(firstTrigger.getAttribute('aria-haspopup'), 'menu');
  assert.equal(firstTrigger.getAttribute('aria-expanded'), 'false');
  assert.equal(firstTrigger.disabled, false);

  const secondButtons = flattenFakeDom(tbody.children[1]).filter((node) => node.tagName === 'BUTTON');
  assert.deepEqual(secondButtons.map((button) => button.textContent), ['']);
  assert.equal(secondButtons[0].getAttribute('aria-label'), 'Home Option Actions');

  sandbox.homeOptionPending = true;
  sandbox.renderHomeOptionTable([{ id: 'h1', name: 'Alpha home', absolutePath: '/Users/me/alpha', createdAt: 1700000000000, updatedAt: 1700000001000 }]);
  const pendingButtons = flattenFakeDom(tbody.children[0].children[3]).filter((node) => node.tagName === 'BUTTON');
  assert.equal(pendingButtons.length, 2);
  assert.equal(pendingButtons.every((button) => button.disabled === true), true);

  sandbox.homeOptionPending = false;
  sandbox.renderHomeOptionTable([]);
  assert.equal(tbody.children.length, 1);
  const emptyRow = tbody.children[0];
  assert.equal(emptyRow.children.length, 1);
  const emptyCell = emptyRow.children[0];
  assert.equal(emptyCell.colSpan, 4);
  assert.equal(emptyCell.className, 'empty');
  assert.equal(emptyCell.textContent, 'No home options yet.');
  assert.deepEqual(flattenFakeDom(emptyRow).filter((node) => node.tagName === 'BUTTON'), []);
});

test('embedded Homes tab Home Option Edit dialog footer places a hidden danger Delete left and keeps the Add/Copy footer', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="home-option-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing Home Option dialog');
  const footer = dialog[1].match(/<footer class="dialog-footer">([\s\S]*?)<\/footer>/);
  assert.ok(footer, 'missing Home Option dialog footer');
  const buttons = [...footer[1].matchAll(/<button\b[^>]*\bid="([^"]+)"[^>]*>([^<]*)<\/button>/g)].map((match) => ({
    id: match[1],
    markup: match[0],
    text: match[2].trim()
  }));
  assert.deepEqual(buttons.map((button) => button.id), ['home-option-delete', 'home-option-cancel', 'home-option-save']);
  assert.deepEqual(buttons.map((button) => button.text), ['Delete', 'Cancel', 'Save']);
  assert.match(buttons[0].markup, /\bclass="danger"/);
  assert.match(buttons[0].markup, /\btype="button"/);
  assert.match(buttons[0].markup, /\bhidden\b/);
  assert.match(buttons[1].markup, /\btype="button"/);
  assert.match(buttons[2].markup, /\bclass="primary"/);
  assert.match(buttons[2].markup, /\btype="submit"/);
  assert.match(index, /#home-option-delete \{ margin-right: auto; \}/);
  assert.match(index, /#home-option-delete:focus-visible \{ outline: 2px solid var\(--accent\); outline-offset: 2px; \}/);
  const footerRule = index.match(/\n  \.dialog-footer \{([^}]*)\}/);
  assert.ok(footerRule, 'missing .dialog-footer rule');
  assert.match(footerRule[1], /display:\s*flex/);
  assert.match(footerRule[1], /justify-content:\s*flex-end/);
  assert.match(footerRule[1], /gap:\s*8px/);
  assert.match(index, /button\.danger \{ background: var\(--danger\); border-color: var\(--danger\); color: var\(--on-solid\); \}/);
});

test('embedded Homes tab Edit dialog shows Delete only in Edit mode and disables it while pending', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeHomeOptionDialogHarness(index);
  const entry = { id: 'h1', name: 'Alpha', absolutePath: '/tmp/alpha', extraPrompt: 'prompt' };

  harness.elements['home-option-delete'].hidden = true;
  harness.sandbox.openHomeOptionDialog(entry);
  assert.equal(harness.elements['home-option-delete'].hidden, false);
  assert.equal(harness.elements['home-option-delete'].disabled, false);
  assert.equal(harness.elements['home-option-dialog-title'].textContent, 'Edit Home');
  assert.equal(harness.elements['home-option-save'].textContent, 'Save');
  assert.equal(harness.elements['home-option-name'].value, 'Alpha');

  harness.elements['home-option-delete'].hidden = false;
  harness.sandbox.openHomeOptionDialog(null);
  assert.equal(harness.elements['home-option-delete'].hidden, true);
  assert.equal(harness.elements['home-option-dialog-title'].textContent, 'Add Home');
  assert.equal(harness.elements['home-option-save'].textContent, 'Add');

  harness.elements['home-option-delete'].hidden = false;
  harness.sandbox.openHomeOptionDialog(null, entry);
  assert.equal(harness.elements['home-option-delete'].hidden, true);
  assert.equal(harness.elements['home-option-name'].value, '');
  assert.equal(harness.elements['home-option-absolute-path'].value, '/tmp/alpha');
  assert.equal(harness.elements['home-option-extra-prompt'].value, 'prompt');

  harness.sandbox.setHomeOptionPending(true);
  assert.equal(harness.elements['home-option-delete'].disabled, true);
  assert.equal(harness.elements['home-option-cancel'].disabled, true);
  assert.equal(harness.elements['home-option-save'].disabled, true);
  assert.equal(harness.elements['home-option-add'].disabled, true);
  harness.sandbox.setHomeOptionPending(false);
  assert.equal(harness.elements['home-option-delete'].disabled, false);
  assert.equal(harness.elements['home-option-cancel'].disabled, false);
  assert.equal(harness.elements['home-option-save'].disabled, false);
  assert.equal(harness.elements['home-option-add'].disabled, false);
});

test('embedded Homes tab Edit dialog Delete cancel returns to the Edit dialog with entered fields intact', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeHomeOptionDialogHarness(index, { wireDelete: true, confirmAnswer: false });
  const entry = { id: 'h1', name: 'Alpha', absolutePath: '/tmp/alpha', extraPrompt: 'old prompt' };
  harness.sandbox.openHomeOptionDialog(entry);
  harness.elements['home-option-name'].value = 'Alpha Changed';
  harness.elements['home-option-absolute-path'].value = '/tmp/changed';
  harness.elements['home-option-extra-prompt'].value = 'new prompt';

  harness.elements['home-option-delete'].click();
  await harness.settle();

  assert.equal(harness.records.confirm.length, 1);
  assert.equal(harness.records.confirm[0].title, 'Delete Home Option');
  assert.equal(harness.records.confirm[0].okLabel, 'Delete');
  assert.equal(harness.records.confirm[0].danger, true);
  assert.match(harness.records.confirm[0].message, /Alpha/);
  assert.equal(harness.records.posts.length, 0);
  assert.equal(harness.elements['home-option-dialog'].open, true);
  assert.equal(harness.sandbox.editingHomeOption, entry);
  assert.equal(harness.elements['home-option-name'].value, 'Alpha Changed');
  assert.equal(harness.elements['home-option-absolute-path'].value, '/tmp/changed');
  assert.equal(harness.elements['home-option-extra-prompt'].value, 'new prompt');
  assert.equal(harness.elements['home-option-delete'].disabled, false);
  assert.equal(harness.elements['home-option-cancel'].disabled, false);
  assert.equal(harness.elements['home-option-save'].disabled, false);
  assert.equal(harness.elements['home-option-add'].disabled, false);
  assert.equal(harness.elements['home-option-delete'].hidden, false);
  assert.deepEqual(harness.records.closed, []);
  assert.deepEqual(harness.records.refresh, []);
  assert.equal(harness.records.filter.length, 0);
});

test('embedded Homes tab Edit dialog Delete confirm disables controls while pending, then deletes, closes and refreshes', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pendingPost = deferredPromise();
  const harness = makeHomeOptionDialogHarness(index, { wireDelete: true, confirmAnswer: true, postPromise: pendingPost.promise });
  const entry = { id: 'h1', name: 'Alpha', absolutePath: '/tmp/alpha', extraPrompt: 'old prompt' };
  harness.sandbox.openHomeOptionDialog(entry);

  harness.elements['home-option-delete'].click();
  await harness.settle();

  assert.equal(harness.records.confirm.length, 1);
  assert.deepEqual(JSON.parse(JSON.stringify(harness.records.posts)), [{ url: '/home-option/delete', payload: { id: 'h1' } }]);
  assert.equal(harness.elements['home-option-delete'].disabled, true);
  assert.equal(harness.elements['home-option-cancel'].disabled, true);
  assert.equal(harness.elements['home-option-save'].disabled, true);
  assert.equal(harness.elements['home-option-add'].disabled, true);
  assert.equal(harness.elements['home-option-dialog'].open, true);

  pendingPost.resolve({});
  await harness.settle();

  assert.equal(harness.elements['home-option-dialog'].open, false);
  assert.equal(harness.sandbox.editingHomeOption, null);
  assert.deepEqual(harness.records.refresh, [2]);
  assert.equal(harness.records.filter.length, 1);
  assert.equal(harness.elements['home-option-delete'].disabled, false);
  assert.equal(harness.elements['home-option-cancel'].disabled, false);
  assert.equal(harness.elements['home-option-save'].disabled, false);
  assert.equal(harness.elements['home-option-add'].disabled, false);
  assert.equal(harness.elements['home-option-delete'].hidden, false);
});

test('embedded Homes tab Edit dialog Delete failure shows the dialog error and keeps the Edit dialog open', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeHomeOptionDialogHarness(index, { wireDelete: true, confirmAnswer: true, postError: new Error('delete failed') });
  const entry = { id: 'h1', name: 'Alpha', absolutePath: '/tmp/alpha', extraPrompt: 'old prompt' };
  harness.sandbox.openHomeOptionDialog(entry);
  harness.elements['home-option-name'].value = 'Alpha Changed';

  harness.elements['home-option-delete'].click();
  await harness.settle();

  assert.equal(harness.elements['home-option-dialog'].open, true);
  assert.equal(harness.sandbox.editingHomeOption, entry);
  assert.equal(harness.elements['home-option-form-error'].hidden, false);
  assert.equal(harness.elements['home-option-form-error'].textContent, 'delete failed');
  assert.equal(harness.elements['home-option-error'].hidden, true);
  assert.equal(harness.elements['home-option-name'].value, 'Alpha Changed');
  assert.deepEqual(harness.records.refresh, []);
  assert.equal(harness.records.filter.length, 0);
  assert.equal(harness.elements['home-option-delete'].disabled, false);
  assert.equal(harness.elements['home-option-delete'].hidden, false);
});

test('agent chat message helpers normalize pages, merge older cursors and validate composer state', () => {
  const page = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    messages: [
      null,
      { id: 'm1', role: 'user', text: '  hello  ', createdAt: 10 },
      { id: 'm2', role: 'assistant', text: '**answer**' },
      { id: 'm3', role: 'system', text: 'hidden' },
      { id: '', role: 'user', text: 'missing id' },
      { id: 'm4', role: 'assistant' },
      { id: 'm5', role: 'user', text: 'later', createdAt: 'bad' }
    ],
    nextCursor: '  older-token  ',
    pendingForms: [{ id: 'frm_1' }]
  });
  assert.equal(page.sessionId, 'ses_a');
  assert.deepEqual(page.messages, [
    { id: 'm1', role: 'user', text: '  hello  ', createdAt: 10 },
    { id: 'm2', role: 'assistant', text: '**answer**', createdAt: 0 },
    { id: 'm5', role: 'user', text: 'later', createdAt: 0 }
  ]);
  assert.equal(page.nextCursor, 'older-token');
  assert.deepEqual(page.pendingForms, [{ id: 'frm_1' }]);
  assert.deepEqual(page.settledForms, []);
  assert.deepEqual(logic.agentChatMessagesData(null), {
    sessionId: '',
    maxImages: 0,
    messages: [],
    queuedMessages: [],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  });
  assert.deepEqual(logic.agentChatMessagesData({ messages: 'nope', nextCursor: '   ', pendingForms: null }), {
    sessionId: '',
    maxImages: 0,
    messages: [],
    queuedMessages: [],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  });

  const merged = logic.agentChatMergeMessages(
    [{ id: 'm2', role: 'user', text: 'two', createdAt: 2 }, { id: 'm3', role: 'assistant', text: 'three', createdAt: 3 }],
    [{ id: 'm0', role: 'user', text: 'zero', createdAt: 0 }, { id: 'm1', role: 'assistant', text: 'one', createdAt: 1 }, { id: 'm2', role: 'user', text: 'duplicate', createdAt: 2 }]
  );
  assert.deepEqual(merged, [
    { id: 'm0', role: 'user', text: 'zero', createdAt: 0 },
    { id: 'm1', role: 'assistant', text: 'one', createdAt: 1 },
    { id: 'm2', role: 'user', text: 'two', createdAt: 2 },
    { id: 'm3', role: 'assistant', text: 'three', createdAt: 3 }
  ]);
  assert.deepEqual(logic.agentChatMergeMessages(null, [{ id: 'm1', role: 'user', text: 'a' }]), [
    { id: 'm1', role: 'user', text: 'a', createdAt: 0 }
  ]);
  assert.deepEqual(logic.agentChatMergeMessages([], null), []);

  assert.equal(logic.agentChatMessagesUrl(' ses_a ', ''), '/ticket/agent-chats/messages?sessionId=ses_a');
  assert.equal(
    logic.agentChatMessagesUrl('ses_a', ' older page '),
    '/ticket/agent-chats/messages?sessionId=ses_a&cursor=older%20page'
  );
  assert.equal(logic.agentChatMessagesUrl('   ', 'older'), '');

  assert.equal(logic.agentChatInputDisabled(false, false), true);
  assert.equal(logic.agentChatInputDisabled(false, true), true);
  assert.equal(logic.agentChatInputDisabled(true, true), true);
  assert.equal(logic.agentChatInputDisabled(true, false), false);
  assert.equal(logic.agentChatInputDisabled(undefined, false), true);

  assert.equal(logic.agentChatLoadOlderDue(48, 48, 'older', false), true);
  assert.equal(logic.agentChatLoadOlderDue(0, 48, 'older', false), true);
  assert.equal(logic.agentChatLoadOlderDue(49, 48, 'older', false), false);
  assert.equal(logic.agentChatLoadOlderDue(0, 48, 'older', true), false);
  assert.equal(logic.agentChatLoadOlderDue(0, 48, null, false), false);
  assert.equal(logic.agentChatLoadOlderDue(0, 48, '   ', false), false);

  assert.deepEqual(logic.agentChatButtonState({ agentChatSessionId: 'ses_a' }, false), { visible: true, disabled: false });
  assert.deepEqual(logic.agentChatButtonState({ agentChatSessionId: 'ses_a' }, true), { visible: true, disabled: true });
  assert.deepEqual(logic.agentChatButtonState({ agentChatSessionId: '  ' }, false), { visible: false, disabled: true });
  assert.deepEqual(logic.agentChatButtonState(null, false), { visible: false, disabled: true });

  assert.deepEqual(logic.agentChatErrorView({ code: 'AGENT_SERVICE_UNAVAILABLE', message: 'x' }), {
    unavailable: true,
    retryVisible: true,
    message: 'OpenCode service is offline. Retry when the service is running.'
  });
  assert.deepEqual(logic.agentChatErrorView({ code: 'AGENT_SESSION_NOT_FOUND', message: 'x' }), {
    unavailable: true,
    retryVisible: true,
    message: 'The opencode session is no longer available.'
  });
  assert.deepEqual(logic.agentChatErrorView({ code: 'AGENT_CHAT_NOT_FOUND', message: 'x' }), {
    unavailable: true,
    retryVisible: true,
    message: 'This Agent Chat is no longer available.'
  });
  assert.deepEqual(logic.agentChatErrorView({ message: 'upstream said no' }), {
    unavailable: true,
    retryVisible: true,
    message: 'upstream said no'
  });
  assert.deepEqual(logic.agentChatErrorView(null), {
    unavailable: true,
    retryVisible: true,
    message: 'Failed to load Agent Chat.'
  });
  assert.deepEqual(logic.agentChatErrorView(null, 'Failed to load diff.'), {
    unavailable: true,
    retryVisible: true,
    message: 'Failed to load diff.'
  });
  assert.deepEqual(logic.agentChatErrorView({ code: 'AGENT_CHAT_FAILED', message: '   ' }, 'Failed to load diff.'), {
    unavailable: true,
    retryVisible: true,
    message: 'Failed to load diff.'
  });
});

test('agentChatMessagesData preserves user and queued image metadata while dropping malformed or assistant images', () => {
  const shot = {
    id: 'msg_1:0',
    filename: 'shot.png',
    contentType: 'image/png',
    size: 123,
    url: '/ticket/agent-chats/image?sessionId=ses_a&messageId=msg_1&index=0&cursor=page-2'
  };
  const queuedShot = {
    id: 'inq_1:0',
    filename: 'queued.jpg',
    contentType: 'image/jpeg',
    size: 45,
    url: '/ticket/agent-chats/image?sessionId=ses_a&messageId=inq_1&index=0&queued=true'
  };
  const page = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    messages: [
      {
        id: 'msg_1',
        role: 'user',
        text: '[image1]',
        createdAt: 1,
        images: [
          null,
          { id: '', filename: 'bad.png', contentType: 'image/png', size: 1, url: '/x' },
          { id: 'msg_1:9', filename: 'no-url.png', contentType: 'image/png', size: 1, url: '' },
          shot
        ]
      },
      {
        id: 'msg_2',
        role: 'assistant',
        text: 'answer',
        createdAt: 2,
        images: [queuedShot]
      },
      { id: 'msg_3', role: 'user', text: 'plain', createdAt: 3 }
    ],
    queuedMessages: [
      { id: 'inq_1', role: 'user', text: 'Images sent', createdAt: 4, images: [queuedShot] }
    ]
  });
  assert.deepEqual(page.messages[0].images, [shot]);
  assert.equal(page.messages[1].images, undefined);
  assert.equal(page.messages[2].images, undefined);
  assert.deepEqual(page.queuedMessages[0].images, [queuedShot]);
});

test('agentChatMergeMessages and agentChatMergeLiveMessages preserve images across pagination and live updates', () => {
  const image = {
    id: 'msg_2:0',
    filename: 'older.png',
    contentType: 'image/png',
    size: 10,
    url: '/ticket/agent-chats/image?sessionId=ses_a&messageId=msg_2&index=0&cursor=older'
  };
  const older = [
    { id: 'msg_1', role: 'user', text: 'first', createdAt: 1 },
    { id: 'msg_2', role: 'user', text: 'Images sent', createdAt: 2, images: [image] }
  ];
  const current = [
    { id: 'msg_3', role: 'assistant', text: 'streaming snapshot', createdAt: 3 }
  ];
  const merged = logic.agentChatMergeMessages(current, older);
  assert.deepEqual(merged.map((message) => message.id), ['msg_1', 'msg_2', 'msg_3']);
  assert.deepEqual(merged[1].images, [image]);

  let live = logic.agentChatEmptyLive();
  live = logic.agentChatApplyDelta(live, {
    sessionId: 'ses_a',
    type: 'delta',
    assistantMessageId: 'msg_3',
    ordinal: 0,
    delta: ' snapshot more'
  });
  const liveMerged = logic.agentChatMergeLiveMessages(merged, live);
  assert.equal(liveMerged.find((message) => message.id === 'msg_3').text, 'streaming snapshot more');
  assert.deepEqual(liveMerged.find((message) => message.id === 'msg_2').images, [image]);
  assert.deepEqual(logic.agentChatPruneQueuedMessages([{ id: 'q1', role: 'user', text: 'Images sent', images: [image] }], []), [
    { id: 'q1', role: 'user', text: 'Images sent', createdAt: 0, images: [image] }
  ]);
});

test('agentChatPruneQueuedMessages drops ids delivered into older pages and preserves still-queued order', () => {
  const queued = [
    { id: 'q1', role: 'user', text: 'first queued', createdAt: 10 },
    { id: 'q2', role: 'user', text: 'second queued', createdAt: 20 },
    { id: 'q3', role: 'user', text: 'third queued', createdAt: 30 }
  ];
  const older = [
    { id: 'm0', role: 'user', text: 'older', createdAt: 0 },
    { id: 'q2', role: 'user', text: 'delivered', createdAt: 20 }
  ];
  assert.deepEqual(
    logic.agentChatPruneQueuedMessages(queued, older).map((message) => message.id),
    ['q1', 'q3']
  );
  assert.deepEqual(
    logic.agentChatPruneQueuedMessages(queued, null).map((message) => message.id),
    ['q1', 'q2', 'q3']
  );
  assert.deepEqual(logic.agentChatPruneQueuedMessages(null, older), []);
  assert.deepEqual(logic.agentChatPruneQueuedMessages([{ id: '', role: 'user', text: 'bad' }], older), []);
});

test('agentChatNewSendId returns unique ids with the opencode msg_ prefix', () => {
  const ids = new Set();
  for (let i = 0; i < 50; i++) {
    const id = logic.agentChatNewSendId();
    assert.match(id, /^msg_[A-Za-z0-9_-]+$/);
    assert.equal(ids.has(id), false, 'duplicate id ' + id);
    ids.add(id);
  }
});

test('agentChatNewSendId falls back to Math.random without crypto', () => {
  const source = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/ticket-logic.js'), 'utf8');
  const sandbox = { crypto: undefined };
  vm.runInNewContext(source, sandbox);
  const id = sandbox.TicketboxTicketLogic.agentChatNewSendId();
  assert.match(id, /^msg_[A-Za-z0-9_-]+$/);
  assert.equal(id.length > 4, true);
});

test('agentChatSendIsPrompt treats image sends and non-slash text as normal prompts', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  assert.equal(logic.agentChatSendIsPrompt('hello', []), true);
  assert.equal(logic.agentChatSendIsPrompt('  hello  ', null), true);
  assert.equal(logic.agentChatSendIsPrompt('  /review main  ', []), false);
  assert.equal(logic.agentChatSendIsPrompt('/compact', []), false);
  assert.equal(logic.agentChatSendIsPrompt('/', []), false);
  assert.equal(logic.agentChatSendIsPrompt('  /compact  ', [image('img-a')]), true);
  assert.equal(logic.agentChatSendIsPrompt('', [image('img-a')]), true);
  assert.equal(logic.agentChatSendIsPrompt('', []), true);
  assert.equal(logic.agentChatSendIsPrompt(null, null), true);
});

test('agentChatExitAction treats trimmed case-insensitive exit without images as Exit and closes only a closable chat', () => {
  const image = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  const ticketChat = {
    sessionId: 'ses_ticket',
    running: true,
    canCloseTmux: true,
    attachedTicketIds: ['t1'],
    attachedTickets: [{ id: 't1', title: 'One', home: 'repo' }]
  };
  const homeChat = {
    sessionId: 'ses_home',
    running: false,
    canCloseTmux: true,
    homeAttached: true,
    attachedTicketIds: []
  };
  assert.equal(logic.agentChatExitAction('exit', [], ticketChat), 'close');
  assert.equal(logic.agentChatExitAction('  EXIT  ', null, ticketChat), 'close');
  assert.equal(logic.agentChatExitAction('ExIt', [], homeChat), 'close');

  assert.equal(logic.agentChatExitAction('exit', [], {
    sessionId: 'ses_closed',
    running: true,
    canCloseTmux: false,
    attachedTicketIds: ['t1']
  }), 'ignore');
  assert.equal(logic.agentChatExitAction('exit', [], {
    sessionId: 'ses_missing_state',
    attachedTicketIds: ['t1']
  }), 'ignore');
  assert.equal(logic.agentChatExitAction('exit', [], {
    sessionId: 'ses_unattached',
    running: true,
    canCloseTmux: true,
    attachedTicketIds: []
  }), 'ignore');
  assert.equal(logic.agentChatExitAction('exit', [], null), 'ignore');
  assert.equal(logic.agentChatExitAction('exit', [], undefined), 'ignore');

  for (const text of ['hello', 'exit please', 'please exit', '/exit', 'quit', ':q', '', 'exit\nmore']) {
    assert.equal(logic.agentChatExitAction(text, [], ticketChat), 'send', JSON.stringify(text));
  }
  assert.equal(logic.agentChatExitAction('exit', [image], ticketChat), 'send');
  assert.equal(logic.agentChatExitAction('  EXIT  ', [image], ticketChat), 'send');
  assert.equal(logic.agentChatExitAction(null, null, ticketChat), 'send');
});

test('agentChatPrunePendingSends drops matched ids from messages and queuedMessages and keeps unmatched order', () => {
  const pending = [
    { id: 'msg_1', role: 'user', text: 'one', createdAt: 1, queued: true },
    { id: 'msg_2', role: 'user', text: 'two', createdAt: 2, queued: true },
    { id: 'msg_3', role: 'user', text: 'three', createdAt: 3, queued: true }
  ];
  const snapshot = JSON.parse(JSON.stringify(pending));
  const messages = [{ id: 'msg_2', role: 'assistant', text: 'delivered' }];
  const queued = [{ id: 'msg_3', role: 'user', text: 'queued' }];
  const result = logic.agentChatPrunePendingSends(pending, messages, queued);
  assert.deepEqual(result.map((entry) => entry.id), ['msg_1']);
  assert.deepEqual(result, [pending[0]]);
  assert.deepEqual(pending, snapshot);
  assert.deepEqual(
    logic.agentChatPrunePendingSends(pending, null, null).map((entry) => entry.id),
    ['msg_1', 'msg_2', 'msg_3']
  );
  assert.deepEqual(logic.agentChatPrunePendingSends(null, messages, queued), []);
  assert.deepEqual(logic.agentChatPrunePendingSends('bad', messages, queued), []);
  assert.deepEqual(
    logic.agentChatPrunePendingSends([{ id: '' }, null, 'bad', { id: 'msg_9' }], [{ id: 'msg_9' }], []),
    []
  );
});

test('agentChatSendDisplayText trims text and falls back to Images sent for image-only sends', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  assert.equal(logic.agentChatSendDisplayText('  hello  ', []), 'hello');
  assert.equal(logic.agentChatSendDisplayText('  hello  ', [image('img-a')]), 'hello');
  assert.equal(logic.agentChatSendDisplayText('   ', [image('img-a')]), 'Images sent');
  assert.equal(logic.agentChatSendDisplayText('', [image('img-a')]), 'Images sent');
  assert.equal(logic.agentChatSendDisplayText('', []), '');
  assert.equal(logic.agentChatSendDisplayText(null, null), '');
});

test('agentChatMessagesData normalizes queuedMessages separately from message history', () => {
  const page = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    messages: [{ id: 'm1', role: 'user', text: 'history user', createdAt: 1 }],
    queuedMessages: [
      null,
      { id: 'q1', role: 'user', text: 'Images sent', createdAt: 10 },
      { id: 'q2', role: 'user', text: 'second queued', createdAt: 20 },
      { id: 'q3', role: 'assistant', text: 'not a queued user message', createdAt: 30 },
      { id: '', role: 'user', text: 'missing id', createdAt: 40 },
      { id: 'q4', role: 'user', text: 'no createdAt', createdAt: 'bad' }
    ]
  });
  assert.deepEqual(page.messages, [{ id: 'm1', role: 'user', text: 'history user', createdAt: 1 }]);
  assert.deepEqual(page.queuedMessages, [
    { id: 'q1', role: 'user', text: 'Images sent', createdAt: 10 },
    { id: 'q2', role: 'user', text: 'second queued', createdAt: 20 },
    { id: 'q4', role: 'user', text: 'no createdAt', createdAt: 0 }
  ]);
  assert.deepEqual(logic.agentChatMessagesData(null).queuedMessages, []);
  assert.deepEqual(logic.agentChatMessagesData({ queuedMessages: 'bad' }).queuedMessages, []);
});

test('agentChatQueuedDisplayList keeps server queued cancelable and pending sends non-cancelable', () => {
  assert.equal(typeof logic.agentChatQueuedDisplayMessages, 'function');
  const result = logic.agentChatQueuedDisplayMessages(
    [{ id: 'u1', role: 'user', text: 'history' }],
    [
      { id: 'u1', role: 'user', text: 'duplicate history', createdAt: 1 },
      { id: 'q1', role: 'user', text: 'first queued', createdAt: 10 },
      { id: 'q1', role: 'user', text: 'duplicate queued', createdAt: 11 }
    ],
    [
      { id: 'q1', role: 'user', text: 'duplicate pending', createdAt: 12, queued: true },
      { id: 'msg_pending', role: 'user', text: 'pending prompt', createdAt: 13, queued: true }
    ]
  );
  assert.deepEqual(result.map((message) => ({ id: message.id, queued: message.queued, cancelable: message.cancelable })), [
    { id: 'q1', queued: true, cancelable: true },
    { id: 'msg_pending', queued: true, cancelable: false }
  ]);
  const pendingOnly = logic.agentChatQueuedDisplayMessages(
    [],
    [],
    [{ id: 'msg_new', role: 'user', text: 'new', createdAt: 1, queued: true }]
  );
  assert.equal(pendingOnly[0].cancelable, false);
  assert.equal(pendingOnly[0].queued, true);
  assert.deepEqual(logic.agentChatQueuedDisplayMessages(null, null, null), []);
});

test('agentChatCancelRestoreText fills empty composer, appends otherwise, and strips image placeholders', () => {
  assert.equal(typeof logic.agentChatCancelRestoreText, 'function');
  assert.equal(logic.agentChatCancelRestoreText('', 'hello [image1]'), 'hello ');
  assert.equal(logic.agentChatCancelRestoreText('draft', 'restored text'), 'draft\nrestored text');
  assert.equal(logic.agentChatCancelRestoreText('draft', '[image1] [image2]'), 'draft');
  assert.equal(logic.agentChatCancelRestoreText('', '[image1]'), '');
  assert.equal(logic.agentChatCancelRestoreText('draft', ''), 'draft');
  assert.equal(logic.agentChatCancelRestoreText(null, 'look [image1] here'), 'look  here');
});

test('agentChatScrollAnchor detects at-bottom and normalizes the visible message anchor', () => {
  assert.deepEqual(logic.agentChatScrollAnchor(700, 1000, 300, 'm2', -4), {
    atBottom: true,
    messageId: 'm2',
    offset: -4,
    scrollTop: 700,
    scrollHeight: 1000
  });
  assert.equal(logic.agentChatScrollAnchor(699.5, 1000, 300, 'm2', 0).atBottom, true);
  assert.equal(logic.agentChatScrollAnchor(100, 1000, 300, 'm2', -4).atBottom, false);
  assert.equal(logic.agentChatScrollAnchor(0, 0, 300, 'm2', 0).atBottom, false);
  assert.deepEqual(logic.agentChatScrollAnchor(undefined, null, NaN, 42, 'bad'), {
    atBottom: false,
    messageId: '',
    offset: 0,
    scrollTop: 0,
    scrollHeight: 0
  });
});

test('agentChatAtBottom detects whether the message list is following the bottom', () => {
  assert.equal(logic.agentChatAtBottom(700, 1000, 300), true);
  assert.equal(logic.agentChatAtBottom(531, 800, 269), true);
  assert.equal(logic.agentChatAtBottom(529, 800, 269), false);
  assert.equal(logic.agentChatAtBottom(0, 0, 300), false);
  assert.equal(logic.agentChatAtBottom(undefined, null, NaN), false);
});

test('agentChatQuestionStartScrollTop aligns a pending question card top and clamps to the list scroll range', () => {
  assert.equal(logic.agentChatQuestionStartScrollTop(1000, 1600, 300), 1000);
  assert.equal(logic.agentChatQuestionStartScrollTop(1000, 1100, 300), 800);
  assert.equal(logic.agentChatQuestionStartScrollTop(-20, 1600, 300), 0);
  assert.equal(logic.agentChatQuestionStartScrollTop(200, 200, 300), 0);
  assert.equal(logic.agentChatQuestionStartScrollTop(undefined, null, NaN), 0);
  assert.equal(logic.agentChatQuestionStartScrollTop('100', {}, 300), 0);
});

test('agentChatRestoredScrollTop keeps the anchored message in place and returns a valid scrollTop', () => {
  const anchor = logic.agentChatScrollAnchor(100, 1000, 300, 'm2', 20);
  assert.equal(logic.agentChatRestoredScrollTop(anchor, 420, 1400, 300), 400);
  assert.equal(logic.agentChatRestoredScrollTop(anchor, 1000, 1000, 300), 700);
  assert.equal(logic.agentChatRestoredScrollTop(anchor, 10, 1400, 300), 0);
  const bottom = logic.agentChatScrollAnchor(700, 1000, 300, 'm2', 0);
  assert.equal(logic.agentChatRestoredScrollTop(bottom, null, 1400, 300), 1100);
  assert.equal(logic.agentChatRestoredScrollTop(bottom, null, 200, 300), 0);
  const noMessage = logic.agentChatScrollAnchor(100, 1000, 300, '', 0);
  assert.equal(logic.agentChatRestoredScrollTop(noMessage, null, 1400, 300), 500);
  assert.equal(logic.agentChatRestoredScrollTop(null, 420, 1400, 300), 0);
});

test('agentChatMarkdownHtml wires the vendored renderer and sanitizer and escapes fallback text', () => {
  const parsed = [];
  const sanitized = [];
  const fakeMarked = {
    parse(source) {
      parsed.push(source);
      return '<p><strong>hi</strong><script>alert(1)</script></p>';
    }
  };
  const fakePurify = {
    sanitize(html) {
      sanitized.push(html);
      return '<p><strong>hi</strong></p>';
    }
  };
  assert.equal(logic.agentChatMarkdownHtml('**hi**', fakeMarked, fakePurify), '<p><strong>hi</strong></p>');
  assert.deepEqual(parsed, ['**hi**']);
  assert.deepEqual(sanitized, ['<p><strong>hi</strong><script>alert(1)</script></p>']);

  const fallback = logic.agentChatMarkdownHtml('<img src=x onerror=alert(1)>', fakeMarked, null);
  assert.equal(fallback, '&lt;img src=x onerror=alert(1)&gt;');
  assert.equal(parsed.length, 1);
  assert.equal(logic.agentChatMarkdownHtml(null, fakeMarked, fakePurify), '<p><strong>hi</strong></p>');
  assert.equal(logic.agentChatMarkdownHtml('<b>x</b>', null, fakePurify), '&lt;b&gt;x&lt;/b&gt;');
});

test('embedded Agent Chat history uses vendored marked and DOMPurify with licenses and safe wiring', () => {
  const staticDir = path.join(__dirname, '..', 'internal/static/static');
  const index = fs.readFileSync(path.join(staticDir, 'index.htm'), 'utf8');
  ['marked.umd.js', 'marked.LICENSE', 'purify.min.js', 'dompurify.LICENSE'].forEach((name) => {
    assert.ok(fs.existsSync(path.join(staticDir, name)), 'missing vendored static file ' + name);
    assert.ok(fs.statSync(path.join(staticDir, name)).size > 0, 'empty vendored static file ' + name);
  });
  assert.match(fs.readFileSync(path.join(staticDir, 'marked.LICENSE'), 'utf8'), /MIT/i);
  assert.match(fs.readFileSync(path.join(staticDir, 'dompurify.LICENSE'), 'utf8'), /Apache/i);
  const markedSource = fs.readFileSync(path.join(staticDir, 'marked.umd.js'), 'utf8');
  const purifySource = fs.readFileSync(path.join(staticDir, 'purify.min.js'), 'utf8');
  const markedSandbox = {};
  vm.createContext(markedSandbox);
  vm.runInContext(markedSource, markedSandbox);
  assert.equal(typeof markedSandbox.marked.parse, 'function');
  assert.equal(markedSandbox.marked.parse('**hi**').trim(), '<p><strong>hi</strong></p>');
  assert.match(purifySource, /\.DOMPurify=/)

  const markedIdx = index.indexOf('<script src="marked.umd.js"></script>');
  const purifyIdx = index.indexOf('<script src="purify.min.js"></script>');
  const logicIdx = index.indexOf('<script src="ticket-logic.js"></script>');
  assert.ok(markedIdx !== -1 && purifyIdx !== -1 && logicIdx !== -1, 'vendor scripts missing from index.htm');
  assert.ok(markedIdx < logicIdx && purifyIdx < logicIdx, 'vendor scripts must load before ticket-logic.js');

  assert.match(index, /id="agent-chat-dialog"/);
  assert.match(index, /id="agent-chat-messages"/);
  assert.match(index, /id="agent-chat-error"/);
  assert.match(index, /id="agent-chat-retry"/);
  assert.equal(/agent-chat-older/.test(index), false, 'older-messages control and row must be removed');
  assert.equal(/Load older messages/.test(index), false, 'older-messages button copy must be removed');
  assert.match(index, /id="agent-chat-input"[^>]*disabled/);
  assert.match(index, /id="v-agent-chat"/);
  assert.match(index, /function openAgentChat\(/);
  assert.match(index, /function loadAgentChat\(/);
  assert.match(index, /function renderAgentChatMessages\(/);
  assert.match(index, /function loadOlderAgentChat\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatMessagesUrl\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatMessagesData\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatMergeMessages\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatMarkdownHtml\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatInputDisabled\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatButtonState\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatErrorView\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatLoadOlderDue\(/);
  assert.match(index, /\.agent-chat-message\.user[\s\S]*?white-space:\s*pre-wrap/);
  assert.match(index, /node\.textContent = message\.text/);
  assert.match(index, /container\.innerHTML = TicketboxTicketLogic\.agentChatMarkdownHtml\(/);
  assert.match(index, /setAttribute\('target', '_blank'\)/);
  assert.match(index, /setAttribute\('rel', 'noopener noreferrer'\)/);
  assert.equal(/addEventListener\('click', loadOlderAgentChat\)/.test(index), false, 'older-messages button click handler must be removed');
  assert.match(index, /addEventListener\('scroll', maybeLoadOlderAgentChat\)/);
  assert.match(index, /addEventListener\('click', function \(\) \{\s*if \(agentChatState\.attachErrorMessage\) \{\s*attachAgentChat\(openedAgentChatSessionId\);\s*return;\s*\}\s*loadAgentChat\(openedAgentChatSessionId, false\);\s*\}\)/);
  assert.match(index, /openAgentChat\(view\.sessionId\)/);
  assert.match(index, /function openTicketAgentChat\(/);
  assert.match(index, /openAgentChat\(sessionId\)/);
});

test('agent chat command logic builds one encoded request url or blank for invalid session ids', () => {
  assert.equal(
    logic.agentChatCommandsUrl(' ses_a '),
    '/ticket/agent-chats/commands?sessionId=ses_a'
  );
  assert.equal(
    logic.agentChatCommandsUrl('a b/c?'),
    '/ticket/agent-chats/commands?sessionId=a%20b%2Fc%3F'
  );
  assert.equal(logic.agentChatCommandsUrl(''), '');
  assert.equal(logic.agentChatCommandsUrl('   '), '');
  assert.equal(logic.agentChatCommandsUrl(null), '');
  assert.equal(logic.agentChatCommandsUrl(undefined), '');
});

test('agent chat command data keeps valid command names in server order and ignores malformed payloads', () => {
  assert.deepEqual(logic.agentChatCommandsData({
    sessionId: 'ses_a',
    commands: [
      { name: 'compact' },
      { name: 'review', description: 'Review changes' },
      { name: '' },
      { name: '   ' },
      { name: 42 },
      null,
      { name: '  deploy  ' }
    ]
  }), ['compact', 'review', 'deploy']);
  assert.deepEqual(logic.agentChatCommandsData({ sessionId: 'ses_a', commands: [] }), []);
  assert.deepEqual(logic.agentChatCommandsData({ commands: 'nope' }), []);
  assert.deepEqual(logic.agentChatCommandsData({}), []);
  assert.deepEqual(logic.agentChatCommandsData(null), []);
  assert.deepEqual(logic.agentChatCommandsData('nope'), []);
});

test('agent chat command query detects an eligible leading slash token and ignores leading whitespace', () => {
  assert.equal(logic.agentChatCommandQuery('/'), '');
  assert.equal(logic.agentChatCommandQuery('  /'), '');
  assert.equal(logic.agentChatCommandQuery('  /com'), 'com');
  assert.equal(logic.agentChatCommandQuery('\n\t/CoMpact'), 'CoMpact');
  assert.equal(logic.agentChatCommandQuery(' /compact '), null);
  assert.equal(logic.agentChatCommandQuery('/co mpact'), null);
  assert.equal(logic.agentChatCommandQuery('/compact\n'), null);
  assert.equal(logic.agentChatCommandQuery('\n\n/x\t'), null);
  assert.equal(logic.agentChatCommandQuery('hello'), null);
  assert.equal(logic.agentChatCommandQuery(' /compact arg'), null);
  assert.equal(logic.agentChatCommandQuery(''), null);
  assert.equal(logic.agentChatCommandQuery(null), null);
  assert.equal(logic.agentChatCommandQuery(42), null);
});

test('agent chat command suggestions filter by case-insensitive name prefix and preserve server order', () => {
  const commands = ['compact', 'review', 'commit', 'COMMIT', 'deploy'];
  assert.deepEqual(logic.agentChatCommandSuggestions(commands, ''), commands);
  assert.deepEqual(logic.agentChatCommandSuggestions(commands, 'COM'), ['compact', 'commit', 'COMMIT']);
  assert.deepEqual(logic.agentChatCommandSuggestions(commands, 'comp'), ['compact']);
  assert.deepEqual(logic.agentChatCommandSuggestions(commands, 'zzz'), []);
  assert.deepEqual(logic.agentChatCommandSuggestions(commands, null), commands);
  assert.deepEqual(logic.agentChatCommandSuggestions([null, 42, '', 'compact'], ''), ['compact']);
  assert.deepEqual(logic.agentChatCommandSuggestions(null, ''), []);
  assert.deepEqual(logic.agentChatCommandSuggestions('compact', ''), []);
});

test('agent chat command key action handles arrows, accept, escape, IME and modifiers', () => {
  assert.equal(logic.agentChatCommandKeyAction({ key: 'ArrowDown' }, true, -1, 2), 'next');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'ArrowUp' }, true, -1, 2), 'prev');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'ArrowDown' }, false, -1, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'ArrowDown' }, true, -1, 0), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter' }, true, 0, 2), 'select');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Tab' }, true, 1, 2), 'select');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter' }, true, -1, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Tab' }, true, 2, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter' }, false, 0, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter', shiftKey: true }, true, 0, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Tab', shiftKey: true }, true, 0, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter', ctrlKey: true }, true, 0, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter', metaKey: true }, true, 0, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter', altKey: true }, true, 0, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Escape' }, true, -1, 2), 'close');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Escape' }, false, -1, 0), 'close');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Enter', isComposing: true }, true, 0, 2), 'ignore');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'ArrowDown', keyCode: 229 }, true, 0, 2), 'ignore');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'Escape', isComposing: true }, true, 0, 2), 'ignore');
  assert.equal(logic.agentChatCommandKeyAction({ key: 'a' }, true, 0, 2), 'none');
  assert.equal(logic.agentChatCommandKeyAction(null, true, 0, 2), 'ignore');
});

test('agent chat command index wraps and selected returns only an active command name', () => {
  assert.equal(logic.agentChatCommandIndex(-1, 1, 3), 0);
  assert.equal(logic.agentChatCommandIndex(0, 1, 3), 1);
  assert.equal(logic.agentChatCommandIndex(2, 1, 3), 0);
  assert.equal(logic.agentChatCommandIndex(-1, -1, 3), 2);
  assert.equal(logic.agentChatCommandIndex(0, -1, 3), 2);
  assert.equal(logic.agentChatCommandIndex(1, 1, 0), -1);
  assert.equal(logic.agentChatCommandSelected(['compact', 'review'], 0), 'compact');
  assert.equal(logic.agentChatCommandSelected(['compact', 'review'], 1), 'review');
  assert.equal(logic.agentChatCommandSelected(['compact', 'review'], -1), '');
  assert.equal(logic.agentChatCommandSelected(['compact', 'review'], 2), '');
  assert.equal(logic.agentChatCommandSelected(null, 0), '');
});

test('agent chat command selection replaces the leading token with /name and drops ignored leading whitespace', () => {
  assert.equal(logic.agentChatCommandSelectionText('  /co', 'compact'), '/compact ');
  assert.equal(logic.agentChatCommandSelectionText('/', 'compact'), '/compact ');
  assert.equal(logic.agentChatCommandSelectionText('/COM', 'commit'), '/commit ');
  assert.equal(logic.agentChatCommandSelectionText('/co', ''), '/co');
  assert.equal(logic.agentChatCommandSelectionText('/co', null), '/co');
  assert.equal(logic.agentChatCommandSelectionText(42, ''), '');
});

test('agentChatComposerKeyAction sends on Enter, inserts newline on Shift+Enter and ignores IME composition', () => {
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter' }), 'send');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter', shiftKey: false }), 'send');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter', shiftKey: true }), 'newline');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter', isComposing: true }), 'ignore');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter', keyCode: 229 }), 'ignore');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter', ctrlKey: true }), 'ignore');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter', metaKey: true }), 'ignore');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'Enter', altKey: true }), 'ignore');
  assert.equal(logic.agentChatComposerKeyAction({ key: 'a' }), 'ignore');
  assert.equal(logic.agentChatComposerKeyAction(null), 'ignore');
});

test('agentChatSendText trims text and rejects blank input', () => {
  assert.equal(logic.agentChatSendText('  Hello\nworld  '), 'Hello\nworld');
  assert.equal(logic.agentChatSendText('   '), '');
  assert.equal(logic.agentChatSendText(''), '');
  assert.equal(logic.agentChatSendText(null), '');
  assert.equal(logic.agentChatSendText(42), '');
});

test('agentChatComposerCheck allows text and image messages but blocks pending uploads and blank sends', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  assert.deepEqual(logic.agentChatComposerCheck('  hello  ', [], 20, 0), { valid: true, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck('   ', [image('img-a')], 20, 0), { valid: true, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck('', [], 20, 0), { valid: false, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck(null, null, 20, 0), { valid: false, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck('hello', [], 20, 2), {
    valid: false,
    error: 'Wait for image uploads to finish.'
  });
  assert.deepEqual(logic.agentChatComposerCheck('hello', [image('img-a')], 20, 1), {
    valid: false,
    error: 'Wait for image uploads to finish.'
  });
  assert.deepEqual(logic.agentChatComposerCheck('hello', [], 20, 'bad'), { valid: true, error: '' });
});

test('agentChatComposerCheck enforces the server maxImages cap and invents no cap when absent', () => {
  const images = (count) => Array.from({ length: count }, (_, i) => ({
    id: 'img-' + i, filename: 'img-' + i + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-' + i
  }));
  const twenty = images(20);
  const twentyOne = images(21);
  assert.deepEqual(logic.agentChatComposerCheck('hello', twenty, 20, 0), { valid: true, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck('', twenty, 20, 0), { valid: true, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck('hello', twentyOne, 20, 0), {
    valid: false,
    error: 'At most 20 images are allowed'
  });
  assert.deepEqual(logic.agentChatComposerCheck('hello', twentyOne, 3, 0), {
    valid: false,
    error: 'At most 3 images are allowed'
  });
  assert.deepEqual(logic.agentChatComposerCheck('hello', twentyOne, 0, 0), { valid: true, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck('hello', twentyOne, null, 0), { valid: true, error: '' });
  assert.deepEqual(logic.agentChatComposerCheck('hello', twentyOne, undefined, 0), { valid: true, error: '' });
});

test('agentChatMessagesData exposes the server maxImages cap and keeps Images sent text', () => {
  const page = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    maxImages: 20,
    messages: [{ id: 'u1', role: 'user', text: 'Images sent', createdAt: 5 }]
  });
  assert.equal(page.maxImages, 20);
  assert.deepEqual(page.messages, [{ id: 'u1', role: 'user', text: 'Images sent', createdAt: 5 }]);
  assert.equal(logic.agentChatMessagesData({ maxImages: 20 }).maxImages, 20);
  assert.equal(logic.agentChatMessagesData({ maxImages: 3 }).maxImages, 3);
  assert.equal(logic.agentChatMessagesData({ maxImages: 2.9 }).maxImages, 2);
  assert.equal(logic.agentChatMessagesData({ maxImages: 0 }).maxImages, 0);
  assert.equal(logic.agentChatMessagesData({ maxImages: -1 }).maxImages, 0);
  assert.equal(logic.agentChatMessagesData({ maxImages: '20' }).maxImages, 0);
  assert.equal(logic.agentChatMessagesData(null).maxImages, 0);
});

test('agentChatSendPayload builds text-only, text-plus-images, images-only and slash-with-images payloads with ordered imageIds', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  assert.deepEqual(logic.agentChatSendPayload(' ses_a ', '  hello  ', []), {
    sessionId: 'ses_a',
    text: 'hello',
    imageIds: []
  });
  assert.deepEqual(logic.agentChatSendPayload('ses_a', '  hello  ', [image('img-b'), image('img-a')]), {
    sessionId: 'ses_a',
    text: 'hello',
    imageIds: ['img-b', 'img-a']
  });
  assert.deepEqual(logic.agentChatSendPayload('ses_a', '   ', [image('img-a')]), {
    sessionId: 'ses_a',
    text: '',
    imageIds: ['img-a']
  });
  assert.deepEqual(logic.agentChatSendPayload('ses_a', '  /compact  ', [image('img-a')]), {
    sessionId: 'ses_a',
    text: '/compact',
    imageIds: ['img-a']
  });
  assert.deepEqual(logic.agentChatSendPayload('ses_a', 'hello'), {
    sessionId: 'ses_a',
    text: 'hello',
    imageIds: []
  });
  assert.deepEqual(logic.agentChatSendPayload(null, null, null), {
    sessionId: '',
    text: '',
    imageIds: []
  });
});

test('agentChatSendPayload includes a client messageId only when non-empty', () => {
  assert.deepEqual(logic.agentChatSendPayload(' ses_a ', '  hello  ', [], '  msg_abc  '), {
    sessionId: 'ses_a',
    text: 'hello',
    imageIds: [],
    messageId: 'msg_abc'
  });
  assert.deepEqual(logic.agentChatSendPayload('ses_a', 'hello', [], ''), {
    sessionId: 'ses_a',
    text: 'hello',
    imageIds: []
  });
  assert.deepEqual(logic.agentChatSendPayload('ses_a', 'hello', [], '   '), {
    sessionId: 'ses_a',
    text: 'hello',
    imageIds: []
  });
  assert.deepEqual(logic.agentChatSendPayload('ses_a', 'hello', [], undefined), {
    sessionId: 'ses_a',
    text: 'hello',
    imageIds: []
  });
});

test('agentChatSendState keeps text and clears images on failure, clears both on success', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  const images = [image('img-a'), image('img-b')];
  assert.deepEqual(logic.agentChatSendState('  hello  ', images, null), {
    text: '',
    images: [],
    error: ''
  });
  assert.deepEqual(logic.agentChatSendState('   ', images, null), {
    text: '',
    images: [],
    error: ''
  });
  assert.deepEqual(logic.agentChatSendState('  keep me  ', images, new Error('OpenCode service is offline')), {
    text: '  keep me  ',
    images: [],
    error: 'OpenCode service is offline'
  });
  assert.deepEqual(logic.agentChatSendState('', images, {}), {
    text: '',
    images: [],
    error: 'Failed to send message.'
  });
});

test('agentChatSendState strips every Image Placeholder token on failure while keeping non-image text and clearing images', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  const images = [image('img-a'), image('img-b')];
  assert.deepEqual(
    logic.agentChatSendState('  keep [image1] me [image2]  ', images, new Error('OpenCode service is offline')),
    {
      text: '  keep  me   ',
      images: [],
      error: 'OpenCode service is offline'
    }
  );
  assert.deepEqual(logic.agentChatSendState('[image1] [image2]', images, new Error('offline')), {
    text: ' ',
    images: [],
    error: 'offline'
  });
  assert.deepEqual(logic.agentChatSendState('[image1]only [IMAGE1] [image01]', images, new Error('offline')), {
    text: 'only [IMAGE1] [image01]',
    images: [],
    error: 'offline'
  });
});

test('agentChatComposerResult keeps typed text and reports send failure while clearing on success', () => {
  assert.deepEqual(logic.agentChatComposerResult('  keep me  ', null), { text: '', error: '' });
  assert.deepEqual(logic.agentChatComposerResult('  keep me  ', new Error('OpenCode service is offline')), {
    text: '  keep me  ',
    error: 'OpenCode service is offline'
  });
  assert.deepEqual(logic.agentChatComposerResult('keep', {}), {
    text: 'keep',
    error: 'Failed to send message.'
  });
  assert.equal(logic.agentChatSendErrorMessage({ message: 'nope' }), 'nope');
  assert.equal(logic.agentChatSendErrorMessage(null), 'Failed to send message.');
});

test('agentChatHasPendingQuestions accepts only a non-empty pending Question Form array', () => {
  assert.equal(logic.agentChatHasPendingQuestions([]), false);
  assert.equal(logic.agentChatHasPendingQuestions([{ id: 'frm_1', sessionId: 'ses_child' }]), true);
  assert.equal(logic.agentChatHasPendingQuestions(null), false);
  assert.equal(logic.agentChatHasPendingQuestions(undefined), false);
  assert.equal(logic.agentChatHasPendingQuestions(true), false);
  assert.equal(logic.agentChatHasPendingQuestions('frm_1'), false);
  assert.equal(logic.agentChatHasPendingQuestions({ length: 1 }), false);
});

test('agentChatKeyboardDismiss dismisses only with a coarse pointer match or positive touch points', () => {
  assert.equal(logic.agentChatKeyboardDismiss(true, 0), true);
  assert.equal(logic.agentChatKeyboardDismiss(false, 5), true);
  assert.equal(logic.agentChatKeyboardDismiss(true, 5), true);
  assert.equal(logic.agentChatKeyboardDismiss(false, 0), false);
  assert.equal(logic.agentChatKeyboardDismiss(false, undefined), false);
  assert.equal(logic.agentChatKeyboardDismiss(undefined, undefined), false);
  assert.equal(logic.agentChatKeyboardDismiss(null, null), false);
  assert.equal(logic.agentChatKeyboardDismiss(false, -1), false);
  assert.equal(logic.agentChatKeyboardDismiss('true', '5'), false);
});

test('agentChatInputDisabled blocks while history is unavailable, a send is in flight or any pending Question Form exists', () => {
  assert.equal(logic.agentChatInputDisabled(true, false, false), false);
  assert.equal(logic.agentChatInputDisabled(true, false, true), true);
  assert.equal(logic.agentChatInputDisabled(false, false, false), true);
  assert.equal(logic.agentChatInputDisabled(true, true, false), true);
  assert.equal(logic.agentChatInputDisabled(true, false), false);
  assert.equal(logic.agentChatInputDisabled(true, false, false, [{ id: 'frm_1', sessionId: 'ses_child' }]), true);
  assert.equal(logic.agentChatInputDisabled(true, false, false, []), false);
  assert.equal(logic.agentChatInputDisabled(true, false, false, true), false);
  assert.equal(logic.agentChatInputDisabled(true, false, false, false), false);
  assert.equal(logic.agentChatInputDisabled(true, false, true, [{ id: 'frm_1' }]), true);
  assert.equal(logic.agentChatInputDisabled(false, false, false, []), true);
  assert.equal(logic.agentChatInputDisabled(true, true, false, []), true);
});

test('embedded Agent Chat composer wires Enter, Shift+Enter, IME, sending guard and retained text on failure', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function onAgentChatInputKeydown\(event\)/);
  assert.match(index, /TicketboxTicketLogic\.agentChatComposerKeyAction\(event\)/);
  assert.match(index, /addEventListener\('keydown', onAgentChatInputKeydown\)/);
  assert.match(index, /function sendAgentChatMessage\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatComposerCheck\(/);
  assert.match(index, /postJson\('\/ticket\/agent-chats\/messages'/);
  assert.match(index, /TicketboxTicketLogic\.agentChatSendState\(/);
  assert.match(index, /agentChatState\.sending = true;/);
  assert.match(index, /agentChatState\.sending = false;/);
  assert.match(index, /agentChatState\.sendErrorMessage/);
  assert.match(index, /TicketboxTicketLogic\.agentChatInputDisabled\([\s\S]*?agentChatState\.sending/);
});

test('embedded Agent Chat composer adds image picker, hidden multiple input, staged thumbnails, paste and drop wiring', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  assert.match(dialog[1], /<div id="agent-chat-images" class="image-thumbnails" hidden><\/div>/);
  const pick = dialog[1].match(/<button[^>]*id="agent-chat-image-pick"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(pick, 'missing agent-chat-image-pick button');
  assert.match(pick[0], /type="button"/);
  assert.match(pick[0], /aria-label="Add Images"/);
  assert.equal(pick[1].replace(/<[^>]*>/g, '').trim(), '', 'Add Images must be icon-only');
  assert.match(pick[1], /<svg\b[^>]*aria-hidden="true"/);
  const fileInput = dialog[1].match(/<input[^>]*id="agent-chat-image-file"[^>]*>/);
  assert.ok(fileInput, 'missing agent-chat-image-file input');
  assert.match(fileInput[0], /type="file"/);
  assert.match(fileInput[0], /accept="image\/\*"/);
  assert.match(fileInput[0], /\bmultiple\b/);
  assert.match(fileInput[0], /\bhidden\b/);

  const cssRule = (selector) => {
    const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const match = index.match(new RegExp(escaped + '\\s*\\{([^}]*)\\}'));
    assert.ok(match, 'missing CSS rule for ' + selector);
    return match[1];
  };
  assert.match(cssRule('.agent-chat-input-wrap'), /position:\s*relative/);
  const chatFooter = dialog[1].match(/<footer class="dialog-footer">([\s\S]*?)<\/footer>/);
  assert.ok(chatFooter, 'missing agent-chat-dialog footer');
  assert.match(chatFooter[1], /id="agent-chat-image-pick"[\s\S]*id="agent-chat-image-file"[\s\S]*id="agent-chat-close"/);

  assert.match(index, /var agentChatImageState = newImageUploadState\(\);/);
  assert.match(index, /var agentChatImages = \[\];/);
  const flowBlock = extractEmbeddedFunction(index, 'function makeAgentChatImageFlow() {');
  assert.match(flowBlock, /state: agentChatImageState/);
  assert.match(flowBlock, /fileInputId: 'agent-chat-image-file'/);
  assert.match(flowBlock, /textareaId: 'agent-chat-input'/);
  assert.doesNotMatch(flowBlock, /insertPlaceholders:\s*false/);
  assert.match(flowBlock, /commentImageLimitExceeded\(agentChatImages, agentChatImageState\.pending, count, agentChatState\.maxImages\)/);
  assert.match(flowBlock, /renderAgentChatSendError\(TicketboxTicketLogic\.imageLimitMessage\(agentChatState\.maxImages\)\)/);
  assert.match(flowBlock, /showError: renderAgentChatSendError/);
  assert.match(flowBlock, /clearError: function \(\) \{ renderAgentChatSendError\(''\); \}/);

  const renderFn = extractEmbeddedFunction(index, 'function renderAgentChatImages() {');
  assert.match(renderFn, /containerId: 'agent-chat-images'/);
  assert.match(renderFn, /textareaId: 'agent-chat-input'/);
  assert.doesNotMatch(renderFn, /insertPlaceholders:\s*false/);
  assert.match(renderFn, /syncAgentChatImageControls\(\)/);
  const helperFn = extractEmbeddedFunction(index, 'function agentChatInputBlocked() {');
  assert.match(helperFn, /imageEditingEligible\(\s*!agentChatComposerDisabled\(\),\s*agentChatImageState\.pending\s*\)/);
  const controlsFn = extractEmbeddedFunction(index, 'function syncAgentChatImageControls() {');
  assert.match(controlsFn, /setImageInputsDisabled\(\s*'agent-chat-input',\s*'agent-chat-image-pick',\s*'agent-chat-image-file',\s*agentChatInputBlocked\(\)\s*\)/);
  const updateFn = extractEmbeddedFunction(index, 'function updateAgentChatControls() {');
  assert.match(updateFn, /renderAgentChatImages\(\)/);
  const openFn = extractEmbeddedFunction(index, 'function openAgentChat(sessionId) {');
  assert.match(openFn, /agentChatImageFlow\.reset\(/);
  const closeFn = extractEmbeddedFunction(index, 'function closeAgentChat() {');
  assert.match(closeFn, /agentChatImageFlow\.reset\(\[\]\)/);
  const sendFn = extractEmbeddedFunction(index, 'async function sendAgentChatMessage() {');
  const sendSingleFn = extractEmbeddedFunction(index, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {');
  assert.match(sendFn, /agentChatComposerCheck\(\s*typed,\s*agentChatImages,\s*state\.maxImages,\s*agentChatImageState\.pending\s*\)/);
  assert.match(sendSingleFn, /agentChatSendPayload\(id, typed, images, sendId\)/);
  assert.match(sendFn, /agentChatSendState\(/);
  assert.match(sendFn, /agentChatImageFlow\.reset\(outcome\.images\)/);
  assert.match(sendFn, /agentChatImageFlow\.reset\(failed\.images\)/);
  const loadStart = index.indexOf('async function loadAgentChat(sessionId, reset) {');
  const loadEnd = index.indexOf('\n  }', loadStart);
  assert.match(index.slice(loadStart, loadEnd), /agentChatState\.maxImages = page\.maxImages;/);
  assert.match(index, /function newAgentChatState\(\) \{[\s\S]*?maxImages: 0/);
  const closeDialogStart = index.indexOf("byId('agent-chat-dialog').addEventListener('close'");
  const closeDialogEnd = index.indexOf("byId('agent-chat-close')", closeDialogStart);
  assert.match(index.slice(closeDialogStart, closeDialogEnd), /agentChatImageFlow\.reset\(\[\]\);/);

  assert.match(index, /byId\('agent-chat-image-pick'\)\.addEventListener\('click'[\s\S]*?agentChatImageFlow\.canEnqueue\(\)[\s\S]*?byId\('agent-chat-image-file'\)\.click\(\)/);
  assert.match(index, /byId\('agent-chat-image-file'\)\.addEventListener\('change'[\s\S]*?enqueueImageFiles\(agentChatImageFlow, input\.files\)/);
  assert.match(index, /var agentChatInput = byId\('agent-chat-input'\);/);
  assert.match(index, /agentChatInput\.addEventListener\('paste'[\s\S]*?onImagePaste\(event, agentChatImageFlow\)/);
  assert.match(index, /agentChatInput\.addEventListener\('dragover'[\s\S]*?onImageDragOver\(event, agentChatInput\)/);
  assert.match(index, /agentChatInput\.addEventListener\('dragleave'[\s\S]*?onImageDragLeave\(agentChatInput\)/);
  assert.match(index, /agentChatInput\.addEventListener\('drop'[\s\S]*?onImageDrop\(event, agentChatImageFlow, agentChatInput\)/);
});

test('embedded Agent Chat composer omits the pending-question hint and keeps the textarea directly in the composer', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  assert.equal(index.includes('agent-chat-pending-hint'), false, 'pending-question hint markup and toggle must be removed');
  assert.equal(index.includes('Answer or dismiss the pending question to send a message.'), false, 'pending-question reminder text must be removed');
  assert.match(
    dialog[1],
    /<div id="agent-chat-composer" class="agent-chat-composer">\s*<div id="agent-chat-suggestions" class="agent-chat-suggestions" role="group" aria-label="Suggested Replies" hidden><\/div>\s*<div class="agent-chat-input-wrap">\s*<textarea id="agent-chat-input"/
  );
});

test('embedded Agent Chat command autocomplete exposes combobox/listbox markup and an opaque scrollable overlay above the composer', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  const input = dialog[1].match(/<textarea[^>]*id="agent-chat-input"[^>]*>/);
  assert.ok(input, 'missing agent-chat-input textarea');
  assert.match(input[0], /\brole="combobox"/);
  assert.match(input[0], /\baria-autocomplete="list"/);
  assert.match(input[0], /\baria-expanded="false"/);
  assert.match(input[0], /\baria-controls="agent-chat-command-list"/);
  assert.match(input[0], /\bplaceholder="Message"/);
  assert.match(input[0], /\bdisabled\b/);
  assert.match(
    dialog[1],
    /<div id="agent-chat-composer" class="agent-chat-composer">\s*<div id="agent-chat-suggestions" class="agent-chat-suggestions" role="group" aria-label="Suggested Replies" hidden><\/div>\s*<div class="agent-chat-input-wrap">\s*<textarea id="agent-chat-input"[\s\S]*?<\/textarea>\s*<div id="agent-chat-command-list" class="agent-chat-command-list" role="listbox" aria-label="Commands" hidden><\/div>\s*<\/div>[\s\S]*?<\/div>/
  );

  const cssRule = (selector) => {
    const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const match = index.match(new RegExp(escaped + '\\s*\\{([^}]*)\\}'));
    assert.ok(match, 'missing CSS rule for ' + selector);
    return match[1];
  };
  assert.match(cssRule('.agent-chat-composer'), /position:\s*relative/);
  const listRule = cssRule('.agent-chat-command-list');
  assert.match(listRule, /position:\s*absolute/);
  assert.match(listRule, /bottom:\s*calc\(100%\s*\+\s*4px\)/);
  assert.match(listRule, /left:\s*0/);
  assert.match(listRule, /right:\s*0/);
  assert.match(listRule, /z-index:\s*\d+/);
  assert.match(listRule, /display:\s*flex/);
  assert.match(listRule, /flex-direction:\s*column/);
  assert.match(listRule, /max-height:\s*min\(20rem,\s*45vh\)/);
  assert.match(listRule, /overflow-y:\s*auto/);
  assert.match(listRule, /background:\s*var\(--surface\)/);
  assert.match(listRule, /border:\s*1px solid var\(--border\)/);
  assert.match(listRule, /box-shadow:/);
  const optionRule = cssRule('.agent-chat-command-option');
  assert.match(optionRule, /padding:/);
  assert.match(optionRule, /cursor:\s*pointer/);
  const selectedRule = cssRule('.agent-chat-command-option:hover, .agent-chat-command-option[aria-selected="true"]');
  assert.match(selectedRule, /background:\s*var\(--surface-alt\)/);
});

function makeAgentChatCommandsHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function newAgentChatState() {'),
    extractEmbeddedFunction(indexSource, 'function currentAgentChatDraft() {'),
    extractEmbeddedFunction(indexSource, 'function clearAgentChatCommandMenu() {'),
    extractEmbeddedFunction(indexSource, 'function clearAgentChatCommands() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerDisabled() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatInputBlocked() {'),
    extractEmbeddedFunction(indexSource, 'function hideAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function resetAgentChatCompletions(refreshPending) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatCommandOptionNode(index, name) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatCommandMenu() {'),
    extractEmbeddedFunction(indexSource, 'function highlightAgentChatCommand(index) {'),
    extractEmbeddedFunction(indexSource, 'function selectAgentChatCommand(index) {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChatCommands(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function onAgentChatInput() {'),
    extractEmbeddedFunction(indexSource, 'function onAgentChatInputBlur() {'),
    extractEmbeddedFunction(indexSource, 'function onAgentChatInputKeydown(event) {'),
    extractEmbeddedFunction(indexSource, 'function updateAgentChatControls() {'),
    extractEmbeddedFunction(indexSource, 'function dismissAgentChatKeyboard(textarea) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatMessage() {'),
    extractEmbeddedFunction(indexSource, 'function openAgentChat(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function closeAgentChat() {')
  ].join('\n\n');
  const scrollCalls = [];
  const focusCalls = [];
  const blurCalls = [];
  const elements = {};
  const listeners = {};
  const timers = [];
  let timerSeq = 0;
  const documentRef = { activeElement: null };
  const makeElement = (tagName, id) => {
    let textContent = '';
    const localListeners = {};
    const element = {
      tagName: String(tagName || 'DIV').toUpperCase(),
      id: id || '',
      children: [],
      attributes: {},
      className: '',
      value: '',
      hidden: false,
      disabled: false,
      focused: false,
      appendChild(child) {
        element.children.push(child);
        return child;
      },
      setAttribute(name, value) {
        element.attributes[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
      },
      removeAttribute(name) {
        delete element.attributes[name];
      },
      addEventListener(type, handler) {
        if (!localListeners[type]) {
          localListeners[type] = [];
        }
        localListeners[type].push(handler);
      },
      dispatchEvent(event) {
        (localListeners[event.type] || []).forEach((handler) => handler(event));
        return true;
      },
      focus() {
        documentRef.activeElement = element;
        element.focused = true;
        focusCalls.push(element.id);
      },
      blur() {
        if (documentRef.activeElement === element) {
          documentRef.activeElement = null;
        }
        element.focused = false;
        blurCalls.push(element.id);
      },
      scrollIntoView() {
        scrollCalls.push(element.id);
      }
    };
    Object.defineProperty(element, 'textContent', {
      get() {
        return textContent;
      },
      set(value) {
        textContent = String(value);
        element.children = [];
      }
    });
    return element;
  };
  const byId = (id) => {
    if (!elements[id]) {
      elements[id] = makeElement(id === 'agent-chat-input' ? 'textarea' : id === 'agent-chat-command-list' ? 'div' : 'div', id);
    }
    return elements[id];
  };
  const input = byId('agent-chat-input');
  const list = byId('agent-chat-command-list');
  list.hidden = true;
  list.setAttribute('role', 'listbox');
  input.setAttribute('role', 'combobox');
  input.setAttribute('aria-autocomplete', 'list');
  input.setAttribute('aria-controls', 'agent-chat-command-list');
  input.setAttribute('aria-expanded', 'false');
  const requests = [];
  const posts = [];
  const warnings = [];
  const renderCalls = [];
  const requestData = config.requestData || function (url) {
    return Promise.resolve({ sessionId: 'ses_a', commands: config.commands || [] });
  };
  const postJson = config.postJson || function (url, body) {
    return Promise.resolve({});
  };
  const sandbox = {
    TicketboxTicketLogic: logic,
    byId,
    document: {
      get activeElement() {
        return documentRef.activeElement;
      },
      createElement(tagName) {
        return makeElement(tagName);
      }
    },
    window: {
      setTimeout(handler, delay) {
        const id = ++timerSeq;
        timers.push({ id, handler, delay });
        return id;
      },
      clearTimeout(id) {
        for (let i = 0; i < timers.length; i++) {
          if (timers[i].id === id) {
            timers.splice(i, 1);
            return;
          }
        }
      }
    },
    requestData(url) {
      requests.push(url);
      return requestData(url, requests.length);
    },
    postJson(url, body) {
      posts.push({ url, body });
      return postJson(url, body);
    },
    console: {
      warn() {
        warnings.push(Array.prototype.slice.call(arguments));
      }
    },
    renderAgentChatTitle() {},
    renderAgentChatHome() {},
    renderAgentChatStatus() {},
    renderAgentChatSubagentBadge() {},
    resetAgentChatContextUsage() {},
    renderAgentChats() {},
    agentChatEntryView() {
      return null;
    },
    loadOpenedAgentChatEntry() {
      return Promise.resolve();
    },
    renderAgentChatMessages() {
      renderCalls.push(input.value);
    },
    renderAgentChatError() {},
    renderAgentChatSendError() {},
    renderAgentChatImages() {},
    renderAgentChatCompletions() {},
    syncAgentChatImageControls() {},
    syncAgentChatAttachButton() {},
    agentChatImageState: { generation: 0, pending: 0, queue: [], running: false },
    agentChatImages: [],
    agentChatImageFlow: {
      reset() {
        sandbox.agentChatImages = [];
      }
    },
    agentChatKeepAtBottom() {},
    showDialog() {},
    closeDialogElement() {},
    markAgentChatRead() {},
    loadAgentChat() {
      return Promise.resolve();
    },
    refreshAgentChats() {
      return Promise.resolve();
    },
    agentChats: null,
    agentChatsSeq: 0,
    openedAgentChatSessionId: '',
    openedAgentChatEntry: null,
    openedAgentChatTitle: '',
    agentChatEntrySeq: 0,
    agentChatSeq: 0,
    navigator: { maxTouchPoints: 0 },
    agentChatCommandsSeq: 0,
    agentChatState: null
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-commands' });
  sandbox.agentChatState = sandbox.newAgentChatState();
  const keyEvent = (key, extra) => {
    const event = {
      key,
      isComposing: false,
      keyCode: 0,
      shiftKey: false,
      ctrlKey: false,
      metaKey: false,
      altKey: false,
      prevented: false,
      stopped: false,
      preventDefault() {
        event.prevented = true;
      },
      stopPropagation() {
        event.stopped = true;
      }
    };
    Object.assign(event, extra || {});
    return event;
  };
  return {
    sandbox,
    input,
    list,
    elements,
    requests,
    posts,
    warnings,
    renderCalls,
    scrollCalls,
    focusCalls,
    blurCalls,
    keyEvent,
    flushTimers() {
      const pending = timers.splice(0);
      pending.forEach((timer) => timer.handler());
    },
    enableComposer() {
      sandbox.agentChatState.historyAvailable = true;
      input.disabled = false;
    },
    async settle() {
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
}

test('embedded Agent Chat command autocomplete fetches once per open, refetches next open, ignores stale responses and clears on switch or close', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = [];
  const harness = makeAgentChatCommandsHarness(indexSource, {
    requestData(url) {
      const deferred = deferredPromise();
      pending.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  harness.sandbox.openAgentChat(' ses_a ');
  assert.deepEqual(harness.requests, ['/ticket/agent-chats/commands?sessionId=ses_a']);
  assert.equal(pending.length, 1);
  pending[0].resolve({ sessionId: 'ses_a', commands: [{ name: 'compact' }, { name: 'review' }] });
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);

  harness.sandbox.openAgentChat('ses_a');
  assert.deepEqual(harness.requests, [
    '/ticket/agent-chats/commands?sessionId=ses_a',
    '/ticket/agent-chats/commands?sessionId=ses_a'
  ]);
  assert.equal(harness.list.hidden, true);
  pending[1].resolve({ sessionId: 'ses_a', commands: [{ name: 'commit' }] });
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.deepEqual(harness.list.children.map((child) => child.textContent), ['/commit']);

  harness.sandbox.openAgentChat('ses_b');
  assert.deepEqual(harness.requests, [
    '/ticket/agent-chats/commands?sessionId=ses_a',
    '/ticket/agent-chats/commands?sessionId=ses_a',
    '/ticket/agent-chats/commands?sessionId=ses_b'
  ]);
  assert.equal(harness.list.hidden, true);
  pending[1].resolve({ sessionId: 'ses_a', commands: [{ name: 'late_old' }] });
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, true);
  assert.deepEqual(harness.list.children, []);
  pending[2].resolve({ sessionId: 'ses_b', commands: [{ name: 'fresh' }] });
  await harness.settle();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.deepEqual(harness.list.children.map((child) => child.textContent), ['/fresh']);

  harness.sandbox.closeAgentChat();
  assert.equal(harness.list.hidden, true);
  assert.deepEqual(harness.list.children, []);
  assert.equal(harness.sandbox.agentChatState.commands.length, 0);
  assert.equal(harness.sandbox.agentChatState.commandSuggestions.length, 0);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), null);
});

test('embedded Agent Chat command autocomplete shows /name rows for eligible tokens and hides on whitespace, no match, empty list and failure', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCommandsHarness(indexSource, {
    commands: [{ name: 'compact' }, { name: 'review' }, { name: 'commit' }]
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);
  assert.deepEqual(harness.list.children.map((child) => child.textContent), ['/compact', '/review', '/commit']);
  assert.equal(harness.list.getAttribute('role'), 'listbox');
  harness.list.children.forEach((child, index) => {
    assert.equal(child.getAttribute('role'), 'option');
    assert.equal(child.getAttribute('aria-selected'), String(index === 0));
    assert.equal(child.id, 'agent-chat-command-option-' + index);
  });
  assert.equal(harness.input.getAttribute('aria-expanded'), 'true');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), 'agent-chat-command-option-0');
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  assert.ok(harness.scrollCalls.includes('agent-chat-command-option-0'));

  harness.sandbox.onAgentChatInputKeydown(harness.keyEvent('ArrowDown'));
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 1);
  harness.input.value = '  /CO';
  harness.sandbox.onAgentChatInput();
  assert.deepEqual(harness.list.children.map((child) => child.textContent), ['/compact', '/commit']);
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  assert.equal(harness.list.children[0].getAttribute('aria-selected'), 'true');
  assert.equal(harness.list.children[1].getAttribute('aria-selected'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), 'agent-chat-command-option-0');

  harness.input.value = '/commit ';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, true);
  assert.deepEqual(harness.list.children, []);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), null);

  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);
  harness.input.value = '/co m';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, true);

  harness.input.value = '/zzz';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.list.textContent, '');
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');

  harness.input.value = 'hello';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, true);

  const empty = makeAgentChatCommandsHarness(indexSource, { commands: [] });
  empty.sandbox.openAgentChat('ses_empty');
  await empty.settle();
  empty.enableComposer();
  empty.input.value = '/';
  empty.sandbox.onAgentChatInput();
  assert.equal(empty.list.hidden, true);
  assert.equal(empty.list.textContent, '');
  assert.equal(empty.input.getAttribute('aria-expanded'), 'false');

  const failing = makeAgentChatCommandsHarness(indexSource, {
    requestData() {
      return Promise.reject(new Error('AGENT_SERVICE_UNAVAILABLE'));
    }
  });
  failing.sandbox.openAgentChat('ses_fail');
  await failing.settle();
  failing.enableComposer();
  failing.input.value = '/';
  failing.sandbox.onAgentChatInput();
  assert.equal(failing.list.hidden, true);
  assert.equal(failing.list.textContent, '');
  assert.equal(failing.input.getAttribute('aria-expanded'), 'false');
  assert.equal(failing.warnings.length, 1);

  const loading = makeAgentChatCommandsHarness(indexSource, {
    requestData() {
      return new Promise(function () {});
    }
  });
  loading.sandbox.openAgentChat('ses_loading');
  await loading.settle();
  loading.enableComposer();
  loading.input.value = '/';
  loading.sandbox.onAgentChatInput();
  assert.equal(loading.list.hidden, true);
  assert.equal(loading.list.textContent, '');
  assert.equal(loading.input.getAttribute('aria-expanded'), 'false');
});

test('embedded Agent Chat command autocomplete markup and wiring keeps the overlay hidden while loading, shows on load and clears on open/close', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function openAgentChat\(sessionId\) \{[\s\S]*?clearAgentChatCommands\(\);[\s\S]*?loadAgentChatCommands\(id\)/);
  assert.match(index, /function closeAgentChat\(\) \{[\s\S]*?clearAgentChatCommands\(\);[\s\S]*?closeDialogElement\(byId\('agent-chat-dialog'\)\);/);
  const closeStart = index.indexOf("byId('agent-chat-dialog').addEventListener('close'");
  const closeEnd = index.indexOf("byId('agent-chat-close')", closeStart);
  assert.ok(closeStart !== -1 && closeEnd !== -1, 'missing agent-chat-dialog close handler');
  assert.match(index.slice(closeStart, closeEnd), /clearAgentChatCommands\(\);/);
  assert.match(index, /addEventListener\('input', onAgentChatInput\)/);
  assert.match(index, /function renderAgentChatCommandMenu\(\) \{[\s\S]*?agentChatCommandQuery\(input\.value\)/);
  assert.match(index, /function loadAgentChatCommands\(sessionId\) \{[\s\S]*?TicketboxTicketLogic\.agentChatCommandsUrl\(id\)[\s\S]*?requestData\(url\)/);
  const renderStart = index.indexOf('function renderAgentChatCommandMenu() {');
  const renderEnd = index.indexOf('function highlightAgentChatCommand(', renderStart);
  if (renderStart !== -1 && renderEnd !== -1) {
    assert.equal(index.slice(renderStart, renderEnd).includes('requestData'), false);
  }
});

test('embedded Agent Chat command autocomplete moves the highlight with wrap-around and closes on Escape without changing text or sending', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCommandsHarness(indexSource, {
    commands: [{ name: 'compact' }, { name: 'review' }, { name: 'commit' }]
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();

  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  assert.equal(harness.list.children[0].getAttribute('aria-selected'), 'true');
  assert.equal(harness.list.children[1].getAttribute('aria-selected'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), 'agent-chat-command-option-0');
  assert.ok(harness.scrollCalls.includes('agent-chat-command-option-0'));

  const down = harness.keyEvent('ArrowDown');
  harness.sandbox.onAgentChatInputKeydown(down);
  assert.equal(down.prevented, true);
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 1);
  assert.equal(harness.list.children[0].getAttribute('aria-selected'), 'false');
  assert.equal(harness.list.children[1].getAttribute('aria-selected'), 'true');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), 'agent-chat-command-option-1');

  const up = harness.keyEvent('ArrowUp');
  harness.sandbox.onAgentChatInputKeydown(up);
  assert.equal(up.prevented, true);
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  assert.equal(harness.list.children[0].getAttribute('aria-selected'), 'true');
  assert.equal(harness.list.children[1].getAttribute('aria-selected'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), 'agent-chat-command-option-0');

  harness.sandbox.onAgentChatInputKeydown(harness.keyEvent('ArrowUp'));
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 2);
  assert.equal(harness.list.children[2].getAttribute('aria-selected'), 'true');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), 'agent-chat-command-option-2');
  harness.sandbox.onAgentChatInputKeydown(harness.keyEvent('ArrowDown'));
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  assert.equal(harness.posts.length, 0);

  const escape = harness.keyEvent('Escape');
  harness.sandbox.onAgentChatInputKeydown(escape);
  assert.equal(escape.prevented, true);
  assert.equal(escape.stopped, true);
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.input.value, '/');
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, -1);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), null);
  assert.equal(harness.posts.length, 0);

  const closedEscape = harness.keyEvent('Escape');
  harness.sandbox.onAgentChatInputKeydown(closedEscape);
  assert.equal(closedEscape.prevented, false);
  assert.equal(closedEscape.stopped, false);
});

test('embedded Agent Chat command autocomplete selects by Tab, Enter, click and tap without sending and keeps focus', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCommandsHarness(indexSource, {
    commands: [{ name: 'compact' }, { name: 'review' }, { name: 'commit' }]
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);

  const tab = harness.keyEvent('Tab');
  harness.sandbox.onAgentChatInputKeydown(tab);
  assert.equal(tab.prevented, true);
  assert.equal(harness.input.value, '/compact ');
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.sandbox.document.activeElement, harness.input);
  assert.ok(harness.focusCalls.includes('agent-chat-input'));
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), null);

  harness.input.value = '/re';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  const enter = harness.keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(enter);
  assert.equal(enter.prevented, true);
  assert.equal(harness.input.value, '/review ');
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.posts.length, 0);

  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  const option = harness.list.children[2];
  const pointer = { type: 'pointerdown', prevented: false, preventDefault() { pointer.prevented = true; } };
  option.dispatchEvent(pointer);
  assert.equal(pointer.prevented, true);
  const mouse = { type: 'mousedown', prevented: false, preventDefault() { mouse.prevented = true; } };
  option.dispatchEvent(mouse);
  assert.equal(mouse.prevented, true);
  option.dispatchEvent({ type: 'click' });
  assert.equal(harness.input.value, '/commit ');
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.sandbox.document.activeElement, harness.input);
  assert.equal(harness.posts.length, 0);

  harness.input.value = '  /co';
  harness.sandbox.onAgentChatInput();
  harness.list.children[0].dispatchEvent({ type: 'click' });
  assert.equal(harness.input.value, '/compact ');
  assert.equal(harness.posts.length, 0);
});

test('embedded Agent Chat command autocomplete ignores IME, preserves modifiers and closed-menu Enter/Shift+Enter behavior, and never sends while menu visible', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCommandsHarness(indexSource, {
    commands: [{ name: 'compact' }, { name: 'review' }]
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);

  const imeDown = harness.keyEvent('ArrowDown', { isComposing: true });
  harness.sandbox.onAgentChatInputKeydown(imeDown);
  assert.equal(imeDown.prevented, false);
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  const imeEnter = harness.keyEvent('Enter', { isComposing: true });
  harness.sandbox.onAgentChatInputKeydown(imeEnter);
  assert.equal(imeEnter.prevented, false);
  assert.equal(harness.input.value, '/');
  assert.equal(harness.posts.length, 0);
  const ime229 = harness.keyEvent('Enter', { keyCode: 229 });
  harness.sandbox.onAgentChatInputKeydown(ime229);
  assert.equal(ime229.prevented, false);
  assert.equal(harness.posts.length, 0);

  const shiftEnter = harness.keyEvent('Enter', { shiftKey: true });
  harness.sandbox.onAgentChatInputKeydown(shiftEnter);
  assert.equal(shiftEnter.prevented, false);
  assert.equal(harness.input.value, '/');
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.list.hidden, false);

  const ctrlEnter = harness.keyEvent('Enter', { ctrlKey: true });
  harness.sandbox.onAgentChatInputKeydown(ctrlEnter);
  assert.equal(ctrlEnter.prevented, false);
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.list.hidden, false);

  harness.input.value = '/\n';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, true);

  harness.input.value = '/compact ';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, true);
  const closedEnter = harness.keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(closedEnter);
  assert.equal(closedEnter.prevented, true);
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
  assert.equal(harness.posts[0].body.text, '/compact');
  await harness.settle();

  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, 0);
  const highlightedEnter = harness.keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(highlightedEnter);
  assert.equal(highlightedEnter.prevented, true);
  assert.equal(harness.input.value, '/compact ');
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.posts.length, 1);
  await harness.settle();

  const followUpEnter = harness.keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(followUpEnter);
  assert.equal(followUpEnter.prevented, true);
  assert.equal(harness.posts.length, 2);
  assert.equal(harness.posts[1].body.text, '/compact');
  await harness.settle();

  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);
  harness.sandbox.agentChatState.commandActiveIndex = -1;
  const guardedEnter = harness.keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(guardedEnter);
  assert.equal(guardedEnter.prevented, true);
  assert.equal(harness.posts.length, 2);
  const guardedTab = harness.keyEvent('Tab');
  harness.sandbox.onAgentChatInputKeydown(guardedTab);
  assert.equal(guardedTab.prevented, true);
  assert.equal(harness.posts.length, 2);
});

test('embedded Agent Chat command autocomplete closes on delayed blur and disabled state, clears on send and stays closed after send failure', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCommandsHarness(indexSource, {
    commands: [{ name: 'compact' }, { name: 'review' }]
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.enableComposer();
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  harness.input.focus();
  harness.sandbox.onAgentChatInputBlur();
  harness.flushTimers();
  assert.equal(harness.list.hidden, false);

  harness.sandbox.byId('other').focus();
  harness.sandbox.onAgentChatInputBlur();
  harness.flushTimers();
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');

  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);
  harness.sandbox.agentChatState.sending = true;
  harness.sandbox.updateAgentChatControls();
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.sandbox.agentChatState.commandSuggestions.length, 0);
  const blockedEnter = harness.keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(blockedEnter);
  assert.equal(harness.posts.length, 0);

  harness.sandbox.agentChatState.sending = false;
  harness.sandbox.updateAgentChatControls();
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.list.hidden, true);
  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);

  harness.input.value = '/compact';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);
  const send = harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');
  await send;
  await harness.settle();
  assert.equal(harness.posts.length, 1);

  const failing = makeAgentChatCommandsHarness(indexSource, {
    commands: [{ name: 'compact' }],
    postJson() {
      return Promise.reject(new Error('OpenCode service is offline'));
    }
  });
  failing.sandbox.openAgentChat('ses_fail');
  await failing.settle();
  failing.enableComposer();
  failing.input.value = '/compact';
  failing.sandbox.onAgentChatInput();
  assert.equal(failing.list.hidden, false);
  await failing.sandbox.sendAgentChatMessage();
  assert.equal(failing.list.hidden, true);
  assert.equal(failing.input.value, '/compact');
  assert.equal(failing.posts.length, 1);
});

test('embedded Agent Chat Enter send blurs the composer on touch devices only after success', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const touch = makeAgentChatCommandsHarness(indexSource, { commands: [] });
  touch.sandbox.navigator.maxTouchPoints = 5;
  touch.sandbox.openAgentChat('ses_a');
  await touch.settle();
  touch.enableComposer();
  touch.input.value = 'hello';
  touch.input.focus();
  const focusBefore = touch.focusCalls.length;
  const enter = touch.keyEvent('Enter');
  touch.sandbox.onAgentChatInputKeydown(enter);
  await touch.settle();
  assert.equal(enter.prevented, true);
  assert.equal(touch.posts.length, 1);
  assert.equal(touch.sandbox.document.activeElement, null);
  assert.equal(touch.input.focused, false);
  assert.deepEqual(touch.blurCalls, ['agent-chat-input']);
  assert.equal(touch.focusCalls.length, focusBefore, 'dismissal must not focus another control');

  const coarse = makeAgentChatCommandsHarness(indexSource, { commands: [] });
  coarse.sandbox.window.matchMedia = function (query) {
    return { matches: query === '(pointer: coarse)' };
  };
  coarse.sandbox.openAgentChat('ses_a');
  await coarse.settle();
  coarse.enableComposer();
  coarse.input.value = 'hello';
  coarse.input.focus();
  await coarse.sandbox.sendAgentChatMessage();
  assert.equal(coarse.posts.length, 1);
  assert.equal(coarse.sandbox.document.activeElement, null);

  const desktop = makeAgentChatCommandsHarness(indexSource, { commands: [] });
  desktop.sandbox.openAgentChat('ses_a');
  await desktop.settle();
  desktop.enableComposer();
  desktop.input.value = 'hello';
  desktop.input.focus();
  await desktop.sandbox.sendAgentChatMessage();
  assert.equal(desktop.posts.length, 1);
  assert.equal(desktop.sandbox.document.activeElement, desktop.input);
  assert.deepEqual(desktop.blurCalls, []);

  const invalid = makeAgentChatCommandsHarness(indexSource, { commands: [] });
  invalid.sandbox.navigator.maxTouchPoints = 5;
  invalid.sandbox.openAgentChat('ses_a');
  await invalid.settle();
  invalid.enableComposer();
  invalid.input.value = '';
  invalid.input.focus();
  await invalid.sandbox.sendAgentChatMessage();
  assert.equal(invalid.posts.length, 0);
  assert.equal(invalid.sandbox.document.activeElement, invalid.input);
  assert.deepEqual(invalid.blurCalls, []);

  const desktopInvalid = makeAgentChatCommandsHarness(indexSource, { commands: [] });
  desktopInvalid.sandbox.openAgentChat('ses_a');
  await desktopInvalid.settle();
  desktopInvalid.enableComposer();
  desktopInvalid.input.value = '';
  desktopInvalid.input.focus();
  await desktopInvalid.sandbox.sendAgentChatMessage();
  assert.equal(desktopInvalid.posts.length, 0);
  assert.equal(desktopInvalid.sandbox.document.activeElement, desktopInvalid.input);
  assert.deepEqual(desktopInvalid.blurCalls, []);

  const ignored = makeAgentChatCommandsHarness(indexSource, { commands: [] });
  ignored.sandbox.navigator.maxTouchPoints = 5;
  ignored.sandbox.openAgentChat('ses_a');
  await ignored.settle();
  ignored.enableComposer();
  ignored.input.value = 'hello';
  ignored.input.focus();
  ignored.sandbox.agentChatState.sending = true;
  await ignored.sandbox.sendAgentChatMessage();
  assert.equal(ignored.posts.length, 0);
  assert.equal(ignored.sandbox.document.activeElement, ignored.input);
  assert.deepEqual(ignored.blurCalls, []);

  const failed = makeAgentChatCommandsHarness(indexSource, {
    commands: [],
    postJson() {
      return Promise.reject(new Error('OpenCode service is offline'));
    }
  });
  failed.sandbox.navigator.maxTouchPoints = 5;
  failed.sandbox.openAgentChat('ses_a');
  await failed.settle();
  failed.enableComposer();
  failed.input.value = 'hello';
  failed.input.focus();
  await failed.sandbox.sendAgentChatMessage();
  assert.equal(failed.posts.length, 1);
  assert.equal(failed.sandbox.document.activeElement, failed.input);
  assert.deepEqual(failed.blurCalls, []);

  const desktopFailed = makeAgentChatCommandsHarness(indexSource, {
    commands: [],
    postJson() {
      return Promise.reject(new Error('OpenCode service is offline'));
    }
  });
  desktopFailed.sandbox.openAgentChat('ses_a');
  await desktopFailed.settle();
  desktopFailed.enableComposer();
  desktopFailed.input.value = 'hello';
  desktopFailed.input.focus();
  await desktopFailed.sandbox.sendAgentChatMessage();
  assert.equal(desktopFailed.posts.length, 1);
  assert.equal(desktopFailed.sandbox.document.activeElement, desktopFailed.input);
  assert.deepEqual(desktopFailed.blurCalls, []);
});

test('embedded Agent Chat composer clears selected text on Ctrl+C without sending, keeps focus and ignores modified copy shortcuts', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCommandsHarness(indexSource, {
    commands: [{ name: 'compact' }, { name: 'review' }]
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.enableComposer();
  harness.input.value = 'draft message';
  harness.input.selectionStart = 0;
  harness.input.selectionEnd = 5;
  harness.input.focus();
  const stateBefore = harness.sandbox.agentChatState;
  const requestsBefore = harness.requests.length;
  const focusBefore = harness.focusCalls.length;
  const clear = harness.keyEvent('c', { ctrlKey: true });
  harness.sandbox.onAgentChatInputKeydown(clear);
  assert.equal(clear.prevented, true);
  assert.equal(harness.input.value, '');
  assert.equal(harness.sandbox.document.activeElement, harness.input);
  assert.ok(harness.focusCalls.slice(focusBefore).includes('agent-chat-input'));
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.requests.length, requestsBefore);
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_a');
  assert.equal(harness.sandbox.agentChatState, stateBefore);

  harness.input.value = 'Uppercase draft';
  const uppercaseClear = harness.keyEvent('C', { ctrlKey: true });
  harness.sandbox.onAgentChatInputKeydown(uppercaseClear);
  assert.equal(uppercaseClear.prevented, true);
  assert.equal(harness.input.value, '');

  const ignored = [
    harness.keyEvent('c', { metaKey: true }),
    harness.keyEvent('c', { ctrlKey: true, shiftKey: true }),
    harness.keyEvent('c', { ctrlKey: true, altKey: true }),
    harness.keyEvent('c'),
    harness.keyEvent('v', { ctrlKey: true }),
    harness.keyEvent('c', { ctrlKey: true, isComposing: true }),
    harness.keyEvent('c', { ctrlKey: true, keyCode: 229 })
  ];
  ignored.forEach((event) => {
    harness.input.value = 'keep me';
    harness.sandbox.onAgentChatInputKeydown(event);
    assert.equal(event.prevented, false);
    assert.equal(harness.input.value, 'keep me');
    assert.equal(harness.posts.length, 0);
  });

  harness.sandbox.agentChatState.sending = true;
  harness.sandbox.updateAgentChatControls();
  harness.input.value = 'keep disabled';
  const disabled = harness.keyEvent('c', { ctrlKey: true });
  harness.sandbox.onAgentChatInputKeydown(disabled);
  assert.equal(disabled.prevented, false);
  assert.equal(harness.input.value, 'keep disabled');
  harness.sandbox.agentChatState.sending = false;
  harness.sandbox.updateAgentChatControls();
});

// Seam: embedded Agent Chat composer image flow executed in a VM with fake DOM and stubbed network calls.

function makeAgentChatImageHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function newAgentChatState() {'),
    extractEmbeddedFunction(indexSource, 'function currentAgentChatDraft() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerDisabled() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatInputBlocked() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerAvailable() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatMergedMessages() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatCompletionInput() {'),
    extractEmbeddedFunction(indexSource, 'function hideAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function resetAgentChatCompletions(refreshPending) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function acceptAgentChatSuggestion(text) {'),
    extractEmbeddedFunction(indexSource, 'function clearAgentChatCommandMenu() {'),
    extractEmbeddedFunction(indexSource, 'function onAgentChatInputKeydown(event) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatImages() {'),
    extractEmbeddedFunction(indexSource, 'function syncAgentChatImageControls() {'),
    extractEmbeddedFunction(indexSource, 'function updateAgentChatControls() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatErrorRow() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatError(err) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatSendError(message) {'),
    extractEmbeddedFunction(indexSource, 'function showError(id, message) {'),
    extractEmbeddedFunction(indexSource, 'function dismissAgentChatKeyboard(textarea) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatMessage() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatEntryView(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function openAgentChat(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChat(sessionId, reset) {'),
    extractEmbeddedFunction(indexSource, 'function closeAgentChat() {'),
    extractEmbeddedFunction(indexSource, 'function removeAgentChatFormState(formId) {'),
    extractEmbeddedFunction(indexSource, 'function currentAgentChatFormView(formId) {'),
    extractEmbeddedFunction(indexSource, 'async function refreshAgentChatAfterFormChange(rootId, state, formId) {'),
    extractEmbeddedFunction(indexSource, 'async function submitAgentChatForm(formId) {'),
    extractEmbeddedFunction(indexSource, 'function newImageUploadState() {'),
    extractEmbeddedFunction(indexSource, 'function makeImageFlow(config) {'),
    extractEmbeddedFunction(indexSource, 'function imageTaskBatch(task) {'),
    extractEmbeddedFunction(indexSource, 'function makeAgentChatImageFlow() {'),
    extractEmbeddedFunction(indexSource, 'function restoreDescriptionFocus(textarea, insertion, enqueueFocus) {'),
    extractEmbeddedFunction(indexSource, 'function insertUploadedImagePlaceholder(config, number, task) {'),
    extractEmbeddedFunction(indexSource, 'function setImageInputsDisabled(textareaId, pickId, fileId, disabled) {'),
    extractEmbeddedFunction(indexSource, 'function imageThumbOpenNode(image, fallbackLabel) {'),
    extractEmbeddedFunction(indexSource, 'function imageThumbNode(image, label, onRemove) {'),
    extractEmbeddedFunction(indexSource, 'function renderStagedImages(config) {'),
    extractEmbeddedFunction(indexSource, 'function enqueueImageFiles(flow, files) {'),
    extractEmbeddedFunction(indexSource, 'async function pumpImageUploads(flow, gen) {'),
    extractEmbeddedFunction(indexSource, 'async function uploadImageFile(flow, task, gen) {'),
    extractEmbeddedFunction(indexSource, 'function clipboardImageFiles(event) {'),
    extractEmbeddedFunction(indexSource, 'function onImagePaste(event, flow) {'),
    extractEmbeddedFunction(indexSource, 'function hasDraggedFiles(event) {'),
    extractEmbeddedFunction(indexSource, 'function onImageDragOver(event, textarea) {'),
    extractEmbeddedFunction(indexSource, 'function onImageDragLeave(textarea) {'),
    extractEmbeddedFunction(indexSource, 'function onImageDrop(event, flow, textarea) {')
  ].join('\n\n');
  const elements = {};
  const focusCalls = [];
  const previewCalls = [];
  const closedDialogs = [];
  const documentRef = { activeElement: null };
  const makeElement = (tagName, id) => {
    let textContent = '';
    const localListeners = {};
    const element = {
      tagName: String(tagName || 'DIV').toUpperCase(),
      id: id || '',
      children: [],
      attributes: {},
      className: '',
      title: '',
      type: '',
      src: '',
      alt: '',
      value: '',
      files: [],
      hidden: false,
      disabled: false,
      selectionStart: 0,
      selectionEnd: 0,
      appendChild(child) {
        element.children.push(child);
        return child;
      },
      querySelectorAll() {
        return [];
      },
      querySelector() {
        return null;
      },
      setAttribute(name, value) {
        element.attributes[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
      },
      removeAttribute(name) {
        delete element.attributes[name];
      },
      addEventListener(type, handler) {
        if (!localListeners[type]) {
          localListeners[type] = [];
        }
        localListeners[type].push(handler);
      },
      dispatchEvent(event) {
        (localListeners[event.type] || []).forEach((handler) => handler(event));
        return true;
      },
      focus() {
        documentRef.activeElement = element;
        focusCalls.push(element.id);
      },
      setSelectionRange(start, end) {
        element.selectionStart = start;
        element.selectionEnd = end;
      },
      click() {
        element.clicked = (element.clicked || 0) + 1;
      },
      classList: {
        add() {},
        remove() {},
        contains() {
          return false;
        }
      }
    };
    Object.defineProperty(element, 'textContent', {
      get() {
        return textContent;
      },
      set(value) {
        textContent = String(value);
        element.children = [];
      }
    });
    return element;
  };
  const byId = (id) => {
    if (!elements[id]) {
      const tag = id === 'agent-chat-input' ? 'textarea' : id === 'agent-chat-image-file' ? 'input' : 'div';
      elements[id] = makeElement(tag, id);
    }
    return elements[id];
  };
  const input = byId('agent-chat-input');
  const pick = byId('agent-chat-image-pick');
  const fileInput = byId('agent-chat-image-file');
  const images = byId('agent-chat-images');
  const host = byId('agent-chat-suggestions');
  const errorRow = byId('agent-chat-error-row');
  const errorText = byId('agent-chat-error');
  byId('agent-chat-retry').hidden = true;
  byId('agent-chat-older').hidden = true;
  byId('agent-chat-command-list').hidden = true;
  images.hidden = true;
  host.hidden = true;
  errorRow.hidden = true;
  const requests = [];
  const posts = [];
  const pageResponse = config.messages || { sessionId: 'ses_a', maxImages: 20, messages: [] };
  const requestData = config.requestData || function (url) {
    if (url.indexOf('/ticket/agent-chats/messages') === 0) {
      return Promise.resolve(pageResponse);
    }
    if (url === '/ticket/image') {
      return Promise.resolve(config.uploadedImage || { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' });
    }
    return Promise.resolve({ sessionId: 'ses_a', commands: [] });
  };
  const postJson = config.postJson || function () {
    return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_1' });
  };
  const sandbox = {
    TicketboxTicketLogic: logic,
    FormData,
    byId,
    document: {
      get activeElement() {
        return documentRef.activeElement;
      },
      createElement(tagName) {
        return makeElement(tagName);
      }
    },
    window: {
      setTimeout(handler) {
        handler();
        return 1;
      },
      clearTimeout() {}
    },
    requestData(url, requestOptions) {
      requests.push({ url, options: requestOptions });
      return requestData(url, requestOptions);
    },
    postJson(url, body) {
      posts.push({ url, body });
      return postJson(url, body);
    },
    console: {
      warn() {}
    },
    showDialog() {},
    closeDialogElement(dialog) {
      closedDialogs.push(dialog && dialog.id ? dialog.id : '');
    },
    agentChatKeepAtBottom() {},
    renderAgentChatTitle() {},
    renderAgentChatHome() {},
    renderAgentChatStatus() {},
    renderAgentChatSubagentBadge() {},
    resetAgentChatContextUsage() {},
    renderAgentChats() {},
    renderAgentChatMessages() {},
    renderAgentChatForms() {},
    syncAgentChatForms() {},
    syncAgentChatAttachButton() {},
    captureAgentChatScrollAnchor() {
      return null;
    },
    syncAgentChatScroll() {},
    loadOpenedAgentChatEntry(id) {
      var entry = { sessionId: id, running: true, sessionStatus: config.sessionStatus || 'idle' };
      var extra = typeof config.entry === 'function' ? config.entry(id) : config.entry;
      if (extra && typeof extra === 'object') {
        Object.keys(extra).forEach(function (key) {
          entry[key] = extra[key];
        });
        entry.sessionId = id;
      }
      sandbox.openedAgentChatEntry = entry;
      return Promise.resolve();
    },
    markAgentChatRead() {},
    loadAgentChatCommands() {
      return Promise.resolve();
    },
    refreshAgentChats() {
      return Promise.resolve();
    },
    clearAgentChatCommands() {},
    autoGrowTextarea() {},
    openImagePreview(image) {
      previewCalls.push(image.id);
    },
    agentChats: null,
    agentChatsSeq: 0,
    openedAgentChatSessionId: '',
    openedAgentChatEntry: null,
    openedAgentChatTitle: '',
    agentChatEntrySeq: 0,
    agentChatSeq: 0,
    agentChatCommandsSeq: 0,
    agentChatState: null,
    agentChatImageState: null,
    agentChatImages: [],
    agentChatImageFlow: null
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-images' });
  sandbox.agentChatState = sandbox.newAgentChatState();
  sandbox.agentChatImageState = sandbox.newImageUploadState();
  sandbox.agentChatImages = [];
  sandbox.agentChatImageFlow = sandbox.makeAgentChatImageFlow();
  sandbox.renderAgentChatImages();
  const settle = async () => {
    for (let i = 0; i < 8; i++) {
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
  const pasteFile = (file) => {
    let prevented = false;
    sandbox.onImagePaste({
      clipboardData: {
        items: [{ kind: 'file', getAsFile: () => file }]
      },
      preventDefault() {
        prevented = true;
      }
    }, sandbox.agentChatImageFlow);
    return prevented;
  };
  return {
    sandbox,
    elements,
    input,
    pick,
    fileInput,
    images,
    host,
    errorRow,
    errorText,
    requests,
    posts,
    focusCalls,
    previewCalls,
    closedDialogs,
    pasteFile,
    settle
  };
}

test('embedded Agent Chat Exit on a closable chat sends the close endpoint without a message, pending bubble, or confirmation and closes the dialog', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const closePost = deferredPromise();
  const harness = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: true, attachedTicketIds: ['t1'] },
    postJson(url) {
      if (url === '/ticket/agent-chats/tmux/close') {
        return closePost.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  const requestsBefore = harness.requests.length;
  const messagesBefore = harness.sandbox.agentChatState.messages.length;
  harness.input.value = '  EXIT  ';
  const send = harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/tmux/close');
  assert.equal(harness.posts[0].body.sessionId, 'ses_a');
  assert.deepEqual(Array.from(Object.keys(harness.posts[0].body)), ['sessionId']);
  assert.equal(harness.input.value, '');
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.sandbox.agentChatState.exitClosePending, true);
  assert.equal(harness.sandbox.agentChatState.pendingSends.length, 0);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
  assert.equal(harness.errorRow.hidden, true);
  assert.equal(harness.requests.length, requestsBefore);
  assert.deepEqual(harness.closedDialogs, []);
  closePost.resolve({ closed: true });
  await send;
  await harness.settle();
  assert.deepEqual(harness.closedDialogs, ['agent-chat-dialog']);
  assert.equal(harness.sandbox.agentChatState.exitClosePending, false);
  assert.equal(harness.sandbox.agentChatState.pendingSends.length, 0);
  assert.equal(harness.sandbox.agentChatState.messages.length, messagesBefore);
  const container = harness.elements['agent-chat-messages'];
  const messageNodes = container
    ? container.children.filter((node) => typeof node.getAttribute === 'function' && node.getAttribute('data-message-id'))
    : [];
  assert.deepEqual(messageNodes, []);
});

test('embedded Agent Chat Exit close failure keeps the dialog open with a cleared composer, mapped error and retry', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const closeBodies = [];
  const harness = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: true, attachedTicketIds: ['t1'] },
    postJson(url, body) {
      if (url === '/ticket/agent-chats/tmux/close') {
        closeBodies.push(body);
        if (closeBodies.length === 1) {
          return Promise.reject(new Error('tmux window busy'));
        }
        return Promise.resolve({});
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.input.value = 'exit';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/tmux/close');
  assert.deepEqual(harness.closedDialogs, []);
  assert.equal(harness.input.value, '');
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.sandbox.agentChatState.exitClosePending, false);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'tmux window busy');
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'tmux window busy');
  assert.equal(harness.sandbox.agentChatState.pendingSends.length, 0);

  harness.input.value = '  EXIT  ';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.posts.length, 2);
  assert.equal(harness.posts[1].url, '/ticket/agent-chats/tmux/close');
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
  assert.equal(harness.errorRow.hidden, true);
  assert.deepEqual(harness.closedDialogs, ['agent-chat-dialog']);
});

test('embedded Agent Chat Exit on a non-closable chat clears the composer and command and completion UI without a request', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: false, attachedTicketIds: ['t1'] },
    postJson() {
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  const requestsBefore = harness.requests.length;
  const list = harness.sandbox.byId('agent-chat-command-list');
  list.hidden = false;
  list.textContent = '/compact';
  harness.host.hidden = false;
  harness.host.appendChild(harness.sandbox.document.createElement('button'));
  harness.sandbox.agentChatState.commandSuggestions = ['/compact'];
  harness.input.value = ' exit ';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.input.value, '');
  assert.deepEqual(harness.posts, []);
  assert.equal(harness.requests.length, requestsBefore);
  assert.equal(list.hidden, true);
  assert.equal(list.textContent, '');
  assert.equal(harness.host.hidden, true);
  assert.deepEqual(Array.from(harness.sandbox.agentChatState.commandSuggestions), []);
  assert.equal(harness.errorRow.hidden, true);
  assert.equal(harness.input.disabled, false);
  assert.deepEqual(harness.closedDialogs, []);
});

test('embedded Agent Chat reopen clears an Exit close failure error', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: true, attachedTicketIds: ['t1'] },
    postJson(url) {
      if (url === '/ticket/agent-chats/tmux/close') {
        return Promise.reject(new Error('tmux window busy'));
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.input.value = 'exit';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'tmux window busy');

  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
  assert.equal(harness.errorRow.hidden, true);
  assert.equal(harness.errorText.textContent, '');
});

test('embedded Agent Chat Exit leaves non-Exit text, slash forms and exit with staged images on the normal send path', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: true, attachedTicketIds: ['t1'] },
    messages: { sessionId: 'ses_a', maxImages: 20, messages: [] },
    uploadedImage: { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' },
    postJson() {
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  for (const text of ['hello', '/exit', 'quit', ':q', 'exit please']) {
    harness.input.value = text;
    await harness.sandbox.sendAgentChatMessage();
    await harness.settle();
    const sent = harness.posts[harness.posts.length - 1];
    assert.equal(sent.url, '/ticket/agent-chats/messages', text);
    assert.equal(sent.body.text, text, text);
    assert.equal(sent.body.sessionId, 'ses_a', text);
  }

  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  harness.input.value = 'exit';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  const sent = harness.posts[harness.posts.length - 1];
  assert.equal(sent.url, '/ticket/agent-chats/messages');
  assert.equal(sent.body.text, 'exit');
  assert.deepEqual(Array.from(sent.body.imageIds), ['img-a']);
  assert.deepEqual(harness.closedDialogs, []);
});

test('embedded Agent Chat pending Exit close disables the composer and blocks duplicate sends until it settles', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const closePost = deferredPromise();
  const harness = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: true, attachedTicketIds: ['t1'] },
    postJson(url) {
      if (url === '/ticket/agent-chats/tmux/close') {
        return closePost.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.input.value = 'exit';
  const pending = harness.sandbox.sendAgentChatMessage();
  let duplicateExit = null;
  try {
    assert.equal(harness.posts.length, 1);
    assert.equal(harness.posts[0].url, '/ticket/agent-chats/tmux/close');
    assert.equal(harness.sandbox.agentChatState.exitClosePending, true);
    assert.equal(harness.input.disabled, true);
    assert.equal(harness.pick.disabled, true);
    assert.equal(harness.fileInput.disabled, true);

    harness.input.value = 'hello';
    await harness.sandbox.sendAgentChatMessage();
    harness.input.value = 'exit';
    duplicateExit = harness.sandbox.sendAgentChatMessage();
    await harness.settle();
    assert.equal(harness.posts.length, 1, 'duplicate sends while the Exit close is pending must be ignored');
    assert.equal(harness.sandbox.agentChatState.sending, false);
  } finally {
    closePost.resolve({});
    await pending;
    if (duplicateExit) {
      await duplicateExit;
    }
    await harness.settle();
  }
  assert.deepEqual(harness.closedDialogs, ['agent-chat-dialog']);
  assert.equal(harness.sandbox.agentChatState.exitClosePending, false);
});

test('embedded Agent Chat stale Exit close responses after switching chats are ignored', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const entry = (id) => ({ running: true, canCloseTmux: id === 'ses_a', attachedTicketIds: ['t1'] });
  const closeSuccess = deferredPromise();
  const harness = makeAgentChatImageHarness(indexSource, {
    entry,
    postJson(url) {
      if (url === '/ticket/agent-chats/tmux/close') {
        return closeSuccess.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.input.value = 'exit';
  const pending = harness.sandbox.sendAgentChatMessage();
  harness.sandbox.openAgentChat('ses_b');
  await harness.settle();
  const stateB = harness.sandbox.agentChatState;
  harness.input.value = 'unsent in b';
  closeSuccess.resolve({});
  await pending;
  await harness.settle();
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_b');
  assert.equal(harness.sandbox.agentChatState, stateB);
  assert.equal(stateB.sendErrorMessage, '');
  assert.equal(harness.input.value, 'unsent in b');
  assert.deepEqual(harness.closedDialogs, []);

  const closeFailure = deferredPromise();
  const failed = makeAgentChatImageHarness(indexSource, {
    entry,
    postJson(url) {
      if (url === '/ticket/agent-chats/tmux/close') {
        return closeFailure.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  failed.sandbox.openAgentChat('ses_a');
  await failed.settle();
  failed.input.value = 'exit';
  const failedPending = failed.sandbox.sendAgentChatMessage();
  failed.sandbox.openAgentChat('ses_b');
  await failed.settle();
  const failedStateB = failed.sandbox.agentChatState;
  closeFailure.reject(new Error('stale close failure'));
  await failedPending;
  await failed.settle();
  assert.equal(failed.sandbox.openedAgentChatSessionId, 'ses_b');
  assert.equal(failed.sandbox.agentChatState, failedStateB);
  assert.equal(failedStateB.sendErrorMessage, '');
  assert.equal(failed.errorRow.hidden, true);
  assert.deepEqual(failed.closedDialogs, []);
});

test('embedded Agent Chat stale Exit close responses after closing the dialog are ignored', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const closeSuccess = deferredPromise();
  const harness = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: true, attachedTicketIds: ['t1'] },
    postJson(url) {
      if (url === '/ticket/agent-chats/tmux/close') {
        return closeSuccess.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.input.value = 'exit';
  const pending = harness.sandbox.sendAgentChatMessage();
  harness.sandbox.closeAgentChat();
  assert.deepEqual(harness.closedDialogs, ['agent-chat-dialog']);
  closeSuccess.resolve({});
  await pending;
  await harness.settle();
  assert.deepEqual(harness.closedDialogs, ['agent-chat-dialog']);
  assert.equal(harness.sandbox.agentChatState.exitClosePending, false);

  const closeFailure = deferredPromise();
  const failed = makeAgentChatImageHarness(indexSource, {
    entry: { running: true, canCloseTmux: true, attachedTicketIds: ['t1'] },
    postJson(url) {
      if (url === '/ticket/agent-chats/tmux/close') {
        return closeFailure.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_x' });
    }
  });
  failed.sandbox.openAgentChat('ses_a');
  await failed.settle();
  failed.input.value = 'exit';
  const failedPending = failed.sandbox.sendAgentChatMessage();
  failed.sandbox.closeAgentChat();
  closeFailure.reject(new Error('late close failure'));
  await failedPending;
  await failed.settle();
  assert.equal(failed.errorRow.hidden, true);
  assert.equal(failed.errorText.textContent, '');
  assert.equal(failed.sandbox.agentChatState.sendErrorMessage, '');
  assert.equal(failed.sandbox.agentChatState.exitClosePending, false);
  assert.deepEqual(failed.closedDialogs, ['agent-chat-dialog']);
});

test('embedded Agent Chat composer inserts Image Placeholders at the caret, labels staged thumbnails and renumbers on removal', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const uploadIds = ['img-a', 'img-b', 'img-c'];
  let uploadIndex = 0;
  const harness = makeAgentChatImageHarness(indexSource, {
    messages: { sessionId: 'ses_a', maxImages: 20, messages: [] },
    requestData(url) {
      if (url === '/ticket/image') {
        const id = uploadIds[uploadIndex++];
        return Promise.resolve({ id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
      }
      return Promise.resolve({ sessionId: 'ses_a', maxImages: 20, messages: [] });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();

  harness.input.value = 'hi there';
  harness.input.selectionStart = 3;
  harness.input.selectionEnd = 3;
  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  await harness.settle();
  assert.equal(harness.input.value, 'hi [image1]there');
  assert.equal(harness.input.selectionStart, 11);
  assert.equal(harness.input.selectionEnd, 11);
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  assert.equal(harness.images.children[0].children[1].textContent, '[image1]');
  assert.ok(harness.focusCalls.includes('agent-chat-input'), 'focus must return to the composer after upload');

  harness.input.value = 'start ';
  harness.input.selectionStart = 6;
  harness.input.selectionEnd = 6;
  harness.sandbox.enqueueImageFiles(harness.sandbox.agentChatImageFlow, [
    { name: 'b.png', type: 'image/png' },
    { name: 'c.png', type: 'image/png' }
  ]);
  await harness.settle();
  assert.equal(harness.input.value, 'start [image2] [image3]');
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a', 'img-b', 'img-c']);
  assert.deepEqual(
    harness.images.children.map((thumb) => thumb.children[1].textContent),
    ['[image1]', '[image2]', '[image3]']
  );

  harness.images.children[1].children[2].dispatchEvent({ type: 'click' });
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a', 'img-c']);
  assert.equal(harness.input.value, 'start  [image2]');
  assert.deepEqual(
    harness.images.children.map((thumb) => thumb.children[1].textContent),
    ['[image1]', '[image2]']
  );
});

test('embedded Agent Chat composer stages pasted and dropped images, previews and removes them, and disables controls while disabled or pending', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = [];
  const harness = makeAgentChatImageHarness(indexSource, {
    messages: { sessionId: 'ses_a', maxImages: 3, messages: [] },
    requestData(url) {
      if (url === '/ticket/image') {
        const deferred = deferredPromise();
        pending.push(deferred);
        return deferred.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', maxImages: 3, messages: [] });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.sandbox.agentChatState.maxImages, 3);
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.pick.disabled, false);
  assert.equal(harness.fileInput.disabled, false);
  assert.equal(harness.images.hidden, true);

  const fileA = { name: 'a.png', type: 'image/png' };
  assert.equal(harness.pasteFile(fileA), true);
  assert.equal(harness.sandbox.agentChatImageState.pending, 1);
  assert.equal(harness.input.disabled, true, 'composer textarea must be disabled while image uploads are pending');
  assert.equal(harness.pick.disabled, true, 'image picker must be disabled while uploads are pending');
  assert.equal(harness.fileInput.disabled, true);
  pending[0].resolve({ id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' });
  await harness.settle();
  assert.equal(harness.sandbox.agentChatImageState.pending, 0);
  assert.equal(harness.input.disabled, false, 'composer textarea must re-enable after image uploads settle');
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  assert.ok(harness.focusCalls.includes('agent-chat-input'), 'focus must be restored to the composer after upload');
  assert.equal(harness.images.hidden, false);
  assert.equal(harness.images.children.length, 1);
  const firstThumb = harness.images.children[0];
  assert.equal(firstThumb.children.length, 3, 'staged thumbnail must render preview, label and remove controls');
  assert.equal(firstThumb.children[1].textContent, '[image1]');
  assert.equal(harness.input.value, '[image1]');
  firstThumb.children[0].dispatchEvent({ type: 'click' });
  assert.deepEqual(harness.previewCalls, ['img-a']);

  let dropPrevented = false;
  harness.sandbox.onImageDrop({
    dataTransfer: { files: [{ name: 'd.png', type: 'image/png' }] },
    preventDefault() {
      dropPrevented = true;
    }
  }, harness.sandbox.agentChatImageFlow, harness.input);
  assert.equal(dropPrevented, true);
  pending[1].resolve({ id: 'img-d', filename: 'd.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-d' });
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a', 'img-d']);
  assert.equal(harness.input.value, '[image1][image2]');
  assert.equal(harness.images.children[1].children[1].textContent, '[image2]');
  harness.images.children[1].children[2].dispatchEvent({ type: 'click' });
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  assert.equal(harness.input.value, '[image1]');

  harness.pasteFile({ name: 'b.png', type: 'image/png' });
  pending[2].resolve({ id: 'img-b', filename: 'b.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-b' });
  await harness.settle();
  assert.deepEqual(Array.from(harness.sandbox.agentChatImages, (image) => image.id), ['img-a', 'img-b']);
  harness.images.children[0].children[2].dispatchEvent({ type: 'click' });
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-b']);
  assert.equal(harness.input.value, '[image1]', 'removing an image must remove its placeholder and renumber the rest');
  assert.equal(harness.images.children[0].children[1].textContent, '[image1]');

  harness.pasteFile({ name: 'c.png', type: 'image/png' });
  pending[3].resolve({ id: 'img-c', filename: 'c.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-c' });
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-b', 'img-c']);

  harness.sandbox.agentChatImageFlow.reset([]);
  harness.pasteFile({ name: 'b.png', type: 'image/png' });
  pending[4].resolve({ id: 'img-b', filename: 'b.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-b' });
  await harness.settle();
  assert.equal(harness.images.children[0].children.length, 3);
  harness.sandbox.agentChatState.sending = true;
  harness.sandbox.updateAgentChatControls();
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.pick.disabled, true);
  assert.equal(harness.fileInput.disabled, true);
  assert.equal(harness.images.children[0].children.length, 2, 'staged removal must be disabled while sending');
  harness.sandbox.agentChatState.sending = false;
  harness.sandbox.updateAgentChatControls();
  assert.equal(harness.images.children[0].children.length, 3);

  harness.sandbox.closeAgentChat();
  assert.deepEqual(harness.sandbox.agentChatImages, []);
  assert.equal(harness.images.hidden, true);

  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.pasteFile({ name: 'late.png', type: 'image/png' });
  const closedLate = pending[pending.length - 1];
  harness.sandbox.closeAgentChat();
  closedLate.resolve({ id: 'img-closed', filename: 'late.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-closed' });
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages, [], 'late upload response must add nothing after close');
  assert.equal(harness.images.hidden, true);

  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.pasteFile({ name: 'late.png', type: 'image/png' });
  const switchedLate = pending[pending.length - 1];
  harness.sandbox.openAgentChat('ses_b');
  switchedLate.resolve({ id: 'img-switched', filename: 'late.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-switched' });
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages, [], 'late upload response must add nothing after chat switch');
  assert.equal(harness.images.hidden, true);
});

test('embedded Agent Chat composer blocks sending, clearing, image actions and pastes while a pending Question Form exists, preserves the draft and re-enables when the form is answered', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const descendantForm = { id: 'frm_1', sessionId: 'ses_child' };
  const pages = [
    { sessionId: 'ses_a', maxImages: 20, messages: [], pendingForms: [] },
    { sessionId: 'ses_a', maxImages: 20, messages: [], pendingForms: [descendantForm] },
    { sessionId: 'ses_a', maxImages: 20, messages: [], pendingForms: [] },
    { sessionId: 'ses_a', maxImages: 20, messages: [], pendingForms: [] }
  ];
  let pageIndex = 0;
  const harness = makeAgentChatImageHarness(indexSource, {
    requestData(url) {
      if (url === '/ticket/image') {
        return Promise.resolve({ id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' });
      }
      const page = pages[Math.min(pageIndex, pages.length - 1)];
      pageIndex += 1;
      return Promise.resolve(page);
    }
  });
  const keyEvent = (key, extra) => {
    const event = {
      key,
      isComposing: false,
      keyCode: 0,
      shiftKey: false,
      ctrlKey: false,
      metaKey: false,
      altKey: false,
      prevented: false,
      stopped: false,
      preventDefault() {
        event.prevented = true;
      },
      stopPropagation() {
        event.stopped = true;
      }
    };
    Object.assign(event, extra || {});
    return event;
  };

  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.input.disabled, false);

  harness.input.value = 'my draft ';
  harness.input.selectionStart = 9;
  harness.input.selectionEnd = 9;
  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  assert.equal(harness.input.value, 'my draft [image1]');

  await harness.sandbox.loadAgentChat('ses_a', false);
  await harness.settle();
  assert.equal(harness.sandbox.agentChatState.pendingForms.length, 1);
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.pick.disabled, true);
  assert.equal(harness.fileInput.disabled, true);
  assert.equal(harness.input.value, 'my draft [image1]');
  assert.equal(harness.images.children[0].children.length, 2, 'staged removal must be disabled while a pending Question Form exists');
  assert.equal(harness.sandbox.agentChatImageFlow.canEnqueue(), false);

  const enter = keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(enter);
  await harness.settle();
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.input.value, 'my draft [image1]');

  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.input.value, 'my draft [image1]');
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);

  const ctrlC = keyEvent('c', { ctrlKey: true });
  harness.sandbox.onAgentChatInputKeydown(ctrlC);
  assert.equal(ctrlC.prevented, false);
  assert.equal(harness.input.value, 'my draft [image1]');
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);

  const requestsBefore = harness.requests.length;
  assert.equal(harness.pasteFile({ name: 'b.png', type: 'image/png' }), false);
  await harness.settle();
  assert.equal(harness.requests.length, requestsBefore);
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);

  let dropPrevented = false;
  harness.sandbox.onImageDrop({
    dataTransfer: { files: [{ name: 'd.png', type: 'image/png' }] },
    preventDefault() {
      dropPrevented = true;
    }
  }, harness.sandbox.agentChatImageFlow, harness.input);
  await harness.settle();
  assert.equal(dropPrevented, false);
  assert.equal(harness.requests.length, requestsBefore);
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  assert.equal(harness.input.value, 'my draft [image1]');

  await harness.sandbox.submitAgentChatForm(descendantForm.id);
  await harness.settle();
  assert.equal(harness.sandbox.agentChatState.pendingForms.length, 0);
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/forms/reply');
  assert.equal(harness.posts[0].body.sessionId, 'ses_child');
  assert.equal(harness.posts[0].body.formId, 'frm_1');
  assert.deepEqual(harness.posts[0].body.answer, {});
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.pick.disabled, false);
  assert.equal(harness.fileInput.disabled, false);
  assert.equal(harness.input.value, 'my draft [image1]');
  assert.equal(harness.images.children[0].children.length, 3, 'staged removal must re-enable after the pending Question Form settles');

  const enterAgain = keyEvent('Enter');
  harness.sandbox.onAgentChatInputKeydown(enterAgain);
  await harness.settle();
  assert.equal(harness.posts.length, 2);
  assert.equal(harness.posts[1].url, '/ticket/agent-chats/messages');
  assert.match(harness.posts[1].body.messageId, /^msg_/);
  const { messageId: draftSendId, ...draftBody } = harness.posts[1].body;
  assert.deepEqual(draftBody, { sessionId: 'ses_a', text: 'my draft [image1]', imageIds: ['img-a'] });
});

test('embedded Agent Chat hides the composer and Add Images only while a pending Question Form exists and preserves the draft and staged images', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = { sessionId: 'ses_a', maxImages: 20, messages: [], pendingForms: [] };
  const harness = makeAgentChatImageHarness(indexSource, { messages: page });
  const composer = harness.sandbox.byId('agent-chat-composer');
  const close = harness.sandbox.byId('agent-chat-close');
  const contextUsage = harness.sandbox.byId('agent-chat-context-usage');
  close.hidden = false;
  contextUsage.hidden = false;
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(composer.hidden, false);
  assert.equal(harness.pick.hidden, false);

  harness.input.value = 'keep draft ';
  harness.input.selectionStart = harness.input.value.length;
  harness.input.selectionEnd = harness.input.value.length;
  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  assert.equal(harness.input.value, 'keep draft [image1]');

  page.pendingForms = [{ id: 'frm_1', sessionId: 'ses_a' }];
  await harness.sandbox.loadAgentChat('ses_a', false);
  assert.equal(composer.hidden, true);
  assert.equal(harness.pick.hidden, true);
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.input.value, 'keep draft [image1]');
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);
  assert.equal(harness.images.children.length, 1);
  assert.equal(close.hidden, false);
  assert.equal(contextUsage.hidden, false);

  page.pendingForms = [];
  await harness.sandbox.loadAgentChat('ses_a', false);
  assert.equal(composer.hidden, false);
  assert.equal(harness.pick.hidden, false);
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.input.value, 'keep draft [image1]');
  assert.deepEqual(harness.sandbox.agentChatImages.map((image) => image.id), ['img-a']);

  const states = [
    { name: 'sending', apply() { harness.sandbox.agentChatState.sending = true; } },
    { name: 'unavailable', apply() { harness.sandbox.agentChatState.unavailable = true; } },
    { name: 'no history', apply() { harness.sandbox.agentChatState.historyAvailable = false; } }
  ];
  states.forEach((state) => {
    Object.assign(harness.sandbox.agentChatState, { sending: false, unavailable: false, historyAvailable: true });
    state.apply();
    harness.sandbox.updateAgentChatControls();
    assert.equal(composer.hidden, false, state.name + ' must keep the composer visible');
    assert.equal(harness.pick.hidden, false, state.name + ' must keep Add Images visible');
    assert.equal(harness.input.disabled, true, state.name + ' must keep the composer disabled');
  });
});

test('embedded Agent Chat composer reports upload, limit and pending errors in the Agent Chat error area', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const uploads = [];
  const harness = makeAgentChatImageHarness(indexSource, {
    messages: { sessionId: 'ses_a', maxImages: 2, messages: [] },
    requestData(url) {
      if (url === '/ticket/image') {
        const deferred = deferredPromise();
        uploads.push(deferred);
        return deferred.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', maxImages: 2, messages: [] });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();

  harness.pasteFile({ name: 'bad.txt', type: 'text/plain' });
  uploads[0].reject(new Error('Only PNG, JPEG, GIF and WebP images are allowed'));
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatImages, []);
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'Only PNG, JPEG, GIF and WebP images are allowed');

  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  uploads[1].resolve(image('img-a'));
  await harness.settle();
  harness.pasteFile({ name: 'b.png', type: 'image/png' });
  uploads[2].resolve(image('img-b'));
  await harness.settle();
  const uploadCountBefore = harness.requests.filter((request) => request.url === '/ticket/image').length;
  harness.sandbox.enqueueImageFiles(harness.sandbox.agentChatImageFlow, [{ name: 'c.png', type: 'image/png' }]);
  assert.equal(harness.requests.filter((request) => request.url === '/ticket/image').length, uploadCountBefore);
  assert.deepEqual(harness.sandbox.agentChatImages.map((item) => item.id), ['img-a', 'img-b']);
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'At most 2 images are allowed');

  harness.sandbox.agentChatImageFlow.reset([]);
  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  harness.input.value = 'hello';
  await harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'Wait for image uploads to finish.');
  uploads[3].resolve(image('img-a'));
  await harness.settle();
  assert.equal(harness.sandbox.agentChatImageState.pending, 0);
  assert.deepEqual(Array.from(harness.sandbox.agentChatImages, (item) => item.id), ['img-a']);
});

test('embedded Agent Chat composer sends ordered imageIds with placeholder text, image-only and slash text, and clears images on success, failure, close or chat switch', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  let postHandler = () => Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_1' });
  const harness = makeAgentChatImageHarness(indexSource, {
    messages: { sessionId: 'ses_a', maxImages: 20, messages: [] },
    uploadedImage: { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' },
    postJson(url, body) {
      return postHandler(url, body);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  const stage = async (id) => {
    harness.sandbox.requestData = async function (url) {
      if (url === '/ticket/image') {
        return { id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id };
      }
      return { sessionId: 'ses_a', maxImages: 20, messages: [] };
    };
    harness.pasteFile({ name: id + '.png', type: 'image/png' });
    await harness.settle();
  };

  await stage('img-a');
  await stage('img-b');
  harness.input.value = '  hello [image1] [image2]  ';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
  assert.match(harness.posts[0].body.messageId, /^msg_/);
  const { messageId: firstSendId, ...firstSendBody } = harness.posts[0].body;
  assert.deepEqual(firstSendBody, { sessionId: 'ses_a', text: 'hello [image1] [image2]', imageIds: ['img-a', 'img-b'] });
  assert.equal(harness.input.value, '');
  assert.deepEqual(harness.sandbox.agentChatImages, []);
  assert.equal(harness.images.hidden, true);

  await stage('img-a');
  assert.equal(harness.input.value, '[image1]');
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.match(harness.posts[1].body.messageId, /^msg_/);
  const { messageId: secondSendId, ...secondSendBody } = harness.posts[1].body;
  assert.deepEqual(secondSendBody, { sessionId: 'ses_a', text: '[image1]', imageIds: ['img-a'] });

  await stage('img-a');
  harness.input.value = '/compact';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.match(harness.posts[2].body.messageId, /^msg_/);
  const { messageId: thirdSendId, ...thirdSendBody } = harness.posts[2].body;
  assert.deepEqual(thirdSendBody, { sessionId: 'ses_a', text: '/compact', imageIds: ['img-a'] });

  await stage('img-a');
  const deferredPost = deferredPromise();
  postHandler = () => deferredPost.promise;
  harness.input.value = 'wait for send';
  const pendingSend = harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.pick.disabled, true, 'image picker must be disabled while sending');
  assert.equal(harness.fileInput.disabled, true);
  deferredPost.resolve({ sessionId: 'ses_a', messageId: 'msg_3' });
  await pendingSend;
  await harness.settle();
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.pick.disabled, false);

  await stage('img-a');
  postHandler = () => Promise.reject(new Error('OpenCode service is offline'));
  harness.input.value = '  keep [image1] me [image2]  ';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.posts.length, 5);
  assert.equal(harness.input.value, '  keep  me   ');
  assert.deepEqual(harness.sandbox.agentChatImages, []);
  assert.equal(harness.images.hidden, true);
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'OpenCode service is offline');

  postHandler = () => Promise.resolve({ sessionId: 'ses_a', messageId: 'msg_2' });
  await stage('img-a');
  harness.sandbox.closeAgentChat();
  assert.deepEqual(harness.sandbox.agentChatImages, []);
  assert.equal(harness.images.hidden, true);

  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  await stage('img-a');
  assert.equal(harness.sandbox.agentChatImages.length, 1);
  harness.sandbox.openAgentChat('ses_b');
  assert.deepEqual(harness.sandbox.agentChatImages, []);
  assert.equal(harness.images.hidden, true);
});

test('embedded Agent Chat Ctrl+C is blocked while an image upload is pending and clears staged images, command menu and draft once settled', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = [];
  const harness = makeAgentChatImageHarness(indexSource, {
    messages: { sessionId: 'ses_a', maxImages: 3, messages: [] },
    requestData(url) {
      if (url === '/ticket/image') {
        const deferred = deferredPromise();
        pending.push(deferred);
        return deferred.promise;
      }
      return Promise.resolve({ sessionId: 'ses_a', maxImages: 3, messages: [] });
    }
  });
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  const ctrlCEvent = () => {
    const event = {
      key: 'c',
      ctrlKey: true,
      metaKey: false,
      altKey: false,
      shiftKey: false,
      isComposing: false,
      keyCode: 0,
      prevented: false,
      preventDefault() {
        event.prevented = true;
      }
    };
    return event;
  };
  const openMenuAndError = () => {
    harness.sandbox.agentChatState.commands = ['compact'];
    harness.sandbox.agentChatState.commandSuggestions = ['compact'];
    harness.sandbox.agentChatState.commandActiveIndex = 0;
    list.hidden = false;
    list.textContent = 'old row';
    harness.input.setAttribute('aria-expanded', 'true');
    harness.input.setAttribute('aria-activedescendant', 'agent-chat-command-option-0');
    harness.errorRow.hidden = false;
    harness.errorText.textContent = 'existing error';
  };
  const list = harness.sandbox.byId('agent-chat-command-list');
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  pending[0].resolve(image('img-a'));
  await harness.settle();
  assert.deepEqual(Array.from(harness.sandbox.agentChatImages, (item) => item.id), ['img-a']);

  harness.fileInput.value = 'b.png';
  harness.pasteFile({ name: 'b.png', type: 'image/png' });
  assert.equal(harness.sandbox.agentChatImageState.pending, 1);
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.pick.disabled, true);
  assert.equal(harness.fileInput.disabled, true);
  openMenuAndError();
  harness.input.value = 'draft text';
  harness.input.selectionStart = 0;
  harness.input.selectionEnd = 5;
  harness.input.focus();
  const stateBefore = harness.sandbox.agentChatState;
  const historyBefore = stateBefore.messages;
  const requestsBefore = harness.requests.length;
  const generationBefore = harness.sandbox.agentChatImageState.generation;
  const focusBefore = harness.focusCalls.length;
  const blocked = ctrlCEvent();
  harness.sandbox.onAgentChatInputKeydown(blocked);

  assert.equal(blocked.prevented, false);
  assert.equal(harness.input.value, 'draft text');
  assert.deepEqual(Array.from(harness.sandbox.agentChatImages, (item) => item.id), ['img-a']);
  assert.equal(harness.images.hidden, false);
  assert.equal(harness.images.children.length, 1);
  assert.equal(harness.sandbox.agentChatImageState.pending, 1);
  assert.equal(harness.sandbox.agentChatImageState.generation, generationBefore);
  assert.equal(harness.fileInput.value, 'b.png');
  assert.equal(harness.pick.disabled, true);
  assert.equal(harness.fileInput.disabled, true);
  assert.equal(list.hidden, false);
  assert.equal(list.textContent, 'old row');
  assert.equal(harness.sandbox.agentChatState.commandSuggestions.length, 1);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'true');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), 'agent-chat-command-option-0');
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'existing error');
  assert.equal(harness.focusCalls.length, focusBefore);
  assert.equal(harness.requests.length, requestsBefore);
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.sandbox.agentChatState, stateBefore);
  assert.equal(harness.sandbox.agentChatState.messages, historyBefore);

  pending[1].resolve(image('img-b'));
  await harness.settle();
  assert.equal(harness.sandbox.agentChatImageState.pending, 0);
  assert.deepEqual(harness.sandbox.agentChatImages.map((item) => item.id), ['img-a', 'img-b']);
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.pick.disabled, false);
  assert.equal(harness.fileInput.disabled, false);

  openMenuAndError();
  harness.input.value = 'draft text';
  harness.input.selectionStart = 0;
  harness.input.selectionEnd = 5;
  harness.input.focus();
  const stateBeforeClear = harness.sandbox.agentChatState;
  const historyBeforeClear = stateBeforeClear.messages;
  const generationBeforeClear = harness.sandbox.agentChatImageState.generation;
  const focusBeforeClear = harness.focusCalls.length;
  const cleared = ctrlCEvent();
  harness.sandbox.onAgentChatInputKeydown(cleared);

  assert.equal(cleared.prevented, true);
  assert.equal(harness.input.value, '');
  assert.deepEqual(harness.sandbox.agentChatImages, []);
  assert.equal(harness.images.hidden, true);
  assert.deepEqual(harness.images.children, []);
  assert.equal(harness.sandbox.agentChatImageState.pending, 0);
  assert.equal(harness.sandbox.agentChatImageState.generation, generationBeforeClear + 1);
  assert.deepEqual(harness.sandbox.agentChatImageState.queue, []);
  assert.equal(harness.sandbox.agentChatImageState.running, false);
  assert.equal(harness.fileInput.value, '');
  assert.equal(harness.pick.disabled, false);
  assert.equal(harness.fileInput.disabled, false);
  assert.equal(harness.input.disabled, false);
  assert.equal(list.hidden, true);
  assert.equal(list.textContent, '');
  assert.deepEqual(list.children, []);
  assert.equal(harness.sandbox.agentChatState.commandSuggestions.length, 0);
  assert.equal(harness.sandbox.agentChatState.commandActiveIndex, -1);
  assert.equal(harness.input.getAttribute('aria-expanded'), 'false');
  assert.equal(harness.input.getAttribute('aria-activedescendant'), null);
  assert.equal(harness.sandbox.document.activeElement, harness.input);
  assert.ok(harness.focusCalls.slice(focusBeforeClear).includes('agent-chat-input'));
  assert.equal(harness.requests.length, requestsBefore);
  assert.equal(harness.posts.length, 0);
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_a');
  assert.equal(harness.sandbox.agentChatState, stateBeforeClear);
  assert.equal(harness.sandbox.agentChatState.messages, historyBeforeClear);
  assert.equal(harness.errorRow.hidden, false);
  assert.equal(harness.errorText.textContent, 'existing error');
});

test('embedded Agent Chat command autocomplete wires keyboard, blur, pointer selection, send and disabled clearing', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /addEventListener\('blur', onAgentChatInputBlur\)/);
  assert.match(
    index,
    /function onAgentChatInputBlur\(\) \{[\s\S]*?window\.setTimeout\(function \(\) \{[\s\S]*?document\.activeElement === byId\('agent-chat-input'\)[\s\S]*?clearAgentChatCommandMenu\(\);[\s\S]*?\}, 0\);/
  );
  assert.match(
    index,
    /option\.addEventListener\('pointerdown', function \(event\) \{\s*event\.preventDefault\(\);\s*\}\);/
  );
  assert.match(
    index,
    /option\.addEventListener\('mousedown', function \(event\) \{\s*event\.preventDefault\(\);\s*\}\);/
  );
  assert.match(index, /option\.addEventListener\('click', function \(\) \{\s*selectAgentChatCommand\(index\);\s*\}\);/);
  assert.match(
    index,
    /function selectAgentChatCommand\(index\) \{[\s\S]*?agentChatCommandSelectionText\(input\.value, name\);[\s\S]*?clearAgentChatCommandMenu\(\);[\s\S]*?input\.focus\(\);[\s\S]*?\}/
  );
  const selectStart = index.indexOf('function selectAgentChatCommand(index) {');
  const selectEnd = index.indexOf('function loadAgentChatCommands(', selectStart);
  assert.ok(selectStart !== -1 && selectEnd !== -1, 'missing selectAgentChatCommand');
  assert.equal(index.slice(selectStart, selectEnd).includes('sendAgentChatMessage'), false);
  assert.equal(index.slice(selectStart, selectEnd).includes('postJson'), false);
  assert.match(index, /function highlightAgentChatCommand\(index\) \{[\s\S]*?aria-selected[\s\S]*?aria-activedescendant[\s\S]*?scrollIntoView\(\{ block: 'nearest' \}\)/);
  assert.match(index, /function onAgentChatInputKeydown\(event\) \{[\s\S]*?agentChatCommandKeyAction\([\s\S]*?event\.stopPropagation\(\);[\s\S]*?agentChatComposerKeyAction\(event\)/);
  assert.match(index, /function updateAgentChatControls\(\) \{[\s\S]*?if \(input\.disabled\) \{\s*clearAgentChatCommandMenu\(\);\s*\}/);
  assert.match(index, /async function sendAgentChatMessage\(\) \{[\s\S]*?clearAgentChatCommandMenu\(\);[\s\S]*?agentChatState\.sending = true;/);
});

// Seam: embedded Agent Chat open/send functions executed in a VM with fake DOM and stubbed dialog/render/load calls.

function extractEmbeddedFunction(indexSource, signature) {
  const start = indexSource.indexOf(signature);
  assert.ok(start !== -1, 'missing ' + signature);
  const end = indexSource.indexOf('\n  }', start);
  assert.ok(end !== -1, 'unterminated ' + signature);
  return indexSource.slice(start, end + 4);
}

function fakeDomElement(tagName) {
  let textContent = '';
  const element = {
    tagName: String(tagName).toUpperCase(),
    children: [],
    attributes: {},
    className: '',
    title: '',
    colSpan: undefined,
    appendChild(child) {
      element.children.push(child);
      return child;
    },
    setAttribute(name, value) {
      element.attributes[name] = String(value);
    },
    getAttribute(name) {
      return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
    },
    addEventListener() {}
  };
  Object.defineProperty(element, 'textContent', {
    get() {
      return textContent;
    },
    set(value) {
      textContent = String(value);
      element.children = [];
    }
  });
  return element;
}

function makeHomeOptionDialogHarness(indexSource, options) {
  const config = options || {};
  const records = {
    confirm: [],
    posts: [],
    refresh: [],
    filter: [],
    closed: []
  };
  const elements = {};
  function makeElement(id, tagName) {
    return {
      id,
      tagName: String(tagName || 'div').toUpperCase(),
      value: '',
      textContent: '',
      hidden: id === 'home-option-delete',
      disabled: false,
      maxLength: 0,
      open: false,
      focused: false,
      listeners: {},
      addEventListener(type, listener) {
        this.listeners[type] = listener;
      },
      focus() {
        this.focused = true;
      },
      click() {
        if (this.disabled) {
          return;
        }
        if (this.listeners.click) {
          this.listeners.click({ target: this });
        }
      },
      reset() {}
    };
  }
  [
    ['home-option-dialog', 'dialog'],
    ['home-option-form', 'form'],
    ['home-option-dialog-title', 'h2'],
    ['home-option-name', 'input'],
    ['home-option-absolute-path', 'input'],
    ['home-option-extra-prompt', 'textarea'],
    ['home-option-form-error', 'p'],
    ['home-option-error', 'p'],
    ['home-option-delete', 'button'],
    ['home-option-cancel', 'button'],
    ['home-option-save', 'button'],
    ['home-option-add', 'button']
  ].forEach(([id, tag]) => {
    elements[id] = makeElement(id, tag);
  });
  elements['home-option-form-error'].hidden = true;
  elements['home-option-error'].hidden = true;
  elements['home-option-form'].reset = function () {
    elements['home-option-name'].value = '';
    elements['home-option-absolute-path'].value = '';
    elements['home-option-extra-prompt'].value = '';
  };

  let source = [
    'var editingHomeOption = null;',
    'var homeOptionPending = false;',
    extractEmbeddedFunction(indexSource, 'function showError(id, message) {'),
    extractEmbeddedFunction(indexSource, 'function openHomeOptionDialog(entry, copySource) {'),
    extractEmbeddedFunction(indexSource, 'function closeHomeOptionDialog() {'),
    extractEmbeddedFunction(indexSource, 'function setHomeOptionPending(pending) {'),
    extractEmbeddedFunction(indexSource, 'async function deleteHomeOption(entry) {')
  ].join('\n\n');
  if (config.wireDelete) {
    const wiring = indexSource.match(/byId\('home-option-delete'\)\.addEventListener\('click', function \(\) \{\s*deleteHomeOption\(editingHomeOption\);\s*\}\);/);
    assert.ok(wiring, 'missing Home Option Delete button click wiring');
    source += '\n\n' + wiring[0];
  }

  const sandbox = {
    TicketboxTicketLogic: logic,
    homeState: { maxNameLen: 512, page: config.page || 2 },
    byId(id) {
      return elements[id] || null;
    },
    document: {
      querySelectorAll() {
        return [];
      }
    },
    showDialog(dialog) {
      dialog.open = true;
    },
    closeDialogElement(dialog) {
      dialog.open = false;
      records.closed.push(dialog.id);
    },
    askConfirm(title, message, okLabel, danger, withRemark) {
      records.confirm.push({ title, message, okLabel, danger, withRemark });
      const answer = config.confirmAnswer === undefined ? true : config.confirmAnswer;
      return Promise.resolve(typeof answer === 'function' ? answer(records) : answer);
    },
    postJson(url, payload) {
      records.posts.push({ url, payload });
      if (config.postError) {
        return Promise.reject(config.postError);
      }
      return config.postPromise || Promise.resolve({});
    },
    refreshHomeOptions(page) {
      records.refresh.push(page);
      return Promise.resolve();
    },
    loadHomeFilterOptions() {
      records.filter.push(true);
      return Promise.resolve();
    },
    closeHomeOptionMenu() {},
    syncHomeOptionNewChatButtons() {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#home-option-dialog' });
  return {
    sandbox,
    elements,
    records,
    async settle() {
      await new Promise((resolve) => setImmediate(resolve));
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
}

function flattenFakeDom(node) {
  const nodes = [];
  const visit = (current) => {
    nodes.push(current);
    (current.children || []).forEach(visit);
  };
  visit(node);
  return nodes;
}

function deferredPromise() {
  let resolve;
  let reject;
  const promise = new Promise((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function makeRemoteQrHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function remoteTabActive(seq) {'),
    extractEmbeddedFunction(indexSource, 'function showRemoteError(message) {'),
    extractEmbeddedFunction(indexSource, 'function resetRemoteQr() {'),
    extractEmbeddedFunction(indexSource, 'function renderRemoteQr() {'),
    extractEmbeddedFunction(indexSource, 'function resetRemoteTabState() {'),
    extractEmbeddedFunction(indexSource, 'function renderRemoteLink() {'),
    extractEmbeddedFunction(indexSource, 'function renderRemoteTabVisibility(status) {'),
    extractEmbeddedFunction(indexSource, 'function renderRemoteAddressOptions(view) {'),
    extractEmbeddedFunction(indexSource, 'function renderRemoteTab(view) {'),
    extractEmbeddedFunction(indexSource, 'function applyRemoteStatus(status) {'),
    extractEmbeddedFunction(indexSource, 'async function issueRemoteLink(seq) {'),
    extractEmbeddedFunction(indexSource, 'function toggleRemoteQr() {'),
    extractEmbeddedFunction(indexSource, 'async function fetchRemoteQr(seq) {')
  ].join('\n\n');
  const elements = {};
  const element = (id, tagName) => {
    if (!elements[id]) {
      elements[id] = fakeDomElement(tagName || 'div');
    }
    return elements[id];
  };
  const toggle = element('remote-qr-toggle', 'button');
  toggle.textContent = 'Show QR Code';
  toggle.setAttribute('aria-expanded', 'false');
  const qr = element('remote-qr', 'div');
  qr.hidden = true;
  const fetchCalls = [];
  const linkRequests = [];
  const errors = [];
  const retryCalls = [];
  const warnings = [];
  const qrResponse = (svg) => ({
    ok: true,
    headers: { get: () => 'image/svg+xml' },
    text: () => Promise.resolve(svg)
  });
  const sandbox = {
    TicketboxTicketLogic: logic,
    AbortController,
    console: {
      warn() {
        warnings.push(Array.prototype.slice.call(arguments));
      }
    },
    document: {
      createElement(tagName) {
        return fakeDomElement(tagName);
      }
    },
    byId(id) {
      return element(id);
    },
    showError(id, message) {
      const node = element(id);
      node.textContent = message;
      node.hidden = !message;
      errors.push({ id, message });
    },
    clearRemoteTimers() {},
    renderRemoteSessions() {},
    updateRemoteCountdown() {},
    scheduleRemoteRefresh() {},
    scheduleRemoteRetry(seq) {
      retryCalls.push(seq);
    },
    window: {
      clearTimeout() {},
      setTimeout() { return 0; },
      clearInterval() {},
      setInterval() { return 0; }
    },
    requestData(url, requestOptions) {
      linkRequests.push({ url, options: requestOptions });
      if (config.issueLink) {
        return config.issueLink(url, requestOptions);
      }
      return Promise.resolve({
        url: 'https://192.168.1.20:7788/remote/connect?token=t',
        expiresAt: Date.now() + 60000
      });
    },
    fetch(url, fetchOptions) {
      fetchCalls.push({ url, options: fetchOptions });
      if (config.fetch) {
        return config.fetch(url, fetchOptions, fetchCalls.length);
      }
      return Promise.resolve(qrResponse('<svg>qr</svg>'));
    },
    state: { tab: logic.TAB_REMOTE },
    remoteAuth: { signedOut: false },
    remoteState: {
      status: null,
      view: { visible: true, disabled: false, enabled: true },
      link: null,
      selectedBaseUrl: 'https://192.168.1.20:7788',
      seq: 1,
      pending: false,
      abort: null,
      refreshTimer: null,
      countdownTimer: null,
      copyTimer: null,
      sessions: [],
      sessionsAbort: null,
      mutationAbort: null,
      sessionsPending: false,
      mutationPending: false,
      signOutPending: false,
      togglePending: false,
      toggleAbort: null,
      qrVisible: false,
      qrPending: false,
      qrAbort: null,
      qrError: ''
    }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#remote-qr' });
  return {
    sandbox,
    elements,
    fetchCalls,
    linkRequests,
    errors,
    retryCalls,
    warnings,
    qrResponse
  };
}

function makeAgentChatOpenHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function currentAgentChatDraft() {'),
    extractEmbeddedFunction(indexSource, 'function openAgentChat(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function hideAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function resetAgentChatCompletions(refreshPending) {'),
    extractEmbeddedFunction(indexSource, 'function dismissAgentChatKeyboard(textarea) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatMessage() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatTitle(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatHome(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatSubagentBadge(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatContextUsage() {'),
    extractEmbeddedFunction(indexSource, 'function resetAgentChatContextUsage() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatEntryView(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'async function loadOpenedAgentChatEntry(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChats(quiet, page) {'),
    extractEmbeddedFunction(indexSource, 'function closeAgentChat() {')
  ].join('\n\n');
  const composer = { value: config.composerValue || '', disabled: false };
  const session = { textContent: '' };
  const home = { textContent: '', title: '', hidden: true };
  const badge = {
    hidden: true,
    textContent: '',
    title: '',
    className: 'agent-chat-subagent-badge',
    attributes: {},
    setAttribute(name, value) {
      this.attributes[name] = String(value);
    },
    getAttribute(name) {
      return Object.prototype.hasOwnProperty.call(this.attributes, name) ? this.attributes[name] : null;
    }
  };
  const dialog = { id: 'agent-chat-dialog' };
  const contextUsage = {
    hidden: true,
    textContent: '',
    title: '',
    className: 'agent-chat-context-usage',
    attributes: {},
    setAttribute(name, value) {
      this.attributes[name] = String(value);
    },
    getAttribute(name) {
      return Object.prototype.hasOwnProperty.call(this.attributes, name) ? this.attributes[name] : null;
    }
  };
  const elements = {
    'agent-chat-input': composer,
    'agent-chat-session': session,
    'agent-chat-home': home,
    'agent-chat-subagent-count': badge,
    'agent-chat-dialog': dialog,
    'agent-chat-context-usage': contextUsage
  };
  const renderValues = [];
  const showDialogValues = [];
  const dialogIds = [];
  const loadCalls = [];
  const readCalls = [];
  const refreshCalls = [];
  const requestUrls = [];
  const postJson = config.postJson || function () {
    return Promise.resolve({});
  };
  const requestData = function (url) {
    requestUrls.push(url);
    if (config.requestData) {
      return config.requestData(url);
    }
    return new Promise(function () {});
  };
  const agentPage = config.agentPage || {
    page: 1,
    size: logic.DEFAULT_LIST_PAGE_SIZE,
    total: 0
  };
  const sandbox = {
    TicketboxTicketLogic: logic,
    byId(id) {
      if (!elements[id]) {
        elements[id] = { textContent: '' };
      }
      return elements[id];
    },
    newAgentChatState() {
      return {
        messages: [],
        nextCursor: null,
        pendingForms: [],
        settledForms: [],
        formValues: {},
        formFieldErrors: {},
        formErrors: {},
        formPending: {},
        historyAvailable: true,
        unavailable: false,
        loadingOlder: false,
        live: logic.agentChatEmptyLive(),
        sending: false,
        sendErrorMessage: '',
        loadErrorMessage: '',
        followBottom: false,
        maxImages: 0
      };
    },
    renderAgentChatStatus() {},
    renderAgentChats() {},
    showError() {},
    renderAgentChatMessages() {
      renderValues.push(composer.value);
    },
    renderAgentChatError() {},
    renderAgentChatSendError(message) {
      sandbox.agentChatState.sendErrorMessage = message || '';
    },
    updateAgentChatControls() {},
    clearAgentChatCommands() {},
    clearAgentChatCommandMenu() {},
    agentChatImages: [],
    agentChatImageState: { generation: 0, pending: 0, queue: [], running: false },
    agentChatImageFlow: {
      reset() {
        sandbox.agentChatImages = [];
      }
    },
    renderAgentChatImages() {},
    syncAgentChatImageControls() {},
    loadAgentChatCommands() {
      return Promise.resolve();
    },
    agentChatKeepAtBottom() {},
    showDialog(target) {
      dialogIds.push(target.id);
      showDialogValues.push(composer.value);
    },
    closeDialogElement() {},
    markAgentChatRead(id) {
      readCalls.push(id);
    },
    loadAgentChat(id, reset) {
      loadCalls.push([id, reset]);
      return Promise.resolve();
    },
    refreshAgentChats(quiet) {
      refreshCalls.push(quiet);
      return Promise.resolve();
    },
    postJson,
    requestData,
    console: { warn() {} },
    agentPage,
    agentChats: config.agentChats || null,
    agentChatsSeq: 0,
    openedAgentChatSessionId: '',
    openedAgentChatEntry: null,
    openedAgentChatTitle: '',
    openedAgentChatContextUsage: null,
    agentChatEntrySeq: 0,
    agentChatSeq: 0,
    agentChatState: null
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat' });
  return {
    sandbox,
    composer,
    session,
    home,
    badge,
    contextUsage,
    renderValues,
    showDialogValues,
    dialogIds,
    loadCalls,
    readCalls,
    refreshCalls,
    requestUrls
  };
}

test('embedded Agent Chat open clears the shared composer before showing the dialog or rendering state', () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const harness = makeAgentChatOpenHarness(indexSource, { composerValue: 'draft for ses_a' });
  harness.sandbox.openAgentChat(' ses_a ');
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_a');
  assert.equal(harness.session.textContent, 'ses_a');
  assert.equal(harness.composer.value, '');
  assert.deepEqual(harness.renderValues, ['']);
  assert.deepEqual(harness.showDialogValues, ['']);
  assert.deepEqual(harness.dialogIds, ['agent-chat-dialog']);

  harness.composer.value = 'text typed in ses_a';
  harness.sandbox.openAgentChat('ses_b');
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_b');
  assert.equal(harness.composer.value, '');
  assert.deepEqual(harness.renderValues, ['', '']);
  assert.deepEqual(harness.showDialogValues, ['', '']);

  harness.composer.value = 'text typed in ses_b';
  harness.sandbox.openAgentChat('ses_b');
  assert.equal(harness.composer.value, '');
  assert.deepEqual(harness.renderValues, ['', '', '']);
  assert.deepEqual(harness.showDialogValues, ['', '', '']);
});

test('embedded Agent Chat open shows the Agents list title in the header instead of the session id', () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: {
      page: 1,
      size: 10,
      total: 2,
      chats: [
        { sessionId: 'ses_a', sessionName: '  Fix login  ', running: true, attachedTicketIds: [] },
        { sessionId: 'ses_other', sessionName: 'Other chat', running: false, attachedTicketIds: [] }
      ]
    }
  });
  harness.sandbox.openAgentChat(' ses_a ');
  assert.equal(harness.session.textContent, 'Fix login');
  assert.equal(harness.session.title, 'Fix login');
  assert.equal(harness.session.getAttribute ? harness.session.getAttribute('aria-label') || '' : '', '');
});

test('embedded Agent Chat header updates when the opened entry loads', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const pending = deferredPromise();
  const urls = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: { page: 1, size: 10, total: 0, chats: [] },
    requestData(url) {
      urls.push(url);
      return pending.promise;
    }
  });
  harness.sandbox.openAgentChat('ses_off');
  assert.deepEqual(urls, ['/ticket/agent-chats/entry?sessionId=ses_off']);
  assert.equal(harness.session.textContent, 'ses_off');
  assert.equal(harness.session.title, 'ses_off');
  pending.resolve({
    chat: { sessionId: 'ses_off', sessionName: '  Off page chat  ', running: false, attachedTicketIds: [] }
  });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(harness.session.textContent, 'Off page chat');
  assert.equal(harness.session.title, 'Off page chat');
});

test('embedded Agent Chat header shows the session Home chip after the title, hides it without a Home and updates when the entry loads', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const dialog = indexSource.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  assert.match(
    dialog[1],
    /<h2>Agent Chat<\/h2>\s*<span id="agent-chat-home" class="narrow-home" hidden><\/span>\s*<span id="agent-chat-session">/
  );
  assert.match(indexSource, /#agent-chat-dialog \.dialog-header h2\s*\{[^}]*flex-shrink:\s*0;[^}]*\}/);
  assert.match(indexSource, /#agent-chat-status\s*\{[^}]*flex-shrink:\s*0;[^}]*\}/);
  assert.match(indexSource, /\.narrow-home\s*\{[^}]*min-width:\s*0;[^}]*font-family:\s*ui-monospace[^}]*font-size:\s*11px[^}]*text-overflow:\s*ellipsis/);

  const listed = makeAgentChatOpenHarness(indexSource, {
    agentChats: {
      page: 1,
      size: 10,
      total: 1,
      chats: [{
        sessionId: 'ses_a',
        sessionName: 'Chat A',
        running: false,
        attachedTicketIds: ['t1'],
        attachedTickets: [{ id: 't1', title: 'One', home: 'home-a' }]
      }]
    }
  });
  listed.sandbox.openAgentChat('ses_a');
  assert.equal(listed.home.hidden, false);
  assert.equal(listed.home.textContent, 'home-a');
  assert.equal(listed.home.title, 'home-a');

  const pending = deferredPromise();
  const loaded = makeAgentChatOpenHarness(indexSource, {
    agentChats: { page: 1, size: 10, total: 0, chats: [] },
    requestData() {
      return pending.promise;
    }
  });
  loaded.sandbox.openAgentChat('ses_off');
  assert.equal(loaded.home.hidden, true);
  assert.equal(loaded.home.textContent, '');
  pending.resolve({
    chat: {
      sessionId: 'ses_off',
      sessionName: 'Off page chat',
      running: false,
      attachedTicketIds: ['t1', 't2', 't3'],
      attachedTickets: [
        { id: 't1', title: 'One', home: 'home-a' },
        { id: 't2', title: 'Two', home: 'home-b' },
        { id: 't3', title: 'Three', home: 'home-a' }
      ]
    }
  });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(loaded.home.hidden, false);
  assert.equal(loaded.home.textContent, 'home-a, home-b');
  assert.equal(loaded.home.title, 'home-a, home-b');
});

test('embedded Agent Chat header updates when the Agents list refreshes', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  let listData = {
    page: 1,
    size: 10,
    total: 1,
    chats: [{ sessionId: 'ses_a', sessionName: 'Old title', running: true, attachedTicketIds: [] }]
  };
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: listData,
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve(listData);
      }
      return new Promise(() => {});
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  assert.equal(harness.session.textContent, 'Old title');
  assert.equal(harness.session.title, 'Old title');
  listData = {
    page: 1,
    size: 10,
    total: 1,
    chats: [{ sessionId: 'ses_a', sessionName: 'New title', running: true, attachedTicketIds: [] }]
  };
  await harness.sandbox.loadAgentChats(true, 1);
  assert.equal(harness.session.textContent, 'New title');
  assert.equal(harness.session.title, 'New title');
});

test('failed opened entry loads keep the last Agent Chat header title or session id fallback', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const requests = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: { page: 1, size: 10, total: 0, chats: [] },
    requestData(url) {
      const deferred = deferredPromise();
      requests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  harness.sandbox.openAgentChat('ses_off');
  requests[0].reject(new Error('offline'));
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(harness.session.textContent, 'ses_off');
  const load = harness.sandbox.loadOpenedAgentChatEntry('ses_off');
  requests[1].resolve({
    chat: { sessionId: 'ses_off', sessionName: 'Off page title', running: false, attachedTicketIds: [] }
  });
  await load;
  assert.equal(harness.session.textContent, 'Off page title');
  const failedRefresh = harness.sandbox.loadOpenedAgentChatEntry('ses_off');
  requests[2].reject(new Error('offline'));
  await failedRefresh;
  assert.equal(harness.session.textContent, 'Off page title');
});

test('failed opened entry refresh keeps the resolved Agent Chat header title across Agents list refresh', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const requests = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: { page: 1, size: 10, total: 0, chats: [] },
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve({ page: 1, size: 10, total: 0, chats: [] });
      }
      const deferred = deferredPromise();
      requests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  harness.sandbox.openAgentChat('ses_off');
  requests[0].resolve({
    chat: { sessionId: 'ses_off', sessionName: 'Off page title', running: false, attachedTicketIds: [] }
  });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(harness.session.textContent, 'Off page title');
  const failedRefresh = harness.sandbox.loadOpenedAgentChatEntry('ses_off');
  requests[1].reject(new Error('offline'));
  await failedRefresh;
  assert.equal(harness.session.textContent, 'Off page title');
  await harness.sandbox.loadAgentChats(true, 1);
  assert.equal(harness.session.textContent, 'Off page title');
});

test('resolved agentChatHeaderTitle fallback to session id clears the cached Agent Chat title', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const requests = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: { page: 1, size: 10, total: 0, chats: [] },
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve({ page: 1, size: 10, total: 0, chats: [] });
      }
      const deferred = deferredPromise();
      requests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  harness.sandbox.openAgentChat('ses_off');
  requests[0].resolve({
    chat: { sessionId: 'ses_off', sessionName: 'Off page title', running: false, attachedTicketIds: [] }
  });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(harness.session.textContent, 'Off page title');
  assert.equal(harness.session.title, 'Off page title');
  const idRefresh = harness.sandbox.loadOpenedAgentChatEntry('ses_off');
  requests[1].resolve({
    chat: { sessionId: 'ses_off', sessionName: '   ', running: false, attachedTicketIds: [] }
  });
  await idRefresh;
  assert.equal(harness.session.textContent, 'ses_off');
  assert.equal(harness.session.title, 'ses_off');
  const failedRefresh = harness.sandbox.loadOpenedAgentChatEntry('ses_off');
  requests[2].reject(new Error('offline'));
  await failedRefresh;
  assert.equal(harness.session.textContent, 'ses_off');
  await harness.sandbox.loadAgentChats(true, 1);
  assert.equal(harness.session.textContent, 'ses_off');
  assert.equal(harness.session.title, 'ses_off');
});

test('stale opened entry loads do not overwrite the current Agent Chat header', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const requests = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: { page: 1, size: 10, total: 0, chats: [] },
    requestData(url) {
      const deferred = deferredPromise();
      requests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  harness.sandbox.openAgentChat('ses_b');
  requests[0].resolve({
    chat: { sessionId: 'ses_a', sessionName: 'Title A', running: false, attachedTicketIds: [] }
  });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_b');
  assert.equal(harness.session.textContent, 'ses_b');
  requests[1].resolve({
    chat: { sessionId: 'ses_b', sessionName: 'Title B', running: false, attachedTicketIds: [] }
  });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(harness.session.textContent, 'Title B');
});

test('embedded Agent Chat open ignores blank and whitespace session ids without changing composer or dialog', () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const harness = makeAgentChatOpenHarness(indexSource);
  harness.sandbox.openAgentChat('ses_a');
  harness.composer.value = 'keep this draft';
  const state = harness.sandbox.agentChatState;
  const before = {
    session: harness.sandbox.openedAgentChatSessionId,
    seq: harness.sandbox.agentChatSeq,
    entrySeq: harness.sandbox.agentChatEntrySeq,
    renders: harness.renderValues.length,
    dialogs: harness.showDialogValues.length,
    loads: harness.loadCalls.length,
    reads: harness.readCalls.length,
    refreshes: harness.refreshCalls.length
  };
  ['', '   ', '\t\n \n'].forEach((id) => harness.sandbox.openAgentChat(id));
  assert.equal(harness.composer.value, 'keep this draft');
  assert.equal(harness.sandbox.openedAgentChatSessionId, before.session);
  assert.equal(harness.sandbox.agentChatState, state);
  assert.equal(harness.sandbox.agentChatSeq, before.seq);
  assert.equal(harness.sandbox.agentChatEntrySeq, before.entrySeq);
  assert.equal(harness.renderValues.length, before.renders);
  assert.equal(harness.showDialogValues.length, before.dialogs);
  assert.equal(harness.loadCalls.length, before.loads);
  assert.equal(harness.readCalls.length, before.reads);
  assert.equal(harness.refreshCalls.length, before.refreshes);
});

test('stale Agent Chat send outcomes after switching sessions do not restore or clear the new composer', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const pending = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    postJson(url, body) {
      const deferred = deferredPromise();
      pending.push({ url, body, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  harness.composer.value = 'sent text from ses_a';
  const failedSend = harness.sandbox.sendAgentChatMessage();
  assert.equal(pending.length, 1);
  assert.equal(pending[0].url, '/ticket/agent-chats/messages');
  assert.equal(pending[0].body.sessionId, 'ses_a');
  assert.equal(pending[0].body.text, 'sent text from ses_a');

  harness.sandbox.openAgentChat('ses_b');
  harness.composer.value = 'unsent text in ses_b';
  const stateB = harness.sandbox.agentChatState;
  pending[0].reject(new Error('OpenCode service is offline'));
  await failedSend;
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_b');
  assert.equal(harness.sandbox.agentChatState, stateB);
  assert.equal(harness.composer.value, 'unsent text in ses_b');
  assert.equal(stateB.sendErrorMessage, '');
  assert.equal(stateB.sending, false);

  const succeededSend = harness.sandbox.sendAgentChatMessage();
  assert.equal(pending.length, 2);
  assert.equal(pending[1].body.sessionId, 'ses_b');
  assert.equal(pending[1].body.text, 'unsent text in ses_b');
  harness.sandbox.openAgentChat('ses_c');
  harness.composer.value = 'unsent text in ses_c';
  const stateC = harness.sandbox.agentChatState;
  pending[1].resolve({});
  await succeededSend;
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_c');
  assert.equal(harness.sandbox.agentChatState, stateC);
  assert.equal(harness.composer.value, 'unsent text in ses_c');
  assert.equal(stateC.sendErrorMessage, '');
  assert.equal(stateC.sending, false);
  assert.equal(harness.loadCalls.filter((call) => call[0] === 'ses_b' && call[1] === false).length, 0);
});

test('failed Agent Chat send keeps the text and send error for the same open session', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  const pending = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    postJson(url, body) {
      const deferred = deferredPromise();
      pending.push({ url, body, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  harness.composer.value = '  retry me  ';
  const send = harness.sandbox.sendAgentChatMessage();
  assert.equal(pending.length, 1);
  assert.equal(pending[0].url, '/ticket/agent-chats/messages');
  assert.equal(pending[0].body.sessionId, 'ses_a');
  assert.equal(pending[0].body.text, 'retry me');
  const state = harness.sandbox.agentChatState;
  pending[0].reject(new Error('OpenCode service is offline'));
  await send;
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_a');
  assert.equal(harness.sandbox.agentChatState, state);
  assert.equal(harness.composer.value, '  retry me  ');
  assert.equal(state.sendErrorMessage, 'OpenCode service is offline');
  assert.equal(state.sending, false);
});

test('agentChatEventPayload parses delta and refresh events and matches only the active session', () => {
  assert.deepEqual(
    logic.agentChatEventPayload('{"sessionId":"ses_a","type":"delta","assistantMessageId":"msg_1","ordinal":0,"delta":"Hel"}'),
    { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'msg_1', ordinal: 0, delta: 'Hel' }
  );
  assert.deepEqual(
    logic.agentChatEventPayload({ sessionId: ' ses_a ', type: 'refresh', extra: true }),
    { sessionId: 'ses_a', type: 'refresh' }
  );
  for (const invalid of [
    null,
    '',
    '{"sessionId":"ses_a","type":"unknown"}',
    '{"sessionId":"","type":"refresh"}',
    '{"sessionId":"ses_a","type":"delta","ordinal":0,"delta":"x"}',
    '{"sessionId":"ses_a","type":"delta","assistantMessageId":"msg_1","ordinal":-1,"delta":"x"}',
    '{"sessionId":"ses_a","type":"delta","assistantMessageId":"msg_1","ordinal":1.5,"delta":"x"}',
    '{"sessionId":"ses_a","type":"delta","assistantMessageId":"msg_1","ordinal":"0","delta":"x"}',
    '{"sessionId":"ses_a","type":"delta","assistantMessageId":"msg_1","ordinal":0,"delta":4}',
    '{"sessionId":"ses_a","type":"refresh","delta":"unexpected"}'
  ]) {
    assert.equal(logic.agentChatEventPayload(invalid), null, String(invalid));
  }
  const delta = logic.agentChatEventPayload({ sessionId: 'ses_a', type: 'delta', assistantMessageId: 'msg_1', ordinal: 2, delta: 'x' });
  assert.equal(logic.agentChatEventMatches(delta, 'ses_a'), true);
  assert.equal(logic.agentChatEventMatches(delta, 'ses_b'), false);
  assert.equal(logic.agentChatEventMatches(delta, ''), false);
  assert.equal(logic.agentChatEventMatches(null, 'ses_a'), false);
});

test('Agent Chat event type constants keep the SSE wire values and the embedded page uses them', () => {
  assert.equal(logic.AGENT_CHAT_EVENT_DELTA, 'delta');
  assert.equal(logic.AGENT_CHAT_EVENT_REFRESH, 'refresh');
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /payload\.type === TicketboxTicketLogic\.AGENT_CHAT_EVENT_DELTA/);
  assert.match(index, /payload\.type === TicketboxTicketLogic\.AGENT_CHAT_EVENT_REFRESH/);
});

test('agentChatEventPayload warns on malformed JSON and still returns null', () => {
  const original = console.warn;
  const calls = [];
  console.warn = (...args) => calls.push(args);
  try {
    assert.equal(logic.agentChatEventPayload('{bad json'), null);
    assert.equal(calls.length, 1);
    assert.match(String(calls[0][0]), /Failed to parse agent-chat event data/);
    assert.equal(logic.agentChatEventPayload(null), null);
    assert.equal(calls.length, 1);
  } finally {
    console.warn = original;
  }
});

test('agentChatApplyDelta accumulates assistant text parts by ordinal and ignores refresh events', () => {
  let live = logic.agentChatEmptyLive();
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'msg_1', ordinal: 1, delta: 'second' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'msg_1', ordinal: 0, delta: 'first' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'msg_1', ordinal: 1, delta: ' more' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'refresh' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'msg_empty', ordinal: 0, delta: '' });
  assert.deepEqual(logic.agentChatLiveMessages(live), [
    { id: 'msg_1', role: 'assistant', text: 'first\n\nsecond more', createdAt: 0 }
  ]);
});

test('agentChatMergeLiveMessages merges streamed text with snapshots without duplicates or loss', () => {
  let live = logic.agentChatEmptyLive();
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm2', ordinal: 0, delta: 'Hello streamed' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm3', ordinal: 0, delta: 'Final' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm4', ordinal: 0, delta: 'New live' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm5', ordinal: 1, delta: 'part1' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm6', ordinal: 0, delta: '!' });
  const snapshot = [
    { id: 'm1', role: 'user', text: 'question', createdAt: 1 },
    { id: 'm2', role: 'assistant', text: 'Hello', createdAt: 2 },
    { id: 'm3', role: 'assistant', text: 'Final answer', createdAt: 3 },
    { id: 'm5', role: 'assistant', text: 'part0', createdAt: 5 },
    { id: 'm6', role: 'assistant', text: 'Hello world', createdAt: 6 }
  ];
  assert.deepEqual(logic.agentChatMergeLiveMessages(snapshot, live), [
    { id: 'm1', role: 'user', text: 'question', createdAt: 1 },
    { id: 'm2', role: 'assistant', text: 'Hello streamed', createdAt: 2 },
    { id: 'm3', role: 'assistant', text: 'Final answer', createdAt: 3 },
    { id: 'm5', role: 'assistant', text: 'part0\n\npart1', createdAt: 5 },
    { id: 'm6', role: 'assistant', text: 'Hello world!', createdAt: 6 },
    { id: 'm4', role: 'assistant', text: 'New live', createdAt: 0 }
  ]);
  assert.deepEqual(logic.agentChatMergeLiveMessages(null, logic.agentChatEmptyLive()), []);
});

test('agentChatPruneLive drops live parts already contained in the snapshot and keeps unsynced ones', () => {
  let live = logic.agentChatEmptyLive();
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm1', ordinal: 0, delta: 'Hello' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm2', ordinal: 0, delta: 'still streaming' });
  live = logic.agentChatApplyDelta(live, { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm3', ordinal: 0, delta: 'Hello streamed' });
  const pruned = logic.agentChatPruneLive(live, [
    { id: 'm1', role: 'assistant', text: 'Hello world' },
    { id: 'm3', role: 'assistant', text: 'Hello' }
  ]);
  assert.deepEqual(logic.agentChatLiveMessages(pruned), [
    { id: 'm2', role: 'assistant', text: 'still streaming', createdAt: 0 },
    { id: 'm3', role: 'assistant', text: 'Hello streamed', createdAt: 0 }
  ]);
});

test('embedded Agent Chat streams live deltas, finalizes on refresh and refreshes snapshot on reconnect', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /ticketEvents\.addEventListener\('agent-chat', onAgentChatEvent\)/);
  assert.match(index, /function onAgentChatEvent\(event\)/);
  assert.match(index, /TicketboxTicketLogic\.agentChatEventPayload\(event\.data\)/);
  assert.match(index, /TicketboxTicketLogic\.agentChatEventMatches\(payload, openedAgentChatSessionId\)/);
  assert.match(index, /agentChatState\.live = TicketboxTicketLogic\.agentChatApplyDelta\(agentChatState\.live, payload\)/);
  assert.match(index, /loadAgentChat\(payload\.sessionId, false\)/);
  assert.match(index, /var messages = TicketboxTicketLogic\.agentChatMergeLiveMessages\(agentChatState\.messages, agentChatState\.live\)/);
  assert.match(index, /agentChatState\.live = TicketboxTicketLogic\.agentChatPruneLive\(agentChatState\.live, page\.messages\)/);
  assert.match(index, /agentChatState\.live = TicketboxTicketLogic\.agentChatEmptyLive\(\)/);
  assert.match(index, /quiet && openedAgentChatSessionId !== ''[\s\S]*?loadAgentChat\(openedAgentChatSessionId, false\)/);
});

test('embedded Agent Chat follows the bottom on open and tracks user scroll position', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function scrollAgentChatToBottom\(\)[\s\S]*?container\.scrollTop = container\.scrollHeight/);
  assert.match(index, /function syncAgentChatScroll\(container, anchor\) \{[\s\S]*?if \(agentChatKeepAtBottom\(\)\) \{\s*return;\s*\}\s*restoreAgentChatScrollAnchor\(container, anchor\);/);
  assert.match(index, /function agentChatKeepAtBottom\(\) \{[\s\S]*?agentChatState\.followBottom === true[\s\S]*?scrollAgentChatToBottom\(\);/);
  assert.match(index, /function syncAgentChatFollowBottom\(\) \{[\s\S]*?TicketboxTicketLogic\.agentChatAtBottom\(/);
  assert.match(index, /function openAgentChat\(sessionId\) \{[\s\S]*?agentChatState\.followBottom = true;/);
  assert.match(index, /byId\('agent-chat-messages'\)\.addEventListener\('scroll', syncAgentChatFollowBottom\);/);
  assert.match(index, /new ResizeObserver\(agentChatKeepAtBottom\)\.observe\(byId\('agent-chat-messages'\)\)/);
  assert.match(index, /function updateAgentChatControls\(\) \{[\s\S]*?agentChatKeepAtBottom\(\);/);
  assert.match(index, /function renderAgentChatTitle\(sessionId\) \{[\s\S]*?agentChatKeepAtBottom\(\);/);
  assert.match(index, /function renderAgentChatStatus\(sessionId\) \{[\s\S]*?if \(host\.getAttribute\('data-render-key'\) !== key\) \{[\s\S]*?agentChatKeepAtBottom\(\);/);
});

test('embedded Agent Chat scrolls to the bottom after sending and during live activity while following', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /renderAgentChatSendError\(outcome\.error\);[\s\S]*?agentChatState\.followBottom = true;\s*loadAgentChat\(id, false\);/);
  assert.match(index, /agentChatApplyDelta\(agentChatState\.live, payload\);\s*renderAgentChatDeltaMessage\(payload\.assistantMessageId\);\s*agentChatKeepAtBottom\(\);/);
  assert.match(index, /AGENT_CHAT_EVENT_REFRESH\)[\s\S]*?loadAgentChat\(payload\.sessionId, false\);/);
  assert.equal(/agentChatState\.scrollToBottom/.test(index), false);
});

test('embedded Agent Chat load older anchors the visible message and preserves at-bottom scroll', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /wrap\.setAttribute\('data-message-id', message\.id\);/);
  assert.match(
    index,
    /function captureAgentChatScrollAnchor\(container\) \{[\s\S]*?querySelectorAll\('\.agent-chat-message'\)[\s\S]*?getAttribute\('data-message-id'\)[\s\S]*?TicketboxTicketLogic\.agentChatScrollAnchor\(/
  );
  assert.match(
    index,
    /function restoreAgentChatScrollAnchor\(container, anchor\) \{[\s\S]*?anchor\.atBottom[\s\S]*?findAgentChatMessageNode\(container, anchor\.messageId\)[\s\S]*?TicketboxTicketLogic\.agentChatRestoredScrollTop\(/
  );
  assert.match(
    index,
    /function findAgentChatMessageNode\(container, messageId\) \{[\s\S]*?getAttribute\('data-message-id'\) === messageId/
  );
  const start = index.indexOf('async function loadOlderAgentChat()');
  assert.ok(start !== -1, 'missing loadOlderAgentChat');
  const end = index.indexOf('function closeAgentChat()', start);
  assert.ok(end !== -1, 'missing closeAgentChat after loadOlderAgentChat');
  const olderLoad = index.slice(start, end);
  assert.match(
    olderLoad,
    /var container = byId\('agent-chat-messages'\);[\s\S]*?var anchor = captureAgentChatScrollAnchor\(container\);[\s\S]*?agentChatState\.pendingForms = page\.pendingForms;[\s\S]*?renderAgentChatMessages\(\);[\s\S]*?syncAgentChatScroll\(container, anchor\);/
  );
});

function sampleQuestionForm() {
  return {
    id: 'frm_1',
    sessionId: 'ses_child',
    title: 'Deploy plan',
    fields: [
      { key: 'env', type: 'string', title: 'Environment', description: 'Target', required: true, options: [{ value: 'dev', label: 'Dev', description: 'Local server' }, { value: 'prod', label: 'Prod' }], custom: true, default: 'dev' },
      { key: 'count', type: 'integer', title: 'Count', minimum: 1, maximum: 5, default: 2 },
      { key: 'ratio', type: 'number', title: 'Ratio', minimum: 0.5, maximum: 2.5 },
      { key: 'confirm', type: 'boolean', title: 'Confirm', default: true },
      { key: 'features', type: 'multiselect', title: 'Features', options: [{ value: 'api', label: 'API' }, { value: 'ui', label: 'UI' }], minItems: 1, maxItems: 2, default: ['api'] },
      { key: 'note', type: 'string', title: 'Note', when: [{ key: 'env', op: 'eq', value: 'dev' }], maxLength: 8 },
      { key: 'docs', type: 'external', url: 'https://example.test/docs', title: 'Docs', description: 'Read first' },
      { key: 'secret', type: 'string', title: 'Secret', hidden: true, required: true, default: 'hidden-value' }
    ]
  };
}

test('agentChatFormView normalizes fields, options and when conditions', () => {
  const view = logic.agentChatFormView(sampleQuestionForm());
  assert.equal(view.id, 'frm_1');
  assert.equal(view.sessionId, 'ses_child');
  assert.equal(view.title, 'Deploy plan');
  const env = view.fields.find((field) => field.key === 'env');
  assert.equal(env.required, true);
  assert.equal(env.custom, true);
  assert.equal(env.default, 'dev');
  assert.deepEqual(env.options, [
    { value: 'dev', label: 'Dev', description: 'Local server' },
    { value: 'prod', label: 'Prod', description: '' }
  ]);
  const note = view.fields.find((field) => field.key === 'note');
  assert.deepEqual(note.when, [{ key: 'env', op: 'eq', value: 'dev' }]);
  assert.equal(note.maxLength, 8);
  assert.equal(logic.agentChatFormView(null), null);
  assert.equal(logic.agentChatFormView({ id: '', sessionId: 'ses', fields: [] }), null);
});

test('agentChatFormDefaultValues seeds defaults and empty values for visible fields', () => {
  const values = logic.agentChatFormDefaultValues(sampleQuestionForm());
  assert.deepEqual(values, {
    env: 'dev',
    count: 2,
    ratio: '',
    confirm: true,
    features: ['api'],
    note: ''
  });
  assert.deepEqual(logic.agentChatFormDefaultValues(null), {});
});

test('agentChatFormFieldActive applies AND when rules, unanswered false and multiselect eq/neq', () => {
  const form = {
    id: 'frm_when',
    sessionId: 'ses_root',
    title: 'When',
    fields: [
      { key: 'env', type: 'string', title: 'Env' },
      { key: 'features', type: 'multiselect', title: 'Features', options: [{ value: 'api', label: 'API' }, { value: 'ui', label: 'UI' }] },
      { key: 'note', type: 'string', title: 'Note', when: [{ key: 'env', op: 'eq', value: 'dev' }] },
      { key: 'prodNote', type: 'string', title: 'Prod note', when: [{ key: 'env', op: 'neq', value: 'dev' }] },
      { key: 'both', type: 'string', title: 'Both', when: [{ key: 'env', op: 'eq', value: 'dev' }, { key: 'features', op: 'eq', value: 'api' }] },
      { key: 'noUi', type: 'string', title: 'No UI', when: [{ key: 'features', op: 'neq', value: 'ui' }] },
      { key: 'dependent', type: 'string', title: 'Dependent', when: [{ key: 'note', op: 'eq', value: 'yes' }] }
    ]
  };
  assert.equal(logic.agentChatFormFieldActive(form, 'note', {}), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'note', { env: 'dev' }), true);
  assert.equal(logic.agentChatFormFieldActive(form, 'note', { env: 'prod' }), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'prodNote', {}), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'prodNote', { env: 'prod' }), true);
  assert.equal(logic.agentChatFormFieldActive(form, 'both', { env: 'dev', features: ['ui', 'api'] }), true);
  assert.equal(logic.agentChatFormFieldActive(form, 'both', { env: 'dev', features: ['ui'] }), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'noUi', { features: ['api'] }), true);
  assert.equal(logic.agentChatFormFieldActive(form, 'noUi', { features: ['ui'] }), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'noUi', { features: [] }), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'dependent', { env: 'dev', note: '' }), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'dependent', { env: 'dev', note: 'yes' }), true);
  assert.equal(logic.agentChatFormFieldActive(form, 'dependent', { env: 'prod', note: 'yes' }), false);
  assert.equal(logic.agentChatFormFieldActive(form, 'env', { env: 'dev' }), true);
});

test('agentChatFormActiveFields keeps visible active fields in field order including external nodes', () => {
  const form = {
    id: 'frm_active',
    sessionId: 'ses_root',
    title: 'Active',
    fields: [
      { key: 'env', type: 'string', title: 'Env', default: 'dev' },
      { key: 'note', type: 'string', title: 'Note', when: [{ key: 'env', op: 'eq', value: 'dev' }] },
      { key: 'hidden', type: 'string', title: 'Hidden', hidden: true },
      { key: 'docs', type: 'external', title: 'Docs', url: 'https://example.test/docs', when: [{ key: 'env', op: 'eq', value: 'dev' }] },
      { key: 'prodNote', type: 'string', title: 'Prod note', when: [{ key: 'env', op: 'eq', value: 'prod' }] }
    ]
  };
  assert.deepEqual(
    logic.agentChatFormActiveFields(form, { env: 'dev' }).map((field) => field.key),
    ['env', 'note', 'docs']
  );
  assert.deepEqual(
    logic.agentChatFormActiveFields(form, { env: 'prod' }).map((field) => field.key),
    ['env', 'prodNote']
  );
  assert.deepEqual(logic.agentChatFormActiveFields(null, {}), []);
});

test('agentChatFormPager clamps the index and reports counter and arrow bounds', () => {
  const form = {
    id: 'frm_pager',
    sessionId: 'ses_root',
    title: 'Pager',
    fields: [
      { key: 'a', type: 'string', title: 'A' },
      { key: 'b', type: 'string', title: 'B' },
      { key: 'c', type: 'string', title: 'C', when: [{ key: 'a', op: 'eq', value: 'show' }] }
    ]
  };
  let pager = logic.agentChatFormPager(form, { a: '' }, 0);
  assert.deepEqual(pager.fields.map((field) => field.key), ['a', 'b']);
  assert.equal(pager.index, 0);
  assert.equal(pager.current, 1);
  assert.equal(pager.total, 2);
  assert.equal(pager.prevEnabled, false);
  assert.equal(pager.nextEnabled, true);

  pager = logic.agentChatFormPager(form, { a: 'show' }, 2);
  assert.deepEqual(pager.fields.map((field) => field.key), ['a', 'b', 'c']);
  assert.equal(pager.index, 2);
  assert.equal(pager.current, 3);
  assert.equal(pager.total, 3);
  assert.equal(pager.prevEnabled, true);
  assert.equal(pager.nextEnabled, false);

  pager = logic.agentChatFormPager(form, { a: '' }, 2);
  assert.equal(pager.index, 1, 'index beyond the end clamps to the last active question');
  assert.equal(pager.current, 2);
  assert.equal(pager.prevEnabled, true);
  assert.equal(pager.nextEnabled, false);

  pager = logic.agentChatFormPager(form, { a: '' }, -3);
  assert.equal(pager.index, 0, 'index below the start clamps to the first active question');
  assert.equal(pager.current, 1);
  assert.equal(pager.prevEnabled, false);
  assert.equal(pager.nextEnabled, true);

  pager = logic.agentChatFormPager(form, { a: '' }, 'bad');
  assert.equal(pager.index, 0);
  pager = logic.agentChatFormPager(form, { a: '' }, 1.7);
  assert.equal(pager.index, 1);

  pager = logic.agentChatFormPager({ id: 'frm_empty', sessionId: 'ses_root', fields: [] }, {}, 1);
  assert.equal(pager.index, 0);
  assert.equal(pager.current, 0);
  assert.equal(pager.total, 0);
  assert.equal(pager.prevEnabled, false);
  assert.equal(pager.nextEnabled, false);
  assert.equal(logic.agentChatFormPager(null, {}, 0).total, 0);
});

test('agentChatFormPager reports footer actions visible only on the last active question or when no questions are active', () => {
  const form = {
    id: 'frm_submit_gate',
    sessionId: 'ses_root',
    title: 'Submit gate',
    fields: [
      { key: 'a', type: 'string', title: 'A' },
      { key: 'b', type: 'string', title: 'B' },
      { key: 'c', type: 'string', title: 'C', when: [{ key: 'a', op: 'eq', value: 'show' }] }
    ]
  };
  assert.equal(
    logic.agentChatFormPager(form, { a: '' }, 0).actionsVisible,
    false,
    'first of two active questions hides footer actions'
  );
  assert.equal(
    logic.agentChatFormPager(form, { a: '' }, 1).actionsVisible,
    true,
    'last active question shows footer actions'
  );
  assert.equal(
    logic.agentChatFormPager(form, { a: 'show' }, 1).actionsVisible,
    false,
    'adding a conditional question after the current question hides footer actions'
  );
  assert.equal(
    logic.agentChatFormPager(form, { a: 'show' }, 2).actionsVisible,
    true,
    'new last active question shows footer actions'
  );
  assert.equal(
    logic.agentChatFormPager(form, { a: '' }, 5).actionsVisible,
    true,
    'index clamped to the last active question shows footer actions'
  );
  assert.equal(
    logic.agentChatFormPager(
      { id: 'frm_one', sessionId: 'ses_root', fields: [{ key: 'only', type: 'string', title: 'Only' }] },
      {},
      0
    ).actionsVisible,
    true,
    'single-question form shows footer actions'
  );
  assert.equal(
    logic.agentChatFormPager(
      { id: 'frm_zero', sessionId: 'ses_root', fields: [{ key: 'hidden', type: 'string', title: 'Hidden', hidden: true }] },
      {},
      0
    ).actionsVisible,
    true,
    'form with no active questions shows footer actions'
  );
});

test('agentChatFormAdvanceIndex advances one active question, stays on the last and clamps after active-list changes', () => {
  const form = {
    id: 'frm_advance',
    sessionId: 'ses_root',
    title: 'Advance',
    fields: [
      { key: 'a', type: 'string', title: 'A' },
      { key: 'b', type: 'string', title: 'B', when: [{ key: 'a', op: 'eq', value: 'show' }] },
      { key: 'c', type: 'string', title: 'C' }
    ]
  };
  assert.equal(logic.agentChatFormAdvanceIndex(form, { a: 'show' }, 0), 1, 'next active index when one exists');
  assert.equal(logic.agentChatFormAdvanceIndex(form, { a: 'show' }, 1), 2, 'moves by exactly one active question');
  assert.equal(logic.agentChatFormAdvanceIndex(form, { a: 'show' }, 2), 2, 'last active question stays');
  assert.equal(logic.agentChatFormAdvanceIndex(form, { a: '' }, 0), 1, 'next active question skips inactive conditional fields');
  assert.equal(logic.agentChatFormAdvanceIndex(form, { a: 'show' }, 5), 2, 'index beyond the end clamps to the last active question and stays');
  assert.equal(
    logic.agentChatFormAdvanceIndex(form, { a: '' }, 5),
    1,
    'index beyond a shortened active list clamps to its last question and stays'
  );
  const single = { id: 'frm_one', sessionId: 'ses_root', fields: [{ key: 'only', type: 'string', title: 'Only' }] };
  assert.equal(logic.agentChatFormAdvanceIndex(single, {}, 0), 0, 'single-question form stays');
  assert.equal(logic.agentChatFormAdvanceIndex({ id: 'frm_zero', sessionId: 'ses_root', fields: [] }, {}, 0), 0, 'empty form stays');
  assert.equal(logic.agentChatFormAdvanceIndex(null, {}, 1), 0, 'missing form stays');
});

test('agentChatFormErrorTargetIndex jumps to the first invalid active question and keeps the index when none', () => {
  const form = {
    id: 'frm_errors',
    sessionId: 'ses_root',
    title: 'Errors',
    fields: [
      { key: 'a', type: 'string', title: 'A' },
      { key: 'hidden', type: 'string', title: 'Hidden', hidden: true },
      { key: 'b', type: 'string', title: 'B', when: [{ key: 'a', op: 'eq', value: 'show' }] },
      { key: 'docs', type: 'external', title: 'Docs', url: 'https://example.test/docs' },
      { key: 'c', type: 'string', title: 'C' },
      { key: 'inactive', type: 'string', title: 'Inactive', when: [{ key: 'a', op: 'eq', value: 'never' }] }
    ]
  };
  assert.equal(
    logic.agentChatFormErrorTargetIndex(
      form,
      { a: 'show' },
      [{ key: 'c', message: 'Required' }, { key: 'b', message: 'Required' }],
      3
    ),
    1,
    'first invalid question follows active field order, not error order'
  );
  assert.equal(
    logic.agentChatFormErrorTargetIndex(
      form,
      { a: 'show' },
      [{ key: 'c', message: 'Required' }, { key: 'a', message: 'Required' }],
      3
    ),
    0
  );
  assert.equal(
    logic.agentChatFormErrorTargetIndex(
      form,
      { a: '' },
      [
        { key: 'hidden', message: 'Required' },
        { key: 'b', message: 'Required' },
        { key: 'docs', message: 'Invalid' },
        { key: 'inactive', message: 'Required' }
      ],
      2
    ),
    2,
    'hidden, inactive and external errors leave the index unchanged'
  );
  assert.equal(logic.agentChatFormErrorTargetIndex(form, { a: '' }, [{ key: 'b', message: 'Required' }], 1), 1);
  assert.equal(logic.agentChatFormErrorTargetIndex(form, { a: '' }, null, 2), 2);
  assert.equal(logic.agentChatFormErrorTargetIndex(form, { a: '' }, [], 0), 0);
});

test('agentChatFormBuildAnswer includes active typed values and excludes hidden, inactive and external fields', () => {
  const form = sampleQuestionForm();
  const values = {
    env: 'dev',
    count: '3',
    ratio: '1.25',
    confirm: false,
    features: ['api', 'ui'],
    note: 'ok',
    secret: 'changed'
  };
  assert.deepEqual(logic.agentChatFormBuildAnswer(form, values), {
    ok: true,
    answer: {
      env: 'dev',
      count: 3,
      ratio: 1.25,
      confirm: false,
      features: ['api', 'ui'],
      note: 'ok'
    },
    errors: []
  });

  const prod = logic.agentChatFormBuildAnswer(form, {
    env: 'prod',
    count: 2,
    ratio: '',
    confirm: true,
    features: ['api'],
    note: 'ignored because inactive'
  });
  assert.equal(prod.ok, true);
  assert.equal(Object.prototype.hasOwnProperty.call(prod.answer, 'note'), false);
  assert.equal(Object.prototype.hasOwnProperty.call(prod.answer, 'secret'), false);
  assert.equal(Object.prototype.hasOwnProperty.call(prod.answer, 'docs'), false);
});

test('agentChatFormBuildAnswer skips optional empty fields and applies defaults', () => {
  const form = {
    id: 'frm_defaults',
    sessionId: 'ses_root',
    title: 'Defaults',
    fields: [
      { key: 'name', type: 'string', title: 'Name' },
      { key: 'count', type: 'integer', title: 'Count', default: 4 },
      { key: 'flag', type: 'boolean', title: 'Flag' },
      { key: 'tags', type: 'multiselect', title: 'Tags', options: [{ value: 'a', label: 'A' }] }
    ]
  };
  assert.deepEqual(logic.agentChatFormBuildAnswer(form, {}), {
    ok: true,
    answer: { count: 4, flag: false },
    errors: []
  });
});

test('agentChatFormBuildAnswer validates required, options, bounds, patterns, formats and multiselect', () => {
  const form = {
    id: 'frm_validate',
    sessionId: 'ses_root',
    title: 'Validate',
    fields: [
      { key: 'name', type: 'string', title: 'Name', required: true, minLength: 2, maxLength: 5, pattern: '^[a-z]+$' },
      { key: 'email', type: 'string', title: 'Email', format: 'email' },
      { key: 'site', type: 'string', title: 'Site', format: 'uri' },
      { key: 'day', type: 'string', title: 'Day', format: 'date' },
      { key: 'when', type: 'string', title: 'When', format: 'date-time' },
      { key: 'choice', type: 'string', title: 'Choice', options: [{ value: 'a', label: 'A' }] },
      { key: 'count', type: 'integer', title: 'Count', minimum: 1, maximum: 3 },
      { key: 'ratio', type: 'number', title: 'Ratio', minimum: 0.5, maximum: 2.5 },
      { key: 'features', type: 'multiselect', title: 'Features', required: true, options: [{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }], minItems: 2, maxItems: 2 },
      { key: 'conditional', type: 'string', title: 'Conditional', required: true, when: [{ key: 'name', op: 'eq', value: 'off' }] },
      { key: 'hiddenRequired', type: 'string', title: 'Hidden', required: true, hidden: true }
    ]
  };
  const errorsFor = (values) => logic.agentChatFormBuildAnswer(form, values);
  const keys = (result) => result.errors.map((error) => error.key);

  let result = errorsFor({});
  assert.equal(result.ok, false);
  assert.ok(keys(result).includes('name'));
  assert.equal(keys(result).includes('hiddenRequired'), false);
  assert.equal(keys(result).includes('conditional'), false);

  result = errorsFor({ name: ' a ', email: 'bad', site: 'not a url', day: '2026-02-31', when: 'not a time' });
  assert.ok(keys(result).includes('name'));
  assert.deepEqual(keys(result).sort(), ['day', 'email', 'features', 'name', 'site', 'when']);

  result = errorsFor({ name: 'ada', email: 'ada@example.test', site: 'https://example.test', day: '2026-12-20', when: '2026-12-20T10:30:00Z', features: ['a', 'b'] });
  assert.equal(result.ok, true);

  assert.ok(keys(errorsFor({ name: 'ada', choice: 'b' })).includes('choice'));
  assert.ok(keys(errorsFor({ name: 'ada', count: '4' })).includes('count'));
  assert.ok(keys(errorsFor({ name: 'ada', count: '1.5' })).includes('count'));
  assert.ok(keys(errorsFor({ name: 'ada', ratio: '2.6' })).includes('ratio'));
  assert.ok(keys(errorsFor({ name: 'ada', features: [] })).includes('features'));
  assert.ok(keys(errorsFor({ name: 'ada', features: ['a'] })).includes('features'));
  assert.ok(keys(errorsFor({ name: 'ada', features: ['a', 'b', 'c'] })).includes('features'));
  assert.ok(keys(errorsFor({ name: 'ada', features: ['z'] })).includes('features'));
  assert.ok(keys(errorsFor({ name: 'off' })).includes('conditional'));
  assert.equal(errorsFor({ name: 'off', conditional: 'yes', features: ['a', 'b'] }).ok, true);
});

test('agentChatFormSafeUrl and agentChatFormErrorMessage keep links and errors user-safe', () => {
  assert.equal(logic.agentChatFormSafeUrl('https://example.test/path'), 'https://example.test/path');
  assert.equal(logic.agentChatFormSafeUrl(' http://example.test '), 'http://example.test');
  assert.equal(logic.agentChatFormSafeUrl('javascript:alert(1)'), '');
  assert.equal(logic.agentChatFormSafeUrl('data:text/html,hi'), '');
  assert.equal(logic.agentChatFormSafeUrl(''), '');
  assert.equal(logic.agentChatFormSafeUrl(null), '');
  assert.match(logic.agentChatFormErrorMessage({ code: 'AGENT_SERVICE_UNAVAILABLE', message: 'x' }), /offline/i);
  assert.match(logic.agentChatFormErrorMessage({ code: 'AGENT_FORM_INVALID', message: 'x' }), /rejected/i);
  assert.match(logic.agentChatFormErrorMessage({ code: 'AGENT_FORM_NOT_FOUND', message: 'x' }), /no longer available/i);
  assert.match(logic.agentChatFormErrorMessage({ code: 'AGENT_FORM_SETTLED', message: 'x' }), /already answered or cancelled/i);
  assert.equal(logic.agentChatFormErrorMessage({ code: 'AGENT_FORM_FAILED', message: 'Upstream failed' }), 'Upstream failed');
  assert.equal(logic.agentChatFormErrorMessage(null), 'Failed to submit the form.');
});

test('form helpers warn on caught errors and keep their fallback results', () => {
  const originalWarn = console.warn;
  const warnings = [];
  console.warn = (...args) => warnings.push(args);
  try {
    const uri = logic.agentChatFormBuildAnswer({
      id: 'frm_uri',
      sessionId: 'ses_root',
      fields: [{ key: 'site', type: 'string', format: 'uri' }]
    }, { site: 'not a url' });
    assert.equal(uri.ok, false);
    assert.deepEqual(uri.errors, [{ key: 'site', message: 'Enter a valid URL' }]);
    assert.equal(warnings.length, 1);
    assert.match(String(warnings[0][0]), /URI/i);

    const pattern = logic.agentChatFormBuildAnswer({
      id: 'frm_pattern',
      sessionId: 'ses_root',
      fields: [{ key: 'code', type: 'string', pattern: '[' }]
    }, { code: 'abc' });
    assert.equal(pattern.ok, true);
    assert.equal(pattern.answer.code, 'abc');
    assert.equal(warnings.length, 2);
    assert.match(String(warnings[1][0]), /pattern/i);

    assert.equal(logic.agentChatFormSafeUrl('https://[bad'), '');
    assert.equal(warnings.length, 3);
    assert.match(String(warnings[2][0]), /URL/i);
  } finally {
    console.warn = originalWarn;
  }
});

test('agent chat message helpers normalize compaction messages and drop blank summaries', () => {
  const page = logic.agentChatMessagesData({
    sessionId: 'ses_compaction',
    messages: [
      { id: 'u1', role: 'user', text: 'before', createdAt: 10 },
      { id: 'c1', role: 'compaction', text: '## Summary\n\n**kept**', createdAt: 20 },
      { id: 'c2', role: 'compaction', text: '   ', createdAt: 30 },
      { id: 'c3', role: 'compaction', text: 'missing time' }
    ]
  });
  assert.equal(logic.AGENT_CHAT_ROLE_COMPACTION, 'compaction');
  assert.deepEqual(page.messages, [
    { id: 'u1', role: 'user', text: 'before', createdAt: 10 },
    { id: 'c1', role: 'compaction', text: '## Summary\n\n**kept**', createdAt: 20 },
    { id: 'c3', role: 'compaction', text: 'missing time', createdAt: 0 }
  ]);
  const merged = logic.agentChatMergeMessages(
    [{ id: 'c2', role: 'compaction', text: 'newer', createdAt: 30 }],
    [
      { id: 'c1', role: 'compaction', text: 'older', createdAt: 20 },
      { id: 'c2', role: 'compaction', text: 'duplicate', createdAt: 30 }
    ]
  );
  assert.deepEqual(merged.map((message) => ({ id: message.id, role: message.role, text: message.text })), [
    { id: 'c1', role: 'compaction', text: 'older' },
    { id: 'c2', role: 'compaction', text: 'newer' }
  ]);
});

test('agentChatMessagesData normalizes settledForms and keeps an empty array when absent', () => {
  function settledInput(overrides) {
    return Object.assign({
      id: 'call_q1',
      messageId: 'msg_1',
      createdAt: 2500,
      status: 'answered',
      statusLabel: 'Answered',
      questions: [{ title: 'Target', prompt: 'Which target?', answers: ['Prod', 'Staging'] }]
    }, overrides);
  }
  const data = logic.agentChatMessagesData({
    sessionId: 'ses_root',
    messages: [{ id: 'msg_1', role: 'assistant', text: '', createdAt: 1 }],
    pendingForms: [],
    settledForms: [
      settledInput({}),
      settledInput({
        id: 'call_q2',
        createdAt: 2600,
        status: 'dismissed',
        statusLabel: 'Dismissed',
        questions: [{ title: 'Dismissed', prompt: 'Why?', answers: [] }]
      }),
      settledInput({ id: 'call_unknown', status: 'cancelled', statusLabel: '', createdAt: 2700 }),
      null,
      settledInput({ id: '' }),
      settledInput({ id: 'call_bad_message', messageId: '' }),
      settledInput({ id: 'call_bad_status', status: '' }),
      settledInput({ id: 'call_bad_questions', questions: [] }),
      settledInput({
        id: 'call_q3',
        createdAt: '1000',
        questions: [{ title: 7, prompt: null, answers: ['ok', 3] }]
      })
    ]
  });
  assert.deepEqual(data.settledForms, [
    {
      id: 'call_q1',
      messageId: 'msg_1',
      createdAt: 2500,
      status: 'answered',
      statusLabel: 'Answered',
      questions: [{ title: 'Target', prompt: 'Which target?', answers: ['Prod', 'Staging'] }]
    },
    {
      id: 'call_q2',
      messageId: 'msg_1',
      createdAt: 2600,
      status: 'dismissed',
      statusLabel: 'Dismissed',
      questions: [{ title: 'Dismissed', prompt: 'Why?', answers: [] }]
    },
    {
      id: 'call_unknown',
      messageId: 'msg_1',
      createdAt: 2700,
      status: 'cancelled',
      statusLabel: 'cancelled',
      questions: [{ title: 'Target', prompt: 'Which target?', answers: ['Prod', 'Staging'] }]
    },
    {
      id: 'call_q3',
      messageId: 'msg_1',
      createdAt: 0,
      status: 'answered',
      statusLabel: 'Answered',
      questions: [{ title: '', prompt: '', answers: ['ok'] }]
    }
  ]);
  assert.deepEqual(logic.agentChatMessagesData(null).settledForms, []);
  assert.deepEqual(logic.agentChatMessagesData({ settledForms: 'bad' }).settledForms, []);
});

test('agentChatMergeSettledForms merges older pages by id in transcript order', () => {
  const form = (id, createdAt) => ({
    id: id,
    messageId: 'msg_' + id,
    createdAt: createdAt,
    status: 'answered',
    statusLabel: 'Answered',
    questions: [{ title: 'T', prompt: 'P', answers: ['A'] }]
  });
  const current = [form('q2', 200), form('q3', 300)];
  const older = [form('q0', 0), form('q2', 200), form('q1', 100), form('q0', 0)];
  assert.deepEqual(
    logic.agentChatMergeSettledForms(current, older).map((entry) => entry.id),
    ['q0', 'q1', 'q2', 'q3']
  );
  assert.deepEqual(logic.agentChatMergeSettledForms(null, older).map((entry) => entry.id), ['q0', 'q2', 'q1']);
  assert.deepEqual(logic.agentChatMergeSettledForms(current, null).map((entry) => entry.id), ['q2', 'q3']);
  assert.deepEqual(logic.agentChatMergeSettledForms(null, null), []);
});

test('agentChatAttachSettledForms attaches settled cards to owning messages and drops orphans', () => {
  const form = (id, messageId) => ({
    id: id,
    messageId: messageId,
    createdAt: 100,
    status: 'answered',
    statusLabel: 'Answered',
    questions: [{ title: 'T', prompt: 'P', answers: ['A'] }]
  });
  const messages = [
    { id: 'msg_0', role: 'assistant', text: '', createdAt: 10 },
    { id: 'msg_1', role: 'user', text: 'hello', createdAt: 20 },
    { id: 'msg_2', role: 'assistant', text: 'after', createdAt: 30 }
  ];
  const forms = [form('q2', 'msg_2'), form('q0', 'msg_0'), form('q_orphan', 'msg_missing')];
  const attached = logic.agentChatAttachSettledForms(messages, forms);
  assert.deepEqual(
    attached.map((message) => ({
      id: message.id,
      role: message.role,
      text: message.text,
      settledIds: message.settledForms.map((entry) => entry.id)
    })),
    [
      { id: 'msg_0', role: 'assistant', text: '', settledIds: ['q0'] },
      { id: 'msg_1', role: 'user', text: 'hello', settledIds: [] },
      { id: 'msg_2', role: 'assistant', text: 'after', settledIds: ['q2'] }
    ]
  );
  assert.deepEqual(
    logic.agentChatAttachSettledForms(null, forms).map((message) => message.settledForms),
    []
  );
});

test('embedded Agent Chat renders compaction messages as read-only summary cards', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /\.agent-chat-compaction-card[\s\S]*?border: 1px solid var\(--border-soft\)/);
  assert.match(index, /function agentChatCompactionNode\(message\) \{[\s\S]*?title\.textContent = 'Compaction';[\s\S]*?summary\.className = 'agent-chat-markdown';[\s\S]*?agentChatMarkdownHtml\(message\.text, window\.marked, window\.DOMPurify\)/);
  assert.match(index, /function agentChatMessageNode\(message\) \{[\s\S]*?AGENT_CHAT_ROLE_COMPACTION\) \{[\s\S]*?agentChatCompactionNode\(message\)\);\s*return wrap;\s*\}\s*var settledForms/);
  const start = index.indexOf('function agentChatCompactionNode(message)');
  const end = index.indexOf('function agentChatMessageNode(message)', start);
  assert.ok(start >= 0 && end > start);
  const compactionNode = index.slice(start, end);
  assert.equal(compactionNode.includes('agent-chat-bubble'), false);
  assert.equal(compactionNode.includes("'Assistant'"), false);
  assert.equal(compactionNode.includes("'User'"), false);
  assert.equal(compactionNode.includes('reason'), false);
  assert.equal(compactionNode.includes('model'), false);
  assert.equal(compactionNode.includes('tokens'), false);
  assert.equal(compactionNode.includes('cost'), false);
});

test('embedded Agent Chat renders settled question cards inline and fixes question form layout', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /\.agent-chat-form-option \{ display: flex; flex-direction: row; align-items: flex-start; gap: 6px; font-size: 13px; \}/);
  assert.match(index, /\.agent-chat-form-option input \{ flex: 0 0 auto; margin: 2px 0 0; \}/);
  assert.equal(index.includes('agent-chat-form-meta'), false);
  assert.equal(index.includes('view.metadataEntries'), false);
  assert.match(index, /agentChatState\.settledForms = \[\]/);
  assert.match(index, /agentChatState\.settledForms = page\.settledForms/);
  assert.match(index, /agentChatState\.settledForms = TicketboxTicketLogic\.agentChatMergeSettledForms\(agentChatState\.settledForms, page\.settledForms\)/);
  assert.match(index, /function agentChatSettledFormNode\(form\)/);
  assert.match(index, /agentChatAttachSettledForms\(messages, agentChatState\.settledForms\)/);
  assert.match(index, /status\.textContent = form\.statusLabel/);
  assert.match(index, /form\.statusLabel[\s\S]*?form\.questions\.forEach[\s\S]*?question\.title[\s\S]*?question\.prompt[\s\S]*?question\.answers\.join\(', '\)/);
  assert.match(index, /function agentChatFormFieldControl\(view, field, values, pending\) \{[\s\S]*?appendAgentChatFormFieldDescription\(wrap, field\);[\s\S]*?stringOptionsWrap = document\.createElement/);
  assert.match(index, /FORM_FIELD_TYPE_BOOLEAN\) \{[\s\S]*?agentChatFormFieldLabel\(view, field, controlId\)[\s\S]*?appendAgentChatFormFieldDescription\(wrap, field\);[\s\S]*?checkbox\.type = 'checkbox'/);
  assert.match(index, /function agentChatMessageNode\(message\) \{[\s\S]*?message\.settledForms[\s\S]*?message\.text !== ''/);
});

test('embedded Agent Chat keeps settled question cards separate from pending form removal', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /\.agent-chat-form-card,\s*\.agent-chat-settled-form[^{]*\{/);
  assert.match(index, /card\.className = 'agent-chat-settled-form';/);
  assert.equal(index.includes("card.className = 'agent-chat-form-card agent-chat-settled-form'"), false);
  assert.match(index, /function renderAgentChatForms\(\) \{[\s\S]*?querySelectorAll\('\.agent-chat-form-card'\)/);
  assert.equal(index.includes("querySelectorAll('.agent-chat-form-card, .agent-chat-settled-form')"), false);
});

test('embedded Agent Chat renders pending question form cards and posts replies or dismissals', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function agentChatFormOptionText\(option\) \{[\s\S]*?description\.textContent = option\.description;/);
  assert.match(index, /field\.type === TicketboxTicketLogic\.FORM_FIELD_TYPE_STRING && field\.options\.length > 0[\s\S]*?agentChatFormOptionText\(option\)/);
  assert.match(index, /field\.type === TicketboxTicketLogic\.FORM_FIELD_TYPE_MULTISELECT[\s\S]*?agentChatFormOptionText\(option\)/);
  assert.match(index, /function agentChatFormFieldGroupLabel\(field, controlId\) \{[\s\S]*?label\.id = controlId \+ '-label';/);
  assert.match(index, /stringOptionsWrap\.setAttribute\('role', 'radiogroup'\);[\s\S]*?stringOptionsWrap\.setAttribute\('aria-labelledby', groupLabel\.id\);/);
  assert.match(index, /customStringInput\.id = controlId \+ '-custom';[\s\S]*?customStringLabel\.htmlFor = customStringInput\.id;/);
  assert.equal(index.includes('text.title = option.description'), false);
  assert.equal(index.includes("document.createElement('datalist')"), false);
  assert.match(index, /function renderAgentChatForms\(\)/);
  assert.match(index, /function renderAgentChatFormCard\(view\)/);
  assert.match(index, /TicketboxTicketLogic\.agentChatFormView\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatFormPager\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatFormBuildAnswer\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatFormSafeUrl\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatFormErrorMessage\(/);
  assert.match(index, /'\/ticket\/agent-chats\/forms\/reply'/);
  assert.match(index, /'\/ticket\/agent-chats\/forms\/dismiss'/);
  assert.match(index, /function dismissAgentChatForm\(formId\) \{[\s\S]*?state\.formPending\[formId\] === true[\s\S]*?postJson\('\/ticket\/agent-chats\/forms\/dismiss'/);
  assert.equal(index.includes('agentChatFormDismissConfirm'), false);
  assert.match(index, /agentChatState\.pendingForms = page\.pendingForms/);
  assert.match(index, /syncAgentChatForms\(\)/);
});

test('ticketTableRow Title cell shows only the unread Comment badge and keeps agent session status', () => {
  const ticket = {
    id: 't1',
    title: 'Title',
    status: 'followed',
    home: 'ticketbox',
    unreadCommentCount: 2,
    agentAttachment: { agent: 'opencode', running: true, sessionStatus: 'working', sessionStatusLabel: 'Working', unread: true }
  };
  const row = logic.ticketTableRow(ticket);
  assert.deepEqual(row[1].unreadBadge, { visible: true, count: 2 });
  assert.equal('agentUnreadBadge' in row[1], false);
  assert.equal(row[1].agentStatus.kind, 'pill');
  assert.equal(row[1].agentStatus.label, 'Working');
  assert.equal('agentUnreadBadge' in row[1].agentStatus, false);

  const unreadOnly = logic.ticketTableRow(Object.assign({}, ticket, {
    unreadCommentCount: 0,
    agentAttachment: { agent: 'opencode', unread: true }
  }));
  assert.deepEqual(unreadOnly[1].unreadBadge, { visible: false, count: 0 });
  assert.equal('agentUnreadBadge' in unreadOnly[1], false);
  assert.equal(unreadOnly[1].agentStatus, null);

  const deleted = logic.ticketTableRow(ticket, true);
  assert.deepEqual(deleted[1].unreadBadge, { visible: false, count: 0 });
  assert.equal('agentUnreadBadge' in deleted[1], false);
  assert.equal(deleted[1].agentStatus, null);
  assert.equal(typeof logic.agentUnreadBadgeView, 'undefined');
});

test('agentChat read targets cover selected visible activity and visibility changes', () => {
  assert.equal(logic.agentChatActivityReadTarget('ses_a', 'ses_a', true), 'ses_a');
  assert.equal(logic.agentChatActivityReadTarget(' ses_a ', ' ses_a ', true), 'ses_a');
  assert.equal(logic.agentChatActivityReadTarget('ses_a', 'ses_a', false), '');
  assert.equal(logic.agentChatActivityReadTarget('ses_a', 'ses_b', true), '');
  assert.equal(logic.agentChatActivityReadTarget('ses_a', '', true), '');
  assert.equal(logic.agentChatActivityReadTarget('', 'ses_a', true), '');
  assert.equal(logic.agentChatActivityReadTarget(null, 'ses_a', true), '');
  assert.equal(logic.agentChatVisibilityReadTarget(' ses_a ', true), 'ses_a');
  assert.equal(logic.agentChatVisibilityReadTarget('ses_a', false), '');
  assert.equal(logic.agentChatVisibilityReadTarget('', true), '');
  assert.equal(logic.agentChatVisibilityReadTarget(null, true), '');
});

test('agentChatUnreadDotVisible suppresses the dot only for the open visible chat', () => {
  assert.equal(logic.agentChatUnreadDotVisible({ sessionId: 'ses_a', unread: true }, 'ses_a', true), false);
  assert.equal(logic.agentChatUnreadDotVisible({ sessionId: ' ses_a ', unread: true }, ' ses_a ', true), false);
  assert.equal(logic.agentChatUnreadDotVisible({ sessionId: 'ses_a', unread: true }, 'ses_a', false), true);
  assert.equal(logic.agentChatUnreadDotVisible({ sessionId: 'ses_a', unread: true }, 'ses_b', true), true);
  assert.equal(logic.agentChatUnreadDotVisible({ sessionId: 'ses_a', unread: true }, '', true), true);
  assert.equal(logic.agentChatUnreadDotVisible({ sessionId: 'ses_a', unread: false }, 'ses_b', true), false);
  assert.equal(logic.agentChatUnreadDotVisible({ sessionId: '', unread: true }, '', true), false);
  assert.equal(logic.agentChatUnreadDotVisible(null, 'ses_a', true), false);
});

test('embedded frontend renders no agent unread badges on ticket rows or the View attachment block', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.equal(/\.agent-unread-badge\s*\{/.test(index), false);
  assert.equal(/function agentUnreadBadgeNode\(/.test(index), false);
  assert.equal(/agentStatus\.agentUnreadBadge/.test(index), false);
  assert.equal(/agentUnreadBadgeView/.test(index), false);
  assert.equal(/agentBadgeView/.test(index), false);
  assert.equal(/id="v-agent-unread"/.test(index), false);
  assert.equal(/byId\('v-agent-unread'\)/.test(index), false);
});

test('embedded Agent Chat markAgentChatRead shares the in-flight promise through queued retries', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = [
    'var agentChatReadPending = {};\nvar agentChatReadAgain = {};\nvar agentChatReadPromises = {};',
    extractEmbeddedFunction(index, 'function markAgentChatRead(sessionId) {')
  ].join('\n\n');
  const calls = [];
  const resolvers = [];
  const sandbox = {
    postJson(url, payload) {
      calls.push({ url, sessionId: payload.sessionId });
      return new Promise((resolve) => resolvers.push(resolve));
    },
    console: { warn() {} }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-read' });

  const first = sandbox.markAgentChatRead(' ses_a ');
  const second = sandbox.markAgentChatRead('ses_a');
  assert.equal(calls.length, 1);
  assert.equal(calls[0].url, '/ticket/agent-chats/read');
  assert.equal(calls[0].sessionId, 'ses_a');
  let secondSettled = false;
  second.then(() => { secondSettled = true; });
  resolvers[0]();
  await Promise.resolve();
  await Promise.resolve();
  assert.equal(calls.length, 2, 'queued read retry must run after the in-flight read settles');
  assert.equal(secondSettled, false, 'shared promise must wait for the retry');
  resolvers[1]();
  await first;
  await second;
  assert.equal(secondSettled, true);
});

test('embedded frontend marks selected Agent Chat read on open, settled refresh and visibility change without per-activity loop', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /postJson\('\/ticket\/agent-chats\/read', \{ sessionId: id \}\)/);
  assert.match(index, /function markAgentChatRead\(sessionId\)/);
  assert.match(index, /console\.warn\('Failed to mark Agent Chat read/);
  assert.match(index, /function openAgentChat\(sessionId\) \{[\s\S]*?markAgentChatRead\(id\)/);
  assert.match(index, /function onAgentChatEvent\(event\) \{[\s\S]*?agentChatEventReadTarget\(payload, openedAgentChatSessionId, !document\.hidden\)/);
  assert.match(index, /document\.addEventListener\('visibilitychange', function \(\) \{[\s\S]*?agentChatVisibilityReadTarget\(openedAgentChatSessionId, !document\.hidden\)[\s\S]*?markAgentChatRead\(id\);[\s\S]*?renderAgentChats\(\);/);
  const closeStart = index.indexOf("byId('agent-chat-dialog').addEventListener('close'");
  const closeEnd = index.indexOf("byId('agent-chat-close')", closeStart);
  assert.ok(closeStart !== -1 && closeEnd !== -1, 'missing agent-chat-dialog close handler');
  assert.match(
    index.slice(closeStart, closeEnd),
    /var id = openedAgentChatSessionId;\s*openedAgentChatSessionId = '';[\s\S]*?markAgentChatRead\(id\)\.then\(function \(\) \{[\s\S]*?refreshAgentChats\(true\);/
  );
  assert.match(index, /function openAgentChat\(sessionId\) \{[\s\S]*?openedAgentChatSessionId = id;[\s\S]*?renderAgentChats\(\);/);
  const chatsChangedStart = index.indexOf("ticketEvents.addEventListener('agent-chats-changed'");
  const chatsChangedEnd = index.indexOf("ticketEvents.addEventListener('agent-chat', onAgentChatEvent)", chatsChangedStart);
  assert.ok(chatsChangedStart !== -1 && chatsChangedEnd !== -1, 'missing agent-chats-changed handler');
  const chatsChangedHandler = index.slice(chatsChangedStart, chatsChangedEnd);
  assert.equal(chatsChangedHandler.includes('markAgentChatRead'), false);
  assert.equal(chatsChangedHandler.includes('agentChatActivityReadTarget'), false);
});

test('agentChatEventReadTarget marks read only on refresh events for the selected visible chat', () => {
  assert.equal(
    logic.agentChatEventReadTarget(
      { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm1', ordinal: 0, delta: 'x' },
      'ses_a',
      true
    ),
    ''
  );
  assert.equal(logic.agentChatEventReadTarget({ sessionId: 'ses_a', type: 'refresh' }, 'ses_a', true), 'ses_a');
  assert.equal(logic.agentChatEventReadTarget({ sessionId: ' ses_a ', type: 'refresh' }, ' ses_a ', true), 'ses_a');
  assert.equal(logic.agentChatEventReadTarget({ sessionId: 'ses_a', type: 'refresh' }, 'ses_a', false), '');
  assert.equal(logic.agentChatEventReadTarget({ sessionId: 'ses_a', type: 'refresh' }, 'ses_b', true), '');
  assert.equal(logic.agentChatEventReadTarget(null, 'ses_a', true), '');
  assert.equal(logic.agentChatEventReadTarget({ sessionId: 'ses_a', type: 'refresh' }, '', true), '');
});

test('agentChatStatusKey changes only when the displayed status changes', () => {
  const working = {
    sessionId: 'ses_a',
    status: {
      kind: 'pill',
      value: 'working',
      label: 'Working',
      tone: 'working',
      icon: 'spinner',
      glyph: '',
      accessibleLabel: 'Working',
      tooltip: 'Working \u00b7 dev @0:1'
    },
    running: true,
    canCloseTmux: true
  };
  const same = {
    ...working,
    status: { ...working.status }
  };
  const idle = {
    sessionId: 'ses_a',
    status: {
      kind: 'pill',
      value: 'idle',
      label: 'Idle',
      tone: 'idle',
      icon: 'check',
      glyph: '\u2713',
      accessibleLabel: 'Idle',
      tooltip: 'Idle \u00b7 dev @0:1'
    },
    running: true,
    canCloseTmux: true
  };
  assert.equal(logic.agentChatStatusKey(working), logic.agentChatStatusKey(same));
  assert.notEqual(logic.agentChatStatusKey(working), logic.agentChatStatusKey(idle));
  assert.notEqual(logic.agentChatStatusKey(working), logic.agentChatStatusKey(null));
});

test('agentChatListChanged compares fetched Agents data without rebuilding on equal snapshots', () => {
  assert.equal(logic.agentChatListChanged(null, { chats: [] }), true);
  assert.equal(
    logic.agentChatListChanged(
      { chats: [{ sessionId: 'ses_a', unread: false }] },
      { chats: [{ sessionId: 'ses_a', unread: false }] }
    ),
    false
  );
  assert.equal(
    logic.agentChatListChanged(
      { chats: [{ sessionId: 'ses_a', unread: false }] },
      { chats: [{ sessionId: 'ses_a', unread: true }] }
    ),
    true
  );
  assert.equal(
    logic.agentChatListChanged(
      { chats: [{ sessionId: 'ses_a', unread: false, agent: 'opencode' }] },
      { chats: [{ unread: false, sessionId: 'ses_a', agent: 'opencode' }] }
    ),
    false
  );
});

test('embedded Agent Chat updates only the streamed message and preserves an unchanged status pill DOM', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function renderAgentChatDeltaMessage\(messageId\)/);
  assert.match(index, /var changed = TicketboxTicketLogic\.agentChatListChanged\(agentChats, data\);/);
  assert.match(index, /if \(changed\) \{\s*renderAgentChats\(\);\s*\}/);
  const eventStart = index.indexOf('function onAgentChatEvent(event)');
  const eventEnd = index.indexOf('function openTicketAgentChat()', eventStart);
  assert.ok(eventStart !== -1 && eventEnd !== -1, 'missing onAgentChatEvent');
  const eventBody = index.slice(eventStart, eventEnd);
  assert.match(
    eventBody,
    /agentChatState\.live = TicketboxTicketLogic\.agentChatApplyDelta\(agentChatState\.live, payload\);\s*renderAgentChatDeltaMessage\(payload\.assistantMessageId\);\s*agentChatKeepAtBottom\(\);/
  );
  assert.equal(eventBody.includes('renderAgentChatMessages()'), false);
  assert.match(index, /var key = TicketboxTicketLogic\.agentChatStatusKey\(view\);/);
  assert.match(
    index,
    /if \(host\.getAttribute\('data-render-key'\) !== key\) \{[\s\S]*?host\.textContent = '';[\s\S]*?host\.setAttribute\('data-render-key', key\);/
  );
});

test('wrapDescription leaves lines at most 80 characters unchanged and greedily wraps longer lines at spaces without trailing spaces', () => {
  const exactly80 = 'a'.repeat(80);
  assert.equal(logic.wrapDescription(exactly80), exactly80);
  const short = 'short description with spaces';
  assert.equal(logic.wrapDescription(short), short);
  const words = Array(20).fill('abcdefghij');
  const wrapped = logic.wrapDescription(words.join(' '));
  assert.equal(wrapped, [
    words.slice(0, 7).join(' '),
    words.slice(7, 14).join(' '),
    words.slice(14).join(' ')
  ].join('\n'));
  wrapped.split('\n').forEach((line) => assert.equal(line.endsWith(' '), false));
});

test('wrapDescription preserves existing newlines and blank lines and is idempotent', () => {
  const shortLines = 'a'.repeat(60) + '\n\n' + 'b'.repeat(60);
  assert.equal(logic.wrapDescription(shortLines), shortLines);
  const words = Array(10).fill('abcdefghij');
  const multiline = 'intro\n\n' + words.join(' ') + '\nend';
  const expected = [
    'intro',
    '',
    words.slice(0, 7).join(' '),
    words.slice(7).join(' '),
    'end'
  ].join('\n');
  assert.equal(logic.wrapDescription(multiline), expected);
  assert.equal(logic.wrapDescription(expected), expected);
});

test('wrapDescription keeps a word longer than 80 characters intact on its own line', () => {
  const longWord = 'x'.repeat(95);
  assert.equal(logic.wrapDescription(longWord), longWord);
  assert.equal(logic.wrapDescription('short ' + longWord + ' tail'), [
    'short',
    longWord,
    'tail'
  ].join('\n'));
});

test('wrapDescription leaves a long line containing only spaces unchanged', () => {
  const spaces = ' '.repeat(85);
  assert.equal(logic.wrapDescription(spaces), spaces);
});

test('embedded dialogs wrap only create and edit save payloads and keep drafts and previews raw', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(
    index,
    /description: TicketboxTicketLogic\.wrapDescription\(byId\('t-edit-description'\)\.value\),\s*imageIds: TicketboxTicketLogic\.stagedImageIds\(editImages\)/
  );
  assert.match(
    index,
    /description: TicketboxTicketLogic\.wrapDescription\(byId\('f-description'\)\.value\),\s*status: byId\('f-status'\)\.value,\s*imageIds: TicketboxTicketLogic\.stagedImageIds\(createImages\)/
  );
  assert.match(
    index,
    /function ticketEditFields\(\) \{\s*return \{\s*title: byId\('t-edit-title'\)\.value,\s*home: byId\('t-edit-home'\)\.value,\s*description: byId\('t-edit-description'\)\.value\s*\};/
  );
  assert.match(
    index,
    /function newTicketEditFields\(\) \{\s*return \{\s*title: byId\('f-title'\)\.value\.trim\(\),\s*home: byId\('f-home'\)\.value\.trim\(\),\s*description: byId\('f-description'\)\.value\.trim\(\),\s*status: byId\('f-status'\)\.value/
  );
  assert.match(index, /function renderTicketDiffSections\(pane\) \{\s*var fields = ticketEditFields\(\);/);
});

function narrowCss(index) {
  return [...index.matchAll(/@media \(max-width: 48rem\) \{([\s\S]*?)\n  \}/g)]
    .map((match) => match[1])
    .join('\n');
}

function desktopCss(index) {
  return index.replace(/\n  @media [^{]*\(max-width: 48rem\)[^{]*\{[\s\S]*?\n  \}/g, '');
}

function narrowRules(index) {
  return [...narrowCss(index).matchAll(/\n?\s*([^\n{}][^{}]*?)\s*\{([^{}]*)\}/g)].map((match) => ({
    selectors: match[1].replace(/\s+/g, ' ').trim().split(',').map((selector) => selector.trim()),
    body: match[2]
  }));
}

function indexCssRule(index, selector) {
  const escaped = selector
    .trim()
    .split(/\s+/)
    .map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
    .join('\\s+');
  const match = index.match(new RegExp('(?:^|\\n)\\s*' + escaped + '\\s*\\{([^}]*)\\}'));
  assert.ok(match, 'missing CSS rule for ' + selector);
  return match[1];
}

const FULL_SCREEN_DIALOG_SELECTORS = [
  '#agent-chat-dialog',
  '#create-dialog',
  '#view-dialog',
  '#view-dialog.t-comments',
  '#edit-dialog',
  '#edit-dialog.t-diff-on',
  '#edit-dialog.t-review'
];

function assertFullScreenGeometry(body, label) {
  assert.match(body, /position:\s*fixed/, label + ' position');
  assert.match(body, /inset:\s*0/, label + ' inset');
  assert.match(body, /width:\s*100vw/, label + ' width');
  assert.match(body, /max-width:\s*none/, label + ' max-width');
  assert.match(body, /height:\s*100vh;\s*height:\s*100dvh/, label + ' height');
  assert.match(body, /max-height:\s*none/, label + ' max-height');
  assert.match(body, /margin:\s*0/, label + ' margin');
  assert.match(body, /border-radius:\s*0/, label + ' border-radius');
  assert.match(body, /overflow:\s*hidden/, label + ' overflow');
}

test('tab strip scrolls horizontally without wrapping and narrow screens tighten tab button horizontal padding to 8px', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const tabsRule = index.match(/\n  \.tabs\s*\{([^}]*)\}/);
  assert.ok(tabsRule, 'missing .tabs rule');
  assert.match(tabsRule[1], /flex-wrap:\s*nowrap/);
  assert.equal(/flex-wrap:\s*wrap/.test(tabsRule[1]), false, 'tabs must never wrap');
  assert.match(tabsRule[1], /overflow-x:\s*auto/);
  const baseTabsButton = index.match(/\.tabs button\s*\{([^}]*)\}/);
  assert.ok(baseTabsButton, 'missing .tabs button rule');
  assert.equal(/padding-(?:left|right):\s*8px/.test(baseTabsButton[1]), false);
  const narrow = narrowCss(index);
  const narrowTabs = narrow.match(/\n\s*\.tabs button\s*\{([^}]*)\}/);
  assert.ok(narrowTabs, 'missing narrow .tabs button rule');
  assert.match(narrowTabs[1], /padding-left:\s*8px/);
  assert.match(narrowTabs[1], /padding-right:\s*8px/);
});

test('tab strip hides its horizontal scrollbar while remaining scrollable', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const tabsRule = index.match(/\n  \.tabs\s*\{([^}]*)\}/);
  assert.ok(tabsRule, 'missing .tabs rule');
  assert.match(tabsRule[1], /overflow-x:\s*auto/);
  assert.match(tabsRule[1], /flex-wrap:\s*nowrap/, 'tab strip must not wrap');
  assert.match(tabsRule[1], /scrollbar-width:\s*none/, 'tab strip must hide its standard scrollbar');
  const webkitScrollbar = index.match(/\n  \.tabs::-webkit-scrollbar\s*\{([^}]*)\}/);
  assert.ok(webkitScrollbar, 'missing .tabs::-webkit-scrollbar rule');
  assert.match(webkitScrollbar[1], /display:\s*none/, 'tab strip must hide its WebKit scrollbar');
});

test('narrow screens apply 12px main padding to every tab independently of narrow-list-mode', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const mainPadding = rules.find((rule) => rule.selectors.includes('main') && /padding:\s*12px/.test(rule.body));
  assert.ok(mainPadding, 'narrow screens must set main padding to 12px for every tab');
  const gated = rules.find((rule) => rule.selectors.includes('html.narrow-list-mode main'));
  assert.equal(gated, undefined, 'main padding must not depend on html.narrow-list-mode');
  assert.ok(rules.some((rule) => rule.selectors.includes('html.narrow-list-mode #tickets-view .filters')), 'narrow-list-mode must still govern ticket list filters');
});

test('top bar is one row holding the scrolling tab list and icon-only theme and Sign Out buttons', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const header = index.match(/<header class="main-header">([\s\S]*?)<\/header>/);
  assert.ok(header, 'missing main-header top bar');
  assert.equal((index.match(/<div class="tabs" role="tablist">/g) || []).length, 1, 'tab strip must appear once inside the top bar');
  const tabs = header[1].match(/<div class="tabs" role="tablist">([\s\S]*?)<\/div>/);
  assert.ok(tabs, 'missing tab list inside the top bar');
  ['tab-tickets', 'tab-deleted', 'tab-homes', 'tab-agents', 'tab-remote'].forEach((id) => {
    assert.ok(tabs[1].includes('id="' + id + '"'), 'missing tab ' + id);
  });
  assert.ok(header[1].indexOf('role="tablist"') < header[1].indexOf('id="theme-toggle"'), 'tabs must sit before the action buttons');
  assert.match(header[1], /class="main-actions"[\s\S]*id="theme-toggle"[\s\S]*id="remote-sign-out"/);

  const themeButton = header[1].match(/<button[^>]*id="theme-toggle"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(themeButton, 'missing theme toggle button');
  assert.equal(/aria-label=|title=|data-theme-icon=/.test(themeButton[0]), false, 'theme toggle label, title and icon must be synced before first render, not hardcoded');
  assert.match(themeButton[1], /<svg\b/);
  assert.equal(themeButton[1].replace(/<[^>]*>/g, '').trim(), '', 'theme toggle must be icon-only');

  const signOutButton = header[1].match(/<button[^>]*id="remote-sign-out"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(signOutButton, 'missing Sign Out button');
  assert.match(signOutButton[0], /\bhidden\b/);
  assert.match(signOutButton[0], /aria-label="Sign Out"/);
  assert.match(signOutButton[0], /title="Sign Out"/);
  assert.match(signOutButton[1], /<svg\b/);
  assert.equal(signOutButton[1].replace(/<[^>]*>/g, '').trim(), '', 'Sign Out must be icon-only');

  const headerRule = index.match(/\n  \.main-header\s*\{([^}]*)\}/);
  assert.ok(headerRule, 'missing .main-header rule');
  assert.match(headerRule[1], /display:\s*flex/);
  assert.match(headerRule[1], /align-items:\s*center/);
  assert.equal(/flex-wrap:\s*wrap/.test(headerRule[1]), false, 'top bar must stay one row');
  const actionsRule = index.match(/\n  \.main-actions\s*\{([^}]*)\}/);
  assert.ok(actionsRule, 'missing .main-actions rule');
  assert.match(actionsRule[1], /flex:\s*0 0 auto/);
  assert.match(index, /\.tabs button\s*\{[^}]*flex:\s*0 0 auto/);
  assert.match(index, /\.tabs\s*\{[^}]*min-width:\s*0/);
  assert.equal(index.includes('--theme-label'), false, 'theme toggle must not render a text label');
  assert.match(index, /function applyTheme\(theme\) \{[\s\S]*?setAttribute\('data-theme-icon', TicketboxTicketLogic\.themeIcon\(resolved\)\)[\s\S]*?setAttribute\('aria-label', label\)[\s\S]*?\.title = label;/);
});

test('top tab strip orders Tickets, Agents, Homes, Remote, Deleted', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const header = index.match(/<header class="main-header">([\s\S]*?)<\/header>/);
  assert.ok(header, 'missing main-header top bar');
  const tabs = header[1].match(/<div class="tabs" role="tablist">([\s\S]*?)<\/div>/);
  assert.ok(tabs, 'missing tab list inside the top bar');
  const order = [...tabs[1].matchAll(/<button id="(tab-[^"]+)"/g)].map((match) => match[1]);
  assert.deepEqual(order, ['tab-tickets', 'tab-agents', 'tab-homes', 'tab-remote', 'tab-deleted']);
  const remote = tabs[1].match(/<button[^>]*id="tab-remote"[^>]*>/);
  assert.ok(remote, 'missing Remote tab');
  assert.match(remote[0], /\bhidden\b/, 'Remote must stay hidden until Remote access status makes it visible');
});

test('top bar holds an icon-only Refresh button left of the theme toggle that refreshes the active tab and hides on Remote', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const header = index.match(/<header class="main-header">([\s\S]*?)<\/header>/);
  assert.ok(header, 'missing main-header top bar');
  assert.match(header[1], /class="main-actions"[\s\S]*id="refresh"[\s\S]*id="theme-toggle"[\s\S]*id="remote-sign-out"/);
  const refreshButton = header[1].match(/<button[^>]*id="refresh"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(refreshButton, 'missing header Refresh button');
  assert.match(refreshButton[0], /type="button"/);
  assert.match(refreshButton[0], /aria-label="Refresh"/);
  assert.match(refreshButton[0], /title="Refresh"/);
  assert.match(refreshButton[1], /<svg\b/);
  assert.equal(refreshButton[1].replace(/<[^>]*>/g, '').trim(), '', 'header Refresh must be icon-only');
  assert.match(index, /#refresh, #theme-toggle, #agents-discover, #remote-sign-out \{ display: inline-flex; align-items: center; justify-content: center; padding: 6px; \}/);
  assert.match(index, /#refresh svg, #theme-toggle svg, #agents-discover svg, #remote-sign-out svg \{ width: 16px; height: 16px; \}/);

  const ticketsView = index.match(/<section id="tickets-view">[\s\S]*?<\/section>/)[0];
  const ticketsFiltersStart = ticketsView.indexOf('<div class="filters">');
  const ticketsFilters = ticketsView.slice(ticketsFiltersStart, ticketsView.indexOf('<p id="page-error"', ticketsFiltersStart));
  assert.ok(ticketsFiltersStart !== -1, 'missing Tickets filter row');
  assert.equal(ticketsFilters.includes('Refresh'), false, 'Tickets filter row must not carry Refresh');
  assert.match(ticketsFilters, /id="reset"/);

  const homesView = index.match(/<section id="homes-view"[^>]*>[\s\S]*?<\/section>/)[0];
  const homesFiltersStart = homesView.indexOf('<div class="filters">');
  const homesFilters = homesView.slice(homesFiltersStart, homesView.indexOf('<p id="home-option-error"', homesFiltersStart));
  assert.ok(homesFiltersStart !== -1, 'missing Homes filter row');
  assert.equal(homesFilters.includes('Refresh'), false, 'Homes filter row must not carry Refresh');
  assert.match(homesFilters, /id="home-option-reset"/);

  const agentsView = index.match(/<section id="agents-view"[^>]*>[\s\S]*?<\/section>/)[0];
  assert.match(agentsView, /class="filters agents-filters"/, 'Agents page has a Home filter row');
  assert.equal(index.includes('id="home-option-refresh"'), false);
  assert.equal(index.includes('id="agents-refresh"'), false);
  assert.match(index, /<button id="remote-refresh" class="primary" type="button">Refresh<\/button>/);
  assert.match(index, /<button id="remote-sessions-refresh" type="button">Refresh<\/button>/);

  assert.match(index, /function renderTab\(\) \{[\s\S]*?byId\('refresh'\)\.hidden = !TicketboxTicketLogic\.headerRefreshVisible\(state\.tab\);/);
  assert.match(index, /byId\('refresh'\)\.addEventListener\('click', refreshActiveTab\);/);
  assert.equal(index.includes("byId('home-option-refresh')"), false);
  assert.equal(index.includes("byId('agents-refresh')"), false);

  const source = extractEmbeddedFunction(index, 'function refreshActiveTab() {');
  const calls = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    state: { tab: logic.TAB_TICKETS, page: 3 },
    homeState: { page: 2 },
    refresh(page) { calls.push(['tickets', page]); },
    refreshHomeOptions(page) { calls.push(['homes', page]); },
    refreshAgentChats(quiet) { calls.push(['agents', quiet]); },
    refreshAgentChatDiff() { calls.push(['diff']); }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#header-refresh' });
  sandbox.refreshActiveTab();
  sandbox.state.tab = logic.TAB_DELETED;
  sandbox.state.page = 4;
  sandbox.refreshActiveTab();
  sandbox.state.tab = logic.TAB_HOMES;
  sandbox.refreshActiveTab();
  sandbox.state.tab = logic.TAB_AGENTS;
  sandbox.refreshActiveTab();
  sandbox.state.tab = logic.TAB_REMOTE;
  sandbox.refreshActiveTab();
  sandbox.state.tab = logic.TAB_DIFF;
  sandbox.refreshActiveTab();
  assert.deepEqual(calls, [
    ['tickets', 3],
    ['tickets', 4],
    ['homes', 2],
    ['agents', false],
    ['diff']
  ]);
});

test('theme toggle initial icon and label follow the stored theme before main init', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const headBoot = index.match(/<head>[\s\S]*?<script>([\s\S]*?)<\/script>\s*<\/head>/);
  assert.ok(headBoot, 'missing head theme boot script');
  assert.match(headBoot[1], /document\.documentElement\.setAttribute\('data-theme-icon', TicketboxTicketLogic\.themeIcon\(theme\)\)/);
  assert.match(index, /:root\[data-theme-icon="sun"\] #theme-toggle \.theme-icon-sun\s*\{\s*display:\s*block;/);
  assert.match(index, /:root\[data-theme-icon="moon"\] #theme-toggle \.theme-icon-moon\s*\{\s*display:\s*block;/);
  const afterHeader = index.match(/<\/header>([\s\S]*?)<section id="tickets-view">/);
  assert.ok(afterHeader, 'missing pre-init theme label script after header');
  const labelScript = afterHeader[1].match(/<script>([\s\S]*?)<\/script>/);
  assert.ok(labelScript, 'missing inline theme label script after header');
  assert.match(labelScript[1], /TicketboxTicketLogic\.themeLabel\(/);
  assert.match(labelScript[1], /document\.getElementById\('theme-toggle'\)/);
  assert.match(labelScript[1], /setAttribute\('aria-label', label\)/);
  assert.match(labelScript[1], /\.title = label;/);

  function runPreInit(storedTheme) {
    const attributes = {};
    const toggle = {
      attrs: {},
      title: '',
      setAttribute(name, value) {
        this.attrs[name] = String(value);
      }
    };
    const sandbox = {
      window: {
        localStorage: {
          getItem(key) {
            assert.equal(key, logic.THEME_KEY);
            return storedTheme;
          }
        }
      },
      document: {
        documentElement: {
          getAttribute(name) {
            return Object.prototype.hasOwnProperty.call(attributes, name) ? attributes[name] : null;
          },
          setAttribute(name, value) {
            attributes[name] = String(value);
          }
        },
        getElementById(id) {
          assert.equal(id, 'theme-toggle');
          return toggle;
        }
      },
      console,
      TicketboxTicketLogic: logic
    };
    vm.createContext(sandbox);
    vm.runInContext(headBoot[1], sandbox);
    vm.runInContext(labelScript[1], sandbox);
    return { attributes, toggle };
  }

  const dark = runPreInit('dark');
  assert.equal(dark.attributes['data-theme'], 'dark');
  assert.equal(dark.attributes['data-theme-icon'], 'sun');
  assert.equal(dark.toggle.attrs['aria-label'], 'Light Mode');
  assert.equal(dark.toggle.title, 'Light Mode');
  const light = runPreInit(null);
  assert.equal(light.attributes['data-theme'], 'light');
  assert.equal(light.attributes['data-theme-icon'], 'moon');
  assert.equal(light.toggle.attrs['aria-label'], 'Dark Mode');
  assert.equal(light.toggle.title, 'Dark Mode');
});

test('16px form control font-size applies only to narrow touch devices', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const media = [...index.matchAll(/\n  @media ([^{]+) \{([\s\S]*?)\n  \}/g)]
    .map((match) => ({ condition: match[1].trim(), body: match[2] }));
  const controlRules = media.filter((block) =>
    /\n\s*input,\s*select,\s*textarea\s*\{[^}]*font-size:\s*16px/.test(block.body)
  );
  assert.equal(controlRules.length, 1, 'expected one 16px form control font-size rule');
  assert.match(controlRules[0].condition, /max-width:\s*48rem/);
  assert.match(controlRules[0].condition, /hover:\s*none/);
  assert.match(controlRules[0].condition, /pointer:\s*coarse/);
  const narrowControls = narrowCss(index).match(/\n\s*input,\s*select,\s*textarea\s*\{([^}]*)\}/);
  assert.equal(narrowControls, null, 'narrow width alone must not change desktop control font-size');
  const desktop = desktopCss(index);
  const baseControls = desktop.match(/\n\s*input,\s*select,\s*textarea\s*\{([^}]*)\}/);
  assert.ok(baseControls, 'missing base input, select, textarea rule');
  assert.match(baseControls[1], /font:\s*inherit/);
  assert.equal(/\n\s*input,\s*select,\s*textarea\s*\{[^}]*font-size:\s*16px/.test(desktop), false);
  assert.match(desktop, /body\s*\{[^}]*font-size:\s*14px/);
});

test('dialog hides dialog-level overflow and caps max-height at 90svh with 90vh fallback', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialogRule = index.match(/\n  dialog\s*\{([^}]*)\}/);
  assert.ok(dialogRule, 'missing dialog rule');
  assert.match(dialogRule[1], /overflow:\s*hidden/);
  assert.match(dialogRule[1], /max-height:\s*90vh;\s*max-height:\s*90svh;/);
});

test('dialog body contains overscroll so reaching an end does not scroll the page behind', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const bodyRule = desktopCss(index).match(/(?:^|\n)\s*\.dialog-body\s*\{([^}]*)\}/);
  assert.ok(bodyRule, 'missing .dialog-body rule');
  assert.match(bodyRule[1], /overflow-y:\s*auto/);
  assert.match(bodyRule[1], /overscroll-behavior:\s*contain/);
});

test('scroll-locked html and body suppress overscroll while a dialog is open', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const htmlRule = index.match(/html\.dialog-scroll-locked\s*\{([^}]*)\}/);
  assert.ok(htmlRule, 'missing html.dialog-scroll-locked rule');
  assert.match(htmlRule[1], /overflow:\s*hidden/);
  assert.match(htmlRule[1], /overscroll-behavior:\s*none/);
  const bodyRule = index.match(/html\.dialog-scroll-locked body\s*\{([^}]*)\}/);
  assert.ok(bodyRule, 'missing html.dialog-scroll-locked body rule');
  assert.match(bodyRule[1], /overflow:\s*hidden/);
  assert.match(bodyRule[1], /overscroll-behavior:\s*none/);
});

test('dialog backdrop blur is removed under 48rem and kept on desktop', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const narrow = narrowCss(index);
  const narrowBackdrop = narrow.match(/\n\s*dialog::backdrop\s*\{([^}]*)\}/);
  assert.ok(narrowBackdrop, 'missing narrow dialog::backdrop rule');
  assert.match(narrowBackdrop[1], /-webkit-backdrop-filter:\s*none/);
  assert.match(narrowBackdrop[1], /(?:^|[^-])backdrop-filter:\s*none/);
  const desktop = desktopCss(index);
  const baseBackdrop = desktop.match(/dialog::backdrop\s*\{([^}]*)\}/);
  assert.ok(baseBackdrop, 'missing dialog::backdrop rule');
  assert.match(baseBackdrop[1], /-webkit-backdrop-filter:\s*blur\(8px\)/);
  assert.match(baseBackdrop[1], /(?:^|[^-])backdrop-filter:\s*blur\(8px\)/);
});

function autoGrowTestSandbox() {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const autoGrow = index.match(/function autoGrowTextarea\([^)]*\) \{[\s\S]*?\n  \}/);
  assert.ok(autoGrow, 'missing autoGrowTextarea');
  const sandbox = {};
  vm.runInNewContext(autoGrow[0], sandbox);
  return { index, sandbox };
}

const AUTO_GROW_LAYOUT = { lineHeight: 19.2, padding: 12, border: 2 };

function autoGrowHarness(sandbox, options) {
  const opts = options || {};
  const metrics = opts.layout || AUTO_GROW_LAYOUT;
  const lineHeight = metrics.lineHeight;
  const padding = metrics.padding;
  const border = metrics.border;
  const rows = opts.rows === undefined ? 22 : opts.rows;
  const minHeight = opts.minHeight === undefined ? 0 : opts.minHeight;
  const autoHeight = rows * lineHeight + padding + border;
  let auto = true;
  let explicitHeight = autoHeight;
  let contentHeight = 100;
  let innerTop = 0;
  let outerTop = 0;
  let heightWrites = 0;
  let autoWrites = 0;
  let parentTopWrites = 0;
  let outerTopWrites = 0;
  const height = () => Math.max(auto ? autoHeight : explicitHeight, minHeight);
  const outer = {
    parentElement: null,
    get clientHeight() { return 500; },
    get scrollHeight() { return 278 + height(); }
  };
  Object.defineProperty(outer, 'scrollTop', {
    get() { return outerTop; },
    set(value) {
      outerTopWrites += 1;
      outerTop = Math.max(0, Math.min(value, Math.max(0, outer.scrollHeight - outer.clientHeight)));
    }
  });
  const parent = {
    parentElement: outer,
    get clientHeight() { return 703; },
    get scrollHeight() { return 278 + height(); }
  };
  Object.defineProperty(parent, 'scrollTop', {
    get() { return innerTop; },
    set(value) {
      parentTopWrites += 1;
      innerTop = Math.max(0, Math.min(value, Math.max(0, parent.scrollHeight - parent.clientHeight)));
    }
  });
  function layout() {
    innerTop = Math.min(innerTop, Math.max(0, 278 + height() - 703));
    outerTop = Math.min(outerTop, Math.max(0, 278 + height() - 500));
  }
  const textarea = {
    value: 'a'.repeat(100),
    parentElement: parent,
    style: {
      get height() { return auto ? 'auto' : explicitHeight + 'px'; },
      set height(value) {
        heightWrites += 1;
        if (value === 'auto') {
          auto = true;
          autoWrites += 1;
        } else {
          auto = false;
          explicitHeight = parseFloat(value);
        }
      }
    },
    get offsetHeight() { layout(); return height(); },
    get clientHeight() { layout(); return height() - border; },
    get scrollHeight() { layout(); return Math.max(height() - border, contentHeight); }
  };
  return {
    setContent(length, content) { textarea.value = 'a'.repeat(length); contentHeight = content; },
    run(forceRemeasure) { sandbox.autoGrowTextarea(textarea, forceRemeasure); },
    scrollToBottom() {
      parent.scrollTop = parent.scrollHeight - parent.clientHeight;
      outer.scrollTop = 300;
    },
    resetWrites() { heightWrites = 0; autoWrites = 0; parentTopWrites = 0; outerTopWrites = 0; },
    get heightWrites() { return heightWrites; },
    get autoWrites() { return autoWrites; },
    get parentTopWrites() { return parentTopWrites; },
    get outerTopWrites() { return outerTopWrites; },
    get scrollTop() { return parent.scrollTop; },
    get outerScrollTop() { return outer.scrollTop; },
    get textareaHeight() { return textarea.offsetHeight; }
  };
}

test('auto-grow grows a long description without collapsing the dialog scroll position', () => {
  // Seam: embedded page autoGrowTextarea with fake DOM layout and scroll-container model.
  const { sandbox } = autoGrowTestSandbox();

  const harness = () => autoGrowHarness(sandbox);

  const growing = harness();
  growing.setContent(100, 100);
  growing.run();
  growing.setContent(2000, 981);
  growing.run();
  assert.equal(growing.textareaHeight, 983);
  growing.scrollToBottom();
  assert.equal(growing.scrollTop, 558);
  assert.equal(growing.outerScrollTop, 300);
  growing.resetWrites();
  growing.setContent(2001, 981);
  growing.run();
  assert.equal(growing.textareaHeight, 983, 'growing content keeps the textarea height');
  assert.equal(growing.scrollTop, 558, 'growing content keeps the dialog scroll position');
  assert.equal(growing.outerScrollTop, 300, 'growing content keeps outer scroll positions');
  assert.equal(growing.autoWrites, 0, 'growing content must not collapse the textarea to auto height');
  assert.equal(growing.heightWrites, 0, 'growing content that does not change height writes no height');
  assert.equal(growing.parentTopWrites, 0, 'growing content writes no dialog scroll position');
  assert.equal(growing.outerTopWrites, 0, 'growing content writes no outer scroll position');

  const shrinking = harness();
  shrinking.setContent(100, 100);
  shrinking.run();
  shrinking.setContent(2000, 981);
  shrinking.run();
  shrinking.scrollToBottom();
  shrinking.setContent(1900, 600);
  shrinking.run();
  assert.equal(shrinking.textareaHeight, 602, 'shrinking content shrinks the textarea');
  assert.equal(shrinking.scrollTop, 177, 'shrinking content clamps the dialog scroll instead of jumping to the top');
  assert.equal(shrinking.outerScrollTop, 300, 'shrinking content restores outer scroll positions');

  const remeasured = harness();
  remeasured.setContent(2000, 981);
  remeasured.run(true);
  remeasured.scrollToBottom();
  remeasured.setContent(2000, 600);
  remeasured.run(true);
  assert.equal(remeasured.textareaHeight, 602, 'forced remeasure shrinks same-length content');
  assert.equal(remeasured.scrollTop, 177, 'forced remeasure clamps the dialog scroll instead of jumping to the top');
  assert.equal(remeasured.outerScrollTop, 300, 'forced remeasure restores outer scroll positions');
});

test('Create and Edit short descriptions stay at the 16rem minimum instead of inheriting the multiline rows floor', () => {
  // Seam: embedded page autoGrowTextarea with fake DOM layout.
  const { index, sandbox } = autoGrowTestSandbox();
  const minHeight = 256;
  const expectedHeight = (lines) => Math.max(
    lines * AUTO_GROW_LAYOUT.lineHeight + AUTO_GROW_LAYOUT.padding + AUTO_GROW_LAYOUT.border,
    minHeight
  );
  function rowsFor(id) {
    const tag = index.match(new RegExp('<textarea[^>]*id="' + id + '"[^>]*>'));
    assert.ok(tag, 'missing ' + id);
    const rows = tag[0].match(/\brows="(\d+)"/);
    assert.ok(rows, 'missing rows on ' + id);
    return Number(rows[1]);
  }
  function measure(rows, lines) {
    const harness = autoGrowHarness(sandbox, {
      layout: AUTO_GROW_LAYOUT,
      rows: rows,
      minHeight: minHeight
    });
    harness.setContent(lines * 40, lines * AUTO_GROW_LAYOUT.lineHeight + AUTO_GROW_LAYOUT.padding);
    harness.run(true);
    return harness.textareaHeight;
  }
  const descriptions = [
    ['Create', rowsFor('f-description')],
    ['Edit', rowsFor('t-edit-description')]
  ];
  descriptions.forEach(([label, rows]) => {
    assert.equal(rows, 1, label + ' description rows must not raise the short-text floor above 16rem');
    [0, 1, 6, 30].forEach((lines) => {
      assert.equal(
        measure(rows, lines),
        expectedHeight(lines),
        label + ' ' + lines + '-line description height'
      );
    });
  });
});

test('window resize auto-grow skips height-only resizes and recalculates only when viewport width changes', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = index.match(/var lastAutoGrowWidth = window\.innerWidth;\s*function autoGrowOpenDescriptions\(\) \{[\s\S]*?\n  \}/);
  assert.ok(source, 'missing width-guarded autoGrowOpenDescriptions');
  const calls = [];
  const sandbox = {
    window: { innerWidth: 390 },
    byId: function () { return { open: true }; },
    autoGrowDescription: function (id) { calls.push(id); }
  };
  vm.runInNewContext(source[0], sandbox);
  sandbox.autoGrowOpenDescriptions();
  assert.deepEqual(calls, [], 'resize at unchanged width must not recalculate');
  sandbox.window.innerWidth = 844;
  sandbox.autoGrowOpenDescriptions();
  assert.deepEqual(calls, ['f-description', 'v-description', 't-edit-description']);
  sandbox.autoGrowOpenDescriptions();
  assert.deepEqual(calls, ['f-description', 'v-description', 't-edit-description'], 'height-only resize after a width change must not recalculate');
  sandbox.window.innerWidth = 390;
  sandbox.autoGrowOpenDescriptions();
  assert.deepEqual(calls, [
    'f-description', 'v-description', 't-edit-description',
    'f-description', 'v-description', 't-edit-description'
  ]);
});

test('narrow Agent Chat dialog is full-screen edge-to-edge with 100dvh fallback and no height cap', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const geometry = narrowRules(index).find((rule) =>
    rule.selectors.includes('#agent-chat-dialog') && /width:\s*100vw/.test(rule.body)
  );
  assert.ok(geometry, 'missing narrow full-screen #agent-chat-dialog geometry rule');
  assertFullScreenGeometry(geometry.body, '#agent-chat-dialog');
});

test('narrow full-screen selector list covers ticket dialogs and their modes but not compact dialogs, while desktop keeps its widths and rounded corners', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const geometry = narrowRules(index).find((rule) =>
    rule.selectors.includes('#agent-chat-dialog') && /width:\s*100vw/.test(rule.body)
  );
  assert.ok(geometry, 'missing narrow full-screen dialog geometry rule');
  FULL_SCREEN_DIALOG_SELECTORS.forEach((selector) => {
    assert.ok(geometry.selectors.includes(selector), 'full-screen selector list missing ' + selector);
  });
  [
    '#confirm-dialog',
    '#home-option-dialog',
    '#image-preview-dialog',
    '#new-picker-dialog'
  ].forEach((selector) => {
    assert.equal(geometry.selectors.includes(selector), false, 'full-screen selector list must not include ' + selector);
  });
  geometry.selectors.forEach((selector) => {
    assert.ok(FULL_SCREEN_DIALOG_SELECTORS.includes(selector), 'unexpected full-screen selector ' + selector);
  });

  const desktop = desktopCss(index);
  assert.match(desktop, /\n  dialog\s*\{[^}]*border-radius:\s*10px/);
  assert.match(desktop, /#create-dialog\s*\{\s*width:\s*min\(46rem,\s*94vw\);\s*\}/);
  assert.match(desktop, /#view-dialog\s*\{\s*width:\s*min\(56rem,\s*94vw\);\s*\}/);
  assert.match(desktop, /#view-dialog\.t-comments\s*\{\s*width:\s*min\(72rem,\s*94vw\);\s*\}/);
  assert.match(desktop, /#edit-dialog\s*\{[^}]*--dialog-width:\s*min\(56rem,\s*94vw\);[^}]*width:\s*var\(--dialog-width\);/);
  assert.match(desktop, /#edit-dialog\.t-diff-on\s*\{\s*--dialog-width:\s*min\(78rem,\s*94vw\);\s*\}/);
  assert.match(desktop, /#edit-dialog\.t-review\s*\{\s*--dialog-width:\s*min\(64rem,\s*94vw\);\s*\}/);
  assert.match(desktop, /#agent-chat-dialog\s*\{\s*width:\s*min\(64rem,\s*94vw\);\s*\}/);
});

test('narrow full-screen ticket dialogs keep fixed chrome, scroll their body, add safe-area padding with zero fallbacks and keep the viewport meta unchanged', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const has = (rule, selector) => rule.selectors.includes(selector);

  ['#create-dialog', '#view-dialog', '#edit-dialog'].forEach((dialog) => {
    const geometry = rules.find((rule) =>
      rule.selectors.includes(dialog) && /width:\s*100vw/.test(rule.body)
    );
    assert.ok(geometry, 'missing narrow full-screen geometry for ' + dialog);
    assertFullScreenGeometry(geometry.body, dialog);
    const chrome = rules.find((rule) =>
      has(rule, dialog + ' .dialog-header') &&
      has(rule, dialog + ' .dialog-footer') &&
      /flex:\s*0 0 auto/.test(rule.body)
    );
    assert.ok(chrome, 'missing fixed header/footer rule for ' + dialog);
    const body = rules.find((rule) =>
      has(rule, dialog + ' .dialog-body') &&
      /flex:\s*1 1 auto/.test(rule.body) &&
      /min-height:\s*0/.test(rule.body) &&
      /min-width:\s*0/.test(rule.body) &&
      /overflow-y:\s*auto/.test(rule.body)
    );
    assert.ok(body, 'missing scrolling body rule for ' + dialog);
  });
  const createForm = rules.find((rule) =>
    has(rule, '#create-dialog form') &&
    /flex:\s*1 1 auto/.test(rule.body) &&
    /min-height:\s*0/.test(rule.body)
  );
  assert.ok(createForm, 'missing full-height #create-dialog form rule');

  ['#agent-chat-dialog', '#create-dialog', '#view-dialog', '#edit-dialog'].forEach((dialog) => {
    const header = rules.find((rule) =>
      has(rule, dialog + ' .dialog-header') &&
      /env\(safe-area-inset-top,\s*0px\)/.test(rule.body)
    );
    assert.ok(header, 'missing safe-area header padding for ' + dialog);
    const body = rules.find((rule) =>
      has(rule, dialog + ' .dialog-body') &&
      /env\(safe-area-inset-left,\s*0px\)/.test(rule.body) &&
      /env\(safe-area-inset-right,\s*0px\)/.test(rule.body)
    );
    assert.ok(body, 'missing safe-area body padding for ' + dialog);
    const footer = rules.find((rule) =>
      has(rule, dialog + ' .dialog-footer') &&
      /env\(safe-area-inset-bottom,\s*0px\)/.test(rule.body)
    );
    assert.ok(footer, 'missing safe-area footer padding for ' + dialog);
  });
  rules.forEach((rule) => {
    const envs = rule.body.match(/env\([^)]*\)/g) || [];
    if (envs.length) {
      rule.selectors.forEach((selector) => {
        assert.match(
          selector,
          /^(?:#(?:agent-chat-dialog|create-dialog|view-dialog|edit-dialog) \.dialog-(?:header|body|footer)|#bulk-spawn-dock|html\.narrow-list-mode #tickets-view)$/,
          'safe-area spacing must target a full-screen dialog chrome or the fixed bottom dock: ' + selector
        );
      });
    }
    envs.forEach((value) => assert.match(value, /env\(safe-area-inset-(?:top|right|bottom|left),\s*0px\)/));
  });

  assert.match(index, /<meta name="viewport" content="width=device-width, initial-scale=1">/);
  assert.equal((index.match(/<meta\b[^>]*name="viewport"[^>]*>/g) || []).length, 1);
  assert.equal(index.includes('viewport-fit=cover'), false);
});

test('narrow mobile layout disables double-tap zoom with touch-action manipulation on html and body while keeping pinch zoom and viewport meta unchanged', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  ['html', 'body'].forEach((selector) => {
    const rule = rules.find((candidate) =>
      candidate.selectors.includes(selector) && /touch-action:\s*manipulation/.test(candidate.body)
    );
    assert.ok(rule, 'narrow ' + selector + ' must set touch-action: manipulation');
    assert.equal(
      /touch-action:\s*(?:none|pan-x|pan-y|pinch-zoom)\b/.test(rule.body),
      false,
      'touch-action manipulation must keep pan and pinch zoom for ' + selector
    );
  });
  assert.equal(/touch-action/.test(desktopCss(index)), false, 'desktop must keep default touch behavior');
  assert.match(index, /<meta name="viewport" content="width=device-width, initial-scale=1">/);
  assert.equal((index.match(/<meta\b[^>]*name="viewport"[^>]*>/g) || []).length, 1);
  assert.equal(/maximum-scale|user-scalable/.test(index), false, 'mobile zoom must not disable pinch zoom');
});

test('pending Question Form base styles enlarge the field title, separate adjacent groups with a divider and widen option spacing while settled cards stay compact', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const desktop = desktopCss(index);
  assert.equal(
    narrowCss(index).includes('.agent-chat-form-card .agent-chat-form-field-label'),
    false,
    'pending Question Form rules must live outside the narrow media query'
  );
  const gapOf = (ruleBody) => {
    const match = ruleBody.match(/(?:row-|column-)?gap:\s*(\d+)px/);
    assert.ok(match, 'missing px gap in rule: ' + ruleBody);
    return Number(match[1]);
  };

  const baseFields = desktop.match(/\n\s*\.agent-chat-form-fields\s*\{([^}]*)\}/);
  assert.ok(baseFields, 'missing base .agent-chat-form-fields rule');
  const pendingFields = desktop.match(/\n\s*\.agent-chat-form-card \.agent-chat-form-fields\s*\{([^}]*)\}/);
  assert.ok(pendingFields, 'missing pending .agent-chat-form-card .agent-chat-form-fields rule');
  assert.ok(gapOf(pendingFields[1]) > gapOf(baseFields[1]), 'pending question group gap must exceed the base gap');

  const baseField = desktop.match(/\n\s*\.agent-chat-form-field\s*\{([^}]*)\}/);
  assert.ok(baseField, 'missing base .agent-chat-form-field rule');
  const pendingField = desktop.match(/\n\s*\.agent-chat-form-card \.agent-chat-form-field\s*\{([^}]*)\}/);
  assert.ok(pendingField, 'missing pending .agent-chat-form-card .agent-chat-form-field rule');
  assert.ok(gapOf(pendingField[1]) >= 8, 'pending title/prompt to options gap must be at least 8px');
  assert.ok(gapOf(pendingField[1]) > gapOf(baseField[1]), 'pending title/prompt to options gap must exceed the base gap');
  assert.equal(/border-top/.test(pendingField[1]), false, 'pending field must not add a divider above the first group');

  const divider = desktop.match(/\n\s*\.agent-chat-form-card \.agent-chat-form-field \+ \.agent-chat-form-field\s*\{([^}]*)\}/);
  assert.ok(divider, 'missing divider rule between adjacent pending question groups');
  assert.match(divider[1], /padding-top:\s*\d+px/);
  assert.match(divider[1], /border-top:\s*1px solid var\(--border-soft\)/);

  const pendingTitle = desktop.match(/\n\s*\.agent-chat-form-card \.agent-chat-form-field-label\s*\{([^}]*)\}/);
  assert.ok(pendingTitle, 'missing pending question field title rule');
  assert.match(pendingTitle[1], /font-size:\s*15px/);
  assert.match(pendingTitle[1], /font-weight:\s*700/);

  const baseOptions = desktop.match(/\n\s*\.agent-chat-form-options\s*\{([^}]*)\}/);
  assert.ok(baseOptions, 'missing base .agent-chat-form-options rule');
  const pendingOptions = desktop.match(/\n\s*\.agent-chat-form-card \.agent-chat-form-options\s*\{([^}]*)\}/);
  assert.ok(pendingOptions, 'missing pending .agent-chat-form-card .agent-chat-form-options rule');
  assert.ok(gapOf(pendingOptions[1]) >= 8, 'pending option row gap must be at least 8px');
  assert.ok(gapOf(pendingOptions[1]) > gapOf(baseOptions[1]), 'pending option row gap must exceed the base gap');

  const baseTitle = desktop.match(/\n\s*\.agent-chat-form-field-label\s*\{([^}]*)\}/);
  assert.ok(baseTitle, 'missing shared .agent-chat-form-field-label rule');
  assert.match(baseTitle[1], /font-size:\s*13px/);
  assert.match(baseTitle[1], /font-weight:\s*600/);
  const baseDescription = desktop.match(/\n\s*\.agent-chat-form-field-description\s*\{([^}]*)\}/);
  assert.ok(baseDescription, 'missing shared .agent-chat-form-field-description rule');
  assert.match(baseDescription[1], /color:\s*var\(--text-muted\)/);
  assert.match(baseDescription[1], /font-size:\s*12px/);
  const settledQuestion = desktop.match(/\n\s*\.agent-chat-settled-question\s*\{([^}]*)\}/);
  assert.ok(settledQuestion, 'missing .agent-chat-settled-question rule');
  assert.match(settledQuestion[1], /gap:\s*2px/);
  const optionRule = desktop.match(/\n\s*\.agent-chat-form-option\s*\{([^}]*)\}/);
  assert.ok(optionRule, 'missing .agent-chat-form-option rule');
  assert.match(optionRule[1], /font-size:\s*13px/);
  assert.equal(/\.agent-chat-settled-(?:forms?|question)\s+\.agent-chat-form-field/.test(desktop), false);
});

test('narrow Agent Chat message list drops the competing viewport max-height cap and fills the dialog body as the scroll region', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const narrow = narrowCss(index);
  const rule = narrow.match(/\n\s*\.agent-chat-messages\s*\{([^}]*)\}/);
  assert.ok(rule, 'missing narrow .agent-chat-messages rule');
  assert.match(rule[1], /flex:\s*1 1 auto/);
  assert.match(rule[1], /min-height:\s*0/);
  assert.match(rule[1], /max-height:\s*none/);
  assert.equal(
    /\.agent-chat-messages\s*\{[^}]*max-height:\s*[\d.]+(?:vh|svh)/.test(narrow),
    false,
    'narrow message list must not cap height with a viewport-height maximum'
  );
});

test('narrow Agent Chat message list clips horizontal overflow while preserving vertical scrolling', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const messages = rules.find((rule) => rule.selectors.includes('.agent-chat-messages'));
  assert.ok(messages, 'missing narrow .agent-chat-messages rule');
  assert.match(messages.body, /overflow-x:\s*hidden/, 'narrow message list must clip horizontal overflow with hidden fallback');
  assert.match(messages.body, /overflow-x:\s*clip/, 'narrow message list must clip horizontal overflow');
  assert.match(messages.body, /overflow-y:\s*auto/, 'narrow message list must keep vertical scrolling');
});

test('narrow Agent Chat dialog body wraps long unbroken tokens and clips horizontal overflow', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const body = rules.find((rule) =>
    rule.selectors.includes('#agent-chat-dialog .dialog-body') &&
    /overflow:\s*hidden/.test(rule.body)
  );
  assert.ok(body, 'missing narrow Agent Chat dialog-body rule');
  assert.match(body.body, /overflow-wrap:\s*anywhere/, 'narrow Agent Chat dialog body must wrap long unbroken tokens');
  assert.match(body.body, /overflow:\s*hidden;\s*overflow:\s*clip/, 'narrow Agent Chat dialog body must clip both axes with the overflow shorthand');
  assert.equal(
    /overflow-x:/.test(body.body),
    false,
    'narrow Agent Chat dialog body must not duplicate horizontal overflow declarations'
  );
  assert.equal(/#agent-chat-dialog \.dialog-body/.test(desktopCss(index)), false, 'desktop Agent Chat dialog body must stay unchanged');
});

test('narrow Agent Chat question, settled form and compaction card text wraps and flex children can shrink', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const selectors = [
    '#agent-chat-dialog .dialog-body > *',
    '#agent-chat-dialog .agent-chat-message',
    '#agent-chat-dialog .agent-chat-message-images',
    '#agent-chat-dialog .agent-chat-role',
    '#agent-chat-dialog .agent-chat-form-card',
    '#agent-chat-dialog .agent-chat-settled-form',
    '#agent-chat-dialog .agent-chat-compaction-card',
    '#agent-chat-dialog .agent-chat-form-header',
    '#agent-chat-dialog .agent-chat-form-pager',
    '#agent-chat-dialog .agent-chat-form-pager-button',
    '#agent-chat-dialog .agent-chat-form-pager-counter',
    '#agent-chat-dialog .agent-chat-form-title',
    '#agent-chat-dialog .agent-chat-compaction-title',
    '#agent-chat-dialog .agent-chat-form-status',
    '#agent-chat-dialog .agent-chat-form-description',
    '#agent-chat-dialog .agent-chat-form-fields',
    '#agent-chat-dialog .agent-chat-form-field',
    '#agent-chat-dialog .agent-chat-form-field-label',
    '#agent-chat-dialog .agent-chat-form-field-description',
    '#agent-chat-dialog .agent-chat-form-options',
    '#agent-chat-dialog .agent-chat-form-option',
    '#agent-chat-dialog .agent-chat-form-option-text',
    '#agent-chat-dialog .agent-chat-form-option-description',
    '#agent-chat-dialog .agent-chat-form-option-custom-label',
    '#agent-chat-dialog .agent-chat-settled-question',
    '#agent-chat-dialog .agent-chat-settled-answer',
    '#agent-chat-dialog .agent-chat-form-external',
    '#agent-chat-dialog .agent-chat-form-link',
    '#agent-chat-dialog .agent-chat-form-actions',
    '#agent-chat-dialog .agent-chat-form-error',
    '#agent-chat-dialog .agent-chat-form-field-error'
  ];
  const guard = rules.find((rule) =>
    rule.selectors.includes('#agent-chat-dialog .dialog-body > *') &&
    rule.selectors.includes('#agent-chat-dialog .agent-chat-form-card')
  );
  assert.ok(guard, 'missing narrow Agent Chat guard rule');
  assert.deepEqual(
    [...guard.selectors].sort(),
    [...selectors].sort(),
    'narrow Agent Chat guard rule selectors must match the expected set'
  );
  assert.match(guard.body, /min-width:\s*0/, 'narrow Agent Chat guard must shrink within the dialog width');
  assert.match(guard.body, /max-width:\s*100%/, 'narrow Agent Chat guard must not exceed the dialog width');
  assert.equal(
    /overflow-wrap:/.test(guard.body),
    false,
    'narrow Agent Chat guard must inherit prose wrapping from the dialog body'
  );
  const dialogBody = rules.find((rule) =>
    rule.selectors.includes('#agent-chat-dialog .dialog-body') &&
    /overflow:\s*hidden/.test(rule.body)
  );
  assert.ok(dialogBody, 'missing narrow Agent Chat dialog-body rule');
  assert.match(dialogBody.body, /overflow-wrap:\s*anywhere/, 'prose wrapping must inherit from the dialog body');
  assert.equal(
    /#agent-chat-dialog \.agent-chat-(?:message|form-card|settled-form|compaction-card)\b/.test(desktopCss(index)),
    false,
    'desktop card wrapping must stay unchanged'
  );
});

test('narrow Agent Chat preformatted code blocks and tables keep internal horizontal scrolling and prose wrapping does not clip them', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const desktop = desktopCss(index);
  assert.match(desktop, /\.agent-chat-markdown pre\s*\{[^}]*overflow-x:\s*auto/);
  assert.match(desktop, /\.agent-chat-markdown table\s*\{[^}]*overflow-x:\s*auto/);
  const rules = narrowRules(index);
  ['#agent-chat-dialog .agent-chat-markdown pre', '#agent-chat-dialog .agent-chat-markdown table'].forEach((selector) => {
    const body = rules
      .filter((rule) => rule.selectors.includes(selector))
      .map((rule) => rule.body)
      .join('\n');
    assert.ok(body, 'missing narrow rule for ' + selector);
    assert.match(body, /overflow-x:\s*auto/, selector + ' must keep internal horizontal scrolling');
    assert.match(body, /overflow-wrap:\s*normal/, selector + ' must not inherit prose wrapping');
    assert.equal(/overflow-x:\s*(?:hidden|clip)/.test(body), false, selector + ' must not clip its horizontal scroll');
  });
  const guard = rules.find((rule) => rule.selectors.includes('#agent-chat-dialog .agent-chat-form-card'));
  assert.ok(guard, 'missing narrow Agent Chat guard rule');
  guard.selectors.forEach((selector) => {
    assert.equal(/(?:^|\s)(?:pre|table)(?:$|\s)/.test(selector), false, 'prose wrapping must not target ' + selector);
  });
});

test('narrow Agent Chat dialog pins header, footer and composer while only the message list scrolls', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const narrow = narrowCss(index);
  const chrome = narrow.match(/#agent-chat-dialog \.dialog-header,\s*#agent-chat-dialog \.dialog-footer\s*\{([^}]*)\}/);
  assert.ok(chrome, 'missing narrow Agent Chat header/footer flex rule');
  assert.match(chrome[1], /flex:\s*0 0 auto/);
  const body = narrow.match(/#agent-chat-dialog \.dialog-body\s*\{([^}]*)\}/);
  assert.ok(body, 'missing narrow Agent Chat dialog-body rule');
  assert.match(body[1], /flex:\s*1 1 auto/);
  assert.match(body[1], /min-height:\s*0/);
  assert.match(body[1], /overflow:\s*hidden;\s*overflow:\s*clip/);
  assert.equal(/overflow-y:\s*auto/.test(body[1]), false, 'narrow Agent Chat body must not scroll');
  const composer = narrow.match(/#agent-chat-dialog \.agent-chat-composer\s*\{([^}]*)\}/);
  assert.ok(composer, 'missing narrow Agent Chat composer flex rule');
  assert.match(composer[1], /flex:\s*0 0 auto/);
  const messages = narrow.match(/\n\s*\.agent-chat-messages\s*\{([^}]*)\}/);
  assert.ok(messages, 'missing narrow .agent-chat-messages rule');
  assert.match(messages[1], /overflow-y:\s*auto/);
});

test('narrow Agent Chat header places the status pill beside the heading and ellipses the session title on the second row', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const narrow = narrowCss(index);
  const header = narrow.match(/#agent-chat-dialog \.dialog-header\s*\{([^}]*)\}/);
  assert.ok(header, 'missing narrow Agent Chat header layout rule');
  assert.match(header[1], /flex-wrap:\s*wrap/);
  const heading = narrow.match(/#agent-chat-dialog \.dialog-header h2\s*\{([^}]*)\}/);
  assert.ok(heading, 'missing narrow Agent Chat heading rule');
  assert.match(heading[1], /flex:\s*0 0 auto/);
  const action = narrow.match(/#agent-chat-dialog #agent-chat-close-tmux\s*\{([^}]*)\}/);
  assert.equal(action, null, 'narrow Agent Chat must not style a dialog-header Close Tmux control');
  const session = narrow.match(/#agent-chat-dialog #agent-chat-session\s*\{([^}]*)\}/);
  assert.ok(session, 'missing narrow Agent Chat session rule');
  assert.match(session[1], /order:\s*2/);
  assert.match(session[1], /flex:\s*0 0 100%/);
  assert.match(session[1], /min-width:\s*0/);
  assert.match(session[1], /overflow:\s*hidden/);
  assert.match(session[1], /text-overflow:\s*ellipsis/);
  assert.match(session[1], /white-space:\s*nowrap/);
  const status = narrow.match(/#agent-chat-dialog #agent-chat-status\s*\{([^}]*)\}/);
  assert.ok(status, 'missing narrow Agent Chat status rule');
  assert.match(status[1], /order:\s*1/);
  assert.match(status[1], /flex:\s*0 0 auto/);
  assert.match(status[1], /min-width:\s*0/);
  const pill = narrow.match(/#agent-chat-dialog #agent-chat-status \.session-pill\s*\{([^}]*)\}/);
  assert.ok(pill, 'missing narrow Agent Chat status pill rule');
  assert.match(pill[1], /max-width:\s*100%/);
});

test('embedded Agent Chat header pins a hidden neutral Subagent count badge after the status pill in desktop and narrow layouts', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  assert.match(
    dialog[1],
    /<header class="dialog-header">[\s\S]*?<h2>Agent Chat<\/h2>\s*<span id="agent-chat-home" class="narrow-home" hidden><\/span>\s*<span id="agent-chat-session"><\/span>\s*<span id="agent-chat-status"><\/span>\s*<span id="agent-chat-subagent-count" class="agent-chat-subagent-badge" role="img" hidden><\/span>/
  );

  const badgeRule = index.match(/\.agent-chat-subagent-badge\s*\{([^}]*)\}/);
  assert.ok(badgeRule, 'missing .agent-chat-subagent-badge CSS rule');
  assert.match(badgeRule[1], /display:\s*inline-flex/);
  assert.match(badgeRule[1], /flex:\s*0 0 auto/);
  assert.match(badgeRule[1], /border-radius:\s*999px/);
  assert.match(badgeRule[1], /border:\s*1px solid var\(--status-gray-border\)/);
  assert.match(badgeRule[1], /background:\s*var\(--status-gray-bg\)/);
  assert.match(badgeRule[1], /color:\s*var\(--status-gray-text\)/);
  assert.equal(/danger|status-red|session-tone-error/i.test(badgeRule[1]), false, 'Subagent badge must use neutral styling, not unread or error tones');
  assert.match(index, /\[hidden\]\s*\{\s*display:\s*none\s*!important;\s*\}/);

  const desktop = desktopCss(index);
  const desktopHeader = desktop.match(/\n\s*\.dialog-header\s*\{([^}]*)\}/);
  assert.ok(desktopHeader, 'missing desktop dialog-header rule');
  assert.match(desktopHeader[1], /display:\s*flex/);
  assert.match(desktopHeader[1], /align-items:\s*center/);
  assert.equal(/flex-wrap/.test(desktopHeader[1]), false, 'desktop Agent Chat header must stay single row');
  assert.equal(/#agent-chat-dialog \.dialog-header\s*\{/.test(desktop), false, 'desktop Agent Chat header must keep the shared single-row rule');

  const narrow = narrowCss(index);
  const narrowHeading = narrow.match(/#agent-chat-dialog \.dialog-header h2\s*\{([^}]*)\}/);
  assert.ok(narrowHeading, 'missing narrow Agent Chat heading rule');
  assert.match(narrowHeading[1], /flex:\s*0 0 auto/);
  const narrowStatus = narrow.match(/#agent-chat-dialog #agent-chat-status\s*\{([^}]*)\}/);
  assert.ok(narrowStatus, 'missing narrow Agent Chat status rule');
  assert.match(narrowStatus[1], /order:\s*1/);
  const narrowBadge = narrow.match(/#agent-chat-dialog #agent-chat-subagent-count\s*\{([^}]*)\}/);
  assert.ok(narrowBadge, 'missing narrow Agent Chat Subagent badge rule');
  assert.match(narrowBadge[1], /order:\s*1/);
  assert.match(narrowBadge[1], /flex:\s*0 0 auto/);
  assert.match(narrowBadge[1], /min-width:\s*0/);
  const narrowSession = narrow.match(/#agent-chat-dialog #agent-chat-session\s*\{([^}]*)\}/);
  assert.ok(narrowSession, 'missing narrow Agent Chat session rule');
  assert.match(narrowSession[1], /order:\s*2/);
  assert.match(narrowSession[1], /flex:\s*0 0 100%/);
  assert.match(narrowSession[1], /text-overflow:\s*ellipsis/);
  assert.match(narrowSession[1], /white-space:\s*nowrap/);
});

test('narrow Agent Chat keeps long messages and code inside the dialog width and leaves desktop layout unchanged', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const narrow = narrowCss(index);
  const body = narrow.match(/#agent-chat-dialog \.dialog-body\s*\{([^}]*)\}/);
  assert.ok(body, 'missing narrow Agent Chat dialog-body rule');
  assert.match(body[1], /min-width:\s*0/);
  const messages = narrow.match(/\n\s*\.agent-chat-messages\s*\{([^}]*)\}/);
  assert.ok(messages, 'missing narrow .agent-chat-messages rule');
  assert.match(messages[1], /min-width:\s*0/);
  const composer = narrow.match(/#agent-chat-dialog \.agent-chat-composer\s*\{([^}]*)\}/);
  assert.ok(composer, 'missing narrow Agent Chat composer rule');
  assert.match(composer[1], /min-width:\s*0/);
  assert.match(index, /\.agent-chat-bubble\s*\{[^}]*overflow-wrap:\s*anywhere/);
  assert.match(index, /\.agent-chat-bubble\s*\{[^}]*min-width:\s*0/);
  assert.match(index, /\.agent-chat-markdown\s*\{[^}]*overflow-wrap:\s*anywhere/);
  assert.match(index, /\.agent-chat-markdown pre\s*\{[^}]*overflow-x:\s*auto/);
  assert.match(index, /\.agent-chat-markdown table\s*\{[^}]*overflow-x:\s*auto/);
  const desktop = desktopCss(index);
  assert.match(desktop, /#agent-chat-dialog\s*\{\s*width:\s*min\(64rem,\s*94vw\);\s*\}/);
  assert.match(desktop, /\.agent-chat-messages\s*\{[^}]*min-height:\s*12rem;[^}]*max-height:\s*55vh;/);
  assert.equal(/#agent-chat-dialog \.dialog-body/.test(desktop), false);
  assert.match(desktop, /\.dialog-header\s*\{[^}]*display:\s*flex[^}]*align-items:\s*center/);
  assert.match(desktop, /#agent-chat-session\s*\{[^}]*overflow-wrap:\s*anywhere/);
  assert.match(desktop, /#agent-chat-status\s*\{[^}]*margin-left:\s*auto;[^}]*flex-shrink:\s*0;[^}]*\}/);
  assert.equal(/#agent-chat-dialog \.dialog-header\s*\{/.test(desktop), false, 'desktop Agent Chat header must keep the shared header rule');
  assert.equal(/#agent-chat-dialog #agent-chat-session\s*\{/.test(desktop), false, 'desktop Agent Chat session must keep the shared session rule');
  assert.equal(/#agent-chat-dialog #agent-chat-status\s*\{/.test(desktop), false, 'desktop Agent Chat status must keep the shared status rule');
});

test('embedded Agent Chat header shows the Subagent badge from server entries, updates on entry and list refresh and hides when non-positive or non-running', async () => {
  const indexSource = fs.readFileSync(
    path.join(__dirname, '..', 'internal/static/static/index.htm'),
    'utf8'
  );
  let listData = {
    page: 1,
    size: 10,
    total: 1,
    chats: [{ sessionId: 'ses_a', sessionName: 'Chat A', running: true, runningSubagentCount: 2 }]
  };
  const entryRequests = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: listData,
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve(listData);
      }
      const deferred = deferredPromise();
      entryRequests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  const badge = harness.badge;
  const settle = () => new Promise((resolve) => setImmediate(resolve));

  harness.sandbox.openAgentChat('ses_a');
  assert.equal(badge.hidden, false);
  assert.equal(badge.textContent, '2');
  assert.equal(badge.title, '2 subagents running');
  assert.equal(badge.getAttribute('aria-label'), '2 subagents running');

  entryRequests[0].resolve({ chat: { sessionId: 'ses_a', running: true, runningSubagentCount: 1 } });
  await settle();
  assert.equal(badge.hidden, false);
  assert.equal(badge.textContent, '1');
  assert.equal(badge.title, '1 subagent running');
  assert.equal(badge.getAttribute('aria-label'), '1 subagent running');

  listData = {
    page: 1,
    size: 10,
    total: 1,
    chats: [{ sessionId: 'ses_a', sessionName: 'Chat A', running: true, runningSubagentCount: 3 }]
  };
  await harness.sandbox.loadAgentChats(true, 1);
  assert.equal(badge.hidden, false);
  assert.equal(badge.textContent, '1', 'matching opened entry must take precedence over a stale list row');
  assert.equal(badge.title, '1 subagent running');

  const refreshed = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  entryRequests[1].resolve({ chat: { sessionId: 'ses_a', running: true, runningSubagentCount: 3 } });
  await refreshed;
  assert.equal(badge.hidden, false);
  assert.equal(badge.textContent, '3');
  assert.equal(badge.title, '3 subagents running');

  const cleared = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  entryRequests[2].resolve({ chat: { sessionId: 'ses_a', running: true, runningSubagentCount: 0 } });
  await cleared;
  assert.equal(badge.hidden, true, 'zero count must hide the badge');
  assert.equal(badge.textContent, '');
  assert.equal(badge.title, '');
  assert.equal(badge.getAttribute('aria-label'), '');

  const fallback = makeAgentChatOpenHarness(indexSource, {
    agentChats: listData,
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve(listData);
      }
      return new Promise(() => {});
    }
  });
  fallback.sandbox.openAgentChat('ses_a');
  assert.equal(fallback.badge.hidden, false);
  assert.equal(fallback.badge.textContent, '3', 'list row count is used when no opened entry exists');
  listData = {
    page: 1,
    size: 10,
    total: 1,
    chats: [{ sessionId: 'ses_a', sessionName: 'Chat A', running: false, runningSubagentCount: 4 }]
  };
  await fallback.sandbox.loadAgentChats(true, 1);
  assert.equal(fallback.badge.hidden, true, 'non-running chat must hide the badge');
  assert.equal(fallback.badge.textContent, '');
  assert.equal(fallback.badge.title, '');
  assert.equal(fallback.badge.getAttribute('aria-label'), '');

  const requests = [];
  const offPage = makeAgentChatOpenHarness(indexSource, {
    agentChats: { page: 1, size: 10, total: 0, chats: [] },
    requestData(url) {
      const deferred = deferredPromise();
      requests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  offPage.sandbox.openAgentChat('ses_off');
  assert.equal(offPage.badge.hidden, true);
  requests[0].resolve({ chat: { sessionId: 'ses_off', running: true, runningSubagentCount: 1 } });
  await settle();
  assert.equal(offPage.badge.hidden, false);
  assert.equal(offPage.badge.textContent, '1');
  assert.equal(offPage.badge.title, '1 subagent running');
  assert.equal(offPage.badge.getAttribute('aria-label'), '1 subagent running');

  const offPageCleared = offPage.sandbox.loadOpenedAgentChatEntry('ses_off');
  requests[1].resolve({ chat: { sessionId: 'ses_off', running: true, runningSubagentCount: 0 } });
  await offPageCleared;
  assert.equal(offPage.badge.hidden, true, 'zero count must hide the badge');
  assert.equal(offPage.badge.textContent, '');
  assert.equal(offPage.badge.title, '');
  assert.equal(offPage.badge.getAttribute('aria-label'), '');
});

test('Agent Chat aligns User messages right at 85% and Assistant messages left at 95%', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const desktop = desktopCss(index);
  const bubble = desktop.match(/\n\s*\.agent-chat-bubble\s*\{([^}]*)\}/);
  assert.ok(bubble, 'missing .agent-chat-bubble rule');
  assert.match(bubble[1], /max-width:\s*95%/);
  assert.match(bubble[1], /align-self:\s*flex-start/);
  const userBubble = desktop.match(/\n\s*\.agent-chat-message\.user \.agent-chat-bubble\s*\{([^}]*)\}/);
  assert.ok(userBubble, 'missing .agent-chat-message.user .agent-chat-bubble rule');
  assert.match(userBubble[1], /max-width:\s*85%/);
  assert.match(userBubble[1], /align-self:\s*flex-end/);
  const userRole = desktop.match(/\n\s*\.agent-chat-message\.user \.agent-chat-role\s*\{([^}]*)\}/);
  assert.ok(userRole, 'missing .agent-chat-message.user .agent-chat-role rule');
  assert.match(userRole[1], /align-self:\s*flex-end/);
  const assistantRole = desktop.match(/\n\s*\.agent-chat-message\.assistant \.agent-chat-role\s*\{([^}]*)\}/);
  assert.ok(assistantRole, 'missing .agent-chat-message.assistant .agent-chat-role rule');
  assert.match(assistantRole[1], /align-self:\s*flex-start/);
  const narrow = narrowRules(index);
  narrow.forEach((rule) => {
    const targetsMessageChrome = rule.selectors.some((selector) =>
      /\.agent-chat-(?:message\.(?:user|assistant)|role|bubble)\b/.test(selector)
    );
    if (targetsMessageChrome) {
      assert.equal(
        /(?:align-self|align-items|justify-content|text-align|margin-(?:left|right))\s*:/.test(rule.body),
        false,
        'narrow screens must not override message role, label or bubble alignment'
      );
    }
  });
});

test('ticket table row status pill is icon-only with full status in tooltip and accessible label', () => {
  const base = { id: 't1', title: 'Title', status: 'followed', home: 'ticketbox', updatedAt: 1700000000000 };
  const attachment = {
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'win',
    running: true,
    sessionStatus: 'waiting',
    sessionStatusLabel: 'Waiting'
  };
  const status = logic.ticketTableRow(Object.assign({}, base, { agentAttachment: attachment }))[1].agentStatus;
  assert.deepEqual(status, {
    visible: true,
    kind: 'pill',
    value: 'waiting',
    label: 'Waiting',
    tone: 'waiting',
    icon: 'alert',
    glyph: '!',
    iconOnly: true,
    accessibleLabel: 'Waiting \u00b7 opencode \u00b7 dev:win',
    tooltip: 'Waiting \u00b7 opencode \u00b7 dev:win'
  });
  const states = [
    ['working', 'Working', 'working', 'spinner', ''],
    ['idle', 'Idle', 'idle', 'check', '\u2713'],
    ['error', 'Error', 'error', 'cross', '\u00d7']
  ];
  states.forEach(([value, label, tone, icon, glyph]) => {
    const view = logic.ticketTableRow(Object.assign({}, base, {
      agentAttachment: Object.assign({}, attachment, { sessionStatus: value, sessionStatusLabel: label })
    }))[1].agentStatus;
    assert.equal(view.iconOnly, true);
    assert.equal(view.tone, tone);
    assert.equal(view.icon, icon);
    assert.equal(view.glyph, glyph);
    assert.equal(view.accessibleLabel, label + ' \u00b7 opencode \u00b7 dev:win');
    assert.equal(view.tooltip, label + ' \u00b7 opencode \u00b7 dev:win');
  });
  const attached = logic.ticketTableRow(Object.assign({}, base, {
    agentAttachment: Object.assign({}, attachment, { sessionStatus: '', sessionStatusLabel: '' })
  }))[1].agentStatus;
  assert.equal(attached.kind, 'attached');
  assert.equal(attached.label, 'Agent Attached');
  assert.equal(attached.iconOnly, undefined);
});

test('agentRowSessionStatusView is icon-only for known pill states and leaves other views standard', () => {
  assert.equal(typeof logic.agentRowSessionStatusView, 'function');
  assert.equal(typeof logic.agentSessionStatusView, 'function');
  const attachment = {
    agent: 'opencode',
    tmuxSession: 'dev',
    tmuxWindow: 'win',
    running: true,
    sessionStatus: 'waiting',
    sessionStatusLabel: 'Waiting'
  };
  assert.equal(logic.agentSessionStatusView(attachment).iconOnly, undefined);
  assert.equal(logic.agentSessionStatusView(attachment).accessibleLabel, 'Waiting');
  assert.equal(logic.agentSessionStatusView(attachment).tooltip, 'Waiting \u00b7 opencode \u00b7 dev:win');
  const row = logic.agentRowSessionStatusView(attachment, false);
  assert.equal(row.iconOnly, true);
  assert.equal(row.accessibleLabel, 'Waiting \u00b7 opencode \u00b7 dev:win');
  assert.equal(row.tooltip, 'Waiting \u00b7 opencode \u00b7 dev:win');
  const attached = logic.agentRowSessionStatusView(Object.assign({}, attachment, { sessionStatus: '' }), false);
  assert.equal(attached.kind, 'attached');
  assert.equal(attached.label, 'Agent Attached');
  assert.equal(attached.iconOnly, undefined);
  assert.equal(logic.agentRowSessionStatusView(attachment, true).visible, false);
});

test('embedded frontend renders icon-only row status pills only in wide and narrow ticket list rows', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function agentSessionPillNode\(status\) \{[\s\S]*?if \(!status\.iconOnly\) \{[\s\S]*?session-pill-label[\s\S]*?\}/);
  assert.match(index, /function narrowAgentIndicator\(ticket, deleted\) \{[\s\S]*?agentRowSessionStatusView\(ticket\.agentAttachment, deleted\)/);
  assert.match(index, /function renderViewAgentStatus\(attachment, view\) \{[\s\S]*?TicketboxTicketLogic\.agentSessionStatusView\(attachment\)[\s\S]*?dd\.appendChild\(agentSessionPillNode\(status\)\)/);
});

test('agentChatButtonState follows the persisted Ticket link including Done and hides when absent or deleted', () => {
  assert.deepEqual(logic.agentChatButtonState({ agentChatSessionId: 'ses_link', status: 'done' }, false), { visible: true, disabled: false });
  assert.deepEqual(logic.agentChatButtonState({ agentChatSessionId: 'ses_link', status: 'done' }, true), { visible: true, disabled: true });
  assert.deepEqual(logic.agentChatButtonState({ agentChatSessionId: 'ses_link', status: 'ready', restorable: true }, false), { visible: false, disabled: true });
  assert.deepEqual(logic.agentChatButtonState({ agentChatSessionId: '  ', status: 'done' }, false), { visible: false, disabled: true });
  assert.deepEqual(logic.agentChatButtonState({ status: 'ready' }, false), { visible: false, disabled: true });
  assert.deepEqual(logic.agentChatButtonState(null, false), { visible: false, disabled: true });
});

test('View Ticket footer places Show Agent, Chat and Close on the right with Spawn left and no agent unread badge in the attachment block', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const viewDialog = index.match(/<dialog id="view-dialog">([\s\S]*?)<\/dialog>/)[1];
  const footer = viewDialog.match(/<footer class="dialog-footer">([\s\S]*?)<\/footer>/)[1];
  assert.match(footer, /id="v-spawn-controls"[\s\S]*?id="v-agent-show"[\s\S]*?id="v-agent-chat"[\s\S]*?id="v-close"/);
  const beforeFooter = viewDialog.slice(0, viewDialog.indexOf('<footer'));
  const attachment = beforeFooter.slice(beforeFooter.indexOf('id="v-agent-attachment"'));
  assert.equal(attachment.includes('id="v-agent-unread"'), false);
  assert.equal(attachment.includes('agent-unread-badge'), false);
  assert.equal(attachment.includes('id="v-agent-show"'), false);
  assert.equal(attachment.includes('id="v-agent-chat"'), false);
  assert.match(index, /function openTicketAgentChat\(\) \{[\s\S]*?TicketboxTicketLogic\.agentChatButtonState\(ticket, false\)[\s\S]*?agentChatSessionId/);
  assert.match(index, /function syncAgentChatButton\(ticket\) \{[\s\S]*?TicketboxTicketLogic\.agentChatButtonState\(ticket, false\)/);
  assert.match(index, /openedViewTicket\.agentChatSessionId = data && typeof data\.agentChatSessionId === 'string' \? data\.agentChatSessionId : '';/);
  assert.match(index, /openedViewTicket\.agentChatSessionId = match\.agentChatSessionId \|\| '';/);
});

test('narrow View Ticket footer keeps its controls on one row with compact gap and control padding', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const footerRules = rules.filter((rule) => rule.selectors.includes('#view-dialog .dialog-footer'));
  const footer = footerRules.find((rule) => /flex-wrap:\s*nowrap/.test(rule.body));
  assert.ok(footer, 'narrow View Ticket footer must not wrap');
  assert.equal(
    footerRules.some((rule) => /flex-wrap:\s*wrap/.test(rule.body)),
    false,
    'narrow View Ticket footer must not allow wrapping'
  );
  assert.match(footer.body, /gap:\s*4px/, 'narrow View Ticket footer must use a compact gap');
  const footerPadding = footerRules.find((rule) => /padding:/.test(rule.body));
  assert.ok(footerPadding, 'missing narrow compact View Ticket footer padding rule');
  assert.match(
    footerPadding.body,
    /padding:\s*12px\s+calc\(8px \+ env\(safe-area-inset-right,\s*0px\)\)\s+calc\(12px \+ env\(safe-area-inset-bottom,\s*0px\)\)\s+calc\(8px \+ env\(safe-area-inset-left,\s*0px\)\)/,
    'narrow View Ticket footer must use compact horizontal padding with safe-area insets'
  );
  const spawn = rules.find((rule) => rule.selectors.includes('#view-dialog .spawn-controls'));
  assert.ok(spawn, 'missing narrow #view-dialog .spawn-controls rule');
  assert.match(spawn.body, /flex-wrap:\s*nowrap/, 'narrow View Ticket spawn controls must not wrap');
  assert.match(spawn.body, /gap:\s*4px/, 'narrow View Ticket spawn controls must use a compact gap');
  const buttons = rules.find((rule) => rule.selectors.includes('#view-dialog .dialog-footer button'));
  assert.ok(buttons, 'missing narrow compact View Ticket footer button rule');
  assert.match(buttons.body, /padding:\s*4px\s*6px/, 'narrow View Ticket footer buttons must use compact padding');
  assert.match(buttons.body, /white-space:\s*nowrap/, 'narrow View Ticket footer buttons must stay on one line');
  const desktop = desktopCss(index);
  assert.equal(
    /#view-dialog \.dialog-footer\s*\{[^}]*flex-wrap:\s*nowrap/.test(desktop),
    false,
    'desktop View Ticket footer must stay unchanged'
  );
  assert.equal(
    /\.dialog-footer button\s*\{[^}]*padding:\s*4px\s*6px/.test(desktop),
    false,
    'desktop dialog footer buttons must keep their padding'
  );
});

test('View Ticket footer spawn controls contain only the Spawn button', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const viewDialog = index.match(/<dialog id="view-dialog">([\s\S]*?)<\/dialog>/)[1];
  const footer = viewDialog.match(/<footer class="dialog-footer">([\s\S]*?)<\/footer>/)[1];
  const controls = footer.match(/<div id="v-spawn-controls"[\s\S]*?<\/div>/);
  assert.ok(controls, 'missing View Ticket spawn controls');
  assert.equal(/<select/.test(controls[0]), false, 'View Ticket spawn controls must not show an Agent select');
  assert.equal(/spawn-agent-label/.test(footer), false, 'View Ticket footer must not show an Agent label');
  assert.match(controls[0], /<button id="v-spawn"[^>]*>Spawn<\/button>/);
});

test('narrow Agent Chat footer uses 6px vertical padding with safe-area insets while other dialog footers keep 12px', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const chatFooter = rules.find((rule) =>
    rule.selectors.includes('#agent-chat-dialog .dialog-footer') &&
    /padding:\s*6px\s+calc\(16px \+ env\(safe-area-inset-right,\s*0px\)\)\s+calc\(6px \+ env\(safe-area-inset-bottom,\s*0px\)\)\s+calc\(16px \+ env\(safe-area-inset-left,\s*0px\)\)/.test(rule.body)
  );
  assert.ok(chatFooter, 'narrow Agent Chat footer must use 6px vertical padding with safe-area insets');
  const grouped = rules.find((rule) =>
    rule.selectors.includes('#create-dialog .dialog-footer') &&
    rule.selectors.includes('#edit-dialog .dialog-footer') &&
    !rule.selectors.includes('#view-dialog .dialog-footer') &&
    /padding:\s*12px/.test(rule.body)
  );
  assert.ok(grouped, 'missing narrow 12px footer padding rule for Create and Edit dialogs');
  assert.equal(
    grouped.selectors.includes('#agent-chat-dialog .dialog-footer'),
    false,
    'Agent Chat footer must not share the 12px vertical footer padding rule'
  );
  assert.match(
    grouped.body,
    /padding:\s*12px\s+calc\(16px \+ env\(safe-area-inset-right,\s*0px\)\)\s+calc\(12px \+ env\(safe-area-inset-bottom,\s*0px\)\)\s+calc\(16px \+ env\(safe-area-inset-left,\s*0px\)\)/,
    'Create and Edit narrow dialog footers must keep 12px vertical padding and safe-area insets'
  );
  const desktop = desktopCss(index);
  assert.match(desktop, /\.dialog-header,\s*\.dialog-footer\s*\{\s*padding:\s*12px\s+16px;\s*\}/);
  assert.equal(
    /#agent-chat-dialog \.dialog-footer\s*\{[^}]*padding:\s*6px/.test(desktop),
    false,
    'desktop Agent Chat footer padding must stay unchanged'
  );
});

test('narrow Agent Chat dialog body uses 8px bottom padding while other body padding and desktop stay unchanged', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const chatBody = rules.find((rule) =>
    rule.selectors.includes('#agent-chat-dialog .dialog-body') &&
    /padding:\s*16px\s+calc\(16px \+ env\(safe-area-inset-right,\s*0px\)\)\s+8px\s+calc\(16px \+ env\(safe-area-inset-left,\s*0px\)\)/.test(rule.body)
  );
  assert.ok(chatBody, 'narrow Agent Chat dialog body must use 8px bottom padding while keeping top and side safe-area padding');
  const grouped = rules.find((rule) =>
    rule.selectors.includes('#create-dialog .dialog-body') &&
    rule.selectors.includes('#view-dialog .dialog-body') &&
    rule.selectors.includes('#edit-dialog .dialog-body') &&
    !rule.selectors.includes('#agent-chat-dialog .dialog-body') &&
    /padding:\s*16px\s+calc\(16px \+ env\(safe-area-inset-right,\s*0px\)\)\s+16px\s+calc\(16px \+ env\(safe-area-inset-left,\s*0px\)\)/.test(rule.body)
  );
  assert.ok(grouped, 'narrow Create, View and Edit dialog bodies must keep 16px bottom padding with safe-area insets');
  const desktop = desktopCss(index);
  assert.match(desktop, /\.dialog-body\s*\{[^}]*padding:\s*16px;/);
  assert.equal(
    /#agent-chat-dialog \.dialog-body\s*\{/.test(desktop),
    false,
    'desktop Agent Chat dialog body padding must stay unchanged'
  );
});

test('agentChatListUrl builds paged list requests and agentChatListData normalizes responses', () => {
  assert.equal(
    logic.agentChatListUrl(2, logic.DEFAULT_LIST_PAGE_SIZE),
    '/ticket/agent-chats?page=2&size=10'
  );
  assert.equal(logic.agentChatListUrl(1, 10), '/ticket/agent-chats?page=1&size=10');
  assert.deepEqual(
    logic.agentChatListData({ page: 2, size: 10, total: 21, chats: [{ sessionId: 'ses_a' }] }),
    { page: 2, size: 10, total: 21, chats: [{ sessionId: 'ses_a' }] }
  );
  assert.deepEqual(logic.agentChatListData(null), { page: 1, size: 0, total: 0, chats: [] });
  assert.deepEqual(
    logic.agentChatListData({ page: -1, size: 'x', total: null, chats: null }),
    { page: 1, size: 0, total: 0, chats: [] }
  );
  assert.equal(logic.agentChatEntryUrl(' ses_a '), '/ticket/agent-chats/entry?sessionId=ses_a');
  assert.equal(logic.agentChatEntryUrl('  '), '');
});

test('agentChatListUrl includes encoded home only when a Home is selected', () => {
  assert.equal(logic.agentChatListUrl(2, 20, ''), '/ticket/agent-chats?page=2&size=20');
  assert.equal(logic.agentChatListUrl(2, 20, '   '), '/ticket/agent-chats?page=2&size=20');
  assert.equal(logic.agentChatListUrl(2, 20, null), '/ticket/agent-chats?page=2&size=20');
  assert.equal(logic.agentChatListUrl(2, 20, 'ticketbox'), '/ticket/agent-chats?page=2&size=20&home=ticketbox');
  assert.equal(
    logic.agentChatListUrl(3, 10, '  My Home & Co  '),
    '/ticket/agent-chats?page=3&size=10&home=My+Home+%26+Co'
  );
});

test('agentChatPager labels pages and disables bounds with singular agent chat wording', () => {
  assert.deepEqual(logic.agentChatPager(1, 10, 0), {
    page: 1,
    pages: 1,
    label: 'Page 1 of 1 \u00b7 0 agent chats',
    prevDisabled: true,
    nextDisabled: true
  });
  assert.deepEqual(logic.agentChatPager(1, 10, 1), {
    page: 1,
    pages: 1,
    label: 'Page 1 of 1 \u00b7 1 agent chat',
    prevDisabled: true,
    nextDisabled: true
  });
  assert.deepEqual(logic.agentChatPager(2, 10, 21), {
    page: 2,
    pages: 3,
    label: 'Page 2 of 3 \u00b7 21 agent chats',
    prevDisabled: false,
    nextDisabled: false
  });
  const last = logic.agentChatPager(3, 10, 21);
  assert.equal(last.prevDisabled, false);
  assert.equal(last.nextDisabled, true);
});

test('agentChatClampPage clamps out-of-range pages and resolves zero total to page 1', () => {
  assert.equal(logic.agentChatClampPage(4, 10, 21), 3);
  assert.equal(logic.agentChatClampPage(2, 10, 21), 2);
  assert.equal(logic.agentChatClampPage(3, 10, 0), 1);
  assert.equal(logic.agentChatClampPage(1, 10, 0), 1);
  assert.equal(logic.agentChatClampPage(2, 10, 10), 1);
  assert.equal(logic.agentChatClampPage(2, 0, 21), 1);
});

test('agentChatLoadPage clamps an out-of-range page and refetches with the effective response size', async () => {
  const urls = [];
  const responses = [
    { page: 4, size: 8, total: 21, chats: [] },
    { page: 3, size: 8, total: 21, chats: [{ sessionId: 'ses_last' }] }
  ];
  const data = await logic.agentChatLoadPage(4, 10, async (url) => {
    urls.push(url);
    if (responses.length === 0) {
      throw new Error('unexpected request ' + url);
    }
    return responses.shift();
  });
  assert.deepEqual(urls, [
    '/ticket/agent-chats?page=4&size=10',
    '/ticket/agent-chats?page=3&size=8'
  ]);
  assert.equal(data.page, 3);
  assert.deepEqual(data.chats, [{ sessionId: 'ses_last' }]);
});

test('agentChatLoadPage resolves zero total to page 1 and refetches it', async () => {
  const urls = [];
  const responses = [
    { page: 4, size: 10, total: 0, chats: [] },
    { page: 1, size: 10, total: 0, chats: [] }
  ];
  const data = await logic.agentChatLoadPage(4, 10, async (url) => {
    urls.push(url);
    if (responses.length === 0) {
      throw new Error('unexpected request ' + url);
    }
    return responses.shift();
  });
  assert.deepEqual(urls, [
    '/ticket/agent-chats?page=4&size=10',
    '/ticket/agent-chats?page=1&size=10'
  ]);
  assert.deepEqual(data, { page: 1, size: 10, total: 0, chats: [] });
});

test('agentChatStatusSource prefers the loaded page entry then the opened off-page entry', () => {
  const onPage = { sessionId: 'ses_on', sessionStatus: 'working' };
  const offPage = { sessionId: 'ses_off', sessionStatus: 'waiting' };
  const page = { chats: [onPage] };
  assert.deepEqual(logic.agentChatStatusSource('ses_on', page, offPage), onPage);
  assert.deepEqual(logic.agentChatStatusSource('ses_on', page, { sessionId: 'ses_on', sessionStatus: 'idle' }), onPage);
  assert.deepEqual(logic.agentChatStatusSource('ses_off', page, offPage), offPage);
  assert.equal(logic.agentChatStatusSource('ses_missing', page, offPage), null);
  assert.equal(logic.agentChatStatusSource('ses_other', page, { sessionId: 'ses_off' }), null);
  assert.equal(logic.agentChatStatusSource('', page, offPage), null);
  assert.deepEqual(logic.agentChatStatusSource('ses_off', null, offPage), offPage);
});

test('agentChatHeaderTitle resolves the Agents row title with list precedence and session id fallback', () => {
  const onPage = { sessionId: 'ses_on', sessionName: '  On page title  ' };
  const offPage = { sessionId: 'ses_off', sessionName: '  Off page title  ' };
  const page = { chats: [onPage] };
  assert.equal(logic.agentChatHeaderTitle('ses_on', page, offPage), 'On page title');
  assert.equal(logic.agentChatHeaderTitle('ses_on', page, { sessionId: 'ses_on', sessionName: 'Opened title' }), 'On page title');
  assert.equal(logic.agentChatHeaderTitle('ses_off', page, offPage), 'Off page title');
  assert.equal(logic.agentChatHeaderTitle(' ses_off ', page, offPage), 'Off page title');
  assert.equal(logic.agentChatHeaderTitle('ses_no_title', { chats: [{ sessionId: 'ses_no_title', sessionName: '   ' }] }, null), 'ses_no_title');
  assert.equal(logic.agentChatHeaderTitle('ses_blank_opened', page, { sessionId: 'ses_blank_opened' }), 'ses_blank_opened');
  assert.equal(logic.agentChatHeaderTitle('ses_missing', page, offPage), 'ses_missing');
  assert.equal(logic.agentChatHeaderTitle('', page, offPage), '');
  assert.equal(logic.agentChatHeaderTitle('   ', page, offPage), '');
  assert.equal(logic.agentChatHeaderTitle('ses_on', page, null), logic.agentChatView(onPage).sessionName);
});

test('agentChatHeaderTitle keeps the last resolved title when no current chat source is available', () => {
  const onPage = { sessionId: 'ses_on', sessionName: '  Fresh title  ' };
  const offPage = { sessionId: 'ses_off', sessionName: '  Opened title  ' };
  const page = { chats: [onPage] };
  assert.equal(logic.agentChatHeaderTitle('ses_off', page, null, '  Off page title  '), 'Off page title');
  assert.equal(logic.agentChatHeaderTitle('ses_on', page, null, 'Old title'), 'Fresh title');
  assert.equal(logic.agentChatHeaderTitle('ses_off', page, offPage, 'Old title'), 'Opened title');
  assert.equal(logic.agentChatHeaderTitle('ses_no_title', { chats: [{ sessionId: 'ses_no_title', sessionName: '   ' }] }, null, 'Old title'), 'ses_no_title');
  assert.equal(logic.agentChatHeaderTitle('ses_missing', page, null, '   '), 'ses_missing');
  assert.equal(logic.agentChatHeaderTitle('', page, null, 'Old title'), '');
});

test('embedded Agents tab pages through Agent Chats with the shared pager and preserves the current page on refresh and events', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const agentsView = index.match(/<section id="agents-view"[\s\S]*?<\/section>/)[0];
  assert.match(
    agentsView,
    /<footer class="pager">\s*<button id="agents-prev" type="button" disabled>Previous<\/button>\s*<span id="agents-page-info"><\/span>\s*<button id="agents-next" type="button" disabled>Next<\/button>\s*<\/footer>/
  );
  assert.match(index, /var agentPage = \{/);
  assert.match(index, /TicketboxTicketLogic\.agentChatPager\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatLoadPage\(/);
  assert.equal(index.includes("requestData('/ticket/agent-chats')"), false);

  const loadStart = index.indexOf('async function loadAgentChats(');
  const loadEnd = index.indexOf('async function refreshAgentChats(', loadStart);
  assert.ok(loadStart !== -1 && loadEnd !== -1, 'missing loadAgentChats');
  const loadBody = index.slice(loadStart, loadEnd);
  assert.match(loadBody, /TicketboxTicketLogic\.agentChatLoadPage\(/);
  assert.equal(loadBody.includes('TicketboxTicketLogic.agentChatClampPage('), false);

  const switchStart = index.indexOf('async function switchTab(tab)');
  const switchEnd = index.indexOf('function statusLabel(', switchStart);
  assert.ok(switchStart !== -1 && switchEnd !== -1, 'missing switchTab');
  const switchBody = index.slice(switchStart, switchEnd);
  assert.match(switchBody, /if \(tab === TicketboxTicketLogic\.TAB_AGENTS\) \{[\s\S]*?agentPage\.page = 1;[\s\S]*?refreshAgentChats\(false\);/);

  assert.match(index, /byId\('refresh'\)\.addEventListener\('click', refreshActiveTab\);/);
  assert.match(index, /byId\('agents-prev'\)\.addEventListener\('click', function \(\) \{[\s\S]*?refreshAgentChats\(false, agentPage\.page - 1\);/);
  assert.match(index, /byId\('agents-next'\)\.addEventListener\('click', function \(\) \{[\s\S]*?refreshAgentChats\(false, agentPage\.page \+ 1\);/);

  const renderStart = index.indexOf('function renderAgentChats()');
  const renderEnd = index.indexOf('async function loadAgentChats(', renderStart);
  assert.ok(renderStart !== -1 && renderEnd !== -1, 'missing renderAgentChats');
  const renderBody = index.slice(renderStart, renderEnd);
  assert.ok(renderBody.indexOf('renderAgentChatPager()') !== -1, 'renderAgentChats must render pager');
  assert.ok(
    renderBody.indexOf('renderAgentChatPager()') < renderBody.indexOf('if (views.length === 0)'),
    'renderAgentChats must render pager even when empty'
  );
});

test('embedded Agents pager disables both buttons and ignores clicks while a page navigation is pending', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /var agentChatPagePending = false;/);

  const pagerStart = index.indexOf('function renderAgentChatPager()');
  const pagerEnd = index.indexOf('function renderAgentChats()', pagerStart);
  assert.ok(pagerStart !== -1 && pagerEnd !== -1, 'missing renderAgentChatPager');
  const pagerBody = index.slice(pagerStart, pagerEnd);
  assert.match(pagerBody, /byId\('agents-prev'\)\.disabled = pager\.prevDisabled \|\| agentChatPagePending;/);
  assert.match(pagerBody, /byId\('agents-next'\)\.disabled = pager\.nextDisabled \|\| agentChatPagePending;/);

  const prevStart = index.indexOf("byId('agents-prev').addEventListener('click'");
  const nextStart = index.indexOf("byId('agents-next').addEventListener('click'", prevStart);
  const refreshStart = index.indexOf("byId('remote-refresh').addEventListener('click'", nextStart);
  assert.ok(prevStart !== -1 && nextStart !== -1 && refreshStart !== -1, 'missing Agents pager handlers');
  const prevBody = index.slice(prevStart, nextStart);
  const nextBody = index.slice(nextStart, refreshStart);
  assert.match(prevBody, /if \(agentChatPagePending\) \{\s*return;\s*\}/);
  assert.match(prevBody, /refreshAgentChats\(false, agentPage\.page - 1\);/);
  assert.match(nextBody, /if \(agentChatPagePending\) \{\s*return;\s*\}/);
  assert.match(nextBody, /refreshAgentChats\(false, agentPage\.page \+ 1\);/);

  const refreshFnStart = index.indexOf('async function refreshAgentChats(');
  const refreshFnEnd = index.indexOf('async function removeAgentChat(', refreshFnStart);
  assert.ok(refreshFnStart !== -1 && refreshFnEnd !== -1, 'missing refreshAgentChats');
  const refreshFnBody = index.slice(refreshFnStart, refreshFnEnd);
  assert.match(refreshFnBody, /if \(pagerPending && agentChatPagePending\) \{\s*return;\s*\}/);
  assert.match(refreshFnBody, /if \(pagerPending\) \{\s*agentChatPagePending = true;\s*renderAgentChatPager\(\);\s*\}/);
  assert.match(refreshFnBody, /finally \{\s*if \(pagerPending\) \{\s*agentChatPagePending = false;\s*renderAgentChatPager\(\);\s*\}\s*\}/);
});

test('embedded Agent Chat header status uses single-entry lookup for off-page sessions and clears when not found', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /var openedAgentChatEntry = null;/);
  assert.match(index, /TicketboxTicketLogic\.agentChatEntryUrl\(/);
  assert.match(index, /TicketboxTicketLogic\.agentChatStatusSource\(/);
  assert.match(index, /function loadOpenedAgentChatEntry\(/);

  const openStart = index.indexOf('function openAgentChat(sessionId) {');
  const openEnd = index.indexOf('function markAgentChatRead(', openStart);
  assert.ok(openStart !== -1 && openEnd !== -1, 'missing openAgentChat');
  const openBody = index.slice(openStart, openEnd);
  assert.match(openBody, /openedAgentChatEntry = null;/);
  assert.match(openBody, /loadOpenedAgentChatEntry\(id\)/);

  const lookupStart = index.indexOf('async function loadOpenedAgentChatEntry(');
  const lookupEnd = index.indexOf('function renderAgentChatStatus(', lookupStart);
  assert.ok(lookupStart !== -1 && lookupEnd !== -1, 'missing loadOpenedAgentChatEntry');
  const lookupBody = index.slice(lookupStart, lookupEnd);
  assert.match(lookupBody, /openedAgentChatEntry = null;/);
  assert.match(lookupBody, /console\.warn/);
  assert.match(lookupBody, /renderAgentChatStatus\(/);

  const chatsChangedStart = index.indexOf("ticketEvents.addEventListener('agent-chats-changed'");
  const chatsChangedEnd = index.indexOf("ticketEvents.addEventListener('agent-chat', onAgentChatEvent)", chatsChangedStart);
  assert.ok(chatsChangedStart !== -1 && chatsChangedEnd !== -1, 'missing agent-chats-changed handler');
  const chatsChangedHandler = index.slice(chatsChangedStart, chatsChangedEnd);
  assert.match(chatsChangedHandler, /loadOpenedAgentChatEntry\(openedAgentChatSessionId\)/);

  const attachStart = index.indexOf("ticketEvents.addEventListener('agent-attachments-changed'");
  const attachEnd = index.indexOf("ticketEvents.addEventListener('agent-chats-changed'", attachStart);
  assert.ok(attachStart !== -1 && attachEnd !== -1, 'missing agent-attachments-changed handler');
  const attachHandler = index.slice(attachStart, attachEnd);
  assert.match(attachHandler, /if \(openedAgentChatSessionId !== ''\) \{\s*loadOpenedAgentChatEntry\(openedAgentChatSessionId\);\s*\}/);
});

test('followUpButtonState shows Follow-Up on every non-deleted ticket and hides it for deleted tickets or pending states', () => {
  assert.deepEqual(logic.followUpButtonState({ id: 't1', restorable: false }, false), { visible: true, disabled: false });
  assert.deepEqual(logic.followUpButtonState({ id: 't1' }, false), { visible: true, disabled: false });
  assert.deepEqual(logic.followUpButtonState({ id: 't1', restorable: true }, false), { visible: false, disabled: true });
  assert.deepEqual(logic.followUpButtonState({ id: 't1', restorable: false }, true), { visible: true, disabled: true });
  assert.deepEqual(logic.followUpButtonState(null, false), { visible: false, disabled: true });
  assert.deepEqual(logic.followUpButtonState(undefined, true), { visible: false, disabled: true });
});

test('followUpReferenceLabel and followUpCreateDialogState prefill only Home and the fixed reference', () => {
  assert.equal(logic.followUpReferenceLabel('  prev-id  ', { title: '  Earlier title  ' }), 'prev-id \u00b7 Earlier title');
  assert.equal(logic.followUpReferenceLabel('prev-id', null), 'prev-id');
  assert.equal(logic.followUpReferenceLabel('prev-id', { title: '   ' }), 'prev-id');
  assert.equal(logic.followUpReferenceLabel('   ', { title: 'Earlier title' }), '');
  assert.equal(logic.followUpReferenceLabel(null, { title: 'Earlier title' }), '');

  const previous = {
    id: '  prev-id  ',
    title: 'Earlier title',
    home: 'ticketbox',
    description: 'must not prefill',
    status: 'ready',
    images: [{ id: 'img-1' }]
  };
  assert.deepEqual(logic.followUpCreateDialogState(previous), {
    followUpOf: 'prev-id',
    home: 'ticketbox',
    referenceLabel: 'prev-id \u00b7 Earlier title'
  });
  assert.deepEqual(logic.followUpCreateDialogState({ id: 'prev-id' }), {
    followUpOf: 'prev-id',
    home: '',
    referenceLabel: 'prev-id'
  });
  assert.deepEqual(logic.followUpCreateDialogState(null), { followUpOf: '', home: '', referenceLabel: '' });
  assert.deepEqual(logic.followUpCreateDialogState({ id: '   ', title: 'Earlier', home: 'repo' }), {
    followUpOf: '',
    home: '',
    referenceLabel: ''
  });
});

test('followUpViewLink resolves previous tickets into enabled links, disabled deleted links and unresolved id fallbacks', () => {
  const previous = { id: 'prev-id', title: 'Earlier title', restorable: false };
  const deleted = { id: 'prev-id', title: 'Earlier title', restorable: true };
  assert.deepEqual(logic.followUpViewLink('', previous), { visible: false, link: false, disabled: true, id: '', label: '' });
  assert.deepEqual(logic.followUpViewLink('   ', previous), { visible: false, link: false, disabled: true, id: '', label: '' });
  assert.deepEqual(logic.followUpViewLink('  prev-id  ', previous), {
    visible: true,
    link: true,
    disabled: false,
    id: 'prev-id',
    label: 'prev-id \u00b7 Earlier title'
  });
  assert.deepEqual(logic.followUpViewLink('prev-id', deleted), {
    visible: true,
    link: false,
    disabled: true,
    id: 'prev-id',
    label: 'prev-id \u00b7 Earlier title'
  });
  assert.deepEqual(logic.followUpViewLink('prev-id', null), {
    visible: true,
    link: false,
    disabled: true,
    id: 'prev-id',
    label: 'prev-id'
  });
  assert.deepEqual(logic.followUpViewLink('prev-id', {}), {
    visible: true,
    link: false,
    disabled: true,
    id: 'prev-id',
    label: 'prev-id'
  });
  assert.deepEqual(logic.followUpViewLink('prev-id', { title: 'Earlier title' }), {
    visible: true,
    link: false,
    disabled: true,
    id: 'prev-id',
    label: 'prev-id \u00b7 Earlier title'
  });
});

test('embedded Follow-Up dialog markup and wiring prefills Home, keeps read-only reference and resets normal New Ticket', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');

  const createDialog = index.match(/<dialog id="create-dialog">([\s\S]*?)<\/dialog>/)[1];
  const referenceRow = createDialog.match(/id="f-follow-up-row"[\s\S]*?<\/dl>/);
  assert.ok(referenceRow, 'missing fixed Follow-Up Of row in create dialog');
  assert.match(referenceRow[0], /Follow-Up Of/);
  assert.match(referenceRow[0], /id="f-follow-up-value"/);
  assert.equal(/<input\b|<textarea\b|<select\b/.test(referenceRow[0]), false, 'Follow-Up Of row must be read-only');
  assert.match(createDialog, /id="f-follow-up-row"[^>]*\bhidden\b/);

  const viewDialog = index.match(/<dialog id="view-dialog">([\s\S]*?)<\/dialog>/)[1];
  assert.match(viewDialog, /<button[^>]*id="v-follow-up"[^>]*>Follow-Up<\/button>/);
  assert.match(viewDialog, /<dt[^>]*>Follow-Up Of<\/dt>[\s\S]*?id="v-follow-up-of"[^>]*\bhidden\b/);
  const followLink = viewDialog.match(/<button[^>]*id="v-follow-up-link"[^>]*>/);
  assert.ok(followLink, 'missing Follow-Up Of link button');
  assert.match(followLink[0], /\bdisabled\b/);
  const followUpDd = viewDialog.match(/<dd[^>]*id="v-follow-up-of"[^>]*>([\s\S]*?)<\/dd>/);
  assert.ok(followUpDd, 'missing Follow-Up Of value cell');
  assert.match(followUpDd[1], /^<button\b[\s\S]*<\/button>$/, 'Follow-Up Of value cell must not carry whitespace preserved by detail dd pre-wrap');

  assert.match(index, /function syncViewFollowUpButton\(ticket\) \{\s*var state = TicketboxTicketLogic\.followUpButtonState\(ticket, viewActionPending\);\s*var button = byId\('v-follow-up'\);\s*button\.hidden = !state\.visible;\s*button\.disabled = state\.disabled;\s*\}/);
  assert.match(index, /function openFollowUpDialog\(previous\) \{[\s\S]*?TicketboxTicketLogic\.followUpCreateDialogState\(previous\)[\s\S]*?resetCreateFormFields\(\)[\s\S]*?byId\('f-home'\)\.value = followUp\.home;[\s\S]*?setCreateFollowUpReference\(followUp\.followUpOf, previous\);[\s\S]*?showDialog\(byId\('create-dialog'\)\);[\s\S]*?byId\('f-title'\)\.focus\(\);/);
  const openFollowStart = index.indexOf('function openFollowUpDialog(previous) {');
  const openFollowEnd = index.indexOf('\n  function closeDialog() {', openFollowStart);
  assert.ok(openFollowStart !== -1 && openFollowEnd !== -1, 'missing openFollowUpDialog');
  assert.equal(/closeView\(\)/.test(index.slice(openFollowStart, openFollowEnd)), false, 'opening Follow-Up must leave View open underneath');
  assert.match(index, /function openDialog\(\) \{[\s\S]*?resetCreateFollowUpReference\(\);[\s\S]*?showDialog\(byId\('create-dialog'\)\);/);
  assert.match(index, /function openFollowUpFromView\(\) \{[\s\S]*?TicketboxTicketLogic\.followUpButtonState\(ticket, viewActionPending\)[\s\S]*?openFollowUpDialog\(ticket\);/);
  assert.match(index, /byId\('v-follow-up'\)\.addEventListener\('click', openFollowUpFromView\);/);
  assert.match(index, /function closeDialog\(\) \{\s*setCreateStatusMenu\(false\);\s*closeDialogElement\(byId\('create-dialog'\)\);\s*\}/);
});

test('embedded Follow-Up create sends followUpOf, closes both dialogs and refreshes page 1 on success, and keeps dialogs open on failure', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const submitStart = index.indexOf('async function submitCreate(event) {');
  const submitEnd = index.indexOf('\n  function init() {', submitStart);
  assert.ok(submitStart !== -1 && submitEnd !== -1, 'missing submitCreate');
  const submit = index.slice(submitStart, submitEnd);
  assert.match(submit, /var wasFollowUp = TicketboxTicketLogic\.normalizeFollowUpOf\(createFollowUpOf\) !== '';/);
  assert.match(submit, /followUpOf: createFollowUpOf/);
  assert.match(submit, /catch \(err\) \{\s*showError\('form-error', err\.message\);\s*return;\s*\}/);
  const success = submit.slice(submit.indexOf('var currentEditId = createNewEditId;'));
  assert.match(success, /closeDialog\(\);[\s\S]*?if \(wasFollowUp\) \{\s*closeView\(\);\s*\}[\s\S]*?await refresh\(1\);/);
  assert.equal(/closeView\(\)/.test(submit.slice(0, submit.indexOf('var currentEditId = createNewEditId;'))), false, 'failed create must keep View open');
  assert.match(index, /byId\('create-dialog'\)\.addEventListener\('close', function \(\) \{[\s\S]*?flushNewTicketEditSave\(\);[\s\S]*?resetCreateFollowUpReference\(\);/);
});

test('embedded new-ticket drafts keep followUpOf locally and on the server and restore the reference row', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function newTicketEditFields\(\) \{[\s\S]*?followUpOf: createFollowUpOf/);

  const readStart = index.indexOf('function readStoredNewTicketEdit(recordId) {');
  const readEnd = index.indexOf('function writeStoredNewTicketEdit(edit) {', readStart);
  const readBody = index.slice(readStart, readEnd);
  assert.match(readBody, /edit\.followUpOf = TicketboxTicketLogic\.normalizeFollowUpOf\(edit\.followUpOf\);/);

  const writeStart = index.indexOf('function writeStoredNewTicketEdit(edit) {');
  const writeEnd = index.indexOf('function dropStoredNewTicketEdit(', writeStart);
  const writeBody = index.slice(writeStart, writeEnd);
  assert.match(writeBody, /followUpOf: TicketboxTicketLogic\.normalizeFollowUpOf\(edit\.followUpOf\)/);

  const localStart = index.indexOf('function saveNewTicketEditLocal() {');
  const localEnd = index.indexOf('function scheduleNewTicketEditSave()', localStart);
  const localBody = index.slice(localStart, localEnd);
  assert.match(localBody, /existing\.followUpOf === fields\.followUpOf/);
  assert.match(localBody, /existing\.followUpOf = fields\.followUpOf;/);
  assert.match(localBody, /followUpOf: fields\.followUpOf/);

  const serverStoreStart = index.indexOf('function storeServerNewTicketEdit(server) {');
  const serverStoreEnd = index.indexOf('async function syncNewTicketEdit(sent)', serverStoreStart);
  const serverStore = index.slice(serverStoreStart, serverStoreEnd);
  assert.match(serverStore, /followUpOf: TicketboxTicketLogic\.normalizeFollowUpOf\(server\.followUpOf\)/);

  const syncStart = index.indexOf('async function syncNewTicketEdit(sent) {');
  const syncEnd = index.indexOf('async function syncNewTicketEditDeletion(', syncStart);
  const syncBody = index.slice(syncStart, syncEnd);
  assert.match(syncBody, /followUpOf: TicketboxTicketLogic\.normalizeFollowUpOf\(sent\.followUpOf\)/);

  const resumeStart = index.indexOf('function resumeNewTicketEdit() {');
  const resumeEnd = index.indexOf('function resetCreateFormFields()', resumeStart);
  const resumeBody = index.slice(resumeStart, resumeEnd);
  assert.match(resumeBody, /restoreCreateFollowUpReference\(edit\.followUpOf\)/);

  const restoreStart = index.indexOf('function restoreCreateFollowUpReference(followUpOf) {');
  const restoreEnd = index.indexOf('function resetCreateFollowUpReference(', restoreStart);
  const restoreBody = index.slice(restoreStart, restoreEnd);
  assert.match(restoreBody, /setCreateFollowUpReference\(id, null\)/);
  assert.match(restoreBody, /requestData\('\/ticket\/get\?id=' \+ encodeURIComponent\(id\)\)/);
  assert.match(restoreBody, /\.catch\(function \(err\) \{[\s\S]*?setCreateFollowUpReference\(id, null\)/);
});

test('embedded View resolves Follow-Up Of through GET /ticket/get and opens or disables the previous View', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const renderStart = index.indexOf('function renderViewTicket(ticket) {');
  const renderEnd = index.indexOf('function renderViewAgentAttachment(', renderStart);
  const renderBody = index.slice(renderStart, renderEnd);
  assert.match(renderBody, /syncViewFollowUpButton\(ticket\);/);
  assert.match(renderBody, /renderViewFollowUp\(ticket\);/);

  const followStart = index.indexOf('function renderViewFollowUp(ticket) {');
  const followEnd = index.indexOf('function renderViewAgentAttachment(', followStart);
  const followBody = index.slice(followStart, followEnd);
  assert.ok(followStart !== -1 && followEnd !== -1, 'missing renderViewFollowUp');
  assert.match(followBody, /requestData\('\/ticket\/get\?id=' \+ encodeURIComponent\(followUpOf\)\)/);
  assert.match(followBody, /TicketboxTicketLogic\.followUpViewLink\(followUpOf, previous\)/);
  assert.match(followBody, /\.catch\(function \(err\) \{[\s\S]*?TicketboxTicketLogic\.followUpViewLink\(followUpOf, null\)/);

  const applyStart = index.indexOf('function applyViewFollowUpLink(view) {');
  const applyEnd = index.indexOf('function renderViewFollowUp(', applyStart);
  const applyBody = index.slice(applyStart, applyEnd);
  assert.match(applyBody, /setDetailRow\('v-follow-up-of', view\.visible\)/);
  assert.match(applyBody, /byId\('v-follow-up-link'\)\.disabled = view\.disabled;/);
  assert.match(applyBody, /byId\('v-follow-up-link'\)\.textContent = view\.label;/);

  const clickStart = index.indexOf('function openFollowUpPrevious() {');
  const clickEnd = index.indexOf('function openFollowUpFromView()', clickStart);
  const clickBody = index.slice(clickStart, clickEnd);
  assert.match(clickBody, /openView\(previous\);/);
  assert.match(clickBody, /previous\.restorable/);
  assert.match(index, /byId\('v-follow-up-link'\)\.addEventListener\('click', openFollowUpPrevious\);/);

  const pendingStart = index.indexOf('function setViewActionPending(pending) {');
  const pendingEnd = index.indexOf('async function deleteTicket()', pendingStart);
  const pendingBody = index.slice(pendingStart, pendingEnd);
  assert.match(pendingBody, /syncViewFollowUpButton\(openedViewTicket\);/);
});

test('embedded Follow-Up lookups warn on failure and keep degraded UI', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');

  const restoreStart = index.indexOf('function restoreCreateFollowUpReference(followUpOf) {');
  const restoreEnd = index.indexOf('function resetCreateFollowUpReference(', restoreStart);
  assert.ok(restoreStart !== -1 && restoreEnd !== -1, 'missing restoreCreateFollowUpReference');
  const restoreBody = index.slice(restoreStart, restoreEnd);
  assert.match(restoreBody, /\.catch\(function \(err\) \{\s*console\.warn\([\s\S]*?err\);[\s\S]*?setCreateFollowUpReference\(id, null\)/);

  const followStart = index.indexOf('function renderViewFollowUp(ticket) {');
  const followEnd = index.indexOf('function openFollowUpPrevious()', followStart);
  assert.ok(followStart !== -1 && followEnd !== -1, 'missing renderViewFollowUp');
  const followBody = index.slice(followStart, followEnd);
  assert.match(followBody, /\.catch\(function \(err\) \{\s*console\.warn\([\s\S]*?err\);[\s\S]*?TicketboxTicketLogic\.followUpViewLink\(followUpOf, null\)/);
});

test('Follow-Up dialog stacks above View and cancel or Escape closes only create while pending create blocks cancel', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /byId\('cancel'\)\.addEventListener\('click', closeDialog\);/);
  assert.match(index, /function closeDialog\(\) \{\s*setCreateStatusMenu\(false\);\s*closeDialogElement\(byId\('create-dialog'\)\);\s*\}/);
  assert.match(index, /bindBackdropClose\('create-dialog', closeDialog\);/);
  const openFollowStart = index.indexOf('function openFollowUpDialog(previous) {');
  const openFollowEnd = index.indexOf('\n  function closeDialog() {', openFollowStart);
  assert.ok(openFollowStart !== -1 && openFollowEnd !== -1, 'missing openFollowUpDialog');
  const openFollowBody = index.slice(openFollowStart, openFollowEnd);
  assert.match(openFollowBody, /showDialog\(byId\('create-dialog'\)\);/);
  assert.equal(/closeView\(\)/.test(openFollowBody), false, 'opening Follow-Up must leave View open underneath');

  const harness = makeDialogStackHarness(140);
  const view = fakeDialog('view-dialog');
  const create = fakeDialog('create-dialog');
  harness.stack.show(view);
  harness.stack.show(create);
  assert.equal(harness.stack.topmost(), create);
  assert.equal(view.open, true);
  assert.equal(create.open, true);
  assert.equal(harness.locked, true);

  harness.stack.close(harness.stack.topmost());
  assert.equal(create.open, false);
  assert.equal(view.open, true);
  assert.equal(harness.stack.topmost(), view);
  assert.equal(harness.locked, true);

  harness.stack.show(create);
  const blocked = logic.escapeKeyAction(true, false, true, logic.dialogBlocksCancel('create-dialog', { createSubmitPending: true }));
  assert.equal(blocked, 'consume');
  assert.equal(create.open, true);
  assert.equal(view.open, true);

  const closable = logic.escapeKeyAction(true, false, !!harness.stack.topmost(), logic.dialogBlocksCancel('create-dialog', {}));
  assert.equal(closable, 'close');
  if (closable === 'close') {
    harness.stack.close(harness.stack.topmost());
  }
  assert.equal(create.open, false);
  assert.equal(view.open, true);
  assert.equal(harness.stack.topmost(), view);

  harness.stack.show(create);
  harness.stack.close(create);
  harness.stack.close(view);
  assert.equal(view.open, false);
  assert.equal(harness.stack.topmost(), null);
  assert.equal(harness.locked, false);
});

test('Tickets table status and session pill wrappers drop fill and border chrome while icon-only session icons keep the shared filled tone circle', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const statusRule = index.match(/#ticket-table \.status-pill \{([^}]*)\}/);
  assert.ok(statusRule, 'missing #ticket-table .status-pill badge rule');
  assert.match(statusRule[1], /background:\s*transparent/);
  assert.match(statusRule[1], /border:\s*(?:0|none)/);
  assert.match(statusRule[1], /padding:\s*0/);
  assert.match(statusRule[1], /color:\s*var\(--status-text\)/);

  const sessionRule = index.match(/#ticket-table \.session-pill \{([^}]*)\}/);
  assert.ok(sessionRule, 'missing #ticket-table .session-pill badge rule');
  assert.match(sessionRule[1], /background:\s*transparent/);
  assert.match(sessionRule[1], /border:\s*(?:0|none)/);
  assert.match(sessionRule[1], /padding:\s*0/);
  assert.match(sessionRule[1], /color:\s*var\(--session-text\)/);

  const iconRule = index.match(/(?:#ticket-table(?![\w-])[^{},]*\.session-icon(?![\w-])|\.session-icon(?![\w-])[^{},]*#ticket-table(?![\w-]))[^{}]*\{/);
  assert.equal(iconRule, null, 'Tickets table must not override the shared .session-icon circle');

  const baseStatusRule = index.match(/\n  \.status-pill \{([^}]*)\}/);
  assert.ok(baseStatusRule, 'missing shared .status-pill rule');
  assert.match(baseStatusRule[1], /background:\s*var\(--status-bg\)/);
  assert.match(baseStatusRule[1], /border:\s*1px solid var\(--status-border\)/);
  const baseSessionRule = index.match(/\n  \.session-pill \{([^}]*)\}/);
  assert.ok(baseSessionRule, 'missing shared .session-pill rule');
  assert.match(baseSessionRule[1], /background:\s*var\(--session-bg\)/);
  const baseIconRule = index.match(/\n  \.session-icon \{([^}]*)\}/);
  assert.ok(baseIconRule, 'missing shared .session-icon rule');
  assert.match(baseIconRule[1], /width:\s*13px/);
  assert.match(baseIconRule[1], /height:\s*13px/);
  assert.match(baseIconRule[1], /border-radius:\s*50%/);
  assert.match(baseIconRule[1], /background:\s*var\(--session-text\)/);
  assert.match(baseIconRule[1], /color:\s*var\(--session-bg\)/);
  const unreadRule = index.match(/\n  \.unread-badge \{([^}]*)\}/);
  assert.ok(unreadRule, 'missing .unread-badge rule');
  assert.match(unreadRule[1], /background:\s*var\(--danger\)/);
});

test('narrow ticket list row metadata session pill wrapper drops fill, border, radius and padding while keeping tone text', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const narrowSessionRule = index.match(/\.narrow-row-meta \.session-pill \{([^}]*)\}/);
  assert.ok(narrowSessionRule, 'missing .narrow-row-meta .session-pill badge rule');
  assert.match(narrowSessionRule[1], /background:\s*transparent/);
  assert.match(narrowSessionRule[1], /border:\s*(?:0|none)/);
  assert.match(narrowSessionRule[1], /border-radius:\s*0/);
  assert.match(narrowSessionRule[1], /padding:\s*0/);
  assert.match(narrowSessionRule[1], /color:\s*var\(--session-text\)/);
});

test('both comment composers place Add Images and action buttons in one space-between row with thumbnails above', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const actions = index.match(/\n  \.comment-composer-actions \{([^}]*)\}/);
  assert.ok(actions, 'missing .comment-composer-actions rule');
  assert.match(actions[1], /display:\s*flex/);
  assert.match(actions[1], /justify-content:\s*space-between/);
  assert.match(actions[1], /gap:\s*8px/);
  const actionButtons = index.match(/\n  \.comment-composer-action-buttons \{([^}]*)\}/);
  assert.ok(actionButtons, 'missing .comment-composer-action-buttons rule');
  assert.match(actionButtons[1], /display:\s*flex/);
  assert.match(actionButtons[1], /gap:\s*8px/);

  const newForm = index.match(/<form id="v-comment-form"[\s\S]*?<\/form>/)[0];
  const imagesIndex = newForm.indexOf('id="v-comment-images"');
  const actionsIndex = newForm.indexOf('class="comment-composer-actions"');
  assert.ok(imagesIndex !== -1 && actionsIndex !== -1 && imagesIndex < actionsIndex, 'new comment thumbnails must render above the action row');
  const newRow = newForm.slice(actionsIndex);
  const pickIndex = newRow.indexOf('id="v-comment-image-pick"');
  const submitIndex = newRow.indexOf('id="v-comment-submit"');
  assert.ok(pickIndex !== -1 && submitIndex !== -1 && pickIndex < submitIndex, 'new comment action row must place Add Images before Comment');

  const editTemplate = index.match(/<template id="v-comment-edit-template">([\s\S]*?)<\/template>/)[1];
  const editImagesIndex = editTemplate.indexOf('id="v-comment-edit-images"');
  const editActionsIndex = editTemplate.indexOf('class="comment-composer-actions"');
  assert.ok(editImagesIndex !== -1 && editActionsIndex !== -1 && editImagesIndex < editActionsIndex, 'edit comment thumbnails must render above the action row');
  const editRow = editTemplate.slice(editActionsIndex);
  const editPick = editRow.indexOf('id="v-comment-edit-image-pick"');
  const editCancel = editRow.indexOf('id="v-comment-edit-cancel"');
  const editSave = editRow.indexOf('id="v-comment-edit-save"');
  assert.ok(editPick !== -1 && editCancel !== -1 && editSave !== -1 && editPick < editCancel && editCancel < editSave, 'edit comment action row must place Add Images before Cancel and Save');

  assert.equal(
    /#view-dialog \.comment-composer-actions\s*\{[^}]*flex-wrap:\s*wrap/.test(narrowCss(index)),
    false,
    'comment composer action row must stay one row on narrow screens'
  );
});

function makeAgentChatScrollContainer(clientHeight) {
  const children = [];
  let scrollTopValue = 0;
  let clientHeightValue = clientHeight;
  const container = {
    get clientHeight() {
      return clientHeightValue;
    },
    set clientHeight(value) {
      clientHeightValue = value;
    },
    children,
    get scrollHeight() {
      return children.reduce((sum, child) => sum + (child.height || 0), 0);
    },
    get scrollTop() {
      return scrollTopValue;
    },
    set scrollTop(value) {
      const max = Math.max(0, container.scrollHeight - container.clientHeight);
      const numeric = Number(value);
      scrollTopValue = Math.max(0, Math.min(max, isFinite(numeric) ? numeric : 0));
    },
    clamp() {
      const max = Math.max(0, container.scrollHeight - container.clientHeight);
      if (scrollTopValue > max) {
        scrollTopValue = max;
      }
      if (scrollTopValue < 0) {
        scrollTopValue = 0;
      }
    },
    getBoundingClientRect() {
      return { top: 0, bottom: clientHeightValue, height: clientHeightValue };
    },
    appendChild(child) {
      if (child.parentNode && child.parentNode !== container) {
        child.parentNode.removeChild(child);
      }
      child.parentNode = container;
      children.push(child);
      container.clamp();
      return child;
    },
    removeChild(child) {
      const index = children.indexOf(child);
      if (index !== -1) {
        children.splice(index, 1);
      }
      child.parentNode = null;
      container.clamp();
      return child;
    },
    querySelectorAll(selector) {
      const className = selector.replace(/^\./, '');
      return children.filter((child) => String(child.className || '').split(/\s+/).includes(className));
    }
  };
  Object.defineProperty(container, 'textContent', {
    get() {
      return '';
    },
    set() {
      children.forEach((child) => {
        child.parentNode = null;
      });
      children.length = 0;
      scrollTopValue = 0;
    }
  });
  return container;
}

function makeAgentChatScrollNode(container, className, messageId, height) {
  const node = {
    className,
    height,
    parentNode: null,
    attributes: {},
    setAttribute(name, value) {
      node.attributes[name] = String(value);
    },
    getAttribute(name) {
      return Object.prototype.hasOwnProperty.call(node.attributes, name) ? node.attributes[name] : null;
    },
    getBoundingClientRect() {
      let top = 0;
      for (let i = 0; i < container.children.length; i++) {
        const sibling = container.children[i];
        if (sibling === node) {
          break;
        }
        top += sibling.height || 0;
      }
      top -= container.scrollTop;
      return { top, bottom: top + height, height };
    }
  };
  if (messageId !== '') {
    node.setAttribute('data-message-id', messageId);
  }
  return node;
}

function makeAgentChatScrollHarness(index, config) {
  const container = makeAgentChatScrollContainer(config.clientHeight || 300);
  const signatures = [
    'function scrollAgentChatToBottom() {',
    'function agentChatKeepAtBottom() {',
    'function syncAgentChatScroll(container, anchor) {',
    'function captureAgentChatScrollAnchor(container) {',
    'function findAgentChatMessageNode(container, messageId) {',
    'function restoreAgentChatScrollAnchor(container, anchor) {'
  ].concat(config.entrySignatures);
  const source = signatures.map((signature) => extractEmbeddedFunction(index, signature)).join('\n\n');
  const sandbox = {
    TicketboxTicketLogic: logic,
    byId(id) {
      if (id === 'agent-chat-messages') {
        return container;
      }
      return config.elements && config.elements[id] ? config.elements[id] : null;
    },
    syncAgentChatAttachButton() {}
  };
  if (config.setup) {
    config.setup(sandbox, container);
  }
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: config.filename });
  return { container, sandbox };
}

function makeAgentChatOpenScrollHarness(index, config) {
  const pages = (config.pages || []).slice();
  let pageIndex = 0;
  const input = { value: '', disabled: false };
  const { container, sandbox } = makeAgentChatScrollHarness(index, {
    clientHeight: config.clientHeight || 300,
    elements: {
      'agent-chat-input': input,
      'agent-chat-composer': {},
      'agent-chat-image-pick': {},
      'agent-chat-dialog': {}
    },
    entrySignatures: [
      'function newAgentChatState() {',
      'function currentAgentChatDraft() {',
      'function agentChatComposerDisabled() {',
      'function agentChatInputBlocked() {',
      'function syncAgentChatFollowBottom() {',
      'function agentChatMergedMessages() {',
      'function agentChatQueuedDisplayMessages() {',
      'function renderAgentChatMessages() {',
      'function renderAgentChatForms() {',
      'function updateAgentChatControls() {',
      'function openAgentChat(sessionId) {',
      'async function loadAgentChat(sessionId, reset) {',
      'async function loadOlderAgentChat() {',
      'async function refreshAgentChatAfterFormChange(rootId, state, formId) {'
    ],
    filename: 'index.htm#agent-chat-open-scroll',
    setup(sb, c) {
      sb.openedAgentChatSessionId = '';
      sb.openedAgentChatEntry = null;
      sb.openedAgentChatTitle = '';
      sb.agentChatEntrySeq = 0;
      sb.agentChatSeq = 0;
      sb.agentChatCommandsSeq = 0;
      sb.agentChats = null;
      sb.agentChatImageFlow = { reset() {} };
      sb.agentChatImages = [];
      sb.agentChatImageState = { pending: 0 };
      sb.clearAgentChatCommands = function () {};
      sb.clearAgentChatCommandMenu = function () {};
      sb.renderAgentChatImages = function () {};
      sb.renderAgentChatCompletions = function () {};
      sb.resetAgentChatContextUsage = function () {};
      sb.renderAgentChatTitle = function () {};
      sb.renderAgentChatHome = function () {};
      sb.renderAgentChatStatus = function () {};
      sb.renderAgentChatSubagentBadge = function () {};
      sb.renderAgentChats = function () {};
      sb.loadOpenedAgentChatEntry = function () {};
      sb.renderAgentChatError = function () {};
      sb.showDialog = function () {};
      sb.markAgentChatRead = function () {};
      sb.loadAgentChatCommands = function () {};
      sb.refreshAgentChats = function () {};
      sb.syncAgentChatForms = function () {};
      sb.removeAgentChatFormState = function (formId) {
        sb.agentChatState.pendingForms = (sb.agentChatState.pendingForms || []).filter(function (raw) {
          return !(raw && raw.id === formId);
        });
        delete sb.agentChatState.formPending[formId];
        delete sb.agentChatState.formValues[formId];
      };
      sb.agentChatMessageNode = function (message) {
        return makeAgentChatScrollNode(c, 'agent-chat-message', message.id, config.messageHeight || 200);
      };
      sb.renderAgentChatFormCard = function () {
        return makeAgentChatScrollNode(c, 'agent-chat-form-card', '', config.questionHeight || 400);
      };
      sb.requestData = config.requestData || function (url) {
        if (url.indexOf('/ticket/agent-chats/messages') !== 0) {
          return Promise.reject(new Error('unexpected request ' + url));
        }
        const page = pages[Math.min(pageIndex, pages.length - 1)];
        pageIndex += 1;
        return Promise.resolve(page);
      };
    }
  });
  return {
    container,
    sandbox,
    input,
    async settle() {
      await new Promise((resolve) => setImmediate(resolve));
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
}

function agentChatScrollPage(messages, pendingForms) {
  return {
    sessionId: 'ses_a',
    maxImages: 20,
    messages: messages.map((id, index) => ({ id, role: index % 2 === 0 ? 'user' : 'assistant', text: id, createdAt: index + 1 })),
    pendingForms: pendingForms || [],
    settledForms: []
  };
}

const agentChatScrollMessages = ['m1', 'm2', 'm3', 'm4', 'm5'];

test('embedded Agent Chat opens at the top of a tall pending question card and clamps a short card to the list bottom', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const tall = makeAgentChatOpenScrollHarness(index, {
    pages: [agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()])],
    questionHeight: 600
  });
  tall.sandbox.openAgentChat('ses_a');
  await tall.settle();
  assert.equal(tall.container.scrollHeight, 1600);
  assert.equal(tall.container.scrollTop, 1000, 'open must align the first pending question card top with the viewport top');
  assert.equal(tall.sandbox.agentChatState.followBottom, false);

  const short = makeAgentChatOpenScrollHarness(index, {
    pages: [agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()])],
    questionHeight: 100
  });
  short.sandbox.openAgentChat('ses_a');
  await short.settle();
  assert.equal(short.container.scrollHeight, 1100);
  assert.equal(short.container.scrollTop, 800, 'short question card must clamp to the normal bottom scroll position');
});

test('embedded Agent Chat opens at the bottom without a pending question and live refresh does not jump to the question start', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const arrival = makeAgentChatOpenScrollHarness(index, {
    pages: [
      agentChatScrollPage(agentChatScrollMessages, []),
      agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()])
    ],
    questionHeight: 600
  });
  arrival.sandbox.openAgentChat('ses_a');
  await arrival.settle();
  assert.equal(arrival.container.scrollTop, 700, 'chat without a pending question opens at the bottom');
  await arrival.sandbox.loadAgentChat('ses_a', false);
  await arrival.settle();
  assert.equal(arrival.sandbox.agentChatState.pendingForms.length, 1);
  assert.equal(arrival.container.scrollTop, 1300, 'live-arriving pending question must keep follow-bottom scroll, not jump to question start');

  const refresh = makeAgentChatOpenScrollHarness(index, {
    pages: [
      agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()]),
      agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()])
    ],
    questionHeight: 600
  });
  refresh.sandbox.openAgentChat('ses_a');
  await refresh.settle();
  assert.equal(refresh.container.scrollTop, 1000);
  refresh.container.scrollTop = 1150;
  refresh.sandbox.syncAgentChatFollowBottom();
  await refresh.sandbox.loadAgentChat('ses_a', false);
  await refresh.settle();
  assert.equal(refresh.container.scrollTop, 1150, 'refresh while open must keep scroll anchoring instead of jumping to question start');
});

test('embedded Agent Chat opens at the first pending question card when multiple Question Forms are pending', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const secondForm = Object.assign(sampleQuestionForm(), { id: 'frm_2' });
  const multi = makeAgentChatOpenScrollHarness(index, {
    pages: [agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm(), secondForm])],
    questionHeight: 600
  });
  multi.sandbox.openAgentChat('ses_a');
  await multi.settle();
  assert.equal(multi.container.scrollHeight, 2200);
  assert.equal(multi.container.scrollTop, 1000, 'open must align the first pending question card top');
});

test('embedded Agent Chat open question scroll survives a refresh that supersedes the initial load', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()]);
  const concurrent = makeAgentChatOpenScrollHarness(index, {
    pages: [page, page],
    questionHeight: 600
  });
  concurrent.sandbox.openAgentChat('ses_a');
  await concurrent.sandbox.loadAgentChat('ses_a', false);
  await concurrent.settle();
  assert.equal(concurrent.container.scrollTop, 1000, 'superseding refresh must still apply open question scroll');
  assert.equal(concurrent.sandbox.agentChatState.scrollToQuestionOnOpen, false);
});

test('embedded Agent Chat open question scroll applies after an initial load failure is retried', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()]);
  let calls = 0;
  const retry = makeAgentChatOpenScrollHarness(index, {
    questionHeight: 600,
    requestData(url) {
      calls += 1;
      if (calls === 1) {
        return Promise.reject(new Error('load failed'));
      }
      return Promise.resolve(page);
    }
  });
  retry.sandbox.openAgentChat('ses_a');
  await retry.settle();
  assert.equal(retry.sandbox.agentChatState.scrollToQuestionOnOpen, true);
  await retry.sandbox.loadAgentChat('ses_a', false);
  await retry.settle();
  assert.equal(retry.container.scrollTop, 1000, 'retry must still apply open question scroll');
  assert.equal(retry.sandbox.agentChatState.scrollToQuestionOnOpen, false);
});

test('embedded Agent Chat older-page load while open keeps the pending question anchored instead of jumping to its start', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = agentChatScrollPage(agentChatScrollMessages, [sampleQuestionForm()]);
  page.nextCursor = 'older-token';
  const older = agentChatScrollPage(['m0'], [sampleQuestionForm()]);
  older.nextCursor = null;
  const olderLoad = makeAgentChatOpenScrollHarness(index, {
    pages: [page, older],
    questionHeight: 600
  });
  olderLoad.sandbox.openAgentChat('ses_a');
  await olderLoad.settle();
  assert.equal(olderLoad.container.scrollTop, 1000);
  await olderLoad.sandbox.loadOlderAgentChat();
  await olderLoad.settle();
  assert.equal(olderLoad.container.scrollHeight, 1800);
  assert.equal(olderLoad.container.scrollTop, 1200, 'older page keeps the pending question anchored, not jumping to question start');
  const cards = olderLoad.container.querySelectorAll('.agent-chat-form-card');
  assert.equal(cards.length, 1);
  const cardTop = cards[0].getBoundingClientRect().top -
    olderLoad.container.getBoundingClientRect().top + olderLoad.container.scrollTop;
  assert.equal(cardTop, 1200);
});

test('embedded Agent Chat form refresh after open keeps user scroll instead of jumping to the question start', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const firstForm = Object.assign(sampleQuestionForm(), { id: 'frm_1' });
  const secondForm = Object.assign(sampleQuestionForm(), { id: 'frm_2' });
  const initial = agentChatScrollPage(agentChatScrollMessages, [firstForm, secondForm]);
  const after = agentChatScrollPage(agentChatScrollMessages, [secondForm]);
  const formRefresh = makeAgentChatOpenScrollHarness(index, {
    pages: [initial, after],
    questionHeight: 600
  });
  formRefresh.sandbox.openAgentChat('ses_a');
  await formRefresh.settle();
  assert.equal(formRefresh.container.scrollTop, 1000);
  formRefresh.container.scrollTop = 1150;
  formRefresh.sandbox.syncAgentChatFollowBottom();
  const state = formRefresh.sandbox.agentChatState;
  await formRefresh.sandbox.refreshAgentChatAfterFormChange('ses_a', state, 'frm_1');
  await formRefresh.settle();
  assert.equal(formRefresh.container.scrollTop, 550, 'form update keeps anchored scroll instead of jumping to question start');
});

test('embedded Agent Chat restores the composer as soon as the last pending Question Form is removed', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = sampleQuestionForm();
  let opened = false;
  const pendingReload = deferredPromise();
  const { sandbox } = makeAgentChatOpenScrollHarness(index, {
    pages: [agentChatScrollPage(agentChatScrollMessages, [form])],
    questionHeight: 600,
    requestData(url) {
      if (!opened) {
        opened = true;
        return Promise.resolve(agentChatScrollPage(agentChatScrollMessages, [form]));
      }
      return pendingReload.promise;
    }
  });
  sandbox.openAgentChat('ses_a');
  await new Promise((resolve) => setImmediate(resolve));
  await new Promise((resolve) => setImmediate(resolve));
  const composer = sandbox.byId('agent-chat-composer');
  const pick = sandbox.byId('agent-chat-image-pick');
  assert.equal(composer.hidden, true);
  assert.equal(pick.hidden, true);
  const state = sandbox.agentChatState;
  const refresh = sandbox.refreshAgentChatAfterFormChange('ses_a', state, form.id);
  assert.equal(composer.hidden, false, 'composer must return before the follow-up page reload finishes');
  assert.equal(pick.hidden, false, 'Add Images must return before the follow-up page reload finishes');
  pendingReload.resolve(agentChatScrollPage(agentChatScrollMessages, []));
  await refresh;
});

test('embedded Agent Chat question form option re-render preserves the visible message anchor and at-bottom scroll', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const { container, sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: ['function renderAgentChatForms() {'],
    filename: 'index.htm#agent-chat-form-scroll',
    setup(sandbox, container) {
      for (let i = 0; i < 5; i++) {
        container.appendChild(makeAgentChatScrollNode(container, 'agent-chat-message', 'm' + (i + 1), 200));
      }
      container.appendChild(makeAgentChatScrollNode(container, 'agent-chat-form-card', '', 400));
      sandbox.document = {
        createElement() {
          return makeAgentChatScrollNode(container, 'agent-chat-form-card', '', 400);
        }
      };
      sandbox.agentChatState = {
        pendingForms: [sampleQuestionForm()],
        formValues: {},
        formFieldErrors: {},
        formErrors: {},
        formPending: {}
      };
      sandbox.renderAgentChatFormCard = function () {
        return makeAgentChatScrollNode(container, 'agent-chat-form-card', '', 400);
      };
    }
  });

  container.scrollTop = 900;
  sandbox.renderAgentChatForms();
  assert.equal(container.scrollTop, 900, 'option re-render must keep the visible message anchor');

  container.scrollTop = container.scrollHeight - container.clientHeight;
  assert.equal(container.scrollTop, 1100);
  sandbox.renderAgentChatForms();
  assert.equal(container.scrollTop, container.scrollHeight - container.clientHeight, 'at-bottom re-render must stay at bottom');
});

test('embedded Agent Chat answer submission preserves the visible message anchor or bottom position across its refresh', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(
    extractEmbeddedFunction(index, 'async function dismissAgentChatForm(formId) {'),
    /await refreshAgentChatAfterFormChange\(rootId, state, formId\);/,
    'dismiss must share the post-form-change refresh helper'
  );
  const form = sampleQuestionForm();
  const runSubmission = async (initialScrollTop) => {
    const { container, sandbox } = makeAgentChatScrollHarness(index, {
      entrySignatures: [
        'async function refreshAgentChatAfterFormChange(rootId, state, formId) {',
        'async function submitAgentChatForm(formId) {'
      ],
      filename: 'index.htm#agent-chat-submit-scroll',
      setup(sandbox, container) {
        const appendMessages = () => {
          for (let i = 1; i <= 8; i++) {
            container.appendChild(makeAgentChatScrollNode(container, 'agent-chat-message', 'm' + i, 200));
          }
        };
        appendMessages();
        container.appendChild(makeAgentChatScrollNode(container, 'agent-chat-form-card', '', 400));
        const rerenderMessages = () => {
          container.textContent = '';
          appendMessages();
        };
        sandbox.openedAgentChatSessionId = 'ses_child';
        sandbox.agentChatState = {
          pendingForms: [form],
          formValues: {},
          formFieldErrors: {},
          formErrors: {},
          formPending: {}
        };
        sandbox.currentAgentChatFormView = function (formId) {
          return formId === form.id ? logic.agentChatFormView(form) : null;
        };
        sandbox.renderAgentChatForms = function () {};
        sandbox.removeAgentChatFormState = function () {
          sandbox.agentChatState.pendingForms = [];
        };
        sandbox.renderAgentChatMessages = rerenderMessages;
        sandbox.updateAgentChatControls = function () {};
        sandbox.loadAgentChat = function () {
          rerenderMessages();
          return Promise.resolve();
        };
        sandbox.postJson = function () {
          return Promise.resolve({});
        };
      }
    });
    container.scrollTop = initialScrollTop;
    await sandbox.submitAgentChatForm(form.id);
    return container;
  };

  const preserved = await runSubmission(900);
  assert.equal(preserved.scrollTop, 900, 'answer submission must keep the visible message anchor');

  const bottom = await runSubmission(1700);
  assert.equal(bottom.scrollTop, bottom.scrollHeight - bottom.clientHeight, 'answer submission at bottom must stay at bottom');
});

test('embedded Agent Chat dismiss posts directly without a confirm dialog', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = sampleQuestionForm();
  const posts = [];
  let confirms = 0;
  const { sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: [
      'async function refreshAgentChatAfterFormChange(rootId, state, formId) {',
      'async function dismissAgentChatForm(formId) {'
    ],
    filename: 'index.htm#agent-chat-dismiss-direct',
    setup(sandbox, container) {
      sandbox.openedAgentChatSessionId = 'ses_child';
      sandbox.agentChatState = {
        pendingForms: [form],
        formValues: {},
        formFieldErrors: {},
        formErrors: {},
        formPending: {}
      };
      sandbox.currentAgentChatFormView = function (formId) {
        return formId === form.id ? logic.agentChatFormView(form) : null;
      };
      sandbox.renderAgentChatForms = function () {};
      sandbox.removeAgentChatFormState = function (formId) {
        sandbox.agentChatState.pendingForms = (sandbox.agentChatState.pendingForms || []).filter(function (raw) {
          return !(raw && raw.id === formId);
        });
        delete sandbox.agentChatState.formPending[formId];
      };
      sandbox.renderAgentChatMessages = function () {};
      sandbox.updateAgentChatControls = function () {};
      sandbox.loadAgentChat = function () {
        return Promise.resolve();
      };
      sandbox.postJson = function (url, body) {
        posts.push({ url, body });
        return Promise.resolve({});
      };
      sandbox.askConfirm = function () {
        confirms += 1;
        return Promise.resolve(true);
      };
    }
  });
  await sandbox.dismissAgentChatForm(form.id);
  assert.equal(confirms, 0, 'dismiss must not open a confirm dialog');
  assert.equal(posts.length, 1);
  assert.equal(posts[0].url, '/ticket/agent-chats/forms/dismiss');
  assert.equal(posts[0].body.sessionId, form.sessionId);
  assert.equal(posts[0].body.formId, form.id);
  assert.equal(sandbox.agentChatState.pendingForms.length, 0);
});

test('embedded Agent Chat keeps the list at bottom after a layout shrink only while following the bottom', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const { container, sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: ['function agentChatKeepAtBottom() {'],
    filename: 'index.htm#agent-chat-layout-shrink',
    setup(sandbox, container) {
      for (let i = 1; i <= 4; i++) {
        container.appendChild(makeAgentChatScrollNode(container, 'agent-chat-message', 'm' + i, 200));
      }
      container.clientHeight = 300;
      sandbox.agentChatState = { followBottom: true };
    }
  });
  container.scrollTop = container.scrollHeight - container.clientHeight;
  assert.equal(container.scrollTop, 500);
  container.clientHeight = 269;
  sandbox.agentChatKeepAtBottom();
  assert.equal(container.scrollTop, 531, 'follow-bottom list must scroll to the new bottom after layout shrink');

  container.scrollTop = 150;
  sandbox.agentChatState.followBottom = false;
  container.clientHeight = 238;
  sandbox.agentChatKeepAtBottom();
  assert.equal(container.scrollTop, 150, 'scrolled-away list must keep its reading position across layout shrink');
});

test('embedded Agent Chat ignores scroll-up loading away from the top, without a cursor or while loading', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const requests = [];
  const { container, sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: ['function maybeLoadOlderAgentChat() {'],
    filename: 'index.htm#agent-chat-scroll-eligibility',
    setup(sb, c) {
      for (let i = 1; i <= 4; i++) {
        c.appendChild(makeAgentChatScrollNode(c, 'agent-chat-message', 'm' + i, 200));
      }
      c.clientHeight = 300;
      sb.AGENT_CHAT_LOAD_OLDER_DISTANCE_PX = 48;
      sb.openedAgentChatSessionId = 'ses_a';
      sb.agentChatSeq = 0;
      sb.agentChatState = {
        messages: [],
        nextCursor: 'older-token',
        loadingOlder: false,
        pendingForms: [],
        settledForms: []
      };
      sb.syncAgentChatForms = function () {};
      sb.renderAgentChatError = function () {};
      sb.updateAgentChatControls = function () {};
      sb.renderAgentChatMessages = function () {};
      sb.syncAgentChatScroll = function () {};
      sb.captureAgentChatScrollAnchor = function () { return null; };
      sb.requestData = function (url) {
        requests.push(url);
        return Promise.resolve({ sessionId: 'ses_a', messages: [], nextCursor: null, pendingForms: [], settledForms: [] });
      };
      sb.agentChatComposerDisabled = function () { return false; };
      sb.clearAgentChatCommandMenu = function () {};
      sb.renderAgentChatImages = function () {};
    }
  });
  container.scrollTop = 49;
  sandbox.maybeLoadOlderAgentChat();
  assert.equal(requests.length, 0, 'scroll position more than 48px from the top must not load older messages');
  container.scrollTop = 0;
  sandbox.agentChatState.nextCursor = null;
  sandbox.maybeLoadOlderAgentChat();
  assert.equal(requests.length, 0, 'missing older cursor must not request older messages');
  sandbox.agentChatState.nextCursor = 'older-token';
  sandbox.agentChatState.loadingOlder = true;
  sandbox.maybeLoadOlderAgentChat();
  assert.equal(requests.length, 0, 'in-progress older load must block scroll-triggered requests');
});

test('embedded Agent Chat loads older messages near the top, keeps the visible message anchored and blocks duplicates', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const requests = [];
  const errors = [];
  let resolveRequest = null;
  const { container, sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: ['function maybeLoadOlderAgentChat() {', 'async function loadOlderAgentChat() {'],
    filename: 'index.htm#agent-chat-scroll-load',
    setup(sb, c) {
      ['m2', 'm3'].forEach((id) => {
        c.appendChild(makeAgentChatScrollNode(c, 'agent-chat-message', id, 200));
      });
      c.clientHeight = 300;
      sb.AGENT_CHAT_LOAD_OLDER_DISTANCE_PX = 48;
      sb.openedAgentChatSessionId = 'ses_a';
      sb.agentChatSeq = 0;
      sb.agentChatState = {
        messages: [
          { id: 'm2', role: 'user', text: 'two', createdAt: 2 },
          { id: 'm3', role: 'assistant', text: 'three', createdAt: 3 }
        ],
        nextCursor: 'older-token',
        loadingOlder: false,
        pendingForms: [],
        settledForms: []
      };
      sb.syncAgentChatForms = function () {};
      sb.renderAgentChatError = function (err) { if (err) errors.push(err); };
      sb.updateAgentChatControls = function () {};
      sb.renderAgentChatMessages = function () {
        c.textContent = '';
        sb.agentChatState.messages.forEach(function (message) {
          c.appendChild(makeAgentChatScrollNode(c, 'agent-chat-message', message.id, 200));
        });
      };
      sb.requestData = function (url) {
        requests.push(url);
        return new Promise(function (resolve) {
          resolveRequest = resolve;
        });
      };
    }
  });
  container.scrollTop = 48;
  const pending = sandbox.maybeLoadOlderAgentChat();
  assert.equal(requests.length, 1, 'scrolling within 48px of the top must request the older page');
  assert.equal(requests[0], '/ticket/agent-chats/messages?sessionId=ses_a&cursor=older-token');
  assert.equal(sandbox.agentChatState.loadingOlder, true);
  sandbox.maybeLoadOlderAgentChat();
  assert.equal(requests.length, 1, 'an older-page request in progress must block duplicate requests');
  resolveRequest({
    sessionId: 'ses_a',
    messages: [
      { id: 'm0', role: 'user', text: 'zero', createdAt: 0 },
      { id: 'm1', role: 'assistant', text: 'one', createdAt: 1 }
    ],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  });
  await pending;
  assert.equal(sandbox.agentChatState.loadingOlder, false);
  assert.equal(container.scrollTop, 448, 'older page must keep the previously visible message anchored');
  assert.equal(errors.length, 0);
});

test('embedded Agent Chat shows the error row after an older-page failure and allows a later scroll to retry', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const failures = [];
  let requestCount = 0;
  const { container, sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: ['function maybeLoadOlderAgentChat() {', 'async function loadOlderAgentChat() {'],
    filename: 'index.htm#agent-chat-scroll-failure',
    setup(sb, c) {
      for (let i = 1; i <= 4; i++) {
        c.appendChild(makeAgentChatScrollNode(c, 'agent-chat-message', 'm' + i, 200));
      }
      c.clientHeight = 300;
      sb.AGENT_CHAT_LOAD_OLDER_DISTANCE_PX = 48;
      sb.openedAgentChatSessionId = 'ses_a';
      sb.agentChatSeq = 0;
      sb.agentChatState = {
        messages: [],
        nextCursor: 'older-token',
        loadingOlder: false,
        pendingForms: [],
        settledForms: []
      };
      sb.renderAgentChatError = function (err) {
        failures.push(err && err.message ? err.message : '');
      };
      sb.updateAgentChatControls = function () {};
      sb.requestData = function () {
        requestCount += 1;
        return Promise.reject(new Error('older page failed'));
      };
    }
  });
  container.scrollTop = 0;
  await sandbox.maybeLoadOlderAgentChat();
  assert.equal(requestCount, 1);
  assert.deepEqual(failures, ['older page failed']);
  assert.equal(sandbox.agentChatState.loadingOlder, false, 'older-page failure must clear the in-progress guard');
  container.scrollTop = 0;
  await sandbox.maybeLoadOlderAgentChat();
  assert.equal(requestCount, 2, 'a later scroll near the top must retry the older page');
});

test('embedded Agent Chat clears an in-flight older-page guard when a latest-page refresh supersedes it', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const { sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: ['async function loadAgentChat(sessionId, reset) {'],
    filename: 'index.htm#agent-chat-supersede-older-guard',
    setup(sb) {
      sb.openedAgentChatSessionId = 'ses_a';
      sb.agentChatSeq = 1;
      sb.agentChatState = {
        messages: [],
        live: logic.agentChatEmptyLive(),
        nextCursor: 'older-token',
        pendingForms: [],
        settledForms: [],
        historyAvailable: true,
        unavailable: false,
        loadingOlder: true
      };
      sb.syncAgentChatForms = function () {};
      sb.renderAgentChatMessages = function () {};
      sb.renderAgentChatError = function () {};
      sb.updateAgentChatControls = function () {};
      sb.requestData = function () {
        return Promise.resolve({
          sessionId: 'ses_a',
          messages: [{ id: 'm2', role: 'assistant', text: 'latest', createdAt: 2 }],
          nextCursor: null,
          pendingForms: [],
          settledForms: []
        });
      };
    }
  });
  await sandbox.loadAgentChat('ses_a', false);
  assert.equal(sandbox.agentChatState.loadingOlder, false, 'latest-page refresh must clear the older-page guard');
});

test('narrow Agents cards give every field row a uniform minimum height with centered label and value while Tickets text still wraps', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rules = narrowRules(index);
  const fieldRule = rules.find((rule) =>
    rule.selectors.includes('#agent-chats-table td[data-label]') && /min-height/.test(rule.body)
  );
  assert.ok(fieldRule, 'missing narrow Agents field row min-height rule');
  assert.match(fieldRule.body, /min-height:\s*22px/);
  assert.match(fieldRule.body, /align-items:\s*center/);

  const rowRule = rules.find((rule) => rule.selectors.includes('#agent-chats-table tbody tr'));
  assert.ok(rowRule, 'missing narrow Agents card row rule');
  assert.match(rowRule.body, /height:\s*auto/);
  assert.match(rowRule.body, /gap:\s*4px/);

  const ticketsRule = rules.find((rule) => rule.selectors.includes('#agent-chats-table td.agent-chat-ticket-titles'));
  assert.ok(ticketsRule, 'missing narrow Agents Tickets cell rule');
  assert.match(ticketsRule.body, /overflow-wrap:\s*anywhere/);

  const tdRule = rules.find((rule) => rule.selectors.includes('#agent-chats-table td'));
  assert.ok(tdRule, 'missing narrow Agents cell rule');
  assert.match(tdRule.body, /white-space:\s*normal/);
  const attachedRule = rules.find((rule) => rule.selectors.includes('#agent-chats-table td[data-label="Attached"]'));
  assert.ok(attachedRule, 'missing narrow Agents Attached cell hide rule');
  assert.match(attachedRule.body, /display:\s*none/);
  assert.equal(/#agent-chats-table td\.agent-chat-status-cell\s*\{[^}]*(?:height|min-height):/.test(narrowCss(index)), false, 'status cell must use the uniform labelled field row height');
});

test('formatTokenCount formats raw, k and M token counts', () => {
  assert.equal(logic.formatTokenCount(0), '0');
  assert.equal(logic.formatTokenCount(999), '999');
  assert.equal(logic.formatTokenCount(1000), '1.0k');
  assert.equal(logic.formatTokenCount(1234), '1.2k');
  assert.equal(logic.formatTokenCount(172738), '172.7k');
  assert.equal(logic.formatTokenCount(999949), '999.9k');
  assert.equal(logic.formatTokenCount(999950), '1.0M');
  assert.equal(logic.formatTokenCount(999999), '1.0M');
  assert.equal(logic.formatTokenCount(1000000), '1.0M');
  assert.equal(logic.formatTokenCount(2500000), '2.5M');
});

test('agentChatContextUsageView formats compact text, exact tooltip and hides non-positive usage', () => {
  assert.deepEqual(logic.agentChatContextUsageView({ usedTokens: 172738, limitTokens: 1000000 }), {
    text: '172.7k / 1.0M',
    tooltip: 'Context usage: 172,738 / 1,000,000 tokens (17.3%)',
    tone: 'default'
  });
  assert.deepEqual(logic.agentChatContextUsageView({ usedTokens: 500, limitTokens: 1000 }), {
    text: '500 / 1.0k',
    tooltip: 'Context usage: 500 / 1,000 tokens (50.0%)',
    tone: 'default'
  });
  [
    null,
    undefined,
    {},
    { usedTokens: 0, limitTokens: 1000 },
    { usedTokens: -1, limitTokens: 1000 },
    { usedTokens: 100, limitTokens: 0 },
    { usedTokens: '100', limitTokens: 1000 },
    { usedTokens: 100, limitTokens: null }
  ].forEach((usage) => {
    assert.equal(logic.agentChatContextUsageView(usage), null, JSON.stringify(usage));
  });
});

test('agentChatContextUsageView appends rounded cache hit percentage and cache tooltip detail', () => {
  assert.deepEqual(
    logic.agentChatContextUsageView({
      usedTokens: 60700,
      limitTokens: 1000000,
      inputTokens: 1028,
      cacheReadTokens: 57344,
      cacheWriteTokens: 2
    }),
    {
      text: '60.7k / 1.0M · 98% Cache',
      tooltip: 'Context usage: 60,700 / 1,000,000 tokens (6.1%) Cache hit: 98% (57,344 read of 58,374 input tokens)',
      tone: 'default'
    }
  );
  const rounded = logic.agentChatContextUsageView({
    usedTokens: 500,
    limitTokens: 1000,
    inputTokens: 1,
    cacheReadTokens: 2,
    cacheWriteTokens: 0
  });
  assert.equal(rounded.text, '500 / 1.0k · 67% Cache');
  assert.equal(
    rounded.tooltip,
    'Context usage: 500 / 1,000 tokens (50.0%) Cache hit: 67% (2 read of 3 input tokens)'
  );
  const zero = logic.agentChatContextUsageView({
    usedTokens: 500,
    limitTokens: 1000,
    inputTokens: 100,
    cacheReadTokens: 0,
    cacheWriteTokens: 0
  });
  assert.equal(zero.text, '500 / 1.0k · 0% Cache');
  assert.equal(
    zero.tooltip,
    'Context usage: 500 / 1,000 tokens (50.0%) Cache hit: 0% (0 read of 100 input tokens)'
  );
});

test('agentChatContextUsageView hides cache suffix when cache stats are absent or invalid', () => {
  const base = {
    text: '60.7k / 1.0M',
    tooltip: 'Context usage: 60,700 / 1,000,000 tokens (6.1%)',
    tone: 'default'
  };
  [
    { usedTokens: 60700, limitTokens: 1000000 },
    { usedTokens: 60700, limitTokens: 1000000, inputTokens: 1028, cacheReadTokens: 57344 },
    { usedTokens: 60700, limitTokens: 1000000, inputTokens: 0, cacheReadTokens: 0, cacheWriteTokens: 0 },
    { usedTokens: 60700, limitTokens: 1000000, inputTokens: -5, cacheReadTokens: 100, cacheWriteTokens: 0 },
    { usedTokens: 60700, limitTokens: 1000000, inputTokens: 100, cacheReadTokens: -1, cacheWriteTokens: 0 },
    { usedTokens: 60700, limitTokens: 1000000, inputTokens: 100, cacheReadTokens: 1, cacheWriteTokens: -1 },
    { usedTokens: 60700, limitTokens: 1000000, inputTokens: 100, cacheReadTokens: 1.5, cacheWriteTokens: 0 },
    { usedTokens: 60700, limitTokens: 1000000, inputTokens: '100', cacheReadTokens: 1, cacheWriteTokens: 0 }
  ].forEach((usage) => {
    assert.deepEqual(logic.agentChatContextUsageView(usage), base, JSON.stringify(usage));
  });
});

test('agentChatContextUsageView classifies tone by absolute used tokens with strict thresholds', () => {
  const tone = (usedTokens, limitTokens) => logic.agentChatContextUsageView({ usedTokens, limitTokens }).tone;
  assert.equal(tone(200000, 1000000), 'default');
  assert.equal(tone(200001, 1000000), 'warning');
  assert.equal(tone(300000, 1000000), 'warning');
  assert.equal(tone(300001, 1000000), 'danger');
  assert.equal(tone(200001, 10000000), 'warning');
  assert.equal(tone(300001, 10000000), 'danger');
  assert.deepEqual(logic.agentChatContextUsageView({ usedTokens: 200001, limitTokens: 1000000 }), {
    text: '200.0k / 1.0M',
    tooltip: 'Context usage: 200,001 / 1,000,000 tokens (20.0%)',
    tone: 'warning'
  });
  const cache = { inputTokens: 1028, cacheReadTokens: 57344, cacheWriteTokens: 2 };
  assert.deepEqual(logic.agentChatContextUsageView({ usedTokens: 200001, limitTokens: 1000000, ...cache }), {
    text: '200.0k / 1.0M · 98% Cache',
    tooltip: 'Context usage: 200,001 / 1,000,000 tokens (20.0%) Cache hit: 98% (57,344 read of 58,374 input tokens)',
    tone: 'warning'
  });
  assert.equal(logic.agentChatContextUsageView({ usedTokens: 300001, limitTokens: 1000000, ...cache }).tone, 'danger');
});

test('agentChatContextUsageUpdate replaces, retains on transient failures and clears on definitive unavailability', () => {
  const first = { usedTokens: 100, limitTokens: 1000 };
  const second = { usedTokens: 200, limitTokens: 1000 };
  assert.deepEqual(logic.agentChatContextUsageUpdate(null, { contextUsage: first }, false), first);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, { contextUsage: second }, false), second);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, { contextUsageError: true }, false), first);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, null, true), first);
  assert.deepEqual(logic.agentChatContextUsageUpdate(null, null, true), null);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, {}, false), null);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, { contextUsage: null }, false), null);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, { contextUsage: { usedTokens: 0, limitTokens: 0 } }, false), null);
  assert.deepEqual(logic.agentChatContextUsageUpdate(null, { contextUsage: { usedTokens: 0, limitTokens: 1000 } }, false), null);
});

test('agentChatContextUsageUpdate keeps cache fields and retains them on transient failures', () => {
  const first = {
    usedTokens: 100,
    limitTokens: 1000,
    inputTokens: 10,
    cacheReadTokens: 90,
    cacheWriteTokens: 0
  };
  assert.deepEqual(logic.agentChatContextUsageUpdate(null, { contextUsage: first }, false), first);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, { contextUsageError: true }, false), first);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, null, true), first);
  assert.deepEqual(logic.agentChatContextUsageUpdate(first, {}, false), null);
});

test('embedded Agent Chat footer places context usage left and groups Add Images and Close right', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  const footer = dialog[1].match(/<footer class="dialog-footer">([\s\S]*?)<\/footer>/);
  assert.ok(footer, 'missing agent-chat-dialog footer');
  const usage = footer[1].match(/<span\b[^>]*id="agent-chat-context-usage"[^>]*>[\s\S]*?<\/span>/);
  assert.ok(usage, 'missing context usage indicator in footer');
  assert.match(usage[0], /\bclass="agent-chat-context-usage"/);
  assert.match(usage[0], /\btabindex="0"/);
  assert.match(usage[0], /\brole="status"/);
  assert.match(usage[0], /\bhidden\b/);
  const actions = footer[1].match(/<div class="agent-chat-footer-actions">([\s\S]*?)<\/div>/);
  assert.ok(actions, 'missing right action group in footer');
  assert.match(actions[1], /id="agent-chat-image-pick"[\s\S]*id="agent-chat-image-file"[\s\S]*id="agent-chat-close"/);
  assert.ok(footer[1].indexOf(usage[0]) < footer[1].indexOf(actions[0]), 'usage must sit before the right action group');

  const pick = actions[1].match(/<button\b[^>]*\bid="agent-chat-image-pick"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(pick, 'missing agent-chat-image-pick button');
  assert.match(pick[0], /\bclass="[^"]*\bcopy-icon-button\b[^"]*"/);
  assert.match(pick[0], /\btype="button"/);
  assert.match(pick[0], /\bdisabled\b/);
  assert.match(pick[0], /aria-label="Add Images"/);
  assert.match(pick[0], /title="Add Images"/);
  assert.equal(pick[1].replace(/<[^>]*>/g, '').trim(), '', 'Add Images must be icon-only');
  const pickSvg = pick[1].match(/<svg\b([^>]*)>([\s\S]*?)<\/svg>/);
  assert.ok(pickSvg, 'Add Images must use an inline SVG icon');
  ['width="16"', 'height="16"', 'fill="none"', 'stroke="currentColor"', 'stroke-width="2"',
    'stroke-linecap="round"', 'stroke-linejoin="round"', 'aria-hidden="true"', 'focusable="false"'
  ].forEach((attr) => assert.match(pickSvg[1], new RegExp('\\b' + attr)));
  assert.match(pickSvg[2], /<rect\b/, 'picture icon must show a frame');
  assert.match(pickSvg[2], /<circle\b/, 'picture icon must show a sun or dot');
  assert.match(pickSvg[2], /<(?:path|polyline)\b/, 'picture icon must show a mountain line');

  const close = actions[1].match(/<button\b[^>]*\bid="agent-chat-close"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(close, 'missing agent-chat-close button');
  assert.match(close[0], /\bclass="[^"]*\bcopy-icon-button\b[^"]*"/);
  assert.match(close[0], /\btype="button"/);
  assert.equal(/\bdisabled\b/.test(close[0]), false, 'Close must stay enabled');
  assert.match(close[0], /aria-label="Close"/);
  assert.match(close[0], /title="Close"/);
  assert.equal(close[1].replace(/<[^>]*>/g, '').trim(), '', 'Close must be icon-only');
  const closeSvg = close[1].match(/<svg\b([^>]*)>([\s\S]*?)<\/svg>/);
  assert.ok(closeSvg, 'Close must use an inline SVG icon');
  ['width="16"', 'height="16"', 'fill="none"', 'stroke="currentColor"', 'stroke-width="2"',
    'stroke-linecap="round"', 'stroke-linejoin="round"', 'aria-hidden="true"', 'focusable="false"'
  ].forEach((attr) => assert.match(closeSvg[1], new RegExp('\\b' + attr)));
  const closeLines = [...closeSvg[2].matchAll(/<line\b([^>]*)>/g)].map((match) =>
    [...match[1].matchAll(/\b(x1|y1|x2|y2)="([^"]+)"/g)].reduce((attrs, attr) => {
      attrs[attr[1]] = attr[2];
      return attrs;
    }, {})
  ).map((line) => [line.x1 + ',' + line.y1, line.x2 + ',' + line.y2].sort().join(' ')).sort();
  assert.deepEqual(closeLines, ['18,18 6,6', '18,6 6,18'], 'Close icon must be two crossing diagonal lines');

  const iconButtonRule = index.match(/\.copy-icon-button\s*\{([^}]*)\}/);
  assert.ok(iconButtonRule, 'missing .copy-icon-button rule');
  assert.match(iconButtonRule[1], /padding:\s*4px/);
  assert.match(iconButtonRule[1], /line-height:\s*0/);
  const mobileFooterButtonRule = index.match(/@media \(max-width: 48rem\) \{[\s\S]*?#agent-chat-dialog \.agent-chat-footer-actions \.copy-icon-button\s*\{([^}]*)\}[\s\S]*?#agent-chat-dialog \.agent-chat-footer-actions \.copy-icon-button svg\s*\{([^}]*)\}/);
  assert.ok(mobileFooterButtonRule, 'missing mobile Agent Chat footer icon button rules');
  assert.match(mobileFooterButtonRule[1], /min-width:\s*44px/);
  assert.match(mobileFooterButtonRule[1], /min-height:\s*44px/);
  assert.match(mobileFooterButtonRule[1], /padding:\s*10px/);
  assert.match(mobileFooterButtonRule[2], /width:\s*20px/);
  assert.match(mobileFooterButtonRule[2], /height:\s*20px/);
  assert.match(index, /byId\('agent-chat-image-pick'\)\.addEventListener\('click'[\s\S]*?agentChatImageFlow\.canEnqueue\(\)[\s\S]*?byId\('agent-chat-image-file'\)\.click\(\)/);
  assert.match(index, /byId\('agent-chat-close'\)\.addEventListener\('click', closeAgentChat\);/);
  assert.match(index, /setImageInputsDisabled\(\s*'agent-chat-input',\s*'agent-chat-image-pick',\s*'agent-chat-image-file',\s*agentChatInputBlocked\(\)\s*\)/);
  assert.match(index, /byId\('agent-chat-image-pick'\)\.hidden = hasPendingForms;/);

  const usageRule = index.match(/\.agent-chat-context-usage\s*\{([^}]*)\}/);
  assert.ok(usageRule, 'missing .agent-chat-context-usage CSS rule');
  assert.match(usageRule[1], /margin-right:\s*auto/);
  assert.match(usageRule[1], /min-width:\s*0/);
  assert.match(usageRule[1], /overflow:\s*hidden/);
  assert.match(usageRule[1], /text-overflow:\s*ellipsis/);
  assert.match(usageRule[1], /white-space:\s*nowrap/);
  const actionsRule = index.match(/\.agent-chat-footer-actions\s*\{([^}]*)\}/);
  assert.ok(actionsRule, 'missing .agent-chat-footer-actions CSS rule');
  assert.match(actionsRule[1], /display:\s*flex/);
  assert.match(actionsRule[1], /align-items:\s*center/);
  assert.match(actionsRule[1], /gap:\s*8px/);
  assert.match(index, /\[hidden\]\s*\{\s*display:\s*none\s*!important;\s*\}/);
});

test('embedded Agent Chat context usage updates from entry loads, retains transients, clears definitively and resets on open and close', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const requests = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: {
      page: 1,
      size: 10,
      total: 1,
      chats: [{ sessionId: 'ses_a', sessionName: 'Chat A', running: false, attachedTicketIds: [] }]
    },
    requestData(url) {
      const deferred = deferredPromise();
      requests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  const usage = harness.contextUsage;
  const settle = () => new Promise((resolve) => setImmediate(resolve));

  harness.sandbox.openAgentChat('ses_a');
  assert.deepEqual(harness.requestUrls, ['/ticket/agent-chats/entry?sessionId=ses_a']);
  assert.equal(requests.length, 1);
  assert.equal(usage.hidden, true);
  assert.equal(usage.className, 'agent-chat-context-usage');

  requests[0].resolve({
    chat: { sessionId: 'ses_a', contextUsage: { usedTokens: 172738, limitTokens: 1000000 } }
  });
  await settle();
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '172.7k / 1.0M');
  assert.equal(usage.title, 'Context usage: 172,738 / 1,000,000 tokens (17.3%)');
  assert.equal(usage.getAttribute('aria-label'), 'Context usage: 172,738 / 1,000,000 tokens (17.3%)');
  assert.equal(usage.className, 'agent-chat-context-usage');

  const warning = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[1].resolve({ chat: { sessionId: 'ses_a', contextUsage: { usedTokens: 200001, limitTokens: 1000000 } } });
  await warning;
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '200.0k / 1.0M');
  assert.equal(usage.className, 'agent-chat-context-usage agent-chat-context-usage-warning');

  const transient = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[2].resolve({ chat: { sessionId: 'ses_a', contextUsageError: true } });
  await transient;
  assert.equal(usage.hidden, false, 'transient contextUsageError must retain the last value');
  assert.equal(usage.textContent, '200.0k / 1.0M');
  assert.equal(usage.className, 'agent-chat-context-usage agent-chat-context-usage-warning', 'transient contextUsageError must retain the tone class');

  const failed = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[3].reject(new Error('offline'));
  await failed;
  assert.equal(usage.hidden, false, 'entry request failure must retain the last value');
  assert.equal(usage.textContent, '200.0k / 1.0M');
  assert.equal(usage.className, 'agent-chat-context-usage agent-chat-context-usage-warning', 'entry request failure must retain the tone class');

  const replaced = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[4].resolve({ chat: { sessionId: 'ses_a', contextUsage: { usedTokens: 200000, limitTokens: 1000000 } } });
  await replaced;
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '200.0k / 1.0M');
  assert.equal(usage.title, 'Context usage: 200,000 / 1,000,000 tokens (20.0%)');
  assert.equal(usage.className, 'agent-chat-context-usage');

  const danger = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[5].resolve({ chat: { sessionId: 'ses_a', contextUsage: { usedTokens: 300001, limitTokens: 1000000 } } });
  await danger;
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '300.0k / 1.0M');
  assert.equal(usage.className, 'agent-chat-context-usage agent-chat-context-usage-danger');

  const boundary = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[6].resolve({ chat: { sessionId: 'ses_a', contextUsage: { usedTokens: 300000, limitTokens: 1000000 } } });
  await boundary;
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '300.0k / 1.0M');
  assert.equal(usage.className, 'agent-chat-context-usage agent-chat-context-usage-warning');

  const definitive = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[7].resolve({ chat: { sessionId: 'ses_a' } });
  await definitive;
  assert.equal(usage.hidden, true, 'definitive unavailability must hide the indicator');
  assert.equal(usage.textContent, '');
  assert.equal(harness.sandbox.openedAgentChatContextUsage, null);
  assert.equal(usage.className, 'agent-chat-context-usage', 'definitive unavailability must clear the tone class');

  const reopened = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[8].resolve({ chat: { sessionId: 'ses_a', contextUsage: { usedTokens: 300001, limitTokens: 1000000 } } });
  await reopened;
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '300.0k / 1.0M');
  assert.equal(usage.className, 'agent-chat-context-usage agent-chat-context-usage-danger');

  const beforeOpen = requests.length;
  harness.sandbox.openAgentChat('ses_b');
  assert.equal(usage.hidden, true, 'opening another Agent Chat must reset usage');
  assert.equal(usage.textContent, '');
  assert.equal(harness.sandbox.openedAgentChatContextUsage, null);
  assert.equal(usage.className, 'agent-chat-context-usage', 'opening another Agent Chat must reset the tone class');
  assert.equal(requests.length, beforeOpen + 1);
  assert.equal(requests[beforeOpen].url, '/ticket/agent-chats/entry?sessionId=ses_b');

  requests[beforeOpen].resolve({
    chat: { sessionId: 'ses_b', contextUsage: { usedTokens: 1000, limitTokens: 10000 } }
  });
  await settle();
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '1.0k / 10.0k');
  assert.equal(usage.className, 'agent-chat-context-usage');

  const invalid = harness.sandbox.loadOpenedAgentChatEntry('   ');
  await invalid;
  assert.equal(usage.hidden, true, 'blank session id must clear stale usage');
  assert.equal(usage.textContent, '');
  assert.equal(harness.sandbox.openedAgentChatContextUsage, null);
  assert.equal(usage.className, 'agent-chat-context-usage');

  const beforeClose = harness.sandbox.loadOpenedAgentChatEntry('ses_b');
  requests[beforeOpen + 1].resolve({
    chat: { sessionId: 'ses_b', contextUsage: { usedTokens: 1000, limitTokens: 10000 } }
  });
  await beforeClose;
  assert.equal(usage.hidden, false);
  assert.equal(usage.className, 'agent-chat-context-usage');
  harness.sandbox.closeAgentChat();
  assert.equal(usage.hidden, true, 'closing the Agent Chat must reset usage');
  assert.equal(usage.textContent, '');
  assert.equal(harness.sandbox.openedAgentChatContextUsage, null);
  assert.equal(usage.className, 'agent-chat-context-usage', 'closing the Agent Chat must reset the tone class');
});

test('embedded Agent Chat context usage renders cache suffix and tooltip and retains them on transient failures', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const requests = [];
  const harness = makeAgentChatOpenHarness(indexSource, {
    agentChats: {
      page: 1,
      size: 10,
      total: 1,
      chats: [{ sessionId: 'ses_a', sessionName: 'Chat A', running: false, attachedTicketIds: [] }]
    },
    requestData(url) {
      const deferred = deferredPromise();
      requests.push({ url, resolve: deferred.resolve, reject: deferred.reject });
      return deferred.promise;
    }
  });
  const usage = harness.contextUsage;
  const settle = () => new Promise((resolve) => setImmediate(resolve));
  const tooltip = 'Context usage: 60,700 / 1,000,000 tokens (6.1%) Cache hit: 98% (57,344 read of 58,374 input tokens)';

  harness.sandbox.openAgentChat('ses_a');
  requests[0].resolve({
    chat: {
      sessionId: 'ses_a',
      contextUsage: {
        usedTokens: 60700,
        limitTokens: 1000000,
        inputTokens: 1028,
        cacheReadTokens: 57344,
        cacheWriteTokens: 2
      }
    }
  });
  await settle();
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '60.7k / 1.0M · 98% Cache');
  assert.equal(usage.title, tooltip);
  assert.equal(usage.getAttribute('aria-label'), tooltip);
  assert.equal(usage.className, 'agent-chat-context-usage');

  const transient = harness.sandbox.loadOpenedAgentChatEntry('ses_a');
  requests[1].resolve({ chat: { sessionId: 'ses_a', contextUsageError: true } });
  await transient;
  assert.equal(usage.hidden, false, 'transient contextUsageError must retain the last rendered cache usage');
  assert.equal(usage.textContent, '60.7k / 1.0M · 98% Cache');
  assert.equal(usage.title, tooltip);
});

test('embedded Agent Chat context usage CSS maps warning and danger tones to theme text tokens', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const baseRule = index.match(/\.agent-chat-context-usage\s*\{([^}]*)\}/);
  assert.ok(baseRule, 'missing .agent-chat-context-usage CSS rule');
  assert.match(baseRule[1], /color:\s*var\(--text-muted\)/);
  const warningRule = index.match(/\.agent-chat-context-usage-warning\s*\{([^}]*)\}/);
  assert.ok(warningRule, 'missing .agent-chat-context-usage-warning CSS rule');
  assert.match(warningRule[1], /color:\s*var\(--warn-text\)/);
  const dangerRule = index.match(/\.agent-chat-context-usage-danger\s*\{([^}]*)\}/);
  assert.ok(dangerRule, 'missing .agent-chat-context-usage-danger CSS rule');
  assert.match(dangerRule[1], /color:\s*var\(--danger-text\)/);
});

test('onAgentChatEvent refresh reloads the opened entry while delta events do not', () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const source = extractEmbeddedFunction(indexSource, 'function onAgentChatEvent(event) {');
  const loads = [];
  const entryLoads = [];
  const reads = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    agentChatState: { live: logic.agentChatEmptyLive() },
    openedAgentChatSessionId: 'ses_a',
    document: { hidden: true },
    markAgentChatRead(id) {
      reads.push(id);
    },
    loadAgentChat(id, reset) {
      loads.push([id, reset]);
    },
    loadOpenedAgentChatEntry(id) {
      entryLoads.push(id);
    },
    renderAgentChatDeltaMessage() {},
    agentChatKeepAtBottom() {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#on-agent-chat-event' });

  sandbox.onAgentChatEvent({ data: { sessionId: 'ses_a', type: 'refresh' } });
  assert.deepEqual(loads, [['ses_a', false]]);
  assert.deepEqual(entryLoads, ['ses_a']);
  assert.deepEqual(reads, []);

  sandbox.onAgentChatEvent({
    data: { sessionId: 'ses_a', type: 'delta', assistantMessageId: 'm1', ordinal: 0, delta: 'x' }
  });
  assert.deepEqual(entryLoads, ['ses_a'], 'delta events must not reload entry usage');
});

test('embedded Agent Chat context usage update ignores malformed current values and keeps non-positive usage hidden', () => {
  assert.equal(logic.agentChatContextUsageUpdate({ usedTokens: 0, limitTokens: 1000 }, { contextUsageError: true }, false), null);
  assert.equal(logic.agentChatContextUsageView({ usedTokens: 1.5, limitTokens: 1000 }), null);
  assert.equal(logic.agentChatContextUsageView({ usedTokens: 100, limitTokens: 0.5 }), null);
});

test('agentChatMessageTime formats positive timestamps as local 24-hour HH:mm and rejects missing or invalid values', () => {
  assert.equal(logic.agentChatMessageTime(new Date(2026, 4, 3, 9, 5).getTime()), '09:05');
  assert.equal(logic.agentChatMessageTime(new Date(2026, 4, 3, 23, 59).getTime()), '23:59');
  assert.equal(logic.agentChatMessageTime(new Date(2026, 4, 3, 0, 0).getTime() + 1), '00:00');
  [0, -1, NaN, Infinity, -Infinity, null, undefined, '1700000000000', '', {}].forEach((value) => {
    assert.equal(logic.agentChatMessageTime(value), '', String(value));
  });
});

function renderAgentChatMessageNode(index, message) {
  const source = [
    extractEmbeddedFunction(index, 'function agentChatSettledFormNode(form) {'),
    extractEmbeddedFunction(index, 'function agentChatCompactionNode(message) {'),
    extractEmbeddedFunction(index, 'function agentChatMessageNode(message) {')
  ].join('\n\n');
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { createElement: fakeDomElement },
    window: {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-message-time' });
  return sandbox.agentChatMessageNode(message);
}

test('embedded Agent Chat shows local HH:mm inward of the role label with full date/time tooltip and omits time without a usable timestamp', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const timestamp = new Date(2026, 4, 3, 9, 5).getTime();

  const assistant = renderAgentChatMessageNode(index, {
    id: 'm1', role: logic.AGENT_CHAT_ROLE_ASSISTANT, text: 'hello', createdAt: timestamp, settledForms: []
  });
  const assistantRole = assistant.children.find((node) => node.className === 'agent-chat-role');
  assert.ok(assistantRole, 'assistant message must render a role header');
  assert.deepEqual(assistantRole.children.map((node) => node.className), ['agent-chat-role-label', 'agent-chat-role-time']);
  assert.equal(assistantRole.children[0].textContent, 'Assistant');
  assert.equal(assistantRole.children[1].textContent, '09:05');
  assert.equal(assistantRole.children[1].title, logic.formatTime(timestamp));

  const user = renderAgentChatMessageNode(index, {
    id: 'm2', role: logic.AGENT_CHAT_ROLE_USER, text: 'hi', createdAt: timestamp, settledForms: []
  });
  const userRole = user.children.find((node) => node.className === 'agent-chat-role');
  assert.ok(userRole, 'user message must render a role header');
  assert.deepEqual(userRole.children.map((node) => node.className), ['agent-chat-role-time', 'agent-chat-role-label']);
  assert.equal(userRole.children[0].textContent, '09:05');
  assert.equal(userRole.children[0].title, logic.formatTime(timestamp));
  assert.equal(userRole.children[1].textContent, 'User');

  [0, -1, NaN, Infinity, undefined, null, 'bad'].forEach((createdAt) => {
    const node = renderAgentChatMessageNode(index, {
      id: 'm3', role: logic.AGENT_CHAT_ROLE_ASSISTANT, text: 'live', createdAt, settledForms: []
    });
    const role = node.children.find((child) => child.className === 'agent-chat-role');
    assert.ok(role, 'role header must still render for ' + String(createdAt));
    assert.equal(
      flattenFakeDom(role).some((child) => child.className === 'agent-chat-role-time'),
      false,
      'no time element for ' + String(createdAt)
    );
  });

  const toolOnly = renderAgentChatMessageNode(index, {
    id: 'm4',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: '',
    createdAt: timestamp,
    settledForms: [{ id: 'q1', statusLabel: 'Answered', questions: [{ title: 'T', prompt: '', answers: ['A'] }] }]
  });
  assert.equal(
    flattenFakeDom(toolOnly).some((node) => node.className === 'agent-chat-role' || node.className === 'agent-chat-role-time'),
    false,
    'tool-only messages must not render a role header or time'
  );

  const compaction = renderAgentChatMessageNode(index, {
    id: 'm5', role: logic.AGENT_CHAT_ROLE_COMPACTION, text: 'summary', createdAt: timestamp, settledForms: []
  });
  assert.equal(
    flattenFakeDom(compaction).some((node) => node.className === 'agent-chat-role-time'),
    false,
    'compaction cards must not render a role time'
  );
  assert.ok(flattenFakeDom(compaction).some((node) => node.className === 'agent-chat-compaction-card'));
});

function renderAgentChatMessageNodeWithPreview(index, message) {
  const source = [
    extractEmbeddedFunction(index, 'function agentChatSettledFormNode(form) {'),
    extractEmbeddedFunction(index, 'function agentChatCompactionNode(message) {'),
    extractEmbeddedFunction(index, 'function agentChatMessageImagesNode(images) {'),
    extractEmbeddedFunction(index, 'function imageThumbOpenNode(image, fallbackLabel) {'),
    extractEmbeddedFunction(index, 'function agentChatMessageNode(message) {'),
    extractEmbeddedFunction(index, 'function openImagePreview(image) {')
  ].join('\n\n');
  const previewTitle = makeQuestionFormNode('h2');
  const previewImage = makeQuestionFormNode('img');
  const previewDialog = makeQuestionFormNode('dialog');
  const elements = {
    'image-preview-title': previewTitle,
    'image-preview-image': previewImage,
    'image-preview-dialog': previewDialog
  };
  const openedDialogs = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { createElement: makeQuestionFormNode },
    window: {},
    byId(id) {
      return elements[id] || null;
    },
    showDialog(dialog) {
      openedDialogs.push(dialog);
    }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-message-images' });
  return {
    node: sandbox.agentChatMessageNode(message),
    sandbox,
    previewTitle,
    previewImage,
    previewDialog,
    openedDialogs
  };
}

test('embedded Agent Chat renders image thumbnails below user and queued bubbles and opens the preview dialog', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const shot = {
    id: 'm1:0',
    filename: 'shot.png',
    contentType: 'image/png',
    size: 10,
    url: '/ticket/agent-chats/image?sessionId=ses_a&messageId=m1&index=0'
  };
  const second = {
    id: 'm1:1',
    filename: 'second.jpg',
    contentType: 'image/jpeg',
    size: 20,
    url: '/ticket/agent-chats/image?sessionId=ses_a&messageId=m1&index=1'
  };
  const user = renderAgentChatMessageNodeWithPreview(index, {
    id: 'm1',
    role: logic.AGENT_CHAT_ROLE_USER,
    text: 'Look [image1] [image2]',
    createdAt: 0,
    settledForms: [],
    images: [shot, second]
  });
  const row = user.node.children.find((node) => String(node.className).split(/\s+/).includes('agent-chat-message-images'));
  assert.ok(row, 'user message with images must render an image row below the bubble');
  const bubbleIndex = user.node.children.findIndex((node) => node.className === 'agent-chat-bubble');
  const rowIndex = user.node.children.indexOf(row);
  assert.ok(rowIndex > bubbleIndex, 'image row must render below the user bubble');
  assert.equal(user.node.children[bubbleIndex].textContent, 'Look [image1] [image2]');
  assert.equal(row.children.length, 2);
  const nodes = flattenFakeDom(row);
  assert.equal(nodes.some((node) => String(node.className).split(/\s+/).includes('image-thumb-label')), false);
  assert.equal(nodes.some((node) => String(node.className).split(/\s+/).includes('image-thumb-remove')), false);
  const buttons = row.children.filter((node) => node.tagName === 'BUTTON' && node.className === 'image-thumb-open');
  assert.equal(buttons.length, 2);
  assert.equal(buttons[0].title, 'shot.png');
  assert.equal(buttons[0].getAttribute('aria-label'), 'Preview shot.png');
  const firstImage = buttons[0].children.find((node) => node.tagName === 'IMG');
  assert.ok(firstImage, 'thumbnail button must contain an img');
  assert.equal(firstImage.src, shot.url);
  assert.equal(firstImage.alt, 'shot.png');
  assert.equal(buttons[1].children.find((node) => node.tagName === 'IMG').src, second.url);
  assert.equal(buttons[1].children.find((node) => node.tagName === 'IMG').alt, 'second.jpg');

  buttons[0].click();
  assert.equal(user.openedDialogs.length, 1);
  assert.equal(user.openedDialogs[0], user.previewDialog);
  assert.equal(user.previewTitle.textContent, 'shot.png');
  assert.equal(user.previewImage.src, shot.url);
  assert.equal(user.previewImage.alt, 'shot.png');

  const queued = renderAgentChatMessageNodeWithPreview(index, {
    id: 'q1',
    role: logic.AGENT_CHAT_ROLE_USER,
    text: 'Images sent',
    createdAt: 0,
    queued: true,
    settledForms: [],
    images: [shot]
  });
  assert.ok(
    queued.node.children.find((node) => String(node.className).split(/\s+/).includes('agent-chat-message-images')),
    'queued user message with images must render an image row'
  );

  const assistant = renderAgentChatMessageNodeWithPreview(index, {
    id: 'm2',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: 'answer',
    createdAt: 0,
    settledForms: [],
    images: [shot]
  });
  assert.equal(
    flattenFakeDom(assistant.node).some((node) => String(node.className).split(/\s+/).includes('agent-chat-message-images')),
    false,
    'assistant message must not render an image row'
  );

  const compaction = renderAgentChatMessageNodeWithPreview(index, {
    id: 'm3',
    role: logic.AGENT_CHAT_ROLE_COMPACTION,
    text: 'summary',
    createdAt: 0,
    settledForms: [],
    images: [shot]
  });
  assert.equal(
    flattenFakeDom(compaction.node).some((node) => String(node.className).split(/\s+/).includes('agent-chat-message-images')),
    false,
    'compaction message must not render an image row'
  );

  const plain = renderAgentChatMessageNodeWithPreview(index, {
    id: 'm4',
    role: logic.AGENT_CHAT_ROLE_USER,
    text: 'plain',
    createdAt: 0,
    settledForms: []
  });
  assert.equal(
    flattenFakeDom(plain.node).some((node) => String(node.className).split(/\s+/).includes('agent-chat-message-images')),
    false,
    'user message without images must not render an image row'
  );
});

test('embedded Agent Chat role header lays out the time in the same row as the label with 11px normal muted styling', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const roleRule = index.match(/\n  \.agent-chat-role\s*\{([^}]*)\}/);
  assert.ok(roleRule, 'missing .agent-chat-role rule');
  assert.match(roleRule[1], /display:\s*flex/);
  assert.match(roleRule[1], /align-items:\s*baseline/);
  assert.match(roleRule[1], /gap:\s*4px/);
  assert.match(roleRule[1], /color:\s*var\(--text-muted\)/);
  assert.match(roleRule[1], /font-size:\s*12px/);
  assert.match(roleRule[1], /font-weight:\s*600/);

  const timeRule = index.match(/\n  \.agent-chat-role-time\s*\{([^}]*)\}/);
  assert.ok(timeRule, 'missing .agent-chat-role-time rule');
  assert.match(timeRule[1], /color:\s*var\(--text-muted\)/);
  assert.match(timeRule[1], /font-size:\s*11px/);
  assert.match(timeRule[1], /font-weight:\s*(?:400|normal)/);

  const desktop = desktopCss(index);
  assert.match(desktop, /\.agent-chat-message\.assistant \.agent-chat-role\s*\{[^}]*align-self:\s*flex-start/);
  assert.match(desktop, /\.agent-chat-message\.user \.agent-chat-role\s*\{[^}]*align-self:\s*flex-end/);
});

test('embedded Agent Chat keeps queuedMessages separate and replaces only on latest-page load', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const queued = (id, text, createdAt) => ({ id: id, role: 'user', text: text, createdAt: createdAt });
  const pages = [
    {
      sessionId: 'ses_a',
      maxImages: 20,
      messages: [{ id: 'm1', role: 'user', text: 'm1', createdAt: 1 }],
      queuedMessages: [queued('q1', 'first queued', 10), queued('q2', 'second queued', 20)],
      nextCursor: 'older',
      pendingForms: [],
      settledForms: []
    },
    {
      sessionId: 'ses_a',
      maxImages: 20,
      messages: [{ id: 'm0', role: 'user', text: 'm0', createdAt: 0 }],
      queuedMessages: [],
      nextCursor: null,
      pendingForms: [],
      settledForms: []
    },
    {
      sessionId: 'ses_a',
      maxImages: 20,
      messages: [{ id: 'm1', role: 'user', text: 'm1', createdAt: 1 }],
      queuedMessages: [queued('q3', 'latest queued', 30)],
      nextCursor: null,
      pendingForms: [],
      settledForms: []
    }
  ];
  const harness = makeAgentChatOpenScrollHarness(index, { pages: pages });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatState.messages.map((message) => message.id), ['m1']);
  assert.deepEqual(harness.sandbox.agentChatState.queuedMessages.map((message) => message.id), ['q1', 'q2']);

  await harness.sandbox.loadOlderAgentChat();
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatState.messages.map((message) => message.id), ['m0', 'm1']);
  assert.deepEqual(
    harness.sandbox.agentChatState.queuedMessages.map((message) => message.id),
    ['q1', 'q2'],
    'older page load must preserve the queued list'
  );

  await harness.sandbox.loadAgentChat('ses_a', false);
  await harness.settle();
  assert.deepEqual(
    harness.sandbox.agentChatState.queuedMessages.map((message) => message.id),
    ['q3'],
    'latest page load must replace the queued list'
  );
});

test('embedded Agent Chat full cursor traversal prunes delivered queued ids from older pages and renders each queued item once in order', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const makePages = () => [
    {
      sessionId: 'ses_a',
      maxImages: 20,
      messages: [
        { id: 'm4', role: 'user', text: 'm4', createdAt: 400 },
        { id: 'm5', role: 'assistant', text: 'm5', createdAt: 500 }
      ],
      queuedMessages: [
        { id: 'q1', role: 'user', text: 'queued one', createdAt: 300 },
        { id: 'q2', role: 'user', text: 'queued two', createdAt: 350 }
      ],
      nextCursor: 'older1',
      pendingForms: [],
      settledForms: []
    },
    {
      sessionId: 'ses_a',
      maxImages: 20,
      messages: [
        { id: 'm3', role: 'assistant', text: 'm3', createdAt: 200 },
        { id: 'q1', role: 'user', text: 'queued one delivered', createdAt: 300 }
      ],
      queuedMessages: [{ id: 'q_ignored', role: 'user', text: 'cursor page queued ignored', createdAt: 999 }],
      nextCursor: 'older2',
      pendingForms: [],
      settledForms: []
    },
    {
      sessionId: 'ses_a',
      maxImages: 20,
      messages: [
        { id: 'm2', role: 'user', text: 'm2', createdAt: 100 },
        { id: 'q2', role: 'user', text: 'queued two delivered', createdAt: 350 }
      ],
      queuedMessages: [],
      nextCursor: null,
      pendingForms: [],
      settledForms: []
    }
  ];
  const scenarios = [
    { name: 'current page anchor', scrollTop: 0, anchor: null },
    { name: 'delivered queued anchor', scrollTop: 400, anchor: null },
    {
      name: 'missing anchor',
      scrollTop: 0,
      anchor: { atBottom: false, messageId: 'm_deleted', offset: 0, scrollTop: 0, scrollHeight: 0 }
    },
    {
      name: 'older page anchor',
      scrollTop: 0,
      anchor: { atBottom: false, messageId: 'm3', offset: 0, scrollTop: 0, scrollHeight: 0 }
    },
    {
      name: 'empty anchor',
      scrollTop: 0,
      anchor: logic.agentChatScrollAnchor(0, 0, 300, '', 0)
    }
  ];
  for (const scenario of scenarios) {
    const harness = makeAgentChatOpenScrollHarness(index, {
      pages: makePages(),
      clientHeight: 300,
      messageHeight: 200
    });
    harness.sandbox.openAgentChat('ses_a');
    await harness.settle();
    if (scenario.anchor) {
      harness.sandbox.captureAgentChatScrollAnchor = function () { return scenario.anchor; };
    }
    harness.container.scrollTop = scenario.scrollTop;
    harness.sandbox.syncAgentChatFollowBottom();

    assert.deepEqual(
      harness.sandbox.agentChatState.queuedMessages.map((message) => message.id),
      ['q1', 'q2'],
      scenario.name + ': latest page queued list'
    );
    const latestIds = harness.container.children.map((node) => node.getAttribute('data-message-id'));
    assert.deepEqual(latestIds, ['m4', 'm5', 'q1', 'q2'], scenario.name + ': latest page render order');

    await harness.sandbox.loadOlderAgentChat();
    await harness.settle();
    assert.deepEqual(
      harness.sandbox.agentChatState.queuedMessages.map((message) => message.id),
      ['q2'],
      scenario.name + ': older page must drop delivered queued id q1 and keep q2'
    );
    const firstOlderIds = harness.container.children.map((node) => node.getAttribute('data-message-id'));
    assert.deepEqual(firstOlderIds, ['m3', 'q1', 'm4', 'm5', 'q2'], scenario.name + ': first older page order');
    assert.equal(firstOlderIds.filter((id) => id === 'q1').length, 1, scenario.name + ': q1 renders once');
    assert.equal(firstOlderIds.filter((id) => id === 'q2').length, 1, scenario.name + ': q2 renders once');
    assert.ok(Number.isFinite(harness.container.scrollTop) && harness.container.scrollTop >= 0, scenario.name + ': scrollTop stays valid');

    harness.container.scrollTop = 0;
    harness.sandbox.syncAgentChatFollowBottom();
    await harness.sandbox.loadOlderAgentChat();
    await harness.settle();
    assert.deepEqual(harness.sandbox.agentChatState.queuedMessages, [], scenario.name + ': second older page drops q2');
    const secondOlderIds = harness.container.children.map((node) => node.getAttribute('data-message-id'));
    assert.deepEqual(secondOlderIds, ['m2', 'q2', 'm3', 'q1', 'm4', 'm5'], scenario.name + ': second older page order');
    assert.equal(secondOlderIds.filter((id) => id === 'q1').length, 1, scenario.name + ': q1 still renders once');
    assert.equal(secondOlderIds.filter((id) => id === 'q2').length, 1, scenario.name + ': q2 still renders once');
  }
});

test('embedded Agent Chat renders queued user messages after live assistant deltas and before pending forms', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = {
    sessionId: 'ses_a',
    maxImages: 20,
    messages: [
      { id: 'm1', role: 'user', text: 'question', createdAt: 1 },
      { id: 'm2', role: 'assistant', text: 'answer', createdAt: 2 }
    ],
    queuedMessages: [
      { id: 'q1', role: 'user', text: 'first queued', createdAt: 10 },
      { id: 'q2', role: 'user', text: 'second queued', createdAt: 20 }
    ],
    nextCursor: null,
    pendingForms: [sampleQuestionForm()],
    settledForms: []
  };
  const harness = makeAgentChatOpenScrollHarness(index, { pages: [page, page] });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.sandbox.agentChatState.live = logic.agentChatApplyDelta(logic.agentChatEmptyLive(), {
    sessionId: 'ses_a', type: 'delta', assistantMessageId: 'live1', ordinal: 0, delta: 'streaming'
  });
  await harness.sandbox.loadAgentChat('ses_a', false);
  await harness.settle();
  const order = harness.container.children.map((node) => (
    node.className === 'agent-chat-form-card' ? 'form' : node.getAttribute('data-message-id')
  ));
  assert.deepEqual(order, ['m1', 'm2', 'live1', 'q1', 'q2', 'form']);
});

function makeAgentChatMessagesRenderHarness(index, state, config) {
  const options = config || {};
  const signatures = [
    'function newAgentChatState() {',
    'function agentChatMergedMessages() {',
    'function agentChatQueuedDisplayMessages() {',
    'function renderAgentChatMessages() {',
    'function agentChatMessageNode(message) {',
    'function agentChatToolPartNode(messageId, part) {',
    'function agentChatSettledFormNode(form) {',
    'function agentChatCompactionNode(message) {'
  ];
  if (options.withCancel) {
    signatures.push('async function cancelAgentChatMessage(messageId) {');
  }
  if (options.withErrorRow) {
    signatures.push(
      'function renderAgentChatSendError(message) {',
      'function renderAgentChatErrorRow() {',
      'function showError(id, message) {'
    );
  }
  const source = ['var expandedAgentChatTools = {};'].concat(
    signatures.map((signature) => extractEmbeddedFunction(index, signature))
  ).join('\n\n');
  const container = makeQuestionFormNode('div');
  container.id = 'agent-chat-messages';
  const input = makeQuestionFormNode('textarea');
  input.id = 'agent-chat-input';
  input.value = options.inputValue || '';
  const posts = [];
  const loads = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { createElement: makeQuestionFormNode },
    window: {},
    console: { warn() {} },
    byId(id) {
      if (id === 'agent-chat-messages') {
        return container;
      }
      if (id === 'agent-chat-input') {
        return input;
      }
      return null;
    },
    openedAgentChatSessionId: options.sessionId || 'ses_a',
    captureAgentChatScrollAnchor() { return null; },
    renderAgentChatForms() {},
    renderAgentChatCompletions() {},
    syncAgentChatScroll() {}
  };
  if (options.withCancel) {
    sandbox.openedAgentChatSessionId = options.sessionId || 'ses_cancel';
    sandbox.postJson = function (url, payload) {
      posts.push({ url: url, payload: payload });
      if (options.postJson) {
        return options.postJson(url, payload, posts.length);
      }
      return Promise.resolve(options.cancelResponse || { sessionId: 'ses_cancel', messageId: 'q1', cancelled: true, text: '' });
    };
    sandbox.loadAgentChat = function (id, reset) {
      loads.push({ id: id, reset: reset });
      return Promise.resolve();
    };
    sandbox.renderAgentChatSendError = function (message) {
      sandbox.agentChatState.sendErrorMessage = message || '';
    };
  }
  const errorRow = makeQuestionFormNode('div');
  errorRow.id = 'agent-chat-error-row';
  errorRow.hidden = true;
  const errorNode = makeQuestionFormNode('p');
  errorNode.id = 'agent-chat-error';
  const retryNode = makeQuestionFormNode('button');
  retryNode.id = 'agent-chat-retry';
  sandbox.byId = function (id) {
    if (id === 'agent-chat-messages') {
      return container;
    }
    if (id === 'agent-chat-input') {
      return input;
    }
    if (id === 'agent-chat-error-row') {
      return errorRow;
    }
    if (id === 'agent-chat-error') {
      return errorNode;
    }
    if (id === 'agent-chat-retry') {
      return retryNode;
    }
    return null;
  };
  sandbox.updateAgentChatControls = function () {};
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-queued-render' });
  if (!options.withErrorRow) {
    sandbox.renderAgentChatSendError = function (message) {
      sandbox.agentChatState.sendErrorMessage = message || '';
    };
  }
  sandbox.agentChatState = Object.assign(sandbox.newAgentChatState(), state);
  sandbox.renderAgentChatMessages();
  return {
    container: container,
    sandbox: sandbox,
    input: input,
    posts: posts,
    loads: loads,
    async settle() {
      await new Promise((resolve) => setImmediate(resolve));
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
}

test('embedded Agent Chat renders queued user bubbles with a bold uppercase QUEUED badge instead of a timestamp', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const timestamp = new Date(2026, 4, 3, 9, 5).getTime();
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [{ id: 'u1', role: logic.AGENT_CHAT_ROLE_USER, text: 'history user', createdAt: timestamp }],
    queuedMessages: [
      { id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'Images sent', createdAt: timestamp },
      { id: 'q2', role: logic.AGENT_CHAT_ROLE_USER, text: 'second queued', createdAt: timestamp }
    ],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  });
  assert.equal(harness.container.children.length, 3);

  const historyNode = harness.container.children[0];
  const historyRole = historyNode.children.find((node) => node.className === 'agent-chat-role');
  assert.deepEqual(historyRole.children.map((node) => node.className), ['agent-chat-role-time', 'agent-chat-role-label']);
  assert.equal(historyRole.children[0].textContent, '09:05');
  assert.equal(historyRole.children[1].textContent, 'User');

  const queuedNode = harness.container.children[1];
  assert.deepEqual(String(queuedNode.className).split(/\s+/), ['agent-chat-message', 'user']);
  const queuedRole = queuedNode.children.find((node) => node.className === 'agent-chat-role');
  assert.deepEqual(queuedRole.children.map((node) => node.className), ['agent-chat-role-queued', 'agent-chat-role-label', 'agent-chat-cancel']);
  assert.equal(queuedRole.children[0].textContent, 'QUEUED');
  assert.equal(queuedRole.children[1].textContent, 'User');
  assert.equal(queuedRole.children[2].textContent, 'Cancel');
  assert.equal(
    flattenFakeDom(queuedNode).some((node) => node.className === 'agent-chat-role-time'),
    false,
    'queued user message must not render a timestamp'
  );
  const queuedBubble = queuedNode.children.find((node) => node.className === 'agent-chat-bubble');
  assert.equal(queuedBubble.textContent, 'Images sent');
  assert.equal(harness.container.children[2].children.find((node) => node.className === 'agent-chat-bubble').textContent, 'second queued');

  const rule = index.match(/\n  \.agent-chat-role-queued\s*\{([^}]*)\}/);
  assert.ok(rule, 'missing .agent-chat-role-queued rule');
  assert.match(rule[1], /font-weight:\s*(?:700|bold)/);
});

test('embedded Agent Chat renders server queued messages then pending sends once without ids already rendered', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const timestamp = new Date(2026, 4, 3, 9, 5).getTime();
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [{ id: 'u1', role: logic.AGENT_CHAT_ROLE_USER, text: 'history user', createdAt: timestamp }],
    queuedMessages: [
      { id: 'u1', role: logic.AGENT_CHAT_ROLE_USER, text: 'duplicate history', createdAt: timestamp },
      { id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'first queued', createdAt: timestamp },
      { id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'duplicate queued', createdAt: timestamp }
    ],
    pendingSends: [
      { id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'duplicate pending', createdAt: timestamp, queued: true },
      { id: 'msg_pending', role: logic.AGENT_CHAT_ROLE_USER, text: 'pending prompt', createdAt: timestamp, queued: true }
    ],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  });
  assert.deepEqual(
    harness.container.children.map((node) => node.getAttribute('data-message-id')),
    ['u1', 'q1', 'msg_pending']
  );
  assert.deepEqual(
    harness.container.children.map((node) => node.children.find((child) => child.className === 'agent-chat-bubble').textContent),
    ['history user', 'first queued', 'pending prompt']
  );
  const pendingNode = harness.container.children[2];
  const pendingRole = pendingNode.children.find((node) => node.className === 'agent-chat-role');
  assert.deepEqual(pendingRole.children.map((node) => node.className), ['agent-chat-role-queued', 'agent-chat-role-label']);
  assert.equal(pendingRole.children[0].textContent, 'QUEUED');
  assert.equal(
    flattenFakeDom(pendingNode).some((node) => node.className === 'agent-chat-cancel'),
    false,
    'optimistic pending send must not render a Cancel button'
  );
  assert.equal(
    flattenFakeDom(harness.container.children[0]).some((node) => node.className === 'agent-chat-cancel'),
    false,
    'history user message must not render a Cancel button'
  );
});

test('embedded Agent Chat Cancel cancels a confirmed queued message, restores text and refreshes', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = deferredPromise();
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [],
    queuedMessages: [{ id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'queued message', createdAt: 10 }],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  }, {
    withCancel: true,
    sessionId: 'ses_cancel',
    inputValue: 'draft',
    postJson() {
      return pending.promise;
    }
  });
  const cancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  assert.ok(cancel, 'queued bubble must render Cancel');
  cancel.click();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages/cancel');
  assert.equal(harness.posts[0].payload.sessionId, 'ses_cancel');
  assert.equal(harness.posts[0].payload.messageId, 'q1');
  assert.equal(harness.sandbox.agentChatState.cancelPending, true);
  const pendingCancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  assert.equal(pendingCancel.disabled, true, 'cancel button must disable while request is pending');
  await harness.sandbox.cancelAgentChatMessage('q1');
  assert.equal(harness.posts.length, 1, 'pending cancel must not send a duplicate request');

  pending.resolve({ sessionId: 'ses_cancel', messageId: 'q1', cancelled: true, text: 'queued [image1] text' });
  await harness.settle();
  assert.equal(harness.input.value, 'draft\nqueued  text');
  assert.equal(harness.sandbox.agentChatState.cancelPending, false);
  assert.deepEqual(harness.loads, [{ id: 'ses_cancel', reset: false }], 'confirmed cancel refreshes the chat');
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
});

test('embedded Agent Chat Cancel treats cancelled false as a silent no-op that refreshes without changing composer', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [],
    queuedMessages: [{ id: 'q_delivered', role: logic.AGENT_CHAT_ROLE_USER, text: 'delivered', createdAt: 10 }],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  }, {
    withCancel: true,
    sessionId: 'ses_cancel',
    inputValue: 'draft',
    cancelResponse: { sessionId: 'ses_cancel', messageId: 'q_delivered', cancelled: false, text: 'must not restore' }
  });
  harness.sandbox.agentChatState.sendErrorMessage = '';
  const cancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  cancel.click();
  await harness.settle();
  assert.equal(harness.input.value, 'draft');
  assert.deepEqual(harness.loads, [{ id: 'ses_cancel', reset: false }]);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
  assert.equal(harness.sandbox.agentChatState.cancelPending, false);
});

test('embedded Agent Chat Cancel shows a request failure in the error state and keeps composer text', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [],
    queuedMessages: [{ id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'queued', createdAt: 10 }],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  }, {
    withCancel: true,
    withErrorRow: true,
    sessionId: 'ses_cancel',
    inputValue: 'draft',
    postJson() {
      return Promise.reject(new Error('OpenCode service is unavailable'));
    }
  });
  const cancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  cancel.click();
  await harness.settle();
  assert.equal(harness.input.value, 'draft');
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'OpenCode service is unavailable');
  assert.equal(harness.sandbox.byId('agent-chat-error-row').hidden, false);
  assert.equal(harness.sandbox.byId('agent-chat-error').textContent, 'OpenCode service is unavailable');
  assert.equal(harness.sandbox.agentChatState.cancelPending, false);
  assert.deepEqual(harness.loads, [], 'failed cancel must not refresh');
});

test('embedded Agent Chat Cancel ignores a response after the chat switches', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = deferredPromise();
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [],
    queuedMessages: [{ id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'queued', createdAt: 10 }],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  }, {
    withCancel: true,
    sessionId: 'ses_cancel',
    inputValue: 'draft',
    postJson() {
      return pending.promise;
    }
  });
  const cancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  cancel.click();
  harness.sandbox.openedAgentChatSessionId = 'ses_other';
  pending.resolve({ sessionId: 'ses_cancel', messageId: 'q1', cancelled: true, text: 'stale text' });
  await harness.settle();
  assert.equal(harness.input.value, 'draft');
  assert.deepEqual(harness.loads, []);
});

test('embedded Agent Chat Cancel ignores a response after the same session is reopened with a fresh state', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = deferredPromise();
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [],
    queuedMessages: [{ id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'queued', createdAt: 10 }],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  }, {
    withCancel: true,
    sessionId: 'ses_cancel',
    inputValue: 'draft',
    postJson() {
      return pending.promise;
    }
  });
  const cancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  cancel.click();
  harness.sandbox.agentChatState = harness.sandbox.newAgentChatState();
  pending.resolve({ sessionId: 'ses_cancel', messageId: 'q1', cancelled: true, text: 'stale text' });
  await harness.settle();
  assert.equal(harness.input.value, 'draft');
  assert.deepEqual(harness.loads, []);
});

test('embedded Agent Chat Cancel ignores a response after the chat closes', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = deferredPromise();
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [],
    queuedMessages: [{ id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'queued', createdAt: 10 }],
    pendingForms: [],
    live: logic.agentChatEmptyLive()
  }, {
    withCancel: true,
    sessionId: 'ses_cancel',
    inputValue: 'draft',
    postJson() {
      return pending.promise;
    }
  });
  const cancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  cancel.click();
  harness.sandbox.openedAgentChatSessionId = '';
  harness.sandbox.agentChatState = harness.sandbox.newAgentChatState();
  pending.resolve({ sessionId: 'ses_cancel', messageId: 'q1', cancelled: true, text: 'stale text' });
  await harness.settle();
  assert.equal(harness.input.value, 'draft');
  assert.deepEqual(harness.loads, []);
});

test('embedded Agent Chat Cancel restores text while pending Question Forms hide the composer', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: [],
    queuedMessages: [{ id: 'q1', role: logic.AGENT_CHAT_ROLE_USER, text: 'queued', createdAt: 10 }],
    pendingForms: [{ id: 'frm_1', sessionId: 'ses_cancel', title: 'Question', metadata: {}, fields: [] }],
    live: logic.agentChatEmptyLive()
  }, {
    withCancel: true,
    sessionId: 'ses_cancel',
    inputValue: '',
    cancelResponse: { sessionId: 'ses_cancel', messageId: 'q1', cancelled: true, text: 'restored while hidden' }
  });
  const cancel = flattenFakeDom(harness.container).find((node) => node.className === 'agent-chat-cancel');
  cancel.click();
  await harness.settle();
  assert.equal(harness.input.value, 'restored while hidden');
  assert.deepEqual(harness.loads, [{ id: 'ses_cancel', reset: false }]);
});

test('embedded Agent Chat pending Question Form action row is right-aligned at all widths and keeps Submit before Dismiss', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const rule = index.match(/\n  \.agent-chat-form-actions\s*\{([^}]*)\}/);
  assert.ok(rule, 'missing .agent-chat-form-actions rule');
  assert.match(rule[1], /display:\s*flex/);
  assert.match(rule[1], /flex-wrap:\s*wrap/);
  assert.match(rule[1], /gap:\s*8px/);
  assert.match(rule[1], /justify-content:\s*flex-end/);
  assert.match(desktopCss(index), /\.agent-chat-form-actions\s*\{[^}]*justify-content:\s*flex-end/);
  assert.equal(
    /\.agent-chat-form-actions\s*\{[^}]*justify-content/.test(narrowCss(index)),
    false,
    'narrow rules must not override the action row right alignment'
  );

  const source = [
    extractEmbeddedFunction(index, 'function agentChatFormQuestionIndexMap() {'),
    extractEmbeddedFunction(index, 'function renderAgentChatFormCard(view) {')
  ].join('\n\n');
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { createElement: fakeDomElement },
    agentChatState: { formValues: { frm_1: {} }, formPending: {}, formErrors: {} }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-form-actions' });
  const card = sandbox.renderAgentChatFormCard({ id: 'frm_1', title: 'Question', description: '', fields: [] });
  const actions = card.children.find((node) => node.className === 'agent-chat-form-actions');
  assert.ok(actions, 'missing action row');
  assert.deepEqual(actions.children.map((node) => node.textContent), ['Submit', 'Dismiss']);
});

// Seam: embedded Agent Chat pending Question Form DOM executed in a VM with a minimal fake DOM and stubbed network calls.

function makeQuestionFormNode(tagName) {
  let textContent = '';
  const listeners = {};
  const node = {
    tagName: String(tagName || 'DIV').toUpperCase(),
    id: '',
    className: '',
    htmlFor: '',
    type: '',
    value: '',
    checked: false,
    disabled: false,
    hidden: false,
    placeholder: '',
    title: '',
    step: '',
    min: '',
    max: '',
    target: '',
    rel: '',
    href: '',
    children: [],
    attributes: {},
    parentNode: null,
    appendChild(child) {
      if (child && child.parentNode && typeof child.parentNode.removeChild === 'function') {
        child.parentNode.removeChild(child);
      }
      if (child) {
        child.parentNode = node;
      }
      node.children.push(child);
      return child;
    },
    removeChild(child) {
      const index = node.children.indexOf(child);
      if (index !== -1) {
        node.children.splice(index, 1);
      }
      if (child) {
        child.parentNode = null;
      }
      return child;
    },
    setAttribute(name, value) {
      node.attributes[name] = String(value);
    },
    getAttribute(name) {
      return Object.prototype.hasOwnProperty.call(node.attributes, name) ? node.attributes[name] : null;
    },
    addEventListener(type, handler) {
      if (!listeners[type]) {
        listeners[type] = [];
      }
      listeners[type].push(handler);
    },
    dispatchEvent(event) {
      const evt = event || {};
      if (!evt.type) {
        evt.type = 'click';
      }
      (listeners[evt.type] || []).forEach((handler) => handler(evt));
      return true;
    },
    click() {
      node.dispatchEvent({ type: 'click', preventDefault() {}, stopPropagation() {} });
    },
    querySelectorAll(selector) {
      const matches = [];
      const visit = (current, isRoot) => {
        if (!isRoot) {
          if (selector.startsWith('.')) {
            const className = selector.slice(1);
            if (String(current.className || '').split(/\s+/).includes(className)) {
              matches.push(current);
            }
          } else if (selector === 'input[type="checkbox"]') {
            if (current.tagName === 'INPUT' && current.type === 'checkbox') {
              matches.push(current);
            }
          } else if (selector === 'input[type="radio"]') {
            if (current.tagName === 'INPUT' && current.type === 'radio') {
              matches.push(current);
            }
          }
        }
        (current.children || []).forEach((child) => visit(child, false));
      };
      visit(node, true);
      return matches;
    },
    querySelector(selector) {
      const matches = node.querySelectorAll(selector);
      return matches.length > 0 ? matches[0] : null;
    }
  };
  Object.defineProperty(node, 'textContent', {
    get() {
      return textContent;
    },
    set(value) {
      textContent = String(value);
      node.children.forEach((child) => {
        child.parentNode = null;
      });
      node.children = [];
    }
  });
  return node;
}

const QUESTION_FORM_EMBEDDED_FUNCTIONS = [
  'function syncAgentChatForms() {',
  'function currentAgentChatFormView(formId) {',
  'function agentChatFormQuestionIndexMap() {',
  'function agentChatFormDomId(view, field, suffix) {',
  'function configureAgentChatTextInput(input) {',
  'function setAgentChatFormValue(view, field, value, clearError) {',
  'function agentChatFormFieldLabel(view, field, controlId) {',
  'function agentChatFormFieldGroupLabel(field, controlId) {',
  'function appendAgentChatFormFieldDescription(wrap, field) {',
  'function agentChatFormOptionText(option) {',
  'function appendAgentChatFormFieldError(wrap, message) {',
  'function agentChatFormExternalNode(field) {',
  'function agentChatFormFieldControl(view, field, values, pending) {',
  'function renderAgentChatFormCard(view) {',
  'function renderAgentChatForms() {',
  'function captureAgentChatScrollAnchor(container) {',
  'function findAgentChatMessageNode(container, messageId) {',
  'function restoreAgentChatScrollAnchor(container, anchor) {',
  'function syncAgentChatScroll(container, anchor) {',
  'function agentChatKeepAtBottom() {',
  'function scrollAgentChatToBottom() {',
  'async function submitAgentChatForm(formId) {',
  'async function dismissAgentChatForm(formId) {'
];

function questionFormEmbeddedSource(indexSource) {
  return QUESTION_FORM_EMBEDDED_FUNCTIONS
    .map((signature) => extractEmbeddedFunction(indexSource, signature))
    .join('\n\n');
}

function makeQuestionFormHarness(indexSource, options) {
  const config = options || {};
  const source = questionFormEmbeddedSource(indexSource);
  const container = makeQuestionFormNode('div');
  container.id = 'agent-chat-messages';
  container.scrollTop = 0;
  container.scrollHeight = 0;
  container.clientHeight = 300;
  container.getBoundingClientRect = () => ({ top: 0, bottom: 300, height: 300 });
  const posts = [];
  const refreshes = [];
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: {
      createElement(tagName) {
        return makeQuestionFormNode(tagName);
      }
    },
    byId(id) {
      return id === 'agent-chat-messages' ? container : null;
    },
    openedAgentChatSessionId: config.sessionId || 'ses_root',
    agentChatState: Object.assign({
      messages: [],
      nextCursor: null,
      pendingForms: (config.forms || []).slice(),
      settledForms: [],
      formValues: config.formValues || {},
      formFieldErrors: {},
      formErrors: {},
      formPending: {},
      formQuestionIndex: {},
      historyAvailable: true,
      unavailable: false,
      loadingOlder: false,
      sending: false,
      followBottom: false,
      maxImages: 0
    }, config.state || {}),
    postJson(url, body) {
      posts.push({ url, body });
      if (config.postJson) {
        return config.postJson(url, body);
      }
      return Promise.resolve({});
    },
    refreshAgentChatAfterFormChange(rootId, state, formId) {
      refreshes.push({ rootId, formId });
      return Promise.resolve();
    },
    console: { warn() {} }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-question-form-pager' });
  return {
    sandbox,
    container,
    posts,
    refreshes,
    render() {
      sandbox.renderAgentChatForms();
    },
    card(formId) {
      const cards = container.querySelectorAll('.agent-chat-form-card');
      if (formId === undefined) {
        return cards.length > 0 ? cards[0] : null;
      }
      return cards.find((card) => card.getAttribute('data-form-id') === formId) || null;
    },
    settle() {
      return new Promise((resolve) => setImmediate(resolve));
    }
  };
}

function pagerQuestionForm() {
  return {
    id: 'frm_multi',
    sessionId: 'ses_root',
    title: 'Deploy plan',
    description: 'Choose deployment details',
    fields: [
      { key: 'env', type: 'string', title: 'Environment', description: 'Target environment', required: true, options: [{ value: 'dev', label: 'Dev' }, { value: 'prod', label: 'Prod' }], default: 'dev' },
      { key: 'count', type: 'integer', title: 'Count', description: 'How many', default: 2 }
    ]
  };
}

function singleQuestionForm() {
  return {
    id: 'frm_single',
    sessionId: 'ses_root',
    title: 'Single question',
    fields: [
      { key: 'name', type: 'string', title: 'Name' }
    ]
  };
}

test('embedded Agent Chat pending Question Form shows one question with header pager and no pager for a single question', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeQuestionFormHarness(index, { forms: [pagerQuestionForm(), singleQuestionForm()] });
  harness.render();

  const multi = harness.card('frm_multi');
  assert.ok(multi, 'missing multi-question card');
  const multiNodes = flattenFakeDom(multi);
  const header = multiNodes.find((node) => node.className === 'agent-chat-form-header');
  assert.ok(header, 'missing header');
  assert.equal(multiNodes.find((node) => node.className === 'agent-chat-form-title').textContent, 'Deploy plan');
  const pager = multiNodes.find((node) => node.className === 'agent-chat-form-pager');
  assert.ok(pager, 'missing header pager');
  const buttons = flattenFakeDom(pager).filter((node) => node.tagName === 'BUTTON');
  assert.deepEqual(buttons.map((button) => button.getAttribute('aria-label')), ['Previous question', 'Next question']);
  assert.equal(buttons[0].disabled, true, 'previous arrow is disabled on the first question');
  assert.equal(buttons[1].disabled, false, 'next arrow is enabled on the first question');
  const counter = flattenFakeDom(pager).find((node) => node.className === 'agent-chat-form-pager-counter');
  assert.ok(counter, 'missing pager counter');
  assert.equal(counter.textContent, '1 / 2');
  const fieldLabels = multiNodes.filter((node) => node.className === 'agent-chat-form-field-label');
  assert.deepEqual(fieldLabels.map((node) => node.textContent), ['Environment *']);
  assert.equal(multiNodes.some((node) => node.textContent === 'Count' || node.textContent === 'How many'), false);
  assert.equal(
    multiNodes.some((node) => node.className === 'agent-chat-form-actions'),
    false,
    'non-last question has no footer action row'
  );

  const single = harness.card('frm_single');
  assert.ok(single, 'missing single-question card');
  const singleNodes = flattenFakeDom(single);
  assert.equal(singleNodes.some((node) => node.className === 'agent-chat-form-pager'), false, 'single-question form has no pager');
  assert.equal(singleNodes.some((node) => node.className === 'agent-chat-form-pager-counter'), false, 'single-question form has no counter');
  assert.deepEqual(
    singleNodes.filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent),
    ['Name']
  );
  const singleActions = singleNodes.find((node) => node.className === 'agent-chat-form-actions');
  assert.deepEqual(singleActions.children.map((node) => node.textContent), ['Submit', 'Dismiss']);
});

test('embedded Agent Chat Question Form shows footer actions only on the last active question', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeQuestionFormHarness(index, {
    forms: [
      pagerQuestionForm(),
      singleQuestionForm(),
      {
        id: 'frm_zero',
        sessionId: 'ses_root',
        title: 'Zero active',
        fields: [{ key: 'hidden', type: 'string', title: 'Hidden', hidden: true }]
      }
    ]
  });
  harness.render();
  const cardNodes = (formId) => flattenFakeDom(harness.card(formId));
  const actionButtons = (formId) => cardNodes(formId)
    .filter((node) => node.tagName === 'BUTTON' && node.className !== 'agent-chat-form-pager-button');
  const actionLabels = (formId) => actionButtons(formId).map((node) => node.textContent);
  const pagerButton = (formId, label) => cardNodes(formId)
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === label);

  assert.deepEqual(actionLabels('frm_multi'), [], 'non-last question shows no footer actions');
  assert.equal(
    cardNodes('frm_multi').some((node) => node.className === 'agent-chat-form-actions'),
    false,
    'non-last question has no footer action row'
  );
  assert.deepEqual(actionLabels('frm_single'), ['Submit', 'Dismiss'], 'single-question form keeps Submit and Dismiss');
  assert.deepEqual(actionLabels('frm_zero'), ['Submit', 'Dismiss'], 'form with no active questions keeps Submit and Dismiss');

  pagerButton('frm_multi', 'Next question').click();
  assert.deepEqual(actionLabels('frm_multi'), ['Submit', 'Dismiss'], 'last active question shows Submit and Dismiss');
  pagerButton('frm_multi', 'Previous question').click();
  assert.deepEqual(actionLabels('frm_multi'), [], 'returning to an earlier question hides footer actions again');
});

test('embedded Agent Chat Question Form pager arrows move adjacent questions without wrapping', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeQuestionFormHarness(index, { forms: [pagerQuestionForm()] });
  harness.render();
  const pagerNodes = () => flattenFakeDom(harness.card('frm_multi'));
  const pager = () => pagerNodes().find((node) => node.className === 'agent-chat-form-pager');
  const buttons = () => flattenFakeDom(pager()).filter((node) => node.tagName === 'BUTTON');
  const counter = () => flattenFakeDom(pager()).find((node) => node.className === 'agent-chat-form-pager-counter').textContent;
  const labels = () => pagerNodes().filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent);

  buttons()[0].click();
  assert.equal(counter(), '1 / 2', 'disabled previous arrow at the first question must not navigate');

  buttons()[1].click();
  assert.equal(counter(), '2 / 2');
  assert.equal(buttons()[0].disabled, false);
  assert.equal(buttons()[1].disabled, true);
  assert.deepEqual(labels(), ['Count']);

  buttons()[1].click();
  assert.equal(counter(), '2 / 2', 'disabled next arrow at the last question must not wrap');

  buttons()[0].click();
  assert.equal(counter(), '1 / 2');
  assert.equal(buttons()[0].disabled, true);
  assert.equal(buttons()[1].disabled, false);
  assert.deepEqual(labels(), ['Environment *']);
});

test('embedded Agent Chat Question Form pager arrows navigate while required questions are unanswered', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = {
    id: 'frm_required',
    sessionId: 'ses_root',
    title: 'Required',
    fields: [
      { key: 'first', type: 'string', title: 'First', required: true },
      { key: 'second', type: 'string', title: 'Second', required: true }
    ]
  };
  const harness = makeQuestionFormHarness(index, { forms: [form] });
  harness.render();
  const cardNodes = () => flattenFakeDom(harness.card('frm_required'));
  const counter = () => cardNodes().find((node) => node.className === 'agent-chat-form-pager-counter').textContent;
  const labels = () => cardNodes().filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent);
  const pagerButton = (label) => cardNodes()
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === label);

  assert.equal(harness.sandbox.agentChatState.formValues.frm_required.first, '');
  assert.equal(counter(), '1 / 2');
  assert.deepEqual(labels(), ['First *']);
  assert.equal(pagerButton('Previous question').disabled, true);
  assert.equal(pagerButton('Next question').disabled, false, 'next arrow is enabled while the current required question is unanswered');

  pagerButton('Next question').click();
  assert.equal(counter(), '2 / 2');
  assert.deepEqual(labels(), ['Second *']);
  assert.equal(harness.sandbox.agentChatState.formValues.frm_required.second, '');
  assert.equal(pagerButton('Previous question').disabled, false);
  assert.equal(pagerButton('Next question').disabled, true);

  pagerButton('Previous question').click();
  assert.equal(counter(), '1 / 2');
  assert.deepEqual(labels(), ['First *']);
});

test('embedded Agent Chat Question Form pager arrow click keeps the chat transcript scroll position', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const { container, sandbox } = makeAgentChatScrollHarness(index, {
    entrySignatures: QUESTION_FORM_EMBEDDED_FUNCTIONS,
    filename: 'index.htm#agent-chat-question-pager-scroll',
    setup(sb, c) {
      for (let i = 1; i <= 5; i++) {
        c.appendChild(makeAgentChatScrollNode(c, 'agent-chat-message', 'm' + i, 200));
      }
      sb.document = {
        createElement(tagName) {
          const node = makeQuestionFormNode(tagName);
          node.height = 400;
          return node;
        }
      };
      sb.openedAgentChatSessionId = 'ses_root';
      sb.agentChatState = {
        pendingForms: [pagerQuestionForm()],
        formValues: {},
        formFieldErrors: {},
        formErrors: {},
        formPending: {},
        formQuestionIndex: {},
        followBottom: false
      };
    }
  });
  sandbox.renderAgentChatForms();
  assert.equal(container.scrollHeight, 1400);
  container.scrollTop = 900;
  const card = container.querySelectorAll('.agent-chat-form-card')[0];
  assert.ok(card, 'missing form card');
  const next = flattenFakeDom(card)
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === 'Next question');
  assert.ok(next, 'missing next arrow');
  next.click();
  assert.equal(container.scrollTop, 900, 'pager arrow click must keep the chat transcript scroll position');
  const updated = container.querySelectorAll('.agent-chat-form-card')[0];
  assert.equal(
    flattenFakeDom(updated).find((node) => node.className === 'agent-chat-form-pager-counter').textContent,
    '2 / 2',
    'pager arrow must switch to the next question'
  );
});

test('embedded Agent Chat Question Form gates Submit and Dismiss actions with posts on the last question', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeQuestionFormHarness(index, { forms: [pagerQuestionForm()] });
  harness.render();
  const cardNodes = () => flattenFakeDom(harness.card('frm_multi'));
  const buttons = () => flattenFakeDom(harness.card('frm_multi')).filter((node) => node.tagName === 'BUTTON');
  const actionButtons = () => buttons().filter((button) => button.className !== 'agent-chat-form-pager-button');

  assert.deepEqual(actionButtons().map((button) => button.textContent), [], 'first question shows no footer actions');
  cardNodes().find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === 'Next question').click();
  assert.ok(cardNodes().some((node) => node.textContent === '2 / 2'), 'must be on the second question');
  assert.deepEqual(actionButtons().map((button) => button.textContent), ['Submit', 'Dismiss']);

  actionButtons()[1].click();
  await harness.settle();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/forms/dismiss');
  assert.equal(harness.posts[0].body.formId, 'frm_multi');

  harness.sandbox.agentChatState.formPending.frm_multi = false;
  harness.render();
  actionButtons()[0].click();
  await harness.settle();
  assert.equal(harness.posts.length, 2);
  assert.equal(harness.posts[1].url, '/ticket/agent-chats/forms/reply');
  assert.deepEqual(harness.posts[1].body.answer, { env: 'dev', count: 2 });
});

test('embedded Agent Chat Question Form failed Submit jumps to the first invalid question with its error', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = pagerQuestionForm();
  form.fields.splice(1, 0, { key: 'token', type: 'string', title: 'Token', required: true });
  const harness = makeQuestionFormHarness(index, { forms: [form] });
  harness.render();
  const pagerButton = (label) => flattenFakeDom(harness.card('frm_multi'))
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === label);
  pagerButton('Next question').click();
  pagerButton('Next question').click();
  const cardNodes = () => flattenFakeDom(harness.card('frm_multi'));
  assert.ok(cardNodes().some((node) => node.className === 'agent-chat-form-pager-counter' && node.textContent === '3 / 3'));

  cardNodes().find((node) => node.tagName === 'BUTTON' && node.textContent === 'Submit').click();
  const hasClass = (node, name) => String(node.className || '').split(/\s+/).includes(name);
  assert.ok(cardNodes().some((node) => hasClass(node, 'agent-chat-form-error') && node.textContent === 'Please fix the highlighted fields.'));
  assert.equal(
    cardNodes().find((node) => node.className === 'agent-chat-form-pager-counter').textContent,
    '2 / 3',
    'failed Submit must jump to the first invalid active question'
  );
  assert.deepEqual(
    cardNodes().filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent),
    ['Token *']
  );
  assert.ok(cardNodes().some((node) => hasClass(node, 'agent-chat-form-field-error') && node.textContent === 'This field is required'));
  const actionLabels = () => cardNodes()
    .filter((node) => node.tagName === 'BUTTON' && node.className !== 'agent-chat-form-pager-button')
    .map((node) => node.textContent);
  assert.deepEqual(actionLabels(), [], 'failed Submit jumps away from the last question and hides footer actions');
  pagerButton('Next question').click();
  assert.ok(cardNodes().some((node) => node.className === 'agent-chat-form-pager-counter' && node.textContent === '3 / 3'));
  assert.deepEqual(actionLabels(), ['Submit', 'Dismiss'], 'returning to the last active question reveals Submit again');
});

test('embedded Agent Chat Question Form selecting a radio option stores the value, advances one active question and never submits', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = {
    id: 'frm_radio',
    sessionId: 'ses_root',
    title: 'Radio',
    fields: [
      { key: 'env', type: 'string', title: 'Env', options: [{ value: 'dev', label: 'Dev' }, { value: 'prod', label: 'Prod' }], default: 'dev' },
      { key: 'target', type: 'string', title: 'Target', options: [{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }] }
    ]
  };
  const harness = makeQuestionFormHarness(index, { forms: [form] });
  harness.render();
  const cardNodes = () => flattenFakeDom(harness.card('frm_radio'));
  const counter = () => cardNodes().find((node) => node.className === 'agent-chat-form-pager-counter').textContent;
  const labels = () => cardNodes().filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent);
  const actionLabels = () => cardNodes()
    .filter((node) => node.tagName === 'BUTTON' && node.className !== 'agent-chat-form-pager-button')
    .map((node) => node.textContent);
  const radio = (value) => cardNodes()
    .find((node) => node.tagName === 'INPUT' && node.type === 'radio' && node.value === value);

  assert.equal(counter(), '1 / 2');
  radio('prod').dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_radio.env, 'prod', 'selection is stored before moving');
  assert.equal(counter(), '2 / 2', 'selecting a radio option advances to the next active question');
  assert.deepEqual(labels(), ['Target']);
  assert.deepEqual(actionLabels(), ['Submit', 'Dismiss']);
  assert.equal(harness.posts.length, 0, 'selecting an option must not submit the form');
  assert.equal(harness.refreshes.length, 0, 'selecting an option must not refresh the form');

  radio('a').dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_radio.target, 'a');
  assert.equal(counter(), '2 / 2', 'selecting a radio option on the last active question stays there');
  assert.deepEqual(labels(), ['Target']);
  assert.deepEqual(actionLabels(), ['Submit', 'Dismiss']);
  assert.equal(harness.posts.length, 0, 'selecting an option on the last question must not submit the form');
});

test('embedded Agent Chat Question Form non-radio inputs never change the pager index', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = {
    id: 'frm_controls',
    sessionId: 'ses_root',
    title: 'Controls',
    fields: [
      { key: 'env', type: 'string', title: 'Env', options: [{ value: 'dev', label: 'Dev' }, { value: 'prod', label: 'Prod' }], custom: true },
      { key: 'features', type: 'multiselect', title: 'Features', options: [{ value: 'api', label: 'API' }] },
      { key: 'confirm', type: 'boolean', title: 'Confirm' },
      { key: 'count', type: 'integer', title: 'Count' },
      { key: 'note', type: 'string', title: 'Note' },
      { key: 'final', type: 'string', title: 'Final' }
    ]
  };
  const harness = makeQuestionFormHarness(index, { forms: [form] });
  harness.render();
  const cardNodes = () => flattenFakeDom(harness.card('frm_controls'));
  const counter = () => cardNodes().find((node) => node.className === 'agent-chat-form-pager-counter').textContent;
  const labels = () => cardNodes().filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent);
  const pagerButton = (label) => cardNodes()
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === label);

  assert.equal(counter(), '1 / 6');
  const customInput = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'text');
  customInput.value = 'custom-env';
  customInput.dispatchEvent({ type: 'input' });
  customInput.dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_controls.env, 'custom-env');
  assert.equal(counter(), '1 / 6', 'Other value input must not advance');
  assert.deepEqual(labels(), ['Env']);

  pagerButton('Next question').click();
  assert.equal(counter(), '2 / 6');
  const optionBox = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'checkbox');
  optionBox.checked = true;
  optionBox.dispatchEvent({ type: 'change' });
  assert.deepEqual(Array.from(harness.sandbox.agentChatState.formValues.frm_controls.features), ['api']);
  assert.equal(counter(), '2 / 6', 'multiselect checkbox must not advance');
  assert.deepEqual(labels(), ['Features']);

  pagerButton('Next question').click();
  assert.equal(counter(), '3 / 6');
  const booleanBox = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'checkbox');
  booleanBox.checked = true;
  booleanBox.dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_controls.confirm, true);
  assert.equal(counter(), '3 / 6', 'boolean checkbox must not advance');
  assert.deepEqual(labels(), ['Confirm']);

  pagerButton('Next question').click();
  assert.equal(counter(), '4 / 6');
  const numberInput = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'number');
  numberInput.value = '7';
  numberInput.dispatchEvent({ type: 'input' });
  numberInput.dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_controls.count, '7');
  assert.equal(counter(), '4 / 6', 'integer input must not advance');
  assert.deepEqual(labels(), ['Count']);

  pagerButton('Next question').click();
  assert.equal(counter(), '5 / 6');
  const textInput = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'text');
  textInput.value = 'hello';
  textInput.dispatchEvent({ type: 'input' });
  textInput.dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_controls.note, 'hello');
  assert.equal(counter(), '5 / 6', 'text input must not advance');
  assert.deepEqual(labels(), ['Note']);
});

test('embedded Agent Chat Question Form radio advance works again after going back and keeps forms independent', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const first = {
    id: 'frm_back',
    sessionId: 'ses_root',
    title: 'Back',
    fields: [
      { key: 'env', type: 'string', title: 'Env', options: [{ value: 'dev', label: 'Dev' }, { value: 'prod', label: 'Prod' }], default: 'dev' },
      { key: 'target', type: 'string', title: 'Target', options: [{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }] }
    ]
  };
  const second = {
    id: 'frm_independent',
    sessionId: 'ses_root',
    title: 'Other',
    fields: [
      { key: 'x', type: 'string', title: 'X', options: [{ value: 'p', label: 'P' }, { value: 'q', label: 'Q' }] },
      { key: 'y', type: 'string', title: 'Y' }
    ]
  };
  const harness = makeQuestionFormHarness(index, { forms: [first, second] });
  harness.render();
  const cardNodes = (formId) => flattenFakeDom(harness.card(formId));
  const counter = (formId) => cardNodes(formId).find((node) => node.className === 'agent-chat-form-pager-counter').textContent;
  const labels = (formId) => cardNodes(formId)
    .filter((node) => node.className === 'agent-chat-form-field-label')
    .map((node) => node.textContent);
  const radio = (formId, value) => cardNodes(formId)
    .find((node) => node.tagName === 'INPUT' && node.type === 'radio' && node.value === value);
  const pagerButton = (formId, label) => cardNodes(formId)
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === label);

  assert.equal(counter('frm_back'), '1 / 2');
  assert.equal(counter('frm_independent'), '1 / 2');

  radio('frm_back', 'prod').dispatchEvent({ type: 'change' });
  assert.equal(counter('frm_back'), '2 / 2');
  assert.equal(counter('frm_independent'), '1 / 2', 'advancing one form must not move another form');

  radio('frm_back', 'a').dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_back.target, 'a');
  pagerButton('frm_back', 'Previous question').click();
  assert.equal(counter('frm_back'), '1 / 2');
  assert.deepEqual(labels('frm_back'), ['Env']);

  radio('frm_back', 'dev').dispatchEvent({ type: 'change' });
  assert.equal(counter('frm_back'), '2 / 2', 'a changed pick on an earlier question advances again');
  assert.deepEqual(labels('frm_back'), ['Target']);
  assert.equal(harness.sandbox.agentChatState.formValues.frm_back.target, 'a', 'going back and changing an earlier answer keeps later answers');
  assert.equal(counter('frm_independent'), '1 / 2', 'the other form pager stays untouched');
  assert.equal(harness.posts.length, 0, 'radio selection must not submit any form');
});

test('embedded Agent Chat Question Form single-question radio form keeps its position and footer actions', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = {
    id: 'frm_single_radio',
    sessionId: 'ses_root',
    title: 'Single radio',
    fields: [
      { key: 'env', type: 'string', title: 'Env', options: [{ value: 'dev', label: 'Dev' }, { value: 'prod', label: 'Prod' }], default: 'dev' }
    ]
  };
  const harness = makeQuestionFormHarness(index, { forms: [form] });
  harness.render();
  const cardNodes = () => flattenFakeDom(harness.card('frm_single_radio'));
  const labels = () => cardNodes().filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent);
  const actionLabels = () => cardNodes()
    .filter((node) => node.tagName === 'BUTTON' && node.className !== 'agent-chat-form-pager-button')
    .map((node) => node.textContent);

  const radio = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'radio' && node.value === 'prod');
  radio.dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_single_radio.env, 'prod');
  assert.equal(cardNodes().some((node) => node.className === 'agent-chat-form-pager'), false, 'single-question form keeps no pager');
  assert.deepEqual(labels(), ['Env']);
  assert.deepEqual(actionLabels(), ['Submit', 'Dismiss']);
  assert.equal(harness.posts.length, 0);
});

test('embedded Agent Chat Question Form conditional questions update the pager count and clamp the current index', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const form = {
    id: 'frm_cond',
    sessionId: 'ses_root',
    title: 'Conditional',
    fields: [
      { key: 'env', type: 'string', title: 'Env', required: true, options: [{ value: 'dev', label: 'Dev' }, { value: 'prod', label: 'Prod' }], default: 'dev' },
      { key: 'note', type: 'string', title: 'Note', when: [{ key: 'env', op: 'eq', value: 'dev' }] },
      { key: 'confirm', type: 'boolean', title: 'Confirm' }
    ]
  };
  const harness = makeQuestionFormHarness(index, { forms: [form] });
  harness.render();
  const cardNodes = () => flattenFakeDom(harness.card('frm_cond'));
  const counter = () => cardNodes().find((node) => node.className === 'agent-chat-form-pager-counter').textContent;
  const labels = () => cardNodes().filter((node) => node.className === 'agent-chat-form-field-label').map((node) => node.textContent);
  const actionLabels = () => cardNodes()
    .filter((node) => node.tagName === 'BUTTON' && node.className !== 'agent-chat-form-pager-button')
    .map((node) => node.textContent);
  const pagerButton = (label) => cardNodes()
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === label);

  assert.equal(counter(), '1 / 3');
  assert.deepEqual(actionLabels(), [], 'non-last conditional question shows no footer actions');
  const prodRadio = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'radio' && node.value === 'prod');
  prodRadio.dispatchEvent({ type: 'change' });
  assert.equal(harness.sandbox.agentChatState.formValues.frm_cond.env, 'prod');
  assert.equal(counter(), '2 / 2', 'deactivating a conditional question still lands on the next active question');
  assert.deepEqual(labels(), ['Confirm']);
  assert.equal(pagerButton('Previous question').disabled, false);
  assert.equal(pagerButton('Next question').disabled, true);
  assert.deepEqual(actionLabels(), ['Submit', 'Dismiss'], 'the next active question is the last one and shows footer actions');

  pagerButton('Previous question').click();
  assert.equal(counter(), '1 / 2', 'deactivating a conditional question updates the total');
  assert.deepEqual(labels(), ['Env *']);
  assert.equal(pagerButton('Next question').disabled, false);
  assert.deepEqual(actionLabels(), [], 'shrinking the active list to two questions hides footer actions on the first');

  const devRadio = cardNodes().find((node) => node.tagName === 'INPUT' && node.type === 'radio' && node.value === 'dev');
  devRadio.dispatchEvent({ type: 'change' });
  assert.equal(counter(), '2 / 3', 'activating a conditional question advances to the next active question');
  assert.deepEqual(labels(), ['Note']);
  assert.deepEqual(actionLabels(), [], 'a new conditional question after the current question hides footer actions');

  pagerButton('Next question').click();
  assert.equal(counter(), '3 / 3');
  assert.deepEqual(labels(), ['Confirm']);
  assert.deepEqual(actionLabels(), ['Submit', 'Dismiss'], 'last active conditional question shows Submit and Dismiss');

  harness.sandbox.agentChatState.formValues.frm_cond.env = 'prod';
  harness.render();
  assert.equal(counter(), '2 / 2', 'index beyond the shortened active list clamps to the last question');
  assert.deepEqual(labels(), ['Confirm']);
  assert.equal(pagerButton('Next question').disabled, true);
  assert.deepEqual(actionLabels(), ['Submit', 'Dismiss'], 'clamped last question keeps footer actions visible');

  harness.sandbox.agentChatState.formValues.frm_cond.env = 'dev';
  harness.render();
  assert.equal(counter(), '2 / 3', 'reactivating a conditional question keeps the current index');
  assert.deepEqual(labels(), ['Note']);
  assert.deepEqual(actionLabels(), [], 'a new conditional question after the current question hides footer actions');
});

test('embedded Agent Chat Question Form keeps independent pager indexes across re-renders and refresh while new forms start first', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const first = pagerQuestionForm();
  const second = {
    id: 'frm_other',
    sessionId: 'ses_root',
    title: 'Other',
    fields: [
      { key: 'a', type: 'string', title: 'A' },
      { key: 'b', type: 'string', title: 'B' }
    ]
  };
  const harness = makeQuestionFormHarness(index, { forms: [first, second] });
  harness.render();
  const cardNodes = (formId) => flattenFakeDom(harness.card(formId));
  const counter = (formId) => {
    const node = cardNodes(formId).find((item) => item.className === 'agent-chat-form-pager-counter');
    return node ? node.textContent : '';
  };
  const pagerButton = (formId, label) => cardNodes(formId)
    .find((node) => node.tagName === 'BUTTON' && node.getAttribute('aria-label') === label);
  const actionLabels = (formId) => cardNodes(formId)
    .filter((node) => node.tagName === 'BUTTON' && node.className !== 'agent-chat-form-pager-button')
    .map((node) => node.textContent);

  assert.deepEqual(actionLabels('frm_multi'), [], 'first form starts on a non-last question with no footer actions');
  assert.deepEqual(actionLabels('frm_other'), [], 'second form starts on a non-last question with no footer actions');
  pagerButton('frm_multi', 'Next question').click();
  assert.equal(counter('frm_multi'), '2 / 2');
  assert.equal(counter('frm_other'), '1 / 2', 'switching one form must not change another form pager');
  assert.deepEqual(actionLabels('frm_multi'), ['Submit', 'Dismiss'], 'moving one form to its last question reveals footer actions there');
  assert.deepEqual(actionLabels('frm_other'), [], 'moving one form must not reveal footer actions in another form');

  harness.sandbox.agentChatState.pendingForms = [
    Object.assign({}, first, { title: 'Deploy plan refreshed' }),
    second
  ];
  harness.sandbox.syncAgentChatForms();
  harness.render();
  assert.equal(counter('frm_multi'), '2 / 2', 'pager index survives a pending-form data refresh for the same form');
  assert.equal(counter('frm_other'), '1 / 2');
  assert.deepEqual(actionLabels('frm_multi'), ['Submit', 'Dismiss']);
  assert.deepEqual(actionLabels('frm_other'), []);

  const countInput = cardNodes('frm_multi').find((node) => node.tagName === 'INPUT' && node.type === 'number');
  countInput.value = '3';
  countInput.dispatchEvent({ type: 'input' });
  countInput.dispatchEvent({ type: 'change' });
  assert.equal(counter('frm_multi'), '2 / 2', 'pager index survives re-render after editing');

  harness.sandbox.agentChatState.pendingForms = [second, {
    id: 'frm_new',
    sessionId: 'ses_root',
    title: 'New',
    fields: [
      { key: 'x', type: 'string', title: 'X' },
      { key: 'y', type: 'string', title: 'Y' }
    ]
  }];
  harness.sandbox.syncAgentChatForms();
  harness.render();
  assert.equal(counter('frm_new'), '1 / 2', 'a newly seen form starts at the first question');
  assert.equal(Object.prototype.hasOwnProperty.call(harness.sandbox.agentChatState.formQuestionIndex, 'frm_multi'), false, 'removed forms drop their pager index');
});

function makeAgentsHomeFilterHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function renderAgentHomeReset() {'),
    extractEmbeddedFunction(indexSource, 'function applyAgentHomeFilter() {'),
    extractEmbeddedFunction(indexSource, 'function resetAgentHomeFilter() {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChats(quiet, page) {'),
    extractEmbeddedFunction(indexSource, 'async function refreshAgentChats(quiet, page) {'),
    extractEmbeddedFunction(indexSource, 'function renderHomeFilterOptions(raw) {'),
    extractEmbeddedFunction(indexSource, 'async function loadHomeFilterOptions() {')
  ].join('\n\n');
  function makeElement(id) {
    let text = '';
    const element = {
      id: id || '',
      hidden: false,
      children: [],
      attributes: {},
      className: '',
      title: '',
      appendChild(child) {
        element.children.push(child);
        return child;
      },
      addEventListener() {},
      setAttribute(name, value) {
        element.attributes[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
      }
    };
    Object.defineProperty(element, 'textContent', {
      get() {
        return text;
      },
      set(value) {
        text = String(value);
        element.children = [];
      }
    });
    return element;
  }
  function makeSelect(id) {
    let value = '';
    const select = makeElement(id);
    Object.defineProperty(select, 'value', {
      get() {
        return value;
      },
      set(next) {
        value = String(next);
      }
    });
    return select;
  }
  const elements = {
    'filter-home': makeSelect('filter-home'),
    'agents-filter-home': makeSelect('agents-filter-home'),
    'agents-filter-reset': makeElement('agents-filter-reset')
  };
  elements['agents-filter-reset'].hidden = true;
  const requests = [];
  const ticketRefreshCalls = [];
  const agentPage = config.agentPage || { page: 1, size: logic.DEFAULT_LIST_PAGE_SIZE, total: 0 };
  const sandbox = {
    TicketboxTicketLogic: logic,
    byId(id) {
      if (!elements[id]) {
        elements[id] = makeElement(id);
      }
      return elements[id];
    },
    document: {
      createElement() {
        return makeElement('');
      }
    },
    homeFilterSeq: 0,
    requestData(url) {
      requests.push(url);
      if (config.requestData) {
        return config.requestData(url);
      }
      return Promise.resolve({ page: 1, size: logic.DEFAULT_LIST_PAGE_SIZE, total: 0, chats: [] });
    },
    console: { warn() {} },
    renderHomeFilterPlaceholder() {},
    renderReset() {},
    refresh(page) {
      ticketRefreshCalls.push(page);
      return Promise.resolve();
    },
    state: { tab: config.tab || logic.TAB_AGENTS, page: 1 },
    agentPage,
    agentChats: config.agentChats || null,
    agentChatsSeq: 0,
    agentChatPagePending: false,
    openedAgentChatSessionId: '',
    openedAgentChatEntry: null,
    showError() {},
    renderAgentChats() {},
    renderAgentChatPager() {},
    renderAgentChatTitle() {},
    renderAgentChatHome() {},
    renderAgentChatStatus() {},
    renderAgentChatSubagentBadge() {},
    loadOpenedAgentChatEntry() {
      return Promise.resolve();
    }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agents-home-filter' });
  return { sandbox, elements, requests, ticketRefreshCalls, agentPage };
}

test('embedded Agents Home filter populates Home Options with All homes first, keeps failure fallback, and hides the filter row on narrow layout', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const agentsView = index.match(/<section id="agents-view"[^>]*>[\s\S]*?<\/section>/)[0];
  const row = agentsView.match(/<div class="filters agents-filters">([\s\S]*?)<\/div>/);
  assert.ok(row, 'missing Agents Home filter row');
  const select = row[1].match(/<select\b[^>]*\bid="agents-filter-home"[^>]*>/);
  assert.ok(select, 'missing Agents Home select');
  assert.match(select[0], /aria-label="Home"/);
  const reset = row[1].match(/<button\b[^>]*\bid="agents-filter-reset"[^>]*>([\s\S]*?)<\/button>/);
  assert.ok(reset, 'missing Agents Reset button');
  assert.match(reset[0], /class="[^"]*copy-icon-button[^"]*"/);
  assert.match(reset[0], /\btype="button"/);
  assert.match(reset[0], /\bhidden\b/);
  assert.match(reset[0], /aria-label="Reset Home filter"/);
  assert.match(reset[0], /title="Reset Home filter"/);
  assert.match(reset[1], /<svg\b[^>]*aria-hidden="true"/);
  assert.equal(reset[1].replace(/<[^>]*>/g, '').trim(), '', 'Reset must be icon-only');

  assert.equal(row[1].includes('id="agents-discover"'), false, 'Agents filter row must not carry Discover');
  assert.equal((row[1].match(/<button\b/g) || []).length, 1, 'Agents filter row must hold only the Home filter and reset');

  const rules = narrowRules(index);
  const hiddenRow = rules.find((rule) =>
    /display:\s*none/.test(rule.body) &&
    rule.selectors.some((selector) => selector === '#agents-view .agents-filters' || selector === '.agents-filters')
  );
  assert.ok(hiddenRow, 'narrow layout must hide the Agents filter row');
  assert.ok(hiddenRow.selectors.includes('#agents-view .agents-filters'), 'narrow layout must hide the Agents filter row as before');
  const hiddenFilterControls = rules.find((rule) =>
    /display:\s*none/.test(rule.body) &&
    (rule.selectors.includes('#agents-view .agents-filters #agents-filter-home') ||
      rule.selectors.includes('#agents-view .agents-filters #agents-filter-reset'))
  );
  assert.equal(hiddenFilterControls, undefined, 'narrow layout must hide the whole Agents filter row, not only its controls');
  const hiddenDiscover = rules.find((rule) =>
    rule.selectors.some((selector) => selector.includes('agents-discover'))
  );
  assert.equal(hiddenDiscover, undefined, 'narrow layout must not hide or override the header Discover icon');

  const harness = makeAgentsHomeFilterHarness(index, {
    requestData(url) {
      if (url === '/home-option/list?page=1&size=200') {
        return Promise.resolve({
          homeOptions: [
            { id: 'b', name: 'portal' },
            { id: 'a', name: 'ticketbox' }
          ]
        });
      }
      return Promise.resolve({ page: 1, size: logic.DEFAULT_LIST_PAGE_SIZE, total: 0, chats: [] });
    }
  });
  await harness.sandbox.loadHomeFilterOptions();
  const agentsSelect = harness.elements['agents-filter-home'];
  assert.deepEqual(agentsSelect.children.map((option) => [option.value, option.textContent]), [
    ['', 'All homes'],
    ['portal', 'portal'],
    ['ticketbox', 'ticketbox']
  ]);
  assert.equal(agentsSelect.value, '');

  const failing = makeAgentsHomeFilterHarness(index, {
    requestData() {
      return Promise.reject(new Error('offline'));
    }
  });
  failing.sandbox.renderHomeFilterOptions(null);
  await failing.sandbox.loadHomeFilterOptions();
  const failingSelect = failing.elements['agents-filter-home'];
  assert.deepEqual(failingSelect.children.map((option) => [option.value, option.textContent]), [['', 'All homes']]);
  assert.equal(failingSelect.value, '');
  assert.deepEqual(failing.requests, ['/home-option/list?page=1&size=200']);
});

test('embedded Agents Home filter resets to page 1 on selection, keeps the filter on paging and refresh, and Reset clears it', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /byId\('agents-filter-home'\)\.addEventListener\('change', applyAgentHomeFilter\);/);
  assert.match(index, /byId\('agents-filter-reset'\)\.addEventListener\('click', resetAgentHomeFilter\);/);

  const harness = makeAgentsHomeFilterHarness(index, {
    agentPage: { page: 3, size: 10, total: 30 },
    requestData(url) {
      const parsed = new URL('http://ticketbox.test' + url);
      return Promise.resolve({
        page: Number(parsed.searchParams.get('page')),
        size: Number(parsed.searchParams.get('size')),
        total: 30,
        chats: []
      });
    }
  });
  const select = harness.elements['agents-filter-home'];
  const reset = harness.elements['agents-filter-reset'];

  select.value = '';
  harness.sandbox.renderAgentHomeReset();
  assert.equal(reset.hidden, true);

  select.value = 'ticketbox';
  await harness.sandbox.applyAgentHomeFilter();
  assert.equal(harness.sandbox.agentPage.page, 1);
  assert.equal(reset.hidden, false);
  assert.equal(harness.requests[0], '/ticket/agent-chats?page=1&size=10&home=ticketbox');

  await harness.sandbox.refreshAgentChats(false, 2);
  assert.equal(harness.sandbox.agentPage.page, 2);
  assert.equal(harness.requests[1], '/ticket/agent-chats?page=2&size=10&home=ticketbox');

  await harness.sandbox.refreshAgentChats(false);
  assert.equal(harness.requests[2], '/ticket/agent-chats?page=2&size=10&home=ticketbox');

  await harness.sandbox.resetAgentHomeFilter();
  assert.equal(select.value, '');
  assert.equal(reset.hidden, true);
  assert.equal(harness.sandbox.agentPage.page, 1);
  assert.equal(harness.requests[3], '/ticket/agent-chats?page=1&size=10');
});

// Seam: shared frontend logic for curated Agent Chat message completion suggestions.

test('agentChatMessageCompletions returns compact request completions in order', () => {
  assert.deepEqual(logic.agentChatMessageCompletions('Run `/compact` before implementation.'), ['/compact', 'compact and impl', 'impl without compact']);
  assert.deepEqual(logic.agentChatMessageCompletions('Run `/compact` now, then reply for implementation go-ahead.'), ['/compact', 'compact and impl', 'impl without compact']);
});

test('agentChatMessageCompletions accepts /compact only as a command token', () => {
  assert.deepEqual(logic.agentChatMessageCompletions('Run /compact before implementation.'), ['/compact', 'compact and impl', 'impl without compact']);
  assert.deepEqual(logic.agentChatMessageCompletions('Run ` /compact ` before implementation.'), ['/compact', 'compact and impl', 'impl without compact']);
  assert.deepEqual(logic.agentChatMessageCompletions('Run (/compact) before implementation.'), ['/compact', 'compact and impl', 'impl without compact']);
  assert.deepEqual(logic.agentChatMessageCompletions('Run https://compact before implementation.'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Run foo/compact before implementation.'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Run `https://compact` before implementation.'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Run /compacted before implementation.'), []);
});

test('agentChatMessageCompletions matches spec confirmation requests case-insensitively ignoring markdown and word boundaries', () => {
  assert.deepEqual(logic.agentChatMessageCompletions('Confirm spec and these seams?'), ['confirm spec']);
  assert.deepEqual(logic.agentChatMessageCompletions('**CONFIRM** the `Spec` please'), ['confirm spec']);
  assert.deepEqual(logic.agentChatMessageCompletions('Confirm _spec_ before work'), ['confirm spec']);
  assert.deepEqual(logic.agentChatMessageCompletions('confirmed spec'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Confirm specs'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Spec is confirmed'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Confirm the specification'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('reconfirm spec'), []);
});

test('agentChatMessageCompletions requires confirm and spec on the same line', () => {
  const message = [
    'Run `/compact` before implementation.',
    'Spec confirmed.',
    'The earlier check said: confirm retained.',
    'Record path: `.scratch/spec.md`'
  ].join('\n');
  assert.deepEqual(
    logic.agentChatMessageCompletions(message),
    ['/compact', 'compact and impl', 'impl without compact']
  );
  assert.deepEqual(logic.agentChatMessageCompletions('Confirm the seams with spec.md\nlater'), ['confirm spec']);
});

test('agentChatMessageCompletions matches handover and merge or squash approval requests', () => {
  assert.deepEqual(logic.agentChatMessageCompletions('**User Handover**'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Handover ready for the next agent.'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Approve to squash-merge into `main`?'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Approve to squash merge'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Approve the squash'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('APPROVE the merge into main'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Awaiting your approval to squash into main.'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Reply to approve merging into `main`.'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Approve squashing into main'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Approve the merged changes'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Approve this handover?'), ['merge']);
  assert.deepEqual(logic.agentChatMessageCompletions('Approve this change?'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Squash-merge into main'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Approved to merge'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Merge main'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('Merging into main'), []);
  assert.deepEqual(logic.agentChatMessageCompletions('unhandover'), []);
});

test('agentChatMessageCompletions combines matching categories in order without duplicates', () => {
  assert.deepEqual(
    logic.agentChatMessageCompletions('Run `/compact` to confirm spec before handover'),
    ['/compact', 'compact and impl', 'impl without compact', 'confirm spec', 'merge']
  );
  assert.deepEqual(
    logic.agentChatMessageCompletions('Run `/compact`, confirm spec, confirm spec, approve merge, run /compact'),
    ['/compact', 'compact and impl', 'impl without compact', 'confirm spec', 'merge']
  );
  assert.deepEqual(logic.agentChatMessageCompletions(''), []);
  assert.deepEqual(logic.agentChatMessageCompletions(null), []);
  assert.deepEqual(logic.agentChatMessageCompletions(42), []);
});

test('agentChatCompletionView shows completions only for an idle eligible assistant message with an empty composer', () => {
  const hidden = { visible: false, completions: [] };
  const base = {
    messages: [
      { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] },
      { id: 'm2', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] }
    ],
    pendingForms: [],
    sessionStatus: 'idle',
    composerAvailable: true,
    composerEmpty: true
  };
  assert.deepEqual(logic.agentChatCompletionView(base), {
    visible: true,
    completions: ['/compact', 'compact and impl', 'impl without compact']
  });
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { pendingForms: null })).visible, true);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, {
    messages: [{ id: 'm1', role: 'assistant', text: 'Run `/compact`', settledForms: [] }]
  })), { visible: true, completions: ['/compact', 'compact and impl', 'impl without compact'] });

  assert.deepEqual(logic.agentChatCompletionView(null), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { messages: [] })), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, {
    messages: [{ id: 'm1', role: 'assistant', text: 'Run `/compact`', settledForms: [] }, { id: 'm2', role: 'user', text: 'ok', settledForms: [] }]
  })), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, {
    messages: [{ id: 'm1', role: 'assistant', text: 'Run `/compact`', settledForms: [] }, { id: 'm2', role: 'compaction', text: 'summary', settledForms: [] }]
  })), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, {
    messages: [{ id: 'm1', role: 'assistant', text: 'No next step here', settledForms: [] }]
  })), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, {
    messages: [{ id: 'm1', role: 'assistant', text: '', settledForms: [] }]
  })), hidden);
  [null, {}, { id: 'm1', role: 'assistant' }, { id: 'm1', role: 'tool', text: 'Run /compact' }, { role: 'assistant', text: 'Run /compact' }, { id: 'm1', role: 'assistant', text: 42 }].forEach((message) => {
    assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { messages: [message] })), hidden, JSON.stringify(message));
  });
  ['waiting', 'working', 'error', '', null, undefined].forEach((status) => {
    assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { sessionStatus: status })), hidden, String(status));
  });
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { pendingForms: [{ id: 'frm_1' }] })), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, {
    messages: [{ id: 'm2', role: 'assistant', text: 'Run `/compact`', settledForms: [{ id: 'frm_1' }] }]
  })), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { composerAvailable: false })), hidden);
  [false, null, undefined, '', 'true', 1].forEach((composerEmpty) => {
    assert.deepEqual(
      logic.agentChatCompletionView(Object.assign({}, base, { composerEmpty: composerEmpty })),
      hidden,
      String(composerEmpty)
    );
  });
  const withoutComposerEmpty = Object.assign({}, base);
  delete withoutComposerEmpty.composerEmpty;
  assert.deepEqual(logic.agentChatCompletionView(withoutComposerEmpty), hidden);
});

test('agentChatCompletionView shows completions for detached chats with empty session status', () => {
  const hidden = { visible: false, completions: [] };
  const base = {
    messages: [
      { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] }
    ],
    pendingForms: [],
    sessionStatus: '',
    sessionDetached: true,
    composerAvailable: true,
    composerEmpty: true
  };
  const shown = { visible: true, completions: ['/compact', 'compact and impl', 'impl without compact'] };
  assert.deepEqual(logic.agentChatCompletionView(base), shown);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { sessionStatus: 'idle' })), shown);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, {
    sessionDetached: false,
    sessionStatus: 'idle'
  })), shown);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { sessionDetached: false })), hidden);
  assert.deepEqual(logic.agentChatCompletionView(Object.assign({}, base, { sessionDetached: undefined })), hidden);
  ['waiting', 'working', 'error', null, undefined].forEach((status) => {
    assert.deepEqual(
      logic.agentChatCompletionView(Object.assign({}, base, { sessionStatus: status })),
      hidden,
      String(status)
    );
  });
});

// Seam: embedded Agent Chat suggestion row markup, DOM rendering and CSS in internal/static/static/index.htm.

test('embedded Agent Chat suggestion row sits above the composer input with accessible wrapping theme-token styling', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  assert.match(
    dialog[1],
    /<div id="agent-chat-composer" class="agent-chat-composer">\s*<div id="agent-chat-suggestions" class="agent-chat-suggestions" role="group" aria-label="Suggested Replies" hidden><\/div>\s*<div class="agent-chat-input-wrap">/
  );
  const cssRule = (selector) => {
    const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const match = index.match(new RegExp(escaped + '\\s*\\{([^}]*)\\}'));
    assert.ok(match, 'missing CSS rule for ' + selector);
    return match[1];
  };
  const rowRule = cssRule('.agent-chat-suggestions');
  assert.match(rowRule, /display:\s*flex/);
  assert.match(rowRule, /flex-wrap:\s*wrap/);
  assert.match(rowRule, /align-items:\s*center/);
  assert.match(rowRule, /gap:\s*8px/);
  assert.match(rowRule, /min-width:\s*0/);
  assert.equal(/(?:position:\s*(?:absolute|fixed))/.test(rowRule), false, 'suggestion row must stay in normal flow');
  const chipRule = cssRule('.agent-chat-suggestion');
  assert.match(chipRule, /background:\s*var\(--surface-alt\)/);
  assert.match(chipRule, /border-style:\s*dashed/);
  assert.match(chipRule, /border-color:\s*var\(--border-soft\)/);
  assert.match(chipRule, /color:\s*var\(--text\)/);
  assert.match(chipRule, /max-width:\s*100%/);
  assert.match(chipRule, /overflow-wrap:\s*anywhere/);
  assert.match(chipRule, /animation:\s*agent-chat-suggestion-shake\s+2s\b/);
  const keyframesStart = index.indexOf('@keyframes agent-chat-suggestion-shake');
  assert.notEqual(keyframesStart, -1, 'missing agent-chat-suggestion-shake keyframes');
  let keyframesDepth = 0;
  let keyframesEnd = -1;
  for (let i = index.indexOf('{', keyframesStart); i < index.length; i++) {
    if (index[i] === '{') keyframesDepth++;
    if (index[i] === '}') keyframesDepth--;
    if (keyframesDepth === 0) { keyframesEnd = i; break; }
  }
  assert.ok(keyframesEnd > keyframesStart, 'unterminated agent-chat-suggestion-shake keyframes');
  const keyframes = index.slice(index.indexOf('{', keyframesStart) + 1, keyframesEnd);
  assert.match(keyframes, /0%[^}]*transform:\s*translate\(0,\s*0\)\s*rotate\(0deg\)/);
  assert.match(keyframes, /translate\(-\d+(?:\.\d+)?px,\s*0\)\s*rotate\(-1\.2deg\)/);
  assert.match(keyframes, /translate\(\d+(?:\.\d+)?px,\s*0\)\s*rotate\(1\.2deg\)/);
  assert.match(index, /\.agent-chat-suggestion:hover\s*\{[^}]*animation-play-state:\s*paused/);
  assert.match(index, /\.agent-chat-suggestion:focus-visible\s*\{[^}]*outline:\s*2px solid var\(--accent\)/);
  assert.match(index, /\.agent-chat-suggestion:focus-visible\s*\{[^}]*animation-play-state:\s*paused/);
  assert.match(index, /@media\s*\(prefers-reduced-motion:\s*reduce\)\s*\{[^}]*\.agent-chat-suggestion\s*\{[^}]*animation:\s*none/);
  assert.equal(index.includes('agent-chat-suggestion-dismiss'), false, 'suggestion row must not have a dismiss control');
  assert.equal(index.includes('Dismiss Suggestions'), false, 'suggestion row must not have dismiss labels');
  const composerRule = cssRule('.agent-chat-composer');
  assert.match(composerRule, /display:\s*flex/);
  assert.match(composerRule, /flex-direction:\s*column/);
  assert.match(composerRule, /gap:\s*8px/);
});

function makeAgentChatHarnessBase(options) {
  const config = options || {};
  const elements = {};
  const documentRef = { activeElement: null, hidden: false };
  const focusCalls = [];
  const blurCalls = [];
  const posts = [];
  const makeElement = (tagName, id) => {
    let textContent = '';
    const localListeners = {};
    const element = {
      tagName: String(tagName || 'DIV').toUpperCase(),
      id: id || '',
      children: [],
      attributes: {},
      className: '',
      title: '',
      type: '',
      value: '',
      hidden: false,
      disabled: false,
      selectionStart: 0,
      selectionEnd: 0,
      scrollTop: 0,
      scrollHeight: 0,
      clientHeight: 300,
      appendChild(child) {
        element.children.push(child);
        return child;
      },
      insertBefore(child, reference) {
        const index = element.children.indexOf(reference);
        if (index === -1) {
          element.children.push(child);
        } else {
          element.children.splice(index, 0, child);
        }
        return child;
      },
      replaceChild(child, old) {
        const index = element.children.indexOf(old);
        if (index !== -1) {
          element.children[index] = child;
        }
        return old;
      },
      querySelector() {
        return null;
      },
      querySelectorAll() {
        return [];
      },
      getBoundingClientRect() {
        return { top: 0, bottom: 300, height: 300 };
      },
      setAttribute(name, value) {
        element.attributes[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
      },
      removeAttribute(name) {
        delete element.attributes[name];
      },
      addEventListener(type, handler) {
        if (!localListeners[type]) {
          localListeners[type] = [];
        }
        localListeners[type].push(handler);
      },
      dispatchEvent(event) {
        (localListeners[event.type] || []).forEach((handler) => handler(event));
        return true;
      },
      focus() {
        documentRef.activeElement = element;
        focusCalls.push(element.id);
      },
      blur() {
        if (documentRef.activeElement === element) {
          documentRef.activeElement = null;
        }
        blurCalls.push(element.id);
      },
      setSelectionRange(start, end) {
        element.selectionStart = start;
        element.selectionEnd = end;
      },
      scrollIntoView() {}
    };
    Object.defineProperty(element, 'textContent', {
      get() {
        return textContent;
      },
      set(value) {
        textContent = String(value);
        element.children = [];
      }
    });
    return element;
  };
  const byId = (id) => {
    if (!elements[id]) {
      const tag = id === 'agent-chat-input' ? 'textarea' : id === 'agent-chat-image-pick' ? 'button' : 'div';
      elements[id] = makeElement(tag, id);
    }
    return elements[id];
  };
  const input = byId('agent-chat-input');
  const list = byId('agent-chat-command-list');
  const composer = byId('agent-chat-composer');
  const host = byId('agent-chat-suggestions');
  list.hidden = true;
  host.hidden = true;
  composer.hidden = false;
  if (config.inputAttributes) {
    input.setAttribute('role', 'combobox');
    input.setAttribute('aria-autocomplete', 'list');
    input.setAttribute('aria-controls', 'agent-chat-command-list');
    input.setAttribute('aria-expanded', 'false');
  }
  const sandbox = Object.assign({
    TicketboxTicketLogic: logic,
    byId,
    document: {
      get activeElement() {
        return documentRef.activeElement;
      },
      get hidden() {
        return documentRef.hidden;
      },
      createElement(tagName) {
        return makeElement(tagName);
      }
    },
    window: {
      setTimeout() {
        return 0;
      },
      clearTimeout() {}
    },
    postJson(url, body) {
      posts.push({ url, body });
      if (config.postJson) {
        return config.postJson(url, body, posts.length);
      }
      return Promise.resolve({});
    },
    console: { warn() {} },
    navigator: { maxTouchPoints: 0 },
    openedAgentChatSessionId: '',
    agentChats: null,
    openedAgentChatEntry: null,
    agentChatImageState: { generation: 0, pending: 0, queue: [], running: false },
    agentChatImages: config.images || [],
    renderAgentChatImages() {},
    agentChatKeepAtBottom() {},
    renderAgentChatError() {},
    renderAgentChatSendError() {},
    syncAgentChatAttachButton() {},
    agentChatState: null
  }, config.sandbox || {});
  vm.createContext(sandbox);
  vm.runInContext(config.source, sandbox, { filename: config.filename });
  sandbox.agentChatState = sandbox.newAgentChatState();
  return { sandbox, byId, input, list, composer, host, posts, focusCalls, blurCalls, makeElement };
}

function makeAgentChatCompletionsHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function newAgentChatState() {'),
    extractEmbeddedFunction(indexSource, 'function currentAgentChatDraft() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerDisabled() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatInputBlocked() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerAvailable() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatMergedMessages() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatCompletionInput() {'),
    extractEmbeddedFunction(indexSource, 'function hideAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function acceptAgentChatSuggestion(text) {'),
    extractEmbeddedFunction(indexSource, 'function clearAgentChatCommandMenu() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatCommandOptionNode(index, name) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatCommandMenu() {'),
    extractEmbeddedFunction(indexSource, 'function highlightAgentChatCommand(index) {'),
    extractEmbeddedFunction(indexSource, 'function selectAgentChatCommand(index) {'),
    extractEmbeddedFunction(indexSource, 'function onAgentChatInput() {'),
    extractEmbeddedFunction(indexSource, 'function updateAgentChatControls() {')
  ].join('\n\n');
  const harness = makeAgentChatHarnessBase({
    source,
    filename: 'index.htm#agent-chat-completions',
    images: config.images,
    inputAttributes: true,
    sandbox: {
      openedAgentChatSessionId: config.sessionId || 'ses_a',
      openedAgentChatEntry: config.chat || { sessionId: config.sessionId || 'ses_a', running: true, sessionStatus: 'idle' }
    }
  });
  harness.sandbox.agentChatState.historyAvailable = true;
  return Object.assign(harness, {
    setMessages(messages) {
      harness.sandbox.agentChatState.messages = messages.slice();
      harness.sandbox.agentChatState.live = logic.agentChatEmptyLive();
      harness.sandbox.agentChatState.settledForms = [];
    },
    setSettledForms(forms) {
      harness.sandbox.agentChatState.settledForms = forms.slice();
    },
    setSessionStatus(status) {
      harness.sandbox.openedAgentChatEntry = Object.assign({}, harness.sandbox.openedAgentChatEntry, { sessionStatus: status });
    },
    render() {
      harness.sandbox.renderAgentChatCompletions();
    }
  });
}

test('embedded Agent Chat renders exact completion chips in order without a dismiss control', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCompletionsHarness(index);
  const assistant = (text) => [{ id: 'm1', role: 'assistant', text: text, settledForms: [] }];

  harness.setMessages(assistant('Run `/compact` before implementation.'));
  harness.render();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);
  harness.host.children.forEach((chip) => {
    assert.equal(chip.tagName, 'BUTTON');
    assert.equal(chip.type, 'button');
    assert.equal(chip.className, 'agent-chat-suggestion');
    assert.equal(chip.getAttribute('aria-label'), null);
    assert.equal(chip.title, '');
  });

  harness.setMessages(assistant('Confirm spec and these seams?'));
  harness.render();
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['confirm spec']);

  harness.setMessages(assistant('**User Handover**'));
  harness.render();
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['merge']);

  harness.setMessages([{ id: 'm9', role: 'assistant', text: 'No next step.', settledForms: [] }]);
  harness.render();
  assert.equal(harness.host.hidden, true);
  assert.deepEqual(harness.host.children, []);
});

test('embedded Agent Chat renders suggestions for an opened detached chat with empty status', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCompletionsHarness(index, {
    chat: { sessionId: 'ses_a', running: false, sessionStatus: '' }
  });
  harness.setMessages([{ id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] }]);
  harness.render();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);
});

test('embedded Agent Chat hides suggestion chips when gating fails or the command listbox is open', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCompletionsHarness(index);
  const compact = [{ id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] }];
  harness.setMessages(compact);
  harness.setMessages([{ id: 'm1', role: 'user', text: 'Run `/compact` before implementation.', settledForms: [] }]);
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.setMessages([]);
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.setMessages([{ id: 'm1', role: 'compaction', text: 'summary', settledForms: [] }]);
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.setMessages([{ id: 'm1', role: 'assistant', text: 'No next step here.', settledForms: [] }]);
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.setMessages(compact);

  harness.setSessionStatus('working');
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.setSessionStatus('idle');
  harness.render();
  assert.equal(harness.host.hidden, false);

  harness.sandbox.agentChatState.pendingForms = [{ id: 'frm_1', sessionId: 'ses_a' }];
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.sandbox.agentChatState.pendingForms = [];
  harness.render();
  assert.equal(harness.host.hidden, false);

  harness.setSettledForms([{ id: 'frm_1', messageId: 'm1', status: 'answered', questions: [{ title: 'T', prompt: '', answers: ['A'] }] }]);
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.setSettledForms([]);
  harness.render();
  assert.equal(harness.host.hidden, false);

  harness.composer.hidden = true;
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.composer.hidden = false;
  harness.render();
  assert.equal(harness.host.hidden, false);

  harness.input.disabled = true;
  harness.render();
  assert.equal(harness.host.hidden, true);
  harness.input.disabled = false;
  harness.render();
  assert.equal(harness.host.hidden, false);

  harness.list.hidden = false;
  harness.list.textContent = '/compact';
  harness.render();
  assert.equal(harness.host.hidden, true);
  assert.equal(harness.list.hidden, false);
  assert.equal(harness.list.textContent, '/compact');
  harness.list.hidden = true;
  harness.render();
  assert.equal(harness.host.hidden, false);
});

test('embedded Agent Chat hides suggestion chips while the composer has text and restores them when cleared', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCompletionsHarness(index);
  harness.setMessages([{ id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] }]);
  harness.render();
  assert.equal(harness.host.hidden, false);

  harness.input.value = 'draft';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.host.hidden, true);
  assert.deepEqual(harness.host.children, []);

  harness.input.value = ' ';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.host.hidden, true, 'whitespace is composer text');

  harness.input.value = '';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);
});

test('embedded Agent Chat suggestion send blurs the composer on touch devices only after every step succeeds', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Confirm spec and these seams?', createdAt: 1 }
  ]);
  const pending = deferredPromise();
  const touch = makeAgentChatCompletionLifecycleHarness(indexSource, {
    pages: [page],
    postJson() {
      return pending.promise;
    }
  });
  touch.sandbox.navigator.maxTouchPoints = 5;
  touch.sandbox.openAgentChat('ses_a');
  await touch.settle();
  touch.input.focus();
  const touchFocusBefore = touch.focusCalls.length;
  touch.host.children[0].dispatchEvent({ type: 'click' });
  assert.equal(touch.posts.length, 1);
  assert.equal(touch.sandbox.document.activeElement, touch.input, 'composer stays focused while a suggestion send is in flight');
  pending.resolve({});
  await touch.settle();
  assert.equal(touch.sandbox.document.activeElement, null);
  assert.deepEqual(touch.blurCalls, ['agent-chat-input']);
  assert.equal(touch.focusCalls.length, touchFocusBefore, 'dismissal must not focus another control');

  const desktop = makeAgentChatCompletionLifecycleHarness(indexSource, { pages: [page] });
  desktop.sandbox.openAgentChat('ses_a');
  await desktop.settle();
  desktop.input.focus();
  desktop.host.children[0].dispatchEvent({ type: 'click' });
  await desktop.settle();
  assert.equal(desktop.posts.length, 1);
  assert.equal(desktop.sandbox.document.activeElement, desktop.input);
  assert.deepEqual(desktop.blurCalls, []);

  const failed = makeAgentChatCompletionLifecycleHarness(indexSource, {
    pages: [page],
    postJson() {
      return Promise.reject(new Error('OpenCode service is offline'));
    }
  });
  failed.sandbox.navigator.maxTouchPoints = 5;
  failed.sandbox.openAgentChat('ses_a');
  await failed.settle();
  failed.input.focus();
  failed.host.children[0].dispatchEvent({ type: 'click' });
  await failed.settle();
  assert.equal(failed.posts.length, 1);
  assert.equal(failed.input.value, 'confirm spec');
  assert.equal(failed.sandbox.document.activeElement, failed.input);
  assert.deepEqual(failed.blurCalls, []);

  const multiPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const multi = makeAgentChatCompletionLifecycleHarness(indexSource, {
    pages: [multiPage],
    postJson() {
      return Promise.resolve({});
    }
  });
  multi.sandbox.navigator.maxTouchPoints = 5;
  multi.sandbox.openAgentChat('ses_a');
  await multi.settle();
  multi.input.focus();
  const multiFocusBefore = multi.focusCalls.length;
  await multi.sandbox.sendAgentChatSuggestion('compact and impl');
  await multi.settle();
  assert.equal(multi.posts.length, 2);
  assert.equal(multi.sandbox.document.activeElement, null);
  assert.deepEqual(multi.blurCalls, ['agent-chat-input']);
  assert.equal(multi.focusCalls.length, multiFocusBefore, 'dismissal must not focus another control');

  let stepCalls = 0;
  const stepFailed = makeAgentChatCompletionLifecycleHarness(indexSource, {
    pages: [multiPage],
    postJson() {
      stepCalls += 1;
      return stepCalls === 1 ? Promise.resolve({}) : Promise.reject(new Error('OpenCode service is offline'));
    }
  });
  stepFailed.sandbox.navigator.maxTouchPoints = 5;
  stepFailed.sandbox.openAgentChat('ses_a');
  await stepFailed.settle();
  stepFailed.input.focus();
  await stepFailed.sandbox.sendAgentChatSuggestion('compact and impl');
  await stepFailed.settle();
  assert.equal(stepFailed.posts.length, 2);
  assert.equal(stepFailed.sandbox.document.activeElement, stepFailed.input);
  assert.deepEqual(stepFailed.blurCalls, []);
});

test('embedded Agent Chat /compact chip sends text-only immediately with an empty composer and clears staged images only on success', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const staged = [{ id: 'img-1', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-1' }];
  const post = deferredPromise();
  const refresh = deferredPromise();
  let loadCalls = 0;
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return post.promise;
    },
    requestData() {
      loadCalls += 1;
      if (loadCalls === 1) {
        return Promise.resolve(initialPage);
      }
      if (loadCalls === 2) {
        return refresh.promise;
      }
      return Promise.resolve(initialPage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, false);
  harness.sandbox.agentChatImages = staged.slice();
  harness.list.hidden = false;
  harness.list.textContent = '/compact';
  const focusBefore = harness.focusCalls.length;

  harness.host.children[0].dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
  assert.deepEqual(harness.posts[0].body, {
    sessionId: 'ses_a',
    text: '/compact',
    imageIds: []
  });
  assert.equal(harness.input.value, '', 'suggestion text must stay out of the composer while in flight');
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.host.hidden, true, 'clicking a suggestion hides the row');
  assert.deepEqual(harness.host.children, []);
  assert.equal(harness.list.hidden, true, 'clicking a suggestion clears the command listbox');
  assert.deepEqual(harness.list.children, []);
  assert.equal(harness.focusCalls.length, focusBefore, 'clicking a suggestion must not focus the composer');
  assert.equal(harness.sandbox.document.activeElement, null);
  assert.equal(harness.input.selectionStart, 0);
  assert.equal(harness.input.selectionEnd, 0);
  assert.equal(harness.sandbox.agentChatState.sending, true);

  post.resolve({});
  await harness.settle();
  assert.equal(harness.input.value, '', 'successful send clears the composer');
  assert.deepEqual(harness.sandbox.agentChatImages, [], 'successful send clears staged images');
  assert.equal(harness.host.hidden, true);
  refresh.resolve(initialPage);
  await harness.settle();
});

test('embedded Agent Chat /compact chip keeps staged images and restores /compact on failure', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const staged = [{ id: 'img-1', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-1' }];
  const post = deferredPromise();
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return post.promise;
    },
    requestData() {
      return Promise.resolve(initialPage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.sandbox.agentChatImages = staged.slice();
  harness.host.children[0].dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 1);
  assert.deepEqual(harness.posts[0].body, {
    sessionId: 'ses_a',
    text: '/compact',
    imageIds: []
  });
  assert.equal(harness.input.value, '');

  post.reject(new Error('OpenCode service is offline'));
  await harness.settle();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.input.value, '/compact');
  assert.deepEqual(harness.sandbox.agentChatImages, staged);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'OpenCode service is offline');
  assert.equal(harness.sandbox.agentChatState.sending, false);
});

test('embedded Agent Chat suggestion sends validate pending uploads and image limits before marking sending or posting', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const staged = [
    { id: 'img-1', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-1' },
    { id: 'img-2', filename: 'b.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-2' }
  ];

  const pendingHarness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return Promise.resolve({});
    },
    requestData() {
      return Promise.resolve(initialPage);
    }
  });
  pendingHarness.sandbox.openAgentChat('ses_a');
  await pendingHarness.settle();
  pendingHarness.sandbox.agentChatImageState.pending = 1;
  pendingHarness.host.children[1].dispatchEvent({ type: 'click' });
  assert.equal(pendingHarness.posts.length, 0, 'pending image upload blocks compact and impl before POST');
  assert.equal(pendingHarness.sandbox.agentChatState.sending, false);
  assert.equal(pendingHarness.sandbox.agentChatState.sendErrorMessage, 'Wait for image uploads to finish.');
  assert.equal(pendingHarness.input.value, '');

  const maxHarness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return Promise.resolve({});
    },
    requestData() {
      return Promise.resolve(initialPage);
    }
  });
  maxHarness.sandbox.openAgentChat('ses_a');
  await maxHarness.settle();
  maxHarness.sandbox.agentChatState.maxImages = 1;
  maxHarness.sandbox.agentChatImages = staged.slice();
  maxHarness.host.children[2].dispatchEvent({ type: 'click' });
  assert.equal(maxHarness.posts.length, 0, 'image limit blocks staged-image chip sends before POST');
  assert.equal(maxHarness.sandbox.agentChatState.sending, false);
  assert.equal(maxHarness.sandbox.agentChatState.sendErrorMessage, 'At most 1 images are allowed');
  assert.equal(maxHarness.input.value, '');
  assert.deepEqual(maxHarness.sandbox.agentChatImages, staged);

  const compactPost = deferredPromise();
  const compactHarness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return compactPost.promise;
    },
    requestData() {
      return Promise.resolve(initialPage);
    }
  });
  compactHarness.sandbox.openAgentChat('ses_a');
  await compactHarness.settle();
  compactHarness.sandbox.agentChatState.maxImages = 1;
  compactHarness.sandbox.agentChatImages = staged.slice();
  compactHarness.host.children[0].dispatchEvent({ type: 'click' });
  assert.equal(compactHarness.posts.length, 1, '/compact validates only its empty step images');
  assert.deepEqual(compactHarness.posts[0].body, {
    sessionId: 'ses_a',
    text: '/compact',
    imageIds: []
  });
  compactPost.resolve({});
  await compactHarness.settle();
});

test('embedded Agent Chat compact and impl chip sends /compact then impl text-only with a queued message id and leaves staged images', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const afterPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 },
    { id: 'm2', role: 'user', text: '/compact', createdAt: 2 },
    { id: 'm3', role: 'user', text: 'impl', createdAt: 3 }
  ]);
  const staged = [{ id: 'img-1', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-1' }];
  const first = deferredPromise();
  const second = deferredPromise();
  let postCalls = 0;
  let loadCalls = 0;
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      postCalls += 1;
      return postCalls === 1 ? first.promise : second.promise;
    },
    requestData() {
      loadCalls += 1;
      return Promise.resolve(loadCalls === 1 ? initialPage : afterPage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.sandbox.agentChatImages = staged.slice();
  const chips = harness.host.children.slice();
  assert.deepEqual(chips.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);
  const chip = chips[1];

  chip.dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
  assert.deepEqual(harness.posts[0].body, {
    sessionId: 'ses_a',
    text: '/compact',
    imageIds: []
  });
  assert.equal(harness.input.value, '', 'composer stays empty while /compact is in flight');
  assert.equal(harness.sandbox.agentChatState.sending, true);
  chip.dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 1, 'a duplicate click during /compact must not send again');
  assert.equal(harness.input.value, '');

  first.resolve({});
  await harness.settle();
  assert.equal(harness.posts.length, 2);
  assert.equal(harness.posts[1].url, '/ticket/agent-chats/messages');
  const secondBody = harness.posts[1].body;
  assert.equal(secondBody.sessionId, 'ses_a');
  assert.equal(secondBody.text, 'impl');
  assert.deepEqual(secondBody.imageIds, []);
  assert.match(secondBody.messageId, /^msg_/);
  assert.equal(harness.input.value, '', 'composer stays empty while impl is in flight');
  assert.equal(harness.sandbox.agentChatState.sending, true);
  assert.deepEqual(
    harness.sandbox.agentChatState.pendingSends.map((entry) => ({
      id: entry.id,
      role: entry.role,
      text: entry.text,
      queued: entry.queued
    })),
    [{ id: secondBody.messageId, role: 'user', text: 'impl', queued: true }]
  );
  chip.dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 2, 'a duplicate click during impl must not send again');

  second.resolve({});
  await harness.settle();
  assert.equal(harness.posts.length, 2);
  assert.equal(harness.input.value, '');
  assert.deepEqual(harness.sandbox.agentChatImages, staged, 'compact and impl leaves staged images untouched');
  assert.equal(harness.sandbox.agentChatState.sending, false);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
});

test('embedded Agent Chat compact and impl stops and restores /compact when the first send fails', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const staged = [{ id: 'img-1', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-1' }];
  const post = deferredPromise();
  let loadCalls = 0;
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return post.promise;
    },
    requestData() {
      loadCalls += 1;
      return Promise.resolve(initialPage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.sandbox.agentChatImages = staged.slice();
  const chip = harness.host.children[1];
  assert.equal(chip.textContent, 'compact and impl');

  chip.dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 1);
  assert.deepEqual(harness.posts[0].body, {
    sessionId: 'ses_a',
    text: '/compact',
    imageIds: []
  });
  post.reject(new Error('OpenCode service is offline'));
  await harness.settle();
  assert.equal(harness.posts.length, 1, 'impl must not be sent after /compact fails');
  assert.equal(loadCalls, 1, 'a first-step failure must not refresh the transcript');
  assert.equal(harness.input.value, '/compact');
  assert.deepEqual(harness.sandbox.agentChatImages, staged);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'OpenCode service is offline');
  assert.equal(harness.sandbox.agentChatState.sending, false);
});

test('embedded Agent Chat compact and impl restores impl when only the second send fails', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const refreshedPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 },
    { id: 'm2', role: 'user', text: '/compact', createdAt: 2 }
  ]);
  const staged = [{ id: 'img-1', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-1' }];
  const first = deferredPromise();
  const second = deferredPromise();
  let postCalls = 0;
  let loadCalls = 0;
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      postCalls += 1;
      return postCalls === 1 ? first.promise : second.promise;
    },
    requestData() {
      loadCalls += 1;
      return Promise.resolve(loadCalls === 1 ? initialPage : refreshedPage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  harness.sandbox.agentChatImages = staged.slice();
  harness.host.children[1].dispatchEvent({ type: 'click' });

  first.resolve({});
  await harness.settle();
  assert.equal(harness.posts.length, 2);
  assert.equal(harness.posts[0].body.text, '/compact');
  assert.equal(harness.posts[1].body.text, 'impl');
  assert.match(harness.posts[1].body.messageId, /^msg_/);

  second.reject(new Error('OpenCode service is offline'));
  await harness.settle();
  assert.equal(harness.posts.length, 2);
  assert.equal(loadCalls, 2, 'an impl failure after accepted /compact must refresh the transcript');
  assert.deepEqual(harness.sandbox.agentChatState.messages.map((message) => message.id), ['m1', 'm2']);
  assert.equal(harness.input.value, 'impl');
  assert.deepEqual(harness.sandbox.agentChatImages, staged);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'OpenCode service is offline');
  assert.equal(harness.sandbox.agentChatState.sending, false);
  assert.equal(harness.sandbox.agentChatState.pendingSends.length, 0);
});

test('embedded Agent Chat chip click during an in-flight send does not send again or replace the text, and a failed send restores the completion for retry', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const post = deferredPromise();
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return post.promise;
    },
    requestData() {
      return Promise.resolve(initialPage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, false);
  const chips = harness.host.children.slice();
  assert.deepEqual(chips.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);

  chips[2].dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
  assert.equal(harness.posts[0].body.sessionId, 'ses_a');
  assert.equal(harness.posts[0].body.text, 'impl without compact');
  assert.equal(harness.input.value, '', 'the composer stays visually empty while a chip send is in flight');
  chips[0].dispatchEvent({ type: 'click' });
  assert.equal(harness.posts.length, 1, 'a second chip click while sending must not post again');
  assert.equal(harness.input.value, '', 'a second chip click while sending must not fill the composer');
  assert.equal(harness.sandbox.agentChatState.sending, true);

  post.reject(new Error('OpenCode service is offline'));
  await harness.settle();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.input.value, 'impl without compact', 'a failed chip send restores the completion text for retry');
  assert.equal(harness.sandbox.agentChatState.sending, false);
  assert.equal(harness.host.hidden, true);
});

test('embedded Agent Chat other suggestion chips keep staged image payloads, send with an empty composer and restore text on failure', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const staged = [{ id: 'img-1', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-1' }];
  const scenarios = [
    { message: 'Run `/compact` before implementation.', chipIndex: 2, text: 'impl without compact' },
    { message: 'Confirm spec and these seams?', chipIndex: 0, text: 'confirm spec' },
    { message: '**User Handover**', chipIndex: 0, text: 'merge' }
  ];
  for (const scenario of scenarios) {
    const initialPage = agentChatCompletionPage([
      { id: 'm1', role: 'assistant', text: scenario.message, createdAt: 1 }
    ]);
    const post = deferredPromise();
    const harness = makeAgentChatCompletionLifecycleHarness(index, {
      postJson() {
        return post.promise;
      },
      requestData() {
        return Promise.resolve(initialPage);
      }
    });
    harness.sandbox.openAgentChat('ses_a');
    await harness.settle();
    harness.sandbox.agentChatImages = staged.slice();
    const chips = harness.host.children.slice();
    assert.equal(chips[scenario.chipIndex].textContent, scenario.text);

    chips[scenario.chipIndex].dispatchEvent({ type: 'click' });
    assert.equal(harness.posts.length, 1);
    assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
    assert.equal(harness.posts[0].body.sessionId, 'ses_a');
    assert.equal(harness.posts[0].body.text, scenario.text);
    assert.deepEqual(harness.posts[0].body.imageIds, ['img-1']);
    assert.match(harness.posts[0].body.messageId, /^msg_/);
    assert.equal(harness.input.value, '', scenario.text + ': composer stays empty while in flight');
    assert.equal(harness.sandbox.agentChatState.sending, true);
    chips[scenario.chipIndex].dispatchEvent({ type: 'click' });
    assert.equal(harness.posts.length, 1, scenario.text + ': duplicate click blocked');

    post.reject(new Error('OpenCode service is offline'));
    await harness.settle();
    assert.equal(harness.posts.length, 1);
    assert.equal(harness.input.value, scenario.text);
    assert.deepEqual(harness.sandbox.agentChatImages, staged);
    assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'OpenCode service is offline');
    assert.equal(harness.sandbox.agentChatState.sending, false);
  }
});

test('embedded Agent Chat composer typing hides suggestions, clearing restores them, and slash commands keep precedence', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatCompletionsHarness(index);
  harness.sandbox.agentChatState.commands = ['compact', 'review'];
  harness.setMessages([{ id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] }]);
  harness.render();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);

  harness.input.value = 'draft';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.host.hidden, true);
  assert.deepEqual(harness.host.children, []);
  assert.equal(harness.list.hidden, true);

  harness.input.value = '';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);

  harness.input.value = '/';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.list.hidden, false);
  assert.deepEqual(harness.list.children.map((node) => node.textContent), ['/compact', '/review']);
  assert.equal(harness.host.hidden, true, 'slash command listbox takes precedence over suggestion chips');

  harness.list.children[0].dispatchEvent({ type: 'click' });
  assert.equal(harness.input.value, '/compact ');
  assert.equal(harness.list.hidden, true);
  assert.equal(harness.host.hidden, true, 'composer text from a selected command keeps suggestions hidden');

  harness.input.value = '';
  harness.sandbox.onAgentChatInput();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);
});

function agentChatCompletionPage(messages, extra) {
  return Object.assign({
    sessionId: 'ses_a',
    maxImages: 20,
    messages: messages,
    pendingForms: [],
    settledForms: []
  }, extra || {});
}

function makeAgentChatCompletionLifecycleHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function newAgentChatState() {'),
    extractEmbeddedFunction(indexSource, 'function currentAgentChatDraft() {'),
    extractEmbeddedFunction(indexSource, 'function clearAgentChatCommandMenu() {'),
    extractEmbeddedFunction(indexSource, 'function clearAgentChatCommands() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerDisabled() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatInputBlocked() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerAvailable() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatMergedMessages() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatQueuedDisplayMessages() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatCompletionInput() {'),
    extractEmbeddedFunction(indexSource, 'function hideAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function resetAgentChatCompletions(refreshPending) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatCompletions() {'),
    extractEmbeddedFunction(indexSource, 'function acceptAgentChatSuggestion(text) {'),
    extractEmbeddedFunction(indexSource, 'function dismissAgentChatKeyboard(textarea) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatSuggestion(name) {'),
    extractEmbeddedFunction(indexSource, 'function updateAgentChatControls() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatMessages() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatDeltaMessage(messageId) {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatStatus(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatEntryView(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChat(sessionId, reset) {'),
    extractEmbeddedFunction(indexSource, 'async function loadOlderAgentChat() {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatMessage() {'),
    extractEmbeddedFunction(indexSource, 'function openAgentChat(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function closeAgentChat() {'),
    extractEmbeddedFunction(indexSource, 'function onAgentChatEvent(event) {')
  ].join('\n\n');
  const pages = (config.pages || []).slice();
  const requests = [];
  const harness = makeAgentChatHarnessBase({
    source,
    filename: 'index.htm#agent-chat-completion-lifecycle',
    images: config.images,
    postJson: config.postJson,
    sandbox: {
      openedAgentChatTitle: '',
      openedAgentChatContextUsage: null,
      agentChatEntrySeq: 0,
      agentChatSeq: 0,
      agentChatCommandsSeq: 0,
      agentChatImageFlow: {
        reset(images) {
          harness.sandbox.agentChatImages = Array.isArray(images) ? Array.prototype.slice.call(images) : [];
        }
      }
    }
  });
  const sandbox = harness.sandbox;
  const messagesContainer = harness.byId('agent-chat-messages');
  const statusHost = harness.byId('agent-chat-status');
  const dialog = harness.byId('agent-chat-dialog');
  const makeElement = harness.makeElement;
  Object.assign(sandbox, {
    requestData(url) {
      requests.push(url);
      if (config.requestData) {
        return config.requestData(url, requests.length);
      }
      const page = pages.length > 1 ? pages.shift() : pages[0];
      return Promise.resolve(page || agentChatCompletionPage([]));
    },
    syncAgentChatForms() {},
    captureAgentChatScrollAnchor() {
      return null;
    },
    syncAgentChatScroll() {},
    syncAgentChatFollowBottom() {},
    agentChatMessageNode(message) {
      const node = makeElement('div', '');
      node.className = 'agent-chat-message ' + message.role;
      node.setAttribute('data-message-id', message.id);
      return node;
    },
    findAgentChatMessageNode() {
      return null;
    },
    renderAgentChatForms() {},
    resetAgentChatContextUsage() {},
    renderAgentChatTitle() {},
    renderAgentChatHome() {},
    renderAgentChatSubagentBadge() {},
    renderAgentChats() {},
    agentChatStatusNode() {
      return makeElement('span');
    },
    loadOpenedAgentChatEntry(id) {
      sandbox.openedAgentChatEntry = {
        sessionId: id,
        running: true,
        sessionStatus: config.sessionStatus || 'idle'
      };
      sandbox.renderAgentChatStatus(id);
      return Promise.resolve();
    },
    showDialog() {},
    closeDialogElement() {},
    markAgentChatRead() {
      return Promise.resolve();
    },
    loadAgentChatCommands() {
      return Promise.resolve();
    },
    refreshAgentChats() {
      return Promise.resolve();
    },
    renderAgentChatSendError(message) {
      sandbox.agentChatState.sendErrorMessage = message || '';
    }
  });
  return {
    sandbox,
    input: harness.input,
    list: harness.list,
    composer: harness.composer,
    host: harness.host,
    messagesContainer,
    statusHost,
    dialog,
    requests,
    posts: harness.posts,
    focusCalls: harness.focusCalls,
    blurCalls: harness.blurCalls,
    async settle() {
      await new Promise((resolve) => setImmediate(resolve));
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
}

test('embedded Agent Chat close clears suggestions and reopening recomputes them', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const compact = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const harness = makeAgentChatCompletionLifecycleHarness(index, { pages: [compact] });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);

  harness.sandbox.closeAgentChat();
  assert.equal(harness.host.hidden, true);
  assert.deepEqual(harness.host.children, []);

  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, false, 'reopening the chat must recompute suggestions');
  harness.sandbox.closeAgentChat();
  assert.equal(harness.host.hidden, true, 'closing a chat with visible suggestions must hide the row');
});

test('embedded Agent Chat recomputes suggestions when session status changes', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const harness = makeAgentChatCompletionLifecycleHarness(index, { pages: [page] });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, false);

  harness.sandbox.openedAgentChatEntry.sessionStatus = 'working';
  harness.sandbox.renderAgentChatStatus('ses_a');
  assert.equal(harness.host.hidden, true);

  harness.sandbox.openedAgentChatEntry.sessionStatus = 'idle';
  harness.sandbox.renderAgentChatStatus('ses_a');
  assert.equal(harness.host.hidden, false);
});

test('embedded Agent Chat recomputes suggestions when a live assistant message changes', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = agentChatCompletionPage([]);
  const harness = makeAgentChatCompletionLifecycleHarness(index, { pages: [page] });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, true);

  harness.sandbox.onAgentChatEvent({
    data: JSON.stringify({
      sessionId: 'ses_a',
      type: 'delta',
      assistantMessageId: 'm_live',
      ordinal: 0,
      delta: 'Run `/compact` before implementation.'
    })
  });
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);

  harness.sandbox.onAgentChatEvent({
    data: JSON.stringify({ sessionId: 'ses_a', type: 'refresh' })
  });
  await harness.settle();
});

test('embedded Agent Chat recomputes suggestions across refresh, older history and composer state changes', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const emptyPage = agentChatCompletionPage([], { nextCursor: 'older-token' });
  const olderPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    requestData(url) {
      if (url.indexOf('cursor=older-token') !== -1) {
        return Promise.resolve(olderPage);
      }
      return Promise.resolve(emptyPage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, true);

  await harness.sandbox.loadOlderAgentChat();
  await harness.settle();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);

  harness.sandbox.agentChatState.pendingForms = [{ id: 'frm_1', sessionId: 'ses_a' }];
  harness.sandbox.updateAgentChatControls();
  assert.equal(harness.host.hidden, true);
  harness.sandbox.agentChatState.pendingForms = [];
  harness.sandbox.updateAgentChatControls();
  assert.equal(harness.host.hidden, false);

  const refreshedPage = agentChatCompletionPage([
    { id: 'm2', role: 'user', text: 'confirmed', createdAt: 2 }
  ]);
  const refreshHarness = makeAgentChatCompletionLifecycleHarness(index, {
    requestData() {
      return Promise.resolve(refreshedPage);
    }
  });
  refreshHarness.sandbox.openAgentChat('ses_a');
  await refreshHarness.settle();
  assert.equal(refreshHarness.host.hidden, true, 'a newest user message must hide suggestions after refresh');
  await refreshHarness.sandbox.loadAgentChat('ses_a', false);
  await refreshHarness.settle();
  assert.equal(refreshHarness.host.hidden, true);
});

test('embedded Agent Chat successful send clears suggestions until the refresh recomputes them', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const initialPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 }
  ]);
  const afterSendPage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 },
    { id: 'm2', role: 'user', text: 'impl without compact', createdAt: 2 }
  ]);
  const responsePage = agentChatCompletionPage([
    { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', createdAt: 1 },
    { id: 'm2', role: 'user', text: 'impl without compact', createdAt: 2 },
    { id: 'm3', role: 'assistant', text: 'Confirm spec and these seams?', createdAt: 3 }
  ]);
  const post = deferredPromise();
  const refresh = deferredPromise();
  let loadCalls = 0;
  const harness = makeAgentChatCompletionLifecycleHarness(index, {
    postJson() {
      return post.promise;
    },
    requestData() {
      loadCalls += 1;
      if (loadCalls === 1) {
        return Promise.resolve(initialPage);
      }
      if (loadCalls === 2) {
        return refresh.promise;
      }
      return Promise.resolve(responsePage);
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.host.hidden, false);

  harness.input.value = '/compact';
  const send = harness.sandbox.sendAgentChatMessage();
  post.resolve({});
  await harness.settle();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
  assert.equal(harness.posts[0].body.text, '/compact');
  assert.equal(harness.input.value, '');
  assert.equal(harness.host.hidden, true, 'successful send must clear stale suggestions before the refresh returns');

  refresh.resolve(afterSendPage);
  await send;
  await harness.settle();
  assert.equal(harness.host.hidden, true);

  await harness.sandbox.loadAgentChat('ses_a', false);
  await harness.settle();
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['confirm spec']);
});

test('embedded Agent Chat hides suggestions while a staged image upload disables the composer and keeps them hidden while the Image Placeholder fills it', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const upload = deferredPromise();
  const message = { id: 'm1', role: 'assistant', text: 'Run `/compact` before implementation.', settledForms: [] };
  const page = { sessionId: 'ses_a', maxImages: 3, messages: [message] };
  const harness = makeAgentChatImageHarness(indexSource, {
    messages: page,
    requestData(url) {
      if (url === '/ticket/image') {
        return upload.promise;
      }
      if (url.indexOf('/ticket/agent-chats/messages') === 0) {
        return Promise.resolve(page);
      }
      return Promise.resolve({ sessionId: 'ses_a', commands: [] });
    }
  });
  harness.sandbox.openAgentChat('ses_a');
  await harness.settle();
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.host.hidden, false);
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);

  harness.pasteFile({ name: 'a.png', type: 'image/png' });
  assert.equal(harness.input.disabled, true);
  assert.equal(harness.host.hidden, true, 'suggestions must hide when an image upload disables the composer');
  assert.deepEqual(harness.host.children, []);

  upload.resolve({ id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' });
  await harness.settle();
  assert.equal(harness.input.disabled, false);
  assert.notEqual(harness.input.value, '');
  assert.equal(harness.host.hidden, true, 'the uploaded Image Placeholder keeps composer text so suggestions stay hidden');

  harness.input.value = '';
  harness.sandbox.updateAgentChatControls();
  assert.equal(harness.host.hidden, false, 'suggestions must return after the composer is cleared');
  assert.deepEqual(harness.host.children.map((node) => node.textContent), ['/compact', 'compact and impl', 'impl without compact']);
});

test('homeOptionNewChatButtonState shows New Chat only for a non-empty trimmed absolute path and disables only while Home Option edits are pending', () => {
  assert.deepEqual(logic.homeOptionNewChatButtonState(null, false), { visible: false, disabled: true });
  assert.deepEqual(logic.homeOptionNewChatButtonState({}, false), { visible: false, disabled: true });
  assert.deepEqual(logic.homeOptionNewChatButtonState({ absolutePath: '   ' }, false), { visible: false, disabled: true });
  assert.deepEqual(logic.homeOptionNewChatButtonState({ absolutePath: 42 }, false), { visible: false, disabled: true });
  assert.deepEqual(logic.homeOptionNewChatButtonState({ id: 'a', absolutePath: '  /Users/me/ticketbox  ' }, false), { visible: true, disabled: false });
  assert.deepEqual(logic.homeOptionNewChatButtonState({ id: 'a', absolutePath: '  /Users/me/ticketbox  ' }, true), { visible: true, disabled: true });
  assert.deepEqual(logic.homeOptionNewChatButtonState({ id: 'b', absolutePath: '/tmp' }, false), { visible: true, disabled: false });
  assert.deepEqual(logic.homeOptionNewChatButtonState({ id: 'a', absolutePath: '   ', }, true), { visible: false, disabled: true });
  assert.equal(logic.homeOptionRowKey({ id: '  home-1  ', name: 'ticketbox' }), 'home-1');
  assert.equal(logic.homeOptionRowKey({ name: '  ticketbox  ' }), 'ticketbox');
  assert.equal(logic.homeOptionRowKey({ id: '   ', name: '' }), '');
  assert.equal(logic.homeOptionRowKey(null), '');
  assert.equal(logic.homeOptionRowKey({}), '');
});

test('embedded Homes New Chat opens a fresh draft for the Home without a backend request or pending row state', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.equal(index.includes('homeOptionNewChatPendingKeys'), false, 'obsolete per-row New Chat pending keys must be removed');
  assert.equal(index.includes('setHomeOptionNewChatPending'), false, 'obsolete per-row New Chat pending setter must be removed');
  assert.match(index, /var newChatState = TicketboxTicketLogic\.homeOptionNewChatButtonState\(entry, homeOptionPending\);/);
  assert.match(index, /newChatButton\.homeOptionEntry = entry;/);
  const syncFn = index.match(/function syncHomeOptionNewChatButtons\(\) \{[\s\S]*?\n  \}/);
  assert.ok(syncFn, 'missing syncHomeOptionNewChatButtons');
  assert.match(syncFn[0], /homeOptionNewChatButtonState\(button\.homeOptionEntry, homeOptionPending\)/);
  assert.match(syncFn[0], /button\.disabled = state\.disabled;/);
  assert.match(index, /function setHomeOptionPending\(pending\) \{[\s\S]*?syncHomeOptionNewChatButtons\(\);/);
  const newChatFn = extractEmbeddedFunction(index, 'function newHomeOptionChat(entry) {');
  assert.match(newChatFn, /homeOptionNewChatButtonState\(entry, homeOptionPending\)/);
  assert.match(newChatFn, /openAgentChatDraft\(entry\.name\)/);
  assert.equal(newChatFn.includes('postJson'), false, 'New Chat click must not call the backend');
  assert.equal(newChatFn.includes('/ticket/agent-chats/new'), false, 'New Chat click must not call the first-message endpoint');
  assert.equal(newChatFn.includes('setHomeOptionNewChatPending'), false, 'New Chat must not keep per-row pending state');
});

test('agentChatView combines the Home snapshot with ticket homes and shows Home in Attached when home-attached', () => {
  const homeChat = logic.agentChatView({
    sessionId: 'ses_home',
    sessionName: 'Ticketbox-12345678',
    home: ' home-a ',
    homeAttached: true,
    attachedTicketIds: [],
    attachedTickets: [],
    running: false
  });
  assert.equal(homeChat.home, 'home-a');
  assert.equal(homeChat.attachedLabel, 'Home');
  assert.equal(homeChat.attachedTickets, '');

  const combined = logic.agentChatView({
    sessionId: 'ses_combined',
    home: 'home-a',
    homeAttached: true,
    attachedTicketIds: ['t1', 't2'],
    attachedTickets: [
      { id: 't1', title: 'One', home: 'home-b' },
      { id: 't2', title: 'Two', home: 'home-a' }
    ]
  });
  assert.equal(combined.home, 'home-a, home-b');
  assert.equal(combined.attachedLabel, '2 tickets, Home');
  assert.equal(combined.attachedTickets, 'One, Two');

  const detachedHome = logic.agentChatView({
    sessionId: 'ses_detached_home',
    home: 'home-a',
    homeAttached: false,
    attachedTicketIds: [],
    attachedTickets: []
  });
  assert.equal(detachedHome.home, 'home-a');
  assert.equal(detachedHome.attachedLabel, '0 tickets');

  const ticketOnly = logic.agentChatView({
    sessionId: 'ses_tickets',
    home: '',
    homeAttached: false,
    attachedTicketIds: ['t1'],
    attachedTickets: [{ id: 't1', title: 'One', home: 'home-c' }]
  });
  assert.equal(ticketOnly.home, 'home-c');
  assert.equal(ticketOnly.attachedLabel, '1 ticket');
});

test('agentChatView hides Remove while home-attached, shows Close Tmux for home-attached chats and restores Remove after detach', () => {
  const attachedHome = logic.agentChatView({
    sessionId: 'ses_home_live',
    home: 'home-a',
    homeAttached: true,
    running: true,
    canCloseTmux: true,
    attachedTicketIds: [],
    attachedTickets: []
  });
  assert.equal(attachedHome.homeAttached, true);
  assert.equal(attachedHome.attachedLabel, 'Home');
  assert.equal(attachedHome.removeVisible, false);
  assert.deepEqual(logic.agentRowMenu({
    sessionId: 'ses_home_live', home: 'home-a', homeAttached: true, running: true, canCloseTmux: true,
    attachedTicketIds: [], attachedTickets: []
  }, false, false), {
    visible: true,
    closeTmux: { visible: true, disabled: false },
    remove: { visible: false, disabled: true }
  });
  assert.deepEqual(logic.agentChatCloseTmuxState({
    sessionId: 'ses_home_live', home: 'home-a', homeAttached: true, running: true, canCloseTmux: true
  }, false), { visible: true, disabled: false });

  const detachedHome = logic.agentChatView({
    sessionId: 'ses_home_detached',
    home: 'home-a',
    homeAttached: false,
    running: false,
    canCloseTmux: false,
    attachedTicketIds: [],
    attachedTickets: []
  });
  assert.equal(detachedHome.home, 'home-a');
  assert.equal(detachedHome.removeVisible, true);
  assert.deepEqual(logic.agentRowMenu({
    sessionId: 'ses_home_detached', home: 'home-a', homeAttached: false, running: false, canCloseTmux: false,
    attachedTicketIds: [], attachedTickets: []
  }, false, false), {
    visible: true,
    closeTmux: { visible: false, disabled: true },
    remove: { visible: true, disabled: false }
  });

  const combined = logic.agentChatView({
    sessionId: 'ses_home_ticket',
    home: 'home-a',
    homeAttached: true,
    running: true,
    canCloseTmux: true,
    attachedTicketIds: ['t1'],
    attachedTickets: [{ id: 't1', title: 'One', home: 'home-a' }]
  });
  assert.equal(combined.attachedLabel, '1 ticket, Home');
  assert.equal(combined.removeVisible, false);
});

function makeAgentChatPendingSendHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function newAgentChatState() {'),
    extractEmbeddedFunction(indexSource, 'function currentAgentChatDraft() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatMergedMessages() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatQueuedDisplayMessages() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatMessages() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatDeltaMessage(messageId) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatMessageNode(message) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerDisabled() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatInputBlocked() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerAvailable() {'),
    extractEmbeddedFunction(indexSource, 'function dismissAgentChatKeyboard(textarea) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatMessage() {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChat(sessionId, reset) {'),
    extractEmbeddedFunction(indexSource, 'async function loadOlderAgentChat() {')
  ].join('\n\n');
  const container = makeQuestionFormNode('div');
  container.id = 'agent-chat-messages';
  const elements = {};
  const makeElement = (tagName, id) => {
    const element = makeQuestionFormNode(tagName);
    element.id = id || '';
    return element;
  };
  const byId = (id) => {
    if (id === 'agent-chat-messages') {
      return container;
    }
    if (!elements[id]) {
      const tag = id === 'agent-chat-input' ? 'textarea' : id === 'agent-chat-command-list' ? 'div' : 'div';
      elements[id] = makeElement(tag, id);
    }
    return elements[id];
  };
  const input = byId('agent-chat-input');
  byId('agent-chat-command-list').hidden = true;
  const emptyPage = {
    sessionId: 'ses_a',
    maxImages: 20,
    messages: [],
    queuedMessages: [],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  };
  let latestResponse = config.latestResponse || emptyPage;
  let olderResponse = config.olderResponse || emptyPage;
  const posts = [];
  const requests = [];
  const postJson = config.postJson || function () {
    return Promise.resolve({ sessionId: 'ses_a', messageId: '' });
  };
  const requestData = config.requestData || function (url) {
    if (url.indexOf('cursor=') !== -1) {
      return Promise.resolve(olderResponse);
    }
    return Promise.resolve(latestResponse);
  };
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { createElement: makeQuestionFormNode },
    window: {},
    console: { warn() {}, log() {} },
    byId,
    postJson(url, body) {
      posts.push({ url, body });
      return postJson(url, body, posts.length);
    },
    requestData(url) {
      requests.push(url);
      return requestData(url, requests.length);
    },
    agentChatState: null,
    agentChatImages: config.images || [],
    agentChatImageState: { generation: 0, pending: 0, queue: [], running: false },
    agentChatImageFlow: {
      reset(images) {
        sandbox.agentChatImages = Array.isArray(images) ? images.slice() : [];
      }
    },
    openedAgentChatSessionId: 'ses_a',
    openedAgentChatEntry: null,
    agentChatSeq: 0,
    agentChatCommandsSeq: 0,
    clearAgentChatCommands() {},
    clearAgentChatCommandMenu() {},
    renderAgentChatSendError(message) {
      sandbox.agentChatState.sendErrorMessage = message || '';
    },
    renderAgentChatError() {},
    renderAgentChatForms() {},
    renderAgentChatCompletions() {},
    resetAgentChatCompletions() {},
    syncAgentChatForms() {},
    agentChatComposerDisabled() {
      return false;
    },
    agentChatEntryView() {
      return null;
    },
    updateAgentChatControls() {},
    agentChatKeepAtBottom() {},
    captureAgentChatScrollAnchor() { return null; },
    syncAgentChatScroll() {},
    renderAgentChatImages() {},
    syncAgentChatImageControls() {},
    syncAgentChatAttachButton() {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-pending-send' });
  sandbox.agentChatState = sandbox.newAgentChatState();
  sandbox.agentChatState.historyAvailable = true;
  sandbox.agentChatState.maxImages = 20;
  const settle = async () => {
    for (let i = 0; i < 8; i++) {
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
  return {
    sandbox,
    container,
    input,
    posts,
    requests,
    settle,
    setLatestResponse(response) {
      latestResponse = response;
    },
    setOlderResponse(response) {
      olderResponse = response;
    }
  };
}

function pendingSendMessageIds(container) {
  return container.children
    .filter((node) => typeof node.getAttribute === 'function' && node.getAttribute('data-message-id'))
    .map((node) => node.getAttribute('data-message-id'));
}

function pendingSendRoleClasses(node) {
  const role = node.children.find((child) => child.className === 'agent-chat-role');
  return role ? role.children.map((child) => child.className) : [];
}

function pendingSendBubbleText(node) {
  const bubble = node.children.find((child) => child.className === 'agent-chat-bubble');
  return bubble ? bubble.textContent : '';
}

test('embedded Agent Chat shows a pending QUEUED bubble immediately before POST resolves and reconciles it into a latest page message', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const post = deferredPromise();
  const harness = makeAgentChatPendingSendHarness(index, {
    postJson() {
      return post.promise;
    }
  });
  const timestamp = new Date(2026, 4, 3, 9, 5).getTime();
  harness.input.value = '  hello  ';
  const send = harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/messages');
  assert.match(harness.posts[0].body.messageId, /^msg_/);
  const pendingId = harness.posts[0].body.messageId;
  assert.deepEqual(pendingSendMessageIds(harness.container), [pendingId]);
  assert.deepEqual(pendingSendRoleClasses(harness.container.children[0]), ['agent-chat-role-queued', 'agent-chat-role-label']);
  assert.equal(pendingSendBubbleText(harness.container.children[0]), 'hello');
  assert.equal(
    flattenFakeDom(harness.container.children[0]).some((node) => node.className === 'agent-chat-role-time'),
    false,
    'pending bubble must not show a timestamp'
  );

  harness.setLatestResponse({
    sessionId: 'ses_a',
    maxImages: 20,
    messages: [{ id: pendingId, role: 'user', text: 'hello', createdAt: timestamp }],
    queuedMessages: [],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  });
  post.resolve({ sessionId: 'ses_a', messageId: pendingId });
  await send;
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatState.pendingSends, []);
  assert.deepEqual(pendingSendMessageIds(harness.container), [pendingId]);
  assert.deepEqual(pendingSendRoleClasses(harness.container.children[0]), ['agent-chat-role-time', 'agent-chat-role-label']);
  assert.equal(harness.container.children[0].children[0].children[0].textContent, '09:05');
  assert.equal(pendingSendBubbleText(harness.container.children[0]), 'hello');
});

test('embedded Agent Chat adopts a different server message id on POST success before reconciling', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const post = deferredPromise();
  const harness = makeAgentChatPendingSendHarness(index, {
    postJson() {
      return post.promise;
    }
  });
  harness.input.value = 'adopt id';
  const send = harness.sandbox.sendAgentChatMessage();
  const pendingId = harness.posts[0].body.messageId;
  assert.deepEqual(pendingSendMessageIds(harness.container), [pendingId]);
  const serverId = 'msg_server_1';
  harness.setLatestResponse({
    sessionId: 'ses_a',
    maxImages: 20,
    messages: [{ id: serverId, role: 'user', text: 'adopt id', createdAt: 10 }],
    queuedMessages: [],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  });
  post.resolve({ sessionId: 'ses_a', messageId: serverId });
  await send;
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatState.pendingSends, []);
  assert.deepEqual(pendingSendMessageIds(harness.container), [serverId]);
});

test('embedded Agent Chat prunes a pending send when the latest page returns it in queuedMessages', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const post = deferredPromise();
  const harness = makeAgentChatPendingSendHarness(index, {
    postJson() {
      return post.promise;
    }
  });
  harness.input.value = 'queued prompt';
  const send = harness.sandbox.sendAgentChatMessage();
  const pendingId = harness.posts[0].body.messageId;
  harness.setLatestResponse({
    sessionId: 'ses_a',
    maxImages: 20,
    messages: [],
    queuedMessages: [{ id: pendingId, role: 'user', text: 'queued prompt', createdAt: 20 }],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  });
  post.resolve({ sessionId: 'ses_a', messageId: pendingId });
  await send;
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatState.pendingSends, []);
  assert.deepEqual(pendingSendMessageIds(harness.container), [pendingId]);
  assert.deepEqual(pendingSendRoleClasses(harness.container.children[0]), ['agent-chat-role-queued', 'agent-chat-role-label', 'agent-chat-cancel']);
  assert.equal(pendingSendBubbleText(harness.container.children[0]), 'queued prompt');
});

test('embedded Agent Chat removes a pending send and restores the composer when POST fails', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const post = deferredPromise();
  const harness = makeAgentChatPendingSendHarness(index, {
    postJson() {
      return post.promise;
    }
  });
  harness.input.value = '  retry me  ';
  const send = harness.sandbox.sendAgentChatMessage();
  const pendingId = harness.posts[0].body.messageId;
  assert.deepEqual(pendingSendMessageIds(harness.container), [pendingId]);
  post.reject(new Error('OpenCode service is offline'));
  await send;
  await harness.settle();
  assert.equal(harness.sandbox.agentChatState.pendingSends.length, 0);
  assert.deepEqual(pendingSendMessageIds(harness.container), []);
  assert.equal(harness.input.value, '  retry me  ');
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'OpenCode service is offline');
});

test('embedded Agent Chat shows Images sent for a pending image-only send', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const post = deferredPromise();
  const image = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  const harness = makeAgentChatPendingSendHarness(index, {
    images: [image],
    postJson() {
      return post.promise;
    }
  });
  harness.input.value = '';
  const send = harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 1);
  assert.match(harness.posts[0].body.messageId, /^msg_/);
  assert.deepEqual(harness.posts[0].body.imageIds, ['img-a']);
  assert.equal(harness.container.children.length, 1);
  assert.equal(pendingSendBubbleText(harness.container.children[0]), 'Images sent');
  assert.deepEqual(pendingSendRoleClasses(harness.container.children[0]), ['agent-chat-role-queued', 'agent-chat-role-label']);
  post.resolve({ sessionId: 'ses_a', messageId: harness.posts[0].body.messageId });
  await send;
  await harness.settle();
});

test('embedded Agent Chat creates no pending bubble for slash command and compact sends', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  for (const text of ['/compact', '/review main']) {
    const post = deferredPromise();
    const harness = makeAgentChatPendingSendHarness(index, {
      postJson() {
        return post.promise;
      }
    });
    harness.input.value = text;
    const send = harness.sandbox.sendAgentChatMessage();
    assert.equal(harness.posts.length, 1, text + ': one POST');
    assert.equal(
      Object.prototype.hasOwnProperty.call(harness.posts[0].body, 'messageId'),
      false,
      text + ': command sends must not include a client messageId'
    );
    assert.equal(harness.sandbox.agentChatState.pendingSends.length, 0, text + ': no pending send');
    assert.deepEqual(pendingSendMessageIds(harness.container), [], text + ': no pending bubble');
    post.resolve({ sessionId: 'ses_a', messageId: 'msg_command_result' });
    await send;
    await harness.settle();
  }
});

test('embedded Agent Chat keeps pending sends in send order across sequential sends', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const secondPost = deferredPromise();
  let postCount = 0;
  const harness = makeAgentChatPendingSendHarness(index, {
    postJson() {
      postCount += 1;
      if (postCount === 1) {
        return Promise.resolve({ sessionId: 'ses_a', messageId: '' });
      }
      return secondPost.promise;
    }
  });
  harness.input.value = 'first';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  const firstId = harness.posts[0].body.messageId;
  assert.match(firstId, /^msg_/);
  assert.deepEqual(harness.sandbox.agentChatState.pendingSends.map((entry) => entry.id), [firstId]);

  harness.input.value = 'second';
  const secondSend = harness.sandbox.sendAgentChatMessage();
  const secondId = harness.posts[1].body.messageId;
  assert.match(secondId, /^msg_/);
  assert.notEqual(secondId, firstId);
  assert.deepEqual(harness.sandbox.agentChatState.pendingSends.map((entry) => entry.id), [firstId, secondId]);
  assert.deepEqual(pendingSendMessageIds(harness.container), [firstId, secondId]);
  assert.deepEqual(
    harness.container.children.map((node) => pendingSendBubbleText(node)),
    ['first', 'second']
  );
  secondPost.resolve({ sessionId: 'ses_a', messageId: secondId });
  await secondSend;
  await harness.settle();
});

test('embedded Agent Chat older-page load prunes matched pending sends and keeps unmatched ones in order', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatPendingSendHarness(index);
  harness.sandbox.agentChatState.messages = [
    { id: 'm1', role: 'user', text: 'latest', createdAt: 100 }
  ];
  harness.sandbox.agentChatState.live = logic.agentChatEmptyLive();
  harness.sandbox.agentChatState.nextCursor = 'older-token';
  harness.sandbox.agentChatState.pendingSends = [
    { id: 'msg_match', role: 'user', text: 'matched pending', createdAt: 200, queued: true },
    { id: 'msg_keep', role: 'user', text: 'kept pending', createdAt: 300, queued: true }
  ];
  harness.sandbox.renderAgentChatMessages();
  assert.deepEqual(pendingSendMessageIds(harness.container), ['m1', 'msg_match', 'msg_keep']);

  harness.setOlderResponse({
    sessionId: 'ses_a',
    maxImages: 20,
    messages: [
      { id: 'm0', role: 'user', text: 'older', createdAt: 50 },
      { id: 'msg_match', role: 'user', text: 'matched pending', createdAt: 200 }
    ],
    queuedMessages: [],
    nextCursor: null,
    pendingForms: [],
    settledForms: []
  });
  await harness.sandbox.loadOlderAgentChat();
  await harness.settle();
  assert.deepEqual(harness.sandbox.agentChatState.pendingSends.map((entry) => entry.id), ['msg_keep']);
  assert.deepEqual(
    pendingSendMessageIds(harness.container),
    ['m0', 'msg_match', 'm1', 'msg_keep']
  );
  assert.equal(
    harness.container.children.filter((node) => node.getAttribute('data-message-id') === 'msg_match').length,
    1,
    'matched pending id must render once'
  );
});

test('standard buttons restore pre-compact base sizing and variant sizes', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const base = index.match(/\n  button \{([^}]*)\}/);
  assert.ok(base, 'missing base button rule');
  assert.match(base[1], /font:\s*inherit;/);
  assert.match(base[1], /padding:\s*6px 12px;/);
  assert.equal(/font-size:/.test(base[1]), false, 'base buttons must inherit the page font size');

  assert.equal(/padding:|font-size:/.test(indexCssRule(index, 'button.primary')), false, 'primary buttons must use base button sizing');
  assert.equal(/padding:|font-size:/.test(indexCssRule(index, 'button.danger')), false, 'danger buttons must use base button sizing');
  assert.equal(/padding:|font-size:/.test(indexCssRule(index, '.tabs button')), false, 'tab buttons must use base button sizing');
  assert.equal(/padding:|font-size:/.test(indexCssRule(index, '.context-menu button')), false, 'context-menu buttons must use base button sizing');

  const diffToggle = indexCssRule(index, '#t-diff-toggle');
  assert.match(diffToggle, /padding:\s*4px 10px/);
  assert.match(diffToggle, /font-size:\s*12px/);
  assert.match(diffToggle, /margin-left:\s*auto/);
  assert.match(diffToggle, /white-space:\s*nowrap/);

  const statusOption = indexCssRule(index, '.status-dropdown-option');
  assert.match(statusOption, /padding:\s*4px 6px/);
  assert.equal(/font-size:/.test(statusOption), false, 'status dropdown options must use base button font size');

  const narrowAction = indexCssRule(index, '.narrow-action');
  assert.match(narrowAction, /padding:\s*3px 9px/);
  assert.match(narrowAction, /font-size:\s*12px/);
  assert.match(narrowAction, /line-height:\s*18px/);
  assert.match(narrowAction, /flex:\s*none/);
  assert.match(narrowAction, /margin-top:\s*2px/);

  const rules = narrowRules(index);
  const narrowFilterButton = rules.find((candidate) => candidate.selectors.includes('html.narrow-list-mode #tickets-view .filters button'));
  assert.ok(narrowFilterButton, 'missing narrow ticket filter button sizing rule');
  assert.match(narrowFilterButton.body, /padding:\s*6px 10px/);
});

test('icon-only and structural full-width controls keep their pre-compact rules without compact font compensations', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const copyIcon = indexCssRule(index, '.copy-icon-button');
  assert.match(copyIcon, /padding:\s*4px/);
  assert.match(copyIcon, /line-height:\s*0/);
  assert.equal(/font:/.test(copyIcon), false, 'copy icon button must not carry a compact font compensation');

  const thumbOpen = indexCssRule(index, '.image-thumb-open');
  assert.match(thumbOpen, /width:\s*96px/);
  assert.match(thumbOpen, /height:\s*96px/);
  assert.match(thumbOpen, /padding:\s*0/);
  assert.equal(/font:/.test(thumbOpen), false, 'image thumb open must not carry a compact font compensation');

  const thumbRemove = indexCssRule(index, '.image-thumb-remove');
  assert.match(thumbRemove, /width:\s*22px/);
  assert.match(thumbRemove, /height:\s*22px/);
  assert.match(thumbRemove, /padding:\s*0/);
  assert.match(thumbRemove, /font-size:\s*14px/);

  const pagerButton = indexCssRule(index, '.agent-chat-form-pager-button');
  assert.match(pagerButton, /width:\s*24px/);
  assert.match(pagerButton, /height:\s*24px/);
  assert.match(pagerButton, /padding:\s*0/);
  assert.match(pagerButton, /line-height:\s*1/);
  assert.equal(/font:/.test(pagerButton), false, 'pager button must not carry a compact font compensation');

  const pickerRow = indexCssRule(index, '.picker-row');
  assert.match(pickerRow, /width:\s*100%/);
  assert.match(pickerRow, /padding:\s*8px 10px/);
  assert.equal(/font:/.test(pickerRow), false, 'picker row must not carry a compact font compensation');

  const sessionButton = indexCssRule(index, '.agent-chat-session-button');
  assert.match(sessionButton, /padding:\s*0/);
  assert.equal(/font:/.test(sessionButton), false, 'session button must not carry a compact font compensation');

  const groupHead = indexCssRule(index, '.narrow-group-head');
  assert.match(groupHead, /width:\s*100%/);
  assert.match(groupHead, /padding:\s*8px 10px/);
  assert.equal(/font:/.test(groupHead), false, 'narrow group head must not carry a compact font compensation');

  const rowTitle = indexCssRule(index, '.narrow-row-title');
  assert.match(rowTitle, /padding:\s*0/);
  assert.match(rowTitle, /font:\s*inherit/);
  assert.match(rowTitle, /font-size:\s*14px/);

  const chipButton = indexCssRule(index, '.unsaved-edit-chip-button');
  assert.match(chipButton, /padding:\s*0/);
  assert.match(chipButton, /font:\s*inherit/);

  const chipDiscard = indexCssRule(index, '.unsaved-edit-chip-discard');
  assert.match(chipDiscard, /padding:\s*0/);
  assert.match(chipDiscard, /font-size:\s*11px/);
});

test('Homes toolbar keeps Search, Reset and Add Home on one row at all widths with the search field filling beside Add Home', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const homesView = index.match(/<section id="homes-view"[^>]*>[\s\S]*?<\/section>/)[0];
  const filter = homesView.match(/<div class="filters">([\s\S]*?)<\/div>/);
  assert.ok(filter, 'missing Homes filter row');
  const queryIndex = filter[1].indexOf('id="home-option-q"');
  const resetIndex = filter[1].indexOf('id="home-option-reset"');
  const addIndex = filter[1].indexOf('id="home-option-add"');
  assert.ok(queryIndex !== -1 && resetIndex !== -1 && addIndex !== -1, 'Homes filter row must keep Search, Reset and Add Home controls');
  assert.ok(queryIndex < resetIndex && resetIndex < addIndex, 'Homes toolbar order must be Search, Reset, Add Home');
  assert.match(filter[1], /<input id="home-option-q" type="search"/);
  assert.match(filter[1], /<button id="home-option-reset" type="button" hidden>Reset<\/button>/);
  assert.match(filter[1], /<button id="home-option-add" class="primary" type="button">Add Home<\/button>/);

  const desktop = desktopCss(index);
  assert.equal(/#home-option-q\s*\{[^}]*max-width/.test(desktop), false, 'Homes search must not be capped below the available row width');
  assert.equal(/max-width:\s*20rem/.test(index), false, '20rem Homes search cap must be gone');
  const desktopSearch = desktop.match(/\.filters input\[type="search"\]\s*\{([^}]*)\}/);
  assert.ok(desktopSearch, 'missing desktop filter search rule');
  assert.match(desktopSearch[1], /flex:\s*1\s+1\s+16rem/);

  const rules = narrowRules(index);
  assert.equal(
    rules.some((candidate) => candidate.selectors.includes('#homes-view .filters')),
    false,
    'narrow Homes toolbar must rely on the base flex filter row without a narrow override'
  );
  assert.equal(
    rules.some((candidate) =>
      /grid-column|grid-row/.test(candidate.body) &&
      candidate.selectors.some((selector) =>
        selector.startsWith('#home-option-q') ||
        selector.startsWith('#home-option-reset') ||
        selector.startsWith('#home-option-add')
      )
    ),
    false,
    'narrow Homes controls must not be pinned to grid cells'
  );
  const narrowSearch = rules.find((candidate) => candidate.selectors.includes('#homes-view .filters input[type="search"]'));
  assert.ok(narrowSearch, 'missing narrow Homes search flex rule');
  assert.match(narrowSearch.body, /flex:\s*1\s+1\s+8rem/);
  assert.match(narrowSearch.body, /min-width:\s*8rem/);
  assert.match(narrowSearch.body, /width:\s*auto/);
  assert.match(narrowSearch.body, /max-width:\s*none/);
  assert.equal(/flex:\s*1\s+1\s+0\b/.test(narrowSearch.body), false, 'narrow Homes search needs a real flex basis so it wraps cleanly');
  assert.equal(/width:\s*100%/.test(narrowSearch.body), false, 'narrow Homes search must share its row with Reset and Add Home');
  const naturalWidthButtons = rules.find((candidate) =>
    candidate.selectors.includes('#home-option-add') &&
    candidate.selectors.includes('#home-option-reset')
  );
  assert.ok(naturalWidthButtons, 'missing narrow natural-width rule for Add Home and Reset');
  assert.match(naturalWidthButtons.body, /flex:\s*none/);
  assert.match(naturalWidthButtons.body, /white-space:\s*nowrap/);
});

test('agentChatDraftState normalizes the draft Home name for an enabled draft composer', () => {
  assert.deepEqual(logic.agentChatDraftState('  Ticketbox  '), {
    draft: true,
    home: 'Ticketbox'
  });
  assert.deepEqual(logic.agentChatDraftState('   '), {
    draft: false,
    home: ''
  });
  assert.deepEqual(logic.agentChatDraftState(null), {
    draft: false,
    home: ''
  });
});

test('agentChatFirstMessagePayload builds home, text, ordered imageIds and optional client messageId', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  assert.deepEqual(logic.agentChatFirstMessagePayload('  Ticketbox  ', '  hello  ', []), {
    home: 'Ticketbox',
    text: 'hello',
    imageIds: []
  });
  assert.deepEqual(logic.agentChatFirstMessagePayload('Ticketbox', '  hello  ', [image('img-b'), image('img-a')], '  msg_abc  '), {
    home: 'Ticketbox',
    text: 'hello',
    imageIds: ['img-b', 'img-a'],
    messageId: 'msg_abc'
  });
  assert.deepEqual(logic.agentChatFirstMessagePayload('Ticketbox', '   ', [image('img-a')]), {
    home: 'Ticketbox',
    text: '',
    imageIds: ['img-a']
  });
  assert.deepEqual(logic.agentChatFirstMessagePayload(null, null, null, '   '), {
    home: '',
    text: '',
    imageIds: []
  });
});

test('agentChatFirstMessageOutcome stays draft on launch failure and opens the chat preserving draft on delivery failure', () => {
  const image = (id) => ({ id: id, filename: id + '.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=' + id });
  const images = [image('img-a'), image('img-b')];
  assert.deepEqual(
    logic.agentChatFirstMessageOutcome(null, new Error('SPAWN_HOME_NOT_FOUND'), '  keep [image1]  ', images),
    {
      draft: true,
      sessionId: '',
      text: '  keep [image1]  ',
      images: images,
      error: 'SPAWN_HOME_NOT_FOUND'
    }
  );
  assert.deepEqual(
    logic.agentChatFirstMessageOutcome({}, {}, 'keep', []),
    {
      draft: true,
      sessionId: '',
      text: 'keep',
      images: [],
      error: 'Failed to send message.'
    }
  );
  assert.deepEqual(
    logic.agentChatFirstMessageOutcome({
      sessionId: ' ses_new ',
      messageId: '',
      messageErrorCode: 'AGENT_SEND_FAILED',
      messageError: 'OpenCode prompt request returned status 500'
    }, null, '  keep [image1]  ', images),
    {
      draft: false,
      sessionId: 'ses_new',
      text: '  keep [image1]  ',
      images: images,
      error: 'OpenCode prompt request returned status 500'
    }
  );
  assert.deepEqual(
    logic.agentChatFirstMessageOutcome({
      sessionId: 'ses_new',
      messageErrorCode: 'AGENT_SEND_FAILED',
      messageError: '  '
    }, null, 'keep', images),
    {
      draft: false,
      sessionId: 'ses_new',
      text: 'keep',
      images: images,
      error: 'AGENT_SEND_FAILED'
    }
  );
  assert.deepEqual(
    logic.agentChatFirstMessageOutcome({
      sessionId: 'ses_new',
      messageId: 'msg_server',
      messageErrorCode: '',
      messageError: ''
    }, null, '  clear me  ', images),
    {
      draft: false,
      sessionId: 'ses_new',
      text: '',
      images: [],
      error: ''
    }
  );
  assert.deepEqual(
    logic.agentChatFirstMessageOutcome({}, null, 'keep', images),
    {
      draft: true,
      sessionId: '',
      text: 'keep',
      images: images,
      error: 'Failed to send message.'
    }
  );
});

test('agentChatInputDisabled enables the draft composer immediately and still blocks while sending or when questions are pending', () => {
  assert.equal(logic.agentChatInputDisabled(false, false, false, [], true), false);
  assert.equal(logic.agentChatInputDisabled(false, true, false, [], true), false);
  assert.equal(logic.agentChatInputDisabled(false, false, true, [], true), true);
  assert.equal(logic.agentChatInputDisabled(false, false, false, [{ id: 'frm_1' }], true), true);
  assert.equal(logic.agentChatInputDisabled(false, false, false, [], false), true);
});

test('embedded Agent Chat draft opens with Home title, empty body, enabled focused composer and no backend requests', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.match(index, /function openAgentChatDraft\(home\) \{/);
  const draftFn = extractEmbeddedFunction(index, 'function openAgentChatDraft(home) {');
  assert.match(draftFn, /agentChatDraftHome =/);
  assert.match(draftFn, /byId\('agent-chat-input'\)\.focus\(\)/);
  ['requestData', 'postJson', 'loadAgentChat', 'loadAgentChatCommands', 'loadOpenedAgentChatEntry', 'markAgentChatRead', 'refreshAgentChats', 'showError'].forEach((name) => {
    assert.equal(draftFn.includes(name), false, 'draft open must not use ' + name);
  });
  assert.match(index, /function renderAgentChatTitle\(sessionId\) \{[\s\S]*?currentAgentChatDraft/);
  assert.match(index, /function renderAgentChatHome\(sessionId\) \{[\s\S]*?currentAgentChatDraft/);
  const closeStart = index.indexOf("byId('agent-chat-dialog').addEventListener('close'");
  const closeEnd = index.indexOf("byId('agent-chat-close')", closeStart);
  assert.ok(closeStart !== -1 && closeEnd !== -1, 'missing agent-chat-dialog close handler');
  assert.match(index.slice(closeStart, closeEnd), /agentChatDraftHome = '';/);
  const openFn = extractEmbeddedFunction(index, 'function openAgentChat(sessionId) {');
  assert.match(openFn, /agentChatDraftHome = '';/);
  const sendFn = extractEmbeddedFunction(index, 'async function sendAgentChatMessage() {');
  assert.match(sendFn, /sendAgentChatSingle/);
  const sendSingleFn = extractEmbeddedFunction(index, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {');
  assert.match(sendSingleFn, /sendAgentChatDraftMessage/);
  const draftSendFn = extractEmbeddedFunction(index, 'async function sendAgentChatDraftMessage(draftHome, typed, images, sendId) {');
  assert.match(draftSendFn, /postJson\('\/ticket\/agent-chats\/new'/);
  assert.match(draftSendFn, /TicketboxTicketLogic\.agentChatFirstMessagePayload\(/);
  assert.match(draftSendFn, /TicketboxTicketLogic\.agentChatFirstMessageOutcome\(/);
  assert.match(draftSendFn, /openAgentChat\(outcome\.sessionId/);
  assert.match(draftSendFn, /agentChatImageFlow\.reset\(outcome\.images\)/);
});

function makeAgentChatDraftHarness(indexSource, options) {
  const config = options || {};
  const source = [
    extractEmbeddedFunction(indexSource, 'function currentAgentChatDraft() {'),
    extractEmbeddedFunction(indexSource, 'function newAgentChatState() {'),
    extractEmbeddedFunction(indexSource, 'function openAgentChatDraft(home) {'),
    extractEmbeddedFunction(indexSource, 'function openAgentChat(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function closeAgentChat() {'),
    extractEmbeddedFunction(indexSource, 'function dismissAgentChatKeyboard(textarea) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatSingle(id, state, typed, images, draftHome) {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatMessage() {'),
    extractEmbeddedFunction(indexSource, 'async function sendAgentChatDraftMessage(draftHome, typed, images, sendId) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatComposerDisabled() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatInputBlocked() {'),
    extractEmbeddedFunction(indexSource, 'function updateAgentChatControls() {')
  ].join('\n\n');
  const elements = {};
  const listeners = {};
  const requests = [];
  const posts = [];
  const dialogs = [];
  const closed = [];
  const loads = [];
  const reads = [];
  const refreshes = [];
  const titleRenders = [];
  const homeRenders = [];
  const sendErrors = [];
  const focusCalls = [];
  const blurCalls = [];
  const documentRef = { activeElement: null };
  const makeElement = (tagName, id) => ({
    tagName: String(tagName || 'DIV').toUpperCase(),
    id: id || '',
    value: '',
    hidden: false,
    disabled: false,
    focused: false,
    children: [],
    attributes: {},
    setAttribute(name, value) { this.attributes[name] = String(value); },
    getAttribute(name) { return Object.prototype.hasOwnProperty.call(this.attributes, name) ? this.attributes[name] : null; },
    removeAttribute(name) { delete this.attributes[name]; },
    addEventListener(type, handler) {
      if (!listeners[id]) {
        listeners[id] = {};
      }
      listeners[id][type] = handler;
    },
    focus() {
      documentRef.activeElement = this;
      this.focused = true;
      focusCalls.push(id);
    },
    blur() {
      if (documentRef.activeElement === this) {
        documentRef.activeElement = null;
      }
      this.focused = false;
      blurCalls.push(id);
    }
  });
  const byId = (id) => {
    if (!elements[id]) {
      elements[id] = makeElement(id === 'agent-chat-input' ? 'textarea' : 'div', id);
    }
    return elements[id];
  };
  const input = byId('agent-chat-input');
  const sandbox = {
    TicketboxTicketLogic: logic,
    byId,
    document: {
      get activeElement() {
        return documentRef.activeElement;
      },
      createElement: (tagName) => makeElement(tagName)
    },
    navigator: { maxTouchPoints: 0 },
    openedAgentChatSessionId: '',
    openedAgentChatEntry: null,
    openedAgentChatTitle: '',
    agentChatEntrySeq: 0,
    agentChatSeq: 0,
    agentChatCommandsSeq: 0,
    agentChatDraftHome: '',
    agentChats: null,
    agentChatsSeq: 0,
    agentChatState: null,
    agentChatImages: [],
    agentChatImageState: { generation: 0, pending: 0, queue: [], running: false },
    renderCalls: [],
    titleRenders,
    homeRenders,
    requestData(url) {
      requests.push(url);
      return Promise.resolve({});
    },
    postJson(url, body) {
      posts.push({ url, body });
      if (config.postJson) {
        return config.postJson(url, body);
      }
      return Promise.resolve({});
    },
    clearAgentChatCommands() {},
    clearAgentChatCommandMenu() {},
    resetAgentChatCompletions() {},
    renderAgentChatTitle(sessionId) { titleRenders.push(sessionId); sandbox.renderCalls.push('title:' + sessionId); },
    renderAgentChatHome(sessionId) { homeRenders.push(sessionId); sandbox.renderCalls.push('home:' + sessionId); },
    renderAgentChatStatus(sessionId) { sandbox.renderCalls.push('status:' + sessionId); },
    renderAgentChatSubagentBadge(sessionId) { sandbox.renderCalls.push('subagent:' + sessionId); },
    resetAgentChatContextUsage() {},
    renderAgentChats() {},
    renderAgentChatMessages() { sandbox.renderCalls.push('messages'); },
    renderAgentChatError() {},
    renderAgentChatSendError(message) {
      const text = typeof message === 'string' ? message : '';
      sandbox.agentChatState.sendErrorMessage = text;
      sendErrors.push(text);
      if (sandbox.agentChatState && typeof sandbox.updateAgentChatControls === 'function') {
        sandbox.updateAgentChatControls();
      }
    },
    renderAgentChatImages() {},
    renderAgentChatCompletions() {},
    syncAgentChatImageControls() {},
    syncAgentChatAttachButton() {},
    agentChatKeepAtBottom() {},
    showDialog(dialog) {
      dialogs.push(dialog.id || '');
      dialog.open = true;
    },
    closeDialogElement(dialog) {
      closed.push(dialog.id || '');
      dialog.open = false;
    },
    markAgentChatRead(id) {
      reads.push(id);
      return Promise.resolve();
    },
    loadOpenedAgentChatEntry(id) {
      loads.push('entry:' + id);
      return Promise.resolve();
    },
    loadAgentChat(id, reset) {
      loads.push('messages:' + id + ':' + String(!!reset));
      sandbox.agentChatState.historyAvailable = true;
      if (typeof sandbox.updateAgentChatControls === 'function') {
        sandbox.updateAgentChatControls();
      }
      return Promise.resolve();
    },
    loadAgentChatCommands(id) {
      loads.push('commands:' + id);
      return Promise.resolve();
    },
    refreshAgentChats(quiet) {
      refreshes.push(quiet);
      return Promise.resolve();
    },
    agentChatEntryView() {
      return null;
    },
    agentChatImageFlow: {
      reset(images) {
        sandbox.agentChatImages = Array.isArray(images) ? images.slice() : [];
      }
    },
    console: { warn() {} }
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-draft' });
  sandbox.agentChatState = sandbox.newAgentChatState();
  return {
    sandbox,
    input,
    elements,
    requests,
    posts,
    dialogs,
    closed,
    loads,
    reads,
    refreshes,
    titleRenders,
    homeRenders,
    sendErrors,
    focusCalls,
    blurCalls,
    async settle() {
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
}

test('embedded Agent Chat draft opens empty, focuses the composer, replaces another draft and discards on close or opening a chat without requests', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatDraftHarness(indexSource);
  const image = { id: 'img-old', filename: 'old.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-old' };
  harness.input.value = 'stale draft';
  harness.sandbox.agentChatImages = [image];
  harness.sandbox.openedAgentChatSessionId = 'ses_old';

  sandboxOpenDraft(harness, '  Ticketbox  ');
  assert.equal(harness.sandbox.agentChatDraftHome, 'Ticketbox');
  assert.equal(harness.sandbox.currentAgentChatDraft().draft, true);
  assert.equal(harness.sandbox.agentChatState.maxImages, 0);
  assert.equal(harness.sandbox.openedAgentChatSessionId, '');
  assert.equal(harness.input.value, '');
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.input.focused, true);
  assert.equal(harness.sandbox.agentChatImages.length, 0);
  assert.ok(harness.dialogs.includes('agent-chat-dialog'));
  assert.deepEqual(harness.requests, []);
  assert.deepEqual(harness.posts, []);
  assert.ok(harness.titleRenders.length >= 1);

  harness.input.value = 'typed in first draft';
  harness.sandbox.agentChatImages = [image];
  sandboxOpenDraft(harness, ' Other ');
  assert.equal(harness.sandbox.agentChatDraftHome, 'Other');
  assert.equal(harness.input.value, '');
  assert.equal(harness.sandbox.agentChatImages.length, 0);
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.input.focused, true);

  harness.input.value = 'close me';
  harness.sandbox.closeAgentChat();
  assert.equal(harness.sandbox.agentChatDraftHome, '');
  assert.ok(harness.closed.includes('agent-chat-dialog'));
  assert.deepEqual(harness.requests, []);
  assert.deepEqual(harness.posts, []);

  sandboxOpenDraft(harness, 'Third');
  harness.input.value = 'discard me';
  harness.sandbox.openAgentChat(' ses_a ', {});
  assert.equal(harness.sandbox.agentChatDraftHome, '');
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_a');
  assert.equal(harness.input.value, '');
  assert.deepEqual(harness.loads, ['entry:ses_a', 'messages:ses_a:true', 'commands:ses_a']);
  assert.deepEqual(harness.reads, ['ses_a']);
  assert.deepEqual(harness.refreshes, [true]);
  assert.deepEqual(harness.posts, []);
});

function sandboxOpenDraft(harness, home) {
  harness.sandbox.agentChatDraftHome = '';
  harness.sandbox.openAgentChatDraft(home);
}

test('embedded Agent Chat draft first send blurs the composer on touch devices only after the new chat message succeeds', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const successResponse = {
    sessionId: 'ses_new',
    agent: 'opencode',
    home: 'Ticketbox',
    tmuxSession: 'dev',
    windowName: 'Ticketbox-12345678',
    messageId: 'msg_server',
    messageErrorCode: '',
    messageError: ''
  };
  const touch = makeAgentChatDraftHarness(indexSource, {
    postJson() {
      return Promise.resolve(successResponse);
    }
  });
  touch.sandbox.navigator.maxTouchPoints = 5;
  sandboxOpenDraft(touch, 'Ticketbox');
  const touchFocusBefore = touch.focusCalls.length;
  touch.input.value = 'hello';
  await touch.sandbox.sendAgentChatMessage();
  assert.equal(touch.sandbox.openedAgentChatSessionId, 'ses_new');
  assert.equal(touch.sandbox.document.activeElement, null);
  assert.equal(touch.input.focused, false);
  assert.deepEqual(touch.blurCalls, ['agent-chat-input']);
  assert.equal(touch.focusCalls.length, touchFocusBefore, 'dismissal must not focus another control');

  const desktop = makeAgentChatDraftHarness(indexSource, {
    postJson() {
      return Promise.resolve(successResponse);
    }
  });
  sandboxOpenDraft(desktop, 'Ticketbox');
  desktop.input.value = 'hello';
  await desktop.sandbox.sendAgentChatMessage();
  assert.equal(desktop.sandbox.openedAgentChatSessionId, 'ses_new');
  assert.equal(desktop.sandbox.document.activeElement, desktop.input);
  assert.equal(desktop.input.focused, true);
  assert.deepEqual(desktop.blurCalls, []);

  const launchFailed = makeAgentChatDraftHarness(indexSource, {
    postJson() {
      return Promise.reject(new Error('SPAWN_HOME_NOT_FOUND'));
    }
  });
  launchFailed.sandbox.navigator.maxTouchPoints = 5;
  sandboxOpenDraft(launchFailed, 'Ticketbox');
  launchFailed.input.value = 'hello';
  await launchFailed.sandbox.sendAgentChatMessage();
  assert.equal(launchFailed.sandbox.openedAgentChatSessionId, '');
  assert.equal(launchFailed.sandbox.document.activeElement, launchFailed.input);
  assert.equal(launchFailed.input.focused, true);
  assert.deepEqual(launchFailed.blurCalls, []);

  const deliveryFailed = makeAgentChatDraftHarness(indexSource, {
    postJson() {
      return Promise.resolve({
        sessionId: 'ses_new',
        agent: 'opencode',
        home: 'Ticketbox',
        tmuxSession: 'dev',
        windowName: 'Ticketbox-12345678',
        messageId: '',
        messageErrorCode: 'AGENT_SEND_FAILED',
        messageError: 'OpenCode prompt request returned status 500'
      });
    }
  });
  deliveryFailed.sandbox.navigator.maxTouchPoints = 5;
  sandboxOpenDraft(deliveryFailed, 'Ticketbox');
  deliveryFailed.input.value = 'hello';
  await deliveryFailed.sandbox.sendAgentChatMessage();
  assert.equal(deliveryFailed.sandbox.openedAgentChatSessionId, 'ses_new');
  assert.equal(deliveryFailed.sandbox.document.activeElement, deliveryFailed.input);
  assert.deepEqual(deliveryFailed.blurCalls, []);

  const invalid = makeAgentChatDraftHarness(indexSource);
  invalid.sandbox.navigator.maxTouchPoints = 5;
  sandboxOpenDraft(invalid, 'Ticketbox');
  await invalid.sandbox.sendAgentChatMessage();
  assert.equal(invalid.posts.length, 0);
  assert.equal(invalid.sandbox.document.activeElement, invalid.input);
  assert.deepEqual(invalid.blurCalls, []);

  const exitIgnored = makeAgentChatDraftHarness(indexSource);
  exitIgnored.sandbox.navigator.maxTouchPoints = 5;
  sandboxOpenDraft(exitIgnored, 'Ticketbox');
  exitIgnored.input.value = ' EXIT ';
  await exitIgnored.sandbox.sendAgentChatMessage();
  assert.equal(exitIgnored.sandbox.document.activeElement, exitIgnored.input);
  assert.deepEqual(exitIgnored.blurCalls, []);
});

test('embedded Agent Chat draft first send posts one first-message request and stays draft with text, images and error on launch failure', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const deferred = deferredPromise();
  const harness = makeAgentChatDraftHarness(indexSource, {
    postJson() {
      return deferred.promise;
    }
  });
  const firstImage = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  const secondImage = { id: 'img-b', filename: 'b.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-b' };
  sandboxOpenDraft(harness, 'Ticketbox');
  harness.input.value = '  keep [image1]  ';
  harness.sandbox.agentChatImages = [firstImage, secondImage];

  const firstSend = harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/new');
  assert.deepEqual({
    home: harness.posts[0].body.home,
    text: harness.posts[0].body.text,
    imageIds: harness.posts[0].body.imageIds
  }, {
    home: 'Ticketbox',
    text: 'keep [image1]',
    imageIds: ['img-a', 'img-b']
  });
  assert.match(harness.posts[0].body.messageId, /^msg_/);
  assert.equal(harness.input.disabled, true);
  const secondSend = harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 1, 'second send while first-message request is in flight must be blocked');

  deferred.reject(new Error('SPAWN_HOME_NOT_FOUND'));
  await firstSend;
  await secondSend;
  assert.equal(harness.sandbox.agentChatDraftHome, 'Ticketbox');
  assert.equal(harness.sandbox.openedAgentChatSessionId, '');
  assert.equal(harness.input.value, '  keep [image1]  ');
  assert.deepEqual(Array.from(harness.sandbox.agentChatImages, (image) => image.id), ['img-a', 'img-b']);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'SPAWN_HOME_NOT_FOUND');
  assert.equal(harness.sandbox.agentChatState.sending, false);
  assert.equal(harness.sandbox.agentChatState.pendingSends.length, 0);
  assert.equal(harness.input.disabled, false);
  assert.deepEqual(harness.loads, []);
});

test('embedded Agent Chat draft first send opens returned chat with typed text, images and delivery error when launch succeeds but delivery fails', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatDraftHarness(indexSource, {
    postJson() {
      return Promise.resolve({
        sessionId: ' ses_new ',
        agent: 'opencode',
        home: 'Ticketbox',
        tmuxSession: 'dev',
        windowName: 'Ticketbox-12345678',
        messageId: '',
        messageErrorCode: 'AGENT_SEND_FAILED',
        messageError: 'OpenCode prompt request returned status 500'
      });
    }
  });
  const image = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  sandboxOpenDraft(harness, 'Ticketbox');
  harness.input.value = '  keep [image1]  ';
  harness.sandbox.agentChatImages = [image];

  await harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.sandbox.agentChatDraftHome, '');
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_new');
  assert.equal(harness.input.value, '  keep [image1]  ');
  assert.deepEqual(Array.from(harness.sandbox.agentChatImages, (item) => item.id), ['img-a']);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, 'OpenCode prompt request returned status 500');
  assert.equal(harness.sandbox.agentChatState.sending, false);
  assert.equal(harness.input.disabled, false);
  assert.deepEqual(harness.loads, ['entry:ses_new', 'messages:ses_new:true', 'commands:ses_new']);
  assert.deepEqual(harness.reads, ['ses_new']);
  assert.deepEqual(harness.refreshes, [true]);
});

test('embedded Agent Chat draft first send opens returned chat, clears draft text and images, and refreshes Agents on successful delivery', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatDraftHarness(indexSource, {
    postJson() {
      return Promise.resolve({
        sessionId: 'ses_new',
        agent: 'opencode',
        home: 'Ticketbox',
        tmuxSession: 'dev',
        windowName: 'Ticketbox-12345678',
        messageId: 'msg_server',
        messageErrorCode: '',
        messageError: ''
      });
    }
  });
  const image = { id: 'img-a', filename: 'a.png', contentType: 'image/png', size: 1, url: '/ticket/image?id=img-a' };
  sandboxOpenDraft(harness, 'Ticketbox');
  harness.input.value = 'hello';
  harness.sandbox.agentChatImages = [image];

  await harness.sandbox.sendAgentChatMessage();
  assert.equal(harness.posts.length, 1);
  assert.equal(harness.posts[0].url, '/ticket/agent-chats/new');
  assert.equal(harness.sandbox.agentChatDraftHome, '');
  assert.equal(harness.sandbox.openedAgentChatSessionId, 'ses_new');
  assert.equal(harness.input.value, '');
  assert.equal(harness.sandbox.agentChatImages.length, 0);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
  assert.equal(harness.sandbox.agentChatState.sending, false);
  assert.equal(harness.input.disabled, false);
  assert.deepEqual(harness.loads, ['entry:ses_new', 'messages:ses_new:true', 'commands:ses_new']);
  assert.deepEqual(harness.refreshes, [true]);
});

test('embedded Agent Chat draft Exit clears the draft composer without starting a session or tmux close', async () => {
  const indexSource = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatDraftHarness(indexSource);
  sandboxOpenDraft(harness, 'Ticketbox');
  harness.input.value = ' EXIT ';
  await harness.sandbox.sendAgentChatMessage();
  await harness.settle();
  assert.equal(harness.input.value, '');
  assert.equal(harness.sandbox.agentChatDraftHome, 'Ticketbox');
  assert.equal(harness.sandbox.openedAgentChatSessionId, '');
  assert.deepEqual(harness.posts, []);
  assert.deepEqual(harness.requests, []);
  assert.deepEqual(harness.loads, []);
  assert.deepEqual(harness.closed, []);
  assert.equal(harness.input.disabled, false);
  assert.equal(harness.sandbox.agentChatState.sendErrorMessage, '');
});

test('agentChatMessagesData preserves ordered assistant text and tool parts and drops malformed parts', () => {
  const tool = (overrides) => Object.assign({
    type: 'tool',
    id: 'prt_1',
    name: 'shell',
    status: 'completed',
    input: { command: 'ls' },
    output: 'file.txt',
    error: '',
    truncated: false,
    createdAt: 123
  }, overrides);
  const page = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    messages: [
      {
        id: 'm_user',
        role: 'user',
        text: 'hello',
        createdAt: 1,
        parts: [{ type: 'text', text: 'ignored on user' }]
      },
      {
        id: 'm_asst',
        role: 'assistant',
        text: 'first\n\nsecond',
        createdAt: 10,
        parts: [
          { type: 'text', text: 'first' },
          tool({ statusLabel: ' Completed ' }),
          { type: 'text', text: '   ' },
          { type: 'reasoning', text: 'hidden' },
          tool({ id: '   ' }),
          tool({ id: 'prt_noname', name: '  ' }),
          tool({
            id: 'prt_2',
            name: 'read',
            status: 'weird',
            statusLabel: 42,
            input: ['not', 'object'],
            output: 42,
            error: null,
            truncated: 'yes',
            createdAt: 'bad'
          }),
          tool({ id: 'prt_1', name: 'duplicate id' }),
          { type: 'text', text: 'second' }
        ]
      },
      {
        id: 'm_empty_parts',
        role: 'assistant',
        text: 'fallback text',
        createdAt: 20,
        parts: []
      },
      {
        id: 'm_absent_parts',
        role: 'assistant',
        text: 'no parts field',
        createdAt: 30
      }
    ]
  });
  assert.equal(page.messages[0].parts, undefined);
  assert.deepEqual(page.messages[1].parts, [
    { type: 'text', text: 'first' },
    {
      type: 'tool',
      id: 'prt_1',
      name: 'shell',
      status: 'completed',
      statusLabel: 'Completed',
      input: { command: 'ls' },
      output: 'file.txt',
      error: '',
      truncated: false,
      createdAt: 123
    },
    {
      type: 'tool',
      id: 'prt_2',
      name: 'read',
      status: 'running',
      statusLabel: '',
      input: {},
      output: '',
      error: '',
      truncated: false,
      createdAt: 0
    },
    { type: 'text', text: 'second' }
  ]);
  assert.equal(page.messages[2].parts, undefined);
  assert.equal(page.messages[3].parts, undefined);

  const older = [
    {
      id: 'm_old',
      role: 'assistant',
      text: 'old',
      createdAt: 5,
      parts: [{ type: 'tool', id: 'prt_old', name: 'glob', status: 'failed', input: { pattern: '*.js' }, output: '', error: 'boom', truncated: true, createdAt: 6 }]
    }
  ];
  const merged = logic.agentChatMergeMessages(page.messages, older);
  assert.deepEqual(merged[0].parts, [{ type: 'tool', id: 'prt_old', name: 'glob', status: 'failed', statusLabel: '', input: { pattern: '*.js' }, output: '', error: 'boom', truncated: true, createdAt: 6 }]);
  assert.equal(merged.find((message) => message.id === 'm_asst').parts.length, 4);

  let live = logic.agentChatEmptyLive();
  live = logic.agentChatApplyDelta(live, {
    sessionId: 'ses_a',
    type: 'delta',
    assistantMessageId: 'm_asst',
    ordinal: 0,
    delta: ' more'
  });
  const liveMerged = logic.agentChatMergeLiveMessages(page.messages, live);
  assert.equal(liveMerged.find((message) => message.id === 'm_asst').text, 'first\n\nsecond more');
  assert.deepEqual(
    liveMerged.find((message) => message.id === 'm_asst').parts,
    page.messages[1].parts.map((part, index) => (
      index === page.messages[1].parts.length - 1 ? Object.assign({}, part, { text: 'second more' }) : part
    ))
  );
  assert.equal(page.messages[1].parts[page.messages[1].parts.length - 1].text, 'second');
});

test('agentChatMergeLiveMessages keeps assistant parts consistent with streamed text', () => {
  const liveDelta = (messageId, ordinal, delta) => logic.agentChatApplyDelta(logic.agentChatEmptyLive(), {
    sessionId: 'ses_a',
    type: 'delta',
    assistantMessageId: messageId,
    ordinal: ordinal,
    delta: delta
  });
  const tool = (overrides) => Object.assign({
    type: 'tool',
    id: 'p1',
    name: 'shell',
    status: 'running',
    input: {},
    output: '',
    error: '',
    truncated: false,
    createdAt: 0,
    statusLabel: ''
  }, overrides);

  const plainBase = [
    { id: 'm_plain', role: 'assistant', text: 'Hi', createdAt: 1, parts: [{ type: 'text', text: 'Hi' }] }
  ];
  const plainMerged = logic.agentChatMergeLiveMessages(plainBase, liveDelta('m_plain', 0, ' there'));
  assert.equal(plainMerged[0].text, 'Hi there');
  assert.deepEqual(plainMerged[0].parts, [{ type: 'text', text: 'Hi there' }]);
  assert.deepEqual(plainBase[0].parts, [{ type: 'text', text: 'Hi' }], 'must not mutate input parts');
  assert.notEqual(plainMerged[0].parts[0], plainBase[0].parts[0]);

  const textToolTextBase = [
    {
      id: 'm_text_tool_text',
      role: 'assistant',
      text: 'First\n\nSecond',
      createdAt: 2,
      parts: [{ type: 'text', text: 'First' }, tool({}), { type: 'text', text: 'Second' }]
    }
  ];
  const textToolTextMerged = logic.agentChatMergeLiveMessages(textToolTextBase, liveDelta('m_text_tool_text', 0, ' more'));
  assert.equal(textToolTextMerged[0].text, 'First\n\nSecond more');
  assert.deepEqual(textToolTextMerged[0].parts, [
    { type: 'text', text: 'First' },
    tool({}),
    { type: 'text', text: 'Second more' }
  ]);
  assert.equal(textToolTextBase[0].parts[2].text, 'Second', 'must not mutate the last text part');

  const textToolBase = [
    {
      id: 'm_text_tool',
      role: 'assistant',
      text: 'First',
      createdAt: 3,
      parts: [{ type: 'text', text: 'First' }, tool({})]
    }
  ];
  const textToolMerged = logic.agentChatMergeLiveMessages(textToolBase, liveDelta('m_text_tool', 1, 'Second'));
  assert.equal(textToolMerged[0].text, 'First\n\nSecond');
  assert.deepEqual(textToolMerged[0].parts, [
    { type: 'text', text: 'First' },
    tool({}),
    { type: 'text', text: 'Second' }
  ]);
  assert.equal(textToolBase[0].parts.length, 2, 'must not append to input parts');

  const toolOnlyBase = [
    { id: 'm_tool_only', role: 'assistant', text: '', createdAt: 4, parts: [tool({})] }
  ];
  const toolOnlyMerged = logic.agentChatMergeLiveMessages(toolOnlyBase, liveDelta('m_tool_only', 0, 'Working'));
  assert.equal(toolOnlyMerged[0].text, 'Working');
  assert.deepEqual(toolOnlyMerged[0].parts, [tool({}), { type: 'text', text: 'Working' }]);
  assert.equal(toolOnlyBase[0].parts.length, 1, 'must not append to input parts for a tool-only message');

  const fence = '```go\npackage main\n\nfunc main() {}\n```';
  const fenceBase = [
    { id: 'm_fence', role: 'assistant', text: 'Intro', createdAt: 5, parts: [{ type: 'text', text: 'Intro' }] }
  ];
  const fenceMerged = logic.agentChatMergeLiveMessages(fenceBase, liveDelta('m_fence', 0, '\n\n' + fence));
  assert.equal(fenceMerged[0].text, 'Intro\n\n' + fence);
  assert.deepEqual(fenceMerged[0].parts, [
    { type: 'text', text: 'Intro\n\n' + fence }
  ]);

  const fenceInlineBase = [
    { id: 'm_fence_inline', role: 'assistant', text: 'Intro', createdAt: 6, parts: [{ type: 'text', text: 'Intro' }] }
  ];
  const fenceInlineMerged = logic.agentChatMergeLiveMessages(fenceInlineBase, liveDelta('m_fence_inline', 0, '\n' + fence));
  assert.deepEqual(fenceInlineMerged[0].parts, [{ type: 'text', text: 'Intro\n' + fence }]);

  const fenceMidBase = [
    { id: 'm_fence_mid', role: 'assistant', text: 'Intro\n\n```go\nfunc a() {', createdAt: 7, parts: [{ type: 'text', text: 'Intro\n\n```go\nfunc a() {' }] }
  ];
  const fenceMidMerged = logic.agentChatMergeLiveMessages(fenceMidBase, liveDelta('m_fence_mid', 0, '\n\nfunc b() {}\n```'));
  assert.equal(fenceMidMerged[0].parts.length, 1);
  assert.equal(fenceMidMerged[0].parts[0].text, 'Intro\n\n```go\nfunc a() {\n\nfunc b() {}\n```');
});

test('agentChatToolSummary formats key input per tool name with fallbacks and shortens long summaries', () => {
  assert.equal(logic.agentChatToolSummary('shell', { command: '  echo hi  \nsecond line' }), 'echo hi');
  assert.equal(logic.agentChatToolSummary('shell', { command: '   \nnext' }), '');
  assert.equal(logic.agentChatToolSummary('shell', { path: '/tmp/file' }), '');
  assert.equal(logic.agentChatToolSummary('read', { path: ' /src/a.js ' }), '/src/a.js');
  assert.equal(logic.agentChatToolSummary('write', { path: 'out.txt' }), 'out.txt');
  assert.equal(logic.agentChatToolSummary('edit', { path: 'src/b.js' }), 'src/b.js');
  assert.equal(logic.agentChatToolSummary('glob', { pattern: '**/*.go' }), '**/*.go');
  assert.equal(logic.agentChatToolSummary('glob', { pattern: '**/*.go', path: 'internal' }), '**/*.go in internal');
  assert.equal(logic.agentChatToolSummary('glob', { path: 'internal' }), 'internal');
  assert.equal(logic.agentChatToolSummary('glob', { pattern: '  ', path: ' internal ' }), 'internal');
  assert.equal(logic.agentChatToolSummary('grep', { pattern: 'func main' }), 'func main');
  assert.equal(logic.agentChatToolSummary('grep', { pattern: 'func main', path: 'cmd' }), 'func main in cmd');
  assert.equal(logic.agentChatToolSummary('grep', { path: 'cmd' }), 'cmd');
  assert.equal(logic.agentChatToolSummary('grep', { pattern: '', path: '  ' }), '');
  assert.equal(logic.agentChatToolSummary('webfetch', { url: 'https://example.test/a' }), 'https://example.test/a');
  assert.equal(logic.agentChatToolSummary('subagent', { description: 'Inspect repo', agent: 'explorer' }), 'Inspect repo');
  assert.equal(logic.agentChatToolSummary('subagent', { description: '  ', agent: 'explorer' }), 'explorer');
  assert.equal(logic.agentChatToolSummary('skill', { id: 'tdd' }), 'tdd');
  assert.equal(logic.agentChatToolSummary('custom', { first: 42, second: '  ', third: ' value ', fourth: 'later' }), 'value');
  assert.equal(logic.agentChatToolSummary('custom', { first: true, second: null, third: [] }), '');
  assert.equal(logic.agentChatToolSummary('custom', null), '');
  assert.equal(logic.agentChatToolSummary(null, { value: 'x' }), 'x');

  const long = 'a'.repeat(200);
  const shortened = logic.agentChatToolSummary('shell', { command: long });
  assert.equal(shortened.length, 120);
  assert.equal(shortened.endsWith('\u2026'), true);
  assert.equal(shortened.slice(0, 119), 'a'.repeat(119));
  assert.equal(logic.agentChatToolSummaryFull('shell', { command: long }), long);
  assert.equal(logic.agentChatToolSummaryFull('glob', { path: 'internal' }), 'internal');
  assert.equal(logic.agentChatToolSummaryFull('glob', { pattern: '**/*.go', path: 'internal' }), '**/*.go in internal');
});

test('agentChatToolKey and expanded toggle state key rows per session message and part and stay pure', () => {
  const key = logic.agentChatToolKey('ses_a', 'm1', 'p1');
  assert.notEqual(key, '');
  assert.equal(key, logic.agentChatToolKey(' ses_a ', ' m1 ', ' p1 '));
  assert.notEqual(key, logic.agentChatToolKey('ses_b', 'm1', 'p1'));
  assert.notEqual(key, logic.agentChatToolKey('ses_a', 'm2', 'p1'));
  assert.notEqual(key, logic.agentChatToolKey('ses_a', 'm1', 'p2'));
  assert.equal(logic.agentChatToolKey('', 'm1', 'p1'), '');
  assert.equal(logic.agentChatToolKey('ses_a', '  ', 'p1'), '');
  assert.equal(logic.agentChatToolKey('ses_a', 'm1', null), '');

  const empty = {};
  assert.equal(logic.agentChatToolExpanded(empty, key), false);
  assert.equal(logic.agentChatToolExpanded(null, key), false);
  assert.equal(logic.agentChatToolExpanded({}, ''), false);

  const opened = logic.agentChatToolToggle(empty, key);
  assert.equal(logic.agentChatToolExpanded(opened, key), true);
  assert.equal(logic.agentChatToolExpanded(empty, key), false, 'toggle must not mutate the previous map');
  assert.equal(logic.agentChatToolExpanded(opened, logic.agentChatToolKey('ses_b', 'm1', 'p1')), false);
  assert.equal(logic.agentChatToolExpanded(logic.agentChatToolToggle(opened, ''), key), true);

  const closed = logic.agentChatToolToggle(opened, key);
  assert.equal(logic.agentChatToolExpanded(closed, key), false);
  assert.equal(logic.agentChatToolExpanded(opened, key), true, 'collapsing must not mutate the previous map');
  assert.deepEqual(logic.agentChatToolToggle(null, ''), {});
});

function makeAgentChatToolRowsHarness(indexSource, options) {
  const config = options || {};
  const source = [
    'var expandedAgentChatTools = {};',
    'var openedAgentChatSessionId = ' + JSON.stringify(config.sessionId || 'ses_a') + ';',
    extractEmbeddedFunction(indexSource, 'function agentChatSettledFormNode(form) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatCompactionNode(message) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatToolPartNode(messageId, part) {'),
    extractEmbeddedFunction(indexSource, 'function agentChatMessageNode(message) {')
  ].join('\n\n');
  const sandbox = {
    TicketboxTicketLogic: logic,
    document: { createElement: makeQuestionFormNode },
    window: {}
  };
  vm.createContext(sandbox);
  vm.runInContext(source, sandbox, { filename: 'index.htm#agent-chat-tool-rows' });
  return {
    sandbox,
    render(message) {
      return sandbox.agentChatMessageNode(message);
    },
    expanded() {
      return sandbox.expandedAgentChatTools;
    }
  };
}

function toolPart(overrides) {
  return Object.assign({
    type: 'tool',
    id: 'p1',
    name: 'shell',
    status: 'running',
    input: { command: 'ls -la' },
    output: '',
    error: '',
    truncated: false,
    createdAt: 100
  }, overrides);
}

test('embedded Agent Chat renders assistant text and tool rows interleaved with collapsed headers and expandable details', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatToolRowsHarness(index, { sessionId: 'ses_a' });
  const wrap = harness.render({
    id: 'm1',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: 'Let me check\n\nDone',
    createdAt: 0,
    settledForms: [],
    parts: [
      { type: 'text', text: 'Let me check' },
      toolPart({ id: 'p1', statusLabel: 'Running' }),
      toolPart({
        id: 'p2',
        name: 'read',
        status: 'failed',
        statusLabel: 'Failed',
        input: { path: '/tmp/a <b>' },
        output: 'partial <img src=x onerror=alert(1)>',
        error: 'EACCES <bad>',
        truncated: true
      }),
      { type: 'text', text: 'Done' }
    ]
  });
  assert.deepEqual(
    wrap.children.map((node) => node.className),
    ['agent-chat-role', 'agent-chat-bubble', 'agent-chat-tool-row', 'agent-chat-tool-row', 'agent-chat-bubble']
  );
  const bubbles = wrap.children.filter((node) => node.className === 'agent-chat-bubble');
  assert.equal(bubbles.length, 2);
  assert.equal(bubbles[0].children[0].className, 'agent-chat-markdown');
  assert.equal(bubbles[0].children[0].innerHTML, 'Let me check');
  assert.equal(bubbles[1].children[0].innerHTML, 'Done');

  const rows = wrap.children.filter((node) => node.className === 'agent-chat-tool-row');
  const firstHeader = rows[0].children[0];
  assert.equal(firstHeader.tagName, 'BUTTON');
  assert.equal(firstHeader.type, 'button');
  assert.equal(firstHeader.getAttribute('aria-expanded'), 'false');
  const firstDetails = rows[0].children[1];
  assert.equal(firstDetails.className, 'agent-chat-tool-details');
  assert.equal(firstDetails.hidden, true);
  assert.equal(firstHeader.getAttribute('aria-controls'), firstDetails.id);
  assert.equal(firstDetails.id !== '', true);
  const firstHeaderNodes = flattenFakeDom(firstHeader);
  assert.equal(firstHeaderNodes.find((node) => node.className === 'agent-chat-tool-chevron') !== undefined, true);
  assert.equal(firstHeaderNodes.find((node) => node.className === 'agent-chat-tool-name').textContent, 'shell');
  assert.equal(firstHeaderNodes.find((node) => node.className === 'agent-chat-tool-summary').textContent, 'ls -la');
  const firstStatus = firstHeaderNodes.find((node) => node.className === 'agent-chat-tool-status');
  assert.equal(firstStatus.textContent, 'Running');
  assert.equal(firstStatus.getAttribute('data-status'), 'running');
  const firstPre = flattenFakeDom(firstDetails).filter((node) => node.tagName === 'PRE');
  assert.equal(firstPre.length, 1);
  assert.equal(firstPre[0].className, 'agent-chat-tool-input');
  assert.equal(firstPre[0].textContent, JSON.stringify({ command: 'ls -la' }, null, 2));
  assert.equal(flattenFakeDom(firstDetails).some((node) => node.className === 'agent-chat-tool-truncated'), false);

  const secondHeader = rows[1].children[0];
  const secondDetails = rows[1].children[1];
  const secondHeaderNodes = flattenFakeDom(secondHeader);
  assert.equal(secondHeader.getAttribute('aria-expanded'), 'false');
  assert.equal(secondDetails.hidden, true);
  assert.equal(secondHeaderNodes.find((node) => node.className === 'agent-chat-tool-name').textContent, 'read');
  assert.equal(secondHeaderNodes.find((node) => node.className === 'agent-chat-tool-summary').textContent, '/tmp/a <b>');
  const secondStatus = secondHeaderNodes.find((node) => node.className === 'agent-chat-tool-status');
  assert.equal(secondStatus.textContent, 'Failed');
  assert.equal(secondStatus.getAttribute('data-status'), 'failed');
  const secondDetailsNodes = flattenFakeDom(secondDetails);
  const inputPre = secondDetailsNodes.find((node) => node.className === 'agent-chat-tool-input');
  const outputPre = secondDetailsNodes.find((node) => node.className === 'agent-chat-tool-output');
  const errorPre = secondDetailsNodes.find((node) => node.className === 'agent-chat-tool-error');
  assert.equal(inputPre.textContent, JSON.stringify({ path: '/tmp/a <b>' }, null, 2));
  assert.equal(outputPre.textContent, 'partial <img src=x onerror=alert(1)>');
  assert.equal(errorPre.textContent, 'EACCES <bad>');
  assert.equal(outputPre.innerHTML, undefined);
  assert.equal(errorPre.innerHTML, undefined);
  assert.equal(secondHeaderNodes.find((node) => node.className === 'agent-chat-tool-summary').innerHTML, undefined);
  assert.equal(secondDetailsNodes.find((node) => node.className === 'agent-chat-tool-truncated').textContent, 'Output truncated');
});

test('embedded Agent Chat tool summary title carries the full summary while the label stays shortened', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatToolRowsHarness(index, { sessionId: 'ses_a' });
  const long = 'echo ' + 'a'.repeat(180);
  const wrap = harness.render({
    id: 'm1',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: '',
    createdAt: 0,
    settledForms: [],
    parts: [toolPart({ id: 'p_long', input: { command: long }, statusLabel: 'Running' })]
  });
  const row = wrap.children.find((node) => node.className === 'agent-chat-tool-row');
  const summary = flattenFakeDom(row.children[0]).find((node) => node.className === 'agent-chat-tool-summary');
  assert.equal(summary.title, long);
  assert.equal(summary.textContent, logic.agentChatToolSummary('shell', { command: long }));
  assert.equal(summary.textContent.length, 120);
  assert.equal(summary.textContent.endsWith('\u2026'), true);
});

test('embedded Agent Chat tool rows toggle on click, keep expanded state across re-renders and fall back to text without parts', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatToolRowsHarness(index, { sessionId: 'ses_a' });
  const running = {
    id: 'm1',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: 'Working',
    createdAt: 0,
    settledForms: [],
    parts: [{ type: 'text', text: 'Working' }, toolPart({ id: 'p1', status: 'running' })]
  };
  const first = harness.render(running);
  const firstRow = first.children.find((node) => node.className === 'agent-chat-tool-row');
  const firstHeader = firstRow.children[0];
  const firstDetails = firstRow.children[1];
  firstHeader.click();
  assert.equal(firstHeader.getAttribute('aria-expanded'), 'true');
  assert.equal(firstDetails.hidden, false);
  const key = logic.agentChatToolKey('ses_a', 'm1', 'p1');
  assert.equal(logic.agentChatToolExpanded(harness.expanded(), key), true);

  const refreshed = harness.render({
    id: 'm1',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: 'Working',
    createdAt: 0,
    settledForms: [],
    parts: [{
      type: 'tool',
      id: 'p1',
      name: 'shell',
      status: 'completed',
      statusLabel: 'Completed',
      input: { command: 'ls -la' },
      output: 'done',
      error: '',
      truncated: false,
      createdAt: 100
    }]
  });
  const refreshedRow = refreshed.children.find((node) => node.className === 'agent-chat-tool-row');
  const refreshedHeader = refreshedRow.children[0];
  const refreshedDetails = refreshedRow.children[1];
  assert.equal(refreshedHeader.getAttribute('aria-expanded'), 'true');
  assert.equal(refreshedDetails.hidden, false);
  assert.equal(
    flattenFakeDom(refreshedHeader).find((node) => node.className === 'agent-chat-tool-status').textContent,
    'Completed'
  );
  assert.equal(
    flattenFakeDom(refreshedDetails).find((node) => node.className === 'agent-chat-tool-output').textContent,
    'done'
  );

  const otherMessage = harness.render({
    id: 'm2',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: '',
    createdAt: 0,
    settledForms: [],
    parts: [toolPart({ id: 'p1' })]
  });
  assert.deepEqual(otherMessage.children.map((node) => node.className), ['agent-chat-role', 'agent-chat-tool-row']);
  const otherRow = otherMessage.children[1];
  assert.equal(otherRow.children[0].getAttribute('aria-expanded'), 'false');
  assert.equal(otherRow.children[1].hidden, true);
  assert.equal(
    flattenFakeDom(otherRow.children[0]).find((node) => node.className === 'agent-chat-tool-status').textContent,
    'running'
  );

  refreshedHeader.click();
  assert.equal(refreshedHeader.getAttribute('aria-expanded'), 'false');
  assert.equal(refreshedDetails.hidden, true);
  assert.equal(logic.agentChatToolExpanded(harness.expanded(), key), false);

  const fallbackAbsent = harness.render({
    id: 'm3',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: '**fallback**',
    createdAt: 0,
    settledForms: []
  });
  assert.deepEqual(fallbackAbsent.children.map((node) => node.className), ['agent-chat-role', 'agent-chat-bubble']);
  assert.equal(fallbackAbsent.children[1].children[0].innerHTML, '**fallback**');
  assert.equal(flattenFakeDom(fallbackAbsent).some((node) => node.className === 'agent-chat-tool-row'), false);

  const fallbackEmpty = harness.render({
    id: 'm4',
    role: logic.AGENT_CHAT_ROLE_ASSISTANT,
    text: 'plain fallback',
    createdAt: 0,
    settledForms: [],
    parts: []
  });
  assert.equal(flattenFakeDom(fallbackEmpty).some((node) => node.className === 'agent-chat-tool-row'), false);
  assert.equal(fallbackEmpty.children[1].children[0].innerHTML, 'plain fallback');
});

test('embedded Agent Chat renders tool rows from history and keeps expanded state across refreshes and older-page merges', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const page = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    messages: [
      {
        id: 'm2',
        role: 'assistant',
        text: 'working',
        createdAt: 2,
        parts: [
          { type: 'text', text: 'working' },
          toolPart({ id: 'p2', status: 'running' })
        ]
      }
    ]
  });
  const harness = makeAgentChatMessagesRenderHarness(index, {
    historyAvailable: true,
    messages: page.messages,
    queuedMessages: [],
    pendingSends: [],
    pendingForms: [],
    settledForms: page.settledForms,
    live: logic.agentChatEmptyLive()
  }, { sessionId: 'ses_a' });
  const findRow = (id) => {
    const message = harness.container.children.find((node) => node.getAttribute('data-message-id') === id);
    return message ? message.children.find((node) => node.className === 'agent-chat-tool-row') : null;
  };
  const initialRow = findRow('m2');
  assert.ok(initialRow, 'history must render the tool row');
  initialRow.children[0].click();
  assert.equal(initialRow.children[0].getAttribute('aria-expanded'), 'true');

  const refreshed = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    messages: [
      {
        id: 'm2',
        role: 'assistant',
        text: 'working',
        createdAt: 2,
        parts: [
          { type: 'text', text: 'working' },
          toolPart({ id: 'p2', status: 'completed', statusLabel: 'Completed', output: 'ok' })
        ]
      }
    ]
  });
  harness.sandbox.agentChatState.messages = refreshed.messages;
  harness.sandbox.renderAgentChatMessages();
  const refreshedRow = findRow('m2');
  const refreshedHeader = refreshedRow.children[0];
  assert.equal(refreshedHeader.getAttribute('aria-expanded'), 'true', 'refresh must keep the row expanded');
  assert.equal(refreshedRow.children[1].hidden, false);
  assert.equal(
    flattenFakeDom(refreshedHeader).find((node) => node.className === 'agent-chat-tool-status').textContent,
    'Completed'
  );
  assert.equal(
    flattenFakeDom(refreshedRow.children[1]).find((node) => node.className === 'agent-chat-tool-output').textContent,
    'ok'
  );

  const older = logic.agentChatMessagesData({
    sessionId: 'ses_a',
    messages: [
      {
        id: 'm1',
        role: 'assistant',
        text: '',
        createdAt: 1,
        parts: [toolPart({ id: 'p1', name: 'read', input: { path: 'README.md' }, status: 'completed' })]
      }
    ]
  });
  harness.sandbox.agentChatState.messages = logic.agentChatMergeMessages(
    harness.sandbox.agentChatState.messages,
    older.messages
  );
  harness.sandbox.renderAgentChatMessages();
  assert.deepEqual(harness.container.children.map((node) => node.getAttribute('data-message-id')), ['m1', 'm2']);
  assert.equal(findRow('m2').children[0].getAttribute('aria-expanded'), 'true');
  assert.equal(findRow('m1').children[0].getAttribute('aria-expanded'), 'false');
});

test('Agent Chat tool rows style collapsed headers, rotating chevrons, hidden details and scrollable pre blocks', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const desktop = desktopCss(index);
  const row = desktop.match(/\n\s*\.agent-chat-tool-row\s*\{([^}]*)\}/);
  assert.ok(row, 'missing .agent-chat-tool-row rule');
  assert.match(row[1], /align-self:\s*flex-start/);
  assert.match(row[1], /max-width:\s*95%/);
  assert.match(row[1], /min-width:\s*0/);
  const header = desktop.match(/\n\s*\.agent-chat-tool-header\s*\{([^}]*)\}/);
  assert.ok(header, 'missing .agent-chat-tool-header rule');
  assert.match(header[1], /display:\s*flex/);
  assert.match(header[1], /align-items:\s*center/);
  assert.match(header[1], /gap:\s*8px/);
  assert.match(header[1], /width:\s*100%/);
  assert.match(header[1], /cursor:\s*pointer/);
  assert.match(header[1], /text-align:\s*left/);
  assert.match(header[1], /background:\s*transparent/);
  assert.match(header[1], /color:\s*var\(--text\)/);
  assert.match(desktop, /\.agent-chat-tool-header:focus-visible\s*\{[^}]*outline:\s*2px solid var\(--accent\)/);
  const chevron = desktop.match(/\n\s*\.agent-chat-tool-chevron\s*\{([^}]*)\}/);
  assert.ok(chevron, 'missing .agent-chat-tool-chevron rule');
  assert.match(chevron[1], /transition:\s*transform/);
  const expandedChevron = desktop.match(/\n\s*\.agent-chat-tool-header\[aria-expanded="true"\] \.agent-chat-tool-chevron\s*\{([^}]*)\}/);
  assert.ok(expandedChevron, 'missing expanded rotating chevron rule');
  assert.match(expandedChevron[1], /transform:\s*rotate\(90deg\)/);
  assert.match(desktop, /@media \(prefers-reduced-motion: reduce\)\s*\{\s*\.agent-chat-tool-chevron\s*\{[^}]*transition:\s*none/);
  const summary = desktop.match(/\n\s*\.agent-chat-tool-summary\s*\{([^}]*)\}/);
  assert.ok(summary, 'missing .agent-chat-tool-summary rule');
  assert.match(summary[1], /min-width:\s*0/);
  assert.match(summary[1], /overflow:\s*hidden/);
  assert.match(summary[1], /text-overflow:\s*ellipsis/);
  assert.match(summary[1], /white-space:\s*nowrap/);
  const status = desktop.match(/\n\s*\.agent-chat-tool-status\s*\{([^}]*)\}/);
  assert.ok(status, 'missing .agent-chat-tool-status rule');
  assert.match(status[1], /margin-left:\s*auto/);
  assert.match(desktop, /\.agent-chat-tool-status\[data-status="running"\]\s*\{[^}]*color:\s*var\(--warn-text\)/);
  assert.match(desktop, /\.agent-chat-tool-status\[data-status="completed"\]\s*\{[^}]*color:\s*var\(--accent-text\)/);
  assert.match(desktop, /\.agent-chat-tool-status\[data-status="failed"\]\s*\{[^}]*color:\s*var\(--danger-text\)/);
  const details = desktop.match(/\n\s*\.agent-chat-tool-details\s*\{([^}]*)\}/);
  assert.ok(details, 'missing .agent-chat-tool-details rule');
  assert.match(details[1], /display:\s*flex/);
  assert.match(desktop, /\.agent-chat-tool-details\[hidden\]\s*\{[^}]*display:\s*none/);
  assert.match(desktop, /\.agent-chat-tool-details pre\s*\{[^}]*overflow-x:\s*auto/);
  assert.match(desktop, /\.agent-chat-tool-details pre\s*\{[^}]*overflow-wrap:\s*normal/);
  const truncated = desktop.match(/\n\s*\.agent-chat-tool-truncated\s*\{([^}]*)\}/);
  assert.ok(truncated, 'missing .agent-chat-tool-truncated rule');
  assert.match(truncated[1], /color:\s*var\(--warn-text\)/);
});

// Seam: pure Diff page patch parsing, labels and page state helpers in ticket-logic.js.

test('agentChatDiffPatchRows parses git unified patch hunks with headers skipped and line numbers tracked', () => {
  const patch = [
    'diff --git a/src/app.js b/src/app.js',
    'index 1111111..2222222 100644',
    '--- a/src/app.js',
    '+++ b/src/app.js',
    '@@ -10,3 +10,4 @@ function run() {',
    ' context one',
    '-old line',
    '+new line',
    '+added line',
    ' context two',
    ''
  ].join('\n');
  assert.deepEqual(logic.agentChatDiffPatchRows(patch), [
    { hunk: true, text: '@@ -10,3 +10,4 @@ function run() {' },
    { type: logic.OP_EQ, text: 'context one', oldNo: 10, newNo: 10 },
    { type: logic.OP_DEL, text: 'old line', oldNo: 11 },
    { type: logic.OP_INS, text: 'new line', newNo: 11 },
    { type: logic.OP_INS, text: 'added line', newNo: 12 },
    { type: logic.OP_EQ, text: 'context two', oldNo: 12, newNo: 13 }
  ]);
});

test('agentChatDiffPatchRows handles empty patches, marks no-newline lines and stops hunks before later headers', () => {
  assert.deepEqual(logic.agentChatDiffPatchRows(''), []);
  assert.deepEqual(logic.agentChatDiffPatchRows(null), []);
  const patch = [
    'diff --git a/a.txt b/a.txt',
    '--- a/a.txt',
    '+++ b/a.txt',
    '@@ -1,1 +1,1 @@',
    '-old',
    '\\ No newline at end of file',
    '+new',
    '\\ No newline at end of file',
    'diff --git a/b.txt b/b.txt',
    '--- a/b.txt',
    '+++ b/b.txt',
    '@@ -3,1 +3,2 @@',
    ' keep',
    '+more'
  ].join('\n');
  assert.deepEqual(logic.agentChatDiffPatchRows(patch), [
    { hunk: true, text: '@@ -1,1 +1,1 @@' },
    { type: logic.OP_DEL, text: 'old', oldNo: 1 },
    { type: logic.OP_INS, text: 'new', newNo: 1 },
    { hunk: true, text: '@@ -3,1 +3,2 @@' },
    { type: logic.OP_EQ, text: 'keep', oldNo: 3, newNo: 3 },
    { type: logic.OP_INS, text: 'more', newNo: 4 }
  ]);
});

test('agentChatDiffFiles uses server status labels, counts and parsed patch rows and falls back to raw status', () => {
  assert.deepEqual(logic.agentChatDiffFileCounts({ additions: 3, deletions: 1 }), {
    additions: 3,
    deletions: 1,
    additionLabel: '+3',
    deletionLabel: '\u22121'
  });
  assert.deepEqual(logic.agentChatDiffFileCounts({ additions: -2, deletions: '4' }), {
    additions: 0,
    deletions: 0,
    additionLabel: '+0',
    deletionLabel: '\u22120'
  });
  const files = logic.agentChatDiffFiles({
    files: [
      {
        file: 'src/app.js',
        status: 'modified',
        statusLabel: '  Updated  ',
        additions: 2,
        deletions: 1,
        patch: [
          'diff --git a/src/app.js b/src/app.js',
          '--- a/src/app.js',
          '+++ b/src/app.js',
          '@@ -1,1 +1,2 @@',
          '-old',
          '+new',
          '+more'
        ].join('\n')
      },
      { file: 'logo.png', status: 'added', additions: 0, deletions: 0, patch: '' },
      { file: 'gone.txt', status: 'deleted', statusLabel: '   ', additions: 0, deletions: 2, patch: '' }
    ]
  });
  assert.equal(files.length, 3);
  assert.deepEqual({
    file: files[0].file,
    status: files[0].status,
    statusLabel: files[0].statusLabel,
    additions: files[0].additions,
    deletions: files[0].deletions,
    additionLabel: files[0].additionLabel,
    deletionLabel: files[0].deletionLabel,
    hasPatch: files[0].hasPatch
  }, {
    file: 'src/app.js',
    status: 'modified',
    statusLabel: 'Updated',
    additions: 2,
    deletions: 1,
    additionLabel: '+2',
    deletionLabel: '\u22121',
    hasPatch: true
  });
  assert.deepEqual(files[0].rows, [
    { hunk: true, text: '@@ -1,1 +1,2 @@' },
    { type: logic.OP_DEL, text: 'old', oldNo: 1 },
    { type: logic.OP_INS, text: 'new', newNo: 1 },
    { type: logic.OP_INS, text: 'more', newNo: 2 }
  ]);
  assert.deepEqual({
    file: files[1].file,
    statusLabel: files[1].statusLabel,
    additionLabel: files[1].additionLabel,
    deletionLabel: files[1].deletionLabel,
    rows: files[1].rows,
    hasPatch: files[1].hasPatch
  }, {
    file: 'logo.png',
    statusLabel: 'added',
    additionLabel: '+0',
    deletionLabel: '\u22120',
    rows: [],
    hasPatch: false
  });
  assert.equal(files[2].status, 'deleted');
  assert.equal(files[2].statusLabel, 'deleted');
  assert.deepEqual(logic.agentChatDiffFiles(null), []);
  assert.deepEqual(logic.agentChatDiffFiles({ files: [null, { file: 'x', status: 'modified', patch: '' }] }).length, 1);
});

test('agentChatDiffUrl and agentChatDiffButtonVisible handle trimming, encoding and draft chats', () => {
  assert.equal(logic.agentChatDiffUrl(' ses_a '), '/ticket/agent-chats/diff?sessionId=ses_a');
  assert.equal(logic.agentChatDiffUrl('ses a/b'), '/ticket/agent-chats/diff?sessionId=ses%20a%2Fb');
  assert.equal(logic.agentChatDiffUrl('   '), '');
  assert.equal(logic.agentChatDiffUrl(null), '');
  assert.equal(logic.agentChatDiffButtonVisible('ses_a'), true);
  assert.equal(logic.agentChatDiffButtonVisible(' ses_a '), true);
  assert.equal(logic.agentChatDiffButtonVisible(''), false);
  assert.equal(logic.agentChatDiffButtonVisible('   '), false);
  assert.equal(logic.agentChatDiffButtonVisible(null), false);
});

test('agentChatDiffErrorMessage maps Agent Chat error codes to distinct messages with a generic fallback', () => {
  const service = logic.agentChatDiffErrorMessage({ code: 'AGENT_SERVICE_UNAVAILABLE', message: 'ignored' });
  const chat = logic.agentChatDiffErrorMessage({ code: 'AGENT_CHAT_NOT_FOUND', message: 'ignored' });
  const session = logic.agentChatDiffErrorMessage({ code: 'AGENT_SESSION_NOT_FOUND', message: 'ignored' });
  const generic = logic.agentChatDiffErrorMessage({ code: 'AGENT_CHAT_FAILED', message: 'opencode rejected the range' });
  const fallback = logic.agentChatDiffErrorMessage(null);
  assert.equal(service, 'OpenCode service is offline. Retry when the service is running.');
  assert.equal(chat, 'This Agent Chat is no longer available.');
  assert.equal(session, 'The opencode session is no longer available.');
  assert.equal(generic, 'opencode rejected the range');
  assert.equal(fallback, 'Failed to load diff.');
  assert.equal(new Set([service, chat, session, generic, fallback]).size, 5);
  assert.equal(logic.agentChatDiffErrorMessage({ code: 'AGENT_CHAT_FAILED', message: '   ' }), 'Failed to load diff.');
});

test('agentChatDiffOptions labels each Agent Chat with its Home and session identity and appends an off-list selection', () => {
  const data = {
    chats: [
      { sessionId: 'ses_a', sessionName: 'Fix login', home: 'ticketbox', running: true },
      { sessionId: 'ses_b', sessionName: '', home: 'home-b', running: false },
      { sessionId: 'ses_same', sessionName: 'ses_same', attachedTicketIds: ['t1'], attachedTickets: [{ id: 't1', title: 'One', home: 'home-a' }] }
    ]
  };
  assert.deepEqual(logic.agentChatDiffOptions(data, 'ses_a'), [
    { sessionId: 'ses_a', label: 'ticketbox \u00b7 Fix login (ses_a)' },
    { sessionId: 'ses_b', label: 'home-b \u00b7 ses_b' },
    { sessionId: 'ses_same', label: 'home-a \u00b7 ses_same' }
  ]);
  assert.deepEqual(logic.agentChatDiffOptions(data, 'ses_off'), [
    { sessionId: 'ses_a', label: 'ticketbox \u00b7 Fix login (ses_a)' },
    { sessionId: 'ses_b', label: 'home-b \u00b7 ses_b' },
    { sessionId: 'ses_same', label: 'home-a \u00b7 ses_same' },
    { sessionId: 'ses_off', label: 'ses_off' }
  ]);
  assert.deepEqual(logic.agentChatDiffOptions(null, '   '), []);
  assert.equal(logic.agentChatDiffOptionLabel({ sessionId: 'ses_c', sessionName: 'Named', home: 'home-c' }), 'home-c \u00b7 Named (ses_c)');
  assert.equal(logic.agentChatDiffOptionLabel({ sessionId: 'ses_c' }), 'ses_c');
  assert.equal(logic.agentChatDiffOptionLabel(null), '');
});

test('embedded Agent Chat Diff button is hidden for a draft chat, shown for a session and wired to open the Diff page', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const dialog = index.match(/<dialog id="agent-chat-dialog">([\s\S]*?)<\/dialog>/);
  assert.ok(dialog, 'missing agent-chat-dialog markup');
  const actions = dialog[1].match(/<div class="agent-chat-footer-actions">([\s\S]*?)<\/div>/);
  assert.ok(actions, 'missing Agent Chat footer actions');
  assert.match(actions[1], /<button id="agent-chat-diff" class="copy-icon-button" type="button" aria-label="Diff" title="Diff" hidden>/);
  assert.match(actions[1], /id="agent-chat-image-file"[\s\S]*id="agent-chat-diff"[\s\S]*id="agent-chat-close"/);
  assert.match(index, /byId\('agent-chat-diff'\)\.addEventListener\('click', function \(\) \{\s*openAgentChatDiff\(openedAgentChatSessionId\);\s*\}\);/);

  const harness = makeAgentChatDraftHarness(index);
  harness.sandbox.openAgentChatDraft('home-a');
  assert.equal(harness.elements['agent-chat-diff'].hidden, true);
  harness.sandbox.openAgentChat('ses_a');
  assert.equal(harness.elements['agent-chat-diff'].hidden, false);
});

test('embedded Diff view markup provides Back, the Agent Chat selector, Refresh and distinct state areas without a header tab', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.equal(index.includes('id="tab-diff"'), false, 'Diff must not be a header tab');
  const start = index.indexOf('<section id="diff-view"');
  assert.ok(start !== -1, 'missing diff-view section');
  const end = index.indexOf('</section>', start);
  const view = index.slice(start, end + '</section>'.length);
  assert.match(view, /^<section id="diff-view" hidden>/);
  assert.match(view, /<div class="filters diff-toolbar">\s*<button id="diff-back" type="button">Back<\/button>\s*<select id="diff-chat-select" aria-label="Agent Chat"><\/select>\s*<button id="diff-refresh" type="button">Refresh<\/button>\s*<\/div>/);
  assert.match(view, /<div id="diff-state" class="diff-state">/);
  assert.match(view, /<p id="diff-idle" class="hint" hidden>Select an Agent Chat to view its diff\.<\/p>/);
  assert.match(view, /<p id="diff-loading" class="hint" hidden>Loading diff\.\.\.<\/p>/);
  assert.match(view, /<p id="diff-empty" class="hint" hidden>No diff available<\/p>/);
  assert.match(view, /<div id="diff-error-row" class="agent-chat-error-row" hidden>\s*<p id="diff-error" class="error"><\/p>\s*<button id="diff-retry" type="button" hidden>Retry<\/button>\s*<\/div>/);
  assert.match(view, /<div id="diff-files" class="diff-files"><\/div>/);
});

// Seam: embedded Diff page navigation, lazy fetch, states and file cards executed in a VM with fake DOM and stubbed network calls.

function makeAgentChatDiffHarness(indexSource, options) {
  const config = options || {};
  const elements = {};
  function makeElement(id, tagName) {
    const listeners = {};
    const classes = new Set();
    let text = '';
    const element = {
      id: id || '',
      tagName: String(tagName || 'div').toUpperCase(),
      children: [],
      attributes: {},
      className: '',
      title: '',
      hidden: false,
      disabled: false,
      value: '',
      colSpan: undefined,
      style: {},
      classList: {
        add(name) { classes.add(name); },
        remove(name) { classes.delete(name); },
        toggle(name, force) {
          if (force === undefined) {
            if (classes.has(name)) {
              classes.delete(name);
            } else {
              classes.add(name);
            }
            return classes.has(name);
          }
          if (force) {
            classes.add(name);
          } else {
            classes.delete(name);
          }
          return classes.has(name);
        },
        contains(name) { return classes.has(name); }
      },
      appendChild(child) {
        element.children.push(child);
        return child;
      },
      setAttribute(name, value) {
        element.attributes[name] = String(value);
      },
      getAttribute(name) {
        return Object.prototype.hasOwnProperty.call(element.attributes, name) ? element.attributes[name] : null;
      },
      removeAttribute(name) {
        delete element.attributes[name];
      },
      addEventListener(type, handler) {
        if (!listeners[type]) {
          listeners[type] = [];
        }
        listeners[type].push(handler);
      },
      dispatchEvent(type, event) {
        (listeners[type] || []).forEach((handler) => handler(event || { target: element }));
      },
      click() {
        element.dispatchEvent('click', { target: element });
      },
      focus() {},
      querySelectorAll() { return []; }
    };
    Object.defineProperty(element, 'textContent', {
      get() {
        return element.children.length > 0
          ? element.children.map((child) => child.textContent).join('')
          : text;
      },
      set(value) {
        text = String(value);
        element.children = [];
      }
    });
    return element;
  }
  const byId = (id) => {
    if (!elements[id]) {
      elements[id] = makeElement(id, id === 'diff-chat-select' ? 'select' : 'div');
    }
    return elements[id];
  };
  const requests = [];
  const warnings = [];
  const errors = [];
  const closedChat = [];
  const listLoads = [];
  const state = Object.assign({
    tab: logic.TAB_TICKETS,
    page: 1,
    size: logic.DEFAULT_LIST_PAGE_SIZE,
    total: 0,
    statuses: [],
    statusesLoaded: false,
    maxTitleLen: 0,
    maxHomeLen: 0
  }, config.state || {});
  const source = [
    'var diffState = newAgentChatDiffState();',
    'var agentChatDiffReturnTab = TicketboxTicketLogic.TAB_TICKETS;',
    'var agentChatDiffSeq = 0;',
    'var agentChatDiffChatsSeq = 0;',
    'var keywordTimer = null;',
    'var homeKeywordTimer = null;',
    'var agentSummary = null;',
    'var agentSummarySeq = 0;',
    'var agentPage = { page: 1, size: 10, total: 0 };',
    'var homeState = { page: 1, size: 10, total: 0, maxNameLen: 0 };',
    extractEmbeddedFunction(indexSource, 'function newAgentChatDiffState() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatDiffSelector() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatDiffContent() {'),
    extractEmbeddedFunction(indexSource, 'function renderAgentChatDiffPage() {'),
    extractEmbeddedFunction(indexSource, 'function agentChatDiffCardNode(file) {'),
    extractEmbeddedFunction(indexSource, 'function ticketDiffRow(op) {'),
    extractEmbeddedFunction(indexSource, 'function ticketDiffTable(rows) {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChatDiffChats() {'),
    extractEmbeddedFunction(indexSource, 'async function loadAgentChatDiff(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function startAgentChatDiffLoads() {'),
    extractEmbeddedFunction(indexSource, 'async function selectAgentChatDiffSession(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function refreshAgentChatDiff() {'),
    extractEmbeddedFunction(indexSource, 'function openAgentChatDiff(sessionId) {'),
    extractEmbeddedFunction(indexSource, 'function backFromAgentChatDiff() {'),
    extractEmbeddedFunction(indexSource, 'function renderTab() {'),
    extractEmbeddedFunction(indexSource, 'async function switchTab(tab) {')
  ];
  const wiringPatterns = [
    /byId\('diff-back'\)\.addEventListener\('click', function \(\) \{\s*backFromAgentChatDiff\(\);\s*\}\);/,
    /byId\('diff-refresh'\)\.addEventListener\('click', function \(\) \{\s*refreshAgentChatDiff\(\);\s*\}\);/,
    /byId\('diff-retry'\)\.addEventListener\('click', function \(\) \{\s*refreshAgentChatDiff\(\);\s*\}\);/,
    /byId\('diff-chat-select'\)\.addEventListener\('change', function \(\) \{\s*selectAgentChatDiffSession\(byId\('diff-chat-select'\)\.value\);\s*\}\);/
  ];
  wiringPatterns.forEach((pattern) => {
    const match = indexSource.match(pattern);
    assert.ok(match, 'missing Diff page event wiring ' + pattern);
    source.push(match[0]);
  });
  const joinedSource = source.join('\n\n');
  const requestData = function (url) {
    requests.push(url);
    if (config.requestData) {
      return config.requestData(url, requests.length, sandbox);
    }
    if (url.indexOf('/ticket/agent-chats/diff?') === 0) {
      return Promise.resolve({ files: [] });
    }
    if (url.indexOf('/ticket/agent-chats?') === 0) {
      return Promise.resolve({ page: 1, size: 200, total: 0, chats: [] });
    }
    return Promise.resolve({});
  };
  const sandbox = {
    TicketboxTicketLogic: logic,
    byId,
    document: {
      hidden: false,
      createElement(tagName) {
        return makeElement('', tagName);
      }
    },
    window: {
      clearTimeout() {},
      setTimeout() { return 0; }
    },
    console: {
      warn() {
        warnings.push(Array.prototype.slice.call(arguments));
      }
    },
    state,
    agentPage: { page: 1, size: logic.DEFAULT_LIST_PAGE_SIZE, total: 0 },
    homeState: { page: 1, size: logic.DEFAULT_LIST_PAGE_SIZE, total: 0, maxNameLen: 0 },
    TICKET_DIFF_OP_EQ: logic.OP_EQ,
    TICKET_DIFF_OP_DEL: logic.OP_DEL,
    TICKET_DIFF_OP_INS: logic.OP_INS,
    closeAgentRowMenu() {},
    closeHomeOptionMenu() {},
    stopRemoteTab() {},
    renderCreateAction() {},
    applyNarrowLayout() {},
    renderAgentSummary() {},
    loadRemoteTab() { return Promise.resolve(); },
    loadHomeOptions() { return Promise.resolve(); },
    refreshAgentChats() { return Promise.resolve(); },
    loadList(page) {
      listLoads.push(page);
      return Promise.resolve();
    },
    showError(id, message) {
      const node = byId(id);
      node.textContent = message;
      node.hidden = !message;
      errors.push({ id, message });
    },
    closeAgentChat() {
      closedChat.push(true);
    },
    requestData,
    console
  };
  vm.createContext(sandbox);
  vm.runInContext(joinedSource, sandbox, { filename: 'index.htm#agent-chat-diff' });
  return {
    sandbox,
    elements,
    byId,
    requests,
    warnings,
    errors,
    closedChat,
    listLoads,
    async settle() {
      await new Promise((resolve) => setImmediate(resolve));
      await new Promise((resolve) => setImmediate(resolve));
    }
  };
}

test('embedded Diff page opens from Agent Chat with the selected chat, loads its diff once and Back returns to the previous tab', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatDiffHarness(index, {
    state: { tab: logic.TAB_AGENTS },
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve({
          page: 1,
          size: 200,
          total: 2,
          chats: [
            { sessionId: 'ses_a', sessionName: 'Fix login', home: 'ticketbox', running: true },
            { sessionId: 'ses_b', sessionName: 'Other', home: 'home-b', running: false }
          ]
        });
      }
      return Promise.resolve({ files: [] });
    }
  });
  await harness.sandbox.openAgentChatDiff(' ses_a ');
  assert.equal(harness.closedChat.length, 1);
  assert.equal(harness.sandbox.state.tab, logic.TAB_DIFF);
  assert.equal(harness.elements['diff-view'].hidden, false);
  assert.equal(harness.elements['agents-view'].hidden, true);
  assert.equal(harness.elements['refresh'].hidden, true);
  assert.deepEqual(harness.requests, [
    '/ticket/agent-chats?page=1&size=200',
    '/ticket/agent-chats/diff?sessionId=ses_a'
  ]);
  const select = harness.elements['diff-chat-select'];
  assert.equal(select.disabled, false);
  assert.equal(select.value, 'ses_a');
  assert.deepEqual(select.children.map((option) => ({ value: option.value, text: option.textContent })), [
    { value: 'ses_a', text: 'ticketbox \u00b7 Fix login (ses_a)' },
    { value: 'ses_b', text: 'home-b \u00b7 Other (ses_b)' }
  ]);
  assert.equal(harness.elements['diff-loading'].hidden, true);
  assert.equal(harness.elements['diff-error-row'].hidden, true);
  assert.equal(harness.elements['diff-empty'].hidden, false);
  assert.equal(harness.elements['diff-files'].hidden, true);

  harness.elements['diff-back'].click();
  await harness.settle();
  assert.equal(harness.sandbox.state.tab, logic.TAB_AGENTS);
  assert.equal(harness.elements['diff-view'].hidden, true);
  assert.equal(harness.elements['agents-view'].hidden, false);
  assert.equal(harness.elements['refresh'].hidden, false);
});

test('embedded Diff page selector changes the selected chat lazily and the Refresh button refetches only the selected chat', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatDiffHarness(index, {
    state: { tab: logic.TAB_AGENTS },
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve({
          page: 1,
          size: 200,
          total: 2,
          chats: [
            { sessionId: 'ses_a', sessionName: 'A', home: 'home-a', running: true },
            { sessionId: 'ses_b', sessionName: 'B', home: 'home-b', running: false }
          ]
        });
      }
      return Promise.resolve({ files: [] });
    }
  });
  await harness.sandbox.openAgentChatDiff('ses_a');
  harness.requests.length = 0;
  const select = harness.elements['diff-chat-select'];
  select.value = 'ses_b';
  select.dispatchEvent('change');
  assert.deepEqual(harness.requests, ['/ticket/agent-chats/diff?sessionId=ses_b']);
  await harness.settle();
  assert.equal(harness.requests.length, 1, 'selection must fetch only the selected chat once');
  select.value = 'ses_b';
  select.dispatchEvent('change');
  assert.equal(harness.requests.length, 1, 'selecting the already selected chat must not refetch');

  harness.requests.length = 0;
  harness.elements['diff-refresh'].click();
  assert.deepEqual(harness.requests, ['/ticket/agent-chats/diff?sessionId=ses_b']);
  await harness.settle();
  assert.equal(harness.requests.length, 1, 'Refresh must refetch only the selected chat once');
});

test('embedded Diff page renders stacked file cards with path, status, counts, parsed patch table and the empty-patch note', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const harness = makeAgentChatDiffHarness(index, {
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve({
          page: 1,
          size: 200,
          total: 1,
          chats: [{ sessionId: 'ses_a', sessionName: 'Chat A', home: 'home-a', running: true }]
        });
      }
      return Promise.resolve({
        files: [
          {
            file: 'src/app.js',
            status: 'modified',
            statusLabel: 'Modified',
            additions: 2,
            deletions: 1,
            patch: [
              'diff --git a/src/app.js b/src/app.js',
              '--- a/src/app.js',
              '+++ b/src/app.js',
              '@@ -1,1 +1,2 @@',
              '-old',
              '+new',
              '+more'
            ].join('\n')
          },
          {
            file: 'logo.png',
            status: 'added',
            statusLabel: 'Added',
            additions: 0,
            deletions: 0,
            patch: ''
          }
        ]
      });
    }
  });
  await harness.sandbox.openAgentChatDiff('ses_a');
  const root = harness.elements['diff-files'];
  assert.equal(root.hidden, false);
  assert.equal(root.children.length, 2);
  const firstCard = root.children[0];
  assert.equal(firstCard.className, 'diff-card');
  assert.equal(firstCard.tagName, 'ARTICLE');
  const firstNodes = flattenFakeDom(firstCard);
  const byClass = (nodes, className) => nodes.find((node) => node.className === className);
  assert.equal(byClass(firstNodes, 'diff-card-path').textContent, 'src/app.js');
  assert.equal(byClass(firstNodes, 'diff-card-path').title, 'src/app.js');
  assert.equal(byClass(firstNodes, 'diff-card-status').textContent, 'Modified');
  assert.equal(byClass(firstNodes, 'diff-card-add').textContent, '+2');
  assert.equal(byClass(firstNodes, 'diff-card-del').textContent, '\u22121');
  const wrap = byClass(firstNodes, 'diff-wrap');
  assert.ok(wrap, 'missing existing diff-wrap table container');
  const table = byClass(flattenFakeDom(wrap), 'diff-table');
  assert.ok(table, 'missing existing diff-table class');
  const tbody = table.children.find((node) => node.tagName === 'TBODY');
  assert.equal(tbody.children.length, 4);
  assert.equal(tbody.children[0].className, 'hunk');
  assert.equal(tbody.children[0].children[0].colSpan, 3);
  assert.equal(tbody.children[0].children[0].textContent, '@@ -1,1 +1,2 @@');
  assert.equal(tbody.children[1].className, 'del');
  assert.deepEqual(tbody.children[1].children.map((cell) => cell.textContent), ['1', '', '-old']);
  assert.equal(tbody.children[2].className, 'ins');
  assert.deepEqual(tbody.children[2].children.map((cell) => cell.textContent), ['', '1', '+new']);
  assert.equal(tbody.children[3].className, 'ins');
  assert.deepEqual(tbody.children[3].children.map((cell) => cell.textContent), ['', '2', '+more']);

  const secondCard = root.children[1];
  assert.equal(secondCard.className, 'diff-card');
  const secondNodes = flattenFakeDom(secondCard);
  assert.equal(byClass(secondNodes, 'diff-card-path').textContent, 'logo.png');
  assert.equal(byClass(secondNodes, 'diff-card-status').textContent, 'Added');
  assert.equal(byClass(secondNodes, 'diff-card-add').textContent, '+0');
  assert.equal(byClass(secondNodes, 'diff-card-del').textContent, '\u22120');
  assert.equal(byClass(secondNodes, 'diff-wrap'), undefined);
  assert.equal(byClass(secondNodes, 'diff-card-note').textContent, 'No patch available for this file.');
});

test('embedded Diff page styles stacked file cards and the toolbar with existing diff classes and theme tokens', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const desktop = desktopCss(index);
  const rule = (selector) => {
    const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    const match = desktop.match(new RegExp('\\n\\s*' + escaped + '\\s*\\{([^}]*)\\}'));
    assert.ok(match, 'missing CSS rule ' + selector);
    return match[1];
  };
  assert.match(rule('.diff-state'), /display:\s*flex/);
  assert.match(rule('.diff-state'), /flex-direction:\s*column/);
  assert.match(rule('.diff-state'), /gap:\s*8px/);
  assert.match(rule('.diff-files'), /display:\s*flex/);
  assert.match(rule('.diff-files'), /flex-direction:\s*column/);
  assert.match(rule('.diff-files'), /gap:\s*12px/);
  assert.match(rule('.diff-files'), /min-width:\s*0/);
  const card = rule('.diff-card');
  assert.match(card, /min-width:\s*0/);
  assert.match(card, /border:\s*1px solid var\(--border-soft\)/);
  assert.match(card, /border-radius:\s*8px/);
  assert.match(card, /background:\s*var\(--surface\)/);
  assert.match(card, /overflow:\s*hidden/);
  const header = rule('.diff-card-header');
  assert.match(header, /display:\s*flex/);
  assert.match(header, /flex-wrap:\s*wrap/);
  assert.match(header, /align-items:\s*center/);
  assert.match(header, /gap:\s*8px/);
  assert.match(header, /min-width:\s*0/);
  const pathRule = rule('.diff-card-path');
  assert.match(pathRule, /flex:\s*1 1 auto/);
  assert.match(pathRule, /min-width:\s*0/);
  assert.match(pathRule, /font-family:[^;]*monospace/);
  assert.match(pathRule, /overflow-wrap:\s*anywhere/);
  assert.match(rule('.diff-card-status'), /white-space:\s*nowrap/);
  assert.match(rule('.diff-card-counts'), /display:\s*inline-flex/);
  assert.match(rule('.diff-card-counts'), /gap:\s*6px/);
  assert.match(rule('.diff-card-add'), /color:\s*var\(--diff-ins-num-text\)/);
  assert.match(rule('.diff-card-del'), /color:\s*var\(--diff-del-num-text\)/);
  const note = rule('.diff-card-note');
  assert.match(note, /margin:\s*0/);
  assert.match(note, /color:\s*var\(--text-muted\)/);
  assert.match(rule('.diff-card .diff-wrap'), /border:\s*none/);
  assert.match(rule('#diff-refresh'), /margin-left:\s*auto/);
  assert.match(rule('#diff-chat-select'), /min-width:\s*12rem/);
  assert.match(rule('#diff-chat-select'), /max-width:\s*100%/);
  assert.equal(/\.diff-card\s+table\.diff-table\s*\{/.test(desktop), false, 'cards must reuse the existing diff-table styling');
  assert.match(rule('.diff-wrap table.diff-table'), /font-family:[^;]*monospace/);
});

test('embedded Diff page ignores stale diff responses from an earlier selection and shows the latest selection cards', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const pending = {};
  const harness = makeAgentChatDiffHarness(index, {
    state: { tab: logic.TAB_AGENTS },
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve({
          page: 1,
          size: 200,
          total: 2,
          chats: [
            { sessionId: 'ses_a', sessionName: 'A', home: 'home-a', running: true },
            { sessionId: 'ses_b', sessionName: 'B', home: 'home-b', running: true }
          ]
        });
      }
      const sessionId = new URL('http://ticketbox.test' + url).searchParams.get('sessionId');
      pending[sessionId] = deferredPromise();
      return pending[sessionId].promise;
    }
  });
  const opening = harness.sandbox.openAgentChatDiff('ses_a');
  assert.ok(pending.ses_a, 'opening the Diff page must fetch the preselected chat');
  assert.equal(harness.elements['diff-loading'].hidden, false);
  const select = harness.elements['diff-chat-select'];
  select.value = 'ses_b';
  select.dispatchEvent('change');
  assert.ok(pending.ses_b, 'selecting another chat must fetch it');
  assert.equal(harness.sandbox.diffState.sessionId, 'ses_b');
  pending.ses_b.resolve({
    files: [{ file: 'b.txt', status: 'modified', additions: 1, deletions: 0, patch: '@@ -1,0 +1,1 @@\n+b' }]
  });
  await harness.settle();
  assert.equal(harness.elements['diff-loading'].hidden, true);
  assert.equal(harness.elements['diff-files'].hidden, false);
  assert.deepEqual(flattenFakeDom(harness.elements['diff-files']).filter((node) => node.className === 'diff-card-path').map((node) => node.textContent), ['b.txt']);
  pending.ses_a.resolve({
    files: [{ file: 'a.txt', status: 'modified', additions: 1, deletions: 0, patch: '@@ -1,0 +1,1 @@\n+a' }]
  });
  await opening;
  await harness.settle();
  assert.deepEqual(flattenFakeDom(harness.elements['diff-files']).filter((node) => node.className === 'diff-card-path').map((node) => node.textContent), ['b.txt']);
  assert.equal(harness.sandbox.diffState.sessionId, 'ses_b');
  assert.equal(harness.elements['diff-error-row'].hidden, true);
});

test('embedded Diff page shows idle, loading, neutral empty and distinct error states with retry', async () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  const idle = makeAgentChatDiffHarness(index);
  idle.sandbox.renderAgentChatDiffPage();
  assert.equal(idle.elements['diff-idle'].hidden, false);
  assert.equal(idle.elements['diff-loading'].hidden, true);
  assert.equal(idle.elements['diff-empty'].hidden, true);
  assert.equal(idle.elements['diff-error-row'].hidden, true);
  assert.equal(idle.elements['diff-files'].hidden, true);
  assert.equal(idle.elements['diff-refresh'].disabled, true);

  const pending = deferredPromise();
  const loading = makeAgentChatDiffHarness(index, {
    requestData(url) {
      if (url.indexOf('/ticket/agent-chats?') === 0) {
        return Promise.resolve({ page: 1, size: 200, total: 1, chats: [{ sessionId: 'ses_a', running: true }] });
      }
      return pending.promise;
    }
  });
  const opening = loading.sandbox.openAgentChatDiff('ses_a');
  assert.equal(loading.elements['diff-loading'].hidden, false);
  assert.equal(loading.elements['diff-idle'].hidden, true);
  assert.equal(loading.elements['diff-empty'].hidden, true);
  assert.equal(loading.elements['diff-error-row'].hidden, true);
  assert.equal(loading.elements['diff-files'].hidden, true);
  assert.equal(loading.elements['diff-refresh'].disabled, true);
  pending.resolve({ files: [] });
  await opening;
  assert.equal(loading.elements['diff-loading'].hidden, true);
  assert.equal(loading.elements['diff-empty'].hidden, false);
  assert.equal(loading.elements['diff-refresh'].disabled, false);

  const cases = [
    { code: 'AGENT_SERVICE_UNAVAILABLE', message: 'ignored', expected: 'OpenCode service is offline. Retry when the service is running.' },
    { code: 'AGENT_CHAT_NOT_FOUND', message: 'ignored', expected: 'This Agent Chat is no longer available.' },
    { code: 'AGENT_SESSION_NOT_FOUND', message: 'ignored', expected: 'The opencode session is no longer available.' },
    { code: 'AGENT_CHAT_FAILED', message: 'OpenCode rejected the diff range', expected: 'OpenCode rejected the diff range' },
    { code: '', message: '', expected: 'Failed to load diff.' }
  ];
  for (const item of cases) {
    let diffCalls = 0;
    const harness = makeAgentChatDiffHarness(index, {
      requestData(url) {
        if (url.indexOf('/ticket/agent-chats?') === 0) {
          return Promise.resolve({ page: 1, size: 200, total: 1, chats: [{ sessionId: 'ses_a', running: true }] });
        }
        diffCalls += 1;
        if (diffCalls === 1) {
          const err = new Error(item.message);
          err.code = item.code;
          return Promise.reject(err);
        }
        return Promise.resolve({ files: [] });
      }
    });
    await harness.sandbox.openAgentChatDiff('ses_a');
    assert.equal(harness.elements['diff-error-row'].hidden, false, item.expected);
    assert.equal(harness.elements['diff-error'].textContent, item.expected);
    assert.equal(harness.elements['diff-error'].hidden, false);
    assert.equal(harness.elements['diff-retry'].hidden, false);
    assert.equal(harness.elements['diff-loading'].hidden, true);
    assert.equal(harness.elements['diff-empty'].hidden, true);
    assert.equal(harness.elements['diff-files'].hidden, true);
    assert.equal(harness.elements['diff-refresh'].disabled, false);
    harness.elements['diff-retry'].click();
    assert.equal(diffCalls, 2, 'Retry must refetch the selected chat');
    await harness.settle();
    assert.equal(harness.elements['diff-error-row'].hidden, true);
    assert.equal(harness.elements['diff-empty'].hidden, false);
  }
});

test('embedded Diff page adds no polling or SSE auto-refresh and hides the header Refresh on the Diff view', () => {
  const index = fs.readFileSync(path.join(__dirname, '..', 'internal/static/static/index.htm'), 'utf8');
  assert.equal(logic.headerRefreshVisible(logic.TAB_DIFF), false);
  const start = index.indexOf('function renderAgentChatDiffSelector() {');
  const end = index.indexOf('function onAgentChatEvent(event) {', start);
  assert.ok(start !== -1 && end !== -1, 'missing Diff page functions');
  const diffCode = index.slice(start, end);
  assert.equal(diffCode.includes('setInterval'), false, 'Diff page must not poll');
  assert.equal(diffCode.includes('setTimeout'), false, 'Diff page must not schedule timers');
  assert.equal(diffCode.includes('EventSource'), false, 'Diff page must not open its own event stream');
  assert.equal(diffCode.includes('ticketEvents'), false, 'Diff page must not subscribe to SSE');
  const eventsStart = index.indexOf("ticketEvents.addEventListener('agent-attachments-changed'");
  const eventsEnd = index.indexOf("ticketEvents.addEventListener('error'", eventsStart);
  assert.ok(eventsStart !== -1 && eventsEnd !== -1, 'missing ticket event handlers');
  const handlers = index.slice(eventsStart, eventsEnd);
  assert.equal(handlers.includes('loadAgentChatDiff'), false, 'SSE events must not refetch the Diff page');
  assert.equal(handlers.includes('refreshAgentChatDiff'), false, 'SSE events must not refresh the Diff page');
});
