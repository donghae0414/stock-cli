package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"stock-cli/pkg/config"
	"stock-cli/pkg/kiwoom"
)

const reserveRequestInterval = time.Second

type reserveOrderClient interface {
	StockDetail(context.Context, string) (kiwoom.StockDetailResponse, error)
	ReserveBuyOrder(context.Context, kiwoom.ReserveOrderRequest) (kiwoom.ReserveOrderResponse, error)
	ReserveSellOrder(context.Context, kiwoom.ReserveOrderRequest) (kiwoom.ReserveOrderResponse, error)
	CreditReserveBuyOrder(context.Context, kiwoom.CreditReserveOrderRequest) (kiwoom.ReserveOrderResponse, error)
	CreditReserveSellOrder(context.Context, kiwoom.CreditReserveOrderRequest) (kiwoom.ReserveOrderResponse, error)
	ReservePriceModify(context.Context, kiwoom.ReservePriceModifyRequest) (kiwoom.ReserveOrderResponse, error)
	ReserveEndDateModify(context.Context, kiwoom.ReserveEndDateModifyRequest) (kiwoom.ReserveOrderResponse, error)
	ReserveCancel(context.Context, kiwoom.ReserveCancelRequest) error
	ReserveList(context.Context, kiwoom.ReserveListRequest) ([]kiwoom.ReserveListRow, error)
}

var newReserveOrderClient = func(creds config.Credentials) reserveOrderClient {
	return kiwoom.NewClient(creds.AppKey, creds.SecretKey, kiwoom.WithMinRequestInterval(reserveRequestInterval))
}

var ordersReserveCmd = cli.Command{
	Name:    "reserve",
	Usage:   "Manage Kiwoom reserve orders (KRX/NXT, accepted 16:00 to 07:30 KST)",
	Suggest: true,
	Commands: []*cli.Command{
		&ordersReserveCreateCmd,
		&ordersReserveListCmd,
		&ordersReserveModifyCmd,
		&ordersReserveCancelCmd,
	},
}

func loadReserveOrderClient() (reserveOrderClient, error) {
	creds, err := config.Load()
	if err != nil {
		return nil, err
	}
	if creds.AppKey == "" || creds.SecretKey == "" {
		return nil, fmt.Errorf(config.MissingCredentialsMessage)
	}
	return newReserveOrderClient(creds), nil
}

const (
	reserveVenueKRX = "KRX"
	reserveVenueNXT = "NXT"
)

var reserveVenues = []string{reserveVenueKRX, reserveVenueNXT}

var reserveTypeCodes = map[string]string{
	"single":           "1",
	"period-remaining": "2",
	"period-quantity":  "3",
}

const singleReserveTypeCode = "1"

var reserveOrderTypeCodes = map[string]string{
	"limit":             "00",
	"market":            "03",
	"conditional-limit": "05",
}

const (
	reserveLimitTradeType  = "00"
	reserveMarketTradeType = "03"
)

type reserveCreditType struct {
	code          string
	side          orderSide
	needsLoanDate bool
}

var reserveCreditTypes = map[string]reserveCreditType{
	"margin-buy":   {code: "03", side: orderSideBuy, needsLoanDate: false},
	"short-repay":  {code: "77", side: orderSideBuy, needsLoanDate: true},
	"margin-repay": {code: "33", side: orderSideSell, needsLoanDate: true},
	"loan-repay":   {code: "88", side: orderSideSell, needsLoanDate: true},
}

func parseReserveType(value string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" {
		return "", fmt.Errorf("missing reserve type")
	}
	code, ok := reserveTypeCodes[trimmed]
	if !ok {
		return "", fmt.Errorf("invalid reserve type %q: expected single, period-remaining, or period-quantity", value)
	}
	return code, nil
}

func parseReserveOrderType(value string) (string, error) {
	code, ok := reserveOrderTypeCodes[strings.ToLower(strings.TrimSpace(value))]
	if !ok {
		return "", fmt.Errorf("invalid order type %q: expected limit, market, or conditional-limit", value)
	}
	return code, nil
}

func parseReserveVenue(value string, required bool) (string, error) {
	trimmed := strings.ToUpper(strings.TrimSpace(value))
	switch trimmed {
	case "":
		if required {
			return "", fmt.Errorf("missing trading venue")
		}
		return "", nil
	case reserveVenueKRX, reserveVenueNXT:
		return trimmed, nil
	case "SOR":
		return "", fmt.Errorf("invalid trading venue %q: reserve orders support only KRX or NXT", value)
	default:
		return "", fmt.Errorf("invalid trading venue %q: expected KRX or NXT", value)
	}
}

func parseKiwoomDate(name string, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("missing %s", name)
	}
	if _, err := time.Parse("20060102", trimmed); err != nil {
		return "", fmt.Errorf("invalid %s %q: expected YYYYMMDD", name, value)
	}
	return trimmed, nil
}

func parseReservePeriod(startDate string, endDate string) (string, string, error) {
	start, err := parseKiwoomDate("start date", startDate)
	if err != nil {
		return "", "", err
	}
	end, err := parseKiwoomDate("end date", endDate)
	if err != nil {
		return "", "", err
	}
	if start > end {
		return "", "", fmt.Errorf("start date %s must not be after end date %s", start, end)
	}
	return start, end, nil
}

func parseRegisteredSeq(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("missing seq")
	}
	if !isDigitsOnly(trimmed) {
		return "", fmt.Errorf("invalid seq %q: expected digits", value)
	}
	return trimmed, nil
}

type reserveOrderOutput struct {
	RegisteredDate string `json:"registered_date"`
	RegisteredSeq  string `json:"registered_seq"`
	TradingVenue   string `json:"trading_venue"`
}

func writeJSON(value any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}
