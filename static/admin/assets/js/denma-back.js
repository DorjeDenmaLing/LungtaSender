// denma: a page's back arrow returns to the page of its section it was opened from, with its filters, search, sort and page.
const sectionOf = (path) => path.match(/^(.*?\/admin\/[^/]+)/)?.[1] ?? null;
const keyOf = (section) => `denma-back:${section}`;

function read(key) {
  try { return sessionStorage.getItem(key); } catch { return null; }
}

function write(key, value) {
  try { sessionStorage.setItem(key, value); } catch { /* storage unavailable */ }
}

function cameFrom(section) {
  try {
    const ref = new URL(document.referrer);
    return ref.origin === window.location.origin && sectionOf(ref.pathname) === section;
  } catch {
    return false;
  }
}

const here = sectionOf(window.location.pathname);
const arrows = [...document.querySelectorAll('a.back')];

if (here && arrows.length === 0) {
  write(keyOf(here), window.location.pathname + window.location.search);
} else if (here && cameFrom(here)) {
  const saved = read(keyOf(here));
  const url = saved ? new URL(saved, window.location.origin) : null;
  if (url && url.origin === window.location.origin && sectionOf(url.pathname) === here) {
    arrows.filter((a) => new URL(a.href).pathname === here).forEach((a) => { a.href = url.pathname + url.search; });
  }
}
