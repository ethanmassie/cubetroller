import { LitElement, TemplateResult } from 'lit';
import { main } from '../../wailsjs/go/models';
export declare class BtConnectElement extends LitElement {
    static styles: import("lit").CSSResult;
    results: main.ScanResult[];
    scanning: boolean;
    dialog: HTMLDialogElement;
    private _pollInterval?;
    protected render(): TemplateResult;
    disconnectedCallback(): void;
    open(): void;
    close(): void;
    private _handleClose;
    private _initScan;
    private _stopScan;
    private _connect;
}
