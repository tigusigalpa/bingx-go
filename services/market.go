package services

import (
	"context"

	"github.com/tigusigalpa/bingx-go/v2/http"
)

// RawResponse is an unmodified market API response and the time it was read.
type RawResponse = http.RawResponse

// MarketService represents a BingX API component or value.
type MarketService struct {
	client *http.BaseHTTPClient
}

// NewMarketService creates a new client or service instance.
func NewMarketService(client *http.BaseHTTPClient) *MarketService {
	return &MarketService{client: client}
}

// GetFuturesSymbols performs the GetFuturesSymbols operation.
func (s *MarketService) GetFuturesSymbols() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/quote/contracts", nil)
}

// GetSpotSymbols retrieves spot trading symbols
// Response includes maxMarketNotional (max notional for market orders)
// and status field (0=Offline, 1=Online, 5=Pre-open, 10=Accessed, 25=Suspended, 29=Pre-Delisted, 30=Delisted)
func (s *MarketService) GetSpotSymbols() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/common/symbols", nil)
}

// GetAllSymbols performs the GetAllSymbols operation.
func (s *MarketService) GetAllSymbols() (map[string]interface{}, error) {
	spot, err := s.GetSpotSymbols()
	if err != nil {
		return nil, err
	}

	futures, err := s.GetFuturesSymbols()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"spot":    spot,
		"futures": futures,
	}, nil
}

// GetSymbols performs the GetSymbols operation.
func (s *MarketService) GetSymbols() (map[string]interface{}, error) {
	return s.GetFuturesSymbols()
}

// GetLatestPrice performs the GetLatestPrice operation.
func (s *MarketService) GetLatestPrice(symbol string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/market/latestPrice", map[string]interface{}{
		"symbol": symbol,
	})
}

// GetSpotLatestPrice performs the GetSpotLatestPrice operation.
func (s *MarketService) GetSpotLatestPrice(symbol string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/market/ticker/price", map[string]interface{}{
		"symbol": symbol,
	})
}

// GetDepth performs the GetDepth operation.
func (s *MarketService) GetDepth(symbol string, limit int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/quote/depth", map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	})
}

// GetSpotDepth performs the GetSpotDepth operation.
func (s *MarketService) GetSpotDepth(symbol string, limit int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/market/depth", map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	})
}

// GetKlines performs the GetKlines operation.
func (s *MarketService) GetKlines(symbol, interval string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v3/quote/klines", klineParams(symbol, interval, limit, startTime, endTime))
}

// GetKlinesRaw retrieves futures candles with ctx and preserves the exact response body.
func (s *MarketService) GetKlinesRaw(ctx context.Context, symbol, interval string, limit int, startTime, endTime *int64) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v3/quote/klines", klineParams(symbol, interval, limit, startTime, endTime))
}

// GetSpotKlines retrieves spot K-line (candlestick) data
// timeZone: optional timezone offset (0=UTC (default), 8=UTC+8)
func (s *MarketService) GetSpotKlines(symbol, interval string, limit int, startTime, endTime, timeZone *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol":   symbol,
		"interval": interval,
		"limit":    limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}
	if timeZone != nil {
		params["timeZone"] = *timeZone
	}

	return s.client.Request("GET", "/openApi/spot/v2/market/kline", params)
}

// Get24hrTicker performs the Get24hrTicker operation.
func (s *MarketService) Get24hrTicker(symbol *string) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if symbol != nil {
		params["symbol"] = *symbol
	}

	return s.client.Request("GET", "/openApi/swap/v2/quote/ticker", params)
}

// GetSpot24hrTicker performs the GetSpot24hrTicker operation.
func (s *MarketService) GetSpot24hrTicker(symbol *string) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if symbol != nil {
		params["symbol"] = *symbol
	}

	return s.client.Request("GET", "/openApi/spot/v1/market/ticker/24hr", params)
}

// GetFundingRateHistory retrieves funding-rate records. Deprecated: use GetFundingRatesRaw when response provenance is required.
func (s *MarketService) GetFundingRateHistory(symbol string, limit int) (map[string]interface{}, error) {
	return s.GetFundingRates(symbol, nil, nil, limit)
}

// GetFundingRates queries completed historical funding settlement records.
// The pinned full official reference defines fundingTime as settlement time in
// Unix milliseconds; see docs/HTTP_RECEIPTS.md for evidence and pagination limits.
func (s *MarketService) GetFundingRates(symbol string, startTime, endTime *int64, limit int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/quote/fundingRate", fundingRateParams(symbol, startTime, endTime, limit))
}

