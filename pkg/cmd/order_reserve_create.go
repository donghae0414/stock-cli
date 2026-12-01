package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"

	"stock-cli/pkg/kiwoom"
)

var ordersReserveCreateCmd = cli.Command{
	Name:    "create",
	Usage:   "Register Kiwoom reserve orders",
	Suggest: true,
	Commands: []*cli.Command{
		&ordersReserveCreateCashCmd,
		&ordersReserveCreateCreditCmd,
	},
}

func reserveCreateFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{Name: "side", Usage: "Order side: buy or sell"},
		&cli.StringFlag{Name: "stock-code", Usage: "Six-digit stock code"},
		&cli.StringFlag{Name: "order-type", Usage: "Order type: limit, market, or conditional-limit"},
		&cli.StringFlag{Name: "quantity", Usage: "Positive whole-share quantity"},
		&cli.StringFlag{Name: "price", Usage: "Per-share price; required for limit and conditional-limit, rejected for market"},
		&cli.StringFlag{Name: "trading-venue", Usage: "Trading venue: KRX or NXT; omit to use NXT when the stock supports it, otherwise KRX"},
		&cli.StringFlag{Name: "reserve-type", Usage: "Reserve type: single, period-remaining, or period-quantity", Value: "single"},
		&cli.StringFlag{Name: "start-date", Usage: "Period start date YYYYMMDD; period reserve types only"},
		&cli.StringFlag{Name: "end-date", Usage: "Period end date YYYYMMDD; period reserve types only"},
	}
}

var ordersReserveCreateCashCmd = cli.Command{
	Name:            "cash",
	Usage:           "Register a cash reserve buy or sell order",
	Suggest:         true,
	Flags:           reserveCreateFlags(),
	Action:          handleOrdersReserveCreateCash,
	HideHelpCommand: true,
}

var ordersReserveCreateCreditCmd = cli.Command{
	Name:    "credit",
	Usage:   "Register a credit/loan reserve buy or sell order",
	Suggest: true,
	Flags: append(reserveCreateFlags(),
		&cli.StringFlag{Name: "credit-type", Usage: "Credit type: margin-buy or short-repay for buy (default margin-buy); margin-repay or loan-repay for sell (default margin-repay)"},
		&cli.StringFlag{Name: "loan-date", Usage: "Loan date YYYYMMDD; required for short-repay, margin-repay, and loan-repay"},
	),
	Action:          handleOrdersReserveCreateCredit,
	HideHelpCommand: true,
}

type reserveCreateOptions struct {
	Side         string
	StockCode    string
	OrderType    string
	Quantity     string
	Price        string
	PriceSet     bool
	TradingVenue string
	ReserveType  string
	StartDate    string
	StartDateSet bool
	EndDate      string
	EndDateSet   bool
	Credit       bool
	CreditType   string
	LoanDate     string
	LoanDateSet  bool
}

func handleOrdersReserveCreateCash(ctx context.Context, cmd *cli.Command) error {
	return runOrdersReserveCreate(ctx, reserveCreateOptionsFromCommand(cmd), cmd.Args().Slice())
}

func handleOrdersReserveCreateCredit(ctx context.Context, cmd *cli.Command) error {
	opts := reserveCreateOptionsFromCommand(cmd)
	opts.Credit = true
	opts.CreditType = cmd.String("credit-type")
	opts.LoanDate = cmd.String("loan-date")
	opts.LoanDateSet = cmd.IsSet("loan-date")
	return runOrdersReserveCreate(ctx, opts, cmd.Args().Slice())
}

func reserveCreateOptionsFromCommand(cmd *cli.Command) reserveCreateOptions {
	return reserveCreateOptions{
		Side:         cmd.String("side"),
		StockCode:    cmd.String("stock-code"),
		OrderType:    cmd.String("order-type"),
		Quantity:     cmd.String("quantity"),
		Price:        cmd.String("price"),
		PriceSet:     cmd.IsSet("price"),
		TradingVenue: cmd.String("trading-venue"),
		ReserveType:  cmd.String("reserve-type"),
		StartDate:    cmd.String("start-date"),
		StartDateSet: cmd.IsSet("start-date"),
		EndDate:      cmd.String("end-date"),
		EndDateSet:   cmd.IsSet("end-date"),
	}
}

type reserveCreatePlan struct {
	Side   orderSide
	Credit bool
	Order  kiwoom.CreditReserveOrderRequest
}

func runOrdersReserveCreate(ctx context.Context, opts reserveCreateOptions, unusedArgs []string) error {
	plan, err := buildReserveCreatePlan(opts, unusedArgs)
	if err != nil {
		return err
	}
	client, err := loadReserveOrderClient()
	if err != nil {
		return err
	}
	venue, err := resolveReserveVenue(ctx, client, plan.Order.DomesticExchangeType, plan.Order.StockCode)
	if err != nil {
		return err
	}
	plan.Order.DomesticExchangeType = venue

	response, err := submitReserveCreate(ctx, client, plan)
	if err != nil {
		return err
	}
	return writeJSON(reserveOrderOutput{
		RegisteredDate: response.RegisteredDate,
		RegisteredSeq:  response.RegisteredSeq,
		TradingVenue:   venue,
	})
}

