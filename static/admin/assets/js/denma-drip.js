// denma: a campaign also sent to people from another list (cmd/denma_drip.go).
import { api } from './main.js';

const n = (x) => Number(x || 0).toLocaleString();

// A campaign form's other list for a save: none unless both a list and a number are given.
export function denmaDripFields(form) {
  const on = form.drip_list > 0 && form.drip_count > 0;
  return {
    drip_list: on ? form.drip_list : null,
    drip_count: on ? Math.floor(form.drip_count) : 0,
    drip_random: on && !!form.drip_random,
  };
}

export function denmaDrip(c) {
  return {
    // What those picked from the other list led to (GET /api/denma/campaigns/:id/drip).
    dripOutcome: null,

    // The lists people can be picked from: not the campaign's own, nor a sending API campaign's.
    denmaDripLists() {
      const own = new Set(this.form.lists.map((l) => l.id));
      return (window._lists || [])
        .filter((l) => !own.has(l.id) && !(l.tags || []).includes('api-send'))
        .sort((a, b) => a.name.localeCompare(b.name));
    },

    // Loads what they led to, once they've been picked.
    denmaDripLoad() {
      if (!c.id || !c.drip_picked_at) {
        return;
      }
      api('denma.drip', `/denma/campaigns/${c.id}/drip`).then((d) => { this.dripOutcome = d; }).catch(() => {});
    },

    // Their outcome in a sentence.
    denmaDripSummary() {
      const d = this.dripOutcome;
      if (!d || !d.picked_at) {
        return '';
      }
      const when = new Date(d.picked_at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
      const from = d.list_name || 'a list since deleted';
      if (d.note) {
        return `No one was picked from ${from} (${when}): ${d.note}.`;
      }
      if (!d.picked) {
        return `Picked ${when}: no one was left on ${from} to pick.`;
      }
      return `Picked ${n(d.picked)} from ${from} (${when}): sent ${n(d.sent)}, opened ${n(d.opened)}, clicked ${n(d.clicked)}, `
        + `unsubscribed ${n(d.unsubscribed)}, bounced ${n(d.bounced)}, complaints ${n(d.complaints)} `
        + `(of ${n(d.feedback_sends)} e-mails to providers that report them).`;
    },
  };
}
