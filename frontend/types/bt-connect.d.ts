import { LitElement, PropertyValues, TemplateResult } from "lit";
export declare class BtConnectElement extends LitElement {
    results: {
        name: string;
        mac: string;
    }[];
    protected render(): TemplateResult;
    protected firstUpdated(_changedProperties: PropertyValues): void;
}
