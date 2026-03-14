import { Router } from '@lit-labs/router';
import { mdiBluetoothConnect } from '@mdi/js';
import { html, LitElement, unsafeCSS } from 'lit';
import { customElement, query } from 'lit/decorators.js';
import { BtConnectElement } from './components/bt-connect';
import styles from './root.scss?inline';

@customElement('ctr-root')
export class RootElement extends LitElement {
  static styles = unsafeCSS(styles);

  private _router = new Router(this, [{ path: '/', render: () => html`home` }]);

  @query('#bt-connect', true)
  private btConnect!: BtConnectElement;

  protected render(): unknown {
    return html`
      <header class="header">
        <h1 class="header--text">Cubetroller</h1>
        <nav>
          <a href=""></a>
        </nav>
        <ctr-button
          class="ctr-icon-button"
          @click=${() => this.btConnect.open()}
        >
          <ctr-icon path=${mdiBluetoothConnect}></ctr-icon>
        </ctr-button>
      </header>
      <main>${this._router.outlet()}</main>

      <ctr-bt-connect id="bt-connect"></ctr-bt-connect>
    `;
  }
}
