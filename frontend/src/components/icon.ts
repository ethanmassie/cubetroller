import { html, LitElement, unsafeCSS } from 'lit';
import { customElement, property } from 'lit/decorators.js';
import styles from './icon.scss?inline';

@customElement('ctr-icon')
export class IconElement extends LitElement {
  static styles = unsafeCSS(styles);

  @property({ type: String })
  path?: string;

  protected render(): unknown {
    return html`
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">
        <path d="${this.path}" />
      </svg>
    `;
  }
}
