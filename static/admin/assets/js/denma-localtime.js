// denma: dates the server writes (<time data-denma-local>, cmd/denma_localtime.go) in the reader's time zone.
const days = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const pad = (n) => String(n).padStart(2, '0');

// The server's formats: "Thu, 03 Dec 2026", "Thu, 03 Dec 2026, 15:01", "15:01", "December 03, 2026".
export const denmaTimeFormats = {
  date: (d) => `${days[d.getDay()]}, ${pad(d.getDate())} ${months[d.getMonth()]} ${d.getFullYear()}`,
  datetime: (d) => `${denmaTimeFormats.date(d)}, ${pad(d.getHours())}:${pad(d.getMinutes())}`,
  time: (d) => `${pad(d.getHours())}:${pad(d.getMinutes())}`,
  long: (d) => d.toLocaleDateString('en-US', { month: 'long', day: '2-digit', year: 'numeric' }),
};

// denmaLocalDate is an ISO time in the reader's time zone, in one of the formats.
export function denmaLocalDate(iso, kind = 'datetime') {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? '' : denmaTimeFormats[kind](d);
}

function localize(el) {
  const kind = el.dataset.denmaLocal;
  const d = new Date(el.getAttribute('datetime'));
  delete el.dataset.denmaLocal;
  if (!denmaTimeFormats[kind] || Number.isNaN(d.getTime())) {
    return;
  }
  el.textContent = denmaTimeFormats[kind](d);
  if (!el.title) {
    try {
      el.title = d.toLocaleString([], {
        weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', hour: 'numeric', minute: '2-digit', timeZoneName: 'short',
      });
    } catch (e) { }
  }
}

function localizeIn(root) {
  if (root.matches?.('time[data-denma-local]')) {
    localize(root);
  }
  root.querySelectorAll?.('time[data-denma-local]').forEach(localize);
}

localizeIn(document);
new MutationObserver((changes) => {
  for (const ch of changes) {
    ch.addedNodes.forEach((n) => n.nodeType === 1 && localizeIn(n));
  }
}).observe(document.documentElement, { childList: true, subtree: true });
