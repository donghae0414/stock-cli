package cmd

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"stock-cli/pkg/kiwoom"
)

var ordersReserveModifyCmd = cli.Command{
	Name:    "modify",
	Usage:   "Modify Kiwoom reserve orders",
	Suggest: true,
	Commands: []*cli.Command{
		&ordersReserveModifyPriceCmd,
		&ordersReserveModifyEndDateCmd,
	},
}

var reserveIdentityFlags = []cli.Flag{
	&cli.StringFlag{Name: "registered-date", Usage: "Reserve registered date YYYYMMDD (registered_date)"},
	&cli.StringFlag{Name: "seq", Usage: "Reserve registered sequence (registered_seq)"},
}

var ordersReserveModifyPriceCmd = cli.Command{
	Name:    "price",
	Usage:   "Change the price of a reserve order",
	Suggest: true,
	Flags: append(append([]cli.Flag{}, reserveIdentityFlags...),
		&cli.StringFlag{Name: "order-type", Usage: "Original order type: limit or conditional-limit"},
		&cli.StringFlag{Name: "stock-code", Usage: "Original six-digit stock code"},
		&cli.StringFlag{Name: "reserve-type", Usage: "Original reserve type: single, period-remaining, or period-quantity"},
		&cli.StringFlag{Name: "trading-venue", Usage: "Original trading venue: KRX or NXT"},
		&cli.StringFlag{Name: "price", Usage: "New positive per-share price"},
	),
	Action:          handleOrdersReserveModifyPrice,
	HideHelpCommand: true,
}

var ordersReserveModifyEndDateCmd = cli.Command{
	Name:    "end-date",
	Usage:   "Change the end date of a period reserve order",
	Suggest: true,
	Flags: append(append([]cli.Flag{}, reserveIdentityFlags...),
		&cli.StringFlag{Name: "stock-code", Usage: "Original six-digit stock code"},
		&cli.StringFlag{Name: "reserve-type", Usage: "Original reserve type: period-remaining or period-quantity"},
		&cli.StringFlag{Name: "trading-venue", Usage: "Original trading venue: KRX or NXT"},
		&cli.StringFlag{Name: "start-date", Usage: "Original start date YYYYMMDD (cannot change)"},
		&cli.StringFlag{Name: "end-date", Usage: "New end date YYYYMMDD"},
	),
	Action:          handleOrdersReserveModifyEndDate,
	HideHelpCommand: true,
}

var ordersReserveCancelCmd = cli.Command{
	Name:    "cancel",
	Usage:   "Cancel a reserve order",
	Suggest: true,
	Flags: append(append([]cli.Flag{}, reserveIdentityFlags...),
		&cli.StringFlag{Name: "order-date", Usage: "Order send date YYYYMMDD (order_date)"},
		&cli.StringFlag{Name: "reserve-type", Usage: "Reserve type: single, period-remaining, or period-quantity"},
	),
	Action:          handleOrdersReserveCancel,
	HideHelpCommand: true,
}

type reserveModifyOptions struct {
	RegisteredDate string
	Seq            string
	OrderType      string
	StockCode      string
	ReserveType    string
	TradingVenue   string
	Price          string
	StartDate      string
	EndDate        string
	OrderDate      string
}

func reserveModifyOptionsFromCommand(cmd *cli.Command) reserveModifyOptions {
	return reserveModifyOptions{
		RegisteredDate: cmd.String("registered-date"),
		Seq:            cmd.String("seq"),
		OrderType:      cmd.String("order-type"),
		StockCode:      cmd.String("stock-code"),
		ReserveType:    cmd.String("reserve-type"),
		TradingVenue:   cmd.String("trading-venue"),
		Price:          cmd.String("price"),
		StartDate:      cmd.String("start-date"),
		EndDate:        cmd.String("end-date"),
		OrderDate:      cmd.String("order-date"),
	}
}

func handleOrdersReserveModifyPrice(ctx context.Context, cmd *cli.Command) error {
	request, err := buildReservePriceModifyRequest(reserveModifyOptionsFromCommand(cmd), cmd.Args().Slice())
	if err != nil {
		return err
	}
	client, err := loadReserveOrderClient()
	if err != nil {
		return err
	}
	response, err := client.ReservePriceModify(ctx, request)
	if err != nil {
		return err
	}
	return writeJSON(reserveOrderOutput{RegisteredDate: response.RegisteredDate, RegisteredSeq: response.RegisteredSeq, TradingVenue: request.DomesticExchangeType})
}

func handleOrdersReserveModifyEndDate(ctx context.Context, cmd *cli.Command) error {
	request, err := buildReserveEndDateModifyRequest(reserveModifyOptionsFromCommand(cmd), cmd.Args().Slice())
	if err != nil {
		return err
	}
	client, err := loadReserveOrderClient()
	if err != nil {
		return err
	}
	response, err := client.ReserveEndDateModify(ctx, request)
	if err != nil {
		return err
	}
	return writeJSON(reserveOrderOutput{RegisteredDate: response.RegisteredDate, RegisteredSeq: response.RegisteredSeq, TradingVenue: request.DomesticExchangeType})
}

type reserveCancelOutput struct {
	RegisteredDate string `json:"registered_date"`
	RegisteredSeq  string `json:"registered_seq"`
	Cancelled      bool   `json:"cancelled"`
}

