// <code-editor> is a reusable CodeMirror 6 WebComponent.
import { EditorState } from '@codemirror/state';
import {
  EditorView, keymap, highlightActiveLine, lineNumbers, highlightActiveLineGutter,
} from '@codemirror/view';
import { html } from '@codemirror/lang-html';
import { css } from '@codemirror/lang-css';
import { javascript } from '@codemirror/lang-javascript';
import { markdown } from '@codemirror/lang-markdown';
import {
  defaultKeymap, history, historyKeymap, indentWithTab,
} from '@codemirror/commands';
import { defaultHighlightStyle, syntaxHighlighting, bracketMatching } from '@codemirror/language';
import { search, searchKeymap, highlightSelectionMatches } from '@codemirror/search';
import { editorExtensions } from './editor-theme.js';

const LANGS = {
  html, css, javascript, markdown,
};

class CodeEditor extends HTMLElement {
  constructor() {
    super();
    this.editor = null;
    this.textarea = null;
    this.internalUpdate = false;
  }

  connectedCallback() {
    // Handle if `.value` was assigned before the element was upgraded.
    this._upgradeProperty('value');

    this.textarea = this.querySelector('textarea');
    const initial = this.textarea
      ? this.textarea.value
      : (this.pendingValue ?? this.getAttribute('value') ?? '');
    if (this.textarea) {
      this.textarea.hidden = true;
    }

    const mount = document.createElement('div');
    this.appendChild(mount);
    mount.addEventListener('input', (e) => e.stopPropagation()); // denma: only the editor's own input event, with its value, leaves it

    // Apply styles to the <code-editor> tag.
    this.classList.add('code-editor');

    if (this.hasAttribute('lang')) { this.dataset.lang = this.getAttribute('lang'); this.removeAttribute('lang'); } // denma: lang is the page's language attribute
    const langFn = LANGS[this.dataset.lang] || html; // denma: data-lang
    const disabled = this.hasAttribute('disabled');

    const onUpdate = EditorView.updateListener.of((update) => {
      if (!update.docChanged) {
        return;
      }
      this.internalUpdate = true;
      const val = update.state.doc.toString();
      if (this.textarea) {
        this.textarea.value = val;
      }
      this.dispatchEvent(new Event('input', { bubbles: true }));
      this.internalUpdate = false;
    });

    this.editor = new EditorView({
      parent: mount,
      state: EditorState.create({
        doc: initial,
        extensions: [
          langFn(),
          history(),
          highlightActiveLine(),
          bracketMatching(),
          highlightSelectionMatches(),
          lineNumbers(),
          highlightActiveLineGutter(),
          keymap.of([...defaultKeymap, ...historyKeymap, ...searchKeymap, indentWithTab]),

          // Readonly?
          EditorState.readOnly.of(disabled),
          EditorView.editable.of(!disabled),

          // Syntax highlighting and theme.
          syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
          EditorView.lineWrapping,
          editorExtensions,

          search({ top: true }),
          EditorView.contentAttributes.of({ 'aria-label': this.getAttribute('aria-label') || this.closest('fieldset')?.querySelector('legend')?.textContent.trim() || `${({ html: 'HTML', css: 'CSS', javascript: 'JavaScript', markdown: 'Markdown' })[this.dataset.lang] || 'HTML'} source` }), // denma: the editor's name

          onUpdate,
        ],
      }),
    });

    queueMicrotask(() => {
      this.dispatchEvent(new CustomEvent('editor-ready', { bubbles: true }));
    });
  }

  disconnectedCallback() {
    if (this.editor) {
      this.editor.destroy();
      this.editor = null;
    }
  }

  get value() {
    return this.editor
      ? this.editor.state.doc.toString()
      : (this.pendingValue ?? this.getAttribute('value') ?? '');
  }

  set value(val) {
    const v = val == null ? '' : String(val);

    if (!this.editor) {
      this.pendingValue = v;
      return;
    }

    // Ignore and internal updates.
    if (this.internalUpdate || v === this.editor.state.doc.toString()) {
      return;
    }

    this.editor.dispatch({
      changes: { from: 0, to: this.editor.state.doc.length, insert: v },
    });
  }

  // Reinstall a property that was set on the instance before the element was upgraded.
  _upgradeProperty(prop) {
    if (Object.prototype.hasOwnProperty.call(this, prop)) {
      const v = this[prop];
      delete this[prop];
      this[prop] = v;
    }
  }
}

if (!customElements.get('code-editor')) {
  customElements.define('code-editor', CodeEditor);
}
