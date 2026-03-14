import { mdiLoading } from '@mdi/js';
import { html, LitElement, TemplateResult, unsafeCSS } from 'lit';
import { customElement, query, state } from 'lit/decorators.js';
import { map } from 'lit/directives/map.js';
import { when } from 'lit/directives/when.js';
import {
  Connect,
  GetScanResults,
  StartScan,
  StopScan,
} from '../../wailsjs/go/main/Bt';
import { main } from '../../wailsjs/go/models';
import styles from './bt-connect.scss?inline';

@customElement('ctr-bt-connect')
export class BtConnectElement extends LitElement {
  static styles = unsafeCSS(styles);

  @state()
  results: main.ScanResult[] = [];

  @state()
  scanning = false;

  @query('#bt-connect-dialog', true)
  dialog!: HTMLDialogElement;

  private _pollInterval?: number;

  protected render(): TemplateResult {
    return html`
      <dialog id="bt-connect-dialog" @close=${this._handleClose.bind(this)}>
        <div>
          ${when(
            this.scanning,
            () => html`
              <p class="bt-connect--scanning-text">
                <ctr-icon class="ctr-icon-spin" path=${mdiLoading}></ctr-icon>
                Scanning...
              </p>
            `,
          )}
        </div>

        <ul id="bt-connect-list">
          ${map(
            this.results,
            (r) => html`
              <li class="bt-connect--item">
                <button
                  class="bt-connect--item-button"
                  @click=${() => {
                    this._connect(r);
                  }}
                >
                  ${r.Name || 'Unknown'} (${r.Mac})
                </button>
              </li>
            `,
          )}
        </ul>
      </dialog>
    `;
  }

  disconnectedCallback(): void {
    super.disconnectedCallback();
    this._stopScan();
  }

  open() {
    if (this.dialog.open) {
      return;
    }

    this.dialog.showModal();
    this._initScan();
  }

  close() {
    if (!this.dialog.open) {
      return;
    }

    this.dialog.close();
  }

  private _handleClose() {
    this._stopScan();
    this.results = [];
  }

  private async _initScan() {
    await StartScan();
    this.scanning = true;

    this._pollInterval = setInterval(() => {
      GetScanResults().then((results) => {
        this.results = results.filter((r) => r.Mac != '');
      });
    }, 500);
  }

  private async _stopScan() {
    if (this._pollInterval) {
      clearInterval(this._pollInterval);
      await StopScan();
      this.scanning = false;
    }
  }

  private async _connect(sr: main.ScanResult) {
    console.log(sr);
    Connect(sr.Mac).then((err) => {
      if (err !== '') {
        console.log('Error', err);
      }

      this.close();
    });
  }
}
