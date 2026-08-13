export type DetailedCompanyResponse = {
  financials: CompanyFinancials;
  profile: CompanyProfile;
};

export type CompanyFinancials = {
  AssetType: string;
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
  Week52High: string;
  Week52Low: string;
  MovingAverage50Day: string;
  MovingAverage200Day: string;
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
