import { LitElement, TemplateResult } from 'lit';
import { main } from '../wailsjs/go/models';
export declare class BtConnectElement extends LitElement {
    results: main.ScanResult[];
    private _pollInterval?;
    protected render(): TemplateResult;
    disconnectedCallback(): void;
    private _initScan;
    private _stopScan;
}
