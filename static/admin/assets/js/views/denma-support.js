// denma: support requests: asking for help, replying with drafts kept on the server, closing (cmd/denma_support.go).
import Alpine from 'alpinejs';
import { urls } from '../main.js';
import * as u from '../utils.js';
import { denmaLocalDate } from '../denma-localtime.js';

// The admin page someone came from: ?from=, else the previous page on this site.
function fromPage() {
  const from = new URLSearchParams(location.search).get('from');
  if (from && from.startsWith('/') && !from.startsWith('//')) {
    return from;
  }
  try {
    const ref = new URL(document.referrer);
    if (ref.origin === location.origin && !ref.pathname.endsWith('/support/new')) {
      return ref.pathname;
    }
  } catch (e) { }
  return '';
}

function denmaSupportForm(opts) {
  return {
    max: window._denmaSupportMax || {},
    kind: '',
    subject: '',
    body: '',
    files: [],
    closeIt: false,
    busy: false,
    page: opts.create ? fromPage() : '',
    viewing: null,

    // The reply's draft: its version on the server, what was saved, and how saving went.
    draft: null,
    draftVersion: 0,
    savedBody: '',
    draftState: '',
    draftError: '',
    saving: null,
    pending: false,
    sent: false,

    init() {
      if (opts.create) {
        return;
      }
      const d = window._denmaSupportDraft;
      if (d) {
        this.draft = d;
        this.body = this.savedBody = d.body;
        this.draftVersion = d.version;
        this.draftState = 'saved';
      }
      addEventListener('pagehide', () => this.saveDraft(true));
    },

    draftURI() {
      return `${urls.api}${opts.hub ? '/denma/hub' : '/denma'}/support/${opts.id}/draft`;
    },

    // The draft's state, in words.
    draftNote() {
      switch (this.draftState) {
        case 'saving':
          return 'Saving the draft…';
        case 'conflict':
          return this.draftError;
        case 'error':
          return `The draft couldn't be saved: ${this.draftError}`;
        case 'saved': {
          const when = denmaLocalDate(this.draft.updated_at);
          return opts.hub ? `Draft saved by ${this.draft.name}, ${when}` : `Draft saved ${when}`;
        }
      }
      return '';
    },

    // Saves the reply as a draft, one save at a time; refused if someone saved it since.
    saveDraft(keepalive = false) {
      if (opts.create || this.sent || this.draftState === 'conflict' || this.body === this.savedBody) {
        return this.saving;
      }
      if (this.saving) {
        this.pending = true;
        return this.saving;
      }
      const body = this.body;
      this.draftState = 'saving';
      this.saving = (async () => {
        try {
          const resp = await fetch(this.draftURI(), {
            method: 'PUT', keepalive, headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
            body: JSON.stringify({ body, version: this.draftVersion }),
          });
          const out = await resp.json().catch(() => ({}));
          if (resp.status === 409) {
            this.draftState = 'conflict';
            this.draftError = out.message;
            return;
          }
          if (!resp.ok) {
            throw new Error(out.message || resp.statusText);
          }
          this.draftVersion = out.data.version;
          this.savedBody = body;
          this.draft = out.data.version ? out.data : null;
          this.draftState = this.draft ? 'saved' : '';
        } catch (err) {
          this.draftState = 'error';
          this.draftError = err.message;
        } finally {
          this.saving = null;
          if (this.pending) {
            this.pending = false;
            this.saveDraft();
          }
        }
      })();
      return this.saving;
    },

    async discardDraft() {
      if (!(await u.confirm('Discard this draft?'))) {
        return;
      }
      await this.saving;
      try {
        const resp = await fetch(`${this.draftURI()}?version=${this.draftVersion}`, { method: 'DELETE', headers: { Accept: 'application/json' } });
        const out = await resp.json().catch(() => ({}));
        if (!resp.ok) {
          throw new Error(out.message || resp.statusText);
        }
        this.body = this.savedBody = '';
        this.draft = null;
        this.draftVersion = 0;
        this.draftState = '';
      } catch (err) {
        u.toast(err.message, 'danger');
      }
    },

    // The thread's screenshots, one shown in the viewer.
    shots() {
      return [...this.$root.querySelectorAll('[data-testid=support-shot]')];
    },

    show(i) {
      const all = this.shots();
      const a = all[i];
      this.viewing = { url: a.href, name: a.querySelector('img').alt, i, n: all.length };
    },

    view(a) {
      this.show(this.shots().indexOf(a));
      this.$refs.viewer.showModal();
    },

    step(d) {
      const i = this.viewing.i + d;
      if (i >= 0 && i < this.viewing.n) {
        this.show(i);
      }
    },

    onFiles(list) {
      for (const file of list) {
        if (this.files.length >= this.max.files) {
          u.toast(`Add at most ${this.max.files} screenshots.`, 'danger');
          return;
        }
        if (!['image/png', 'image/jpeg'].includes(file.type)) {
          u.toast(`${file.name} isn't a PNG or JPEG image.`, 'danger');
          continue;
        }
        if (file.size > this.max.file_mb * 1024 * 1024) {
          u.toast(`${file.name} is over ${this.max.file_mb} MB.`, 'danger');
          continue;
        }
        this.files.push({ file, url: URL.createObjectURL(file) });
      }
    },

    // A pasted screenshot is added; pasted text is left to the field.
    onPaste(e) {
      const imgs = [...(e.clipboardData?.files || [])].filter((f) => f.type.startsWith('image/'));
      if (imgs.length) {
        e.preventDefault();
        this.onFiles(imgs);
      }
    },

    removeFile(i) {
      URL.revokeObjectURL(this.files[i].url);
      this.files.splice(i, 1);
    },

    async send(uri, method, body) {
      this.busy = true;
      try {
        const resp = await fetch(`${urls.api}${uri}`, { method, body, headers: { Accept: 'application/json' } });
        const out = await resp.json().catch(() => ({}));
        if (!resp.ok) {
          throw new Error(out.message || resp.statusText);
        }
        return out.data;
      } catch (err) {
        u.toast(err.message, 'danger');
        throw err;
      } finally {
        this.busy = false;
      }
    },

    form() {
      const f = new FormData();
      f.set('body', this.body);
      for (const x of this.files) {
        f.append('files', x.file, x.file.name || 'screenshot.png');
      }
      return f;
    },

    reload(msg) {
      sessionStorage.setItem('reload-toast', JSON.stringify({ msg, variant: 'success' }));
      location.reload();
    },

    async onSubmit() {
      if (opts.create) {
        const f = this.form();
        f.set('kind', this.kind);
        f.set('subject', this.subject);
        f.set('page', this.page);
        const out = await this.send('/denma/support', 'POST', f);
        sessionStorage.setItem('reload-toast', JSON.stringify({ msg: 'Sent. You\'re e-mailed when it\'s answered.', variant: 'success' }));
        location.href = `${urls.admin}/support/${out.id}`;
        return;
      }
      await this.saving;
      const f = this.form();
      if (this.closeIt) {
        f.set('close', 'true');
      }
      this.sent = true;
      try {
        await this.send(`${opts.hub ? '/denma/hub' : '/denma'}/support/${opts.id}/messages`, 'POST', f);
      } catch (err) {
        this.sent = false;
        return;
      }
      this.reload(opts.hub ? 'Answered. They\'re e-mailed a link to it.' : 'Sent.');
    },

    async onStatus(status) {
      const body = new Blob([JSON.stringify({ status })], { type: 'application/json' });
      await this.send(`${opts.hub ? '/denma/hub' : '/denma'}/support/${opts.id}/status`, 'PUT', body);
      this.reload(status === 'closed' ? 'Closed.' : 'Reopened.');
    },

    async onDelete() {
      if (!(await u.confirm('Delete this request, its messages and its screenshots? This can\'t be undone.'))) {
        return;
      }
      await this.send(`/denma/hub/support/${opts.id}`, 'DELETE');
      sessionStorage.setItem('reload-toast', JSON.stringify({ msg: 'Deleted.', variant: 'success' }));
      location.href = `${urls.admin}/hub/support`;
    },
  };
}

document.addEventListener('alpine:init', () => {
  Alpine.data('denmaSupportForm', denmaSupportForm);
}, { once: true });
