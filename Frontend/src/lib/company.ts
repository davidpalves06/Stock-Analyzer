export type DetailedCompanyResponse = {
  financials: CompanyFinancials;
  profile: CompanyProfile;
};

export type DCFProjection = {
  year: number;
  revenue: number;
  freeCashFlow: number;
  sharesOutstanding: number;
  presentValueOfCashFlow: number;
  futureValueOfCashFlow: number;
};

export type DCFResponse = {
  currentPrice: number;
  projectedRevenue: number;
  projectedFCF: number;
  projectedSharesOutstanding: number;
  projectedEquityValue: number;
  projectedSharePrice: number;
  finalFuturePriceTarget: number;
  priceTargetCAGR: number;
  upsideDownsidePercentage: number;
  presentValueOfForecast: number;
  terminalValue: number;
  presentValueOfTerminal: number;
  futureValueOfForecast: number;
  futureEquityValue: number;
  projections: DCFProjection[];
};

export type DDMResponse = {
  currentPrice: number;
  projectedDividend: number;
  fairValuePerShare: number;
  upsideDownsidePercentage: number;
};

export type DNIProjection = {
  year: number;
  revenue: number;
  netIncome: number;
  sharesOutstanding: number;
  presentValueOfCashFlow: number;
  futureValueOfCashFlow: number;
};

export type DNIResponse = {
  currentPrice: number;
  projectedRevenue: number;
  projectedNetIncome: number;
  projectedSharesOutstanding: number;
  projectedEquityValue: number;
  projectedSharePrice: number;
  finalFuturePriceTarget: number;
  priceTargetCAGR: number;
  upsideDownsidePercentage: number;
  presentValueOfForecast: number;
  terminalValue: number;
  presentValueOfTerminal: number;
  futureValueOfForecast: number;
  futureEquityValue: number;
  projections: DNIProjection[];
};

export type MeanPsResponse = {
  currentPrice: number;
  futureRevenue: number;
  futureSharesOutstanding: number;
  futureEquityValue: number;
  futurePriceTarget: number;
  upsideDownsidePercentage: number;
  priceTargetCAGR: number;
};

export type MeanPeResponse = {
  currentPrice: number;
  currentEPS: number;
  futureEPS: number;
  futurePriceTarget: number;
  upsideDownsidePercentage: number;
  priceTargetCAGR: number;
};

export type GrahamResponse = {
  currentPrice: number;
  eps: number;
  bookValuePerShare: number;
  grahamNumber: number;
  upsideDownsidePercentage: number;
};

export type MeanPbResponse = {
  currentPrice: number;
  currentBookValuePerShare: number;
  futureBookValuePerShare: number;
  futurePriceTarget: number;
  upsideDownsidePercentage: number;
  priceTargetCAGR: number;
};

export type ResidualIncomeProjection = {
  year: number;
  bookValuePerShare: number;
  eps: number;
  residualIncome: number;
  presentValueOfResidual: number;
};

export type ResidualIncomeResponse = {
  currentPrice: number;
  currentBookValuePerShare: number;
  intrinsicValue: number;
  futureBookValuePerShare: number;
  terminalValue: number;
  presentValueOfResiduals: number;
  presentValueOfTerminal: number;
  futurePriceTarget: number;
  upsideDownsidePercentage: number;
  priceTargetCAGR: number;
  projections: ResidualIncomeProjection[];
};

export type CompanyFinancials = {
  AssetType: string;
  AverageRevenueGrowthYoY: number;
  Revenue: number;
  NetCash: number;
  FCF: number;
  FCFMargin: number;
  PERatio: string;
  PEGRatio: string;
  BookValue: string;
  DividendPerShare: string;
  DividendYield: string;
  EPS: string;
  ProfitMargin: string;
  OperatingMarginTTM: string;
  ReturnOnAssetsTTM: string;
  ReturnOnEquityTTM: string;
  AnalystTargetPrice: string;
  AnalystRatingStrongBuy: string;
  AnalystRatingBuy: string;
  AnalystRatingHold: string;
  AnalystRatingSell: string;
  AnalystRatingStrongSell: string;
  ForwardPE: string;
  PriceToSalesRatioTTM: string;
  PriceToBookRatio: string;
  "52WeekHigh": string;
  "52WeekLow": string;
  MovingAverage50Day: string;
  "200DayMovingAverage": string;
  SharesOutstanding: string;
  DividendDate: string;
  ExDividendDate: string;
};

export type CompanyProfile = {
  symbol: string;
  price: number;
  marketCap: number;
  beta: number;
  range: string;
  change: number;
  changePercentage: number;
  companyName: string;
  currency: string;
  exchange: string;
  industry: string;
  sector: string;
  description: string;
  country: string;
  fullTimeEmployees: string;
  image: string;
};
