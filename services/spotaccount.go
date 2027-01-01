package services

import (
	"errors"

	"github.com/tigusigalpa/bingx-go/v2/http"
)

// Wallet type constants for internal transfers
const (
	WalletTypeFund             = 1 // Fund Account
	WalletTypeStandardFutures  = 2 // Standard Futures Account
	WalletTypePerpetualFutures = 3 // Perpetual Futures Account
	WalletTypeSpot             = 4 // Spot Account
)

// Account type constants for SpotAccountService.GetAccountOverview.
const (
	AccountTypeSpotFund    = "sopt" // Legacy spelling; normalized on the wire.
	AccountTypeSpot        = "spot"
	AccountTypeStdFutures  = "stdFutures"
	AccountTypeCoinMPerp   = "coinMPerp"
	AccountTypeUSDTMPerp   = "USDTMPerp"
	AccountTypeCopyTrading = "copyTrading"
	AccountTypeGrid        = "grid"
	AccountTypeWealth      = "eran"
	AccountTypeC2C         = "c2c"
)

// SpotAccountService represents a BingX API component or value.
type SpotAccountService struct {
	client *http.BaseHTTPClient
}

// NewSpotAccountService creates a new client or service instance.
func NewSpotAccountService(client *http.BaseHTTPClient) *SpotAccountService {
	return &SpotAccountService{client: client}
}

// GetBalance performs the GetBalance operation.
func (s *SpotAccountService) GetBalance() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/account/balance", nil)
}

// GetAccountOverview returns a cross-wallet overview for the specified
// account type, or all account types when accountType is nil.
//
// Use the AccountType* constants (AccountTypeSpotFund, AccountTypeUSDTMPerp,
// etc.) for the accountType parameter.
func (s *SpotAccountService) GetAccountOverview(accountType *string) (map[string]interface{}, error) {
	params := map[string]interface{}{}
	if accountType != nil {
		params["accountType"] = *accountType
		if *accountType == AccountTypeSpotFund {
			params["accountType"] = AccountTypeSpot
		}
	}

	return s.client.Request("GET", "/openApi/account/v1/allAccountBalance", params)
}

// GetFundBalance is retired.
//
// Deprecated: BingX removed /openApi/wallets/v1/capital/fundBalance. Use
// GetAccountOverview instead. This method no longer makes an HTTP request and
// will be removed in a future major release.
func (s *SpotAccountService) GetFundBalance() (map[string]interface{}, error) {
	return nil, errors.New("GetFundBalance is retired; use GetAccountOverview instead")
}

// UniversalTransfer performs the UniversalTransfer operation.
func (s *SpotAccountService) UniversalTransfer(transferType, asset string, amount float64) (map[string]interface{}, error) {
	return s.client.Request("POST", "/openApi/wallets/v1/capital/transfer", map[string]interface{}{
		"type":   transferType,
		"asset":  asset,
		"amount": amount,
	})
}

// GetAssetTransferRecords performs the GetAssetTransferRecords operation.
func (s *SpotAccountService) GetAssetTransferRecords(transferType string, startTime, endTime *int64, limit int) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"type":  transferType,
		"limit": limit,
	}

	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/wallets/v1/capital/transfer/records", params)
}

// InternalTransfer performs main account internal transfer
// walletType: 1=Fund, 2=Standard Futures, 3=Perpetual Futures, 4=Spot
// userAccountType: 1=UID, 2=Phone number, 3=Email
func (s *SpotAccountService) InternalTransfer(coin string, walletType int, amount float64, userAccountType int, userAccount string, callingCode, transferClientID *string, recvWindow *int64) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"coin":            coin,
		"walletType":      walletType,
		"amount":          amount,
		"userAccountType": userAccountType,
		"userAccount":     userAccount,
	}

	if callingCode != nil {
		params["callingCode"] = *callingCode
	}
	if transferClientID != nil {
		params["transferClientId"] = *transferClientID
	}
	if recvWindow != nil {
		params["recvWindow"] = *recvWindow
	}

	return s.client.Request("POST", "/openApi/wallets/v1/capital/innerTransfer/apply", params)
}

// GetInternalTransferRecords performs the GetInternalTransferRecords operation.
func (s *SpotAccountService) GetInternalTransferRecords(coin string, transferType *string, startTime, endTime *int64, limit int) (map[string]interface{}, error) {
	params := map[string]interface{}{
		"coin":  coin,
		"limit": limit,
	}

	if transferType != nil {
		params["transferType"] = *transferType
	}
	if startTime != nil {
		params["startTime"] = *startTime
	}
	if endTime != nil {
		params["endTime"] = *endTime
	}

	return s.client.Request("GET", "/openApi/wallets/v1/capital/innerTransfer/records", params)
}

// GetAllAccountBalances performs the GetAllAccountBalances operation.
func (s *SpotAccountService) GetAllAccountBalances() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/account/allBalances", nil)
}

// GetAccountType performs the GetAccountType operation.
func (s *SpotAccountService) GetAccountType() (map[string]interface{}, error) {
	return s.client.Request("GET", "/openApi/spot/v1/account/type", nil)
}
