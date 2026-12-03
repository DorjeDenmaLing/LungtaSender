// denma: automations on Analytics -> Explore, picked as ?auto= beside campaigns (cmd/denma_auto_reports.go).
import { getJSON } from './denma-stats.js';

const explore = () => window._denmaExplore || {};

// An automation in the field; its label tells it from a campaign.
export class DenmaAutoTag {
  constructor(a) {
    this.id = a.id;
    this.name = a.name;
    this.denmaAuto = true;
  }

  toString() {
    return `Automation: ${this.name}`;
  }
}

// The automations chosen, for the field.
export const denmaChosenAutos = () => (explore().automations || []).map((a) => new DenmaAutoTag(a));

let all = null;

// The field's suggestions for automations matching what's typed and not chosen (ti, the field).
export async function denmaAutoOptions(query, ti) {
  if (!explore().can) return [];
  if (!all) {
    all = getJSON('/denma/automations').catch(() => { all = null; return []; });
  }
  const list = (await all) || [];
  const q = query.toLowerCase();
  const chosen = new Set((ti ? ti.value : []).filter((c) => c.denmaAuto).map((c) => c.id));
  return list
    .filter((a) => a.send_email && !chosen.has(a.id) && a.name.toLowerCase().includes(q))
    .slice(0, 10)
    .map((a) => {
      const tag = new DenmaAutoTag(a);
      const o = new Option(String(tag));
      o.data = tag;
      return o;
    });
}

// The range's fields in the reader's time zone; the form sends their exact moments (cmd/campaign_analytics.go).
const pad2 = (n) => String(n).padStart(2, '0');
const denmaRange = [...document.querySelectorAll('input[type=datetime-local][data-denma-at]')];
for (const el of denmaRange) {
  const d = new Date(el.dataset.denmaAt);
  if (!Number.isNaN(d.getTime())) {
    el.value = `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}T${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
  }
}
denmaRange[0]?.form?.addEventListener('submit', (e) => {
  for (const el of denmaRange) {
    const d = new Date(el.value);
    if (!el.value || Number.isNaN(d.getTime())) {
      continue;
    }
    const at = Object.assign(document.createElement('input'), { type: 'hidden', name: el.name, value: d.toISOString().replace(/\.\d+Z$/, 'Z') });
    at.dataset.denmaSent = '';
    el.dataset.denmaName = el.name;
    el.removeAttribute('name');
    e.target.append(at);
  }
});
// Back to the page: the fields send again.
addEventListener('pageshow', () => {
  document.querySelectorAll('input[data-denma-sent]').forEach((at) => at.remove());
  for (const el of denmaRange) {
    if (el.dataset.denmaName) {
      el.name = el.dataset.denmaName;
      delete el.dataset.denmaName;
    }
  }
});
