export namespace core {
	
	export class PIRPoint {
	    month: string;
	    nominal: number;
	    income: number;
	    pir: number;
	
	    static createFrom(source: any = {}) {
	        return new PIRPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.nominal = source["nominal"];
	        this.income = source["income"];
	        this.pir = source["pir"];
	    }
	}
	export class PIRAnalysis {
	    points: PIRPoint[];
	    usual: number;
	    spread: number;
	    current: number;
	    z: number;
	    enough: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PIRAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.points = this.convertValues(source["points"], PIRPoint);
	        this.usual = source["usual"];
	        this.spread = source["spread"];
	        this.current = source["current"];
	        this.z = source["z"];
	        this.enough = source["enough"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CPIPoint {
	    month: string;
	    nominal: number;
	    cpi: number;
	    adjusted: number;
	
	    static createFrom(source: any = {}) {
	        return new CPIPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.nominal = source["nominal"];
	        this.cpi = source["cpi"];
	        this.adjusted = source["adjusted"];
	    }
	}
	export class CPIAnalysis {
	    points: CPIPoint[];
	    usual: number;
	    spread: number;
	    current: number;
	    z: number;
	    enough: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CPIAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.points = this.convertValues(source["points"], CPIPoint);
	        this.usual = source["usual"];
	        this.spread = source["spread"];
	        this.current = source["current"];
	        this.z = source["z"];
	        this.enough = source["enough"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GoldPoint {
	    month: string;
	    nominal: number;
	    goldG: number;
	    grams: number;
	
	    static createFrom(source: any = {}) {
	        return new GoldPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.nominal = source["nominal"];
	        this.goldG = source["goldG"];
	        this.grams = source["grams"];
	    }
	}
	export class GoldAnalysis {
	    points: GoldPoint[];
	    usual: number;
	    spread: number;
	    current: number;
	    z: number;
	    enough: boolean;
	    unit: string;
	
	    static createFrom(source: any = {}) {
	        return new GoldAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.points = this.convertValues(source["points"], GoldPoint);
	        this.usual = source["usual"];
	        this.spread = source["spread"];
	        this.current = source["current"];
	        this.z = source["z"];
	        this.enough = source["enough"];
	        this.unit = source["unit"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class M2Point {
	    month: string;
	    nominal: number;
	    m2: number;
	    adjusted: number;
	    rate: number;
	
	    static createFrom(source: any = {}) {
	        return new M2Point(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.nominal = source["nominal"];
	        this.m2 = source["m2"];
	        this.adjusted = source["adjusted"];
	        this.rate = source["rate"];
	    }
	}
	export class M2Analysis {
	    points: M2Point[];
	    usual: number;
	    spread: number;
	    current: number;
	    z: number;
	    enough: boolean;
	
	    static createFrom(source: any = {}) {
	        return new M2Analysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.points = this.convertValues(source["points"], M2Point);
	        this.usual = source["usual"];
	        this.spread = source["spread"];
	        this.current = source["current"];
	        this.z = source["z"];
	        this.enough = source["enough"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RatioPoint {
	    month: string;
	    ratio: number;
	    jeonse: number;
	    sale: number;
	    after: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RatioPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.ratio = source["ratio"];
	        this.jeonse = source["jeonse"];
	        this.sale = source["sale"];
	        this.after = source["after"];
	    }
	}
	export class JeonseRatio {
	    trend: TrendPoint[];
	    points: RatioPoint[];
	    usual: number;
	    spread: number;
	    current: number;
	    z: number;
	    enough: boolean;
	    rulesFrom: string;
	    recentJeonse: number;
	    recentLeases: number;
	    recentFrom: string;
	    yield: number;
	    yieldLeases: number;
	
	    static createFrom(source: any = {}) {
	        return new JeonseRatio(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.trend = this.convertValues(source["trend"], TrendPoint);
	        this.points = this.convertValues(source["points"], RatioPoint);
	        this.usual = source["usual"];
	        this.spread = source["spread"];
	        this.current = source["current"];
	        this.z = source["z"];
	        this.enough = source["enough"];
	        this.rulesFrom = source["rulesFrom"];
	        this.recentJeonse = source["recentJeonse"];
	        this.recentLeases = source["recentLeases"];
	        this.recentFrom = source["recentFrom"];
	        this.yield = source["yield"];
	        this.yieldLeases = source["yieldLeases"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PremiumPoint {
	    month: string;
	    premium: number;
	
	    static createFrom(source: any = {}) {
	        return new PremiumPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.premium = source["premium"];
	    }
	}
	export class Relative {
	    bandMin: number;
	    bandMax: number;
	    points: PremiumPoint[];
	    usual: number;
	    spread: number;
	    current: number;
	    z: number;
	    enough: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Relative(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bandMin = source["bandMin"];
	        this.bandMax = source["bandMax"];
	        this.points = this.convertValues(source["points"], PremiumPoint);
	        this.usual = source["usual"];
	        this.spread = source["spread"];
	        this.current = source["current"];
	        this.z = source["z"];
	        this.enough = source["enough"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Mark {
	    month: string;
	    price: number;
	    wide: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Mark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.price = source["price"];
	        this.wide = source["wide"];
	    }
	}
	export class Summary {
	    peak?: Mark;
	    trough?: Mark;
	    recentMedian: number;
	    recentSales: number;
	    recentFrom: string;
	    fromPeak: number;
	    fromTrough: number;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peak = this.convertValues(source["peak"], Mark);
	        this.trough = this.convertValues(source["trough"], Mark);
	        this.recentMedian = source["recentMedian"];
	        this.recentSales = source["recentSales"];
	        this.recentFrom = source["recentFrom"];
	        this.fromPeak = source["fromPeak"];
	        this.fromTrough = source["fromTrough"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TrendPoint {
	    month: string;
	    median: number;
	    sales: number;
	    radius: number;
	
	    static createFrom(source: any = {}) {
	        return new TrendPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.month = source["month"];
	        this.median = source["median"];
	        this.sales = source["sales"];
	        this.radius = source["radius"];
	    }
	}
	export class Classified {
	    trade: molit.Trade;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new Classified(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.trade = this.convertValues(source["trade"], molit.Trade);
	        this.reason = source["reason"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TypeCount {
	    area: number;
	    sales: number;
	
	    static createFrom(source: any = {}) {
	        return new TypeCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.area = source["area"];
	        this.sales = source["sales"];
	    }
	}
	export class Analysis {
	    types: TypeCount[];
	    area: number;
	    trades: Classified[];
	    trend: TrendPoint[];
	    summary: Summary;
	    relative: Relative;
	    jeonse: JeonseRatio;
	    m2: M2Analysis;
	    gold: GoldAnalysis;
	    cpi: CPIAnalysis;
	    pir: PIRAnalysis;
	
	    static createFrom(source: any = {}) {
	        return new Analysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.types = this.convertValues(source["types"], TypeCount);
	        this.area = source["area"];
	        this.trades = this.convertValues(source["trades"], Classified);
	        this.trend = this.convertValues(source["trend"], TrendPoint);
	        this.summary = this.convertValues(source["summary"], Summary);
	        this.relative = this.convertValues(source["relative"], Relative);
	        this.jeonse = this.convertValues(source["jeonse"], JeonseRatio);
	        this.m2 = this.convertValues(source["m2"], M2Analysis);
	        this.gold = this.convertValues(source["gold"], GoldAnalysis);
	        this.cpi = this.convertValues(source["cpi"], CPIAnalysis);
	        this.pir = this.convertValues(source["pir"], PIRAnalysis);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class BuyRentInput {
	    price: number;
	    jeonse: number;
	    cash: number;
	    area: number;
	    loanRate: number;
	    jeonseRate: number;
	    oppRate: number;
	    maintRate: number;
	    years: number;
	    propertyTax: number;
	
	    static createFrom(source: any = {}) {
	        return new BuyRentInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.price = source["price"];
	        this.jeonse = source["jeonse"];
	        this.cash = source["cash"];
	        this.area = source["area"];
	        this.loanRate = source["loanRate"];
	        this.jeonseRate = source["jeonseRate"];
	        this.oppRate = source["oppRate"];
	        this.maintRate = source["maintRate"];
	        this.years = source["years"];
	        this.propertyTax = source["propertyTax"];
	    }
	}
	export class Sensitivity {
	    oppRate: number;
	    breakEven: number;
	
	    static createFrom(source: any = {}) {
	        return new Sensitivity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.oppRate = source["oppRate"];
	        this.breakEven = source["breakEven"];
	    }
	}
	export class CostLine {
	    label: string;
	    amount: number;
	
	    static createFrom(source: any = {}) {
	        return new CostLine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.amount = source["amount"];
	    }
	}
	export class BuyRentResult {
	    loan: number;
	    acquireCost: number;
	    propertyTax: number;
	    taxEstimated: boolean;
	    buy: CostLine[];
	    buyTotal: number;
	    rent: CostLine[];
	    rentTotal: number;
	    breakEven: number;
	    sensitivity: Sensitivity[];
	
	    static createFrom(source: any = {}) {
	        return new BuyRentResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.loan = source["loan"];
	        this.acquireCost = source["acquireCost"];
	        this.propertyTax = source["propertyTax"];
	        this.taxEstimated = source["taxEstimated"];
	        this.buy = this.convertValues(source["buy"], CostLine);
	        this.buyTotal = source["buyTotal"];
	        this.rent = this.convertValues(source["rent"], CostLine);
	        this.rentTotal = source["rentTotal"];
	        this.breakEven = source["breakEven"];
	        this.sensitivity = this.convertValues(source["sensitivity"], Sensitivity);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Growth {
	    since: string;
	    all: number;
	    recent5: number;
	
	    static createFrom(source: any = {}) {
	        return new Growth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.since = source["since"];
	        this.all = source["all"];
	        this.recent5 = source["recent5"];
	    }
	}
	export class BuyRentStart {
	    input: BuyRentInput;
	    growth: Growth;
	
	    static createFrom(source: any = {}) {
	        return new BuyRentStart(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.input = this.convertValues(source["input"], BuyRentInput);
	        this.growth = this.convertValues(source["growth"], Growth);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class ComplexCount {
	    aptSeq: string;
	    aptNm: string;
	    umdNm: string;
	    buildYear: number;
	    sales: number;
	
	    static createFrom(source: any = {}) {
	        return new ComplexCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aptSeq = source["aptSeq"];
	        this.aptNm = source["aptNm"];
	        this.umdNm = source["umdNm"];
	        this.buildYear = source["buildYear"];
	        this.sales = source["sales"];
	    }
	}
	
	export class Coverage {
	    from: string;
	    fetched: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new Coverage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.fetched = source["fetched"];
	        this.total = source["total"];
	    }
	}
	export class Digest {
	    AptNm: string;
	    Area: number;
	    Summary: Summary;
	    Relative: Relative;
	    Jeonse: JeonseRatio;
	    Sales: molit.Trade[];
	
	    static createFrom(source: any = {}) {
	        return new Digest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.AptNm = source["AptNm"];
	        this.Area = source["Area"];
	        this.Summary = this.convertValues(source["Summary"], Summary);
	        this.Relative = this.convertValues(source["Relative"], Relative);
	        this.Jeonse = this.convertValues(source["Jeonse"], JeonseRatio);
	        this.Sales = this.convertValues(source["Sales"], molit.Trade);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class District {
	    code: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new District(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	    }
	}
	
	
	
	
	
	
	
	export class MonthSummary {
	    total: number;
	    canceled: number;
	    direct: number;
	    complexes: ComplexCount[];
	    fetchedAt: string;
	    compared: boolean;
	    added: number;
	    newlyCanceled: number;
	
	    static createFrom(source: any = {}) {
	        return new MonthSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.canceled = source["canceled"];
	        this.direct = source["direct"];
	        this.complexes = this.convertValues(source["complexes"], ComplexCount);
	        this.fetchedAt = source["fetchedAt"];
	        this.compared = source["compared"];
	        this.added = source["added"];
	        this.newlyCanceled = source["newlyCanceled"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	
	export class SyncResult {
	    months: number;
	    added: number;
	    newlyCanceled: number;
	    error: string;
	    rentMonths: number;
	    rentError: string;
	    ecosError: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.months = source["months"];
	        this.added = source["added"];
	        this.newlyCanceled = source["newlyCanceled"];
	        this.error = source["error"];
	        this.rentMonths = source["rentMonths"];
	        this.rentError = source["rentError"];
	        this.ecosError = source["ecosError"];
	    }
	}
	export class TradeAlert {
	    Kind: string;
	    Trade: molit.Trade;
	    Area: number;
	    Reason: string;
	    Median: number;
	    MedianMonth: string;
	    Diff: number;
	    Outlier: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TradeAlert(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Kind = source["Kind"];
	        this.Trade = this.convertValues(source["Trade"], molit.Trade);
	        this.Area = source["Area"];
	        this.Reason = source["Reason"];
	        this.Median = source["Median"];
	        this.MedianMonth = source["MedianMonth"];
	        this.Diff = source["Diff"];
	        this.Outlier = source["Outlier"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class WatchItem {
	    aptSeq: string;
	    aptNm: string;
	    sggCd: string;
	    umdNm: string;
	    sales: number;
	    latest?: molit.Trade;
	
	    static createFrom(source: any = {}) {
	        return new WatchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aptSeq = source["aptSeq"];
	        this.aptNm = source["aptNm"];
	        this.sggCd = source["sggCd"];
	        this.umdNm = source["umdNm"];
	        this.sales = source["sales"];
	        this.latest = this.convertValues(source["latest"], molit.Trade);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace molit {
	
	export class Trade {
	    aptSeq: string;
	    aptNm: string;
	    sggCd: string;
	    umdNm: string;
	    jibun: string;
	    area: number;
	    floor: number;
	    price: number;
	    date: string;
	    direct: boolean;
	    canceled: boolean;
	    canceledOn?: string;
	    registeredOn?: string;
	    buildYear: number;
	
	    static createFrom(source: any = {}) {
	        return new Trade(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.aptSeq = source["aptSeq"];
	        this.aptNm = source["aptNm"];
	        this.sggCd = source["sggCd"];
	        this.umdNm = source["umdNm"];
	        this.jibun = source["jibun"];
	        this.area = source["area"];
	        this.floor = source["floor"];
	        this.price = source["price"];
	        this.date = source["date"];
	        this.direct = source["direct"];
	        this.canceled = source["canceled"];
	        this.canceledOn = source["canceledOn"];
	        this.registeredOn = source["registeredOn"];
	        this.buildYear = source["buildYear"];
	    }
	}

}

export namespace time {
	
	export class Time {
	
	
	    static createFrom(source: any = {}) {
	        return new Time(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	
	    }
	}

}

