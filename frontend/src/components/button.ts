import { html, LitElement, unsafeCSS } from 'lit';
import { customElement } from 'lit/decorators.js';
import styles from './button.scss?inline';

@customElement('ctr-button')
export class ButtonElement extends LitElement {
  static styles = unsafeCSS(styles);

  protected render(): unknown {
    return html`
      <button>
        <slot name="prefix"></slot>
        <slot></slot>
        <slot name="suffix"></slot>
      </button>
    `;
  }
}
