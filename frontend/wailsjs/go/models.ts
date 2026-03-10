export namespace main {
	
	export class V1Options {
	    GridSize: number;
	    BetweenClickMs: number;
	    Click1: string;
	    Click2: string;
	    LoginUserCell: string;
	    LoginPassCell: string;
	    LoginButtonCell: string;
	    AccountUsername: string;
	    AccountPassword: string;
	
	    static createFrom(source: any = {}) {
	        return new V1Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.GridSize = source["GridSize"];
	        this.BetweenClickMs = source["BetweenClickMs"];
	        this.Click1 = source["Click1"];
	        this.Click2 = source["Click2"];
	        this.LoginUserCell = source["LoginUserCell"];
	        this.LoginPassCell = source["LoginPassCell"];
	        this.LoginButtonCell = source["LoginButtonCell"];
	        this.AccountUsername = source["AccountUsername"];
	        this.AccountPassword = source["AccountPassword"];
	    }
	}

}