func handleOrdersReserveCancel(ctx context.Context, cmd *cli.Command) error {
	request, err := buildReserveCancelRequest(reserveModifyOptionsFromCommand(cmd), cmd.Args().Slice())
	if err != nil {
		return err
	}
	client, err := loadReserveOrderClient()
	if err != nil {
		return err
	}
	if err := client.ReserveCancel(ctx, request); err != nil {
		return err
	}
	return writeJSON(reserveCancelOutput{RegisteredDate: request.RegisteredDate, RegisteredSeq: request.RegisteredSeq, Cancelled: true})
}

func parseReserveIdentity(opts reserveModifyOptions, unusedArgs []string) (string, string, error) {
	if len(unusedArgs) > 0 {
		return "", "", fmt.Errorf("unexpected extra arguments: %v", unusedArgs)
	}
	registeredDate, err := parseKiwoomDate("registered date", opts.RegisteredDate)
	if err != nil {
		return "", "", err
	}
	seq, err := parseRegisteredSeq(opts.Seq)
	if err != nil {
		return "", "", err
	}
	return registeredDate, seq, nil
}

func buildReservePriceModifyRequest(opts reserveModifyOptions, unusedArgs []string) (kiwoom.ReservePriceModifyRequest, error) {
	registeredDate, seq, err := parseReserveIdentity(opts, unusedArgs)
	if err != nil {
		return kiwoom.ReservePriceModifyRequest{}, err
	}
	tradeType, err := parseReserveOrderType(opts.OrderType)
	if err != nil {
		return kiwoom.ReservePriceModifyRequest{}, err
	}
	if tradeType == reserveMarketTradeType {
		return kiwoom.ReservePriceModifyRequest{}, fmt.Errorf("market reserve orders cannot change price")
	}
	stockCode, err := parseRequiredStockCode(opts.StockCode)
	if err != nil {
		return kiwoom.ReservePriceModifyRequest{}, err
	}
	reserveType, err := parseReserveType(opts.ReserveType)
	if err != nil {
		return kiwoom.ReservePriceModifyRequest{}, err
	}
	venue, err := parseReserveVenue(opts.TradingVenue, true)
	if err != nil {
		return kiwoom.ReservePriceModifyRequest{}, err
	}
	price, err := parsePositiveIntString("price", opts.Price)
	if err != nil {
		return kiwoom.ReservePriceModifyRequest{}, err
	}
	return kiwoom.ReservePriceModifyRequest{
		RegisteredDate:           registeredDate,
		RegisteredSeq:            seq,
		TradeType:                tradeType,
		StockCode:                stockCode,
		OrderUnitPrice:           price,
		OriginalReserveOrderType: reserveType,
		DomesticExchangeType:     venue,
	}, nil
}

func buildReserveEndDateModifyRequest(opts reserveModifyOptions, unusedArgs []string) (kiwoom.ReserveEndDateModifyRequest, error) {
	registeredDate, seq, err := parseReserveIdentity(opts, unusedArgs)
	if err != nil {
		return kiwoom.ReserveEndDateModifyRequest{}, err
	}
	stockCode, err := parseRequiredStockCode(opts.StockCode)
	if err != nil {
		return kiwoom.ReserveEndDateModifyRequest{}, err
	}
	reserveType, err := parseReserveType(opts.ReserveType)
	if err != nil {
		return kiwoom.ReserveEndDateModifyRequest{}, err
	}
	if reserveType == singleReserveTypeCode {
		return kiwoom.ReserveEndDateModifyRequest{}, fmt.Errorf("end date modification supports only period-remaining or period-quantity reserve orders")
	}
	venue, err := parseReserveVenue(opts.TradingVenue, true)
	if err != nil {
		return kiwoom.ReserveEndDateModifyRequest{}, err
	}
	startDate, endDate, err := parseReservePeriod(opts.StartDate, opts.EndDate)
	if err != nil {
		return kiwoom.ReserveEndDateModifyRequest{}, err
	}
	return kiwoom.ReserveEndDateModifyRequest{
		RegisteredDate:           registeredDate,
		RegisteredSeq:            seq,
		TradeType:                reserveLimitTradeType,
		StockCode:                stockCode,
		StartDate:                startDate,
		EndDate:                  endDate,
		OriginalReserveOrderType: reserveType,
		DomesticExchangeType:     venue,
	}, nil
}

func buildReserveCancelRequest(opts reserveModifyOptions, unusedArgs []string) (kiwoom.ReserveCancelRequest, error) {
	registeredDate, seq, err := parseReserveIdentity(opts, unusedArgs)
	if err != nil {
		return kiwoom.ReserveCancelRequest{}, err
	}
	orderDate, err := parseKiwoomDate("order date", opts.OrderDate)
	if err != nil {
		return kiwoom.ReserveCancelRequest{}, err
	}
	reserveType, err := parseReserveType(opts.ReserveType)
	if err != nil {
		return kiwoom.ReserveCancelRequest{}, err
	}
	return kiwoom.ReserveCancelRequest{
		OrderDate:        orderDate,
		RegisteredDate:   registeredDate,
		RegisteredSeq:    seq,
		ReserveOrderType: reserveType,
	}, nil
}
