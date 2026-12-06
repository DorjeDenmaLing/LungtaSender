// denma: signs out after a while without activity (cmd/denma_idle.go): a warning first, then signing in again keeps the page.

const PING_EVERY = 60 * 1000;
const WARN_AT = 2 * 60 * 1000;
const CHECK_EVERY = 5 * 1000;
const RETRY_AFTER = 10 * 1000; // after a ping that failed
const TIMEOUT = 15 * 1000;
const POPUP = 'denma-signin';
const KEY_PING = 'denma-idle-ping'; // when a tab last recorded activity
const KEY_BACK = 'denma-idle-back'; // when a page last loaded signed in
const ACTIVITY = ['pointerdown', 'keydown', 'wheel', 'touchstart'];

const fetchAPI = window.fetch.bind(window); // with the page's center (denma-place.js)
const framed = window.top !== window; // a frame only records activity; its page warns
let armed = false;
let limit = 0;
let signin = '/login';
let deadline = 0;
let lastCheck = 0;
let pingTimer = null;
let pinging = false;
let lastTry = 0;
let warnDialog = null;
let outDialog = null;
let popup = null;
let popupUntil = 0;
let changed = false; // a field changed, or a file pasted or dropped, since the page loaded or an editor saved

const store = {
  get: (k) => Number(localStorage.getItem(k)) || 0,
  set: (k, v) => { try { localStorage.setItem(k, String(v)); } catch (e) { } },
};

function apiURL() {
  const c = window._LM_CONFIG || {};
  let root = '';
  if (typeof c.admin_root === 'string') {
    root = c.admin_root;
  } else {
    try { root = new URL(c.root_url).pathname.replace(/\/+$/, ''); } catch (e) { }
  }
  return `${root}/api/denma/active`;
}

// How long is left; a POST records activity first. Null once signed out, undefined on an error.
async function status(method = 'GET') {
  lastCheck = Date.now();
  try {
    const resp = await fetchAPI(apiURL(), {
      method, keepalive: method === 'POST', signal: AbortSignal.timeout(TIMEOUT), headers: { Accept: 'application/json' },
    });
    if (resp.status === 401 || resp.status === 403) {
      return null;
    }
    if (!resp.ok) {
      return undefined;
    }
    const { data } = await resp.json();
    limit = data.limit * 1000;
    signin = data.signin || signin;
    deadline = Date.now() + data.remaining * 1000;
    return data;
  } catch (e) {
    return undefined;
  }
}

async function ping() {
  clearTimeout(pingTimer);
  pingTimer = null;
  if (pinging) {
    return;
  }
  pinging = true;
  lastTry = Date.now();
  const d = await status('POST');
  pinging = false;
  if (framed) {
    if (d) {
      store.set(KEY_PING, Date.now());
    } else if (d === null) {
      armed = false;
    }
  } else if (d === null) {
    signedOut();
  } else if (d) {
    store.set(KEY_PING, Date.now());
    closeWarning();
  }
}

// A click, key or scroll: recorded at most once a minute, by whichever tab; after a failure, every few seconds.
function onActivity(e) {
  if (!armed || outDialog || !e.isTrusted || Date.now() - lastTry < RETRY_AFTER) {
    return;
  }
  const wait = store.get(KEY_PING) + PING_EVERY - Date.now();
  if (warnDialog || wait <= 0) {
    ping();
  } else if (!pingTimer) {
    pingTimer = setTimeout(ping, wait);
  }
}

// The dialog of a template in the page (partials/denma/idle.html), shown; one not shown without it.
function dialog(id, onClick) {
  const tpl = document.getElementById(id);
  if (!tpl) {
    return document.createElement('dialog');
  }
  const dlg = tpl.content.firstElementChild.cloneNode(true);
  dlg.querySelector('button').addEventListener('click', onClick);
  dlg.addEventListener('cancel', (e) => e.preventDefault());
  document.body.append(dlg);
  dlg.showModal();
  return dlg;
}

function mmss(ms) {
  const s = Math.max(0, Math.ceil(ms / 1000));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
}

function showWarning() {
  if (!warnDialog && !outDialog) {
    warnDialog = dialog('denma-idle-warning', ping);
  }
  if (warnDialog) {
    warnDialog.querySelector('[data-idle-left]').textContent = mmss(deadline - Date.now());
  }
}

function closeWarning() {
  warnDialog?.close();
  warnDialog?.remove();
  warnDialog = null;
}

// Whether the page may hold something not saved: a change since it loaded or an editor saved, or an editor's own check (denma-unsaved.js).
function unsaved() {
  return changed || (window.denmaDirtyChecks || []).some((f) => f());
}
window.denmaIdleSaved = () => { changed = false; };

