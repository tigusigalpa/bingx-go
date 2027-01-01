package services

import "context"

// GetChartSymbols lists chart availability. Unlike public quotes, charts require
// a signed read-only API key. A single-symbol response is still an array.
func (s *MarketService) GetChartSymbols(symbol *string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v1/quote/chartSymbols", map[string]interface{}{"symbol": symbol})
}

// GetLiquidationHeatmap returns model intensity, not actual liquidation amounts.
func (s *MarketService) GetLiquidationHeatmap(symbol, interval string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v1/liquidation/heatmap", chartParams(symbol, interval))
}

// GetLiquidationLevels returns model intensity by price; null values are retained.
func (s *MarketService) GetLiquidationLevels(symbol string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v1/liquidation/levels", map[string]interface{}{"symbol": symbol})
}

// GetOpenInterestHistoryChart uses the new signed interval-based contract.
// openInterest is base quantity; openInterestValue is quote notional. Neither
// requires an additional contract multiplier. It is not the legacy paged route.
func (s *MarketService) GetOpenInterestHistoryChart(symbol, interval string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v1/openInterest/history", chartParams(symbol, interval))
}

// GetOpenInterestHistoryChartRaw preserves precise strings and complete evidence.
func (s *MarketService) GetOpenInterestHistoryChartRaw(ctx context.Context, symbol, interval string) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v1/openInterest/history", chartParams(symbol, interval))
}

// GetLiquidationStatistics retrieves actual long/short liquidation statistics.
func (s *MarketService) GetLiquidationStatistics(symbol, interval string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v1/liquidation/statistics", chartParams(symbol, interval))
}

// GetLongShortRatioHistory omits ratioType to request ACCOUNT, USER and POSITION.
func (s *MarketService) GetLongShortRatioHistory(symbol, interval string, ratioType *string) (map[string]interface{}, error) {
	params := chartParams(symbol, interval)
	params["ratioType"] = ratioType
	return s.client.Request("GET", "/openApi/swap/v1/longShortRatio/history", params)
}

// GetTradingSchedule returns the public, fixed seven-calendar-day UTC+8 schedule.
// REGULAR sessions are not an execution guarantee. No custom time range exists.
func (s *MarketService) GetTradingSchedule(symbol *string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v1/quote/tradingSchedule", map[string]interface{}{"symbol": symbol})
}

// GetKlinesWithTimeZone adds the optional 0/8 timezone without changing GetKlines.
func (s *MarketService) GetKlinesWithTimeZone(symbol, interval string, limit int, startTime, endTime, timeZone *int64) (map[string]interface{}, error) {
	params := klineParams(symbol, interval, limit, startTime, endTime)
	params["timeZone"] = timeZone
	return s.client.Request("GET", "/openApi/swap/v3/quote/klines", params)
}

// GetMarkPriceKlinesWithTimeZone returns object-array candles with string prices.
// Time bounds are inclusive; no candle finality flag is supplied by REST.
func (s *MarketService) GetMarkPriceKlinesWithTimeZone(symbol, interval string, limit int, startTime, endTime, timeZone *int64) (map[string]interface{}, error) {
	params := klineParams(symbol, interval, limit, startTime, endTime)
	params["timeZone"] = timeZone
	return s.client.Request("GET", "/openApi/swap/v1/market/markPriceKlines", params)
}

func chartParams(symbol, interval string) map[string]interface{} {
	return map[string]interface{}{"symbol": symbol, "interval": interval}
}