// GetFundingRatesRaw queries historical funding with ctx and preserves bounded
// evidence. Settlement is documented; pagination completeness is not guaranteed.
func (s *MarketService) GetFundingRatesRaw(ctx context.Context, symbol string, startTime, endTime *int64, limit int) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v2/quote/fundingRate", fundingRateParams(symbol, startTime, endTime, limit))
}

// GetMarkPrice performs the GetMarkPrice operation.
func (s *MarketService) GetMarkPrice(symbol string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/quote/premiumIndex", map[string]interface{}{
		"symbol": symbol,
	})
}

// GetPremiumIndexRaw retrieves the premium-index snapshot with ctx and preserves the exact response body.
func (s *MarketService) GetPremiumIndexRaw(ctx context.Context, symbol string) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v2/quote/premiumIndex", map[string]interface{}{"symbol": symbol})
}

// GetPremiumIndexKlines retrieves mark-price candles. Deprecated: use GetMarkPriceKlines.
func (s *MarketService) GetPremiumIndexKlines(symbol, interval string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	return s.GetMarkPriceKlines(symbol, interval, limit, startTime, endTime)
}

// GetMarkPriceKlines retrieves mark-price candles.
func (s *MarketService) GetMarkPriceKlines(symbol, interval string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v1/market/markPriceKlines", klineParams(symbol, interval, limit, startTime, endTime))
}

// GetMarkPriceKlinesRaw retrieves mark-price candles with ctx and preserves the exact response body.
func (s *MarketService) GetMarkPriceKlinesRaw(ctx context.Context, symbol, interval string, limit int, startTime, endTime *int64) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v1/market/markPriceKlines", klineParams(symbol, interval, limit, startTime, endTime))
}

// GetAggregateTrades performs the GetAggregateTrades operation.
func (s *MarketService) GetAggregateTrades(symbol string, limit int, fromID, startTime, endTime *int64) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/market/aggTrades", aggregateTradeParams(symbol, limit, fromID, startTime, endTime))
}

// GetAggregateTradesRaw preserves the legacy aggTrades route and returns bounded
// response evidence. It is not a verified historical-trades contract or an alias
// for /openApi/swap/v1/market/historicalTrades; pagination and quantity units are
// unverified. See docs/HTTP_RECEIPTS.md before using it for historical admission.
func (s *MarketService) GetAggregateTradesRaw(ctx context.Context, symbol string, limit int, fromID, startTime, endTime *int64) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v2/market/aggTrades", aggregateTradeParams(symbol, limit, fromID, startTime, endTime))
}

// GetRecentTrades performs the GetRecentTrades operation.
func (s *MarketService) GetRecentTrades(symbol string, limit int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/quote/trades", map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	})
}

// GetRecentTradesRaw retrieves recent ID-based trades with ctx and preserves the exact response body.
func (s *MarketService) GetRecentTradesRaw(ctx context.Context, symbol string, limit int) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v2/quote/trades", map[string]interface{}{"symbol": symbol, "limit": limit})
}

// GetSpotAggregateTrades performs the GetSpotAggregateTrades operation.
func (s *MarketService) GetSpotAggregateTrades(symbol string, limit int, fromID *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	}

	if fromID != nil {
		params["fromId"] = *fromID
	}

	return s.client.Request("GET", "/openApi/spot/v1/market/aggTrades", params)
}

// GetSpotRecentTrades performs the GetSpotRecentTrades operation.
func (s *MarketService) GetSpotRecentTrades(symbol string, limit int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/market/trades", map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	})
}

// GetServerTime performs the GetServerTime operation.
func (s *MarketService) GetServerTime() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/market/time", nil)
}

// GetSpotServerTime performs the GetSpotServerTime operation.
func (s *MarketService) GetSpotServerTime() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/market/time", nil)
}

// GetContinuousKlines performs the GetContinuousKlines operation.
func (s *MarketService) GetContinuousKlines(symbol, interval string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol":   symbol,
		"interval": interval,
		"limit":    limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/swap/v2/market/continuousKline", params)
}