// The sign-in page, coming back to this page (only its path is kept).
function signinHere() {
  const u = new URL(signin, window.location.href);
  const next = u.searchParams.get('next') || '';
  if (/\/open$/.test(next)) {
    const rest = window.location.pathname.replace(/^\/c\/[^/]+\/admin\/?/, '');
    u.searchParams.set('next', rest && rest !== window.location.pathname ? `${next}/${rest}` : next);
  } else {
    u.searchParams.set('next', window.location.pathname);
  }
  return u.pathname + u.search;
}

// Signed out: the page stays under a dialog; signing in again keeps it if something isn't saved, or else goes to sign in and back.
function signedOut() {
  closeWarning();
  if (outDialog) {
    return;
  }
  clearTimeout(pingTimer);
  pingTimer = null;
  const keep = unsaved();
  const open = () => {
    if (!keep) {
      window.denmaLeaving = true;
      window.location.href = signinHere();
      return;
    }
    popup = window.open(signin, POPUP, 'popup,width=520,height=760');
    if (!popup) {
      window.open(signin, '_blank');
    }
    popupUntil = Date.now() + 10 * 60 * 1000;
  };
  outDialog = dialog('denma-idle-signed-out', open);
  outDialog?.querySelector(keep ? '[data-idle-back]' : '[data-idle-keep]')?.remove();
  const mins = Math.round(limit / 60000);
  const why = outDialog?.querySelector('[data-idle-why]');
  if (why && mins && Date.now() >= deadline - CHECK_EVERY) {
    why.querySelector('[data-idle-mins]').textContent = mins;
  } else if (why) {
    why.textContent = 'You were signed out.';
  }
}

// Signed in again (in the sign-in window or another tab): the dialog goes.
async function checkBack() {
  if (!outDialog) {
    return;
  }
  if (await status()) {
    outDialog?.close();
    outDialog?.remove();
    outDialog = null;
    try { popup?.close(); } catch (e) { }
    popup = null;
    popupUntil = 0;
  }
}

// Each second: the warning near the end; checks the server at most every few seconds.
async function tick() {
  if (!armed) {
    return;
  }
  const due = Date.now() - lastCheck >= CHECK_EVERY;
  if (outDialog) {
    // While the sign-in window may be open; otherwise when the tab is shown or another signs in.
    if (due && Date.now() < popupUntil) {
      checkBack();
    }
    return;
  }
  const left = deadline - Date.now();
  if (left > WARN_AT) {
    closeWarning();
    return;
  }
  if ((!warnDialog || left <= 0) && due) {
    const d = await status();
    if (d === null) {
      signedOut();
      return;
    }
  }
  if (deadline - Date.now() <= WARN_AT) {
    showWarning();
  } else {
    closeWarning();
  }
}

// Another tab recorded activity, or signed in again.
window.addEventListener('storage', (e) => {
  if (!armed || framed) {
    return;
  }
  if (e.key === KEY_PING && limit && !outDialog) {
    // Warning: asks the server, as this tab's session may have less left; otherwise counts from the ping.
    if (warnDialog) {
      status().then((d) => (d === null ? signedOut() : tick()));
    } else {
      deadline = Math.max(deadline, store.get(KEY_PING) + limit);
    }
  } else if (e.key === KEY_BACK) {
    checkBack();
  }
});

// Leaving the page: activity not yet recorded is, now.
window.addEventListener('pagehide', () => {
  if (armed && pingTimer) {
    ping();
  }
});

// The tab shown again: how long is left, as the server has it.
document.addEventListener('visibilitychange', async () => {
  if (!armed || framed || document.hidden) {
    return;
  }
  if (outDialog) {
    checkBack();
  } else if ((await status()) === null) {
    signedOut();
  } else {
    tick();
  }
});

// An API request refused because the session ended: the dialog.
window.fetch = async (input, init) => {
  const resp = await fetchAPI(input, init);
  if (armed && !framed && resp.status === 403 && !outDialog && Date.now() - lastCheck >= CHECK_EVERY) {
    const url = new URL(input instanceof Request ? input.url : String(input), window.location.href);
    if (url.origin === window.location.origin && /\/api(\/|$)/.test(url.pathname)) {
      status().then((d) => { if (d === null) { signedOut(); } });
    }
  }
  return resp;
};

['input', 'change', 'paste', 'drop'].forEach((t) => document.addEventListener(t, (e) => {
  if (!e.target?.closest?.('.denma-idle')) {
    changed = true;
  }
}, true));

(async () => {
  if (!(await status())) {
    return; // not signed in
  }
  armed = true;
  ACTIVITY.forEach((ev) => window.addEventListener(ev, onActivity, { capture: true, passive: true }));
  if (framed) {
    return;
  }
  store.set(KEY_BACK, Date.now());
  // The sign-in window, signed in again, closes, unless a page asks something first.
  if (window.name === POPUP && window.opener && !/\/denma-twofa/.test(window.location.pathname)) {
    window.close();
  }
  setInterval(tick, 1000);
})();
