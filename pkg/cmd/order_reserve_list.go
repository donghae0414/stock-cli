package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"stock-cli/pkg/kiwoom"
)

var ordersReserveListCmd = cli.Command{
	Name:    "list",
	Usage:   "List Kiwoom reserve orders on the order send date basis",
	Suggest: true,
	Flags: []cli.Flag{
		&cli.StringFlag{Name: "status", Usage: "Status filter: all or pending", Value: "all"},
		&cli.StringFlag{Name: "trading-venue", Usage: "Trading venue: KRX or NXT; omit to query both"},
	},
	Action:          handleOrdersReserveList,
	HideHelpCommand: true,
}

type reserveListOptions struct {
	Status       string
	TradingVenue string
}

func handleOrdersReserveList(ctx context.Context, cmd *cli.Command) error {
	return runOrdersReserveList(ctx, reserveListOptions{
		Status:       cmd.String("status"),
		TradingVenue: cmd.String("trading-venue"),
	}, cmd.Args().Slice())
}

func runOrdersReserveList(ctx context.Context, opts reserveListOptions, unusedArgs []string) error {
	requests, err := buildReserveListRequests(opts, unusedArgs)
	if err != nil {
		return err
	}
	client, err := loadReserveOrderClient()
	if err != nil {
		return err
	}

	items := []reserveListItem{}
	for _, request := range requests {
		rows, err := client.ReserveList(ctx, request)
		if err != nil {
			return err
		}
		for _, row := range rows {
			item, err := buildReserveListItem(row, request.DomesticExchangeType)
			if err != nil {
				return err
			}
			items = append(items, item)
		}
	}
	return writeJSON(items)
}

// buildReserveListRequests always queries on the order send date basis
// (base_dt_tp 0). Kiwoom rejects base_dt on that basis with error 1517, so the
// date is left empty and Kiwoom chooses the send dates it returns.
func buildReserveListRequests(opts reserveListOptions, unusedArgs []string) ([]kiwoom.ReserveListRequest, error) {
	if len(unusedArgs) > 0 {
		return nil, fmt.Errorf("unexpected extra arguments: %v", unusedArgs)
	}

	var queryType string
	switch strings.ToLower(strings.TrimSpace(opts.Status)) {
	case "", "all":
		queryType = "0"
	case "pending":
		queryType = "1"
	default:
		return nil, fmt.Errorf("invalid status %q: expected all or pending", opts.Status)
	}

	venue, err := parseReserveVenue(opts.TradingVenue, false)
	if err != nil {
		return nil, err
	}
	venues := reserveVenues
	if venue != "" {
		venues = []string{venue}
	}

	requests := make([]kiwoom.ReserveListRequest, 0, len(venues))
	for _, v := range venues {
		requests = append(requests, kiwoom.ReserveListRequest{
			BaseDateType:         "0",
			QueryType:            queryType,
			ReserveOrderType:     "0",
			DomesticExchangeType: v,
		})
	}
	return requests, nil
}

type reserveListItem struct {
	RegisteredDate        string      `json:"registered_date"`
	RegisteredSeq         string      `json:"registered_seq"`
	ReserveRegisteredDate string      `json:"reserve_registered_date"`
	OrderDate             string      `json:"order_date"`
	ReserveType           string      `json:"reserve_type"`
	Side                  string      `json:"side"`
	OrderType             string      `json:"order_type"`
	FundingType           FundingType `json:"funding_type"`
	CreditType            string      `json:"credit_type"`
	LoanDate              string      `json:"loan_date"`
	StockCode             string      `json:"stock_code"`
	StockName             string      `json:"stock_name"`
	OrderedQuantity       int64       `json:"ordered_quantity"`
	OrderedPrice          int64       `json:"ordered_price"`
	OrderQuantity         int64       `json:"order_quantity"`
	OrderPrice            int64       `json:"order_price"`
	FilledQuantity        int64       `json:"filled_quantity"`
	StartDate             string      `json:"start_date"`
	EndDate               string      `json:"end_date"`
	TradingVenue          string      `json:"trading_venue"`
	StatusMessage         string      `json:"status_message"`
}

func buildReserveListItem(row kiwoom.ReserveListRow, queriedVenue string) (reserveListItem, error) {
	numbers := []struct {
		field string
		raw   string
	}{
		{field: "orig_ord_qty", raw: row.OriginalOrderQuantity},
		{field: "orig_ord_uv", raw: row.OriginalOrderPrice},
		{field: "ord_qty", raw: row.OrderQuantity},
		{field: "ord_uv", raw: row.OrderUnitPrice},
		{field: "accm_cntr_qty", raw: row.AccumulatedFilledQty},
	}
	parsed := make([]int64, len(numbers))
	for i, number := range numbers {
		value, err := parseKiwoomInt(number.raw, true)
		if err != nil {
			return reserveListItem{}, fmt.Errorf("invalid %s for reserve order %s: %w", number.field, row.RegisteredSeq, err)
		}
		parsed[i] = value
	}

	venue := strings.ToUpper(strings.TrimSpace(row.DomesticExchangeType))
	if venue == "" {
		venue = queriedVenue
	}

	return reserveListItem{
		RegisteredDate:        row.RegisteredDate,
		RegisteredSeq:         row.RegisteredSeq,
		ReserveRegisteredDate: row.ReserveRegisteredDate,
		OrderDate:             row.OrderDate,
		ReserveType:           nameForCode(reserveTypeCodes, row.ReserveOrderType),
		Side:                  reserveSideName(row.SellBuyType),
		OrderType:             nameForCode(reserveOrderTypeCodes, row.TradeType),
		FundingType:           fundingTypeFromKiwoomCreditType(row.CreditDealType),
		CreditType:            reserveCreditTypeName(row.CreditDealType),
		LoanDate:              row.CreditLoanDate,
		StockCode:             strings.TrimPrefix(strings.TrimSpace(row.StockCode), "A"),
		StockName:             row.StockName,
		OrderedQuantity:       parsed[0],
		OrderedPrice:          parsed[1],
		OrderQuantity:         parsed[2],
		OrderPrice:            parsed[3],
		FilledQuantity:        parsed[4],
		StartDate:             row.StartDate,
		EndDate:               row.EndDate,
		TradingVenue:          venue,
		StatusMessage:         row.ProcessContent,
	}, nil
}

func reserveSideName(code string) string {
	switch strings.TrimSpace(code) {
	case "1":
		return string(orderSideSell)
	case "2":
		return string(orderSideBuy)
	default:
		return unknownKiwoomValue(code)
	}
}

func reserveCreditTypeName(code string) string {
	trimmed := strings.TrimSpace(code)
	if trimmed == "00" {
		return ""
	}
	for name, creditType := range reserveCreditTypes {
		if creditType.code == trimmed {
			return name
		}
	}
	return unknownKiwoomValue(code)
}

func nameForCode(codes map[string]string, code string) string {
	trimmed := strings.TrimSpace(code)
	for name, candidate := range codes {
		if candidate == trimmed {
			return name
		}
	}
	return unknownKiwoomValue(code)
}

func unknownKiwoomValue(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "UNKNOWN"
	}
	return "UNKNOWN_" + trimmed
}
