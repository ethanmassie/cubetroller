export namespace main {
	
	export class ScanResult {
	    Name: string;
	    Mac: string;
	
	    static createFrom(source: any = {}) {
	        return new ScanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Mac = source["Mac"];
	    }
	}

}

