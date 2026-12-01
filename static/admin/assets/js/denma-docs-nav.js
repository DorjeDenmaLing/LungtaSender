// denma: the docs' sidebar keeps its scroll from page to page, with the page shown in view.
const KEY = 'denma-docs-nav';
const nav = document.querySelector('.denma-docs-nav');
const box = nav?.closest('nav.denma-menu');

if (box) {
  try {
    const y = Number(sessionStorage.getItem(KEY));
    if (y > 0) box.scrollTop = y;
  } catch { /* storage unavailable */ }

  const cur = nav.querySelector('a[aria-current]');
  if (cur && box.clientHeight > 0) {
    const a = cur.getBoundingClientRect();
    const b = box.getBoundingClientRect();
    if (a.top < b.top || a.bottom > b.bottom) {
      box.scrollTop += a.top - b.top - (b.height - a.height) / 2;
    }
  }

  window.addEventListener('pagehide', () => {
    try { sessionStorage.setItem(KEY, String(box.scrollTop)); } catch { /* storage unavailable */ }
  });
}
