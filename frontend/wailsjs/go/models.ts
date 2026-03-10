export namespace main {
	
	export class V1Options {
	    gridSize: number;
	    betweenClickMs: number;
	    click1: string;
	    click2: string;
	    loginUserCell: string;
	    loginPassCell: string;
	    loginButtonCell: string;
	    iconOffsetXPerc: number;
	    iconOffsetYPerc: number;
	    signOutOffsetXPerc: number;
	    signOutOffsetYPerc: number;
	    accountUsername?: string;
	    accountPassword?: string;
	
	    static createFrom(source: any = {}) {
	        return new V1Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gridSize = source["gridSize"];
	        this.betweenClickMs = source["betweenClickMs"];
	        this.click1 = source["click1"];
	        this.click2 = source["click2"];
	        this.loginUserCell = source["loginUserCell"];
	        this.loginPassCell = source["loginPassCell"];
	        this.loginButtonCell = source["loginButtonCell"];
	        this.iconOffsetXPerc = source["iconOffsetXPerc"];
	        this.iconOffsetYPerc = source["iconOffsetYPerc"];
	        this.signOutOffsetXPerc = source["signOutOffsetXPerc"];
	        this.signOutOffsetYPerc = source["signOutOffsetYPerc"];
	        this.accountUsername = source["accountUsername"];
	        this.accountPassword = source["accountPassword"];
	    }
	}

}