// GetIndexPriceKlines performs the GetIndexPriceKlines operation.
func (s *MarketService) GetIndexPriceKlines(symbol, interval string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol":   symbol,
		"interval": interval,
		"limit":    limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/swap/v2/market/indexPriceKline", params)
}

// GetTopLongShortRatio performs the GetTopLongShortRatio operation.
func (s *MarketService) GetTopLongShortRatio(symbol string, limit int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/market/topLongShortRatio", map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	})
}

// GetTopTradersPositionRatio performs the GetTopTradersPositionRatio operation.
func (s *MarketService) GetTopTradersPositionRatio(symbol string, limit int) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/market/topTraderPositionRatio", map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	})
}

// GetHistoricalTopLongShortRatio performs the GetHistoricalTopLongShortRatio operation.
func (s *MarketService) GetHistoricalTopLongShortRatio(symbol string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/swap/v2/market/topLongShortAccount", params)
}

// GetTopTradersLongShortRatio performs the GetTopTradersLongShortRatio operation.
func (s *MarketService) GetTopTradersLongShortRatio(symbol string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol": symbol,
		"limit":  limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/swap/v2/market/topLongShortPosition", params)
}

// GetBasis performs the GetBasis operation.
func (s *MarketService) GetBasis(symbol, contractType string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol":       symbol,
		"contractType": contractType,
		"limit":        limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/swap/v2/market/basis", params)
}

// GetOpenInterest returns USDT/USDC quote-currency notional, not base quantity.
// Do not multiply by price or contract face value again (Coin-M differs).
func (s *MarketService) GetOpenInterest(symbol string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/quote/openInterest", map[string]interface{}{
		"symbol": symbol,
	})
}

// GetOpenInterestRaw retrieves open interest with ctx and preserves the exact response body.
func (s *MarketService) GetOpenInterestRaw(ctx context.Context, symbol string) (*RawResponse, error) {
	return s.client.RequestRaw(ctx, "GET", "/openApi/swap/v2/quote/openInterest", map[string]interface{}{"symbol": symbol})
}

// GetOpenInterestHistory retains its legacy route and parameters.
// Deprecated: use GetOpenInterestHistoryChart for the documented v1 chart API.
// The v1 interval contract has no limit/startTime/endTime equivalents.
func (s *MarketService) GetOpenInterestHistory(symbol, period string, limit int, startTime, endTime *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"symbol": symbol,
		"period": period,
		"limit":  limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/swap/v2/market/openInterest/history", params)
}

// GetFundingRateInfo performs the GetFundingRateInfo operation.
func (s *MarketService) GetFundingRateInfo(symbol string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/quote/fundingRate", map[string]interface{}{
		"symbol": symbol,
	})
}

// GetBookTicker performs the GetBookTicker operation.
func (s *MarketService) GetBookTicker(symbol *string) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if symbol != nil {
		params["symbol"] = *symbol
	}

	return s.client.Request("GET", "/openApi/swap/v2/quote/bookTicker", params)
}

func klineParams(symbol, interval string, limit int, startTime, endTime *int64) map[string]interface{} {
	params := map[string]interface{}{"symbol": symbol, "interval": interval, "limit": limit}
	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}
	return params
}

func fundingRateParams(symbol string, startTime, endTime *int64, limit int) map[string]interface{} {
	params := map[string]interface{}{"symbol": symbol, "limit": limit}
	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}
	return params
}

func aggregateTradeParams(symbol string, limit int, fromID, startTime, endTime *int64) map[string]interface{} {
	params := map[string]interface{}{"symbol": symbol, "limit": limit}
	if fromID != nil {
		params["fromId"] = *fromID
	}
	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}
	return params
}

// GetSpotBookTicker performs the GetSpotBookTicker operation.
func (s *MarketService) GetSpotBookTicker(symbol *string) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if symbol != nil {
		params["symbol"] = *symbol
	}

	return s.client.Request("GET", "/openApi/spot/v1/market/bookTicker", params)
}

// GetIndexPrice performs the GetIndexPrice operation.
func (s *MarketService) GetIndexPrice(symbol string) (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/swap/v2/market/indexPrice", map[string]interface{}{
		"symbol": symbol,
	})
}

// GetTickerPrice performs the GetTickerPrice operation.
func (s *MarketService) GetTickerPrice(symbol *string) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if symbol != nil {
		params["symbol"] = *symbol
	}

	return s.client.Request("GET", "/openApi/swap/v2/market/ticker/price", params)
}
