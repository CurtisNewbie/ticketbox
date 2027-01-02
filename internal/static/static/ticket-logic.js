(function (root, factory) {
  var api = factory();
  if (typeof module === 'object' && module.exports) {
    module.exports = api;
  } else {
    root.TicketboxTicketLogic = api;
  }
})(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  var OP_EQ = 'eq';
  var OP_DEL = 'del';
  var OP_INS = 'ins';
  var ACTION_EDIT = 'edit';
  var ACTION_RESTORE = 'restore';
  var TAB_TICKETS = 'tickets';
  var TAB_DELETED = 'deleted';
  var TAB_HOMES = 'homes';
  var TAB_AGENTS = 'agents';
  var TAB_WORKERS = 'workers';
  var TAB_REMOTE = 'remote';
  var TAB_DIFF = 'diff';
  var HOME_OPTION_MIN_MAX_WORKERS = 1;
  var HOME_OPTION_MAX_MAX_WORKERS = 10;
  var HOME_OPTION_DEFAULT_MAX_WORKERS = 1;
  var WORKER_STATE_RUNNING = 'running';
  var WORKER_STATE_WAITING = 'waiting';
  var WORKER_STATE_IDLE = 'idle';
  var WORKER_STATE_STOPPED = 'stopped';
  var WORKER_ACTION_START = 'start';
  var WORKER_ACTION_STOP = 'stop';
  var WORKER_PANEL_MODE_LIST = 'list';
  var WORKER_PANEL_MODE_SPLIT = 'split';
  var WORKER_PANEL_MODE_FOCUS = 'focus';
  var WORKER_STATE_PRESENTATION = {};
  WORKER_STATE_PRESENTATION[WORKER_STATE_RUNNING] = { label: 'Running', tone: 'working' };
  WORKER_STATE_PRESENTATION[WORKER_STATE_WAITING] = { label: 'Waiting', tone: 'waiting' };
  WORKER_STATE_PRESENTATION[WORKER_STATE_IDLE] = { label: 'Idle', tone: 'idle' };
  WORKER_STATE_PRESENTATION[WORKER_STATE_STOPPED] = { label: 'Stopped', tone: 'gray' };
  var WORKER_BLOCKED_PRESENTATION = { label: 'Blocked', tone: 'error' };
  var WORKER_DRAINING_PRESENTATION = { label: 'Draining', tone: 'waiting' };
  var WORKER_SESSION_STATE_ACTIVE = 'active';
  var WORKER_SESSION_STATE_FINISH_REQUESTED = 'finish_requested';
  var WORKER_SESSION_STATE_FINISHED = 'finished';
  var WORKER_SESSION_STATE_PRESENTATION = {};
  WORKER_SESSION_STATE_PRESENTATION[WORKER_SESSION_STATE_ACTIVE] = { label: 'Active', tone: 'working', live: true, finished: false };
  WORKER_SESSION_STATE_PRESENTATION[WORKER_SESSION_STATE_FINISH_REQUESTED] = { label: 'Finishing', tone: 'waiting', live: true, finished: false };
  WORKER_SESSION_STATE_PRESENTATION[WORKER_SESSION_STATE_FINISHED] = { label: 'Finished', tone: 'gray', live: false, finished: true };
  var WORKER_MARKER_LABEL = 'Worker';
  var REMOTE_REFRESH_LEAD_MS = 5000;
  var REMOTE_RETRY_MS = 5000;
  var REMOTE_DISABLED_HINT = 'Remote access is disabled while server.host is loopback. Set server.host to 0.0.0.0 and restart.';
  var REMOTE_NO_CANDIDATES_HINT = 'No LAN address is available for Remote access.';
  var REMOTE_SIGNED_OUT_MESSAGE = 'Remote session ended. Scan a new QR code from the local Ticketbox app.';
  var REMOTE_LINK_ASK_SUFFIX = ' — ask desktop Ticketbox for a new One-time Link';
  var REMOTE_EXPIRED_MESSAGE = 'Remote session expired' + REMOTE_LINK_ASK_SUFFIX;
  var REMOTE_WARNING_SUFFIX = REMOTE_LINK_ASK_SUFFIX;
  var REMOTE_WARNING_THRESHOLD_MS = 10 * 60 * 1000;
  var REMOTE_BANNER_TICK_MS = 1000;
  var REMOTE_UNAUTHORIZED_STATUS = 401;
  var REMOTE_VALIDATION_FAILED_CODE = 'VALIDATION_FAILED';
  var REMOTE_AUTH_MODE_INACTIVE = 'inactive';
  var REMOTE_AUTH_MODE_ACTIVE = 'active';
  var REMOTE_AUTH_MODE_WARNING = 'warning';
  var REMOTE_AUTH_MODE_EXPIRED = 'expired';
  var REMOTE_AUTH_MODE_SIGNED_OUT = 'signed-out';
  var REMOTE_AUTH_EVENT_STATUS = 'status';
  var REMOTE_AUTH_EVENT_TICK = 'tick';
  var REMOTE_AUTH_EVENT_REQUEST = 'request';
  var REMOTE_AUTH_EVENT_EVENT_ERROR_PROBE = 'event-error-probe';
  var REMOTE_AUTH_EVENT_RETRY_START = 'retry-start';
  var REMOTE_AUTH_EVENT_RETRY_ERROR = 'retry-error';
  var REMOTE_AUTH_EVENT_RETRY_RESULT = 'retry-result';
  var REMOTE_AUTH_EVENT_SIGN_OUT_START = 'sign-out-start';
  var REMOTE_AUTH_EVENT_SIGN_OUT_ERROR = 'sign-out-error';
  var REMOTE_AUTH_EVENT_SIGN_OUT = 'sign-out';
  var TRIGGER_EVENT = 'event';
  var TRIGGER_OPEN = 'open';
  var AGENT_CHAT_EVENT_DELTA = 'delta';
  var AGENT_CHAT_EVENT_REFRESH = 'refresh';
  var AGENT_CHAT_ENTRY_REFRESH_THROTTLE_MS = 1000;
  var AGENT_CHAT_MODE_LIST = 'list';
  var AGENT_CHAT_MODE_SPLIT = 'split';
  var AGENT_CHAT_MODE_DIALOG = 'dialog';
  var AGENT_CHAT_SELECTION_ACTION_DRAFT = 'draft';
  var AGENT_SPLIT_WIDTH_KEY = 'ticketbox.agents-split-width';
  var AGENT_SPLIT_DEFAULT_WIDTH_PX = 352;
  var AGENT_SPLIT_MIN_LEFT_PX = 112;
  var AGENT_SPLIT_RAIL_WIDTH_PX = 36;
  var AGENT_SPLIT_RAIL_RELEASE_PX = 6;
  var AGENT_SPLIT_MIN_RIGHT_PX = 320;
  var AGENT_SPLIT_HANDLE_GAP_PX = 12;
  var AGENT_SPLIT_KEYBOARD_STEP_PX = 16;
  var AGENT_SPLIT_KEY_LEFT = 'ArrowLeft';
  var AGENT_SPLIT_KEY_RIGHT = 'ArrowRight';
  var DIFF_SPLIT_WIDTH_KEY = 'ticketbox.diff-split-width';
  var DIFF_SPLIT_COLLAPSED_KEY = 'ticketbox.diff-split-collapsed';
  var DIFF_SPLIT_MIN_SIDEBAR_PX = 128;
  var DIFF_SPLIT_MIN_PANE_PX = 320;
  var DIFF_SPLIT_HANDLE_GAP_PX = 12;
  var DIFF_SPLIT_COLLAPSED_WIDTH_PX = 0;
  var DIFF_SPLIT_COLLAPSE_RELEASE_PX = 6;
  var DIFF_SPLIT_KEYBOARD_STEP_PX = 16;
  var DIFF_SPLIT_KEY_LEFT = 'ArrowLeft';
  var DIFF_SPLIT_KEY_RIGHT = 'ArrowRight';
  var DIFF_SPLIT_KEY_ENTER = 'Enter';
  var DIFF_SPLIT_KEY_SPACE = ' ';
  var DIFF_SPLIT_KEY_ESCAPE = 'Escape';
  var DIFF_SPLIT_EXPAND_GUARD_MS = 400;
  var DIFF_BRANCH_KEYS = ['repository', 'base', 'target'];
  var DIFF_BRANCH_TITLES = ['Repository', 'Base Branch', 'Target Branch'];
  var AGENT_CHAT_ROLE_USER = 'user';
  var AGENT_CHAT_ROLE_ASSISTANT = 'assistant';
  var AGENT_CHAT_ROLE_COMPACTION = 'compaction';
  var AGENT_CHAT_LOCAL_MARKDOWN_CONTENT_TYPE_PREFIX = 'text/markdown';
  var AGENT_CHAT_LOCAL_FILE_URI_PATTERN = /^file:/i;
  var AGENT_CHAT_LOCAL_FILE_ALLOWED_URI_REGEXP = /^(?:(?:(?:f|ht)tps?|mailto|tel|callto|sms|cid|xmpp|matrix|file):|[^a-z]|[a-z+.\-]+(?:[^a-z+.\-:]|$))/i;
  var APPLICATION_JSON_CONTENT_TYPE_PREFIX = 'application/json';
  var AGENT_CHAT_PART_TYPE_TEXT = 'text';
  var AGENT_CHAT_PART_TYPE_TOOL = 'tool';
  var AGENT_CHAT_TOOL_STATUS_RUNNING = 'running';
  var AGENT_CHAT_TOOL_STATUS_COMPLETED = 'completed';
  var AGENT_CHAT_TOOL_STATUS_FAILED = 'failed';
  var AGENT_CHAT_TOOL_SHELL = 'shell';
  var AGENT_CHAT_TOOL_READ = 'read';
  var AGENT_CHAT_TOOL_WRITE = 'write';
  var AGENT_CHAT_TOOL_EDIT = 'edit';
  var AGENT_CHAT_TOOL_GLOB = 'glob';
  var AGENT_CHAT_TOOL_GREP = 'grep';
  var AGENT_CHAT_TOOL_WEBFETCH = 'webfetch';
  var AGENT_CHAT_TOOL_SUBAGENT = 'subagent';
  var AGENT_CHAT_TOOL_SKILL = 'skill';
  var AGENT_CHAT_TOOL_SUMMARY_MAX_LENGTH = 120;
  var AGENT_CHAT_SESSION_STATUS_WAITING = 'waiting';
  var AGENT_CHAT_SESSION_STATUS_WORKING = 'working';
  var AGENT_CHAT_SESSION_STATUS_IDLE = 'idle';
  var AGENT_CHAT_SESSION_STATUS_ERROR = 'error';
  var AGENT_CHAT_SESSION_STATUS_EMPTY = '';
  var AGENT_CHAT_SEND_ERROR_FALLBACK = 'Failed to send message.';
  var AGENT_CHAT_MODEL_SWITCH_ERROR_FALLBACK = 'Failed to switch model.';
  var AGENT_CHAT_ABORT_ERROR_FALLBACK = 'Failed to stop Agent Chat.';
  var AGENT_CHAT_STOP_LABEL = 'Stop (Esc)';
  var AGENT_CHAT_STOP_CLASS = 'copy-icon-button danger';
  var AGENT_CHAT_TERMINAL_ACTION_ATTACH = 'attach';
  var AGENT_CHAT_TERMINAL_ACTION_FOCUS = 'focus';
  var AGENT_CHAT_TERMINAL_ATTACH_LABEL = 'Attach';
  var AGENT_CHAT_TERMINAL_FOCUS_LABEL = 'Focus Terminal';
  var AGENT_CHAT_PERMISSION_DECISION_ONCE = 'once';
  var AGENT_CHAT_PERMISSION_DECISION_ALWAYS = 'always';
  var AGENT_CHAT_PERMISSION_DECISION_REJECT = 'reject';
  var AGENT_CHAT_PERMISSION_ACTION_BUTTON_CLASS = 'agent-chat-permission-action-button';
  var AGENT_CHAT_PERMISSION_ACTIONS = [
    {
      decision: AGENT_CHAT_PERMISSION_DECISION_ONCE,
      label: 'Allow once',
      pendingLabel: 'Allowing...',
      className: 'primary ' + AGENT_CHAT_PERMISSION_ACTION_BUTTON_CLASS
    },
    {
      decision: AGENT_CHAT_PERMISSION_DECISION_ALWAYS,
      label: 'Always',
      pendingLabel: 'Saving...',
      className: AGENT_CHAT_PERMISSION_ACTION_BUTTON_CLASS
    },
    {
      decision: AGENT_CHAT_PERMISSION_DECISION_REJECT,
      label: 'Deny',
      pendingLabel: 'Denying...',
      className: AGENT_CHAT_PERMISSION_ACTION_BUTTON_CLASS
    }
  ];
  var AGENT_CHAT_ERROR_MESSAGES = {};
  AGENT_CHAT_ERROR_MESSAGES.AGENT_SERVICE_UNAVAILABLE = 'OpenCode service is offline. Try again when the service is running.';
  AGENT_CHAT_ERROR_MESSAGES.AGENT_FORM_INVALID = 'OpenCode rejected the answer. Check the form fields and try again.';
  AGENT_CHAT_ERROR_MESSAGES.AGENT_FORM_NOT_FOUND = 'This question form is no longer available.';
  AGENT_CHAT_ERROR_MESSAGES.AGENT_FORM_SETTLED = 'This question form was already answered or cancelled.';
  AGENT_CHAT_ERROR_MESSAGES.AGENT_PERMISSION_INVALID = 'OpenCode rejected the permission reply. Try again.';
  AGENT_CHAT_ERROR_MESSAGES.AGENT_PERMISSION_NOT_FOUND = 'This permission request is no longer available.';
  var AGENT_CHAT_COMPLETION_COMPACT = '/compact';
  var AGENT_CHAT_COMPLETION_COMPACT_AND_IMPL = 'compact and impl';
  var AGENT_CHAT_COMPLETION_IMPL_WITHOUT_COMPACT = 'impl without compact';
  var AGENT_CHAT_COMPLETION_CONFIRM_SPEC = 'confirm spec';
  var AGENT_CHAT_COMPLETION_MERGE = 'merge';
  var AGENT_CHAT_COMPLETION_IMPL = 'impl';
  var AGENT_CHAT_SUGGESTION_ACTIONS = {};
  AGENT_CHAT_SUGGESTION_ACTIONS[AGENT_CHAT_COMPLETION_COMPACT] = {
    steps: [AGENT_CHAT_COMPLETION_COMPACT],
    textOnly: true,
    clearImagesOnSuccess: true
  };
  AGENT_CHAT_SUGGESTION_ACTIONS[AGENT_CHAT_COMPLETION_COMPACT_AND_IMPL] = {
    steps: [AGENT_CHAT_COMPLETION_COMPACT, AGENT_CHAT_COMPLETION_IMPL],
    textOnly: true,
    clearImagesOnSuccess: false
  };
  AGENT_CHAT_SUGGESTION_ACTIONS[AGENT_CHAT_COMPLETION_IMPL_WITHOUT_COMPACT] = {
    steps: [AGENT_CHAT_COMPLETION_IMPL_WITHOUT_COMPACT],
    textOnly: false,
    clearImagesOnSuccess: true
  };
  AGENT_CHAT_SUGGESTION_ACTIONS[AGENT_CHAT_COMPLETION_CONFIRM_SPEC] = {
    steps: [AGENT_CHAT_COMPLETION_CONFIRM_SPEC],
    textOnly: false,
    clearImagesOnSuccess: true
  };
  AGENT_CHAT_SUGGESTION_ACTIONS[AGENT_CHAT_COMPLETION_MERGE] = {
    steps: [AGENT_CHAT_COMPLETION_MERGE],
    textOnly: false,
    clearImagesOnSuccess: true
  };
  var AGENT_CHAT_EXIT_TEXT = 'exit';
  var AGENT_CHAT_REVERT_INSTRUCTION = '/redo to restore';
  var AGENT_CHAT_REVERT_RESTORE_LABEL = 'Restore';
  var AGENT_CHAT_REVERT_CONFIRM_TITLE = 'Confirm Redo';
  var AGENT_CHAT_REVERT_CONFIRM_MESSAGE = 'Are you sure you want to restore the reverted messages?';
  var AGENT_CHAT_REVERT_CONFIRM_OK_LABEL = 'Restore';
  var AGENT_CHAT_DRAFT_SESSION_PREFIX = 'ticketbox.agent-chat-draft.session.';
  var AGENT_CHAT_DRAFT_HOME_PREFIX = 'ticketbox.agent-chat-draft.home.';
  var FORM_FIELD_TYPE_STRING = 'string';
  var FORM_FIELD_TYPE_NUMBER = 'number';
  var FORM_FIELD_TYPE_INTEGER = 'integer';
  var FORM_FIELD_TYPE_BOOLEAN = 'boolean';
  var FORM_FIELD_TYPE_MULTISELECT = 'multiselect';
  var FORM_FIELD_TYPE_EXTERNAL = 'external';
  var FORM_FIELD_FORMAT_EMAIL = 'email';
  var FORM_FIELD_FORMAT_URI = 'uri';
  var FORM_FIELD_FORMAT_DATE = 'date';
  var FORM_FIELD_FORMAT_DATE_TIME = 'date-time';
  var THEME_KEY = 'ticketbox.theme';
  var THEME_LIGHT = 'light';
  var THEME_DARK = 'dark';
  var STATUS_TONES = {
    draft: 'gray',
    ready: 'green',
    followed: 'blue',
    done: 'purple',
    closed: 'red'
  };
  var CONTEXT_LINES = 3;
  var COMMENT_SOURCE_USER = 'user';
  var DESCRIPTION_WRAP_WIDTH = 80;
  var DEFAULT_LIST_PAGE_SIZE = 10;
  var SCROLL_RELOAD_CHUNK_SIZE = 200;
  var SCROLL_PREFETCH_MARGIN = 200;
  var TICKET_BOARD_STATUS_ORDER = ['ready', 'followed', 'draft', 'done', 'closed'];
  var HOME_AUTOCOMPLETE_PAGE_SIZE = 10;
  var HOME_AUTOCOMPLETE_TOP_PAGE_SIZE = 3;
  var HOME_AUTOCOMPLETE_MODE_HINT = 'hint';
  var HOME_AUTOCOMPLETE_MODE_TOP = 'top';
  var HOME_AUTOCOMPLETE_MODE_SEARCH = 'search';
  var HOME_SELECT_MESSAGE = 'Select a Home Option.';
  var HOME_SELECT_ADD_FIRST_MESSAGE = 'Add a Home Option first.';
  var SPAWN_DEFAULT_AGENT = 'opencode';
  var IMAGE_PLACEHOLDER_PREFIX = '[image';
  var IMAGE_PLACEHOLDER_SUFFIX = ']';
  var IMAGE_PLACEHOLDER_DIGITS = '[1-9]\\d*';
  var FOCUS_TAG_BODY = 'BODY';
  var FOCUS_TAG_DIALOG = 'DIALOG';
  var CELL_KIND_SELECT = 'select';
  var CELL_KIND_TEXT = 'text';
  var CELL_KIND_STATUS = 'status';
  var CELL_KIND_TIME = 'time';
  var CELL_KIND_ACTIONS = 'actions';
  var COLUMN_KEY_TITLE = 'title';
  var TERMINAL_EDIT_ERRORS = [
    'VALIDATION_FAILED',
    'TICKET_NOT_FOUND',
    'TICKET_READ_ONLY',
    'TICKET_IMAGE_NOT_FOUND'
  ];
  var FIELDS = [
    { key: 'title', label: 'Title', multiline: false },
    { key: 'home', label: 'Home', multiline: false },
    { key: 'description', label: 'Description', multiline: true },
    { key: 'prioritized', label: 'Prioritized', multiline: false }
  ];
  var TICKET_TABLE_COLUMNS = [
    { key: 'select', label: '', field: null, kind: CELL_KIND_SELECT },
    { key: COLUMN_KEY_TITLE, label: 'Title', field: 'title', kind: CELL_KIND_TEXT },
    { key: 'status', label: 'Status', field: 'status', kind: CELL_KIND_STATUS },
    { key: 'home', label: 'Home', field: 'home', kind: CELL_KIND_TEXT },
    { key: 'updatedAt', label: 'Updated At', field: 'updatedAt', kind: CELL_KIND_TIME },
    { key: 'actions', label: 'Actions', field: null, kind: CELL_KIND_ACTIONS }
  ];
  var RECURRENCE_OPTIONS = [
    { value: '', label: 'None' },
    { value: 'daily', label: 'Daily' },
    { value: 'weekly', label: 'Weekly' },
    { value: 'monthly', label: 'Monthly' }
  ];
  var RECURRENCE_WEEKDAYS = [
    { value: 1, shortLabel: 'Mon', label: 'Monday' },
    { value: 2, shortLabel: 'Tue', label: 'Tuesday' },
    { value: 3, shortLabel: 'Wed', label: 'Wednesday' },
    { value: 4, shortLabel: 'Thu', label: 'Thursday' },
    { value: 5, shortLabel: 'Fri', label: 'Friday' },
    { value: 6, shortLabel: 'Sat', label: 'Saturday' },
    { value: 7, shortLabel: 'Sun', label: 'Sunday' }
  ];
  var RECURRENCE_MONTH_DAYS = (function () {
    var days = [];
    for (var day = 1; day <= 31; day++) {
      days.push(day);
    }
    return days;
  })();
  var RECURRENCE_DEFAULT_START_TIME = '09:00';
  var RECURRENCE_DEFAULT_END_TIME = '10:00';

  function splitLines(text) {
    return text === '' ? [] : text.split('\n');
  }

  function wrapDescriptionLine(line) {
    if (line.length <= DESCRIPTION_WRAP_WIDTH) {
      return line;
    }
    var words = line.split(' ').filter(function (word) {
      return word !== '';
    });
    if (words.length === 0) {
      return line;
    }
    var lines = [];
    var current = '';
    words.forEach(function (word) {
      if (current === '') {
        current = word;
        return;
      }
      var candidate = current + ' ' + word;
      if (candidate.length <= DESCRIPTION_WRAP_WIDTH) {
        current = candidate;
      } else {
        lines.push(current);
        current = word;
      }
    });
    lines.push(current);
    return lines.join('\n');
  }

  function wrapDescription(text) {
    return text.split('\n').map(wrapDescriptionLine).join('\n');
  }

  function lineOps(oldText, newText) {
    var a = splitLines(oldText);
    var b = splitLines(newText);
    var n = a.length;
    var m = b.length;
    var i;
    var j;
    var dp = new Array(n + 1);
    for (i = 0; i <= n; i++) {
      dp[i] = new Uint32Array(m + 1);
    }
    for (i = n - 1; i >= 0; i--) {
      for (j = m - 1; j >= 0; j--) {
        if (a[i] === b[j]) {
          dp[i][j] = dp[i + 1][j + 1] + 1;
        } else {
          dp[i][j] = dp[i + 1][j] >= dp[i][j + 1] ? dp[i + 1][j] : dp[i][j + 1];
        }
      }
    }
    var ops = [];
    i = 0;
    j = 0;
    while (i < n && j < m) {
      if (a[i] === b[j]) {
        ops.push({ type: OP_EQ, text: a[i], oldNo: i + 1, newNo: j + 1 });
        i++;
        j++;
      } else if (dp[i + 1][j] >= dp[i][j + 1]) {
        ops.push({ type: OP_DEL, text: a[i], oldNo: i + 1 });
        i++;
      } else {
        ops.push({ type: OP_INS, text: b[j], newNo: j + 1 });
        j++;
      }
    }
    while (i < n) {
      ops.push({ type: OP_DEL, text: a[i], oldNo: i + 1 });
      i++;
    }
    while (j < m) {
      ops.push({ type: OP_INS, text: b[j], newNo: j + 1 });
      j++;
    }
    return ops;
  }

  function hunks(ops) {
    var ranges = [];
    var i;
    for (i = 0; i < ops.length; i++) {
      if (ops[i].type === OP_EQ) {
        continue;
      }
      var start = Math.max(0, i - CONTEXT_LINES);
      var end = Math.min(ops.length - 1, i + CONTEXT_LINES);
      if (ranges.length > 0 && start <= ranges[ranges.length - 1].end + 1) {
        if (end > ranges[ranges.length - 1].end) {
          ranges[ranges.length - 1].end = end;
        }
      } else {
        ranges.push({ start: start, end: end });
      }
    }
    var oldSeen = 0;
    var newSeen = 0;
    var cursor = 0;
    function countOp(op) {
      if (op.oldNo != null) {
        oldSeen++;
      }
      if (op.newNo != null) {
        newSeen++;
      }
    }
    return ranges.map(function (range) {
      while (cursor < range.start) {
        countOp(ops[cursor]);
        cursor++;
      }
      var oldBefore = oldSeen;
      var newBefore = newSeen;
      var oldCount = 0;
      var newCount = 0;
      var firstOld = null;
      var firstNew = null;
      for (var k = range.start; k <= range.end; k++) {
        var op = ops[k];
        if (op.oldNo != null) {
          oldCount++;
          if (firstOld === null) {
            firstOld = op.oldNo;
          }
        }
        if (op.newNo != null) {
          newCount++;
          if (firstNew === null) {
            firstNew = op.newNo;
          }
        }
        countOp(op);
      }
      cursor = range.end + 1;
      return {
        start: range.start,
        end: range.end,
        header: '@@ -' + (firstOld === null ? oldBefore : firstOld) + ',' + oldCount +
          ' +' + (firstNew === null ? newBefore : firstNew) + ',' + newCount + ' @@'
      };
    });
  }

  function fieldRows(field, oldText, newText) {
    if (!field.multiline) {
      return [
        { type: OP_DEL, text: String(oldText), oldNo: 1 },
        { type: OP_INS, text: String(newText), newNo: 1 }
      ];
    }
    var ops = lineOps(oldText, newText);
    var diffHunks = hunks(ops);
    var rows = [];
    diffHunks.forEach(function (hunk) {
      rows.push({ hunk: true, text: hunk.header });
      for (var i = hunk.start; i <= hunk.end; i++) {
        rows.push(ops[i]);
      }
    });
    return rows;
  }

  function agentChatDiffPatchRows(patch) {
    var source = typeof patch === 'string' ? patch : '';
    if (source === '') {
      return [];
    }
    var lines = source.split(/\r?\n/);
    if (lines.length > 0 && lines[lines.length - 1] === '') {
      lines.pop();
    }
    var rows = [];
    var inHunk = false;
    var oldNo = 0;
    var newNo = 0;
    var oldRemaining = 0;
    var newRemaining = 0;
    for (var i = 0; i < lines.length; i++) {
      var line = lines[i];
      if (line.indexOf('@@') === 0) {
        var parsed = /^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@/.exec(line);
        if (!parsed) {
          continue;
        }
        oldNo = parseInt(parsed[1], 10);
        newNo = parseInt(parsed[3], 10);
        oldRemaining = parsed[2] === undefined ? 1 : parseInt(parsed[2], 10);
        newRemaining = parsed[4] === undefined ? 1 : parseInt(parsed[4], 10);
        inHunk = true;
        rows.push({ hunk: true, text: line });
        continue;
      }
      if (!inHunk) {
        continue;
      }
      if (line.charAt(0) === '\\') {
        continue;
      }
      if (line.charAt(0) === '+') {
        rows.push({ type: OP_INS, text: line.slice(1), newNo: newNo });
        newNo++;
        newRemaining--;
      } else if (line.charAt(0) === '-') {
        rows.push({ type: OP_DEL, text: line.slice(1), oldNo: oldNo });
        oldNo++;
        oldRemaining--;
      } else if (line.charAt(0) === ' ') {
        rows.push({ type: OP_EQ, text: line.slice(1), oldNo: oldNo, newNo: newNo });
        oldNo++;
        newNo++;
        oldRemaining--;
        newRemaining--;
      }
      if (oldRemaining <= 0 && newRemaining <= 0) {
        inHunk = false;
      }
    }
    return rows;
  }

  var DIFF_MODE_NORMAL = 'normal';
  var DIFF_MODE_BRANCH = 'branch';

  function agentChatDiffUrl(sessionId) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return '';
    }
    return '/ticket/agent-chats/diff?sessionId=' + encodeURIComponent(id);
  }

  function agentChatDiffMode(value) {
    return value === DIFF_MODE_BRANCH ? DIFF_MODE_BRANCH : DIFF_MODE_NORMAL;
  }

  function agentChatDiffRepositoriesUrl(sessionId) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return '';
    }
    return '/ticket/agent-chats/diff/repositories?sessionId=' + encodeURIComponent(id);
  }

  function agentChatDiffBranchUrl(sessionId, directory, base, target) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    var dir = typeof directory === 'string' ? directory.trim() : '';
    var baseName = typeof base === 'string' ? base.trim() : '';
    var targetName = typeof target === 'string' ? target.trim() : '';
    if (id === '' || dir === '' || baseName === '' || targetName === '') {
      return '';
    }
    return '/ticket/agent-chats/diff/branch?sessionId=' + encodeURIComponent(id) +
      '&directory=' + encodeURIComponent(dir) +
      '&base=' + encodeURIComponent(baseName) +
      '&target=' + encodeURIComponent(targetName);
  }

  function agentChatDiffRepositories(data) {
    var raw = data && typeof data === 'object' && Array.isArray(data.repositories) ? data.repositories : [];
    var repositories = [];
    var seen = Object.create(null);
    raw.forEach(function (entry) {
      if (!entry || typeof entry !== 'object') {
        return;
      }
      var directory = typeof entry.directory === 'string' ? entry.directory.trim() : '';
      if (directory === '' || seen[directory]) {
        return;
      }
      seen[directory] = true;
      var name = typeof entry.name === 'string' ? entry.name.trim() : '';
      var branches = [];
      var seenBranches = Object.create(null);
      if (Array.isArray(entry.branches)) {
        entry.branches.forEach(function (branch) {
          var branchName = typeof branch === 'string' ? branch.trim() : '';
          if (branchName === '' || seenBranches[branchName]) {
            return;
          }
          seenBranches[branchName] = true;
          branches.push(branchName);
        });
      }
      var currentBranch = typeof entry.currentBranch === 'string' ? entry.currentBranch.trim() : '';
      if (branches.indexOf(currentBranch) === -1) {
        currentBranch = '';
      }
      repositories.push({
        directory: directory,
        name: name !== '' ? name : directory,
        currentBranch: currentBranch,
        branches: branches
      });
    });
    return repositories;
  }

  function agentChatDiffBranchPair(base, target) {
    var baseName = typeof base === 'string' ? base.trim() : '';
    var targetName = typeof target === 'string' ? target.trim() : '';
    return {
      base: baseName,
      target: targetName,
      complete: baseName !== '' && targetName !== ''
    };
  }

  function agentChatDiffBranchRepo(repositories, directory) {
    var target = typeof directory === 'string' ? directory.trim() : '';
    if (target === '' || !Array.isArray(repositories)) {
      return null;
    }
    for (var i = 0; i < repositories.length; i++) {
      var repo = repositories[i];
      if (repo && typeof repo === 'object' && typeof repo.directory === 'string' && repo.directory.trim() === target) {
        return repo;
      }
    }
    return null;
  }

  function agentChatDiffBranchSelection(selections, repositories, directory) {
    var repo = agentChatDiffBranchRepo(repositories, directory);
    var stored = selections && typeof selections === 'object' && repo &&
      Object.prototype.hasOwnProperty.call(selections, repo.directory) ? selections[repo.directory] : null;
    var branches = repo && Array.isArray(repo.branches) ? repo.branches : [];
    var currentBranch = repo && typeof repo.currentBranch === 'string' && branches.indexOf(repo.currentBranch) !== -1
      ? repo.currentBranch
      : '';
    var base = stored && typeof stored.base === 'string' && branches.indexOf(stored.base) !== -1 ? stored.base : '';
    var target = stored && typeof stored.target === 'string' && branches.indexOf(stored.target) !== -1 ? stored.target : currentBranch;
    return { base: base, target: target };
  }

  function agentChatDiffStoreSelection(selections, directory, base, target) {
    var dir = typeof directory === 'string' ? directory.trim() : '';
    var next = {};
    if (selections && typeof selections === 'object') {
      Object.keys(selections).forEach(function (key) {
        var entry = selections[key];
        next[key] = {
          base: entry && typeof entry.base === 'string' ? entry.base : '',
          target: entry && typeof entry.target === 'string' ? entry.target : ''
        };
      });
    }
    if (dir === '') {
      return next;
    }
    next[dir] = {
      base: typeof base === 'string' ? base.trim() : '',
      target: typeof target === 'string' ? target.trim() : ''
    };
    return next;
  }

  function agentChatDiffReconcileSelections(selections, repositories) {
    var next = {};
    if (!selections || typeof selections !== 'object') {
      return next;
    }
    var repos = Array.isArray(repositories) ? repositories : [];
    repos.forEach(function (repo) {
      if (!repo || typeof repo !== 'object' || typeof repo.directory !== 'string') {
        return;
      }
      var directory = repo.directory;
      if (!Object.prototype.hasOwnProperty.call(selections, directory)) {
        return;
      }
      var selected = agentChatDiffBranchSelection(selections, repos, directory);
      next[directory] = { base: selected.base, target: selected.target };
    });
    return next;
  }

  function agentChatDiffButtonVisible(sessionId) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    return id !== '';
  }

  function agentChatDiffErrorMessage(err, fallbackMessage) {
    var fallback = typeof fallbackMessage === 'string' && fallbackMessage.trim() !== ''
      ? fallbackMessage
      : 'Failed to load diff.';
    return agentChatErrorView(err, fallback).message;
  }

  function agentChatDiffFileCounts(file) {
    var source = file && typeof file === 'object' ? file : {};
    var additions = nonNegativeCount(source.additions);
    var deletions = nonNegativeCount(source.deletions);
    return {
      additions: additions,
      deletions: deletions,
      additionLabel: '+' + additions,
      deletionLabel: '\u2212' + deletions
    };
  }

  function agentChatDiffFiles(data) {
    var rawFiles = data && typeof data === 'object' && Array.isArray(data.files) ? data.files : [];
    var files = [];
    rawFiles.forEach(function (raw) {
      if (!raw || typeof raw !== 'object') {
        return;
      }
      var patch = typeof raw.patch === 'string' ? raw.patch : '';
      var rows = agentChatDiffPatchRows(patch);
      var counts = agentChatDiffFileCounts(raw);
      var status = typeof raw.status === 'string' ? raw.status.trim() : '';
      var statusLabel = typeof raw.statusLabel === 'string' ? raw.statusLabel.trim() : '';
      files.push({
        file: typeof raw.file === 'string' ? raw.file : '',
        status: status,
        statusLabel: statusLabel !== '' ? statusLabel : status,
        additions: counts.additions,
        deletions: counts.deletions,
        additionLabel: counts.additionLabel,
        deletionLabel: counts.deletionLabel,
        patch: patch,
        rows: rows,
        hasPatch: rows.length > 0
      });
    });
    return files;
  }

  function agentChatDiffStatusInitial(file) {
    var source = file && typeof file === 'object' ? file : {};
    var label = typeof source.statusLabel === 'string' && source.statusLabel.trim() !== ''
      ? source.statusLabel.trim()
      : (typeof source.status === 'string' ? source.status.trim() : '');
    if (label === '') {
      return '?';
    }
    return label.charAt(0).toUpperCase();
  }

  function agentChatDiffStatusClass(status) {
    var key = typeof status === 'string' ? status.trim().toLowerCase() : '';
    return /^[a-z0-9-]+$/.test(key) ? key : 'unknown';
  }

  function agentChatDiffTree(files) {
    var groups = [];
    var byDir = Object.create(null);
    (Array.isArray(files) ? files : []).forEach(function (file) {
      if (!file || typeof file !== 'object') {
        return;
      }
      var path = typeof file.file === 'string' ? file.file.trim() : '';
      if (path === '') {
        return;
      }
      var slash = path.lastIndexOf('/');
      var dir = slash > 0 ? path.slice(0, slash) : '';
      var name = slash >= 0 ? path.slice(slash + 1) : path;
      var counts = agentChatDiffFileCounts(file);
      var group = byDir[dir];
      if (!group) {
        group = {
          path: dir,
          label: dir === '' ? '(root)' : dir,
          files: [],
          additions: 0,
          deletions: 0
        };
        byDir[dir] = group;
        groups.push(group);
      }
      group.files.push({
        file: path,
        name: name,
        status: typeof file.status === 'string' ? file.status.trim() : '',
        statusLabel: typeof file.statusLabel === 'string' && file.statusLabel.trim() !== ''
          ? file.statusLabel.trim()
          : (typeof file.status === 'string' ? file.status.trim() : ''),
        statusInitial: agentChatDiffStatusInitial(file),
        statusClass: agentChatDiffStatusClass(file.status),
        additions: counts.additions,
        deletions: counts.deletions,
        additionLabel: counts.additionLabel,
        deletionLabel: counts.deletionLabel
      });
      group.additions += counts.additions;
      group.deletions += counts.deletions;
    });
    groups.forEach(function (group) {
      group.additionLabel = '+' + group.additions;
      group.deletionLabel = '\u2212' + group.deletions;
    });
    return groups;
  }

  function agentChatDiffFindFile(files, path) {
    var target = typeof path === 'string' ? path.trim() : '';
    if (target === '' || !Array.isArray(files)) {
      return null;
    }
    for (var i = 0; i < files.length; i++) {
      var file = files[i];
      if (file && typeof file === 'object' && typeof file.file === 'string' && file.file.trim() === target) {
        return file;
      }
    }
    return null;
  }

  function saveAction(reviewOn, fieldChanges, statusDirty, pending) {
    if (pending) {
      return 'ignore';
    }
    if (reviewOn) {
      return 'save';
    }
    if (fieldChanges) {
      return 'review';
    }
    return statusDirty ? 'save' : 'noop';
  }

  function terminalEditError(code) {
    return TERMINAL_EDIT_ERRORS.indexOf(code) !== -1;
  }

  function editResponseApplies(sentEditedAt, currentEditedAt) {
    return typeof currentEditedAt === 'number' && currentEditedAt === sentEditedAt;
  }

  function editRequestResolvesPending(result) {
    return !!(result && (result.ok || result.terminal));
  }

  function diffToggleVisible(editable, hasChanges, reviewOn) {
    return !!editable && !!hasChanges && !reviewOn;
  }

  function saveButtonVisible(editable, hasChanges, statusDirty, reviewOn) {
    return !reviewOn && (!!statusDirty || (!!editable && !!hasChanges));
  }

  function validTicketStatusDraft(draft, ticket) {
    if (!isPlainObject(draft) || !ticket || typeof ticket.id !== 'string' || ticket.id === '') {
      return false;
    }
    if (draft.ticketId !== ticket.id || typeof draft.status !== 'string' || draft.status === '') {
      return false;
    }
    if (draft.status === ticket.status || typeof draft.editedAt !== 'number' || !isFinite(draft.editedAt)) {
      return false;
    }
    return Array.isArray(ticket.nextStatuses) && ticket.nextStatuses.indexOf(draft.status) !== -1;
  }

  function statusRetryTarget(entry, target) {
    if (!entry) {
      return '';
    }
    if (typeof target === 'string' && target !== '' && target !== entry.status &&
        Array.isArray(entry.nextStatuses) && entry.nextStatuses.indexOf(target) !== -1) {
      return target;
    }
    return typeof entry.status === 'string' ? entry.status : '';
  }

  function readyButtonVisible(editable, status, reviewOn, nextStatuses) {
    return !!editable && status === 'draft' && !reviewOn &&
      Array.isArray(nextStatuses) && nextStatuses.indexOf('ready') !== -1;
  }

  function hasAgentAttachment(attachment) {
    return !!(attachment && typeof attachment === 'object');
  }

  function spawnControlVisible(status, restorable, agentAttachment) {
    return status === 'ready' && !restorable && !hasAgentAttachment(agentAttachment);
  }

  function spawnErrorMessage(err) {
    return err && err.message ? err.message : 'Spawn failed';
  }

  function agentAttachmentTooltip(agent, tmuxSession, tmuxWindow) {
    var parts = [];
    if (agent !== '') {
      parts.push(agent);
    }
    var tmux = '';
    if (tmuxSession !== '' && tmuxWindow !== '') {
      tmux = tmuxSession + ':' + tmuxWindow;
    } else if (tmuxSession !== '') {
      tmux = tmuxSession;
    } else if (tmuxWindow !== '') {
      tmux = tmuxWindow;
    }
    if (tmux !== '') {
      parts.push(tmux);
    }
    if (parts.length === 0) {
      parts.push('agent');
    }
    return parts.join(' \u00b7 ');
  }

  var SESSION_STATUS_PRESENTATION = {};
  SESSION_STATUS_PRESENTATION[AGENT_CHAT_SESSION_STATUS_WAITING] = { tone: 'waiting', icon: 'alert', glyph: '!', highlight: true };
  SESSION_STATUS_PRESENTATION[AGENT_CHAT_SESSION_STATUS_WORKING] = { tone: 'working', icon: 'spinner', glyph: '', highlight: false };
  SESSION_STATUS_PRESENTATION[AGENT_CHAT_SESSION_STATUS_IDLE] = { tone: 'idle', icon: 'check', glyph: '\u2713', highlight: false };
  SESSION_STATUS_PRESENTATION[AGENT_CHAT_SESSION_STATUS_ERROR] = { tone: 'error', icon: 'cross', glyph: '\u00d7', highlight: false };

  function sessionStatusPresentation(value) {
    if (typeof value !== 'string' || !Object.prototype.hasOwnProperty.call(SESSION_STATUS_PRESENTATION, value)) {
      return null;
    }
    var presentation = SESSION_STATUS_PRESENTATION[value];
    return {
      tone: presentation.tone,
      icon: presentation.icon,
      glyph: presentation.glyph,
      highlight: presentation.highlight
    };
  }

  function nonNegativeCount(value) {
    return typeof value === 'number' && isFinite(value) && value > 0 ? Math.floor(value) : 0;
  }

  function agentSummaryBarView(tab, data) {
    if (tab !== TAB_TICKETS) {
      return null;
    }
    if (!data || typeof data !== 'object' || !Array.isArray(data.states)) {
      return null;
    }
    var states = [];
    data.states.forEach(function (entry) {
      if (!entry || typeof entry !== 'object' || typeof entry.value !== 'string' || entry.value === '') {
        return;
      }
      var count = nonNegativeCount(entry.count);
      if (count === 0) {
        return;
      }
      var label = typeof entry.label === 'string' && entry.label !== '' ? entry.label : entry.value;
      var presentation = sessionStatusPresentation(entry.value) || { tone: 'gray', icon: '', glyph: '', highlight: false };
      states.push({
        value: entry.value,
        label: label,
        count: count,
        tone: presentation.tone,
        icon: presentation.icon,
        glyph: presentation.glyph,
        highlight: presentation.highlight,
        accessibleLabel: label + ': ' + count
      });
    });
    if (states.length === 0) {
      return null;
    }
    var attached = nonNegativeCount(data.attached);
    return {
      attached: attached,
      attachedLabel: attached + ' Agents Attached',
      attachedCaption: 'Agents Attached',
      states: states
    };
  }

  async function loadAgentSummary(tab, loadSummary) {
    if (tab !== TAB_TICKETS) {
      return null;
    }
    try {
      return await loadSummary();
    } catch (err) {
      console.warn('Failed to load Agent summary', err);
      return null;
    }
  }

  function agentSessionStatusView(attachment, deleted) {
    if (deleted || !attachment || typeof attachment !== 'object' || attachment.running !== true) {
      return {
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
    }
    var agent = typeof attachment.agent === 'string' ? attachment.agent : '';
    var tmuxSession = typeof attachment.tmuxSession === 'string' ? attachment.tmuxSession : '';
    var tmuxWindow = typeof attachment.tmuxWindow === 'string' ? attachment.tmuxWindow : '';
    var baseTooltip = agentAttachmentTooltip(agent, tmuxSession, tmuxWindow);
    var status = typeof attachment.sessionStatus === 'string' ? attachment.sessionStatus : '';
    var presentation = sessionStatusPresentation(status);
    if (!presentation) {
      return {
        visible: true,
        kind: 'attached',
        value: '',
        label: 'Agent Attached',
        tone: '',
        icon: '',
        glyph: '',
        accessibleLabel: 'Agent Attached',
        tooltip: baseTooltip
      };
    }
    var label = typeof attachment.sessionStatusLabel === 'string' && attachment.sessionStatusLabel !== ''
      ? attachment.sessionStatusLabel
      : status;
    return {
      visible: true,
      kind: 'pill',
      value: status,
      label: label,
      tone: presentation.tone,
      icon: presentation.icon,
      glyph: presentation.glyph,
      accessibleLabel: label,
      tooltip: label + ' \u00b7 ' + baseTooltip
    };
  }

  function agentRowSessionStatusView(attachment, deleted) {
    var view = agentSessionStatusView(attachment, deleted);
    if (!view.visible || view.kind !== 'pill') {
      return view;
    }
    var rowView = {};
    Object.keys(view).forEach(function (key) {
      rowView[key] = view[key];
    });
    rowView.iconOnly = true;
    rowView.accessibleLabel = view.tooltip;
    return rowView;
  }

  function agentChatView(chat) {
    if (!chat || typeof chat !== 'object' || typeof chat.sessionId !== 'string' || chat.sessionId === '') {
      return null;
    }
    var attachedTicketIds = [];
    if (Array.isArray(chat.attachedTicketIds)) {
      chat.attachedTicketIds.forEach(function (id) {
        if (typeof id === 'string' && id !== '' && attachedTicketIds.indexOf(id) === -1) {
          attachedTicketIds.push(id);
        }
      });
    }
    var ticketTitles = [];
    var ticketItems = [];
    var homes = [];
    var hasFollowedAttachedTicket = false;
    var chatHome = typeof chat.home === 'string' ? chat.home.trim() : '';
    if (chatHome !== '') {
      homes.push(chatHome);
    }
    if (Array.isArray(chat.attachedTickets)) {
      chat.attachedTickets.forEach(function (ticket) {
        if (!ticket || typeof ticket !== 'object') {
          return;
        }
        var ticketStatus = typeof ticket.status === 'string' ? ticket.status.trim() : '';
        if (ticketStatus === 'followed') {
          hasFollowedAttachedTicket = true;
        }
        var id = typeof ticket.id === 'string' ? ticket.id.trim() : '';
        var title = typeof ticket.title === 'string' ? ticket.title.trim() : '';
        if (title !== '') {
          ticketTitles.push(title);
          ticketItems.push({ id: id, title: title });
        }
        var home = typeof ticket.home === 'string' ? ticket.home.trim() : '';
        if (home !== '' && homes.indexOf(home) === -1) {
          homes.push(home);
        }
      });
    }
    var sessionName = typeof chat.sessionName === 'string' && chat.sessionName.trim() !== ''
      ? chat.sessionName.trim()
      : chat.sessionId;
    var running = chat.running === true;
    var agent = typeof chat.agent === 'string' && chat.agent !== '' ? chat.agent : SPAWN_DEFAULT_AGENT;
    var statusView = agentSessionStatusView({
      agent: agent,
      running: running,
      sessionStatus: chat.sessionStatus,
      sessionStatusLabel: chat.sessionStatusLabel
    }, false);
    var stateLabel = 'Not Running';
    if (running) {
      stateLabel = statusView.kind === 'pill' ? statusView.label : 'Running';
    }
    var attachedCount = attachedTicketIds.length;
    var homeAttached = chat.homeAttached === true;
    var attachedParts = [];
    if (attachedCount > 0) {
      attachedParts.push(attachedCount + (attachedCount === 1 ? ' ticket' : ' tickets'));
    }
    if (homeAttached) {
      attachedParts.push('Home');
    }
    if (attachedParts.length === 0) {
      attachedParts.push('0 tickets');
    }
    var unread = chat.unread === true;
    var canCloseTmux = chat.canCloseTmux === true;
    var worker = workerMarkerView(chat);
    return {
      sessionId: chat.sessionId,
      sessionName: sessionName,
      agent: agent,
      homeAttached: homeAttached,
      unread: unread,
      unreadDot: { visible: unread },
      attachedTicketIds: attachedTicketIds,
      attachedCount: attachedCount,
      attachedLabel: attachedParts.join(', '),
      home: homes.join(', '),
      attachedTickets: ticketTitles.join(', '),
      attachedTicketItems: ticketItems,
      running: running,
      canCloseTmux: canCloseTmux,
      status: statusView.visible ? statusView : null,
      subagentBadge: running ? agentChatSubagentBadgeView(chat.runningSubagentCount, chat.runningSubagentNames) : null,
      worker: worker,
      stateLabel: stateLabel,
      removeVisible: attachedCount === 0 && !homeAttached,
      releaseVisible: !!(worker && hasFollowedAttachedTicket),
      createdAt: chat.createdAt
    };
  }

  function ticketOpenTab(ticket) {
    return ticket && ticket.restorable === true ? TAB_DELETED : TAB_TICKETS;
  }

  function agentChatCloseTmuxState(chat, pending) {
    var view = agentChatView(chat);
    var visible = !!(view && (view.attachedCount > 0 || view.homeAttached) && (view.running || view.canCloseTmux));
    return {
      visible: visible,
      disabled: !!pending || !visible || view.canCloseTmux !== true
    };
  }

  function agentChatTerminalButtonState(chat, local, pending) {
    var view = agentChatView(chat);
    if (!view) {
      return {
        visible: false,
        disabled: true,
        action: '',
        label: AGENT_CHAT_TERMINAL_ATTACH_LABEL,
        ariaLabel: AGENT_CHAT_TERMINAL_ATTACH_LABEL
      };
    }
    var running = view.running === true;
    if (running && local !== true) {
      return {
        visible: false,
        disabled: true,
        action: '',
        label: AGENT_CHAT_TERMINAL_ATTACH_LABEL,
        ariaLabel: AGENT_CHAT_TERMINAL_ATTACH_LABEL
      };
    }
    var action = running ? AGENT_CHAT_TERMINAL_ACTION_FOCUS : AGENT_CHAT_TERMINAL_ACTION_ATTACH;
    var label = running ? AGENT_CHAT_TERMINAL_FOCUS_LABEL : AGENT_CHAT_TERMINAL_ATTACH_LABEL;
    return {
      visible: true,
      disabled: !!pending,
      action: action,
      label: label,
      ariaLabel: label
    };
  }

  function agentChatIsWorking(chat) {
    return !!(chat && typeof chat === 'object' && chat.sessionStatus === AGENT_CHAT_SESSION_STATUS_WORKING);
  }

  function agentChatAbortState(chat, pending) {
    var working = agentChatIsWorking(chat);
    return {
      visible: working,
      disabled: !!pending || !working,
      className: AGENT_CHAT_STOP_CLASS,
      title: AGENT_CHAT_STOP_LABEL,
      ariaLabel: AGENT_CHAT_STOP_LABEL
    };
  }

  function agentChatAbortPayload(sessionId, restore) {
    var payload = {
      sessionId: typeof sessionId === 'string' ? sessionId.trim() : ''
    };
    if (restore === true) {
      payload.restore = true;
    }
    return payload;
  }

  function agentChatAbortErrorMessage(err) {
    return agentChatErrorView(err, AGENT_CHAT_ABORT_ERROR_FALLBACK).message;
  }

  function agentChatAbortRestoreAllowed(composerText, images, pendingUploads, queuedMessages, pendingSends) {
    var text = typeof composerText === 'string' ? composerText.trim() : '';
    if (text !== '') {
      return false;
    }
    if (ticketImages(images).length > 0) {
      return false;
    }
    if (imageUploadInFlight(pendingUploads)) {
      return false;
    }
    if (Array.isArray(queuedMessages) && queuedMessages.length > 0) {
      return false;
    }
    if (Array.isArray(pendingSends) && pendingSends.length > 0) {
      return false;
    }
    return true;
  }

  function agentChatAbortOutcome(sessionId, result, err, maxImages) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (err) {
      return {
        ok: false,
        sessionId: id,
        interrupted: false,
        restored: null,
        error: agentChatAbortErrorMessage(err)
      };
    }
    var data = result && typeof result === 'object' ? result : {};
    var responseId = typeof data.sessionId === 'string' ? data.sessionId.trim() : '';
    var restored = null;
    if (isPlainObject(data.restored)) {
      var restoredImages = ticketImages(data.restored.images);
      var cap = commentMaxImages({ maxImages: maxImages });
      if (cap > 0 && restoredImages.length > cap) {
        restoredImages = restoredImages.slice(0, cap);
      }
      restored = {
        text: typeof data.restored.text === 'string' ? data.restored.text : '',
        images: restoredImages
      };
    }
    return {
      ok: true,
      sessionId: responseId !== '' ? responseId : id,
      interrupted: data.interrupted === true,
      restored: restored,
      error: ''
    };
  }

  function agentRowMenu(chat, closeTmuxPending, removePending, releasePending) {
    var view = agentChatView(chat);
    var closeState = agentChatCloseTmuxState(chat, closeTmuxPending);
    var removeVisible = !!(view && view.removeVisible);
    var releaseVisible = !!(view && (view.releaseVisible || (chat && chat.releaseVisible)));
    return {
      visible: closeState.visible || removeVisible || releaseVisible,
      closeTmux: {
        visible: closeState.visible,
        disabled: closeState.disabled
      },
      remove: {
        visible: removeVisible,
        disabled: !!removePending || !removeVisible
      },
      release: {
        visible: releaseVisible,
        disabled: !!releasePending || !releaseVisible
      }
    };
  }

  function headerRefreshVisible(tab) {
    return tab !== TAB_REMOTE;
  }

  function agentChatCloseTmuxConfirm(sessionName) {
    var name = typeof sessionName === 'string' ? sessionName : '';
    return {
      title: 'Close Tmux Window',
      okLabel: 'Close Tmux',
      message: 'Close the tmux window for Agent Chat "' + name + '"? The agent stops.'
    };
  }

  function tokenInteger(value) {
    return typeof value === 'number' && isFinite(value) && value > 0 ? Math.floor(value) : 0;
  }

  function formatTokenCount(value) {
    var tokens = tokenInteger(value);
    if (tokens < 1000) {
      return String(tokens);
    }
    if (tokens < 999950) {
      return (tokens / 1000).toFixed(1) + 'k';
    }
    return (tokens / 1000000).toFixed(1) + 'M';
  }

  function formatExactTokenCount(value) {
    var digits = String(tokenInteger(value)).split('');
    var result = '';
    for (var i = 0; i < digits.length; i++) {
      if (i > 0 && (digits.length - i) % 3 === 0) {
        result += ',';
      }
      result += digits[i];
    }
    return result;
  }

  function positiveInteger(value) {
    return typeof value === 'number' && isFinite(value) && value > 0 && Math.floor(value) === value;
  }

  function agentChatResponseDuration(durationMs) {
    if (!positiveInteger(durationMs)) {
      return '';
    }
    var seconds = Math.max(1, Math.round(durationMs / 1000));
    var hours = Math.floor(seconds / 3600);
    var minutes = Math.floor((seconds % 3600) / 60);
    var secs = seconds % 60;
    var parts = [];
    if (hours > 0) {
      parts.push(hours + 'h');
    }
    if (minutes > 0) {
      parts.push(minutes + 'm');
    }
    if (secs > 0) {
      parts.push(secs + 's');
    }
    return parts.join(' ');
  }

  function agentChatLastResponseDuration(durationMs) {
    if (!positiveInteger(durationMs)) {
      return '';
    }
    if (durationMs < 1000) {
      return durationMs + 'ms';
    }
    if (durationMs < 60000) {
      return (durationMs / 1000).toFixed(1) + 's';
    }
    if (durationMs < 3600000) {
      return Math.floor(durationMs / 60000) + 'm ' + Math.floor((durationMs % 60000) / 1000) + 's';
    }
    if (durationMs < 86400000) {
      return Math.floor(durationMs / 3600000) + 'h ' + Math.floor((durationMs % 3600000) / 60000) + 'm';
    }
    return Math.floor(durationMs / 86400000) + 'd ' + Math.floor((durationMs % 86400000) / 3600000) + 'h';
  }

  function agentChatSubagentNames(names) {
    if (!Array.isArray(names)) {
      return [];
    }
    var normalized = [];
    for (var i = 0; i < names.length; i++) {
      var name = typeof names[i] === 'string' ? names[i].trim() : '';
      if (name !== '') {
        normalized.push(name);
      }
    }
    return normalized;
  }

  function agentChatSubagentBadgeView(count, names) {
    if (!positiveInteger(count)) {
      return null;
    }
    var normalized = agentChatSubagentNames(names);
    if (normalized.length === count) {
      var listed = normalized.join(', ');
      return {
        kind: 'summary',
        text: String(count),
        name: normalized[0],
        more: count > 1 ? '+' + (count - 1) : '',
        names: normalized,
        tooltip: listed,
        accessibleLabel: (count === 1 ? '1 subagent running: ' : count + ' subagents running: ') + listed
      };
    }
    var label = count === 1 ? '1 subagent running' : count + ' subagents running';
    return {
      text: String(count),
      tooltip: label,
      accessibleLabel: label
    };
  }

  var CONTEXT_USAGE_WARNING_TOKENS = 200000;
  var CONTEXT_USAGE_DANGER_TOKENS = 300000;

  function normalizeContextUsage(usage) {
    if (!usage || typeof usage !== 'object') {
      return null;
    }
    var used = usage.usedTokens;
    var limit = usage.limitTokens;
    if (!positiveInteger(used) || !positiveInteger(limit)) {
      return null;
    }
    var normalized = { usedTokens: used, limitTokens: limit };
    var input = usage.inputTokens;
    var cacheRead = usage.cacheReadTokens;
    var cacheWrite = usage.cacheWriteTokens;
    if (nonNegativeInteger(input) && nonNegativeInteger(cacheRead) && nonNegativeInteger(cacheWrite) &&
        input + cacheRead + cacheWrite > 0) {
      normalized.inputTokens = input;
      normalized.cacheReadTokens = cacheRead;
      normalized.cacheWriteTokens = cacheWrite;
    }
    return normalized;
  }

  function nonNegativeInteger(value) {
    return typeof value === 'number' && isFinite(value) && value >= 0 && Math.floor(value) === value;
  }

  function agentChatContextUsageView(usage) {
    var normalized = normalizeContextUsage(usage);
    if (!normalized) {
      return null;
    }
    var percent = (normalized.usedTokens / normalized.limitTokens * 100).toFixed(1);
    var tone = 'default';
    if (normalized.usedTokens > CONTEXT_USAGE_DANGER_TOKENS) {
      tone = 'danger';
    } else if (normalized.usedTokens > CONTEXT_USAGE_WARNING_TOKENS) {
      tone = 'warning';
    }
    var text = formatTokenCount(normalized.usedTokens) + ' / ' + formatTokenCount(normalized.limitTokens);
    var tooltip = 'Context usage: ' + formatExactTokenCount(normalized.usedTokens) + ' / ' +
      formatExactTokenCount(normalized.limitTokens) + ' tokens (' + percent + '%)';
    if (normalized.inputTokens !== undefined) {
      var cacheTotal = normalized.inputTokens + normalized.cacheReadTokens + normalized.cacheWriteTokens;
      var cachePercent = Math.round(normalized.cacheReadTokens / cacheTotal * 100);
      text += ' · ' + cachePercent + '% Cache';
      tooltip += ' Cache hit: ' + cachePercent + '% (' + formatExactTokenCount(normalized.cacheReadTokens) +
        ' read of ' + formatExactTokenCount(cacheTotal) + ' input tokens)';
    }
    return {
      text: text,
      tooltip: tooltip,
      tone: tone
    };
  }

  function agentChatResponseSpeed(outputTokens, durationMs) {
    if (!positiveInteger(outputTokens) || !positiveInteger(durationMs)) {
      return '';
    }
    return (outputTokens / (durationMs / 1000)).toFixed(1);
  }

  function normalizeLastResponse(lastResponse) {
    if (!lastResponse || typeof lastResponse !== 'object') {
      return null;
    }
    var normalized = {};
    var modelId = typeof lastResponse.modelId === 'string' ? lastResponse.modelId.trim() : '';
    if (modelId !== '') {
      normalized.modelId = modelId;
    }
    if (positiveInteger(lastResponse.durationMs)) {
      normalized.durationMs = lastResponse.durationMs;
    }
    if (positiveInteger(lastResponse.outputTokens)) {
      normalized.outputTokens = lastResponse.outputTokens;
    }
    if (positiveInteger(lastResponse.speedDurationMs)) {
      normalized.speedDurationMs = lastResponse.speedDurationMs;
    }
    if (Object.keys(normalized).length === 0) {
      return null;
    }
    return normalized;
  }

  function agentChatLastResponseUpdate(current, chat, requestFailed) {
    var previous = normalizeLastResponse(current);
    if (requestFailed === true) {
      return previous;
    }
    if (!chat || typeof chat !== 'object') {
      return null;
    }
    if (chat.contextUsageError === true || chat.sessionUsageError === true) {
      return normalizeLastResponse(chat.lastResponse) || previous;
    }
    return normalizeLastResponse(chat.lastResponse);
  }

  function agentChatLastResponseView(lastResponse) {
    var normalized = normalizeLastResponse(lastResponse);
    if (!normalized) {
      return null;
    }
    var textParts = [];
    var tooltipParts = [];
    if (normalized.modelId !== undefined) {
      textParts.push(normalized.modelId);
      tooltipParts.push('Model: ' + normalized.modelId);
    }
    var duration = agentChatLastResponseDuration(normalized.durationMs);
    if (duration !== '') {
      textParts.push(duration);
      tooltipParts.push('Response time: ' + duration);
    }
    var speed = agentChatResponseSpeed(normalized.outputTokens, normalized.speedDurationMs);
    if (speed !== '') {
      textParts.push(speed + ' t/s');
      tooltipParts.push('Output speed: ' + speed + ' tok/s (' + formatExactTokenCount(normalized.outputTokens) +
        ' output+reasoning tokens in ' + (normalized.speedDurationMs / 1000).toFixed(1) + 's)');
    }
    if (textParts.length === 0) {
      return null;
    }
    return {
      text: textParts.join(' \u00b7 '),
      tooltip: tooltipParts.join(' \u00b7 ')
    };
  }

  function normalizeSessionUsage(usage) {
    if (!usage || typeof usage !== 'object') {
      return null;
    }
    var normalized = {};
    if (positiveInteger(usage.responses)) {
      normalized.responses = usage.responses;
    }
    if (positiveInteger(usage.outputTokens)) {
      normalized.outputTokens = usage.outputTokens;
    }
    if (positiveInteger(usage.inputTokens)) {
      normalized.inputTokens = usage.inputTokens;
    }
    if (positiveInteger(usage.cacheReadTokens)) {
      normalized.cacheReadTokens = usage.cacheReadTokens;
    }
    if (positiveInteger(usage.cacheWriteTokens)) {
      normalized.cacheWriteTokens = usage.cacheWriteTokens;
    }
    if (positiveInteger(usage.durationMs)) {
      normalized.durationMs = usage.durationMs;
    }
    if (Object.keys(normalized).length === 0) {
      return null;
    }
    return normalized;
  }

  function agentChatSessionUsageUpdate(current, chat, requestFailed) {
    var previous = normalizeSessionUsage(current);
    if (requestFailed === true) {
      return previous;
    }
    if (!chat || typeof chat !== 'object') {
      return null;
    }
    if (chat.contextUsageError === true || chat.sessionUsageError === true) {
      return normalizeSessionUsage(chat.sessionUsage) || previous;
    }
    return normalizeSessionUsage(chat.sessionUsage);
  }

  function agentChatSessionUsageView(usage) {
    var normalized = normalizeSessionUsage(usage);
    if (!normalized) {
      return null;
    }
    var responses = normalized.responses || 0;
    var outputTokens = normalized.outputTokens || 0;
    var inputTokens = normalized.inputTokens || 0;
    var cacheReadTokens = normalized.cacheReadTokens || 0;
    var cacheWriteTokens = normalized.cacheWriteTokens || 0;
    var cacheTotal = inputTokens + cacheReadTokens + cacheWriteTokens;
    var totalTokens = outputTokens + cacheTotal;
    var cachePercent = cacheTotal > 0 ? Math.round(cacheReadTokens / cacheTotal * 100) : null;
    var duration = agentChatResponseDuration(normalized.durationMs);
    var text = '';
    if (totalTokens > 0) {
      text = 'Session ' + formatTokenCount(totalTokens);
    } else if (responses > 0) {
      text = 'Session ' + responses + (responses === 1 ? ' response' : ' responses');
    } else if (duration !== '') {
      text = 'Session ' + duration;
    }
    if (text === '') {
      return null;
    }
    var tooltipParts = [];
    var usageParts = [];
    if (responses > 0) {
      usageParts.push(responses + (responses === 1 ? ' response' : ' responses'));
    }
    if (totalTokens > 0) {
      var breakdown = [];
      if (outputTokens > 0) {
        breakdown.push(formatExactTokenCount(outputTokens) + ' output+reasoning');
      }
      if (inputTokens > 0) {
        breakdown.push(formatExactTokenCount(inputTokens) + ' input');
      }
      if (cacheReadTokens > 0) {
        breakdown.push(formatExactTokenCount(cacheReadTokens) + ' cache read');
      }
      if (cacheWriteTokens > 0) {
        breakdown.push(formatExactTokenCount(cacheWriteTokens) + ' cache write');
      }
      usageParts.push(formatExactTokenCount(totalTokens) + ' tokens' +
        (breakdown.length > 0 ? ' (' + breakdown.join(', ') + ')' : ''));
    }
    if (usageParts.length > 0) {
      tooltipParts.push('Session usage: ' + usageParts.join(' \u00b7 '));
    }
    if (cachePercent !== null) {
      tooltipParts.push('Cache hit: ' + cachePercent + '% (' + formatExactTokenCount(cacheReadTokens) +
        ' read of ' + formatExactTokenCount(cacheTotal) + ' input tokens)');
    }
    if (duration !== '') {
      tooltipParts.push('Total response time: ' + duration +
        ' (' + (normalized.durationMs / 1000).toFixed(1) + 's)');
    }
    return {
      text: text,
      tooltip: tooltipParts.join(' \u00b7 ')
    };
  }

  function agentChatSkillsView(loadedSkills, narrow) {
    if (narrow === true || !Array.isArray(loadedSkills)) {
      return null;
    }
    var skills = [];
    var seen = Object.create(null);
    loadedSkills.forEach(function (value) {
      if (typeof value !== 'string') {
        return;
      }
      var id = value.trim();
      if (id === '' || seen[id]) {
        return;
      }
      seen[id] = true;
      skills.push(id);
    });
    if (skills.length === 0) {
      return null;
    }
    return { text: 'Skills: ' + skills.join(', ') };
  }

  function agentChatFooterLabelView(usage, lastResponse, sessionUsage, narrow) {
    var usageView = agentChatContextUsageView(usage);
    var responseView = narrow === true ? null : agentChatLastResponseView(lastResponse);
    var sessionView = narrow === true ? null : agentChatSessionUsageView(sessionUsage);
    if (!usageView && !responseView && !sessionView) {
      return null;
    }
    var textParts = [];
    var tooltipParts = [];
    if (usageView) {
      textParts.push(usageView.text);
      tooltipParts.push(usageView.tooltip);
    }
    if (responseView) {
      textParts.push(responseView.text);
      tooltipParts.push(responseView.tooltip);
    }
    if (sessionView) {
      textParts.push(sessionView.text);
      tooltipParts.push(sessionView.tooltip);
    }
    return {
      text: textParts.join(' \u00b7 '),
      tooltip: tooltipParts.join(' \u00b7 '),
      tone: usageView ? usageView.tone : 'default'
    };
  }

  function agentChatContextUsageUpdate(current, chat, requestFailed) {
    var previous = normalizeContextUsage(current);
    if (requestFailed === true) {
      return previous;
    }
    if (!chat || typeof chat !== 'object') {
      return null;
    }
    if (chat.contextUsageError === true) {
      return previous;
    }
    return normalizeContextUsage(chat.contextUsage);
  }

  function agentChatCloseTmuxErrorMessage(err) {
    return err && typeof err === 'object' && typeof err.message === 'string' && err.message !== ''
      ? err.message
      : 'Close Tmux failed';
  }

  function agentChatErrorMessage(err, fallback) {
    return err && typeof err === 'object' && typeof err.message === 'string' && err.message !== ''
      ? err.message
      : fallback;
  }

  function agentChatAttachErrorMessage(err) {
    return agentChatErrorMessage(err, 'Attach failed');
  }

  function agentChatFocusErrorMessage(err) {
    return agentChatErrorMessage(err, 'Focus Terminal failed');
  }

  function unknownSessionsUrl() {
    return '/ticket/agent-chats/unknown';
  }

  function unknownSessionsData(data) {
    if (!data || typeof data !== 'object' || !Array.isArray(data.sessions)) {
      return [];
    }
    return data.sessions.filter(function (session) {
      return !!session && typeof session === 'object' && !Array.isArray(session);
    });
  }

  function unknownSessionView(raw) {
    if (!raw || typeof raw !== 'object' || typeof raw.sessionId !== 'string') {
      return null;
    }
    var sessionId = raw.sessionId.trim();
    if (sessionId === '') {
      return null;
    }
    var title = typeof raw.title === 'string' ? raw.title.trim() : '';
    if (title === '') {
      title = sessionId;
    }
    var directory = typeof raw.directory === 'string' ? raw.directory.trim() : '';
    var status = typeof raw.status === 'string' ? raw.status.trim() : '';
    var presentation = sessionStatusPresentation(status);
    var statusLabel = '';
    var statusView = null;
    if (presentation) {
      var serverLabel = typeof raw.statusLabel === 'string' ? raw.statusLabel.trim() : '';
      statusLabel = serverLabel !== '' ? serverLabel : status;
      statusView = {
        kind: 'pill',
        value: status,
        label: statusLabel,
        tone: presentation.tone,
        icon: presentation.icon,
        glyph: presentation.glyph,
        accessibleLabel: statusLabel,
        tooltip: statusLabel
      };
    } else {
      status = '';
    }
    return {
      sessionId: sessionId,
      title: title,
      directory: directory,
      status: status,
      statusLabel: statusLabel,
      statusView: statusView
    };
  }

  function unknownSessionListView(data) {
    var views = [];
    unknownSessionsData(data).forEach(function (raw) {
      var view = unknownSessionView(raw);
      if (view) {
        views.push(view);
      }
    });
    return views;
  }

  function unknownSessionsDialogView(state) {
    var source = state && typeof state === 'object' ? state : {};
    var loading = source.loading === true;
    var loadError = !loading && typeof source.error === 'string' ? source.error.trim() : '';
    var attachError = !loading && typeof source.attachError === 'string' ? source.attachError.trim() : '';
    var error = attachError !== '' ? attachError : loadError;
    var errorVisible = error !== '';
    var rows = loading || loadError !== '' ? [] : unknownSessionListView({ sessions: source.sessions });
    return {
      loading: loading,
      error: error,
      errorVisible: errorVisible,
      retryVisible: loadError !== '',
      emptyVisible: !loading && !errorVisible && rows.length === 0,
      rows: rows
    };
  }

  function unknownSessionAttachUrl() {
    return '/ticket/agent-chats/unknown/attach';
  }

  function unknownSessionAttachState(row, pending) {
    var view = unknownSessionView(row);
    return {
      visible: !!view,
      disabled: !!pending || !view
    };
  }

  function unknownSessionAttachErrorMessage(err) {
    var message = err && typeof err === 'object' && typeof err.message === 'string' ? err.message.trim() : '';
    return message !== '' ? message : 'Attach failed';
  }

  function unknownSessionsErrorMessage(err) {
    var code = err && typeof err === 'object' && typeof err.code === 'string' ? err.code : '';
    if (code === 'AGENT_SERVICE_UNAVAILABLE') {
      return 'OpenCode service is offline. Retry when the service is running.';
    }
    var message = err && typeof err === 'object' && typeof err.message === 'string' ? err.message.trim() : '';
    return message !== '' ? message : 'Failed to load unknown sessions.';
  }

  function agentChatHasSelection(selectedSessionId, draftHome) {
    var selected = typeof selectedSessionId === 'string' ? selectedSessionId.trim() : '';
    var draft = typeof draftHome === 'string' ? draftHome.trim() : '';
    return selected !== '' || draft !== '';
  }

  function agentChatPresentation(selectedSessionId, draftHome, narrow) {
    if (narrow !== true) {
      return AGENT_CHAT_MODE_SPLIT;
    }
    return agentChatHasSelection(selectedSessionId, draftHome) ? AGENT_CHAT_MODE_DIALOG : AGENT_CHAT_MODE_LIST;
  }

  function agentSplitStoredWidth(raw) {
    var text = typeof raw === 'number' ? String(raw) : (typeof raw === 'string' ? raw.trim() : '');
    if (text === '') {
      return AGENT_SPLIT_DEFAULT_WIDTH_PX;
    }
    var value = Number(text);
    if (!isFinite(value) || value <= 0) {
      return AGENT_SPLIT_DEFAULT_WIDTH_PX;
    }
    return value;
  }

  function agentSplitWidthBounds(containerWidth) {
    var total = Number(containerWidth);
    var min = AGENT_SPLIT_MIN_LEFT_PX;
    if (!isFinite(total) || total <= 0) {
      return { min: min, max: min };
    }
    return {
      min: min,
      max: Math.max(min, total - AGENT_SPLIT_HANDLE_GAP_PX - AGENT_SPLIT_MIN_RIGHT_PX)
    };
  }

  function agentSplitIsRail(width) {
    var value = typeof width === 'number' ? width : Number(width);
    return isFinite(value) && value > 0 && value < AGENT_SPLIT_MIN_LEFT_PX;
  }

  function agentSplitClampWidth(width, containerWidth) {
    var bounds = agentSplitWidthBounds(containerWidth);
    var value = typeof width === 'number' ? width : Number(width);
    if (!isFinite(value) || value <= 0) {
      value = AGENT_SPLIT_DEFAULT_WIDTH_PX;
    }
    if (value < AGENT_SPLIT_MIN_LEFT_PX) {
      return AGENT_SPLIT_RAIL_WIDTH_PX;
    }
    return Math.min(bounds.max, Math.max(bounds.min, value));
  }

  function agentSplitKeyboardWidth(currentWidth, key, containerWidth) {
    var current = agentSplitClampWidth(currentWidth, containerWidth);
    if (key === AGENT_SPLIT_KEY_LEFT) {
      if (current === AGENT_SPLIT_RAIL_WIDTH_PX) {
        return current;
      }
      var left = current - AGENT_SPLIT_KEYBOARD_STEP_PX;
      if (left < AGENT_SPLIT_MIN_LEFT_PX) {
        return AGENT_SPLIT_RAIL_WIDTH_PX;
      }
      return agentSplitClampWidth(left, containerWidth);
    }
    if (key === AGENT_SPLIT_KEY_RIGHT) {
      if (current === AGENT_SPLIT_RAIL_WIDTH_PX) {
        return agentSplitClampWidth(AGENT_SPLIT_MIN_LEFT_PX, containerWidth);
      }
      return agentSplitClampWidth(current + AGENT_SPLIT_KEYBOARD_STEP_PX, containerWidth);
    }
    return current;
  }

  function diffSplitStoredWidth(raw) {
    var text = typeof raw === 'number' ? String(raw) : (typeof raw === 'string' ? raw.trim() : '');
    if (text === '') {
      return 0;
    }
    var value = Number(text);
    if (!isFinite(value) || value <= 0) {
      return 0;
    }
    return value;
  }

  function diffSplitWidthBounds(containerWidth) {
    var total = Number(containerWidth);
    var min = DIFF_SPLIT_MIN_SIDEBAR_PX;
    if (!isFinite(total) || total <= 0) {
      return { min: min, max: min };
    }
    return {
      min: min,
      max: Math.max(min, total - DIFF_SPLIT_HANDLE_GAP_PX - DIFF_SPLIT_MIN_PANE_PX)
    };
  }

  function diffSplitDefaultWidth(containerWidth) {
    var bounds = diffSplitWidthBounds(containerWidth);
    var total = Number(containerWidth);
    if (!isFinite(total) || total <= 0) {
      return bounds.min;
    }
    var width = Math.round((total - DIFF_SPLIT_HANDLE_GAP_PX) / 4);
    return Math.min(bounds.max, Math.max(bounds.min, width));
  }

  function diffSplitClampWidth(width, containerWidth) {
    var bounds = diffSplitWidthBounds(containerWidth);
    var value = typeof width === 'number' ? width : Number(width);
    if (!isFinite(value) || value <= 0) {
      value = bounds.min;
    }
    return Math.min(bounds.max, Math.max(bounds.min, value));
  }

  function diffSplitReleaseCollapses(rawWidth) {
    var value = typeof rawWidth === 'number' ? rawWidth : (typeof rawWidth === 'string' && rawWidth.trim() !== '' ? Number(rawWidth) : NaN);
    return isFinite(value) && value <= DIFF_SPLIT_MIN_SIDEBAR_PX;
  }

  function diffSplitExpandWidth(storedWidth, containerWidth) {
    var stored = diffSplitStoredWidth(storedWidth);
    if (stored > 0) {
      return Math.round(diffSplitClampWidth(stored, containerWidth));
    }
    return diffSplitDefaultWidth(containerWidth);
  }

  function diffSplitCollapsedFlag(raw) {
    return raw === '1';
  }

  function diffSplitCollapsedValue(collapsed) {
    return collapsed ? '1' : '0';
  }

  function diffSplitKeyboardWidth(currentWidth, key, containerWidth) {
    var bounds = diffSplitWidthBounds(containerWidth);
    var current = Math.round(diffSplitClampWidth(currentWidth, containerWidth));
    if (key === DIFF_SPLIT_KEY_LEFT) {
      var left = current - DIFF_SPLIT_KEYBOARD_STEP_PX;
      if (left < bounds.min) {
        return bounds.min;
      }
      return Math.round(diffSplitClampWidth(left, containerWidth));
    }
    if (key === DIFF_SPLIT_KEY_RIGHT) {
      return Math.round(diffSplitClampWidth(current + DIFF_SPLIT_KEYBOARD_STEP_PX, containerWidth));
    }
    return current;
  }

  function agentSplitKindLetter(view) {
    if (!isPlainObject(view)) {
      return 'C';
    }
    if (view.worker && view.worker.visible) {
      return 'W';
    }
    if (typeof view.attachedCount === 'number' && isFinite(view.attachedCount) && view.attachedCount > 0) {
      return 'T';
    }
    return 'C';
  }

  function agentSplitWorkerLive(view) {
    if (!isPlainObject(view) || !isPlainObject(view.worker) || view.worker.visible !== true) {
      return false;
    }
    var state = workerTrim(view.worker.state);
    if (!Object.prototype.hasOwnProperty.call(WORKER_SESSION_STATE_PRESENTATION, state)) {
      return false;
    }
    var presentation = WORKER_SESSION_STATE_PRESENTATION[state];
    return presentation.live === true && presentation.finished !== true;
  }

  function agentSplitRailTooltip(view, sectionKey, unread) {
    var v = isPlainObject(view) ? view : {};
    var kindLetter = agentSplitKindLetter(v);
    var kindLabel = kindLetter === 'W' ? 'Worker' : kindLetter === 'T' ? 'Ticket' : 'Chat';
    var kindLive = kindLetter === 'W' && agentSplitWorkerLive(v);
    var title = typeof v.sessionName === 'string' ? v.sessionName.trim() : '';
    if (title === '' && typeof v.sessionId === 'string') {
      title = v.sessionId.trim();
    }
    var home = typeof v.home === 'string' ? v.home.trim() : '';
    var status = isPlainObject(v.status) ? v.status : null;
    var statusKind = status && typeof status.kind === 'string' && status.kind !== '' ? status.kind : 'none';
    var statusPill = statusKind === 'pill';
    var statusLabel = '';
    if (statusPill) {
      statusLabel = status && typeof status.label === 'string' ? status.label : '';
    } else {
      statusLabel = typeof v.stateLabel === 'string' ? v.stateLabel : '';
      if (statusLabel === '' && status && typeof status.label === 'string') {
        statusLabel = status.label;
      }
    }
    if (statusLabel === '' && typeof v.stateLabel === 'string') {
      statusLabel = v.stateLabel;
    }
    var statusTone = statusPill && status && typeof status.tone === 'string' && status.tone !== '' ? status.tone : 'gray';
    var statusIcon = statusPill && status && typeof status.icon === 'string' ? status.icon : '';
    var statusGlyph = statusPill && status && typeof status.glyph === 'string' ? status.glyph : '';
    var unreadVisible = unread === true;
    var attachedCount = typeof v.attachedCount === 'number' && isFinite(v.attachedCount) && v.attachedCount > 0
      ? Math.floor(v.attachedCount)
      : 0;
    var ticketTitles = [];
    if (Array.isArray(v.attachedTicketItems)) {
      v.attachedTicketItems.forEach(function (item) {
        var itemTitle = item && typeof item.title === 'string' ? item.title.trim() : '';
        if (itemTitle !== '') {
          ticketTitles.push(itemTitle);
        }
      });
    }
    if (ticketTitles.length === 0 && typeof v.attachedTickets === 'string' && v.attachedTickets.trim() !== '') {
      v.attachedTickets.split(/\s*,\s*/).forEach(function (part) {
        var text = part.trim();
        if (text !== '') {
          ticketTitles.push(text);
        }
      });
    }
    var note = '';
    if (kindLetter === 'W') {
      var workerState = v.worker && typeof v.worker.state === 'string' ? v.worker.state.trim() : '';
      var stateText = 'unknown state';
      if (workerState === WORKER_SESSION_STATE_ACTIVE) {
        stateText = 'active';
      } else if (workerState === WORKER_SESSION_STATE_FINISH_REQUESTED) {
        stateText = 'finish requested';
      } else if (workerState === WORKER_SESSION_STATE_FINISHED) {
        stateText = 'finished';
      } else if (workerState === 'paused') {
        stateText = 'paused';
      }
      var workerParts = ['Created by Worker', stateText, kindLive ? 'not finished' : 'no pulse'];
      if (attachedCount > 0) {
        workerParts.push('attached to ' + attachedCount + (attachedCount === 1 ? ' ticket' : ' tickets'));
      }
      if (kindLive) {
        workerParts.push('pulse dot top-right of tile');
      }
      note = workerParts.join(' \u00b7 ');
    } else if (kindLetter === 'T') {
      var count = attachedCount > 0 ? attachedCount : ticketTitles.length;
      note = 'Attached to ' + count + (count === 1 ? ' ticket' : ' tickets');
      if (ticketTitles.length > 0) {
        note += ': ' + ticketTitles.join(', ');
      }
    } else {
      note = 'Plain chat \u00b7 no Worker, no ticket attached';
    }
    if (sectionKey === 'detached' && !(status && status.kind === 'pill')) {
      note += ' \u00b7 detached, no status marker';
    }
    return {
      title: title,
      home: home,
      kindLetter: kindLetter,
      kindLabel: kindLabel,
      kindLive: kindLive,
      statusKind: statusKind,
      statusLabel: statusLabel,
      statusTone: statusTone,
      statusIcon: statusIcon,
      statusGlyph: statusGlyph,
      unread: unreadVisible,
      note: note
    };
  }

  function agentChatSelectionState(selectedSessionId, draftHome) {
    var selected = typeof selectedSessionId === 'string' ? selectedSessionId.trim() : '';
    var draft = typeof draftHome === 'string' ? draftHome.trim() : '';
    if (selected !== '') {
      return { sessionId: selected, draftHome: '' };
    }
    return { sessionId: '', draftHome: draft };
  }

  function agentChatSelectionStep(current, action) {
    var state = agentChatSelectionState(current && current.sessionId, current && current.draftHome);
    if (action && typeof action === 'object' && action.type === AGENT_CHAT_SELECTION_ACTION_DRAFT) {
      return agentChatSelectionState('', action.home);
    }
    return state;
  }

  function agentChatSessionSelected(selectedSessionId, viewSessionId) {
    var id = typeof viewSessionId === 'string' ? viewSessionId : '';
    return id !== '' && agentChatSelectionState(selectedSessionId, '').sessionId === id;
  }

  function agentChatTabActive(activeTab) {
    var tab = typeof activeTab === 'string' ? activeTab.trim() : '';
    return tab === '' || tab === TAB_AGENTS;
  }

  function agentChatActivityReadTarget(sessionId, selectedSessionId, documentVisible, activeTab) {
    if (documentVisible !== true || !agentChatTabActive(activeTab)) {
      return '';
    }
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    var selected = typeof selectedSessionId === 'string' ? selectedSessionId.trim() : '';
    if (id === '' || selected === '' || id !== selected) {
      return '';
    }
    return id;
  }

  function agentChatEventReadTarget(payload, selectedSessionId, documentVisible, activeTab) {
    if (!payload || typeof payload !== 'object' || payload.type !== AGENT_CHAT_EVENT_REFRESH) {
      return '';
    }
    return agentChatActivityReadTarget(payload.sessionId, selectedSessionId, documentVisible, activeTab);
  }

  function agentChatVisibilityReadTarget(selectedSessionId, documentVisible, activeTab) {
    if (documentVisible !== true || !agentChatTabActive(activeTab)) {
      return '';
    }
    return typeof selectedSessionId === 'string' ? selectedSessionId.trim() : '';
  }

  function agentChatUnreadDotVisible(chat, openedSessionId, documentVisible, activeTab) {
    if (!chat || typeof chat !== 'object' || chat.unread !== true) {
      return false;
    }
    var id = typeof chat.sessionId === 'string' ? chat.sessionId.trim() : '';
    if (id === '') {
      return false;
    }
    return agentChatActivityReadTarget(id, openedSessionId, documentVisible, activeTab) === '';
  }

  function agentAttachmentView(attachment) {
    if (!attachment || typeof attachment !== 'object') {
      return {
        visible: false,
        agent: '',
        tmuxSession: '',
        tmuxWindow: '',
        running: false,
        stateLabel: '',
        tooltip: '',
        showButtonVisible: false
      };
    }
    var running = attachment.running === true;
    var agent = typeof attachment.agent === 'string' ? attachment.agent : '';
    var tmuxSession = typeof attachment.tmuxSession === 'string' ? attachment.tmuxSession : '';
    var tmuxWindow = typeof attachment.tmuxWindow === 'string' ? attachment.tmuxWindow : '';
    var statusView = agentSessionStatusView(attachment, false);
    var stateLabel = 'Not Running';
    if (running) {
      stateLabel = statusView.kind === 'pill' ? statusView.label : 'Status Unavailable';
    }
    return {
      visible: true,
      agent: agent,
      tmuxSession: tmuxSession,
      tmuxWindow: tmuxWindow,
      running: running,
      stateLabel: stateLabel,
      tooltip: agentAttachmentTooltip(agent, tmuxSession, tmuxWindow),
      showButtonVisible: running
    };
  }

  function agentShowButtonState(attachment, pending) {
    var view = agentAttachmentView(attachment);
    return {
      visible: view.showButtonVisible,
      disabled: !!pending || !view.showButtonVisible
    };
  }

  function agentShowRequestAction(ticket, pending) {
    var state = agentShowButtonState(ticket && ticket.agentAttachment, pending);
    if (!state.visible || state.disabled) {
      return 'ignore';
    }
    return 'show';
  }

  function agentShowErrorMessage(err) {
    return err && err.message ? err.message : 'Show Agent failed';
  }

  function agentAttachmentsChangedTicketIds(data) {
    var payload = data;
    if (typeof data === 'string') {
      try {
        payload = JSON.parse(data);
      } catch (e) {
        console.warn('Failed to parse agent-attachments-changed event data', e);
        return [];
      }
    }
    if (!payload || typeof payload !== 'object' || !Array.isArray(payload.ticketIds)) {
      return [];
    }
    return payload.ticketIds.filter(function (id) {
      return typeof id === 'string' && id !== '';
    });
  }

  var AGENT_CHAT_SECTIONS = [
    { key: 'attached', label: 'Attached', attached: true },
    { key: 'detached', label: 'Detached', attached: false }
  ];

  function agentChatSection(key) {
    var wanted = typeof key === 'string' ? key.trim().toLowerCase() : '';
    for (var i = 0; i < AGENT_CHAT_SECTIONS.length; i++) {
      if (AGENT_CHAT_SECTIONS[i].key === wanted) {
        return AGENT_CHAT_SECTIONS[i];
      }
    }
    return null;
  }

  function agentChatListUrl(page, size, home, attached) {
    var params = new URLSearchParams();
    params.set('page', page);
    params.set('size', size);
    var selectedHome = typeof home === 'string' ? home.trim() : '';
    if (selectedHome !== '') {
      params.set('home', selectedHome);
    }
    if (attached === true) {
      params.set('attached', 'true');
    } else if (attached === false) {
      params.set('attached', 'false');
    }
    return '/ticket/agent-chats?' + params.toString();
  }

  function agentChatEntryUrl(sessionId) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return '';
    }
    return '/ticket/agent-chats/entry?sessionId=' + encodeURIComponent(id);
  }

  function agentChatListData(data) {
    var d = data && typeof data === 'object' ? data : {};
    return {
      page: nonNegativeCount(d.page) || 1,
      size: nonNegativeCount(d.size),
      total: nonNegativeCount(d.total),
      chats: Array.isArray(d.chats) ? d.chats : []
    };
  }

  function agentChatAutoOpenTarget(data) {
    var candidates = [];
    agentChatListView(data).forEach(function (view) {
      var status = view.status;
      if (!status || status.kind !== 'pill') {
        return;
      }
      if (status.value !== AGENT_CHAT_SESSION_STATUS_WAITING && status.value !== AGENT_CHAT_SESSION_STATUS_WORKING) {
        return;
      }
      candidates.push(view);
    });
    candidates.sort(function (a, b) {
      var aRank = a.status.value === AGENT_CHAT_SESSION_STATUS_WAITING ? 0 : 1;
      var bRank = b.status.value === AGENT_CHAT_SESSION_STATUS_WAITING ? 0 : 1;
      if (aRank !== bRank) {
        return aRank - bRank;
      }
      var aCreated = typeof a.createdAt === 'number' && isFinite(a.createdAt) ? a.createdAt : 0;
      var bCreated = typeof b.createdAt === 'number' && isFinite(b.createdAt) ? b.createdAt : 0;
      if (aCreated !== bCreated) {
        return bCreated - aCreated;
      }
      if (a.sessionId < b.sessionId) {
        return -1;
      }
      if (a.sessionId > b.sessionId) {
        return 1;
      }
      return 0;
    });
    return candidates.length > 0 ? candidates[0].sessionId : '';
  }

  function agentChatListView(data) {
    var chats = agentChatListData(data).chats;
    var views = [];
    chats.forEach(function (chat) {
      var view = agentChatView(chat);
      if (view) {
        views.push(view);
      }
    });
    return views;
  }

  function agentChatPageCount(size, total) {
    var pageSize = nonNegativeCount(size);
    var count = nonNegativeCount(total);
    return pageSize > 0 ? Math.max(1, Math.ceil(count / pageSize)) : 1;
  }

  function agentChatPager(page, size, total) {
    var current = nonNegativeCount(page) || 1;
    var count = nonNegativeCount(total);
    var pages = agentChatPageCount(size, total);
    return {
      page: current,
      pages: pages,
      label: 'Page ' + current + ' of ' + pages + ' \u00b7 ' + count + (count === 1 ? ' agent chat' : ' agent chats'),
      prevDisabled: current <= 1,
      nextDisabled: current >= pages
    };
  }

  function agentChatSectionPager(label, page, size, total) {
    var name = typeof label === 'string' ? label.trim() : '';
    if (name === '') {
      name = 'Agent';
    }
    var pager = agentChatPager(page, size, total);
    return {
      page: pager.page,
      pages: pager.pages,
      label: pager.page + ' / ' + pager.pages,
      description: pager.label,
      prevDisabled: pager.prevDisabled,
      nextDisabled: pager.nextDisabled,
      groupLabel: name + ' Chats Pager',
      prevAriaLabel: 'Previous ' + name + ' Chats Page',
      prevTitle: 'Previous ' + name + ' Chats',
      nextAriaLabel: 'Next ' + name + ' Chats Page',
      nextTitle: 'Next ' + name + ' Chats'
    };
  }

  function agentChatMergeSections(attachedData, detachedData) {
    var attached = agentChatListData(attachedData);
    var detached = agentChatListData(detachedData);
    return {
      page: 1,
      size: attached.size > 0 ? attached.size : detached.size,
      total: attached.total + detached.total,
      chats: attached.chats.concat(detached.chats)
    };
  }

  function agentChatClampPage(page, size, total) {
    var current = nonNegativeCount(page) || 1;
    return Math.min(current, agentChatPageCount(size, total));
  }

  async function agentChatLoadPage(page, size, fetchPage, home, attached) {
    var targetPage = nonNegativeCount(page) || 1;
    var requestSize = nonNegativeCount(size) || DEFAULT_LIST_PAGE_SIZE;
    var data;
    var clamped;
    do {
      var raw = await fetchPage(agentChatListUrl(targetPage, requestSize, home, attached));
      data = agentChatListData(raw);
      var effectiveSize = data.size > 0 ? data.size : requestSize;
      clamped = agentChatClampPage(data.page, effectiveSize, data.total);
      targetPage = clamped;
      requestSize = effectiveSize;
    } while (clamped !== data.page);
    return data;
  }

  function agentChatMatchingEntry(entry, id) {
    return entry && typeof entry === 'object' && entry.sessionId === id ? entry : null;
  }

  function agentChatListEntry(id, pageData) {
    var chats = agentChatListData(pageData).chats;
    for (var i = 0; i < chats.length; i++) {
      var chat = agentChatMatchingEntry(chats[i], id);
      if (chat) {
        return chat;
      }
    }
    return null;
  }

  function agentChatStatusSource(sessionId, pageData, openedEntry) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return null;
    }
    return agentChatListEntry(id, pageData) || agentChatMatchingEntry(openedEntry, id);
  }

  function agentChatSubagentSource(sessionId, pageData, openedEntry) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return null;
    }
    return agentChatMatchingEntry(openedEntry, id) || agentChatListEntry(id, pageData);
  }

  function agentChatHeaderView(sessionId, pageData, openedEntry) {
    return agentChatView(agentChatStatusSource(sessionId, pageData, openedEntry));
  }

  function agentChatHeaderTitle(sessionId, pageData, openedEntry, lastTitle) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return '';
    }
    var view = agentChatHeaderView(id, pageData, openedEntry);
    if (view) {
      return view.sessionName;
    }
    var fallback = typeof lastTitle === 'string' ? lastTitle.trim() : '';
    return fallback !== '' ? fallback : id;
  }

  function agentChatHeaderHome(sessionId, pageData, openedEntry) {
    var view = agentChatHeaderView(sessionId, pageData, openedEntry);
    return view ? view.home : '';
  }

  function agentChatHeaderSubagentBadge(sessionId, pageData, openedEntry) {
    var view = agentChatView(agentChatSubagentSource(sessionId, pageData, openedEntry));
    return view ? view.subagentBadge : null;
  }

  function agentChatHeaderWorker(sessionId, pageData, openedEntry) {
    var view = agentChatView(agentChatSubagentSource(sessionId, pageData, openedEntry));
    return view ? view.worker : null;
  }

  function workerActionConfirm(home, action, maxWorkers) {
    var name = workerTrim(home);
    var target = name !== '' ? 'Home "' + name + '"' : 'this Home';
    if (action === WORKER_ACTION_START) {
      var limit = homeOptionMaxWorkers({ maxWorkers: maxWorkers });
      return {
        title: 'Start Worker',
        okLabel: 'Start',
        message: 'Start the Worker for ' + target + '? It will claim up to ' + limit + ' Ready ' + (limit === 1 ? 'ticket' : 'tickets') + ' for this Home.'
      };
    }
    if (action === WORKER_ACTION_STOP) {
      return {
        title: 'Stop Worker',
        okLabel: 'Stop',
        message: 'Stop the Worker for ' + target + '? Active Worker Sessions keep running until they end and no new tickets are claimed.'
      };
    }
    return null;
  }

  function agentChatRemoveConfirm(sessionId) {
    var id = typeof sessionId === 'string' ? sessionId : '';
    return {
      title: 'Remove Agent Chat',
      okLabel: 'Remove',
      message: 'Remove the Agent Chat for "' + id + '" from ticketbox? The opencode session stays untouched.'
    };
  }

  function agentChatReleaseConfirm(sessionId) {
    var id = typeof sessionId === 'string' ? sessionId : '';
    return {
      title: 'Release Worker',
      okLabel: 'Release',
      message: 'Force release the Worker Session for "' + id + '"? This stops the Worker Session, moves its ticket back to Ready, keeps the Agent Chat and restarts the Home Worker.'
    };
  }

  function agentChatStatusKey(view) {
    return JSON.stringify([
      view && view.status ? view.status : null,
      view ? view.stateLabel : ''
    ]);
  }

  function agentChatsChangedSessionIds(data) {
    var payload = data;
    if (typeof data === 'string') {
      try {
        payload = JSON.parse(data);
      } catch (e) {
        console.warn('Failed to parse agent-chats-changed event data', e);
        return [];
      }
    }
    if (!payload || typeof payload !== 'object' || !Array.isArray(payload.sessionIds)) {
      return [];
    }
    return payload.sessionIds.filter(function (id) {
      return typeof id === 'string' && id !== '';
    });
  }

  function agentChatsRefreshEligible(tab, trigger) {
    if (tab !== TAB_AGENTS) {
      return false;
    }
    return trigger === TRIGGER_EVENT || trigger === TRIGGER_OPEN;
  }

  function agentSummaryRefreshEligible(tab, trigger) {
    if (tab !== TAB_TICKETS) {
      return false;
    }
    return trigger === TRIGGER_EVENT;
  }

  function agentAttachmentsRefreshEligible(tab, trigger, viewAffected) {
    if (autoRefreshEligible(tab, trigger)) {
      return true;
    }
    if (viewAffected && tab !== TAB_HOMES) {
      return true;
    }
    return tab === TAB_AGENTS && trigger === TRIGGER_EVENT;
  }

  function workerTrim(value) {
    return typeof value === 'string' ? value.trim() : '';
  }

  function workerTicketView(raw, withStatus) {
    if (!isPlainObject(raw)) {
      return null;
    }
    var id = workerTrim(raw.id);
    var title = workerTrim(raw.title);
    if (id === '' && title === '') {
      return null;
    }
    if (withStatus) {
      return { id: id, title: title, status: workerTrim(raw.status) };
    }
    return { id: id, title: title };
  }

  function workerStateView(entry) {
    var e = isPlainObject(entry) ? entry : {};
    var rawState = workerTrim(e.state);
    if (Object.prototype.hasOwnProperty.call(WORKER_STATE_PRESENTATION, rawState)) {
      var presentation = WORKER_STATE_PRESENTATION[rawState];
      return { state: rawState, stateLabel: presentation.label, stateTone: presentation.tone };
    }
    return {
      state: rawState,
      stateLabel: rawState !== '' ? rawState : WORKER_STATE_PRESENTATION[WORKER_STATE_STOPPED].label,
      stateTone: 'gray'
    };
  }

  function workerControlsView(entry, pendingAction) {
    var e = isPlainObject(entry) ? entry : {};
    var action = pendingAction === WORKER_ACTION_START || pendingAction === WORKER_ACTION_STOP ? pendingAction : '';
    var pending = action !== '';
    var blocked = e.blocked === true;
    var draining = e.draining === true;
    return {
      pending: pending,
      startLabel: action === WORKER_ACTION_START ? 'Starting...' : 'Start',
      stopLabel: action === WORKER_ACTION_STOP ? 'Stopping...' : 'Stop',
      startDisabled: blocked || draining || pending,
      stopDisabled: draining || pending
    };
  }

  function workerView(entry, pendingAction) {
    var e = isPlainObject(entry) ? entry : {};
    var stateView = workerStateView(e);
    var blocked = e.blocked === true;
    var draining = e.draining === true;
    var maxWorkers = homeOptionMaxWorkers(e);
    var activeCount = nonNegativeCount(e.activeCount);
    var currentTickets = [];
    if (Array.isArray(e.currentTickets)) {
      e.currentTickets.forEach(function (raw) {
        var ticket = workerTicketView(raw, true);
        if (ticket) {
          currentTickets.push(ticket);
        }
      });
    }
    var nextTicket = workerTicketView(e.nextTicket, false);
    var queuedCount = nonNegativeCount(e.queuedCount);
    var currentTicketLabel = 'None';
    if (currentTickets.length === 1) {
      currentTicketLabel = currentTickets[0].title;
    } else if (currentTickets.length > 1) {
      currentTicketLabel = currentTickets[0].title + ' +' + (currentTickets.length - 1) + ' more';
    }
    var currentTicketTooltip = currentTickets.map(function (ticket) {
      return ticket.title;
    }).join(', ');
    var nextTicketTooltip = '';
    if (nextTicket) {
      nextTicketTooltip = nextTicket.id || nextTicket.title;
    }
    return {
      homeOptionId: workerTrim(e.homeOptionId),
      home: workerTrim(e.home),
      state: stateView.state,
      stateLabel: stateView.stateLabel,
      stateTone: stateView.stateTone,
      started: e.started === true,
      draining: draining,
      drainingLabel: draining ? WORKER_DRAINING_PRESENTATION.label : '',
      drainingTone: draining ? WORKER_DRAINING_PRESENTATION.tone : '',
      blocked: blocked,
      blockedReason: blocked ? workerTrim(e.blockedReason) : '',
      blockedLabel: blocked ? WORKER_BLOCKED_PRESENTATION.label : '',
      blockedTone: blocked ? WORKER_BLOCKED_PRESENTATION.tone : '',
      maxWorkers: maxWorkers,
      activeCount: activeCount,
      activeCountLabel: activeCount + '/' + maxWorkers,
      currentTickets: currentTickets,
      currentTicketLabel: currentTicketLabel,
      currentTicketTooltip: currentTicketTooltip,
      queuedCount: queuedCount,
      queuedLabel: queuedCount + (queuedCount === 1 ? ' ticket' : ' tickets'),
      nextTicket: nextTicket,
      nextTicketLabel: nextTicket ? nextTicket.title : '',
      nextTicketTooltip: nextTicketTooltip,
      controls: workerControlsView(e, pendingAction)
    };
  }

  function workerListData(data) {
    var d = isPlainObject(data) ? data : {};
    return {
      page: nonNegativeCount(d.page) || 1,
      size: nonNegativeCount(d.size),
      total: nonNegativeCount(d.total),
      workers: Array.isArray(d.workers) ? d.workers : []
    };
  }

  function workerListView(data, pendingById) {
    var pending = isPlainObject(pendingById) ? pendingById : {};
    return workerListData(data).workers.map(function (entry) {
      var id = isPlainObject(entry) ? workerTrim(entry.homeOptionId) : '';
      return workerView(entry, pending[id] || '');
    });
  }

  function workersRefreshEligible(tab, trigger) {
    if (tab !== TAB_WORKERS) {
      return false;
    }
    return trigger === TRIGGER_EVENT || trigger === TRIGGER_OPEN;
  }

  function workerPanelPresentation(tab, selectedWorkerId, narrow) {
    var selected = workerTrim(selectedWorkerId);
    if (tab !== TAB_WORKERS || selected === '') {
      return { visible: false, mode: WORKER_PANEL_MODE_LIST };
    }
    return {
      visible: true,
      mode: narrow === true ? WORKER_PANEL_MODE_FOCUS : WORKER_PANEL_MODE_SPLIT
    };
  }

  function reconcileWorkerSelection(selectedWorkerId, views) {
    var selected = workerTrim(selectedWorkerId);
    if (selected === '' || !Array.isArray(views)) {
      return '';
    }
    for (var i = 0; i < views.length; i++) {
      if (views[i] && views[i].homeOptionId === selected) {
        return selected;
      }
    }
    return '';
  }

  function workerListUrl(page, size) {
    var params = new URLSearchParams();
    params.set('page', page);
    params.set('size', size);
    return '/ticket/workers?' + params.toString();
  }

  function workerPageCount(size, total) {
    var pageSize = nonNegativeCount(size);
    var count = nonNegativeCount(total);
    return pageSize > 0 ? Math.max(1, Math.ceil(count / pageSize)) : 1;
  }

  function workerPager(page, size, total) {
    var current = nonNegativeCount(page) || 1;
    var count = nonNegativeCount(total);
    var pages = workerPageCount(size, total);
    return {
      page: current,
      pages: pages,
      label: 'Page ' + current + ' of ' + pages + ' \u00b7 ' + count + (count === 1 ? ' worker' : ' workers'),
      prevDisabled: current <= 1,
      nextDisabled: current >= pages
    };
  }

  function workerSessionsData(data) {
    var d = isPlainObject(data) ? data : {};
    return {
      page: nonNegativeCount(d.page) || 1,
      size: nonNegativeCount(d.size),
      total: nonNegativeCount(d.total),
      sessions: Array.isArray(d.sessions) ? d.sessions : []
    };
  }

  function workerSessionsUrl(homeOptionId, page, size) {
    var id = workerTrim(homeOptionId);
    if (id === '') {
      return '';
    }
    var params = new URLSearchParams();
    params.set('homeOptionId', id);
    params.set('page', page);
    params.set('size', size);
    return '/ticket/workers/sessions?' + params.toString();
  }

  function workerSessionTimeLabel(prefix, value) {
    if (typeof value !== 'number' || !isFinite(value) || value <= 0) {
      return '';
    }
    var date = new Date(value);
    if (isNaN(date.getTime())) {
      return '';
    }
    return prefix + ' ' + formatTime(value);
  }

  function workerSessionView(raw) {
    var e = isPlainObject(raw) ? raw : {};
    var sessionId = workerTrim(e.sessionId);
    if (sessionId === '') {
      return null;
    }
    var ticket = isPlainObject(e.ticket) ? e.ticket : {};
    var ticketId = workerTrim(ticket.id);
    var ticketTitle = workerTrim(ticket.title);
    if (ticketTitle === '') {
      ticketTitle = ticketId !== '' ? ticketId : 'Deleted Ticket';
    }
    var ticketStatus = workerTrim(ticket.status);
    var ticketDeleted = ticket.deleted === true;
    var state = workerTrim(e.state);
    var presentation = Object.prototype.hasOwnProperty.call(WORKER_SESSION_STATE_PRESENTATION, state)
      ? WORKER_SESSION_STATE_PRESENTATION[state]
      : { label: state !== '' ? state : WORKER_SESSION_STATE_PRESENTATION[WORKER_SESSION_STATE_FINISHED].label, tone: 'gray', live: false, finished: false };
    var startedAt = nonNegativeCount(e.startedAt);
    var finishedAt = nonNegativeCount(e.finishedAt);
    var startedLabel = workerSessionTimeLabel('Started', startedAt);
    var finishedLabel = presentation.finished ? workerSessionTimeLabel('Finished', finishedAt) : '';
    var timeLabel = [startedLabel, finishedLabel].filter(function (part) { return part !== ''; }).join(' \u00b7 ');
    return {
      sessionId: sessionId,
      homeOptionId: workerTrim(e.homeOptionId),
      home: workerTrim(e.home),
      ticketId: ticketId,
      ticketTitle: ticketTitle,
      ticketStatus: ticketStatus,
      ticketStatusTone: statusTone(ticketStatus),
      ticketDeleted: ticketDeleted,
      state: state,
      stateLabel: presentation.label,
      stateTone: presentation.tone,
      live: presentation.live,
      finished: presentation.finished,
      finishReason: workerTrim(e.finishReason),
      startedAt: startedAt,
      finishedAt: finishedAt,
      startedLabel: startedLabel,
      finishedLabel: finishedLabel,
      timeLabel: timeLabel
    };
  }

  function workerSessionsView(data) {
    var groups = [];
    var byTicket = {};
    workerSessionsData(data).sessions.forEach(function (raw) {
      var session = workerSessionView(raw);
      if (!session) {
        return;
      }
      var key = session.ticketId !== '' ? session.ticketId : session.ticketTitle;
      var group = byTicket[key];
      if (!group) {
        group = {
          ticketId: session.ticketId,
          ticketTitle: session.ticketTitle,
          ticketStatus: session.ticketStatus,
          ticketStatusTone: session.ticketStatusTone,
          ticketDeleted: session.ticketDeleted,
          live: false,
          sessions: []
        };
        byTicket[key] = group;
        groups.push(group);
      }
      group.sessions.push(session);
      if (session.live) {
        group.live = true;
      }
    });
    groups.forEach(function (group) {
      var live = [];
      var rest = [];
      group.sessions.forEach(function (session) {
        if (session.live) {
          live.push(session);
        } else {
          rest.push(session);
        }
      });
      group.sessions = live.concat(rest);
    });
    var liveGroups = [];
    var finishedGroups = [];
    groups.forEach(function (group) {
      if (group.live) {
        liveGroups.push(group);
      } else {
        finishedGroups.push(group);
      }
    });
    return liveGroups.concat(finishedGroups);
  }

  function agentChatSplitHost(tab) {
    return tab === TAB_AGENTS ? TAB_AGENTS : '';
  }

  function workerMarkerView(chat) {
    if (!isPlainObject(chat) || chat.createdByWorker !== true) {
      return null;
    }
    var state = workerTrim(chat.workerState);
    var presentation = Object.prototype.hasOwnProperty.call(WORKER_SESSION_STATE_PRESENTATION, state)
      ? WORKER_SESSION_STATE_PRESENTATION[state]
      : null;
    var stateLabel = presentation ? presentation.label : state;
    var tone = presentation ? presentation.tone : 'gray';
    var tooltip = stateLabel !== '' ? WORKER_MARKER_LABEL + ' \u00b7 ' + stateLabel : WORKER_MARKER_LABEL;
    return {
      visible: true,
      label: WORKER_MARKER_LABEL,
      state: state,
      stateLabel: stateLabel,
      tone: tone,
      tooltip: tooltip,
      accessibleLabel: tooltip
    };
  }

  function agentChatDiffBackTab(returnTab, narrow) {
    var tab = workerTrim(returnTab);
    if (tab === '' || tab === TAB_DIFF) {
      return TAB_TICKETS;
    }
    return narrow === true ? tab : TAB_AGENTS;
  }

  function agentChatMessagesUrl(sessionId, cursor) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return '';
    }
    var url = '/ticket/agent-chats/messages?sessionId=' + encodeURIComponent(id);
    var pageCursor = typeof cursor === 'string' ? cursor.trim() : '';
    if (pageCursor !== '') {
      url += '&cursor=' + encodeURIComponent(pageCursor);
    }
    return url;
  }

  function agentChatMessageTime(createdAt) {
    if (typeof createdAt !== 'number' || !isFinite(createdAt) || createdAt <= 0) {
      return '';
    }
    var date = new Date(createdAt);
    if (isNaN(date.getTime())) {
      return '';
    }
    var hours = date.getHours();
    var minutes = date.getMinutes();
    return (hours < 10 ? '0' : '') + hours + ':' + (minutes < 10 ? '0' : '') + minutes;
  }

  function agentChatImage(image) {
    if (!isPlainObject(image)) {
      return null;
    }
    var id = typeof image.id === 'string' ? image.id : '';
    var url = typeof image.url === 'string' ? image.url : '';
    if (id.trim() === '' || url === '') {
      return null;
    }
    return {
      id: id,
      filename: typeof image.filename === 'string' ? image.filename : '',
      contentType: typeof image.contentType === 'string' ? image.contentType : '',
      size: typeof image.size === 'number' && isFinite(image.size) ? image.size : 0,
      url: url
    };
  }

  function agentChatImages(images) {
    if (!Array.isArray(images)) {
      return [];
    }
    var result = [];
    var seen = Object.create(null);
    images.forEach(function (image) {
      var view = agentChatImage(image);
      if (!view || seen[view.id]) {
        return;
      }
      seen[view.id] = true;
      result.push(view);
    });
    return result;
  }

  function agentChatLocalFile(file) {
    if (!isPlainObject(file)) {
      return null;
    }
    var id = typeof file.id === 'string' ? file.id : '';
    var url = typeof file.url === 'string' ? file.url : '';
    var href = typeof file.href === 'string' ? file.href : '';
    if (id.trim() === '' || url === '' || href.trim() === '') {
      return null;
    }
    return {
      id: id,
      filename: typeof file.filename === 'string' ? file.filename : '',
      contentType: typeof file.contentType === 'string' ? file.contentType : '',
      size: typeof file.size === 'number' && isFinite(file.size) ? file.size : 0,
      url: url,
      href: href
    };
  }

  function agentChatLocalFiles(files) {
    if (!Array.isArray(files)) {
      return [];
    }
    var result = [];
    var seen = Object.create(null);
    files.forEach(function (file) {
      var view = agentChatLocalFile(file);
      if (!view || seen[view.id]) {
        return;
      }
      seen[view.id] = true;
      result.push(view);
    });
    return result;
  }

  function agentChatTextPartView(raw) {
    if (!isPlainObject(raw) || raw.type !== AGENT_CHAT_PART_TYPE_TEXT) {
      return null;
    }
    if (typeof raw.text !== 'string' || raw.text.trim() === '') {
      return null;
    }
    return { type: AGENT_CHAT_PART_TYPE_TEXT, text: raw.text };
  }

  function agentChatToolPartView(raw) {
    if (!isPlainObject(raw) || raw.type !== AGENT_CHAT_PART_TYPE_TOOL) {
      return null;
    }
    var id = typeof raw.id === 'string' ? raw.id.trim() : '';
    var name = typeof raw.name === 'string' ? raw.name.trim() : '';
    if (id === '' || name === '') {
      return null;
    }
    var status = typeof raw.status === 'string' ? raw.status.trim() : '';
    if (status !== AGENT_CHAT_TOOL_STATUS_RUNNING &&
      status !== AGENT_CHAT_TOOL_STATUS_COMPLETED &&
      status !== AGENT_CHAT_TOOL_STATUS_FAILED) {
      status = AGENT_CHAT_TOOL_STATUS_RUNNING;
    }
    var statusLabel = typeof raw.statusLabel === 'string' ? raw.statusLabel.trim() : '';
    return {
      type: AGENT_CHAT_PART_TYPE_TOOL,
      id: id,
      name: name,
      status: status,
      statusLabel: statusLabel,
      input: isPlainObject(raw.input) ? raw.input : {},
      output: typeof raw.output === 'string' ? raw.output : '',
      error: typeof raw.error === 'string' ? raw.error : '',
      truncated: raw.truncated === true,
      createdAt: typeof raw.createdAt === 'number' && isFinite(raw.createdAt) ? raw.createdAt : 0
    };
  }

  function agentChatPartsView(parts) {
    if (!Array.isArray(parts)) {
      return [];
    }
    var result = [];
    var seenTools = Object.create(null);
    parts.forEach(function (raw) {
      if (!isPlainObject(raw)) {
        return;
      }
      if (raw.type === AGENT_CHAT_PART_TYPE_TEXT) {
        var textPart = agentChatTextPartView(raw);
        if (textPart) {
          result.push(textPart);
        }
        return;
      }
      if (raw.type === AGENT_CHAT_PART_TYPE_TOOL) {
        var toolPart = agentChatToolPartView(raw);
        if (!toolPart || seenTools[toolPart.id]) {
          return;
        }
        seenTools[toolPart.id] = true;
        result.push(toolPart);
      }
    });
    return result;
  }

  function agentChatToolString(value) {
    return typeof value === 'string' ? value.trim() : '';
  }

  function agentChatToolFirstNonEmptyString(input) {
    var keys = Object.keys(input);
    for (var i = 0; i < keys.length; i++) {
      var value = agentChatToolString(input[keys[i]]);
      if (value !== '') {
        return value;
      }
    }
    return '';
  }

  function agentChatToolSummaryFull(name, input) {
    var tool = typeof name === 'string' ? name.trim() : '';
    var fields = isPlainObject(input) ? input : {};
    var summary = '';
    if (tool === AGENT_CHAT_TOOL_SHELL) {
      var command = typeof fields.command === 'string' ? fields.command : '';
      summary = command.split('\n')[0].trim();
    } else if (tool === AGENT_CHAT_TOOL_READ || tool === AGENT_CHAT_TOOL_WRITE || tool === AGENT_CHAT_TOOL_EDIT) {
      summary = agentChatToolString(fields.path);
    } else if (tool === AGENT_CHAT_TOOL_GLOB || tool === AGENT_CHAT_TOOL_GREP) {
      var pattern = agentChatToolString(fields.pattern);
      var path = agentChatToolString(fields.path);
      if (pattern !== '') {
        summary = path !== '' ? pattern + ' in ' + path : pattern;
      } else {
        summary = path;
      }
    } else if (tool === AGENT_CHAT_TOOL_WEBFETCH) {
      summary = agentChatToolString(fields.url);
    } else if (tool === AGENT_CHAT_TOOL_SUBAGENT) {
      summary = agentChatToolString(fields.description);
      if (summary === '') {
        summary = agentChatToolString(fields.agent);
      }
    } else if (tool === AGENT_CHAT_TOOL_SKILL) {
      summary = agentChatToolString(fields.id);
    } else {
      summary = agentChatToolFirstNonEmptyString(fields);
    }
    return summary;
  }

  function agentChatToolSummary(name, input) {
    var summary = agentChatToolSummaryFull(name, input);
    if (summary.length > AGENT_CHAT_TOOL_SUMMARY_MAX_LENGTH) {
      summary = summary.slice(0, AGENT_CHAT_TOOL_SUMMARY_MAX_LENGTH - 1) + '\u2026';
    }
    return summary;
  }

  function agentChatToolKey(sessionId, messageId, partId) {
    var session = typeof sessionId === 'string' ? sessionId.trim() : '';
    var message = typeof messageId === 'string' ? messageId.trim() : '';
    var part = typeof partId === 'string' ? partId.trim() : '';
    if (session === '' || message === '' || part === '') {
      return '';
    }
    return session + '\u001f' + message + '\u001f' + part;
  }

  function agentChatToolExpanded(expanded, key) {
    return !!key && !!expanded && typeof expanded === 'object' && expanded[key] === true;
  }

  function agentChatToolToggle(expanded, key) {
    var next = {};
    if (expanded && typeof expanded === 'object') {
      Object.keys(expanded).forEach(function (existing) {
        if (expanded[existing] === true) {
          next[existing] = true;
        }
      });
    }
    if (!key) {
      return next;
    }
    if (next[key] === true) {
      delete next[key];
    } else {
      next[key] = true;
    }
    return next;
  }

  function agentChatMessageView(message) {
    if (!message || typeof message !== 'object') {
      return null;
    }
    if (typeof message.id !== 'string' || message.id === '') {
      return null;
    }
    if (message.role !== AGENT_CHAT_ROLE_USER && message.role !== AGENT_CHAT_ROLE_ASSISTANT && message.role !== AGENT_CHAT_ROLE_COMPACTION) {
      return null;
    }
    if (typeof message.text !== 'string') {
      return null;
    }
    if (message.role === AGENT_CHAT_ROLE_COMPACTION && message.text.trim() === '') {
      return null;
    }
    var createdAt = typeof message.createdAt === 'number' && isFinite(message.createdAt) ? message.createdAt : 0;
    var view = {
      id: message.id,
      role: message.role,
      text: message.text,
      createdAt: createdAt
    };
    if (message.role === AGENT_CHAT_ROLE_USER || message.role === AGENT_CHAT_ROLE_ASSISTANT) {
      var images = agentChatImages(message.images);
      if (images.length > 0) {
        view.images = images;
      }
    }
    if (message.role === AGENT_CHAT_ROLE_ASSISTANT) {
      var localFiles = agentChatLocalFiles(message.localFiles);
      if (localFiles.length > 0) {
        view.localFiles = localFiles;
      }
      if (typeof message.error === 'string' && message.error.trim() !== '') {
        view.error = message.error;
      }
      var parts = agentChatPartsView(message.parts);
      if (parts.length > 0) {
        view.parts = parts;
      }
    }
    return view;
  }

  function agentChatRevertFileView(raw) {
    if (!isPlainObject(raw)) {
      return null;
    }
    var file = typeof raw.file === 'string' ? raw.file.trim() : '';
    if (file === '') {
      return null;
    }
    var additions = typeof raw.additions === 'number' && isFinite(raw.additions) && raw.additions > 0
      ? Math.floor(raw.additions)
      : 0;
    var deletions = typeof raw.deletions === 'number' && isFinite(raw.deletions) && raw.deletions > 0
      ? Math.floor(raw.deletions)
      : 0;
    return {
      file: file,
      additions: additions,
      deletions: deletions,
      additionsText: additions > 0 ? '+' + additions : '',
      deletionsText: deletions > 0 ? '-' + deletions : ''
    };
  }

  function agentChatRevert(raw) {
    if (!isPlainObject(raw)) {
      return null;
    }
    var messageId = typeof raw.messageId === 'string' ? raw.messageId.trim() : '';
    if (messageId === '') {
      return null;
    }
    var files = [];
    if (Array.isArray(raw.files)) {
      raw.files.forEach(function (file) {
        var view = agentChatRevertFileView(file);
        if (view) {
          files.push(view);
        }
      });
    }
    return { messageId: messageId, files: files };
  }

  function agentChatRevertView(messages, revert) {
    var list = Array.isArray(messages) ? messages : [];
    var active = agentChatRevert(revert);
    if (!active) {
      return {
        active: false,
        visibleMessages: list.slice(),
        hiddenMessages: [],
        hiddenUserCount: 0,
        countText: '',
        cardPosition: 0,
        card: null
      };
    }
    var boundaryIndex = -1;
    for (var i = 0; i < list.length; i++) {
      if (list[i] && typeof list[i] === 'object' && list[i].id === active.messageId) {
        boundaryIndex = i;
        break;
      }
    }
    var visibleMessages = [];
    var hiddenMessages = [];
    var hiddenUserCount = null;
    var cardPosition = 0;
    if (boundaryIndex >= 0) {
      visibleMessages = list.slice(0, boundaryIndex);
      hiddenMessages = list.slice(boundaryIndex);
      var count = 0;
      hiddenMessages.forEach(function (message) {
        if (message && message.role === AGENT_CHAT_ROLE_USER) {
          count++;
        }
      });
      hiddenUserCount = count;
      cardPosition = visibleMessages.length;
    } else {
      hiddenMessages = list.slice();
    }
    var countText = '';
    if (hiddenUserCount !== null) {
      countText = hiddenUserCount + (hiddenUserCount === 1 ? ' message reverted' : ' messages reverted');
    }
    var card = {
      visible: true,
      messageId: active.messageId,
      boundaryVisible: boundaryIndex >= 0,
      hiddenUserCount: hiddenUserCount,
      countText: countText,
      instruction: AGENT_CHAT_REVERT_INSTRUCTION,
      files: active.files.map(function (file) {
        return {
          file: file.file,
          additions: file.additions,
          deletions: file.deletions,
          additionsText: file.additionsText,
          deletionsText: file.deletionsText
        };
      }),
      restoreLabel: AGENT_CHAT_REVERT_RESTORE_LABEL,
      restoreConfirm: {
        title: AGENT_CHAT_REVERT_CONFIRM_TITLE,
        message: AGENT_CHAT_REVERT_CONFIRM_MESSAGE,
        okLabel: AGENT_CHAT_REVERT_CONFIRM_OK_LABEL
      },
      position: cardPosition
    };
    return {
      active: true,
      visibleMessages: visibleMessages,
      hiddenMessages: hiddenMessages,
      hiddenUserCount: hiddenUserCount,
      countText: countText,
      cardPosition: cardPosition,
      card: card
    };
  }

  function agentChatMessagesData(data) {
    var payload = data && typeof data === 'object' ? data : {};
    var messages = [];
    if (Array.isArray(payload.messages)) {
      payload.messages.forEach(function (message) {
        var view = agentChatMessageView(message);
        if (view) {
          messages.push(view);
        }
      });
    }
    var queuedMessages = [];
    if (Array.isArray(payload.queuedMessages)) {
      payload.queuedMessages.forEach(function (message) {
        var view = agentChatMessageView(message);
        if (view && view.role === AGENT_CHAT_ROLE_USER) {
          queuedMessages.push(view);
        }
      });
    }
    var settledForms = [];
    if (Array.isArray(payload.settledForms)) {
      payload.settledForms.forEach(function (form) {
        var view = agentChatSettledFormView(form);
        if (view) {
          settledForms.push(view);
        }
      });
    }
    var nextCursor = typeof payload.nextCursor === 'string' ? payload.nextCursor.trim() : '';
    return {
      sessionId: typeof payload.sessionId === 'string' ? payload.sessionId : '',
      interrupted: payload.interrupted === true,
      maxImages: commentMaxImages(payload),
      messages: messages,
      queuedMessages: queuedMessages,
      nextCursor: nextCursor !== '' ? nextCursor : null,
      pendingForms: Array.isArray(payload.pendingForms) ? payload.pendingForms.slice() : [],
      pendingPermissions: Array.isArray(payload.pendingPermissions) ? payload.pendingPermissions.slice() : [],
      settledForms: settledForms,
      revert: agentChatRevert(payload.revert)
    };
  }

  function agentChatSettledQuestionView(raw) {
    if (!isPlainObject(raw)) {
      return null;
    }
    var answers = [];
    if (Array.isArray(raw.answers)) {
      raw.answers.forEach(function (answer) {
        if (typeof answer === 'string' && answer.trim() !== '') {
          answers.push(answer);
        }
      });
    }
    return {
      title: typeof raw.title === 'string' ? raw.title : '',
      prompt: typeof raw.prompt === 'string' ? raw.prompt : '',
      answers: answers
    };
  }

  function agentChatSettledFormView(raw) {
    if (!isPlainObject(raw)) {
      return null;
    }
    var id = typeof raw.id === 'string' ? raw.id : '';
    var messageId = typeof raw.messageId === 'string' ? raw.messageId : '';
    var status = typeof raw.status === 'string' ? raw.status.trim() : '';
    if (id.trim() === '' || messageId.trim() === '' || status === '' || !Array.isArray(raw.questions)) {
      return null;
    }
    var questions = [];
    raw.questions.forEach(function (question) {
      var view = agentChatSettledQuestionView(question);
      if (view) {
        questions.push(view);
      }
    });
    if (questions.length === 0) {
      return null;
    }
    var createdAt = typeof raw.createdAt === 'number' && isFinite(raw.createdAt) ? raw.createdAt : 0;
    var statusLabel = typeof raw.statusLabel === 'string' && raw.statusLabel.trim() !== '' ? raw.statusLabel : status;
    return {
      id: id,
      messageId: messageId,
      createdAt: createdAt,
      status: status,
      statusLabel: statusLabel,
      questions: questions
    };
  }

  function agentChatMergeById(current, older, viewRaw) {
    var currentList = [];
    var currentIds = Object.create(null);
    if (Array.isArray(current)) {
      current.forEach(function (raw) {
        var view = viewRaw(raw);
        if (!view || currentIds[view.id]) {
          return;
        }
        currentIds[view.id] = true;
        currentList.push(view);
      });
    }
    var olderList = [];
    var seenOlder = Object.create(null);
    if (Array.isArray(older)) {
      older.forEach(function (raw) {
        var view = viewRaw(raw);
        if (!view || currentIds[view.id] || seenOlder[view.id]) {
          return;
        }
        seenOlder[view.id] = true;
        olderList.push(view);
      });
    }
    return olderList.concat(currentList);
  }

  function agentChatMergeSettledForms(current, older) {
    return agentChatMergeById(current, older, agentChatSettledFormView);
  }

  function agentChatAttachSettledForms(messages, forms) {
    if (!Array.isArray(messages)) {
      return [];
    }
    var byMessage = Object.create(null);
    if (Array.isArray(forms)) {
      forms.forEach(function (form) {
        if (!isPlainObject(form) || typeof form.messageId !== 'string' || form.messageId === '') {
          return;
        }
        if (!byMessage[form.messageId]) {
          byMessage[form.messageId] = [];
        }
        byMessage[form.messageId].push(form);
      });
    }
    var result = [];
    messages.forEach(function (message) {
      if (!isPlainObject(message) || typeof message.id !== 'string' || message.id === '') {
        return;
      }
      var copy = {};
      Object.keys(message).forEach(function (key) {
        copy[key] = message[key];
      });
      copy.settledForms = byMessage[message.id] || [];
      result.push(copy);
    });
    return result;
  }

  function agentChatMergeMessages(current, older) {
    return agentChatMergeById(current, older, agentChatMessageView);
  }

  function agentChatPruneQueuedMessages(queuedMessages, messages) {
    var delivered = Object.create(null);
    if (Array.isArray(messages)) {
      messages.forEach(function (message) {
        var view = agentChatMessageView(message);
        if (view) {
          delivered[view.id] = true;
        }
      });
    }
    var result = [];
    var seen = Object.create(null);
    if (Array.isArray(queuedMessages)) {
      queuedMessages.forEach(function (message) {
        var view = agentChatMessageView(message);
        if (!view || view.role !== AGENT_CHAT_ROLE_USER || delivered[view.id] || seen[view.id]) {
          return;
        }
        seen[view.id] = true;
        result.push(view);
      });
    }
    return result;
  }

  function agentChatPrunePendingSends(pendingSends, messages, queuedMessages) {
    var settled = Object.create(null);
    function collect(list) {
      if (!Array.isArray(list)) {
        return;
      }
      list.forEach(function (item) {
        if (item && typeof item === 'object' && typeof item.id === 'string' && item.id !== '') {
          settled[item.id] = true;
        }
      });
    }
    collect(messages);
    collect(queuedMessages);
    var result = [];
    if (Array.isArray(pendingSends)) {
      pendingSends.forEach(function (pending) {
        if (!pending || typeof pending !== 'object' || typeof pending.id !== 'string' || pending.id === '') {
          return;
        }
        if (settled[pending.id]) {
          return;
        }
        result.push(pending);
      });
    }
    return result;
  }

  function agentChatQueuedDisplayMessages(renderedMessages, queuedMessages, pendingSends) {
    var renderedIds = Object.create(null);
    if (Array.isArray(renderedMessages)) {
      renderedMessages.forEach(function (message) {
        if (message && typeof message.id === 'string' && message.id !== '') {
          renderedIds[message.id] = true;
        }
      });
    }
    var seen = Object.create(null);
    var result = [];
    function add(list, cancelable) {
      if (!Array.isArray(list)) {
        return;
      }
      list.forEach(function (message) {
        if (!message || typeof message !== 'object' || typeof message.id !== 'string' || message.id === '') {
          return;
        }
        if (message.role !== AGENT_CHAT_ROLE_USER || typeof message.text !== 'string') {
          return;
        }
        if (renderedIds[message.id] || seen[message.id]) {
          return;
        }
        seen[message.id] = true;
        var display = {};
        Object.keys(message).forEach(function (key) {
          display[key] = message[key];
        });
        display.queued = true;
        display.cancelable = cancelable;
        result.push(display);
      });
    }
    add(queuedMessages, true);
    add(pendingSends, false);
    return result;
  }

  function agentChatCancelRestoreText(draft, cancelledText) {
    var restored = stripImagePlaceholders(cancelledText);
    var current = typeof draft === 'string' ? draft : '';
    if (restored.trim() === '') {
      return current;
    }
    if (current === '') {
      return restored;
    }
    return current + '\n' + restored;
  }

  function agentChatNewSendId() {
    var bytes = [];
    var cryptoObj = typeof crypto !== 'undefined' ? crypto : null;
    if (cryptoObj && typeof cryptoObj.getRandomValues === 'function' && typeof Uint8Array !== 'undefined') {
      var buffer = new Uint8Array(12);
      cryptoObj.getRandomValues(buffer);
      for (var i = 0; i < buffer.length; i++) {
        bytes.push(buffer[i]);
      }
    } else {
      for (var j = 0; j < 12; j++) {
        bytes.push(Math.floor(Math.random() * 256));
      }
    }
    var suffix = '';
    bytes.forEach(function (value) {
      suffix += (value < 16 ? '0' : '') + value.toString(16);
    });
    return 'msg_' + suffix;
  }

  function agentChatHasPendingQuestions(pendingForms) {
    return Array.isArray(pendingForms) && pendingForms.length > 0;
  }

  function agentChatHasPendingPermissions(pendingPermissions) {
    return Array.isArray(pendingPermissions) && pendingPermissions.length > 0;
  }

  function agentChatHasPendingInput(pendingForms, pendingPermissions) {
    return agentChatHasPendingQuestions(pendingForms) || agentChatHasPendingPermissions(pendingPermissions);
  }

  function agentChatInputDisabled(historyAvailable, unavailable, sending, pendingForms, drafting, pendingPermissions) {
    var pendingInput = agentChatHasPendingInput(pendingForms, pendingPermissions);
    if (drafting === true) {
      return sending === true || pendingInput;
    }
    return historyAvailable !== true || unavailable === true || sending === true || pendingInput;
  }

  function agentChatDraftState(home) {
    var name = typeof home === 'string' ? home.trim() : '';
    return {
      draft: name !== '',
      home: name
    };
  }

  function agentChatFirstMessagePayload(home, text, images, messageId) {
    var payload = {
      home: typeof home === 'string' ? home.trim() : '',
      text: agentChatSendText(text),
      imageIds: stagedImageIds(images)
    };
    var clientMessageId = typeof messageId === 'string' ? messageId.trim() : '';
    if (clientMessageId !== '') {
      payload.messageId = clientMessageId;
    }
    return payload;
  }

  function agentChatFirstMessageOutcome(result, err, typedText, images) {
    var text = typeof typedText === 'string' ? typedText : '';
    var retained = ticketImages(images);
    if (err) {
      return {
        draft: true,
        sessionId: '',
        text: text,
        images: retained,
        error: agentChatSendErrorMessage(err),
        pendingSend: null
      };
    }
    var data = result && typeof result === 'object' ? result : {};
    var sessionId = typeof data.sessionId === 'string' ? data.sessionId.trim() : '';
    var deliveryError = typeof data.messageError === 'string' ? data.messageError.trim() : '';
    if (deliveryError === '' && typeof data.messageErrorCode === 'string' && data.messageErrorCode.trim() !== '') {
      deliveryError = data.messageErrorCode.trim();
    }
    if (sessionId === '') {
      return {
        draft: true,
        sessionId: '',
        text: text,
        images: retained,
        error: deliveryError || AGENT_CHAT_SEND_ERROR_FALLBACK,
        pendingSend: null
      };
    }
    if (deliveryError !== '') {
      return {
        draft: false,
        sessionId: sessionId,
        text: text,
        images: retained,
        error: deliveryError,
        pendingSend: null
      };
    }
    var serverMessageId = typeof data.messageId === 'string' ? data.messageId.trim() : '';
    var messageText = typeof data.messageText === 'string' ? data.messageText : '';
    var pendingSend = serverMessageId !== '' && messageText.trim() !== ''
      ? { id: serverMessageId, text: messageText }
      : null;
    return {
      draft: false,
      sessionId: sessionId,
      text: '',
      images: [],
      error: '',
      pendingSend: pendingSend
    };
  }

  function agentChatSendText(text) {
    return typeof text === 'string' ? text.trim() : '';
  }

  function agentChatSendIsPrompt(text, images) {
    if (ticketImages(images).length > 0) {
      return true;
    }
    return agentChatSendText(text).charAt(0) !== '/';
  }

  function agentChatExitAction(text, images, chat) {
    if (typeof text !== 'string' || text.trim().toLowerCase() !== AGENT_CHAT_EXIT_TEXT || ticketImages(images).length > 0) {
      return 'send';
    }
    var closeState = agentChatCloseTmuxState(chat, false);
    return closeState.visible && !closeState.disabled ? 'close' : 'ignore';
  }

  function agentChatExitSwitchTarget(sessionId, chats) {
    var current = typeof sessionId === 'string' ? sessionId.trim() : '';
    var views = agentChatListView(chats);
    for (var i = 0; i < views.length; i++) {
      if (views[i].sessionId !== current) {
        return views[i].sessionId;
      }
    }
    return '';
  }

  function agentChatSendDisplayText(text, images) {
    var content = agentChatSendText(text);
    if (content === '' && ticketImages(images).length > 0) {
      return 'Images sent';
    }
    return content;
  }

  function agentChatSendPayload(sessionId, text, images, messageId) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    var payload = {
      sessionId: id,
      text: agentChatSendText(text),
      imageIds: stagedImageIds(images)
    };
    var clientMessageId = typeof messageId === 'string' ? messageId.trim() : '';
    if (clientMessageId !== '') {
      payload.messageId = clientMessageId;
    }
    return payload;
  }

  function agentChatComposerCheck(text, images, maxImages, pending) {
    if (imageUploadInFlight(pending)) {
      return { valid: false, error: 'Wait for image uploads to finish.' };
    }
    var content = agentChatSendText(text);
    var list = ticketImages(images);
    var cap = commentMaxImages({ maxImages: maxImages });
    if (cap > 0 && list.length > cap) {
      return { valid: false, error: imageLimitMessage(cap) };
    }
    if (content === '' && list.length === 0) {
      return { valid: false, error: '' };
    }
    return { valid: true, error: '' };
  }

  function agentChatSendState(typedText, images, err) {
    var text = typeof typedText === 'string' ? typedText : '';
    if (err) {
      return {
        text: text,
        images: ticketImages(images),
        error: agentChatSendErrorMessage(err)
      };
    }
    return {
      text: '',
      images: [],
      error: ''
    };
  }

  function agentChatSendOutcome(typedText, images, result, err, maxImages) {
    if (err) {
      return agentChatSendState(typedText, images, err);
    }
    var data = result && typeof result === 'object' ? result : {};
    var restored = isPlainObject(data.restored) ? data.restored : null;
    if (!restored) {
      return { text: '', images: [], error: '' };
    }
    var text = typeof restored.text === 'string' ? restored.text : '';
    var restoredImages = ticketImages(restored.images);
    var cap = commentMaxImages({ maxImages: maxImages });
    if (cap > 0 && restoredImages.length > cap) {
      restoredImages = restoredImages.slice(0, cap);
    }
    return { text: text, images: restoredImages, error: '' };
  }

  function agentChatDraftKey(sessionId, home) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id !== '') {
      return AGENT_CHAT_DRAFT_SESSION_PREFIX + id;
    }
    var name = typeof home === 'string' ? home.trim() : '';
    if (name !== '') {
      return AGENT_CHAT_DRAFT_HOME_PREFIX + name;
    }
    return '';
  }

  function agentChatDraftPayload(text, images) {
    var imageData = unsavedEditImageData(images);
    return {
      text: typeof text === 'string' ? text : '',
      imageIds: imageData.imageIds,
      images: imageData.images
    };
  }

  function agentChatDraftShouldClear(text, images) {
    var content = typeof text === 'string' ? text.trim() : '';
    return content === '' && ticketImages(images).length === 0;
  }

  function agentChatDraftRestore(raw) {
    var value = raw;
    if (typeof raw === 'string') {
      try {
        value = JSON.parse(raw);
      } catch (e) {
        return null;
      }
    }
    if (!isPlainObject(value) || typeof value.text !== 'string' ||
      !Array.isArray(value.imageIds) || !Array.isArray(value.images)) {
      return null;
    }
    return {
      text: value.text,
      images: unsavedEditImages(value.images, value.imageIds)
    };
  }

  function agentChatImageMissing(err) {
    if (!err || typeof err !== 'object') {
      return false;
    }
    if (err.status === 404 || err.statusCode === 404) {
      return true;
    }
    return typeof err.code === 'string' && err.code === 'TICKET_IMAGE_NOT_FOUND';
  }

  function agentChatDraftPruneImages(text, images, missingIds) {
    var currentText = typeof text === 'string' ? text : '';
    var currentImages = ticketImages(images);
    var missing = {};
    if (Array.isArray(missingIds)) {
      missingIds.forEach(function (id) {
        if (typeof id === 'string' && id !== '') {
          missing[id] = true;
        }
      });
    }
    currentImages.slice().forEach(function (image) {
      if (!missing[image.id]) {
        return;
      }
      var removed = removeStagedImageWithPlaceholder(currentText, currentImages, image.id);
      currentText = removed.description;
      currentImages = removed.images;
    });
    return {
      text: currentText,
      images: currentImages
    };
  }

  function agentChatSendErrorMessage(err) {
    return agentChatErrorView(err, AGENT_CHAT_SEND_ERROR_FALLBACK).message;
  }

  function agentChatComposerResult(typedText, err) {
    var text = typeof typedText === 'string' ? typedText : '';
    if (err) {
      return { text: text, error: agentChatSendErrorMessage(err) };
    }
    return { text: '', error: '' };
  }

  function agentChatKeyboardDismiss(coarsePointer, maxTouchPoints) {
    return coarsePointer === true || (typeof maxTouchPoints === 'number' && maxTouchPoints > 0);
  }

  function agentChatComposerKeyAction(event) {
    if (!event || typeof event !== 'object') {
      return 'ignore';
    }
    if (event.isComposing || event.keyCode === 229) {
      return 'ignore';
    }
    if (event.key !== 'Enter') {
      return 'ignore';
    }
    if (event.shiftKey) {
      return 'newline';
    }
    if (event.ctrlKey || event.metaKey || event.altKey) {
      return 'ignore';
    }
    return 'send';
  }

  function agentChatCommandsUrl(sessionId) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    if (id === '') {
      return '';
    }
    return '/ticket/agent-chats/commands?sessionId=' + encodeURIComponent(id);
  }

  function agentChatCommandsData(data) {
    if (!isPlainObject(data) || !Array.isArray(data.commands)) {
      return [];
    }
    var names = [];
    data.commands.forEach(function (command) {
      if (!isPlainObject(command) || typeof command.name !== 'string') {
        return;
      }
      var name = command.name.trim();
      if (name === '') {
        return;
      }
      names.push(name);
    });
    return names;
  }

  function agentChatCommandQuery(value) {
    if (typeof value !== 'string') {
      return null;
    }
    var text = value.replace(/^\s+/, '');
    if (text.charAt(0) !== '/') {
      return null;
    }
    var query = text.slice(1);
    if (/\s/.test(query)) {
      return null;
    }
    return query;
  }

  function agentChatCommandSuggestions(commands, query) {
    if (!Array.isArray(commands)) {
      return [];
    }
    var prefix = typeof query === 'string' ? query.toLowerCase() : '';
    var matches = [];
    commands.forEach(function (name) {
      if (typeof name !== 'string' || name.trim() === '') {
        return;
      }
      if (name.toLowerCase().indexOf(prefix) === 0) {
        matches.push(name);
      }
    });
    return matches;
  }

  function agentChatCommandKeyAction(event, menuOpen, activeIndex, count) {
    if (!event || typeof event !== 'object') {
      return 'ignore';
    }
    if (event.isComposing || event.keyCode === 229) {
      return 'ignore';
    }
    if (event.key === 'Escape') {
      return 'close';
    }
    if (!menuOpen || !count || count <= 0) {
      return 'none';
    }
    if (event.ctrlKey || event.metaKey || event.altKey) {
      return 'none';
    }
    if (event.key === 'ArrowDown') {
      return 'next';
    }
    if (event.key === 'ArrowUp') {
      return 'prev';
    }
    if (event.shiftKey) {
      return 'none';
    }
    if (event.key === 'Enter' || event.key === 'Tab') {
      if (activeIndex >= 0 && activeIndex < count) {
        return 'select';
      }
      return 'none';
    }
    return 'none';
  }

  function agentChatCommandIndex(activeIndex, delta, count) {
    if (!count || count <= 0) {
      return -1;
    }
    if (activeIndex < 0) {
      return delta > 0 ? 0 : count - 1;
    }
    var next = activeIndex + delta;
    return (next % count + count) % count;
  }

  function agentChatCommandSelected(suggestions, activeIndex) {
    if (!Array.isArray(suggestions) || activeIndex < 0 || activeIndex >= suggestions.length) {
      return '';
    }
    return typeof suggestions[activeIndex] === 'string' ? suggestions[activeIndex] : '';
  }

  function agentChatCommandSelectionText(value, name) {
    if (typeof name !== 'string' || name === '') {
      return typeof value === 'string' ? value : '';
    }
    return '/' + name + ' ';
  }

  function agentChatModelPickerData(raw) {
    if (!isPlainObject(raw) || !Array.isArray(raw.models)) {
      return null;
    }
    var query = typeof raw.query === 'string' ? raw.query.trim() : '';
    var current = null;
    if (isPlainObject(raw.current)) {
      var currentProviderId = typeof raw.current.providerId === 'string' ? raw.current.providerId.trim() : '';
      var currentModelId = typeof raw.current.modelId === 'string' ? raw.current.modelId.trim() : '';
      if (currentProviderId !== '' && currentModelId !== '') {
        current = { providerId: currentProviderId, modelId: currentModelId };
      }
    }
    var models = [];
    raw.models.forEach(function (item) {
      if (!isPlainObject(item)) {
        return;
      }
      var providerId = typeof item.providerId === 'string' ? item.providerId.trim() : '';
      var modelId = typeof item.modelId === 'string' ? item.modelId.trim() : '';
      if (providerId === '' || modelId === '') {
        return;
      }
      var providerName = typeof item.providerName === 'string' ? item.providerName.trim() : '';
      var name = typeof item.name === 'string' ? item.name.trim() : '';
      models.push({
        providerId: providerId,
        providerName: providerName !== '' ? providerName : providerId,
        modelId: modelId,
        name: name !== '' ? name : modelId
      });
    });
    return { query: query, current: current, models: models };
  }

  function agentChatModelPickerFilter(models, query) {
    if (!Array.isArray(models)) {
      return [];
    }
    var needle = typeof query === 'string' ? query.trim().toLowerCase() : '';
    if (needle === '') {
      return models.slice();
    }
    return models.filter(function (model) {
      if (!isPlainObject(model)) {
        return false;
      }
      return [model.name, model.modelId, model.providerName, model.providerId].some(function (value) {
        return typeof value === 'string' && value.toLowerCase().indexOf(needle) !== -1;
      });
    });
  }

  function agentChatModelPickerGroups(models) {
    if (!Array.isArray(models)) {
      return [];
    }
    var groups = [];
    var last = null;
    models.forEach(function (model) {
      if (!isPlainObject(model)) {
        return;
      }
      var providerId = typeof model.providerId === 'string' ? model.providerId : '';
      if (providerId === '') {
        return;
      }
      if (!last || last.providerId !== providerId) {
        var providerName = typeof model.providerName === 'string' && model.providerName.trim() !== ''
          ? model.providerName
          : providerId;
        last = { providerId: providerId, providerName: providerName, models: [] };
        groups.push(last);
      }
      last.models.push(model);
    });
    return groups;
  }

  function agentChatModelPickerCurrent(model, current) {
    if (!isPlainObject(model) || !isPlainObject(current)) {
      return false;
    }
    var providerId = typeof model.providerId === 'string' ? model.providerId : '';
    var modelId = typeof model.modelId === 'string' ? model.modelId : '';
    var currentProviderId = typeof current.providerId === 'string' ? current.providerId : '';
    var currentModelId = typeof current.modelId === 'string' ? current.modelId : '';
    return providerId !== '' && modelId !== '' &&
      providerId === currentProviderId && modelId === currentModelId;
  }

  function agentChatModelPickerSelected(models, activeIndex) {
    if (!Array.isArray(models) || activeIndex < 0 || activeIndex >= models.length) {
      return null;
    }
    return isPlainObject(models[activeIndex]) ? models[activeIndex] : null;
  }

  function agentChatModelPickerKeyAction(event, pickerOpen, activeIndex, count) {
    if (!event || typeof event !== 'object') {
      return 'ignore';
    }
    if (event.isComposing || event.keyCode === 229) {
      return 'ignore';
    }
    if (event.key === 'Escape') {
      return pickerOpen ? 'cancel' : 'ignore';
    }
    if (!pickerOpen) {
      return 'ignore';
    }
    if (event.ctrlKey || event.metaKey || event.altKey) {
      return 'none';
    }
    if (event.key === 'ArrowDown') {
      return 'next';
    }
    if (event.key === 'ArrowUp') {
      return 'prev';
    }
    if (event.key === 'Enter') {
      if (event.shiftKey) {
        return 'none';
      }
      if (activeIndex >= 0 && activeIndex < count) {
        return 'select';
      }
      return 'none';
    }
    return 'none';
  }

  function agentChatModelPickerEscapeAction(event, picker, topmostDialogId) {
    if (!event || typeof event !== 'object' || event.key !== 'Escape' || event.defaultPrevented) {
      return 'ignore';
    }
    if (!isPlainObject(picker)) {
      return 'ignore';
    }
    var topmostId = typeof topmostDialogId === 'string' ? topmostDialogId : '';
    if (topmostId !== '' && topmostId !== 'agent-chat-dialog') {
      return 'ignore';
    }
    return picker.pending === true ? 'consume' : 'cancel';
  }

  function agentChatModelSwitchPayload(sessionId, model) {
    var id = typeof sessionId === 'string' ? sessionId.trim() : '';
    var providerId = isPlainObject(model) && typeof model.providerId === 'string' ? model.providerId.trim() : '';
    var modelId = isPlainObject(model) && typeof model.modelId === 'string' ? model.modelId.trim() : '';
    return { sessionId: id, providerId: providerId, modelId: modelId };
  }

  function agentChatModelSwitchErrorMessage(err) {
    return agentChatErrorView(err, AGENT_CHAT_MODEL_SWITCH_ERROR_FALLBACK).message;
  }

  function agentChatCompletionText(text) {
    return typeof text === 'string' ? text : '';
  }

  function agentChatNormalizeCompletionText(text) {
    return agentChatCompletionText(text)
      .toLowerCase()
      .replace(/[`*_~]/g, '');
  }

  function agentChatMessageCompletions(text) {
    var normalized = agentChatNormalizeCompletionText(text);
    if (normalized.trim() === '') {
      return [];
    }
    var completions = [];
    var seen = Object.create(null);
    function add(items) {
      items.forEach(function (item) {
        if (!seen[item]) {
          seen[item] = true;
          completions.push(item);
        }
      });
    }
    if (/\brun\b/.test(normalized) && /(?:^|[^\w/])\/compact\b/.test(normalized)) {
      add([AGENT_CHAT_COMPLETION_COMPACT, AGENT_CHAT_COMPLETION_COMPACT_AND_IMPL, AGENT_CHAT_COMPLETION_IMPL_WITHOUT_COMPACT]);
    }
    if (/\bconfirm\b[^\n]*\bspec\b/.test(normalized)) {
      add([AGENT_CHAT_COMPLETION_CONFIRM_SPEC]);
    }
    if (/\bhandover\b/.test(normalized) ||
      (/\b(?:approve|approval)\b/.test(normalized) && /\b(?:squash(?:es|ed|ing)?|merg(?:e|es|ed|ing))\b/.test(normalized))) {
      add([AGENT_CHAT_COMPLETION_MERGE]);
    }
    return completions;
  }

  function agentChatSuggestionAction(label) {
    if (typeof label === 'string' && Object.prototype.hasOwnProperty.call(AGENT_CHAT_SUGGESTION_ACTIONS, label)) {
      return AGENT_CHAT_SUGGESTION_ACTIONS[label];
    }
    return { steps: [label], textOnly: false, clearImagesOnSuccess: true };
  }

  function agentChatCompletionView(input) {
    var hidden = { visible: false, completions: [] };
    if (!input || typeof input !== 'object') {
      return hidden;
    }
    if (input.composerAvailable !== true) {
      return hidden;
    }
    if (input.composerEmpty !== true) {
      return hidden;
    }
    var idle = input.sessionStatus === AGENT_CHAT_SESSION_STATUS_IDLE;
    var detachedIdle = input.sessionDetached === true &&
      input.sessionStatus === AGENT_CHAT_SESSION_STATUS_EMPTY;
    if (!idle && !detachedIdle) {
      return hidden;
    }
    if (agentChatHasPendingQuestions(input.pendingForms) || agentChatHasPendingPermissions(input.pendingPermissions)) {
      return hidden;
    }
    var messages = Array.isArray(input.messages) ? input.messages : [];
    if (messages.length === 0) {
      return hidden;
    }
    var raw = messages[messages.length - 1];
    var newest = agentChatMessageView(raw);
    if (!newest || newest.role !== AGENT_CHAT_ROLE_ASSISTANT) {
      return hidden;
    }
    var settled = raw && Array.isArray(raw.settledForms) ? raw.settledForms : [];
    if (settled.length > 0) {
      return hidden;
    }
    var completions = agentChatMessageCompletions(newest.text);
    if (completions.length === 0) {
      return hidden;
    }
    return { visible: true, completions: completions };
  }

  function agentChatEventPayload(data) {
    var payload = data;
    if (typeof data === 'string') {
      try {
        payload = JSON.parse(data);
      } catch (e) {
        console.warn('Failed to parse agent-chat event data', e);
        return null;
      }
    }
    if (!payload || typeof payload !== 'object' || Array.isArray(payload)) {
      return null;
    }
    if (typeof payload.sessionId !== 'string') {
      return null;
    }
    var sessionId = payload.sessionId.trim();
    if (sessionId === '') {
      return null;
    }
    if (payload.type === AGENT_CHAT_EVENT_REFRESH) {
      if (payload.assistantMessageId !== undefined || payload.ordinal !== undefined || payload.delta !== undefined) {
        return null;
      }
      return { sessionId: sessionId, type: AGENT_CHAT_EVENT_REFRESH };
    }
    if (payload.type !== AGENT_CHAT_EVENT_DELTA) {
      return null;
    }
    if (typeof payload.assistantMessageId !== 'string' || payload.assistantMessageId.trim() === '') {
      return null;
    }
    var ordinal = payload.ordinal;
    if (typeof ordinal !== 'number' || !isFinite(ordinal) || ordinal < 0 || Math.floor(ordinal) !== ordinal) {
      return null;
    }
    if (typeof payload.delta !== 'string') {
      return null;
    }
    return {
      sessionId: sessionId,
      type: AGENT_CHAT_EVENT_DELTA,
      assistantMessageId: payload.assistantMessageId.trim(),
      ordinal: ordinal,
      delta: payload.delta
    };
  }

  function agentChatEventMatches(event, sessionId) {
    return !!(event && typeof event === 'object' && typeof sessionId === 'string' &&
      sessionId !== '' && event.sessionId === sessionId);
  }

  function agentChatEmptyLive() {
    return { order: [], messages: {} };
  }

  function agentChatCloneLive(live) {
    var source = live && typeof live === 'object' ? live : {};
    var order = [];
    var seen = Object.create(null);
    if (Array.isArray(source.order)) {
      source.order.forEach(function (id) {
        if (typeof id === 'string' && id !== '' && !seen[id]) {
          seen[id] = true;
          order.push(id);
        }
      });
    }
    var map = source.messages && typeof source.messages === 'object' ? source.messages : {};
    var messages = {};
    Object.keys(map).forEach(function (id) {
      var entry = map[id];
      var parts = {};
      if (entry && entry.parts && typeof entry.parts === 'object') {
        Object.keys(entry.parts).forEach(function (ordinal) {
          if (typeof entry.parts[ordinal] === 'string') {
            parts[ordinal] = entry.parts[ordinal];
          }
        });
      }
      messages[id] = { parts: parts };
      if (!seen[id]) {
        seen[id] = true;
        order.push(id);
      }
    });
    return { order: order, messages: messages };
  }

  function agentChatEntryText(entry) {
    if (!entry || !entry.parts || typeof entry.parts !== 'object') {
      return '';
    }
    var keys = Object.keys(entry.parts).filter(function (key) {
      return /^\d+$/.test(key);
    });
    keys.sort(function (a, b) {
      return parseInt(a, 10) - parseInt(b, 10);
    });
    var parts = [];
    keys.forEach(function (key) {
      var text = entry.parts[key];
      if (typeof text === 'string' && text !== '') {
        parts.push(text);
      }
    });
    return parts.join('\n\n');
  }

  function agentChatLiveEntries(live) {
    var source = live && typeof live === 'object' ? live : {};
    var order = Array.isArray(source.order) ? source.order : [];
    var map = source.messages && typeof source.messages === 'object' ? source.messages : {};
    var seen = Object.create(null);
    var entries = [];
    function add(id) {
      if (typeof id !== 'string' || id === '' || seen[id] || !Object.prototype.hasOwnProperty.call(map, id)) {
        return;
      }
      seen[id] = true;
      var entry = map[id];
      var text = agentChatEntryText(entry);
      if (text === '') {
        return;
      }
      var minOrdinal = null;
      Object.keys(entry && entry.parts && typeof entry.parts === 'object' ? entry.parts : {}).forEach(function (key) {
        if (!/^\d+$/.test(key)) {
          return;
        }
        var value = parseInt(key, 10);
        if (minOrdinal === null || value < minOrdinal) {
          minOrdinal = value;
        }
      });
      entries.push({ id: id, text: text, minOrdinal: minOrdinal === null ? 0 : minOrdinal });
    }
    order.forEach(add);
    Object.keys(map).forEach(add);
    return entries;
  }

  function agentChatApplyDelta(live, event) {
    var payload = agentChatEventPayload(event);
    if (!payload || payload.type !== AGENT_CHAT_EVENT_DELTA) {
      return live;
    }
    var next = agentChatCloneLive(live);
    var id = payload.assistantMessageId;
    if (!Object.prototype.hasOwnProperty.call(next.messages, id)) {
      next.order.push(id);
      next.messages[id] = { parts: {} };
    }
    var key = String(payload.ordinal);
    var previous = Object.prototype.hasOwnProperty.call(next.messages[id].parts, key)
      ? next.messages[id].parts[key]
      : '';
    next.messages[id].parts[key] = previous + payload.delta;
    return next;
  }

  function agentChatLiveMessages(live) {
    return agentChatLiveEntries(live).map(function (entry) {
      return { id: entry.id, role: AGENT_CHAT_ROLE_ASSISTANT, text: entry.text, createdAt: 0 };
    });
  }

  function agentChatPruneLive(live, messages) {
    var snapshot = Object.create(null);
    if (Array.isArray(messages)) {
      messages.forEach(function (message) {
        var view = agentChatMessageView(message);
        if (view && !Object.prototype.hasOwnProperty.call(snapshot, view.id)) {
          snapshot[view.id] = view.text;
        }
      });
    }
    var source = live && typeof live === 'object' ? live : {};
    var order = Array.isArray(source.order) ? source.order : [];
    var map = source.messages && typeof source.messages === 'object' ? source.messages : {};
    var result = agentChatEmptyLive();
    var seen = Object.create(null);
    order.forEach(function (id) {
      if (typeof id !== 'string' || id === '' || seen[id] || !Object.prototype.hasOwnProperty.call(map, id)) {
        return;
      }
      seen[id] = true;
      var entry = map[id];
      var text = agentChatEntryText(entry);
      if (text === '') {
        return;
      }
      if (Object.prototype.hasOwnProperty.call(snapshot, id) && snapshot[id].indexOf(text) !== -1) {
        return;
      }
      var parts = {};
      if (entry && entry.parts && typeof entry.parts === 'object') {
        Object.keys(entry.parts).forEach(function (key) {
          if (typeof entry.parts[key] === 'string') {
            parts[key] = entry.parts[key];
          }
        });
      }
      result.order.push(id);
      result.messages[id] = { parts: parts };
    });
    return result;
  }

  function agentChatTextOverlap(baseText, liveText) {
    var max = Math.min(baseText.length, liveText.length);
    for (var length = max; length > 0; length--) {
      if (baseText.slice(baseText.length - length) === liveText.slice(0, length)) {
        return length;
      }
    }
    return 0;
  }

  function agentChatClonePart(part) {
    if (!part || typeof part !== 'object') {
      return part;
    }
    var copy = {};
    Object.keys(part).forEach(function (key) {
      copy[key] = part[key];
    });
    if (isPlainObject(part.input)) {
      var input = {};
      Object.keys(part.input).forEach(function (key) {
        input[key] = part.input[key];
      });
      copy.input = input;
    }
    return copy;
  }

  function agentChatAppendTextPart(parts, text) {
    if (typeof text !== 'string' || text.trim() === '') {
      return;
    }
    parts.push({ type: AGENT_CHAT_PART_TYPE_TEXT, text: text });
  }

  function agentChatPartsWithText(parts, previousText, nextText) {
    var result = parts.map(agentChatClonePart);
    if (typeof nextText !== 'string' || typeof previousText !== 'string' || nextText.indexOf(previousText) !== 0) {
      return result;
    }
    var suffix = nextText.slice(previousText.length);
    if (suffix === '') {
      return result;
    }
    var last = result[result.length - 1];
    if (last && last.type === AGENT_CHAT_PART_TYPE_TEXT) {
      last.text = (typeof last.text === 'string' ? last.text : '') + suffix;
      return result;
    }
    agentChatAppendTextPart(result, suffix.indexOf('\n\n') === 0 ? suffix.slice(2) : suffix);
    return result;
  }

  function agentChatMessageWithText(message, text) {
    var copy = { id: message.id, role: message.role, text: text, createdAt: message.createdAt };
    if (Array.isArray(message.images) && message.images.length > 0) {
      copy.images = message.images.slice();
    }
    if (Array.isArray(message.localFiles) && message.localFiles.length > 0) {
      copy.localFiles = message.localFiles.slice();
    }
    if (Array.isArray(message.parts) && message.parts.length > 0) {
      copy.parts = agentChatPartsWithText(
        message.parts,
        typeof message.text === 'string' ? message.text : '',
        text
      );
    }
    return copy;
  }

  function agentChatMergeLiveMessages(messages, live) {
    var result = [];
    var indexById = Object.create(null);
    if (Array.isArray(messages)) {
      messages.forEach(function (message) {
        var view = agentChatMessageView(message);
        if (!view || indexById[view.id] !== undefined) {
          return;
        }
        indexById[view.id] = result.length;
        result.push(view);
      });
    }
    agentChatLiveEntries(live).forEach(function (entry) {
      var baseIndex = indexById[entry.id];
      if (baseIndex === undefined) {
        indexById[entry.id] = result.length;
        result.push({ id: entry.id, role: AGENT_CHAT_ROLE_ASSISTANT, text: entry.text, createdAt: 0 });
        return;
      }
      var base = result[baseIndex];
      var baseText = base.text;
      var liveText = entry.text;
      if (baseText === liveText || baseText.indexOf(liveText) !== -1) {
        return;
      }
      if (liveText.indexOf(baseText) !== -1) {
        result[baseIndex] = agentChatMessageWithText(base, liveText);
        return;
      }
      if (entry.minOrdinal === 0) {
        var overlap = agentChatTextOverlap(baseText, liveText);
        if (overlap > 0) {
          result[baseIndex] = agentChatMessageWithText(base, baseText + liveText.slice(overlap));
          return;
        }
        result[baseIndex] = agentChatMessageWithText(base, baseText + liveText);
        return;
      }
      result[baseIndex] = agentChatMessageWithText(base, baseText + '\n\n' + liveText);
    });
    return result;
  }

  function finiteNumber(value) {
    return typeof value === 'number' && isFinite(value) ? value : 0;
  }

  function agentChatLoadOlderDue(scrollTop, distance, nextCursor, loading) {
    return finiteNumber(scrollTop) <= finiteNumber(distance) &&
      typeof nextCursor === 'string' && nextCursor.trim() !== '' &&
      loading !== true;
  }

  function agentChatLoadOlderWaitMs(now, lastActivityAt, idleMs) {
    var last = finiteNumber(lastActivityAt);
    var idle = finiteNumber(idleMs);
    if (last <= 0 || idle <= 0) {
      return 0;
    }
    var remaining = idle - (finiteNumber(now) - last);
    return remaining > 0 ? remaining : 0;
  }

  function agentChatAtBottom(scrollTop, scrollHeight, clientHeight) {
    var top = finiteNumber(scrollTop);
    var height = finiteNumber(scrollHeight);
    var viewport = finiteNumber(clientHeight);
    return height > 0 && top + viewport >= height - 1;
  }

  function agentChatScrollAnchor(scrollTop, scrollHeight, clientHeight, messageId, messageOffset) {
    var top = finiteNumber(scrollTop);
    var height = finiteNumber(scrollHeight);
    var viewport = finiteNumber(clientHeight);
    return {
      atBottom: agentChatAtBottom(top, height, viewport),
      messageId: typeof messageId === 'string' ? messageId : '',
      offset: finiteNumber(messageOffset),
      scrollTop: top,
      scrollHeight: height
    };
  }

  function agentChatMaxScrollTop(scrollHeight, clientHeight) {
    var height = finiteNumber(scrollHeight);
    var viewport = finiteNumber(clientHeight);
    return height > viewport ? height - viewport : 0;
  }

  function agentChatQuestionStartScrollTop(questionTop, scrollHeight, clientHeight) {
    return Math.max(0, Math.min(finiteNumber(questionTop), agentChatMaxScrollTop(scrollHeight, clientHeight)));
  }

  function agentChatRestoredScrollTop(anchor, messageTop, nextScrollHeight, clientHeight) {
    if (!anchor || typeof anchor !== 'object') {
      return 0;
    }
    var height = finiteNumber(nextScrollHeight);
    var maxTop = agentChatMaxScrollTop(height, clientHeight);
    if (anchor.atBottom === true) {
      return maxTop;
    }
    var restored;
    if (typeof anchor.messageId === 'string' && anchor.messageId !== '' && typeof messageTop === 'number' && isFinite(messageTop)) {
      restored = messageTop - finiteNumber(anchor.offset);
    } else {
      restored = finiteNumber(anchor.scrollTop) + height - finiteNumber(anchor.scrollHeight);
    }
    if (restored < 0) {
      return 0;
    }
    if (restored > maxTop) {
      return maxTop;
    }
    return restored;
  }

  function agentChatPrevUserScrollTop(scrollTop, userMessageTops) {
    if (typeof scrollTop !== 'number' || !isFinite(scrollTop) || !Array.isArray(userMessageTops)) {
      return null;
    }
    var target = null;
    for (var i = 0; i < userMessageTops.length; i++) {
      var top = userMessageTops[i];
      if (typeof top !== 'number' || !isFinite(top)) {
        continue;
      }
      if (top < scrollTop - 1 && (target === null || top > target)) {
        target = top;
      }
    }
    return target;
  }

  function agentChatScrolledUpOneViewport(scrollTop, scrollHeight, clientHeight) {
    if (typeof scrollTop !== 'number' || !isFinite(scrollTop) ||
        typeof scrollHeight !== 'number' || !isFinite(scrollHeight) ||
        typeof clientHeight !== 'number' || !isFinite(clientHeight) || clientHeight <= 0) {
      return false;
    }
    return scrollHeight - clientHeight - scrollTop >= clientHeight;
  }

  function agentChatJumpPillState(atBottom, count) {
    if (atBottom !== false) {
      return { visible: false, count: 0, label: '' };
    }
    var newCount = Math.max(0, Math.floor(finiteNumber(count)));
    return {
      visible: true,
      count: newCount,
      label: newCount > 0 ? 'Jump to latest (' + newCount + ')' : 'Jump to latest'
    };
  }

  function agentChatUniqueIds(ids) {
    var result = [];
    var seen = Object.create(null);
    if (!Array.isArray(ids)) {
      return result;
    }
    ids.forEach(function (id) {
      if (typeof id !== 'string' || id.trim() === '' || seen[id]) {
        return;
      }
      seen[id] = true;
      result.push(id);
    });
    return result;
  }

  function agentChatReconcileJumpCount(seenIds, currentIds, atBottom, count) {
    var seen = agentChatUniqueIds(seenIds);
    var current = agentChatUniqueIds(currentIds);
    if (atBottom === true) {
      return { seenIds: current, count: 0 };
    }
    if (seen.length === 0) {
      return { seenIds: seen, count: current.length };
    }
    var known = Object.create(null);
    seen.forEach(function (id) {
      known[id] = true;
    });
    var anchor = -1;
    for (var i = 0; i < current.length; i++) {
      if (known[current[i]]) {
        anchor = i;
        break;
      }
    }
    if (anchor === -1) {
      return { seenIds: seen, count: Math.max(0, Math.floor(finiteNumber(count))) };
    }
    var added = 0;
    for (var j = anchor + 1; j < current.length; j++) {
      if (!known[current[j]]) {
        added += 1;
      }
    }
    return { seenIds: seen, count: added };
  }

  function agentChatButtonState(ticket, pending) {
    var deleted = !!(ticket && typeof ticket === 'object' && (ticket.deleted === true || ticket.restorable === true));
    var sessionId = ticket && typeof ticket === 'object' && typeof ticket.agentChatSessionId === 'string'
      ? ticket.agentChatSessionId.trim()
      : '';
    var visible = !deleted && sessionId !== '';
    return {
      visible: visible,
      disabled: !!pending || !visible
    };
  }

  function agentChatErrorView(err, fallbackMessage) {
    var code = err && typeof err === 'object' && typeof err.code === 'string' ? err.code : '';
    var message = err && typeof err === 'object' && typeof err.message === 'string' ? err.message : '';
    if (code === 'AGENT_SERVICE_UNAVAILABLE') {
      return {
        unavailable: true,
        retryVisible: true,
        message: 'OpenCode service is offline. Retry when the service is running.'
      };
    }
    if (code === 'AGENT_SESSION_NOT_FOUND') {
      return {
        unavailable: true,
        retryVisible: true,
        message: 'The opencode session is no longer available.'
      };
    }
    if (code === 'AGENT_SESSION_LOCATION_NOT_FOUND') {
      return {
        unavailable: true,
        retryVisible: true,
        message: message.trim() !== '' ? message : 'The session\'s working directory is no longer available.'
      };
    }
    if (code === 'AGENT_CHAT_NOT_FOUND') {
      return {
        unavailable: true,
        retryVisible: true,
        message: 'This Agent Chat is no longer available.'
      };
    }
    if (message.trim() !== '') {
      return { unavailable: true, retryVisible: true, message: message };
    }
    var fallback = typeof fallbackMessage === 'string' && fallbackMessage.trim() !== ''
      ? fallbackMessage
      : 'Failed to load Agent Chat.';
    return { unavailable: true, retryVisible: true, message: fallback };
  }

  function escapeMarkdownHtml(text) {
    return String(text)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function agentChatRenderSignature(value) {
    if (value === null) {
      return 'null';
    }
    var type = typeof value;
    if (type === 'string' || type === 'boolean') {
      return JSON.stringify(value);
    }
    if (type === 'number') {
      return isNaN(value) ? 'NaN' : String(value);
    }
    if (type === 'undefined') {
      return 'undefined';
    }
    if (type === 'function' || type === 'symbol' || type === 'bigint') {
      return type + ':' + String(value);
    }
    if (Array.isArray(value)) {
      return '[' + value.map(agentChatRenderSignature).join(',') + ']';
    }
    if (type !== 'object') {
      return 'null';
    }
    var keys = Object.keys(value).sort();
    return '{' + keys.map(function (key) {
      return JSON.stringify(key) + ':' + agentChatRenderSignature(value[key]);
    }).join(',') + '}';
  }

  function markdownHtml(text, markedLib, purifyLib, options) {
    var source = typeof text === 'string' ? text : '';
    if (!markedLib || typeof markedLib.parse !== 'function' || !purifyLib || typeof purifyLib.sanitize !== 'function') {
      return escapeMarkdownHtml(source);
    }
    var rendered = markedLib.parse(source);
    if (typeof rendered !== 'string') {
      rendered = rendered == null ? '' : String(rendered);
    }
    var sanitized = options && typeof options === 'object' && Object.keys(options).length > 0
      ? purifyLib.sanitize(rendered, options)
      : purifyLib.sanitize(rendered);
    return typeof sanitized === 'string' ? sanitized : '';
  }

  function isPlainObject(value) {
    return !!value && typeof value === 'object' && !Array.isArray(value);
  }

  function formFiniteNumber(value) {
    return typeof value === 'number' && isFinite(value) ? value : null;
  }

  function normalizeFormOptions(raw) {
    if (!Array.isArray(raw)) {
      return [];
    }
    var options = [];
    raw.forEach(function (option) {
      if (!isPlainObject(option) || typeof option.value !== 'string') {
        return;
      }
      options.push({
        value: option.value,
        label: typeof option.label === 'string' && option.label !== '' ? option.label : option.value,
        description: typeof option.description === 'string' ? option.description : ''
      });
    });
    return options;
  }

  function normalizeFormWhen(raw) {
    if (!Array.isArray(raw)) {
      return [];
    }
    var conditions = [];
    raw.forEach(function (condition) {
      if (!isPlainObject(condition) || typeof condition.key !== 'string' || condition.key === '') {
        return;
      }
      if (condition.op !== 'eq' && condition.op !== 'neq') {
        return;
      }
      var value = condition.value;
      if (typeof value !== 'string' && typeof value !== 'number' && typeof value !== 'boolean') {
        return;
      }
      conditions.push({ key: condition.key, op: condition.op, value: value });
    });
    return conditions;
  }

  function normalizeFormDefault(raw, type) {
    if (type === FORM_FIELD_TYPE_STRING) {
      return typeof raw === 'string' ? raw : '';
    }
    if (type === FORM_FIELD_TYPE_NUMBER || type === FORM_FIELD_TYPE_INTEGER) {
      return typeof raw === 'number' && isFinite(raw) ? raw : '';
    }
    if (type === FORM_FIELD_TYPE_BOOLEAN) {
      return typeof raw === 'boolean' ? raw : false;
    }
    if (type === FORM_FIELD_TYPE_MULTISELECT) {
      if (!Array.isArray(raw)) {
        return [];
      }
      return raw.filter(function (item) {
        return typeof item === 'string';
      });
    }
    return '';
  }

  function normalizeFormField(raw) {
    if (!isPlainObject(raw) || typeof raw.key !== 'string' || raw.key.trim() === '') {
      return null;
    }
    var type = typeof raw.type === 'string' ? raw.type : FORM_FIELD_TYPE_STRING;
    return {
      key: raw.key,
      type: type,
      title: typeof raw.title === 'string' && raw.title !== '' ? raw.title : raw.key,
      description: typeof raw.description === 'string' ? raw.description : '',
      required: raw.required === true,
      hidden: raw.hidden === true,
      when: normalizeFormWhen(raw.when),
      options: normalizeFormOptions(raw.options),
      custom: raw.custom === true,
      format: typeof raw.format === 'string' ? raw.format : '',
      placeholder: typeof raw.placeholder === 'string' ? raw.placeholder : '',
      pattern: typeof raw.pattern === 'string' ? raw.pattern : '',
      minLength: formFiniteNumber(raw.minLength),
      maxLength: formFiniteNumber(raw.maxLength),
      minimum: formFiniteNumber(raw.minimum),
      maximum: formFiniteNumber(raw.maximum),
      minItems: formFiniteNumber(raw.minItems),
      maxItems: formFiniteNumber(raw.maxItems),
      url: typeof raw.url === 'string' ? raw.url : '',
      default: normalizeFormDefault(raw.default, type)
    };
  }

  function agentChatFormView(form) {
    if (!isPlainObject(form) || typeof form.id !== 'string' || form.id.trim() === '') {
      return null;
    }
    if (typeof form.sessionId !== 'string' || form.sessionId.trim() === '') {
      return null;
    }
    var fields = [];
    if (Array.isArray(form.fields)) {
      form.fields.forEach(function (raw) {
        var field = normalizeFormField(raw);
        if (field) {
          fields.push(field);
        }
      });
    }
    return {
      id: form.id,
      sessionId: form.sessionId,
      title: typeof form.title === 'string' ? form.title : '',
      description: typeof form.description === 'string' ? form.description : '',
      fields: fields
    };
  }

  function formFieldDefaultCopy(field) {
    if (Array.isArray(field.default)) {
      return field.default.slice();
    }
    return field.default;
  }

  function agentChatFormDefaultValues(form) {
    var view = agentChatFormView(form);
    if (!view) {
      return {};
    }
    var values = {};
    view.fields.forEach(function (field) {
      if (field.hidden || field.type === FORM_FIELD_TYPE_EXTERNAL) {
        return;
      }
      values[field.key] = formFieldDefaultCopy(field);
    });
    return values;
  }

  function agentChatFormHasValue(value) {
    if (value === undefined || value === null) {
      return false;
    }
    if (typeof value === 'string') {
      return value.trim() !== '';
    }
    if (Array.isArray(value)) {
      return value.length > 0;
    }
    if (typeof value === 'number') {
      return isFinite(value);
    }
    if (typeof value === 'boolean') {
      return true;
    }
    return false;
  }

  function formScalarEquals(current, expected) {
    if (current === expected) {
      return true;
    }
    if (typeof current === 'boolean' || typeof expected === 'boolean') {
      return false;
    }
    if (typeof current === 'number' || typeof expected === 'number') {
      var left = typeof current === 'number' ? current : (typeof current === 'string' && current.trim() !== '' ? Number(current) : NaN);
      var right = typeof expected === 'number' ? expected : (typeof expected === 'string' && expected.trim() !== '' ? Number(expected) : NaN);
      return isFinite(left) && isFinite(right) && left === right;
    }
    return false;
  }

  function formValuesEqual(current, expected) {
    if (Array.isArray(current)) {
      return current.some(function (item) {
        return formScalarEquals(item, expected);
      });
    }
    return formScalarEquals(current, expected);
  }

  function formFieldRawValue(field, values) {
    if (isPlainObject(values) && Object.prototype.hasOwnProperty.call(values, field.key)) {
      return values[field.key];
    }
    return field.default;
  }

  function formResolvedValue(field, values) {
    var raw = formFieldRawValue(field, values);
    if (field.type === FORM_FIELD_TYPE_STRING) {
      if (typeof raw === 'string') {
        return raw;
      }
      if (raw === undefined || raw === null) {
        return '';
      }
      if (typeof raw === 'number' || typeof raw === 'boolean') {
        return String(raw);
      }
      return '';
    }
    if (field.type === FORM_FIELD_TYPE_NUMBER || field.type === FORM_FIELD_TYPE_INTEGER) {
      if (typeof raw === 'number') {
        return raw;
      }
      if (typeof raw === 'string') {
        var trimmed = raw.trim();
        return trimmed === '' ? '' : Number(trimmed);
      }
      if (raw === undefined || raw === null || raw === '') {
        return '';
      }
      return Number(String(raw));
    }
    if (field.type === FORM_FIELD_TYPE_BOOLEAN) {
      return raw === true || raw === 'true' || raw === 1 || raw === '1';
    }
    if (field.type === FORM_FIELD_TYPE_MULTISELECT) {
      if (Array.isArray(raw)) {
        var list = [];
        raw.forEach(function (item) {
          if (typeof item === 'string' && item.trim() !== '' && list.indexOf(item) === -1) {
            list.push(item);
          }
        });
        return list;
      }
      if (typeof raw === 'string' && raw.trim() !== '') {
        return [raw.trim()];
      }
      return [];
    }
    return raw;
  }

  function formResolvedValues(view, values) {
    var resolved = {};
    view.fields.forEach(function (field) {
      resolved[field.key] = formResolvedValue(field, values);
    });
    return resolved;
  }

  function formFieldActive(fieldsByKey, field, resolved, visiting) {
    if (!field || field.hidden) {
      return false;
    }
    if (visiting && visiting[field.key]) {
      return false;
    }
    if (!field.when || field.when.length === 0) {
      return true;
    }
    var nextVisiting = {};
    if (visiting) {
      Object.keys(visiting).forEach(function (key) {
        nextVisiting[key] = true;
      });
    }
    nextVisiting[field.key] = true;
    for (var i = 0; i < field.when.length; i++) {
      var condition = field.when[i];
      var reference = fieldsByKey[condition.key];
      if (!reference || reference.hidden || reference.type === FORM_FIELD_TYPE_EXTERNAL) {
        return false;
      }
      if (!formFieldActive(fieldsByKey, reference, resolved, nextVisiting)) {
        return false;
      }
      var current = resolved[reference.key];
      if (!agentChatFormHasValue(current)) {
        return false;
      }
      var equals = formValuesEqual(current, condition.value);
      if (condition.op === 'eq' ? !equals : equals) {
        return false;
      }
    }
    return true;
  }

  function formFieldsByKey(view) {
    var fieldsByKey = {};
    view.fields.forEach(function (field) {
      fieldsByKey[field.key] = field;
    });
    return fieldsByKey;
  }

  function agentChatFormActiveFields(form, values) {
    var view = agentChatFormView(form);
    if (!view) {
      return [];
    }
    var fieldsByKey = formFieldsByKey(view);
    var resolved = formResolvedValues(view, values);
    var active = [];
    view.fields.forEach(function (field) {
      if (formFieldActive(fieldsByKey, field, resolved, null)) {
        active.push(field);
      }
    });
    return active;
  }

  function agentChatFormPager(form, values, index) {
    var active = agentChatFormActiveFields(form, values);
    var total = active.length;
    var requested = typeof index === 'number' && isFinite(index) ? Math.floor(index) : 0;
    var currentIndex = total > 0 ? Math.max(0, Math.min(total - 1, requested)) : 0;
    return {
      fields: active,
      index: currentIndex,
      current: total > 0 ? currentIndex + 1 : 0,
      total: total,
      prevEnabled: currentIndex > 0,
      nextEnabled: currentIndex < total - 1,
      actionsVisible: total === 0 || currentIndex === total - 1
    };
  }

  function agentChatFormAdvanceIndex(form, values, index) {
    var pager = agentChatFormPager(form, values, index);
    return pager.nextEnabled ? pager.index + 1 : pager.index;
  }

  function agentChatFormOtherValueKeyAction(event, value) {
    if (!event || typeof event !== 'object') {
      return 'ignore';
    }
    if (event.isComposing || event.keyCode === 229) {
      return 'ignore';
    }
    if (event.key !== 'Enter' || event.shiftKey || event.ctrlKey || event.metaKey || event.altKey) {
      return 'ignore';
    }
    if (typeof value !== 'string' || value.trim() === '') {
      return 'ignore';
    }
    return 'advance';
  }

  function agentChatFormErrorTargetIndex(form, values, errors, index) {
    var unchanged = typeof index === 'number' && isFinite(index) ? Math.floor(index) : 0;
    var keys = {};
    if (Array.isArray(errors)) {
      errors.forEach(function (entry) {
        if (isPlainObject(entry) && typeof entry.key === 'string' && entry.key !== '') {
          keys[entry.key] = true;
        }
      });
    }
    var active = agentChatFormActiveFields(form, values);
    for (var i = 0; i < active.length; i++) {
      if (active[i].type !== FORM_FIELD_TYPE_EXTERNAL && keys[active[i].key]) {
        return i;
      }
    }
    return unchanged;
  }

  function agentChatFormFieldActive(form, fieldKey, values) {
    var view = agentChatFormView(form);
    if (!view) {
      return false;
    }
    var fieldsByKey = formFieldsByKey(view);
    var field = fieldsByKey[fieldKey];
    if (!field) {
      return false;
    }
    return formFieldActive(fieldsByKey, field, formResolvedValues(view, values), null);
  }

  function formValidUri(value) {
    try {
      var parsed = new URL(value);
      return !!parsed.protocol;
    } catch (e) {
      console.warn('Failed to parse form URI value ' + value, e);
      return /^[a-z][a-z0-9+.-]*:\S+$/i.test(value);
    }
  }

  function formValidDate(value) {
    var match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);
    if (!match) {
      return false;
    }
    var year = parseInt(match[1], 10);
    var month = parseInt(match[2], 10);
    var day = parseInt(match[3], 10);
    if (month < 1 || month > 12 || day < 1 || day > 31) {
      return false;
    }
    var date = new Date(Date.UTC(year, month - 1, day));
    return date.getUTCFullYear() === year && date.getUTCMonth() === month - 1 && date.getUTCDate() === day;
  }

  function formValidDateTime(value) {
    return /^\d{4}-\d{2}-\d{2}[Tt ]\d{2}:\d{2}/.test(value) && !isNaN(Date.parse(value));
  }

  function formFormatError(format, value) {
    if (format === FORM_FIELD_FORMAT_EMAIL) {
      return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value) ? '' : 'Enter a valid email address';
    }
    if (format === FORM_FIELD_FORMAT_URI) {
      return formValidUri(value) ? '' : 'Enter a valid URL';
    }
    if (format === FORM_FIELD_FORMAT_DATE) {
      return formValidDate(value) ? '' : 'Enter a valid date';
    }
    if (format === FORM_FIELD_FORMAT_DATE_TIME) {
      return formValidDateTime(value) ? '' : 'Enter a valid date and time';
    }
    return '';
  }

  function validateFormStringField(field, value) {
    if (field.options.length > 0 && !field.custom) {
      var allowed = field.options.some(function (option) {
        return option.value === value;
      });
      if (!allowed) {
        return 'Select a valid option';
      }
    }
    if (field.minLength !== null && value.length < field.minLength) {
      return 'Must be at least ' + field.minLength + ' characters';
    }
    if (field.maxLength !== null && value.length > field.maxLength) {
      return 'Must be at most ' + field.maxLength + ' characters';
    }
    if (field.pattern !== '') {
      try {
        if (!new RegExp(field.pattern).test(value)) {
          return 'Invalid format';
        }
      } catch (e) {
        console.warn('Failed to compile pattern for form field ' + field.key + ': ' + field.pattern, e);
        return '';
      }
    }
    return formFormatError(field.format, value);
  }

  function agentChatFormBuildAnswer(form, values) {
    var view = agentChatFormView(form);
    if (!view) {
      return { ok: false, answer: {}, errors: [] };
    }
    var fieldsByKey = formFieldsByKey(view);
    var resolved = formResolvedValues(view, values);
    var answer = {};
    var errors = [];
    view.fields.forEach(function (field) {
      if (field.hidden || field.type === FORM_FIELD_TYPE_EXTERNAL) {
        return;
      }
      if (!formFieldActive(fieldsByKey, field, resolved, null)) {
        return;
      }
      if (field.type === FORM_FIELD_TYPE_BOOLEAN) {
        answer[field.key] = formResolvedValue(field, values) === true;
        return;
      }
      if (field.type === FORM_FIELD_TYPE_NUMBER || field.type === FORM_FIELD_TYPE_INTEGER) {
        var raw = formFieldRawValue(field, values);
        var trimmed = typeof raw === 'string' ? raw.trim() : raw;
        if (trimmed === '' || trimmed === undefined || trimmed === null) {
          if (field.required) {
            errors.push({ key: field.key, message: 'This field is required' });
          }
          return;
        }
        var number = typeof trimmed === 'number' ? trimmed : Number(trimmed);
        if (!isFinite(number)) {
          errors.push({ key: field.key, message: field.type === FORM_FIELD_TYPE_INTEGER ? 'Enter a whole number' : 'Enter a valid number' });
          return;
        }
        if (field.type === FORM_FIELD_TYPE_INTEGER && Math.floor(number) !== number) {
          errors.push({ key: field.key, message: 'Enter a whole number' });
          return;
        }
        if (field.minimum !== null && number < field.minimum) {
          errors.push({ key: field.key, message: 'Must be at least ' + field.minimum });
          return;
        }
        if (field.maximum !== null && number > field.maximum) {
          errors.push({ key: field.key, message: 'Must be at most ' + field.maximum });
          return;
        }
        answer[field.key] = number;
        return;
      }
      if (field.type === FORM_FIELD_TYPE_MULTISELECT) {
        var selected = formResolvedValue(field, values);
        if (selected.length === 0) {
          if (field.required) {
            errors.push({ key: field.key, message: 'Select at least one option' });
          }
          return;
        }
        if (field.options.length > 0 && !field.custom) {
          var valid = selected.every(function (item) {
            return field.options.some(function (option) {
              return option.value === item;
            });
          });
          if (!valid) {
            errors.push({ key: field.key, message: 'Select valid options' });
            return;
          }
        }
        if (field.minItems !== null && selected.length < field.minItems) {
          errors.push({ key: field.key, message: 'Select at least ' + field.minItems + ' options' });
          return;
        }
        if (field.maxItems !== null && selected.length > field.maxItems) {
          errors.push({ key: field.key, message: 'Select at most ' + field.maxItems + ' options' });
          return;
        }
        answer[field.key] = selected;
        return;
      }
      var text = formResolvedValue(field, values);
      if (typeof text !== 'string') {
        text = text === undefined || text === null ? '' : String(text);
      }
      if (text.trim() === '') {
        if (field.required) {
          errors.push({ key: field.key, message: 'This field is required' });
        }
        return;
      }
      var message = validateFormStringField(field, text);
      if (message) {
        errors.push({ key: field.key, message: message });
        return;
      }
      answer[field.key] = text;
    });
    return { ok: errors.length === 0, answer: answer, errors: errors };
  }

  function agentChatFormSafeUrl(url) {
    if (typeof url !== 'string') {
      return '';
    }
    var trimmed = url.trim();
    if (trimmed === '' || /[\s\u0000-\u001f]/.test(trimmed) || !/^https?:\/\//i.test(trimmed)) {
      return '';
    }
    try {
      var parsed = new URL(trimmed);
      if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
        return '';
      }
      return trimmed;
    } catch (e) {
      console.warn('Failed to parse Agent Chat form URL ' + trimmed, e);
      return '';
    }
  }

  function agentChatMappedErrorMessage(err, fallbackMessage) {
    var code = err && typeof err === 'object' && typeof err.code === 'string' ? err.code : '';
    if (Object.prototype.hasOwnProperty.call(AGENT_CHAT_ERROR_MESSAGES, code)) {
      return AGENT_CHAT_ERROR_MESSAGES[code];
    }
    if (err && typeof err === 'object' && typeof err.message === 'string' && err.message.trim() !== '') {
      return err.message;
    }
    return fallbackMessage;
  }

  function agentChatFormErrorMessage(err) {
    return agentChatMappedErrorMessage(err, 'Failed to submit the form.');
  }

  function agentChatNonEmptyStringList(list) {
    var result = [];
    if (Array.isArray(list)) {
      list.forEach(function (item) {
        if (typeof item === 'string' && item.trim() !== '') {
          result.push(item);
        }
      });
    }
    return result;
  }

  function agentChatPermissionView(raw) {
    if (!isPlainObject(raw)) {
      return null;
    }
    var id = typeof raw.id === 'string' ? raw.id.trim() : '';
    var sessionId = typeof raw.sessionId === 'string' ? raw.sessionId.trim() : '';
    return {
      id: id,
      sessionId: sessionId,
      action: typeof raw.action === 'string' ? raw.action : '',
      resources: agentChatNonEmptyStringList(raw.resources),
      save: agentChatNonEmptyStringList(raw.save),
      metadata: isPlainObject(raw.metadata) ? raw.metadata : null,
      source: isPlainObject(raw.source) ? raw.source : null,
      message: typeof raw.message === 'string' ? raw.message : ''
    };
  }

  function agentChatPermissionList(permissions) {
    var result = [];
    if (Array.isArray(permissions)) {
      permissions.forEach(function (raw) {
        var view = agentChatPermissionView(raw);
        if (view) {
          result.push(view);
        }
      });
    }
    return result;
  }

  function agentChatPermissionPager(permissions, activeId, index) {
    var list = agentChatPermissionList(permissions);
    var total = list.length;
    var requested = typeof index === 'number' && isFinite(index) ? Math.floor(index) : 0;
    var requestedId = typeof activeId === 'string' ? activeId.trim() : '';
    var currentIndex = 0;
    if (total > 0) {
      var found = -1;
      if (requestedId !== '') {
        for (var i = 0; i < list.length; i++) {
          if (list[i].id === requestedId) {
            found = i;
            break;
          }
        }
      }
      if (found >= 0) {
        currentIndex = found;
      } else {
        currentIndex = Math.max(0, Math.min(total - 1, requested));
      }
    }
    var active = total > 0 ? list[currentIndex] : null;
    return {
      permissions: list,
      active: active,
      activeId: active ? active.id : '',
      index: currentIndex,
      current: total > 0 ? currentIndex + 1 : 0,
      total: total,
      prevEnabled: currentIndex > 0,
      nextEnabled: currentIndex < total - 1
    };
  }

  function agentChatPermissionCardView(raw, pendingDecision) {
    var view = agentChatPermissionView(raw);
    if (!view) {
      return null;
    }
    var metadata = view.metadata || {};
    var command = typeof metadata.command === 'string' && metadata.command.trim() !== '' ? metadata.command : '';
    var description = typeof metadata.description === 'string' && metadata.description.trim() !== '' ? metadata.description : '';
    var pendingDecisionValue = typeof pendingDecision === 'string' ? pendingDecision.trim() : '';
    var pending = pendingDecisionValue !== '' || pendingDecision === true;
    return {
      id: view.id,
      sessionId: view.sessionId,
      title: view.message.trim() !== '' ? view.message : view.action,
      action: view.action,
      resources: view.resources.slice(),
      command: command,
      description: description,
      pending: pending,
      pendingDecision: pendingDecisionValue,
      actions: AGENT_CHAT_PERMISSION_ACTIONS.map(function (action) {
        return {
          decision: action.decision,
          label: action.label,
          pendingLabel: action.pendingLabel,
          className: action.className
        };
      })
    };
  }

  function agentChatPermissionReplyPayload(sessionId, requestId, decision) {
    return {
      sessionId: typeof sessionId === 'string' ? sessionId.trim() : '',
      requestId: typeof requestId === 'string' ? requestId.trim() : '',
      decision: typeof decision === 'string' ? decision.trim() : ''
    };
  }

  function agentChatPermissionErrorMessage(err) {
    return agentChatMappedErrorMessage(err, 'Failed to reply to the permission request.');
  }

  function agentChatPermissionReplyOutcome(sessionId, requestId, decision, result, err) {
    var sid = typeof sessionId === 'string' ? sessionId.trim() : '';
    var rid = typeof requestId === 'string' ? requestId.trim() : '';
    var dec = typeof decision === 'string' ? decision.trim() : '';
    if (err) {
      var code = err && typeof err === 'object' && typeof err.code === 'string' ? err.code : '';
      return {
        ok: false,
        notFound: code === 'AGENT_PERMISSION_NOT_FOUND',
        sessionId: sid,
        requestId: rid,
        decision: dec,
        pendingPermissions: [],
        error: agentChatPermissionErrorMessage(err)
      };
    }
    var data = result && typeof result === 'object' ? result : {};
    var responseSessionId = typeof data.sessionId === 'string' ? data.sessionId.trim() : '';
    var responseRequestId = typeof data.requestId === 'string' ? data.requestId.trim() : '';
    return {
      ok: true,
      notFound: false,
      sessionId: responseSessionId !== '' ? responseSessionId : sid,
      requestId: responseRequestId !== '' ? responseRequestId : rid,
      decision: dec,
      pendingPermissions: Array.isArray(data.pendingPermissions) ? data.pendingPermissions.slice() : [],
      error: ''
    };
  }

  function spawnRequestAction(ticket, pending) {
    if (pending || !ticket || !spawnControlVisible(ticket.status, ticket.restorable, ticket.agentAttachment)) {
      return 'ignore';
    }
    return 'spawn';
  }

  function spawnPayload(ticketIds) {
    return {
      ticketIds: Array.isArray(ticketIds) ? ticketIds.slice() : [],
      agent: SPAWN_DEFAULT_AGENT
    };
  }

  function spawnHomeKey(home) {
    return typeof home === 'string' ? home.trim().toLowerCase() : '';
  }

  function spawnSelectionEntry(ticket) {
    if (!ticket || typeof ticket.id !== 'string' || ticket.id === '') {
      return null;
    }
    return {
      id: ticket.id,
      home: typeof ticket.home === 'string' ? ticket.home : '',
      status: typeof ticket.status === 'string' ? ticket.status : '',
      restorable: !!ticket.restorable,
      agentAttachment: hasAgentAttachment(ticket.agentAttachment) ? ticket.agentAttachment : null
    };
  }

  function spawnSelectionList(selection) {
    return Array.isArray(selection) ? selection : [];
  }

  function spawnSelectionAdd(selection, ticket) {
    var entries = spawnSelectionList(selection);
    var entry = spawnSelectionEntry(ticket);
    if (!entry || !spawnControlVisible(entry.status, entry.restorable, entry.agentAttachment)) {
      return entries.slice();
    }
    var exists = entries.some(function (item) {
      return item && item.id === entry.id;
    });
    if (exists) {
      return entries.slice();
    }
    return entries.concat([entry]);
  }

  function spawnSelectionRemove(selection, ticketId) {
    var entries = spawnSelectionList(selection);
    return entries.filter(function (item) {
      return item && item.id !== ticketId;
    });
  }

  function claimUniqueSpawnEntry(entry, seen) {
    if (!entry || typeof entry.id !== 'string' || entry.id === '' || seen[entry.id]) {
      return false;
    }
    seen[entry.id] = true;
    return true;
  }

  function reconcileSpawnSelection(selection, tickets) {
    var entries = spawnSelectionList(selection);
    var list = Array.isArray(tickets) ? tickets : [];
    var byId = Object.create(null);
    list.forEach(function (ticket) {
      if (ticket && typeof ticket.id === 'string' && !byId[ticket.id]) {
        byId[ticket.id] = ticket;
      }
    });
    var seen = Object.create(null);
    var kept = [];
    entries.forEach(function (entry) {
      if (!claimUniqueSpawnEntry(entry, seen)) {
        return;
      }
      var match = byId[entry.id];
      if (!match) {
        kept.push(entry);
        return;
      }
      if (!spawnControlVisible(match.status, match.restorable, match.agentAttachment)) {
        return;
      }
      var refreshed = spawnSelectionEntry(match);
      if (refreshed) {
        kept.push(refreshed);
      }
    });
    return kept;
  }

  function selectedSpawnEntries(selection) {
    var entries = spawnSelectionList(selection);
    var seen = Object.create(null);
    var list = [];
    entries.forEach(function (entry) {
      if (!claimUniqueSpawnEntry(entry, seen)) {
        return;
      }
      if (!spawnControlVisible(entry.status, entry.restorable, entry.agentAttachment)) {
        return;
      }
      list.push(entry);
    });
    return list;
  }

  function spawnRowSelection(ticket, selection) {
    if (!ticket || !spawnControlVisible(ticket.status, ticket.restorable, ticket.agentAttachment)) {
      return { visible: false, checked: false, disabled: false };
    }
    var entries = spawnSelectionList(selection);
    var checked = entries.some(function (entry) {
      return entry && entry.id === ticket.id;
    });
    return { visible: true, checked: checked, disabled: false };
  }

  function spawnGroups(selection) {
    var entries = selectedSpawnEntries(selection);
    var groups = Object.create(null);
    var order = [];
    entries.forEach(function (entry) {
      var key = spawnHomeKey(entry.home);
      if (!Object.prototype.hasOwnProperty.call(groups, key)) {
        groups[key] = [];
        order.push(key);
      }
      groups[key].push(entry.id);
    });
    return order.map(function (key) {
      return groups[key];
    });
  }

  function spawnBulkState(selection) {
    var groups = spawnGroups(selection);
    var n = 0;
    groups.forEach(function (group) {
      n += group.length;
    });
    return {
      visible: n > 0,
      spawnLabel: n > 0 ? 'Spawn' : '',
      batchVisible: n > 1,
      batchLabel: n > 1 ? 'Spawn Batch (' + groups.length + ')' : '',
      batchShortLabel: n > 1 ? 'Batch (' + groups.length + ')' : '',
      eachVisible: n > 0,
      eachLabel: n > 0 ? 'Spawn Each (' + n + ')' : '',
      eachShortLabel: n > 0 ? 'Each (' + n + ')' : ''
    };
  }

  function spawnBatchRequests(selection) {
    return spawnGroups(selection).map(function (ids) {
      return spawnPayload(ids);
    });
  }

  function spawnEachRequests(selection) {
    return selectedSpawnEntries(selection).map(function (entry) {
      return spawnPayload([entry.id]);
    });
  }

  async function runSpawnRequests(requests, send) {
    var list = Array.isArray(requests) ? requests : [];
    var i;
    for (i = 0; i < list.length; i++) {
      try {
        await send(list[i]);
      } catch (err) {
        return { ok: false, error: err };
      }
    }
    return { ok: true, error: null };
  }

  function recurrencePreset(value) {
    var preset = typeof value === 'string' ? value.trim() : '';
    for (var i = 0; i < RECURRENCE_OPTIONS.length; i++) {
      if (RECURRENCE_OPTIONS[i].value === preset && preset !== '') {
        return preset;
      }
    }
    return '';
  }

  function recurrencePresetLabel(value) {
    var preset = recurrencePreset(value);
    for (var i = 0; i < RECURRENCE_OPTIONS.length; i++) {
      if (RECURRENCE_OPTIONS[i].value === preset) {
        return RECURRENCE_OPTIONS[i].label;
      }
    }
    return RECURRENCE_OPTIONS[0].label;
  }

  function recurrenceForcesDraft(value) {
    return recurrencePreset(value) !== '';
  }

  function recurrenceWeekday(value) {
    var n = typeof value === 'number' ? value : Number(value);
    if (!isFinite(n) || Math.floor(n) !== n || n < 1 || n > 7) {
      return 0;
    }
    return n;
  }

  function recurrenceWeekdayLabel(value) {
    var weekday = recurrenceWeekday(value);
    for (var i = 0; i < RECURRENCE_WEEKDAYS.length; i++) {
      if (RECURRENCE_WEEKDAYS[i].value === weekday) {
        return RECURRENCE_WEEKDAYS[i].label;
      }
    }
    return '';
  }

  function recurrenceMonthDay(value) {
    var n = typeof value === 'number' ? value : Number(value);
    if (!isFinite(n) || Math.floor(n) !== n || n < 1 || n > 31) {
      return 0;
    }
    return n;
  }

  function recurrenceTime(value) {
    var text = typeof value === 'string' ? value.trim() : '';
    var match = /^(\d{2}):(\d{2})$/.exec(text);
    if (!match) {
      return '';
    }
    var hours = Number(match[1]);
    var minutes = Number(match[2]);
    if (hours > 23 || minutes > 59) {
      return '';
    }
    return match[1] + ':' + match[2];
  }

  function recurrenceTimeMinutes(value) {
    var time = recurrenceTime(value);
    if (time === '') {
      return -1;
    }
    return Number(time.slice(0, 2)) * 60 + Number(time.slice(3, 5));
  }

  function recurrenceMillis(value) {
    var n = typeof value === 'number' ? value : Number(value);
    if (!isFinite(n) || n <= 0) {
      return 0;
    }
    return Math.floor(n);
  }

  function recurrenceLocalTime(ms) {
    if (ms <= 0) {
      return '';
    }
    var date = new Date(ms);
    if (isNaN(date.getTime())) {
      return '';
    }
    return pad2(date.getHours()) + ':' + pad2(date.getMinutes());
  }

  function recurrenceLocalDate(ms) {
    if (ms <= 0) {
      return null;
    }
    var date = new Date(ms);
    return isNaN(date.getTime()) ? null : date;
  }

  function recurrenceData(source) {
    var s = source && typeof source === 'object' ? source : {};
    var preset = recurrencePreset(s.recurrence);
    if (preset === '') {
      return {
        recurrence: '',
        recurrenceWeekday: 0,
        recurrenceMonthDay: 0,
        recurrenceStartTime: '',
        recurrenceEndTime: '',
        recurrenceWindowStart: 0,
        recurrenceWindowEnd: 0
      };
    }
    var windowStart = recurrenceMillis(s.recurrenceWindowStart);
    var windowEnd = recurrenceMillis(s.recurrenceWindowEnd);
    var start = recurrenceTime(s.recurrenceStartTime);
    var end = recurrenceTime(s.recurrenceEndTime);
    var weekday = preset === 'weekly' ? recurrenceWeekday(s.recurrenceWeekday) : 0;
    var monthDay = preset === 'monthly' ? recurrenceMonthDay(s.recurrenceMonthDay) : 0;
    if (start === '' && windowStart > 0) {
      start = recurrenceLocalTime(windowStart);
    }
    if (end === '' && windowEnd > 0) {
      end = recurrenceLocalTime(windowEnd);
    }
    if (preset === 'weekly' && weekday === 0 && windowStart > 0) {
      var weekdayDate = recurrenceLocalDate(windowStart);
      if (weekdayDate) {
        weekday = recurrenceIsoWeekday(weekdayDate);
      }
    }
    if (preset === 'monthly' && monthDay === 0 && windowStart > 0) {
      var monthDate = recurrenceLocalDate(windowStart);
      if (monthDate) {
        monthDay = monthDate.getDate();
      }
    }
    return {
      recurrence: preset,
      recurrenceWeekday: weekday,
      recurrenceMonthDay: monthDay,
      recurrenceStartTime: start,
      recurrenceEndTime: end,
      recurrenceWindowStart: windowStart,
      recurrenceWindowEnd: windowEnd
    };
  }

  function recurrenceFieldsEqual(a, b) {
    var left = recurrenceData(a);
    var right = recurrenceData(b);
    return left.recurrence === right.recurrence &&
      left.recurrenceWeekday === right.recurrenceWeekday &&
      left.recurrenceMonthDay === right.recurrenceMonthDay &&
      left.recurrenceStartTime === right.recurrenceStartTime &&
      left.recurrenceEndTime === right.recurrenceEndTime;
  }

  function pad2(value) {
    return value < 10 ? '0' + value : String(value);
  }

  function recurrencePayload(preset, weekday, monthDay, startTime, endTime) {
    var value = recurrencePreset(preset);
    if (value === '') {
      return {
        recurrence: '',
        recurrenceWeekday: 0,
        recurrenceMonthDay: 0,
        recurrenceStartTime: '',
        recurrenceEndTime: ''
      };
    }
    return {
      recurrence: value,
      recurrenceWeekday: value === 'weekly' ? recurrenceWeekday(weekday) : 0,
      recurrenceMonthDay: value === 'monthly' ? recurrenceMonthDay(monthDay) : 0,
      recurrenceStartTime: recurrenceTime(startTime),
      recurrenceEndTime: recurrenceTime(endTime)
    };
  }

  function recurrenceValidationError(schedule) {
    var s = schedule && typeof schedule === 'object' ? schedule : {};
    var data = recurrencePayload(
      s.recurrence,
      s.recurrenceWeekday,
      s.recurrenceMonthDay,
      s.recurrenceStartTime,
      s.recurrenceEndTime
    );
    if (data.recurrence === '') {
      return '';
    }
    if (data.recurrence === 'weekly' && data.recurrenceWeekday === 0) {
      return 'Pick a weekday for weekly recurrence.';
    }
    if (data.recurrence === 'monthly' && data.recurrenceMonthDay === 0) {
      return 'Pick a day of month for monthly recurrence.';
    }
    if (data.recurrenceStartTime === '' || data.recurrenceEndTime === '') {
      return 'Pick a start and end time for recurrence.';
    }
    if (recurrenceTimeMinutes(data.recurrenceEndTime) <= recurrenceTimeMinutes(data.recurrenceStartTime)) {
      return 'End time must be after start time.';
    }
    return '';
  }

  function recurrenceIsoWeekday(date) {
    return ((date.getDay() + 6) % 7) + 1;
  }

  function recurrenceEnsureSchedule(preset, weekday, monthDay, startTime, endTime, now) {
    var value = recurrencePreset(preset);
    if (value === '') {
      return {
        recurrenceWeekday: 0,
        recurrenceMonthDay: 0,
        recurrenceStartTime: '',
        recurrenceEndTime: ''
      };
    }
    var base = new Date(typeof now === 'number' && isFinite(now) ? now : Date.now());
    var wd = recurrenceWeekday(weekday);
    var md = recurrenceMonthDay(monthDay);
    var start = recurrenceTime(startTime);
    var end = recurrenceTime(endTime);
    return {
      recurrenceWeekday: wd > 0 ? wd : recurrenceIsoWeekday(base),
      recurrenceMonthDay: md > 0 ? md : base.getDate(),
      recurrenceStartTime: start !== '' ? start : RECURRENCE_DEFAULT_START_TIME,
      recurrenceEndTime: end !== '' ? end : RECURRENCE_DEFAULT_END_TIME
    };
  }

  function recurrenceFormValues(source) {
    var data = recurrenceData(source);
    return {
      preset: data.recurrence,
      weekday: data.recurrenceWeekday > 0 ? String(data.recurrenceWeekday) : '',
      monthDay: data.recurrenceMonthDay > 0 ? String(data.recurrenceMonthDay) : '',
      startTime: data.recurrenceStartTime,
      endTime: data.recurrenceEndTime
    };
  }

  function recurrenceEditVisible(ticket) {
    if (!ticket) {
      return false;
    }
    return recurrenceData(ticket).recurrence !== '' ||
      (ticket.status === 'draft' && ticket.editable === true);
  }

  function recurrenceEditable(ticket) {
    return !!ticket && ticket.status === 'draft' && ticket.editable === true;
  }

  function recurrenceRepeatDayText(preset, weekday, monthDay) {
    var value = recurrencePreset(preset);
    if (value === 'weekly') {
      return recurrenceWeekdayLabel(weekday);
    }
    if (value === 'monthly') {
      var day = recurrenceMonthDay(monthDay);
      return day > 0 ? 'Day ' + day : '';
    }
    return '';
  }

  function recurrenceView(ticket) {
    var data = recurrenceData(ticket);
    if (data.recurrence === '') {
      return {
        visible: false,
        preset: '',
        label: '',
        active: false,
        stopped: false,
        detailKind: '',
        weekday: 0,
        monthDay: 0,
        startTime: '',
        endTime: '',
        repeatDay: '',
        windowStart: 0,
        windowEnd: 0
      };
    }
    var active = !!ticket && ticket.status === 'followed' && !ticket.restorable && !ticket.deleted;
    return {
      visible: true,
      preset: data.recurrence,
      label: recurrencePresetLabel(data.recurrence),
      active: active,
      stopped: !active,
      detailKind: active ? 'next' : 'stopped',
      weekday: data.recurrenceWeekday,
      monthDay: data.recurrenceMonthDay,
      startTime: data.recurrenceStartTime,
      endTime: data.recurrenceEndTime,
      repeatDay: recurrenceRepeatDayText(data.recurrence, data.recurrenceWeekday, data.recurrenceMonthDay),
      windowStart: data.recurrenceWindowStart,
      windowEnd: data.recurrenceWindowEnd
    };
  }

  function recurrenceTimeFormatter(formatter, fallback) {
    return typeof formatter === 'function' ? formatter : fallback;
  }

  function recurrenceWindowText(view) {
    if (!view || !view.visible || view.startTime === '' || view.endTime === '') {
      return '';
    }
    return view.startTime + ' \u2013 ' + view.endTime;
  }

  function recurrenceNextText(view, formatter) {
    if (!view || !view.visible) {
      return '';
    }
    if (view.stopped) {
      return 'Stopped';
    }
    if (!(view.windowStart > 0)) {
      return '';
    }
    var fmt = recurrenceTimeFormatter(formatter, formatShortDate);
    return fmt(view.windowStart);
  }

  function recurrenceIndicatorText(view, formatter) {
    if (!view || !view.visible) {
      return '';
    }
    var range = recurrenceWindowText(view);
    if (view.stopped) {
      if (range === '') {
        return 'Recurring: ' + view.label + ' \u00b7 Stopped';
      }
      return 'Recurring: ' + view.label + ' \u00b7 ' + range + ' \u00b7 Stopped';
    }
    var fmt = recurrenceTimeFormatter(formatter, formatShortDate);
    if (range === '') {
      return 'Recurring: ' + view.label + ' \u00b7 Next ' + fmt(view.windowStart);
    }
    return 'Recurring: ' + view.label + ' \u00b7 Next ' + fmt(view.windowStart) + ' \u00b7 ' + range;
  }

  function fieldsMatch(fields, saved) {
    return fields.title === saved.title &&
      fields.home === saved.home &&
      fields.description === saved.description &&
      !!fields.prioritized === !!saved.prioritized &&
      recurrenceFieldsEqual(fields, saved);
  }

  function rowActions(ticket, deleted) {
    if (deleted) {
      return ticket && ticket.restorable ? [ACTION_RESTORE] : [];
    }
    return [ACTION_EDIT];
  }

  function formatTime(value) {
    return new Date(value).toLocaleString();
  }

  function formatShortTime(value, now) {
    var date = new Date(value);
    if (isNaN(date.getTime())) {
      return formatTime(value);
    }
    var options = { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' };
    var reference = now === undefined ? new Date() : new Date(now);
    if (date.getFullYear() !== reference.getFullYear()) {
      options.year = 'numeric';
    }
    return date.toLocaleString(undefined, options);
  }

  function formatShortDate(value, now) {
    var date = new Date(value);
    if (isNaN(date.getTime())) {
      return formatTime(value);
    }
    var options = { month: 'numeric', day: 'numeric' };
    var reference = now === undefined ? new Date() : new Date(now);
    if (date.getFullYear() !== reference.getFullYear()) {
      options.year = 'numeric';
    }
    return date.toLocaleDateString(undefined, options);
  }

  function shortRecordId(recordId) {
    var value = typeof recordId === 'string' ? recordId : '';
    return value.length > 8 ? value.slice(value.length - 8) : value;
  }

  function titleTooltip(title, recordId) {
    var text = typeof title === 'string' ? title : '';
    var suffix = shortRecordId(recordId);
    if (suffix === '') {
      return text;
    }
    return text === '' ? suffix : text + ' \u00b7 ' + suffix;
  }

  function unreadBadgeView(count) {
    var n = typeof count === 'number' && isFinite(count) && count > 0 ? Math.floor(count) : 0;
    return { visible: n > 0, count: n };
  }

  function prioritizedMarkerView(ticket) {
    if (!ticket || ticket.prioritized !== true) {
      return null;
    }
    return { visible: true, tooltip: 'Prioritized', accessibleLabel: 'Prioritized' };
  }

  function statusGroups(tickets, statuses) {
    var list = Array.isArray(tickets) ? tickets : [];
    var metadata = Array.isArray(statuses) ? statuses : [];
    var buckets = {};
    var order = [];
    metadata.forEach(function (status) {
      if (!status || typeof status.value !== 'string') {
        return;
      }
      if (!Object.prototype.hasOwnProperty.call(buckets, status.value)) {
        buckets[status.value] = [];
        order.push(status.value);
      }
    });
    list.forEach(function (ticket) {
      var status = ticket && typeof ticket.status === 'string' ? ticket.status : '';
      if (!Object.prototype.hasOwnProperty.call(buckets, status)) {
        buckets[status] = [];
        order.push(status);
      }
      buckets[status].push(ticket);
    });
    var groups = [];
    order.forEach(function (status) {
      var items = buckets[status];
      if (items.length === 0) {
        return;
      }
      groups.push({ status: status, tickets: items, count: items.length });
    });
    return groups;
  }

  function ticketTableRow(ticket, deleted) {
    var source = ticket && typeof ticket === 'object' ? ticket : {};
    return TICKET_TABLE_COLUMNS.map(function (column) {
      var cell = {
        key: column.key,
        kind: column.kind,
        value: column.field === null ? null : source[column.field]
      };
      if (column.key === COLUMN_KEY_TITLE) {
        cell.tooltip = titleTooltip(source.title, source.id);
        cell.prioritized = prioritizedMarkerView(source);
        cell.unreadBadge = unreadBadgeView(deleted ? 0 : source.unreadCommentCount);
        var statusView = agentRowSessionStatusView(source.agentAttachment, deleted);
        cell.agentStatus = statusView.visible ? statusView : null;
        var recurrence = recurrenceView(source);
        if (recurrence.visible) {
          cell.recurrence = recurrence;
        }
      }
      return cell;
    });
  }

  function ticketListUrl(tab, page, size, keyword, statuses, home) {
    var params = new URLSearchParams();
    params.set('page', page);
    params.set('size', size);
    var q = typeof keyword === 'string' ? keyword.trim() : '';
    if (q !== '') {
      params.set('q', q);
    }
    var selectedHome = typeof home === 'string' ? home.trim() : '';
    if (selectedHome !== '') {
      params.set('home', selectedHome);
    }
    (Array.isArray(statuses) ? statuses : []).forEach(function (status) {
      params.append('status', status);
    });
    var endpoint = tab === TAB_DELETED ? '/ticket/deleted' : '/ticket/list';
    return endpoint + '?' + params.toString();
  }

  function ticketBoardColumns(statuses, selected) {
    var metadata = Array.isArray(statuses) ? statuses : [];
    var labels = Object.create(null);
    var extras = [];
    var hasMetadata = false;
    metadata.forEach(function (status) {
      if (!status || typeof status.value !== 'string' || status.value === '') {
        return;
      }
      if (Object.prototype.hasOwnProperty.call(labels, status.value)) {
        return;
      }
      var label = typeof status.label === 'string' ? status.label.trim() : '';
      labels[status.value] = label !== '' ? label : status.value;
      hasMetadata = true;
      if (TICKET_BOARD_STATUS_ORDER.indexOf(status.value) === -1) {
        extras.push(status.value);
      }
    });
    var order = hasMetadata
      ? TICKET_BOARD_STATUS_ORDER.filter(function (status) {
          return Object.prototype.hasOwnProperty.call(labels, status);
        }).concat(extras)
      : TICKET_BOARD_STATUS_ORDER;
    var picked = Array.isArray(selected) ? selected.filter(function (value) {
      return typeof value === 'string' && value !== '';
    }) : [];
    var columns = [];
    order.forEach(function (status) {
      if (picked.length > 0 && picked.indexOf(status) === -1) {
        return;
      }
      columns.push({
        status: status,
        label: Object.prototype.hasOwnProperty.call(labels, status) ? labels[status] : status
      });
    });
    return columns;
  }

  function ticketBoardColumnUrl(status, page, size, keyword, home) {
    var value = typeof status === 'string' ? status.trim() : '';
    return ticketListUrl(
      TAB_TICKETS,
      page,
      positiveInteger(size) ? size : DEFAULT_LIST_PAGE_SIZE,
      keyword,
      value !== '' ? [value] : [],
      home
    );
  }

  function ticketListAppend(existing, incoming) {
    var merged = [];
    var seen = Object.create(null);
    function collect(list) {
      (Array.isArray(list) ? list : []).forEach(function (ticket) {
        var id = ticket && typeof ticket.id === 'string' ? ticket.id : '';
        if (id !== '') {
          if (seen[id]) {
            return;
          }
          seen[id] = true;
        }
        merged.push(ticket);
      });
    }
    collect(existing);
    collect(incoming);
    return merged;
  }

  function ticketGroupPager(label, page, size, total) {
    var name = typeof label === 'string' ? label.trim() : '';
    var prefix = name === '' ? 'Tickets' : name + ' Tickets';
    var count = nonNegativeCount(total);
    var pageSize = nonNegativeCount(size);
    var pages = pageSize > 0 ? Math.max(1, Math.ceil(count / pageSize)) : 1;
    var requested = typeof page === 'number' && isFinite(page) ? Math.max(1, Math.floor(page)) : 1;
    var current = Math.min(requested, pages);
    return {
      page: current,
      pages: pages,
      label: current + ' / ' + pages,
      description: 'Page ' + current + ' of ' + pages + ' \u00b7 ' + count + (count === 1 ? ' ticket' : ' tickets'),
      prevDisabled: current <= 1,
      nextDisabled: current >= pages,
      groupLabel: prefix + ' Pager',
      prevAriaLabel: 'Previous ' + prefix + ' Page',
      prevTitle: 'Previous ' + prefix,
      nextAriaLabel: 'Next ' + prefix + ' Page',
      nextTitle: 'Next ' + prefix
    };
  }

  function ticketScrollNextPage(loadedCount, batchSize) {
    var size = positiveInteger(batchSize) ? batchSize : DEFAULT_LIST_PAGE_SIZE;
    return Math.floor(nonNegativeCount(loadedCount) / size) + 1;
  }

  function ticketScrollComplete(loadedCount, total, empty) {
    return !!empty || nonNegativeCount(loadedCount) >= nonNegativeCount(total);
  }

  function ticketScrollCanLoad(loadedCount, total, pending, blocked, complete) {
    return !pending && !blocked && !complete && nonNegativeCount(loadedCount) < nonNegativeCount(total);
  }

  function ticketScrollClampExtent(loadedCount, total) {
    return Math.min(nonNegativeCount(loadedCount), nonNegativeCount(total));
  }

  function ticketScrollReloadPlan(loadedCount, batchSize, maxChunk) {
    var loaded = nonNegativeCount(loadedCount);
    if (loaded === 0) {
      return [{ page: 1, size: positiveInteger(batchSize) ? batchSize : DEFAULT_LIST_PAGE_SIZE }];
    }
    var chunk = positiveInteger(maxChunk) ? maxChunk : SCROLL_RELOAD_CHUNK_SIZE;
    if (loaded <= chunk) {
      return [{ page: 1, size: loaded }];
    }
    var plan = [];
    var pages = Math.ceil(loaded / chunk);
    for (var page = 1; page <= pages; page++) {
      plan.push({ page: page, size: chunk });
    }
    return plan;
  }

  function ticketBoardFilterKey(keyword, statuses, home) {
    var q = typeof keyword === 'string' ? keyword.trim() : '';
    var selectedHome = typeof home === 'string' ? home.trim() : '';
    var picked = Array.isArray(statuses) ? statuses.filter(function (value) {
      return typeof value === 'string' && value !== '';
    }).slice().sort() : [];
    return JSON.stringify([q, selectedHome, picked]);
  }

  function ticketBoardResponseApplies(request, active) {
    if (!request || !active || active.active !== true) {
      return false;
    }
    if (request.generation !== active.generation) {
      return false;
    }
    if (!Array.isArray(active.statuses) || active.statuses.indexOf(request.status) === -1) {
      return false;
    }
    if (!active.tokens || active.tokens[request.status] === undefined || request.token !== active.tokens[request.status]) {
      return false;
    }
    return true;
  }

  function ticketFiltersActive(keyword, statuses, home) {
    var q = typeof keyword === 'string' ? keyword.trim() : '';
    var picked = Array.isArray(statuses) ? statuses : [];
    var selectedHome = typeof home === 'string' ? home.trim() : '';
    return q !== '' || picked.length > 0 || selectedHome !== '';
  }

  function resetTicketFilters() {
    return { keyword: '', statuses: [], home: '' };
  }

  function ticketSearchPlaceholder(home) {
    return typeof home === 'string' && home.trim() !== ''
      ? 'Search title, description'
      : 'Search title, home, description';
  }

  function resolveTheme(stored) {
    return stored === THEME_DARK ? THEME_DARK : THEME_LIGHT;
  }

  function toggleTheme(theme) {
    return resolveTheme(theme) === THEME_DARK ? THEME_LIGHT : THEME_DARK;
  }

  function themeLabel(theme) {
    return resolveTheme(theme) === THEME_DARK ? 'Light Mode' : 'Dark Mode';
  }

  function themeIcon(theme) {
    return resolveTheme(theme) === THEME_DARK ? 'sun' : 'moon';
  }

  function autoRefreshEligible(tab, trigger) {
    if (tab !== TAB_TICKETS) {
      return false;
    }
    return trigger === TRIGGER_EVENT || trigger === TRIGGER_OPEN;
  }

  function refreshErrorVisible(quiet) {
    return !quiet;
  }

  function backdropCloseEligible(pressTarget, releaseTarget, dialog) {
    return !!dialog && pressTarget === dialog && releaseTarget === dialog;
  }

  function createDialogStack(env) {
    var stack = [];
    var scrollY = null;

    function prune() {
      for (var i = stack.length - 1; i >= 0; i--) {
        if (!stack[i].open) {
          stack.splice(i, 1);
        }
      }
    }

    function topmost() {
      prune();
      return stack.length > 0 ? stack[stack.length - 1] : null;
    }

    function sync() {
      prune();
      var top = topmost();
      if (top) {
        if (scrollY === null) {
          scrollY = env.getScrollY();
        }
        env.lock();
        return;
      }
      env.unlock();
      if (scrollY !== null) {
        var y = scrollY;
        scrollY = null;
        env.scrollTo(y);
      }
    }

    return {
      show: function (dialog) {
        if (!dialog.open) {
          dialog.showModal();
          stack.push(dialog);
        }
        sync();
      },
      close: function (dialog) {
        if (dialog.open) {
          dialog.close();
        }
        sync();
      },
      sync: sync,
      topmost: topmost
    };
  }

  function dialogBlocksCancel(dialogId, pending) {
    var state = pending || {};
    if (dialogId === 'home-option-dialog') {
      return !!state.homeOptionPending;
    }
    if (dialogId === 'create-dialog') {
      return !!state.createSubmitPending;
    }
    if (dialogId === 'edit-dialog') {
      return !!(state.ticketSavePending || state.viewActionPending);
    }
    if (dialogId === 'view-dialog') {
      return !!state.viewActionPending;
    }
    return false;
  }

  function escapeKeyAction(isEscape, handled, dialogOpen, blocksCancel) {
    if (!isEscape) {
      return 'ignore';
    }
    if (handled || !dialogOpen || blocksCancel) {
      return 'consume';
    }
    return 'close';
  }

  function agentChatEscapeArmed(armedAt, now) {
    return typeof armedAt === 'number' && isFinite(armedAt) && armedAt > 0 &&
      typeof now === 'number' && isFinite(now) && now - armedAt < 5000;
  }

  function agentChatEscapeAction(isEscape, handled, presentation, topmostDialogId, chat, abortPending, unavailable, armed) {
    if (!isEscape || handled) {
      return 'ignore';
    }
    if (presentation !== AGENT_CHAT_MODE_DIALOG && presentation !== AGENT_CHAT_MODE_SPLIT) {
      return 'ignore';
    }
    var topmostId = typeof topmostDialogId === 'string' ? topmostDialogId : '';
    if (presentation === AGENT_CHAT_MODE_DIALOG) {
      if (topmostId !== 'agent-chat-dialog') {
        return 'ignore';
      }
    } else if (topmostId !== '') {
      return 'ignore';
    }
    var sessionId = chat && typeof chat === 'object' && typeof chat.sessionId === 'string' ? chat.sessionId.trim() : '';
    var working = agentChatIsWorking(chat);
    if (sessionId !== '' && working && abortPending !== true && unavailable !== true) {
      return armed === true ? 'abort' : 'arm';
    }
    return 'consume';
  }

  function creatableStatusOptions(statuses) {
    if (!Array.isArray(statuses)) {
      return [];
    }
    return statuses.filter(function (status) {
      return status && status.creatable;
    });
  }

  function defaultNewTicketStatus(statuses) {
    var options = creatableStatusOptions(statuses);
    for (var i = 0; i < options.length; i++) {
      if (options[i].default) {
        return options[i].value;
      }
    }
    return options.length > 0 && typeof options[0].value === 'string' ? options[0].value : '';
  }

  function normalizeFollowUpOf(value) {
    return typeof value === 'string' ? value.trim() : '';
  }

  function followUpReferenceLabel(id, previous) {
    var normalized = normalizeFollowUpOf(id);
    if (normalized === '') {
      return '';
    }
    var title = previous && typeof previous.title === 'string' ? previous.title.trim() : '';
    return title === '' ? normalized : normalized + ' \u00b7 ' + title;
  }

  function followUpButtonState(ticket, pending) {
    var visible = !!(ticket && !ticket.restorable);
    return { visible: visible, disabled: !!pending || !visible };
  }

  function followUpCreateDialogState(previous) {
    var id = previous && typeof previous === 'object' ? normalizeFollowUpOf(previous.id) : '';
    if (id === '') {
      return { followUpOf: '', home: '', referenceLabel: '' };
    }
    return {
      followUpOf: id,
      home: previous && typeof previous.home === 'string' ? previous.home : '',
      referenceLabel: followUpReferenceLabel(id, previous)
    };
  }

  function followUpViewLink(followUpOf, previous) {
    var id = normalizeFollowUpOf(followUpOf);
    if (id === '') {
      return { visible: false, link: false, disabled: true, id: '', label: '' };
    }
    var target = previous && typeof previous === 'object' ? previous : null;
    var link = !!target && target.restorable === false;
    return {
      visible: true,
      link: link,
      disabled: !link,
      id: id,
      label: followUpReferenceLabel(id, target)
    };
  }

  function statusTone(value) {
    return Object.prototype.hasOwnProperty.call(STATUS_TONES, value) ? STATUS_TONES[value] : 'gray';
  }

  function commentPanel(comments, deleted) {
    var items = Array.isArray(comments) ? comments.map(function (comment) {
      var source = comment.source == null ? '' : String(comment.source);
      var sourceLabel = comment.sourceLabel == null ? '' : String(comment.sourceLabel);
      var item = {
        id: comment.id == null ? '' : String(comment.id),
        time: formatTime(comment.time),
        content: comment.content == null ? '' : String(comment.content),
        source: source,
        badge: sourceLabel !== '' ? sourceLabel : source,
        images: ticketImages(comment.images)
      };
      if (typeof comment.editedAt === 'number' && isFinite(comment.editedAt)) {
        item.edited = true;
        item.editedLabel = 'Edited';
        item.editedAt = formatTime(comment.editedAt);
      }
      return item;
    }) : [];
    return {
      visible: !deleted || items.length > 0,
      composerVisible: !deleted,
      items: items
    };
  }

  function commentUpdatePayload(ticketId, commentId, content, images) {
    return {
      id: typeof ticketId === 'string' ? ticketId : '',
      commentId: typeof commentId === 'string' ? commentId : '',
      content: typeof content === 'string' ? content.trim() : '',
      imageIds: stagedImageIds(images)
    };
  }

  function commentDeletePayload(ticketId, commentId) {
    return {
      id: typeof ticketId === 'string' ? ticketId : '',
      commentId: typeof commentId === 'string' ? commentId : ''
    };
  }

  function commentDeleteConfirm() {
    return {
      title: 'Delete Comment',
      message: 'Delete this comment? The comment and its images are removed permanently and cannot be recovered.',
      okLabel: 'Delete'
    };
  }

  function commentActionsOpenId(currentId, toggledId) {
    var current = typeof currentId === 'string' ? currentId : '';
    var toggled = typeof toggledId === 'string' ? toggledId : '';
    if (toggled === '') {
      return '';
    }
    return current === toggled ? '' : toggled;
  }

  function commentActionsEscapeAction(isEscape, handled, openId, viewDialogTopmost, editing) {
    if (!isEscape || handled) {
      return 'ignore';
    }
    if (typeof openId !== 'string' || openId === '' || editing) {
      return 'ignore';
    }
    return viewDialogTopmost ? 'close' : 'ignore';
  }

  function commentEditStart(comment) {
    var data = comment && typeof comment === 'object' ? comment : {};
    return {
      commentId: data.id == null ? '' : String(data.id),
      content: data.content == null ? '' : String(data.content),
      images: ticketImages(data.images)
    };
  }

  function commentErrorMessage(err) {
    return err && typeof err === 'object' && typeof err.message === 'string' && err.message !== ''
      ? err.message
      : 'Comment failed';
  }

  function commentEditResult(err) {
    if (err) {
      return { close: false, error: commentErrorMessage(err) };
    }
    return { close: true, error: '' };
  }

  function commentAppendPayload(ticketId, content, images) {
    return {
      id: typeof ticketId === 'string' ? ticketId : '',
      content: typeof content === 'string' ? content.trim() : '',
      source: COMMENT_SOURCE_USER,
      imageIds: stagedImageIds(images)
    };
  }

  function commentMaxImages(data) {
    var d = data && typeof data === 'object' ? data : {};
    return typeof d.maxImages === 'number' && isFinite(d.maxImages) && d.maxImages > 0
      ? Math.floor(d.maxImages)
      : 0;
  }

  function imageLimitMessage(maxImages) {
    var cap = commentMaxImages({ maxImages: maxImages });
    return cap > 0 ? 'At most ' + cap + ' images are allowed' : '';
  }

  function commentComposerCheck(content, images, maxImages) {
    var text = typeof content === 'string' ? content.trim() : '';
    var list = ticketImages(images);
    var cap = commentMaxImages({ maxImages: maxImages });
    if (cap > 0 && list.length > cap) {
      return { valid: false, error: imageLimitMessage(cap) };
    }
    if (text === '' && list.length === 0) {
      return { valid: false, error: 'Content is required' };
    }
    return { valid: true, error: '' };
  }

  function commentImageLimitExceeded(images, pending, incoming, maxImages) {
    var cap = commentMaxImages({ maxImages: maxImages });
    if (cap === 0) {
      return false;
    }
    var count = ticketImages(images).length;
    if (typeof pending === 'number' && isFinite(pending) && pending > 0) {
      count += Math.floor(pending);
    }
    if (typeof incoming === 'number' && isFinite(incoming) && incoming > 0) {
      count += Math.floor(incoming);
    }
    return count > cap;
  }

  function commentComposerResult(err) {
    if (err) {
      return { clear: false, error: commentErrorMessage(err) };
    }
    return { clear: true, error: '' };
  }

  async function loadTicketComments(ticketId, loadComments, markRead, isCurrent, render, deleted) {
    var data = await loadComments(ticketId);
    if (!isCurrent()) {
      return { loaded: false, marked: false };
    }
    render(data && data.comments, commentMaxImages(data));
    if (deleted) {
      return { loaded: true, marked: false };
    }
    await markRead(ticketId);
    return { loaded: true, marked: true };
  }

  function homeOptionSearchKeyword(value) {
    return typeof value === 'string' ? value.trim() : '';
  }

  function homeOptionSearchEligible(value) {
    return homeOptionSearchKeyword(value) !== '';
  }

  function homeOptionListUrl(page, size, keyword) {
    var params = new URLSearchParams();
    params.set('page', page);
    params.set('size', size);
    var q = homeOptionSearchKeyword(keyword);
    if (q !== '') {
      params.set('q', q);
    }
    return '/home-option/list?' + params.toString();
  }

  function homeOptionListData(data) {
    var d = data && typeof data === 'object' ? data : {};
    return {
      page: d.page > 0 ? d.page : 1,
      size: d.size > 0 ? d.size : 0,
      total: typeof d.total === 'number' ? d.total : 0,
      maxNameLen: d.maxNameLen > 0 ? d.maxNameLen : 0,
      homeOptions: Array.isArray(d.homeOptions) ? d.homeOptions : []
    };
  }

  function homeOptionRenameConfirm(oldName, newName) {
    return {
      title: 'Rename Home Option',
      message: 'Rename "' + oldName + '" to "' + newName + '"? Only the saved Home Option changes; existing tickets keep their Home values.',
      okLabel: 'Rename'
    };
  }

  function homeOptionDeleteConfirm(name) {
    return {
      title: 'Delete Home Option',
      message: 'Delete "' + name + '"? It is hidden permanently and cannot be restored; existing tickets keep their Home values.',
      okLabel: 'Delete'
    };
  }

  function homeOptionTrim(value) {
    return typeof value === 'string' ? value.trim() : '';
  }

  function homeOptionMaxWorkersValue(value) {
    var parsed;
    if (typeof value === 'number') {
      parsed = value;
    } else if (typeof value === 'string' && value.trim() !== '') {
      parsed = Number(value.trim());
    } else {
      return 0;
    }
    if (!isFinite(parsed) || Math.floor(parsed) !== parsed ||
      parsed < HOME_OPTION_MIN_MAX_WORKERS || parsed > HOME_OPTION_MAX_MAX_WORKERS) {
      return 0;
    }
    return parsed;
  }

  function homeOptionMaxWorkers(entry) {
    var value = entry && typeof entry === 'object' ? entry.maxWorkers : undefined;
    if (typeof value !== 'number') {
      return HOME_OPTION_DEFAULT_MAX_WORKERS;
    }
    var parsed = homeOptionMaxWorkersValue(value);
    return parsed === 0 ? HOME_OPTION_DEFAULT_MAX_WORKERS : parsed;
  }

  function homeOptionPayload(id, name, absolutePath, extraPrompt, maxWorkers) {
    var payload = {
      name: homeOptionTrim(name),
      absolutePath: homeOptionTrim(absolutePath),
      extraPrompt: homeOptionTrim(extraPrompt),
      maxWorkers: homeOptionMaxWorkersValue(maxWorkers)
    };
    if (typeof id === 'string' && id !== '') {
      payload.id = id;
    }
    return payload;
  }

  function homeOptionFormUnchanged(entry, name, absolutePath, extraPrompt, maxWorkers) {
    if (!entry) {
      return false;
    }
    return homeOptionTrim(name) === homeOptionTrim(entry.name) &&
      homeOptionTrim(absolutePath) === homeOptionTrim(entry.absolutePath) &&
      homeOptionTrim(extraPrompt) === homeOptionTrim(entry.extraPrompt) &&
      homeOptionMaxWorkersValue(maxWorkers) === homeOptionMaxWorkers(entry);
  }

  function homeOptionAbsolutePath(entry) {
    return entry && typeof entry.absolutePath === 'string' ? entry.absolutePath : '';
  }

  function homeOptionExtraPrompt(entry) {
    return entry && typeof entry.extraPrompt === 'string' ? entry.extraPrompt : '';
  }

  function homeOptionRowKey(entry) {
    if (!entry || typeof entry !== 'object') {
      return '';
    }
    var id = typeof entry.id === 'string' ? entry.id.trim() : '';
    if (id !== '') {
      return id;
    }
    return typeof entry.name === 'string' ? entry.name.trim() : '';
  }

  function homeOptionChatButtonState(entry, homeOptionPending) {
    var path = entry && typeof entry === 'object' && typeof entry.absolutePath === 'string'
      ? entry.absolutePath.trim()
      : '';
    var visible = path !== '';
    return {
      visible: visible,
      disabled: !visible || !!homeOptionPending
    };
  }

  function homeOptionTicketButtonState(entry, homeOptionPending) {
    var visible = !!entry && typeof entry === 'object';
    return {
      visible: visible,
      disabled: !visible || !!homeOptionPending
    };
  }

  function homeOptionCopyPrefill(entry) {
    return {
      name: '',
      absolutePath: homeOptionAbsolutePath(entry),
      extraPrompt: homeOptionExtraPrompt(entry),
      maxWorkers: homeOptionMaxWorkers(entry)
    };
  }

  function homeAutocompleteUrl(keyword) {
    if (!homeOptionSearchEligible(keyword)) {
      return '';
    }
    return homeOptionListUrl(1, HOME_AUTOCOMPLETE_PAGE_SIZE, keyword);
  }

  function homeAutocompleteTopUrl() {
    return homeOptionListUrl(1, HOME_AUTOCOMPLETE_TOP_PAGE_SIZE, '');
  }

  function homeAutocompleteMode(topThree, keyword) {
    if (homeOptionSearchEligible(keyword)) {
      return HOME_AUTOCOMPLETE_MODE_SEARCH;
    }
    return topThree ? HOME_AUTOCOMPLETE_MODE_TOP : HOME_AUTOCOMPLETE_MODE_HINT;
  }

  function homeAutocompleteRequest(topThree, keyword) {
    var mode = homeAutocompleteMode(topThree, keyword);
    if (mode === HOME_AUTOCOMPLETE_MODE_TOP) {
      return { mode: mode, url: homeAutocompleteTopUrl(), debounce: false };
    }
    if (mode === HOME_AUTOCOMPLETE_MODE_SEARCH) {
      return { mode: mode, url: homeAutocompleteUrl(keyword), debounce: true };
    }
    return { mode: mode, url: '', debounce: false };
  }

  function homeAutocompleteNote(mode, failed) {
    if (failed) {
      return 'Could not load Home Options.';
    }
    if (mode === HOME_AUTOCOMPLETE_MODE_HINT) {
      return 'Type to see Home Options.';
    }
    if (mode === HOME_AUTOCOMPLETE_MODE_TOP) {
      return HOME_SELECT_ADD_FIRST_MESSAGE;
    }
    return 'No matching Home Options.';
  }

  function homeAutocompleteDisplayState(mode, count) {
    var hasSuggestions = typeof count === 'number' && count > 0;
    return {
      showHeader: hasSuggestions && mode === HOME_AUTOCOMPLETE_MODE_TOP
    };
  }

  function homeAutocompleteSuggestions(data) {
    var names = [];
    homeOptionListData(data).homeOptions.forEach(function (entry) {
      if (entry && typeof entry.name === 'string' && entry.name !== '') {
        names.push(entry.name);
      }
    });
    return names;
  }

  function homeFilterOptions(data) {
    var options = [{ value: '', label: 'All homes' }];
    homeAutocompleteSuggestions(data).forEach(function (name) {
      options.push({ value: name, label: name });
    });
    return options;
  }

  function reconcileHomeFilter(selected, options) {
    var current = typeof selected === 'string' ? selected : '';
    if (current === '' || !Array.isArray(options)) {
      return '';
    }
    for (var i = 0; i < options.length; i++) {
      if (options[i] && options[i].value === current) {
        return current;
      }
    }
    return '';
  }

  function homeFilterVisible(tab, options) {
    if (tab !== TAB_TICKETS && tab !== TAB_DELETED && tab !== TAB_AGENTS) {
      return false;
    }
    if (!Array.isArray(options)) {
      return false;
    }
    var count = 0;
    for (var i = 0; i < options.length; i++) {
      if (options[i] && typeof options[i].value === 'string' && options[i].value !== '') {
        count++;
      }
    }
    return count >= 2;
  }

  function homeFilterButtonState(selected) {
    var home = typeof selected === 'string' ? selected.trim() : '';
    return {
      active: home !== '',
      home: home,
      label: home === '' ? 'Filter by home' : 'Home: ' + home
    };
  }

  function homeFilterMenuItems(options, selected) {
    var list = Array.isArray(options) && options.length > 0
      ? options
      : [{ value: '', label: 'All homes' }];
    var current = reconcileHomeFilter(selected, list);
    return list.map(function (option) {
      var value = option && typeof option.value === 'string' ? option.value : '';
      var label = option && typeof option.label === 'string' ? option.label : value;
      return { value: value, label: label, selected: value === current };
    });
  }

  function homeAutocompleteKeyAction(key, activeIndex, count) {
    if (key === 'Escape') {
      return 'close';
    }
    if (!count || count <= 0) {
      return 'none';
    }
    if (key === 'ArrowDown') {
      return 'next';
    }
    if (key === 'ArrowUp') {
      return 'prev';
    }
    if (key === 'Enter' && activeIndex >= 0 && activeIndex < count) {
      return 'select';
    }
    return 'none';
  }

  function homeAutocompleteIndex(activeIndex, delta, count) {
    if (!count || count <= 0) {
      return -1;
    }
    if (activeIndex < 0) {
      return delta > 0 ? 0 : count - 1;
    }
    var next = activeIndex + delta;
    return (next % count + count) % count;
  }

  function homeAutocompleteSelected(suggestions, activeIndex) {
    if (!Array.isArray(suggestions) || activeIndex < 0 || activeIndex >= suggestions.length) {
      return '';
    }
    return typeof suggestions[activeIndex] === 'string' ? suggestions[activeIndex] : '';
  }

  function homePickSelect(name) {
    return typeof name === 'string' && name.trim() !== '' ? name : '';
  }

  function homePickAfterInput(committed, selecting) {
    if (selecting) {
      return typeof committed === 'string' ? committed : '';
    }
    return '';
  }

  function homePickSubmitState(committed) {
    var value = typeof committed === 'string' ? committed.trim() : '';
    if (value === '') {
      return { value: '', blocked: true, message: HOME_SELECT_MESSAGE };
    }
    return { value: value, blocked: false, message: '' };
  }

  function homePickPrefill(home, activeNames) {
    var value = typeof home === 'string' ? home.trim() : '';
    if (value === '' || !Array.isArray(activeNames)) {
      return '';
    }
    for (var i = 0; i < activeNames.length; i++) {
      if (activeNames[i] === value) {
        return value;
      }
    }
    return '';
  }

  function homePickEditPrefill(home) {
    return typeof home === 'string' ? home.trim() : '';
  }

  function homePickSuggestions(data, currentHome) {
    var names = homeAutocompleteSuggestions(data);
    var current = typeof currentHome === 'string' ? currentHome.trim() : '';
    if (current === '' || names.indexOf(current) !== -1) {
      return names;
    }
    return [current].concat(names);
  }

  function homePickEditDraftCommitted(draftHome, currentHome) {
    var draft = homePickEditPrefill(draftHome);
    if (draft === '') {
      return '';
    }
    return draft === homePickEditPrefill(currentHome) ? draft : '';
  }

  function homeOptionNextPage(data) {
    var list = homeOptionListData(data);
    if (list.total <= 0 || list.homeOptions.length === 0) {
      return 0;
    }
    var size = list.size > 0 ? list.size : HOME_AUTOCOMPLETE_PAGE_SIZE;
    if (list.page * size >= list.total) {
      return 0;
    }
    return list.page + 1;
  }

  function homePickZeroActive(mode, data) {
    if (mode !== HOME_AUTOCOMPLETE_MODE_TOP) {
      return false;
    }
    var list = homeOptionListData(data);
    return list.total === 0 && list.homeOptions.length === 0;
  }

  function homePickCreateState(zeroActive, committed) {
    var zero = !!zeroActive;
    var submit = homePickSubmitState(committed);
    return {
      zeroActive: zero,
      value: submit.value,
      submitDisabled: zero,
      blocked: zero || submit.blocked,
      message: zero ? HOME_SELECT_ADD_FIRST_MESSAGE : submit.message
    };
  }

  function imageUrl(id) {
    return '/ticket/image?id=' + id;
  }

  function isPositiveInteger(value) {
    return typeof value === 'number' && isFinite(value) && value >= 1 && Math.floor(value) === value;
  }

  function escapeRegExp(value) {
    return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  var IMAGE_PLACEHOLDER_PATTERN = new RegExp(
    escapeRegExp(IMAGE_PLACEHOLDER_PREFIX) + '(' + IMAGE_PLACEHOLDER_DIGITS + ')' +
      escapeRegExp(IMAGE_PLACEHOLDER_SUFFIX),
    'g'
  );

  function imagePlaceholder(number) {
    if (!isPositiveInteger(number)) {
      return '';
    }
    return IMAGE_PLACEHOLDER_PREFIX + number + IMAGE_PLACEHOLDER_SUFFIX;
  }

  function imagePlaceholderLabels(images) {
    return ticketImages(images).map(function (image, index) {
      return imagePlaceholder(index + 1);
    });
  }

  function imageSelectionInsertion(start, end) {
    if (typeof start !== 'number' || !isFinite(start) || typeof end !== 'number' || !isFinite(end)) {
      return null;
    }
    return { start: start, end: end, inserted: 0 };
  }

  function insertImagePlaceholders(description, insertion, numbers) {
    var text = typeof description === 'string' ? description : '';
    var from = insertion && typeof insertion.start === 'number' && isFinite(insertion.start)
      ? insertion.start
      : text.length;
    var to = insertion && typeof insertion.end === 'number' && isFinite(insertion.end)
      ? insertion.end
      : from;
    from = Math.max(0, Math.min(text.length, from));
    to = Math.max(from, Math.min(text.length, to));
    var previous = insertion && typeof insertion.inserted === 'number' && insertion.inserted > 0
      ? insertion.inserted
      : 0;
    var tokens = [];
    (Array.isArray(numbers) ? numbers : [numbers]).forEach(function (number) {
      var token = imagePlaceholder(number);
      if (token !== '') {
        tokens.push(token);
      }
    });
    if (tokens.length === 0) {
      return { description: text, start: from, end: to, inserted: previous };
    }
    var inserted = (previous > 0 ? ' ' : '') + tokens.join(' ');
    var caret = from + inserted.length;
    return {
      description: text.slice(0, from) + inserted + text.slice(to),
      start: caret,
      end: caret,
      inserted: previous + tokens.length
    };
  }

  function insertNewline(text, start, end) {
    var value = typeof text === 'string' ? text : '';
    var from = typeof start === 'number' && isFinite(start) ? start : value.length;
    var to = typeof end === 'number' && isFinite(end) ? end : from;
    from = Math.max(0, Math.min(value.length, from));
    to = Math.max(from, Math.min(value.length, to));
    return {
      text: value.slice(0, from) + '\n' + value.slice(to),
      start: from + 1,
      end: from + 1
    };
  }

  function shouldRestoreDescriptionFocus(active, description, enqueueFocus) {
    if (!active) {
      return true;
    }
    if (description && active === description) {
      return true;
    }
    if (enqueueFocus != null && active === enqueueFocus) {
      return true;
    }
    var tag = typeof active.tagName === 'string' ? active.tagName.toUpperCase() : '';
    return tag === FOCUS_TAG_BODY || tag === FOCUS_TAG_DIALOG;
  }

  function matchesCtrlJ(event) {
    if (!event || typeof event.key !== 'string') {
      return false;
    }
    if (!event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) {
      return false;
    }
    return event.key === 'j' || event.key === 'J';
  }

  function matchesCtrlC(event) {
    if (!event || typeof event !== 'object' || typeof event.key !== 'string') {
      return false;
    }
    if (event.isComposing || event.keyCode === 229) {
      return false;
    }
    if (!event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) {
      return false;
    }
    return event.key === 'c' || event.key === 'C';
  }

  function removeImagePlaceholder(description, number) {
    var text = typeof description === 'string' ? description : '';
    if (!isPositiveInteger(number)) {
      return text;
    }
    return text.replace(IMAGE_PLACEHOLDER_PATTERN, function (token, digits) {
      var tokenNumber = parseInt(digits, 10);
      if (tokenNumber === number) {
        return '';
      }
      if (tokenNumber > number) {
        return imagePlaceholder(tokenNumber - 1);
      }
      return token;
    });
  }

  function stripImagePlaceholders(description) {
    var text = typeof description === 'string' ? description : '';
    return text.replace(IMAGE_PLACEHOLDER_PATTERN, '');
  }

  function normalizeTicketImage(image) {
    if (!image || typeof image !== 'object') {
      return null;
    }
    if (typeof image.id !== 'string' || image.id === '') {
      return null;
    }
    return {
      id: image.id,
      filename: typeof image.filename === 'string' ? image.filename : '',
      contentType: typeof image.contentType === 'string' ? image.contentType : '',
      size: typeof image.size === 'number' && isFinite(image.size) ? image.size : 0,
      url: typeof image.url === 'string' && image.url !== '' ? image.url : imageUrl(image.id)
    };
  }

  function ticketImages(images) {
    if (!Array.isArray(images)) {
      return [];
    }
    var result = [];
    images.forEach(function (image) {
      var normalized = normalizeTicketImage(image);
      if (normalized) {
        result.push(normalized);
      }
    });
    return result;
  }

  function addStagedImage(images, image) {
    var result = ticketImages(images);
    var normalized = normalizeTicketImage(image);
    if (normalized) {
      result.push(normalized);
    }
    return result;
  }

  function removeStagedImage(images, id) {
    return ticketImages(images).filter(function (image) {
      return image.id !== id;
    });
  }

  function removeStagedImageWithPlaceholder(description, images, id) {
    var list = ticketImages(images);
    var index = -1;
    for (var i = 0; i < list.length; i++) {
      if (list[i].id === id) {
        index = i;
        break;
      }
    }
    var text = typeof description === 'string' ? description : '';
    if (index < 0) {
      return { description: text, images: list };
    }
    return {
      description: removeImagePlaceholder(text, index + 1),
      images: removeStagedImage(list, id)
    };
  }

  function unsavedEditImages(images, imageIds) {
    var list = ticketImages(images);
    var byId = {};
    list.forEach(function (image) {
      if (!Object.prototype.hasOwnProperty.call(byId, image.id)) {
        byId[image.id] = image;
      }
    });
    var orderedIds = [];
    var seenIds = {};
    if (Array.isArray(imageIds)) {
      imageIds.forEach(function (id) {
        if (typeof id !== 'string' || id === '' || seenIds[id]) {
          return;
        }
        seenIds[id] = true;
        orderedIds.push(id);
      });
    }
    if (orderedIds.length > 0) {
      return orderedIds.map(function (id) {
        if (Object.prototype.hasOwnProperty.call(byId, id)) {
          return byId[id];
        }
        return { id: id, filename: '', contentType: '', size: 0, url: imageUrl(id) };
      });
    }
    var result = [];
    var seen = {};
    list.forEach(function (image) {
      if (seen[image.id]) {
        return;
      }
      seen[image.id] = true;
      result.push(image);
    });
    return result;
  }

  function unsavedEditImageData(images) {
    var list = unsavedEditImages(images, null);
    return {
      imageIds: list.map(function (image) { return image.id; }),
      images: list
    };
  }

  function stagedImageIds(images) {
    return ticketImages(images).map(function (image) {
      return image.id;
    });
  }

  function imageUploadInFlight(pending) {
    return typeof pending === 'number' && isFinite(pending) && pending > 0;
  }

  function saveEligible(uploadPending, savePending) {
    return !imageUploadInFlight(uploadPending) && !savePending;
  }

  function imageEditingEligible(editable, pending) {
    return !!editable && !imageUploadInFlight(pending);
  }

  function newTicketUnsavedEditEligible(title, images) {
    var trimmedTitle = typeof title === 'string' ? title.trim() : '';
    return trimmedTitle !== '' || ticketImages(images).length > 0;
  }

  function selectionCopyText(selection, activeElement) {
    if (activeElement && (activeElement.tagName === 'INPUT' || activeElement.tagName === 'TEXTAREA') &&
        typeof activeElement.selectionStart === 'number' && typeof activeElement.selectionEnd === 'number') {
      var value = typeof activeElement.value === 'string' ? activeElement.value : '';
      if (activeElement.selectionEnd <= activeElement.selectionStart) {
        return '';
      }
      return value.slice(activeElement.selectionStart, activeElement.selectionEnd);
    }
    if (!selection || typeof selection.toString !== 'function') {
      return '';
    }
    return selection.toString();
  }

  function clipboardFiles(dt) {
    if (!dt) {
      return [];
    }
    var files = [];
    if (dt.items && dt.items.length) {
      for (var i = 0; i < dt.items.length; i++) {
        var item = dt.items[i];
        if (!item || item.kind !== 'file') {
          continue;
        }
        var file = item.getAsFile ? item.getAsFile() : null;
        if (file) {
          files.push(file);
        }
      }
    }
    if (files.length === 0 && dt.files && dt.files.length) {
      for (var j = 0; j < dt.files.length; j++) {
        if (dt.files[j]) {
          files.push(dt.files[j]);
        }
      }
    }
    return files;
  }

  function ticketImagesEqual(a, b) {
    var left = stagedImageIds(a);
    var right = stagedImageIds(b);
    if (left.length !== right.length) {
      return false;
    }
    for (var i = 0; i < left.length; i++) {
      if (left[i] !== right[i]) {
        return false;
      }
    }
    return true;
  }

  function imageChanges(base, current) {
    var baseList = ticketImages(base);
    var currentList = ticketImages(current);
    var baseIds = {};
    var currentIds = {};
    baseList.forEach(function (image) { baseIds[image.id] = true; });
    currentList.forEach(function (image) { currentIds[image.id] = true; });
    return {
      added: currentList.filter(function (image) { return !baseIds[image.id]; }),
      removed: baseList.filter(function (image) { return !currentIds[image.id]; })
    };
  }

  function imageFlow(config, hooks) {
    return {
      state: config.state,
      syncSaveState: config.syncSaveState,
      render: function () {
        config.render();
      },
      canEnqueue: function () {
        var editable = config.editable ? config.editable() : true;
        return imageEditingEligible(editable, config.state.pending);
      },
      canAccept: function (count) {
        return config.canAccept ? config.canAccept(count) : true;
      },
      captureInsertion: function () {
        return hooks.captureInsertion();
      },
      restoreFocus: function (task) {
        hooks.restoreFocus(task);
      },
      reset: function (images) {
        var state = config.state;
        state.generation++;
        state.pending = 0;
        state.queue = [];
        state.running = false;
        hooks.resetFileInput();
        config.setImages(ticketImages(images));
        config.render();
        config.syncSaveState();
      },
      onUploaded: function (image, task) {
        var images = addStagedImage(config.getImages(), image);
        config.setImages(images);
        hooks.insertPlaceholder(images.length, task);
        config.render();
        hooks.clearError();
        config.onChanged();
      },
      onError: function (err) {
        hooks.showError(err && err.message ? err.message : 'Upload failed');
      }
    };
  }

  function remoteCandidates(status) {
    if (!status || !Array.isArray(status.candidates)) {
      return [];
    }
    var result = [];
    status.candidates.forEach(function (candidate) {
      if (typeof candidate === 'string' && candidate && result.indexOf(candidate) === -1) {
        result.push(candidate);
      }
    });
    return result;
  }

  function remoteViewState(status) {
    if (!status || typeof status.local !== 'boolean') {
      return { visible: false, listening: false, enabled: false, disabled: true, hint: '', candidates: [] };
    }
    var candidates = remoteCandidates(status);
    if (!status.local) {
      return { visible: false, listening: false, enabled: false, disabled: true, hint: '', candidates: candidates };
    }
    var listening = status.remoteListening === true;
    if (!listening) {
      return { visible: true, listening: false, enabled: false, disabled: true, hint: REMOTE_DISABLED_HINT, candidates: candidates };
    }
    if (candidates.length === 0) {
      return { visible: true, listening: true, enabled: false, disabled: true, hint: REMOTE_NO_CANDIDATES_HINT, candidates: candidates };
    }
    return { visible: true, listening: true, enabled: status.enabled === true, disabled: false, hint: '', candidates: candidates };
  }

  function remoteSelectedBaseUrl(candidates, selected) {
    if (typeof selected === 'string' && selected && candidates.indexOf(selected) !== -1) {
      return selected;
    }
    return candidates.length > 0 ? candidates[0] : '';
  }

  function remoteLinkPayload(baseUrl) {
    return baseUrl ? { baseUrl: baseUrl } : {};
  }

  function remoteReissueNeeded(issuedBaseUrl, currentBaseUrl) {
    return issuedBaseUrl !== currentBaseUrl;
  }

  function remoteLinkUsedRefreshEligible(tab, view, signedOut) {
    return tab === TAB_REMOTE && !signedOut && !!view && view.visible === true && view.disabled === false && view.enabled === true;
  }

  function remoteLinkValidationFailed(err) {
    return !!err && err.code === REMOTE_VALIDATION_FAILED_CODE;
  }

  function remoteLinkRecoveryEligible(tab, view, signedOut) {
    return remoteLinkUsedRefreshEligible(tab, view, signedOut) &&
      Array.isArray(view.candidates) && view.candidates.length > 0;
  }

  function remoteAutoRefreshDelay(expiresAt, now) {
    if (typeof expiresAt !== 'number' || !isFinite(expiresAt)) {
      return null;
    }
    var delay = expiresAt - now - REMOTE_REFRESH_LEAD_MS;
    return delay > 0 ? delay : 0;
  }

  function remoteRemainingSeconds(expiresAt, now) {
    if (typeof expiresAt !== 'number' || !isFinite(expiresAt)) {
      return 0;
    }
    var ms = expiresAt - now;
    return ms > 0 ? Math.ceil(ms / 1000) : 0;
  }

  function formatRemoteCountdown(seconds) {
    if (typeof seconds !== 'number' || !isFinite(seconds) || seconds < 0) {
      seconds = 0;
    }
    var whole = Math.floor(seconds);
    var minutes = Math.floor(whole / 60);
    var rest = whole % 60;
    return minutes + ':' + (rest < 10 ? '0' : '') + rest;
  }

  function remoteSignOutVisible(status) {
    return !!status && status.local === false;
  }

  function remoteSessionRows(data) {
    var sessions = Array.isArray(data) ? data : (data && Array.isArray(data.sessions) ? data.sessions : []);
    var rows = [];
    sessions.forEach(function (session) {
      if (!session || typeof session.id !== 'string' || !session.id) {
        return;
      }
      var device = typeof session.userAgent === 'string' ? session.userAgent.trim() : '';
      var address = typeof session.remoteAddr === 'string' ? session.remoteAddr.trim() : '';
      rows.push({
        id: session.id,
        created: formatTime(session.createdAt),
        lastSeen: formatTime(session.lastSeenAt),
        device: device || 'Unknown Device',
        address: address || 'Unknown Address'
      });
    });
    return rows;
  }

  function remoteSessionTarget(session) {
    var device = session && typeof session.device === 'string' && session.device.trim() ? session.device.trim() : 'Unknown Device';
    var address = session && typeof session.address === 'string' && session.address.trim() ? session.address.trim() : 'Unknown Address';
    return device + ' at ' + address;
  }

  function remoteRevokeConfirm(session) {
    return {
      title: 'Revoke Remote Session',
      okLabel: 'Revoke',
      message: 'Revoke the Remote Session for ' + remoteSessionTarget(session) + '? That device loses access immediately.'
    };
  }

  function remoteRevokeAllConfirm(count) {
    var n = typeof count === 'number' && isFinite(count) && count > 0 ? Math.floor(count) : 0;
    var noun = n === 1 ? 'active Remote Session' : 'active Remote Sessions';
    return {
      title: 'Revoke All Remote Sessions',
      okLabel: 'Revoke All',
      message: 'Revoke all ' + n + ' ' + noun + '? Every remote device loses access immediately.'
    };
  }

  function remoteSignOutConfirm() {
    return {
      title: 'Sign Out',
      okLabel: 'Sign Out',
      message: 'Sign out this remote device? Its Remote Session is revoked and this device loses access immediately.'
    };
  }

  function remoteToggleConfirm(enabled) {
    if (enabled) {
      return {
        title: 'Enable Remote Access',
        okLabel: 'Enable',
        message: 'Allow Remote access on the local network? Remote devices need a One-time Link to sign in.'
      };
    }
    return {
      title: 'Disable Remote Access',
      okLabel: 'Disable',
      message: 'Disable Remote access? Every Remote Session is revoked and the active One-time Link is invalidated immediately.'
    };
  }

  function remoteAuthModeCountsDown(mode) {
    return mode === REMOTE_AUTH_MODE_ACTIVE || mode === REMOTE_AUTH_MODE_WARNING;
  }

  function remoteAuthModeBannered(mode) {
    return mode === REMOTE_AUTH_MODE_WARNING || mode === REMOTE_AUTH_MODE_EXPIRED;
  }

  function remoteAuthInitial() {
    return {
      enabled: false,
      local: false,
      mode: REMOTE_AUTH_MODE_INACTIVE,
      expiresAt: 0,
      retryPending: false,
      signOutPending: false,
      signedOut: false,
      bannerVisible: false,
      bannerMode: '',
      message: ''
    };
  }

  function remoteBannerMessage(state, now) {
    if (!state) {
      return '';
    }
    if (state.mode === REMOTE_AUTH_MODE_EXPIRED) {
      return REMOTE_EXPIRED_MESSAGE;
    }
    if (state.mode !== REMOTE_AUTH_MODE_WARNING) {
      return '';
    }
    return 'Remote session expires in ' + formatRemoteCountdown(remoteRemainingSeconds(state.expiresAt, now)) + REMOTE_WARNING_SUFFIX;
  }

  function remoteBannerTimerPlan(state, now) {
    if (!state || !state.enabled || state.local) {
      return null;
    }
    if (state.mode === REMOTE_AUTH_MODE_WARNING) {
      return { interval: true, delay: REMOTE_BANNER_TICK_MS };
    }
    if (state.mode === REMOTE_AUTH_MODE_ACTIVE &&
        typeof state.expiresAt === 'number' && isFinite(state.expiresAt) && state.expiresAt > 0) {
      var current = typeof now === 'number' && isFinite(now) ? now : Date.now();
      var untilWarning = state.expiresAt - REMOTE_WARNING_THRESHOLD_MS - current;
      return { interval: false, delay: untilWarning > 0 ? untilWarning : 0 };
    }
    return null;
  }

  function remoteAuthExpiryMode(expiresAt, now) {
    if (typeof expiresAt !== 'number' || !isFinite(expiresAt) || expiresAt <= 0) {
      return REMOTE_AUTH_MODE_ACTIVE;
    }
    var remaining = expiresAt - now;
    if (remaining <= 0) {
      return REMOTE_AUTH_MODE_EXPIRED;
    }
    if (remaining <= REMOTE_WARNING_THRESHOLD_MS) {
      return REMOTE_AUTH_MODE_WARNING;
    }
    return REMOTE_AUTH_MODE_ACTIVE;
  }

  function remoteAuthApplyExpiry(state, expiresAt, now, effects) {
    state.expiresAt = expiresAt;
    var mode = remoteAuthExpiryMode(expiresAt, now);
    if (mode === REMOTE_AUTH_MODE_EXPIRED && state.mode !== REMOTE_AUTH_MODE_EXPIRED) {
      effects.closeEvents = true;
      effects.flushDrafts = true;
    }
    state.mode = mode;
    return mode;
  }

  function remoteAuthTransition(current, event) {
    var state = {
      enabled: !!(current && current.enabled),
      local: !!(current && current.local),
      mode: current && typeof current.mode === 'string' && current.mode !== ''
        ? current.mode
        : (current && current.signedOut ? REMOTE_AUTH_MODE_SIGNED_OUT : REMOTE_AUTH_MODE_INACTIVE),
      expiresAt: current && typeof current.expiresAt === 'number' && isFinite(current.expiresAt) ? current.expiresAt : 0,
      retryPending: !!(current && current.retryPending),
      signOutPending: !!(current && current.signOutPending)
    };
    var now = event && typeof event.now === 'number' && isFinite(event.now) ? event.now : Date.now();
    var effects = {
      closeEvents: false,
      reopenEvents: false,
      refreshView: false,
      hideApp: false,
      showNotice: false,
      flushDrafts: false,
      signOutFailed: false,
      signOutErrorMessage: ''
    };
    var type = event && event.type;
    if (!state.local && state.mode !== REMOTE_AUTH_MODE_SIGNED_OUT) {
      if (type === REMOTE_AUTH_EVENT_STATUS) {
        var status = event.status;
        if (status && typeof status.local === 'boolean') {
          if (status.local) {
            state.local = true;
            state.enabled = false;
            state.mode = REMOTE_AUTH_MODE_INACTIVE;
            state.expiresAt = 0;
            state.retryPending = false;
            state.signOutPending = false;
          } else {
            state.enabled = true;
            var statusExpiresAt = typeof status.sessionExpiresAt === 'number' && isFinite(status.sessionExpiresAt)
              ? status.sessionExpiresAt
              : 0;
            remoteAuthApplyExpiry(state, statusExpiresAt, now, effects);
          }
        }
      } else if (type === REMOTE_AUTH_EVENT_TICK) {
        if (state.enabled && state.expiresAt > 0 && remoteAuthModeCountsDown(state.mode)) {
          remoteAuthApplyExpiry(state, state.expiresAt, now, effects);
        }
      } else if ((type === REMOTE_AUTH_EVENT_REQUEST || type === REMOTE_AUTH_EVENT_EVENT_ERROR_PROBE) && event.status === REMOTE_UNAUTHORIZED_STATUS) {
        state.enabled = true;
        if (state.mode !== REMOTE_AUTH_MODE_EXPIRED) {
          effects.closeEvents = true;
          effects.flushDrafts = true;
        }
        state.mode = REMOTE_AUTH_MODE_EXPIRED;
        state.expiresAt = 0;
      } else if (type === REMOTE_AUTH_EVENT_SIGN_OUT_START) {
        if (!state.signOutPending) {
          state.signOutPending = true;
        }
      } else if (type === REMOTE_AUTH_EVENT_SIGN_OUT_ERROR) {
        state.signOutPending = false;
        effects.signOutFailed = true;
        effects.signOutErrorMessage = event && typeof event.message === 'string' ? event.message : '';
      } else if (type === REMOTE_AUTH_EVENT_SIGN_OUT) {
        if (state.mode !== REMOTE_AUTH_MODE_SIGNED_OUT) {
          effects.flushDrafts = true;
        }
        state.enabled = true;
        state.mode = REMOTE_AUTH_MODE_SIGNED_OUT;
        state.expiresAt = 0;
        state.retryPending = false;
        state.signOutPending = false;
        effects.hideApp = true;
        effects.showNotice = true;
        effects.closeEvents = true;
        effects.signOutFailed = false;
        effects.signOutErrorMessage = '';
      } else if (type === REMOTE_AUTH_EVENT_RETRY_START) {
        if (remoteAuthModeBannered(state.mode) && !state.retryPending) {
          state.retryPending = true;
        }
      } else if (type === REMOTE_AUTH_EVENT_RETRY_ERROR) {
        state.retryPending = false;
      } else if (type === REMOTE_AUTH_EVENT_RETRY_RESULT) {
        state.retryPending = false;
        if (!event.ok) {
          if (event.status === REMOTE_UNAUTHORIZED_STATUS) {
            state.enabled = true;
            if (state.mode !== REMOTE_AUTH_MODE_EXPIRED) {
              effects.closeEvents = true;
              effects.flushDrafts = true;
            }
            state.mode = REMOTE_AUTH_MODE_EXPIRED;
            state.expiresAt = 0;
          }
        } else {
          var retryStatus = event.status;
          if (retryStatus && typeof retryStatus.local === 'boolean') {
            if (retryStatus.local) {
              state.local = true;
              state.enabled = false;
              state.mode = REMOTE_AUTH_MODE_INACTIVE;
              state.expiresAt = 0;
              state.retryPending = false;
              state.signOutPending = false;
            } else {
              state.enabled = true;
              var retryExpiresAt = typeof retryStatus.sessionExpiresAt === 'number' && isFinite(retryStatus.sessionExpiresAt)
                ? retryStatus.sessionExpiresAt
                : 0;
              remoteAuthApplyExpiry(state, retryExpiresAt, now, effects);
              if (remoteAuthModeCountsDown(state.mode)) {
                effects.reopenEvents = true;
                effects.refreshView = true;
              }
            }
          }
        }
      }
    }
    var bannerVisible = remoteAuthModeBannered(state.mode);
    var signedOut = state.mode === REMOTE_AUTH_MODE_SIGNED_OUT;
    return {
      enabled: state.enabled,
      local: state.local,
      mode: state.mode,
      expiresAt: state.expiresAt,
      retryPending: state.retryPending,
      signOutPending: state.signOutPending,
      signedOut: signedOut,
      bannerVisible: bannerVisible,
      bannerMode: bannerVisible ? state.mode : '',
      message: bannerVisible ? remoteBannerMessage(state, now) : '',
      closeEvents: effects.closeEvents,
      reopenEvents: effects.reopenEvents,
      refreshView: effects.refreshView,
      hideApp: effects.hideApp,
      showNotice: effects.showNotice,
      flushDrafts: effects.flushDrafts,
      signOutFailed: effects.signOutFailed,
      signOutErrorMessage: effects.signOutErrorMessage
    };
  }

  return {
    OP_EQ: OP_EQ,
    OP_DEL: OP_DEL,
    OP_INS: OP_INS,
    ACTION_EDIT: ACTION_EDIT,
    ACTION_RESTORE: ACTION_RESTORE,
    TAB_TICKETS: TAB_TICKETS,
    TAB_DELETED: TAB_DELETED,
    TAB_HOMES: TAB_HOMES,
    TAB_AGENTS: TAB_AGENTS,
    TAB_WORKERS: TAB_WORKERS,
    TAB_REMOTE: TAB_REMOTE,
    TAB_DIFF: TAB_DIFF,
    WORKER_STATE_RUNNING: WORKER_STATE_RUNNING,
    WORKER_STATE_WAITING: WORKER_STATE_WAITING,
    WORKER_STATE_IDLE: WORKER_STATE_IDLE,
    WORKER_STATE_STOPPED: WORKER_STATE_STOPPED,
    WORKER_ACTION_START: WORKER_ACTION_START,
    WORKER_ACTION_STOP: WORKER_ACTION_STOP,
    WORKER_PANEL_MODE_LIST: WORKER_PANEL_MODE_LIST,
    WORKER_PANEL_MODE_SPLIT: WORKER_PANEL_MODE_SPLIT,
    WORKER_PANEL_MODE_FOCUS: WORKER_PANEL_MODE_FOCUS,
    WORKER_DRAINING_PRESENTATION: WORKER_DRAINING_PRESENTATION,
    WORKER_SESSION_STATE_ACTIVE: WORKER_SESSION_STATE_ACTIVE,
    WORKER_SESSION_STATE_FINISH_REQUESTED: WORKER_SESSION_STATE_FINISH_REQUESTED,
    WORKER_SESSION_STATE_FINISHED: WORKER_SESSION_STATE_FINISHED,
    workerView: workerView,
    workerListView: workerListView,
    workerListData: workerListData,
    workersRefreshEligible: workersRefreshEligible,
    workerPanelPresentation: workerPanelPresentation,
    reconcileWorkerSelection: reconcileWorkerSelection,
    workerListUrl: workerListUrl,
    workerPager: workerPager,
    workerSessionsData: workerSessionsData,
    workerSessionsUrl: workerSessionsUrl,
    workerSessionView: workerSessionView,
    workerSessionsView: workerSessionsView,
    agentChatSplitHost: agentChatSplitHost,
    workerActionConfirm: workerActionConfirm,
    workerMarkerView: workerMarkerView,
    agentChatDiffBackTab: agentChatDiffBackTab,
    REMOTE_REFRESH_LEAD_MS: REMOTE_REFRESH_LEAD_MS,
    REMOTE_RETRY_MS: REMOTE_RETRY_MS,
    TRIGGER_EVENT: TRIGGER_EVENT,
    TRIGGER_OPEN: TRIGGER_OPEN,
    THEME_KEY: THEME_KEY,
    AGENT_SPLIT_WIDTH_KEY: AGENT_SPLIT_WIDTH_KEY,
    AGENT_SPLIT_DEFAULT_WIDTH_PX: AGENT_SPLIT_DEFAULT_WIDTH_PX,
    AGENT_SPLIT_MIN_LEFT_PX: AGENT_SPLIT_MIN_LEFT_PX,
    AGENT_SPLIT_RAIL_WIDTH_PX: AGENT_SPLIT_RAIL_WIDTH_PX,
    AGENT_SPLIT_RAIL_RELEASE_PX: AGENT_SPLIT_RAIL_RELEASE_PX,
    AGENT_SPLIT_MIN_RIGHT_PX: AGENT_SPLIT_MIN_RIGHT_PX,
    AGENT_SPLIT_HANDLE_GAP_PX: AGENT_SPLIT_HANDLE_GAP_PX,
    AGENT_SPLIT_KEYBOARD_STEP_PX: AGENT_SPLIT_KEYBOARD_STEP_PX,
    AGENT_SPLIT_KEY_LEFT: AGENT_SPLIT_KEY_LEFT,
    AGENT_SPLIT_KEY_RIGHT: AGENT_SPLIT_KEY_RIGHT,
    agentSplitStoredWidth: agentSplitStoredWidth,
    agentSplitWidthBounds: agentSplitWidthBounds,
    agentSplitIsRail: agentSplitIsRail,
    agentSplitClampWidth: agentSplitClampWidth,
    agentSplitKeyboardWidth: agentSplitKeyboardWidth,
    DIFF_SPLIT_WIDTH_KEY: DIFF_SPLIT_WIDTH_KEY,
    DIFF_SPLIT_COLLAPSED_KEY: DIFF_SPLIT_COLLAPSED_KEY,
    DIFF_SPLIT_MIN_SIDEBAR_PX: DIFF_SPLIT_MIN_SIDEBAR_PX,
    DIFF_SPLIT_MIN_PANE_PX: DIFF_SPLIT_MIN_PANE_PX,
    DIFF_SPLIT_HANDLE_GAP_PX: DIFF_SPLIT_HANDLE_GAP_PX,
    DIFF_SPLIT_COLLAPSED_WIDTH_PX: DIFF_SPLIT_COLLAPSED_WIDTH_PX,
    DIFF_SPLIT_COLLAPSE_RELEASE_PX: DIFF_SPLIT_COLLAPSE_RELEASE_PX,
    DIFF_SPLIT_KEYBOARD_STEP_PX: DIFF_SPLIT_KEYBOARD_STEP_PX,
    DIFF_SPLIT_KEY_LEFT: DIFF_SPLIT_KEY_LEFT,
    DIFF_SPLIT_KEY_RIGHT: DIFF_SPLIT_KEY_RIGHT,
    DIFF_SPLIT_KEY_ENTER: DIFF_SPLIT_KEY_ENTER,
    DIFF_SPLIT_KEY_SPACE: DIFF_SPLIT_KEY_SPACE,
    DIFF_SPLIT_KEY_ESCAPE: DIFF_SPLIT_KEY_ESCAPE,
    DIFF_SPLIT_EXPAND_GUARD_MS: DIFF_SPLIT_EXPAND_GUARD_MS,
    DIFF_BRANCH_KEYS: DIFF_BRANCH_KEYS,
    DIFF_BRANCH_TITLES: DIFF_BRANCH_TITLES,
    diffSplitStoredWidth: diffSplitStoredWidth,
    diffSplitWidthBounds: diffSplitWidthBounds,
    diffSplitDefaultWidth: diffSplitDefaultWidth,
    diffSplitClampWidth: diffSplitClampWidth,
    diffSplitReleaseCollapses: diffSplitReleaseCollapses,
    diffSplitExpandWidth: diffSplitExpandWidth,
    diffSplitCollapsedFlag: diffSplitCollapsedFlag,
    diffSplitCollapsedValue: diffSplitCollapsedValue,
    diffSplitKeyboardWidth: diffSplitKeyboardWidth,
    agentSplitKindLetter: agentSplitKindLetter,
    agentSplitWorkerLive: agentSplitWorkerLive,
    agentSplitRailTooltip: agentSplitRailTooltip,
    CONTEXT_LINES: CONTEXT_LINES,
    DEFAULT_LIST_PAGE_SIZE: DEFAULT_LIST_PAGE_SIZE,
    SCROLL_RELOAD_CHUNK_SIZE: SCROLL_RELOAD_CHUNK_SIZE,
    SCROLL_PREFETCH_MARGIN: SCROLL_PREFETCH_MARGIN,
    SPAWN_DEFAULT_AGENT: SPAWN_DEFAULT_AGENT,
    AGENT_CHAT_EVENT_DELTA: AGENT_CHAT_EVENT_DELTA,
    AGENT_CHAT_EVENT_REFRESH: AGENT_CHAT_EVENT_REFRESH,
    AGENT_CHAT_ENTRY_REFRESH_THROTTLE_MS: AGENT_CHAT_ENTRY_REFRESH_THROTTLE_MS,
    AGENT_CHAT_MODE_LIST: AGENT_CHAT_MODE_LIST,
    AGENT_CHAT_MODE_SPLIT: AGENT_CHAT_MODE_SPLIT,
    AGENT_CHAT_MODE_DIALOG: AGENT_CHAT_MODE_DIALOG,
    AGENT_CHAT_SELECTION_ACTION_DRAFT: AGENT_CHAT_SELECTION_ACTION_DRAFT,
    AGENT_CHAT_ROLE_USER: AGENT_CHAT_ROLE_USER,
    AGENT_CHAT_LOCAL_FILE_URI_PATTERN: AGENT_CHAT_LOCAL_FILE_URI_PATTERN,
    AGENT_CHAT_LOCAL_FILE_ALLOWED_URI_REGEXP: AGENT_CHAT_LOCAL_FILE_ALLOWED_URI_REGEXP,
    AGENT_CHAT_LOCAL_MARKDOWN_CONTENT_TYPE_PREFIX: AGENT_CHAT_LOCAL_MARKDOWN_CONTENT_TYPE_PREFIX,
    APPLICATION_JSON_CONTENT_TYPE_PREFIX: APPLICATION_JSON_CONTENT_TYPE_PREFIX,
    AGENT_CHAT_ROLE_ASSISTANT: AGENT_CHAT_ROLE_ASSISTANT,
    AGENT_CHAT_ROLE_COMPACTION: AGENT_CHAT_ROLE_COMPACTION,
    AGENT_CHAT_PART_TYPE_TEXT: AGENT_CHAT_PART_TYPE_TEXT,
    AGENT_CHAT_PART_TYPE_TOOL: AGENT_CHAT_PART_TYPE_TOOL,
    AGENT_CHAT_TOOL_STATUS_RUNNING: AGENT_CHAT_TOOL_STATUS_RUNNING,
    AGENT_CHAT_TOOL_STATUS_COMPLETED: AGENT_CHAT_TOOL_STATUS_COMPLETED,
    AGENT_CHAT_TOOL_STATUS_FAILED: AGENT_CHAT_TOOL_STATUS_FAILED,
    FORM_FIELD_TYPE_STRING: FORM_FIELD_TYPE_STRING,
    FORM_FIELD_TYPE_NUMBER: FORM_FIELD_TYPE_NUMBER,
    FORM_FIELD_TYPE_INTEGER: FORM_FIELD_TYPE_INTEGER,
    FORM_FIELD_TYPE_BOOLEAN: FORM_FIELD_TYPE_BOOLEAN,
    FORM_FIELD_TYPE_MULTISELECT: FORM_FIELD_TYPE_MULTISELECT,
    FORM_FIELD_TYPE_EXTERNAL: FORM_FIELD_TYPE_EXTERNAL,
    FORM_FIELD_FORMAT_EMAIL: FORM_FIELD_FORMAT_EMAIL,
    FORM_FIELD_FORMAT_URI: FORM_FIELD_FORMAT_URI,
    FORM_FIELD_FORMAT_DATE: FORM_FIELD_FORMAT_DATE,
    FORM_FIELD_FORMAT_DATE_TIME: FORM_FIELD_FORMAT_DATE_TIME,
    CELL_KIND_SELECT: CELL_KIND_SELECT,
    CELL_KIND_TEXT: CELL_KIND_TEXT,
    CELL_KIND_STATUS: CELL_KIND_STATUS,
    CELL_KIND_TIME: CELL_KIND_TIME,
    CELL_KIND_ACTIONS: CELL_KIND_ACTIONS,
    FIELDS: FIELDS,
    TICKET_TABLE_COLUMNS: TICKET_TABLE_COLUMNS,
    splitLines: splitLines,
    wrapDescription: wrapDescription,
    lineOps: lineOps,
    hunks: hunks,
    fieldRows: fieldRows,
    agentChatDiffPatchRows: agentChatDiffPatchRows,
    DIFF_MODE_NORMAL: DIFF_MODE_NORMAL,
    DIFF_MODE_BRANCH: DIFF_MODE_BRANCH,
    agentChatDiffUrl: agentChatDiffUrl,
    agentChatDiffMode: agentChatDiffMode,
    agentChatDiffRepositoriesUrl: agentChatDiffRepositoriesUrl,
    agentChatDiffBranchUrl: agentChatDiffBranchUrl,
    agentChatDiffRepositories: agentChatDiffRepositories,
    agentChatDiffBranchRepo: agentChatDiffBranchRepo,
    agentChatDiffBranchPair: agentChatDiffBranchPair,
    agentChatDiffBranchSelection: agentChatDiffBranchSelection,
    agentChatDiffStoreSelection: agentChatDiffStoreSelection,
    agentChatDiffReconcileSelections: agentChatDiffReconcileSelections,
    agentChatDiffButtonVisible: agentChatDiffButtonVisible,
    agentChatDiffErrorMessage: agentChatDiffErrorMessage,
    agentChatDiffFileCounts: agentChatDiffFileCounts,
    agentChatDiffFiles: agentChatDiffFiles,
    agentChatDiffStatusInitial: agentChatDiffStatusInitial,
    agentChatDiffStatusClass: agentChatDiffStatusClass,
    agentChatDiffTree: agentChatDiffTree,
    agentChatDiffFindFile: agentChatDiffFindFile,
    saveAction: saveAction,
    terminalEditError: terminalEditError,
    editResponseApplies: editResponseApplies,
    editRequestResolvesPending: editRequestResolvesPending,
    diffToggleVisible: diffToggleVisible,
    saveButtonVisible: saveButtonVisible,
    validTicketStatusDraft: validTicketStatusDraft,
    statusRetryTarget: statusRetryTarget,
    readyButtonVisible: readyButtonVisible,
    spawnControlVisible: spawnControlVisible,
    spawnErrorMessage: spawnErrorMessage,
    spawnRequestAction: spawnRequestAction,
    spawnPayload: spawnPayload,
    spawnBulkState: spawnBulkState,
    spawnBatchRequests: spawnBatchRequests,
    spawnEachRequests: spawnEachRequests,
    runSpawnRequests: runSpawnRequests,
    spawnSelectionAdd: spawnSelectionAdd,
    spawnSelectionRemove: spawnSelectionRemove,
    agentAttachmentView: agentAttachmentView,
    agentChatPresentation: agentChatPresentation,
    agentChatHasSelection: agentChatHasSelection,
    agentChatSelectionState: agentChatSelectionState,
    agentChatSelectionStep: agentChatSelectionStep,
    agentChatSessionSelected: agentChatSessionSelected,
    agentChatActivityReadTarget: agentChatActivityReadTarget,
    agentChatEventReadTarget: agentChatEventReadTarget,
    agentChatVisibilityReadTarget: agentChatVisibilityReadTarget,
    agentChatUnreadDotVisible: agentChatUnreadDotVisible,
    agentChatStatusKey: agentChatStatusKey,
    agentChatView: agentChatView,
    ticketOpenTab: ticketOpenTab,
    agentChatListView: agentChatListView,
    agentChatAutoOpenTarget: agentChatAutoOpenTarget,
    agentChatListUrl: agentChatListUrl,
    agentChatEntryUrl: agentChatEntryUrl,
    agentChatListData: agentChatListData,
    AGENT_CHAT_SECTIONS: AGENT_CHAT_SECTIONS,
    agentChatSection: agentChatSection,
    agentChatPager: agentChatPager,
    agentChatSectionPager: agentChatSectionPager,
    agentChatMergeSections: agentChatMergeSections,
    agentChatClampPage: agentChatClampPage,
    agentChatLoadPage: agentChatLoadPage,
    agentChatStatusSource: agentChatStatusSource,
    agentChatHeaderTitle: agentChatHeaderTitle,
    agentChatHeaderHome: agentChatHeaderHome,
    agentChatHeaderSubagentBadge: agentChatHeaderSubagentBadge,
    agentChatHeaderWorker: agentChatHeaderWorker,
    agentChatRemoveConfirm: agentChatRemoveConfirm,
    agentChatReleaseConfirm: agentChatReleaseConfirm,
    agentChatCloseTmuxState: agentChatCloseTmuxState,
    agentChatTerminalButtonState: agentChatTerminalButtonState,
    AGENT_CHAT_TERMINAL_ACTION_FOCUS: AGENT_CHAT_TERMINAL_ACTION_FOCUS,
    agentChatAbortState: agentChatAbortState,
    agentChatAbortPayload: agentChatAbortPayload,
    agentChatAbortRestoreAllowed: agentChatAbortRestoreAllowed,
    agentChatAbortErrorMessage: agentChatAbortErrorMessage,
    agentChatAbortOutcome: agentChatAbortOutcome,
    agentRowMenu: agentRowMenu,
    headerRefreshVisible: headerRefreshVisible,
    agentChatCloseTmuxConfirm: agentChatCloseTmuxConfirm,
    agentChatCloseTmuxErrorMessage: agentChatCloseTmuxErrorMessage,
    agentChatAttachErrorMessage: agentChatAttachErrorMessage,
    agentChatFocusErrorMessage: agentChatFocusErrorMessage,
    unknownSessionsUrl: unknownSessionsUrl,
    unknownSessionsData: unknownSessionsData,
    unknownSessionView: unknownSessionView,
    unknownSessionListView: unknownSessionListView,
    unknownSessionsDialogView: unknownSessionsDialogView,
    unknownSessionsErrorMessage: unknownSessionsErrorMessage,
    unknownSessionAttachUrl: unknownSessionAttachUrl,
    unknownSessionAttachState: unknownSessionAttachState,
    unknownSessionAttachErrorMessage: unknownSessionAttachErrorMessage,
    formatTokenCount: formatTokenCount,
    agentChatResponseDuration: agentChatResponseDuration,
    agentChatLastResponseUpdate: agentChatLastResponseUpdate,
    agentChatLastResponseView: agentChatLastResponseView,
    agentChatSessionUsageUpdate: agentChatSessionUsageUpdate,
    agentChatSessionUsageView: agentChatSessionUsageView,
    agentChatFooterLabelView: agentChatFooterLabelView,
    agentChatSkillsView: agentChatSkillsView,
    agentChatContextUsageView: agentChatContextUsageView,
    agentChatContextUsageUpdate: agentChatContextUsageUpdate,
    agentChatSubagentBadgeView: agentChatSubagentBadgeView,
    agentChatsChangedSessionIds: agentChatsChangedSessionIds,
    agentChatsRefreshEligible: agentChatsRefreshEligible,
    agentSummaryRefreshEligible: agentSummaryRefreshEligible,
    agentAttachmentsRefreshEligible: agentAttachmentsRefreshEligible,
    agentChatMessagesUrl: agentChatMessagesUrl,
    agentChatMessageTime: agentChatMessageTime,
    agentChatMessagesData: agentChatMessagesData,
    agentChatRevertFileView: agentChatRevertFileView,
    agentChatRevert: agentChatRevert,
    agentChatRevertView: agentChatRevertView,
    agentChatToolSummary: agentChatToolSummary,
    agentChatToolSummaryFull: agentChatToolSummaryFull,
    agentChatToolKey: agentChatToolKey,
    agentChatToolExpanded: agentChatToolExpanded,
    agentChatToolToggle: agentChatToolToggle,
    agentChatMergeMessages: agentChatMergeMessages,
    agentChatPruneQueuedMessages: agentChatPruneQueuedMessages,
    agentChatPrunePendingSends: agentChatPrunePendingSends,
    agentChatQueuedDisplayMessages: agentChatQueuedDisplayMessages,
    agentChatCancelRestoreText: agentChatCancelRestoreText,
    agentChatNewSendId: agentChatNewSendId,
    agentChatMergeSettledForms: agentChatMergeSettledForms,
    agentChatAttachSettledForms: agentChatAttachSettledForms,
    agentChatHasPendingQuestions: agentChatHasPendingQuestions,
    agentChatHasPendingPermissions: agentChatHasPendingPermissions,
    agentChatHasPendingInput: agentChatHasPendingInput,
    agentChatInputDisabled: agentChatInputDisabled,
    agentChatDraftState: agentChatDraftState,
    agentChatDraftKey: agentChatDraftKey,
    agentChatDraftPayload: agentChatDraftPayload,
    agentChatDraftShouldClear: agentChatDraftShouldClear,
    agentChatDraftRestore: agentChatDraftRestore,
    agentChatDraftPruneImages: agentChatDraftPruneImages,
    agentChatImageMissing: agentChatImageMissing,
    AGENT_CHAT_DRAFT_SESSION_PREFIX: AGENT_CHAT_DRAFT_SESSION_PREFIX,
    AGENT_CHAT_DRAFT_HOME_PREFIX: AGENT_CHAT_DRAFT_HOME_PREFIX,
    agentChatFirstMessagePayload: agentChatFirstMessagePayload,
    agentChatFirstMessageOutcome: agentChatFirstMessageOutcome,
    agentChatSendText: agentChatSendText,
    agentChatSendIsPrompt: agentChatSendIsPrompt,
    agentChatExitAction: agentChatExitAction,
    agentChatExitSwitchTarget: agentChatExitSwitchTarget,
    agentChatSendDisplayText: agentChatSendDisplayText,
    agentChatSendPayload: agentChatSendPayload,
    agentChatComposerCheck: agentChatComposerCheck,
    agentChatSendErrorMessage: agentChatSendErrorMessage,
    agentChatSendState: agentChatSendState,
    agentChatSendOutcome: agentChatSendOutcome,
    agentChatComposerResult: agentChatComposerResult,
    agentChatComposerKeyAction: agentChatComposerKeyAction,
    agentChatKeyboardDismiss: agentChatKeyboardDismiss,
    agentChatCommandsUrl: agentChatCommandsUrl,
    agentChatCommandsData: agentChatCommandsData,
    agentChatCommandQuery: agentChatCommandQuery,
    agentChatCommandSuggestions: agentChatCommandSuggestions,
    agentChatCommandKeyAction: agentChatCommandKeyAction,
    agentChatCommandIndex: agentChatCommandIndex,
    agentChatCommandSelected: agentChatCommandSelected,
    agentChatCommandSelectionText: agentChatCommandSelectionText,
    agentChatModelPickerData: agentChatModelPickerData,
    agentChatModelPickerFilter: agentChatModelPickerFilter,
    agentChatModelPickerGroups: agentChatModelPickerGroups,
    agentChatModelPickerCurrent: agentChatModelPickerCurrent,
    agentChatModelPickerSelected: agentChatModelPickerSelected,
    agentChatModelPickerKeyAction: agentChatModelPickerKeyAction,
    agentChatModelPickerEscapeAction: agentChatModelPickerEscapeAction,
    agentChatModelSwitchPayload: agentChatModelSwitchPayload,
    agentChatModelSwitchErrorMessage: agentChatModelSwitchErrorMessage,
    agentChatMessageCompletions: agentChatMessageCompletions,
    agentChatSuggestionAction: agentChatSuggestionAction,
    agentChatCompletionView: agentChatCompletionView,
    agentChatEventPayload: agentChatEventPayload,
    agentChatEventMatches: agentChatEventMatches,
    agentChatEmptyLive: agentChatEmptyLive,
    agentChatApplyDelta: agentChatApplyDelta,
    agentChatLiveMessages: agentChatLiveMessages,
    agentChatPruneLive: agentChatPruneLive,
    agentChatMergeLiveMessages: agentChatMergeLiveMessages,
    agentChatLoadOlderDue: agentChatLoadOlderDue,
    agentChatLoadOlderWaitMs: agentChatLoadOlderWaitMs,
    agentChatScrollAnchor: agentChatScrollAnchor,
    agentChatAtBottom: agentChatAtBottom,
    agentChatQuestionStartScrollTop: agentChatQuestionStartScrollTop,
    agentChatRestoredScrollTop: agentChatRestoredScrollTop,
    agentChatPrevUserScrollTop: agentChatPrevUserScrollTop,
    agentChatScrolledUpOneViewport: agentChatScrolledUpOneViewport,
    agentChatJumpPillState: agentChatJumpPillState,
    agentChatReconcileJumpCount: agentChatReconcileJumpCount,
    agentChatButtonState: agentChatButtonState,
    agentChatErrorView: agentChatErrorView,
    markdownHtml: markdownHtml,
    agentChatRenderSignature: agentChatRenderSignature,
    agentChatFormView: agentChatFormView,
    agentChatFormDefaultValues: agentChatFormDefaultValues,
    agentChatFormHasValue: agentChatFormHasValue,
    agentChatFormActiveFields: agentChatFormActiveFields,
    agentChatFormPager: agentChatFormPager,
    agentChatFormAdvanceIndex: agentChatFormAdvanceIndex,
    agentChatFormOtherValueKeyAction: agentChatFormOtherValueKeyAction,
    agentChatFormErrorTargetIndex: agentChatFormErrorTargetIndex,
    agentChatFormFieldActive: agentChatFormFieldActive,
    agentChatFormBuildAnswer: agentChatFormBuildAnswer,
    agentChatFormSafeUrl: agentChatFormSafeUrl,
    agentChatFormErrorMessage: agentChatFormErrorMessage,
    agentChatPermissionView: agentChatPermissionView,
    agentChatPermissionList: agentChatPermissionList,
    agentChatPermissionPager: agentChatPermissionPager,
    agentChatPermissionCardView: agentChatPermissionCardView,
    agentChatPermissionReplyPayload: agentChatPermissionReplyPayload,
    agentChatPermissionErrorMessage: agentChatPermissionErrorMessage,
    agentChatPermissionReplyOutcome: agentChatPermissionReplyOutcome,
    sessionStatusPresentation: sessionStatusPresentation,
    agentSummaryBarView: agentSummaryBarView,
    loadAgentSummary: loadAgentSummary,
    agentSessionStatusView: agentSessionStatusView,
    agentRowSessionStatusView: agentRowSessionStatusView,
    agentShowButtonState: agentShowButtonState,
    agentShowRequestAction: agentShowRequestAction,
    agentShowErrorMessage: agentShowErrorMessage,
    agentAttachmentsChangedTicketIds: agentAttachmentsChangedTicketIds,
    spawnRowSelection: spawnRowSelection,
    reconcileSpawnSelection: reconcileSpawnSelection,
    RECURRENCE_OPTIONS: RECURRENCE_OPTIONS,
    RECURRENCE_WEEKDAYS: RECURRENCE_WEEKDAYS,
    RECURRENCE_MONTH_DAYS: RECURRENCE_MONTH_DAYS,
    recurrencePreset: recurrencePreset,
    recurrencePresetLabel: recurrencePresetLabel,
    recurrenceForcesDraft: recurrenceForcesDraft,
    recurrenceWeekday: recurrenceWeekday,
    recurrenceWeekdayLabel: recurrenceWeekdayLabel,
    recurrenceMonthDay: recurrenceMonthDay,
    recurrenceTime: recurrenceTime,
    recurrenceTimeMinutes: recurrenceTimeMinutes,
    recurrenceData: recurrenceData,
    recurrenceFieldsEqual: recurrenceFieldsEqual,
    recurrencePayload: recurrencePayload,
    recurrenceValidationError: recurrenceValidationError,
    recurrenceEnsureSchedule: recurrenceEnsureSchedule,
    recurrenceFormValues: recurrenceFormValues,
    recurrenceEditVisible: recurrenceEditVisible,
    recurrenceEditable: recurrenceEditable,
    recurrenceRepeatDayText: recurrenceRepeatDayText,
    recurrenceView: recurrenceView,
    recurrenceWindowText: recurrenceWindowText,
    recurrenceNextText: recurrenceNextText,
    recurrenceIndicatorText: recurrenceIndicatorText,
    fieldsMatch: fieldsMatch,
    rowActions: rowActions,
    unreadBadgeView: unreadBadgeView,
    prioritizedMarkerView: prioritizedMarkerView,
    statusGroups: statusGroups,
    titleTooltip: titleTooltip,
    ticketTableRow: ticketTableRow,
    ticketListUrl: ticketListUrl,
    TICKET_BOARD_STATUS_ORDER: TICKET_BOARD_STATUS_ORDER,
    ticketBoardColumns: ticketBoardColumns,
    ticketBoardColumnUrl: ticketBoardColumnUrl,
    ticketListAppend: ticketListAppend,
    ticketGroupPager: ticketGroupPager,
    ticketScrollNextPage: ticketScrollNextPage,
    ticketScrollComplete: ticketScrollComplete,
    ticketScrollCanLoad: ticketScrollCanLoad,
    ticketScrollClampExtent: ticketScrollClampExtent,
    ticketScrollReloadPlan: ticketScrollReloadPlan,
    ticketBoardFilterKey: ticketBoardFilterKey,
    ticketBoardResponseApplies: ticketBoardResponseApplies,
    ticketFiltersActive: ticketFiltersActive,
    resetTicketFilters: resetTicketFilters,
    ticketSearchPlaceholder: ticketSearchPlaceholder,
    autoRefreshEligible: autoRefreshEligible,
    refreshErrorVisible: refreshErrorVisible,
    backdropCloseEligible: backdropCloseEligible,
    createDialogStack: createDialogStack,
    dialogBlocksCancel: dialogBlocksCancel,
    escapeKeyAction: escapeKeyAction,
    agentChatEscapeArmed: agentChatEscapeArmed,
    agentChatEscapeAction: agentChatEscapeAction,
    formatTime: formatTime,
    formatShortTime: formatShortTime,
    formatShortDate: formatShortDate,
    commentPanel: commentPanel,
    commentAppendPayload: commentAppendPayload,
    commentUpdatePayload: commentUpdatePayload,
    commentDeletePayload: commentDeletePayload,
    commentDeleteConfirm: commentDeleteConfirm,
    commentActionsOpenId: commentActionsOpenId,
    commentActionsEscapeAction: commentActionsEscapeAction,
    commentEditStart: commentEditStart,
    commentEditResult: commentEditResult,
    commentMaxImages: commentMaxImages,
    imageLimitMessage: imageLimitMessage,
    commentComposerCheck: commentComposerCheck,
    commentImageLimitExceeded: commentImageLimitExceeded,
    commentComposerResult: commentComposerResult,
    loadTicketComments: loadTicketComments,
    homeOptionSearchKeyword: homeOptionSearchKeyword,
    homeOptionSearchEligible: homeOptionSearchEligible,
    homeOptionListUrl: homeOptionListUrl,
    homeOptionListData: homeOptionListData,
    homeOptionRenameConfirm: homeOptionRenameConfirm,
    homeOptionDeleteConfirm: homeOptionDeleteConfirm,
    homeOptionMaxWorkers: homeOptionMaxWorkers,
    homeOptionMaxWorkersValue: homeOptionMaxWorkersValue,
    HOME_OPTION_DEFAULT_MAX_WORKERS: HOME_OPTION_DEFAULT_MAX_WORKERS,
    homeOptionPayload: homeOptionPayload,
    homeOptionFormUnchanged: homeOptionFormUnchanged,
    homeOptionAbsolutePath: homeOptionAbsolutePath,
    homeOptionExtraPrompt: homeOptionExtraPrompt,
    homeOptionRowKey: homeOptionRowKey,
    homeOptionChatButtonState: homeOptionChatButtonState,
    homeOptionTicketButtonState: homeOptionTicketButtonState,
    homeOptionCopyPrefill: homeOptionCopyPrefill,
    homeAutocompleteUrl: homeAutocompleteUrl,
    homeAutocompleteTopUrl: homeAutocompleteTopUrl,
    homeAutocompleteRequest: homeAutocompleteRequest,
    homeAutocompleteNote: homeAutocompleteNote,
    homeAutocompleteDisplayState: homeAutocompleteDisplayState,
    HOME_AUTOCOMPLETE_MODE_HINT: HOME_AUTOCOMPLETE_MODE_HINT,
    HOME_AUTOCOMPLETE_MODE_TOP: HOME_AUTOCOMPLETE_MODE_TOP,
    homeAutocompleteSuggestions: homeAutocompleteSuggestions,
    homeFilterOptions: homeFilterOptions,
    reconcileHomeFilter: reconcileHomeFilter,
    homeFilterVisible: homeFilterVisible,
    homeFilterButtonState: homeFilterButtonState,
    homeFilterMenuItems: homeFilterMenuItems,
    homeAutocompleteKeyAction: homeAutocompleteKeyAction,
    homeAutocompleteIndex: homeAutocompleteIndex,
    homeAutocompleteSelected: homeAutocompleteSelected,
    HOME_SELECT_MESSAGE: HOME_SELECT_MESSAGE,
    HOME_SELECT_ADD_FIRST_MESSAGE: HOME_SELECT_ADD_FIRST_MESSAGE,
    HOME_AUTOCOMPLETE_PAGE_SIZE: HOME_AUTOCOMPLETE_PAGE_SIZE,
    homePickSelect: homePickSelect,
    homePickAfterInput: homePickAfterInput,
    homePickSubmitState: homePickSubmitState,
    homePickPrefill: homePickPrefill,
    homePickEditPrefill: homePickEditPrefill,
    homePickEditDraftCommitted: homePickEditDraftCommitted,
    homePickSuggestions: homePickSuggestions,
    homeOptionNextPage: homeOptionNextPage,
    homePickZeroActive: homePickZeroActive,
    homePickCreateState: homePickCreateState,
    imageUrl: imageUrl,
    imagePlaceholder: imagePlaceholder,
    imagePlaceholderLabels: imagePlaceholderLabels,
    imageSelectionInsertion: imageSelectionInsertion,
    insertImagePlaceholders: insertImagePlaceholders,
    insertNewline: insertNewline,
    shouldRestoreDescriptionFocus: shouldRestoreDescriptionFocus,
    matchesCtrlJ: matchesCtrlJ,
    matchesCtrlC: matchesCtrlC,
    removeImagePlaceholder: removeImagePlaceholder,
    ticketImages: ticketImages,
    agentChatLocalFiles: agentChatLocalFiles,
    unsavedEditImages: unsavedEditImages,
    unsavedEditImageData: unsavedEditImageData,
    addStagedImage: addStagedImage,
    removeStagedImage: removeStagedImage,
    removeStagedImageWithPlaceholder: removeStagedImageWithPlaceholder,
    stagedImageIds: stagedImageIds,
    imageUploadInFlight: imageUploadInFlight,
    imageEditingEligible: imageEditingEligible,
    saveEligible: saveEligible,
    newTicketUnsavedEditEligible: newTicketUnsavedEditEligible,
    creatableStatusOptions: creatableStatusOptions,
    defaultNewTicketStatus: defaultNewTicketStatus,
    normalizeFollowUpOf: normalizeFollowUpOf,
    followUpReferenceLabel: followUpReferenceLabel,
    followUpButtonState: followUpButtonState,
    followUpCreateDialogState: followUpCreateDialogState,
    followUpViewLink: followUpViewLink,
    clipboardFiles: clipboardFiles,
    selectionCopyText: selectionCopyText,
    ticketImagesEqual: ticketImagesEqual,
    imageChanges: imageChanges,
    imageFlow: imageFlow,
    resolveTheme: resolveTheme,
    toggleTheme: toggleTheme,
    themeLabel: themeLabel,
    themeIcon: themeIcon,
    statusTone: statusTone,
    remoteViewState: remoteViewState,
    remoteSelectedBaseUrl: remoteSelectedBaseUrl,
    remoteLinkPayload: remoteLinkPayload,
    remoteReissueNeeded: remoteReissueNeeded,
    remoteAutoRefreshDelay: remoteAutoRefreshDelay,
    remoteRemainingSeconds: remoteRemainingSeconds,
    formatRemoteCountdown: formatRemoteCountdown,
    remoteSignOutVisible: remoteSignOutVisible,
    remoteSessionRows: remoteSessionRows,
    remoteRevokeConfirm: remoteRevokeConfirm,
    remoteRevokeAllConfirm: remoteRevokeAllConfirm,
    remoteSignOutConfirm: remoteSignOutConfirm,
    remoteToggleConfirm: remoteToggleConfirm,
    REMOTE_SIGNED_OUT_MESSAGE: REMOTE_SIGNED_OUT_MESSAGE,
    REMOTE_EXPIRED_MESSAGE: REMOTE_EXPIRED_MESSAGE,
    REMOTE_WARNING_THRESHOLD_MS: REMOTE_WARNING_THRESHOLD_MS,
    REMOTE_UNAUTHORIZED_STATUS: REMOTE_UNAUTHORIZED_STATUS,
    REMOTE_VALIDATION_FAILED_CODE: REMOTE_VALIDATION_FAILED_CODE,
    REMOTE_AUTH_MODE_INACTIVE: REMOTE_AUTH_MODE_INACTIVE,
    REMOTE_AUTH_MODE_ACTIVE: REMOTE_AUTH_MODE_ACTIVE,
    REMOTE_AUTH_MODE_WARNING: REMOTE_AUTH_MODE_WARNING,
    REMOTE_AUTH_MODE_EXPIRED: REMOTE_AUTH_MODE_EXPIRED,
    REMOTE_AUTH_MODE_SIGNED_OUT: REMOTE_AUTH_MODE_SIGNED_OUT,
    REMOTE_AUTH_EVENT_STATUS: REMOTE_AUTH_EVENT_STATUS,
    REMOTE_AUTH_EVENT_TICK: REMOTE_AUTH_EVENT_TICK,
    REMOTE_AUTH_EVENT_REQUEST: REMOTE_AUTH_EVENT_REQUEST,
    REMOTE_AUTH_EVENT_EVENT_ERROR_PROBE: REMOTE_AUTH_EVENT_EVENT_ERROR_PROBE,
    REMOTE_AUTH_EVENT_RETRY_START: REMOTE_AUTH_EVENT_RETRY_START,
    REMOTE_AUTH_EVENT_RETRY_ERROR: REMOTE_AUTH_EVENT_RETRY_ERROR,
    REMOTE_AUTH_EVENT_RETRY_RESULT: REMOTE_AUTH_EVENT_RETRY_RESULT,
    REMOTE_AUTH_EVENT_SIGN_OUT_START: REMOTE_AUTH_EVENT_SIGN_OUT_START,
    REMOTE_AUTH_EVENT_SIGN_OUT_ERROR: REMOTE_AUTH_EVENT_SIGN_OUT_ERROR,
    REMOTE_AUTH_EVENT_SIGN_OUT: REMOTE_AUTH_EVENT_SIGN_OUT,
    remoteAuthInitial: remoteAuthInitial,
    remoteBannerMessage: remoteBannerMessage,
    remoteBannerTimerPlan: remoteBannerTimerPlan,
    remoteAuthTransition: remoteAuthTransition,
    remoteLinkUsedRefreshEligible: remoteLinkUsedRefreshEligible,
    remoteLinkValidationFailed: remoteLinkValidationFailed,
    remoteLinkRecoveryEligible: remoteLinkRecoveryEligible
  };
});