func buildReserveCreatePlan(opts reserveCreateOptions, unusedArgs []string) (reserveCreatePlan, error) {
	if len(unusedArgs) > 0 {
		return reserveCreatePlan{}, fmt.Errorf("unexpected extra arguments: %v", unusedArgs)
	}
	side, err := parseOrderSide(opts.Side)
	if err != nil {
		return reserveCreatePlan{}, err
	}
	stockCode, err := parseRequiredStockCode(opts.StockCode)
	if err != nil {
		return reserveCreatePlan{}, err
	}
	quantity, err := parsePositiveIntString("quantity", opts.Quantity)
	if err != nil {
		return reserveCreatePlan{}, err
	}
	tradeType, price, err := parseReserveTradeTypeAndPrice(opts.OrderType, opts.Price, opts.PriceSet)
	if err != nil {
		return reserveCreatePlan{}, err
	}
	reserveType := opts.ReserveType
	if strings.TrimSpace(reserveType) == "" {
		reserveType = "single"
	}
	reserveTypeCode, err := parseReserveType(reserveType)
	if err != nil {
		return reserveCreatePlan{}, err
	}
	startDate, endDate, err := parseReserveCreatePeriod(reserveTypeCode, tradeType, opts)
	if err != nil {
		return reserveCreatePlan{}, err
	}
	venue, err := parseReserveVenue(opts.TradingVenue, false)
	if err != nil {
		return reserveCreatePlan{}, err
	}

	plan := reserveCreatePlan{
		Side:   side,
		Credit: opts.Credit,
		Order: kiwoom.CreditReserveOrderRequest{
			ReserveOrderType:     reserveTypeCode,
			TradeType:            tradeType,
			StockCode:            stockCode,
			OrderQuantity:        quantity,
			OrderUnitPrice:       price,
			StartDate:            startDate,
			EndDate:              endDate,
			DomesticExchangeType: venue,
		},
	}
	if opts.Credit {
		plan.Order.CreditDealType, plan.Order.CreditLoanDate, err = parseReserveCredit(side, opts)
		if err != nil {
			return reserveCreatePlan{}, err
		}
	}
	return plan, nil
}

func parseReserveTradeTypeAndPrice(orderType string, price string, priceSet bool) (string, string, error) {
	tradeType, err := parseReserveOrderType(orderType)
	if err != nil {
		return "", "", err
	}
	trimmedPrice := strings.TrimSpace(price)
	if tradeType == reserveMarketTradeType {
		if priceSet || trimmedPrice != "" {
			return "", "", fmt.Errorf("price is invalid for market orders")
		}
		return tradeType, "", nil
	}
	parsedPrice, err := parsePositiveIntString("price", trimmedPrice)
	if err != nil {
		return "", "", err
	}
	return tradeType, parsedPrice, nil
}

func parseReserveCreatePeriod(reserveTypeCode string, tradeType string, opts reserveCreateOptions) (string, string, error) {
	if reserveTypeCode == singleReserveTypeCode {
		if opts.StartDateSet || opts.EndDateSet || strings.TrimSpace(opts.StartDate) != "" || strings.TrimSpace(opts.EndDate) != "" {
			return "", "", fmt.Errorf("start date and end date are invalid for single reserve orders")
		}
		return "", "", nil
	}
	if tradeType != reserveLimitTradeType {
		return "", "", fmt.Errorf("period reserve orders support only the limit order type")
	}
	return parseReservePeriod(opts.StartDate, opts.EndDate)
}

func parseReserveCredit(side orderSide, opts reserveCreateOptions) (string, string, error) {
	name := strings.ToLower(strings.TrimSpace(opts.CreditType))
	if name == "" {
		name = "margin-buy"
		if side == orderSideSell {
			name = "margin-repay"
		}
	}
	creditType, ok := reserveCreditTypes[name]
	if !ok {
		return "", "", fmt.Errorf("invalid credit type %q: expected margin-buy, short-repay, margin-repay, or loan-repay", opts.CreditType)
	}
	if creditType.side != side {
		return "", "", fmt.Errorf("credit type %q is invalid for %s orders", name, side)
	}
	if !creditType.needsLoanDate {
		if opts.LoanDateSet || strings.TrimSpace(opts.LoanDate) != "" {
			return "", "", fmt.Errorf("loan date is invalid for credit type %q", name)
		}
		return creditType.code, "", nil
	}
	loanDate, err := parseKiwoomDate("loan date", opts.LoanDate)
	if err != nil {
		return "", "", err
	}
	return creditType.code, loanDate, nil
}

func resolveReserveVenue(ctx context.Context, client reserveOrderClient, venue string, stockCode string) (string, error) {
	if venue != "" {
		return venue, nil
	}
	detail, err := client.StockDetail(ctx, stockCode)
	if err != nil {
		return "", fmt.Errorf("could not choose reserve trading venue for %s: %w", stockCode, err)
	}
	if detail.NXTEnable == "Y" {
		return reserveVenueNXT, nil
	}
	return reserveVenueKRX, nil
}

func submitReserveCreate(ctx context.Context, client reserveOrderClient, plan reserveCreatePlan) (kiwoom.ReserveOrderResponse, error) {
	if plan.Credit {
		if plan.Side == orderSideBuy {
			return client.CreditReserveBuyOrder(ctx, plan.Order)
		}
		return client.CreditReserveSellOrder(ctx, plan.Order)
	}
	cashOrder := kiwoom.ReserveOrderRequest{
		ReserveOrderType:     plan.Order.ReserveOrderType,
		TradeType:            plan.Order.TradeType,
		StockCode:            plan.Order.StockCode,
		OrderQuantity:        plan.Order.OrderQuantity,
		OrderUnitPrice:       plan.Order.OrderUnitPrice,
		StartDate:            plan.Order.StartDate,
		EndDate:              plan.Order.EndDate,
		DomesticExchangeType: plan.Order.DomesticExchangeType,
	}
	if plan.Side == orderSideBuy {
		return client.ReserveBuyOrder(ctx, cashOrder)
	}
	return client.ReserveSellOrder(ctx, cashOrder)
}
