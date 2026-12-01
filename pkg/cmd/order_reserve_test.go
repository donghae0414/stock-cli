package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"

	"stock-cli/pkg/config"
	"stock-cli/pkg/kiwoom"
)

type fakeReserveOrderClient struct {
	nxtEnable      string
	stockDetailErr error
	detailCalls    []string
	cashBuys       []kiwoom.ReserveOrderRequest
	creditSells    []kiwoom.CreditReserveOrderRequest
	listRows       map[string][]kiwoom.ReserveListRow
	listRequests   []kiwoom.ReserveListRequest
}

func (f *fakeReserveOrderClient) StockDetail(_ context.Context, stockCode string) (kiwoom.StockDetailResponse, error) {
	f.detailCalls = append(f.detailCalls, stockCode)
	return kiwoom.StockDetailResponse{Code: stockCode, NXTEnable: f.nxtEnable}, f.stockDetailErr
}

func (f *fakeReserveOrderClient) ReserveBuyOrder(_ context.Context, req kiwoom.ReserveOrderRequest) (kiwoom.ReserveOrderResponse, error) {
	f.cashBuys = append(f.cashBuys, req)
	return kiwoom.ReserveOrderResponse{RegisteredDate: "20261203", RegisteredSeq: "0000010"}, nil
}

func (f *fakeReserveOrderClient) ReserveSellOrder(context.Context, kiwoom.ReserveOrderRequest) (kiwoom.ReserveOrderResponse, error) {
	return kiwoom.ReserveOrderResponse{}, errors.New("unexpected cash sell")
}

func (f *fakeReserveOrderClient) CreditReserveBuyOrder(context.Context, kiwoom.CreditReserveOrderRequest) (kiwoom.ReserveOrderResponse, error) {
	return kiwoom.ReserveOrderResponse{}, errors.New("unexpected credit buy")
}

func (f *fakeReserveOrderClient) CreditReserveSellOrder(_ context.Context, req kiwoom.CreditReserveOrderRequest) (kiwoom.ReserveOrderResponse, error) {
	f.creditSells = append(f.creditSells, req)
	return kiwoom.ReserveOrderResponse{RegisteredDate: "20261203", RegisteredSeq: "0000011"}, nil
}

func (f *fakeReserveOrderClient) ReservePriceModify(context.Context, kiwoom.ReservePriceModifyRequest) (kiwoom.ReserveOrderResponse, error) {
	return kiwoom.ReserveOrderResponse{}, errors.New("unexpected price modify")
}

func (f *fakeReserveOrderClient) ReserveEndDateModify(context.Context, kiwoom.ReserveEndDateModifyRequest) (kiwoom.ReserveOrderResponse, error) {
	return kiwoom.ReserveOrderResponse{}, errors.New("unexpected end date modify")
}

func (f *fakeReserveOrderClient) ReserveCancel(context.Context, kiwoom.ReserveCancelRequest) error {
	return errors.New("unexpected cancel")
}

func (f *fakeReserveOrderClient) ReserveList(_ context.Context, req kiwoom.ReserveListRequest) ([]kiwoom.ReserveListRow, error) {
	f.listRequests = append(f.listRequests, req)
	return f.listRows[req.DomesticExchangeType], nil
}

func useFakeReserveClient(t *testing.T, fake *fakeReserveOrderClient) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".stock"), 0700))
	require.NoError(t, config.Save(config.Credentials{AppKey: "app", SecretKey: "secret"}))
	old := newReserveOrderClient
	t.Cleanup(func() { newReserveOrderClient = old })
	newReserveOrderClient = func(config.Credentials) reserveOrderClient { return fake }
}

func TestOrdersReserveCommandTree(t *testing.T) {
	names := func(cmds []*cli.Command) []string {
		out := []string{}
		for _, c := range cmds {
			out = append(out, c.Name)
		}
		return out
	}
	assert.Contains(t, names(ordersCmd.Commands), "reserve")
	assert.Subset(t, names(ordersReserveCmd.Commands), []string{"create", "list", "modify", "cancel"})
	assert.Subset(t, names(ordersReserveCreateCmd.Commands), []string{"cash", "credit"})
	assert.Subset(t, names(ordersReserveModifyCmd.Commands), []string{"price", "end-date"})
}

func TestBuildReserveCreatePlanMapsOptions(t *testing.T) {
	tests := []struct {
		name string
		opts reserveCreateOptions
		want kiwoom.CreditReserveOrderRequest
		side orderSide
	}{
		{
			name: "cash single defaults with venue left for lookup",
			opts: reserveCreateOptions{Side: "buy", StockCode: "005930", OrderType: "limit", Quantity: "1", Price: "74100"},
			want: kiwoom.CreditReserveOrderRequest{ReserveOrderType: "1", TradeType: "00", StockCode: "005930", OrderQuantity: "1", OrderUnitPrice: "74100"},
			side: orderSideBuy,
		},
		{
			name: "cash period quantity limit",
			opts: reserveCreateOptions{Side: "sell", StockCode: "005930", OrderType: "limit", Quantity: "2", Price: "75000", TradingVenue: "nxt", ReserveType: "period-quantity", StartDate: "20261203", EndDate: "20261231"},
			want: kiwoom.CreditReserveOrderRequest{ReserveOrderType: "3", TradeType: "00", StockCode: "005930", OrderQuantity: "2", OrderUnitPrice: "75000", StartDate: "20261203", EndDate: "20261231", DomesticExchangeType: "NXT"},
			side: orderSideSell,
		},
		{
			name: "cash conditional limit and market",
			opts: reserveCreateOptions{Side: "buy", StockCode: "005930", OrderType: "conditional-limit", Quantity: "1", Price: "74000", TradingVenue: "KRX"},
			want: kiwoom.CreditReserveOrderRequest{ReserveOrderType: "1", TradeType: "05", StockCode: "005930", OrderQuantity: "1", OrderUnitPrice: "74000", DomesticExchangeType: "KRX"},
			side: orderSideBuy,
		},
		{
			name: "credit buy defaults to margin-buy",
			opts: reserveCreateOptions{Credit: true, Side: "buy", StockCode: "005930", OrderType: "market", Quantity: "1"},
			want: kiwoom.CreditReserveOrderRequest{ReserveOrderType: "1", TradeType: "03", CreditDealType: "03", StockCode: "005930", OrderQuantity: "1"},
			side: orderSideBuy,
		},
		{
			name: "credit sell defaults to margin-repay",
			opts: reserveCreateOptions{Credit: true, Side: "sell", StockCode: "005930", OrderType: "limit", Quantity: "3", Price: "6450", LoanDate: "20261120"},
			want: kiwoom.CreditReserveOrderRequest{ReserveOrderType: "1", TradeType: "00", CreditDealType: "33", CreditLoanDate: "20261120", StockCode: "005930", OrderQuantity: "3", OrderUnitPrice: "6450"},
			side: orderSideSell,
		},
		{
			name: "credit buy short-repay",
			opts: reserveCreateOptions{Credit: true, Side: "buy", StockCode: "005930", OrderType: "limit", Quantity: "1", Price: "74100", CreditType: "short-repay", LoanDate: "20261120"},
			want: kiwoom.CreditReserveOrderRequest{ReserveOrderType: "1", TradeType: "00", CreditDealType: "77", CreditLoanDate: "20261120", StockCode: "005930", OrderQuantity: "1", OrderUnitPrice: "74100"},
			side: orderSideBuy,
		},
		{
			name: "credit sell loan-repay",
			opts: reserveCreateOptions{Credit: true, Side: "sell", StockCode: "005930", OrderType: "limit", Quantity: "1", Price: "74100", CreditType: "loan-repay", LoanDate: "20261120"},
			want: kiwoom.CreditReserveOrderRequest{ReserveOrderType: "1", TradeType: "00", CreditDealType: "88", CreditLoanDate: "20261120", StockCode: "005930", OrderQuantity: "1", OrderUnitPrice: "74100"},
			side: orderSideSell,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := buildReserveCreatePlan(tt.opts, nil)
			require.NoError(t, err)
			assert.Equal(t, tt.want, plan.Order)
			assert.Equal(t, tt.side, plan.Side)
			assert.Equal(t, tt.opts.Credit, plan.Credit)
		})
	}
}

func TestBuildReserveCreatePlanRejectsInvalidCombinations(t *testing.T) {
	limit := reserveCreateOptions{Side: "buy", StockCode: "005930", OrderType: "limit", Quantity: "1", Price: "74100"}
	with := func(edit func(*reserveCreateOptions)) reserveCreateOptions {
		opts := limit
		edit(&opts)
		return opts
	}
	tests := []struct {
		name string
		opts reserveCreateOptions
		want string
	}{
		{name: "SOR venue", opts: with(func(o *reserveCreateOptions) { o.TradingVenue = "SOR" }), want: "reserve orders support only KRX or NXT"},
		{name: "unknown venue", opts: with(func(o *reserveCreateOptions) { o.TradingVenue = "NYSE" }), want: "invalid trading venue"},
		{name: "market with price", opts: with(func(o *reserveCreateOptions) { o.OrderType = "market" }), want: "price is invalid for market orders"},
		{name: "conditional limit missing price", opts: with(func(o *reserveCreateOptions) { o.OrderType = "conditional-limit"; o.Price = "" }), want: "missing price"},
		{name: "unknown order type", opts: with(func(o *reserveCreateOptions) { o.OrderType = "stop" }), want: "invalid order type"},
		{name: "unknown reserve type", opts: with(func(o *reserveCreateOptions) { o.ReserveType = "period-fixed" }), want: "invalid reserve type"},
		{name: "single with dates", opts: with(func(o *reserveCreateOptions) { o.StartDate = "20261203"; o.StartDateSet = true }), want: "invalid for single reserve orders"},
		{name: "period with market", opts: with(func(o *reserveCreateOptions) {
			o.ReserveType, o.OrderType, o.Price, o.StartDate, o.EndDate = "period-remaining", "market", "", "20261203", "20261210"
		}), want: "period reserve orders support only the limit order type"},
		{name: "period with conditional limit", opts: with(func(o *reserveCreateOptions) {
			o.ReserveType, o.OrderType, o.StartDate, o.EndDate = "period-remaining", "conditional-limit", "20261203", "20261210"
		}), want: "period reserve orders support only the limit order type"},
		{name: "period missing end date", opts: with(func(o *reserveCreateOptions) { o.ReserveType, o.StartDate = "period-remaining", "20261203" }), want: "missing end date"},
		{name: "period start after end", opts: with(func(o *reserveCreateOptions) {
			o.ReserveType, o.StartDate, o.EndDate = "period-quantity", "20261210", "20261203"
		}), want: "must not be after end date"},
		{name: "period impossible date", opts: with(func(o *reserveCreateOptions) {
			o.ReserveType, o.StartDate, o.EndDate = "period-quantity", "20261332", "20261340"
		}), want: "invalid start date"},
		{name: "credit type for other side", opts: with(func(o *reserveCreateOptions) { o.Credit, o.CreditType = true, "margin-repay" }), want: `credit type "margin-repay" is invalid for buy orders`},
		{name: "margin-buy with loan date", opts: with(func(o *reserveCreateOptions) { o.Credit, o.LoanDate = true, "20261120" }), want: `loan date is invalid for credit type "margin-buy"`},
		{name: "margin-repay missing loan date", opts: with(func(o *reserveCreateOptions) { o.Credit, o.Side = true, "sell" }), want: "missing loan date"},
		{name: "unknown credit type", opts: with(func(o *reserveCreateOptions) { o.Credit, o.CreditType = true, "aggregate" }), want: "invalid credit type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := buildReserveCreatePlan(tt.opts, nil)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestRunOrdersReserveCreateResolvesVenue(t *testing.T) {
	tests := []struct {
		name        string
		venue       string
		nxtEnable   string
		wantVenue   string
		wantLookups int
	}{
		{name: "NXT capable stock", nxtEnable: "Y", wantVenue: "NXT", wantLookups: 1},
		{name: "KRX only stock", nxtEnable: "N", wantVenue: "KRX", wantLookups: 1},
		{name: "explicit venue skips lookup", venue: "KRX", nxtEnable: "Y", wantVenue: "KRX", wantLookups: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeReserveOrderClient{nxtEnable: tt.nxtEnable}
			useFakeReserveClient(t, fake)

			stdout, _, err := captureConfigOutput(t, func() error {
				return runOrdersReserveCreate(context.Background(), reserveCreateOptions{Side: "buy", StockCode: "005930", OrderType: "limit", Quantity: "1", Price: "74100", TradingVenue: tt.venue}, nil)
			})
			require.NoError(t, err)
			require.Len(t, fake.cashBuys, 1)
			assert.Equal(t, tt.wantVenue, fake.cashBuys[0].DomesticExchangeType)
			assert.Len(t, fake.detailCalls, tt.wantLookups)
			assert.JSONEq(t, `{"registered_date":"20261203","registered_seq":"0000010","trading_venue":"`+tt.wantVenue+`"}`, stdout)
		})
	}
}

func TestRunOrdersReserveCreateStopsWhenVenueLookupFails(t *testing.T) {
	fake := &fakeReserveOrderClient{stockDetailErr: errors.New("synthetic ka10100 failure")}
	useFakeReserveClient(t, fake)

	_, _, err := captureConfigOutput(t, func() error {
		return runOrdersReserveCreate(context.Background(), reserveCreateOptions{Credit: true, Side: "sell", StockCode: "005930", OrderType: "limit", Quantity: "1", Price: "74100", LoanDate: "20261120"}, nil)
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "synthetic ka10100 failure")
	assert.Empty(t, fake.creditSells)
}

func TestBuildReserveListRequests(t *testing.T) {
	requests, err := buildReserveListRequests(reserveListOptions{Status: "all"}, nil)
	require.NoError(t, err)
	assert.Equal(t, []kiwoom.ReserveListRequest{
		{BaseDateType: "0", QueryType: "0", ReserveOrderType: "0", DomesticExchangeType: "KRX"},
		{BaseDateType: "0", QueryType: "0", ReserveOrderType: "0", DomesticExchangeType: "NXT"},
	}, requests)

	requests, err = buildReserveListRequests(reserveListOptions{Status: "pending", TradingVenue: "nxt"}, nil)
	require.NoError(t, err)
	assert.Equal(t, []kiwoom.ReserveListRequest{
		{BaseDateType: "0", QueryType: "1", ReserveOrderType: "0", DomesticExchangeType: "NXT"},
	}, requests)

	for _, opts := range []reserveListOptions{{Status: "done"}, {TradingVenue: "SOR"}} {
		_, err := buildReserveListRequests(opts, nil)
		assert.Error(t, err, "%+v", opts)
	}
}

func TestRunOrdersReserveListMergesVenuesAndNormalizesRows(t *testing.T) {
	fake := &fakeReserveOrderClient{listRows: map[string][]kiwoom.ReserveListRow{
		"KRX": {{RegisteredDate: "20261202", RegisteredSeq: "0034936", ReserveRegisteredDate: "20261202", OrderDate: "20261202", ReserveOrderType: "1", SellBuyType: "1", TradeType: "00", CreditDealType: "00", StockCode: "A100090", StockName: "SK오션플랜트", OriginalOrderQuantity: "0000000003", OriginalOrderPrice: "0000012000", OrderQuantity: "0000000003", OrderUnitPrice: "0000012000", AccumulatedFilledQty: "0000000000", DomesticExchangeType: "KRX", ProcessContent: "미처리"}},
		"NXT": {{RegisteredDate: "20261202", RegisteredSeq: "0034579", ReserveOrderType: "2", SellBuyType: "2", TradeType: "05", CreditDealType: "33", CreditLoanDate: "20261120", StockCode: "A484810", OriginalOrderQuantity: "0000000001", ProcessContent: "취소"}, {RegisteredSeq: "1", ReserveOrderType: "9", SellBuyType: "", TradeType: "99", CreditDealType: "45"}},
	}}
	useFakeReserveClient(t, fake)

	stdout, _, err := captureConfigOutput(t, func() error {
		return runOrdersReserveList(context.Background(), reserveListOptions{Status: "all"}, nil)
	})
	require.NoError(t, err)
	assert.Len(t, fake.listRequests, 2)

	var items []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &items))
	require.Len(t, items, 3)
	assert.Equal(t, map[string]any{
		"registered_date": "20261202", "registered_seq": "0034936", "reserve_registered_date": "20261202", "order_date": "20261202",
		"reserve_type": "single", "side": "sell", "order_type": "limit", "funding_type": "cash", "credit_type": "", "loan_date": "",
		"stock_code": "100090", "stock_name": "SK오션플랜트", "ordered_quantity": float64(3), "ordered_price": float64(12000),
		"order_quantity": float64(3), "order_price": float64(12000), "filled_quantity": float64(0), "start_date": "", "end_date": "",
		"trading_venue": "KRX", "status_message": "미처리",
	}, items[0])
	assert.Equal(t, "period-remaining", items[1]["reserve_type"])
	assert.Equal(t, "buy", items[1]["side"])
	assert.Equal(t, "conditional-limit", items[1]["order_type"])
	assert.Equal(t, "credit", items[1]["funding_type"])
	assert.Equal(t, "margin-repay", items[1]["credit_type"])
	assert.Equal(t, "484810", items[1]["stock_code"])
	assert.Equal(t, "NXT", items[1]["trading_venue"])
	assert.Equal(t, "UNKNOWN_9", items[2]["reserve_type"])
	assert.Equal(t, "UNKNOWN", items[2]["side"])
	assert.Equal(t, "UNKNOWN_99", items[2]["order_type"])
	assert.Equal(t, "UNKNOWN_45", items[2]["credit_type"])
}

func TestRunOrdersReserveListEmptyOutputsArray(t *testing.T) {
	useFakeReserveClient(t, &fakeReserveOrderClient{})

	stdout, _, err := captureConfigOutput(t, func() error {
		return runOrdersReserveList(context.Background(), reserveListOptions{}, nil)
	})
	require.NoError(t, err)
	assert.JSONEq(t, `[]`, stdout)
}

func TestBuildReserveModifyAndCancelRequests(t *testing.T) {
	price, err := buildReservePriceModifyRequest(reserveModifyOptions{RegisteredDate: "20261202", Seq: "0034936", OrderType: "conditional-limit", StockCode: "100090", ReserveType: "single", TradingVenue: "krx", Price: "12500"}, nil)
	require.NoError(t, err)
	assert.Equal(t, kiwoom.ReservePriceModifyRequest{RegisteredDate: "20261202", RegisteredSeq: "0034936", TradeType: "05", StockCode: "100090", OrderUnitPrice: "12500", OriginalReserveOrderType: "1", DomesticExchangeType: "KRX"}, price)

	endDate, err := buildReserveEndDateModifyRequest(reserveModifyOptions{RegisteredDate: "20261202", Seq: "94", StockCode: "000320", ReserveType: "period-remaining", TradingVenue: "NXT", StartDate: "20261202", EndDate: "20261224"}, nil)
	require.NoError(t, err)
	assert.Equal(t, kiwoom.ReserveEndDateModifyRequest{RegisteredDate: "20261202", RegisteredSeq: "94", TradeType: "00", StockCode: "000320", StartDate: "20261202", EndDate: "20261224", OriginalReserveOrderType: "2", DomesticExchangeType: "NXT"}, endDate)

	cancel, err := buildReserveCancelRequest(reserveModifyOptions{OrderDate: "20261203", RegisteredDate: "20261202", Seq: "0034936", ReserveType: "single"}, nil)
	require.NoError(t, err)
	assert.Equal(t, kiwoom.ReserveCancelRequest{OrderDate: "20261203", RegisteredDate: "20261202", RegisteredSeq: "0034936", ReserveOrderType: "1"}, cancel)
}

func TestBuildReserveModifyAndCancelRequestsRejectInvalidInputs(t *testing.T) {
	validPrice := reserveModifyOptions{RegisteredDate: "20261202", Seq: "1", OrderType: "limit", StockCode: "100090", ReserveType: "single", TradingVenue: "KRX", Price: "12500"}
	validEnd := reserveModifyOptions{RegisteredDate: "20261202", Seq: "1", StockCode: "100090", ReserveType: "period-quantity", TradingVenue: "KRX", StartDate: "20261202", EndDate: "20261210"}
	tests := []struct {
		name  string
		build func() error
		want  string
	}{
		{name: "price modify market", build: func() error {
			o := validPrice
			o.OrderType = "market"
			_, err := buildReservePriceModifyRequest(o, nil)
			return err
		}, want: "market reserve orders cannot change price"},
		{name: "price modify missing venue", build: func() error {
			o := validPrice
			o.TradingVenue = ""
			_, err := buildReservePriceModifyRequest(o, nil)
			return err
		}, want: "missing trading venue"},
		{name: "price modify missing reserve type", build: func() error {
			o := validPrice
			o.ReserveType = ""
			_, err := buildReservePriceModifyRequest(o, nil)
			return err
		}, want: "missing reserve type"},
		{name: "price modify bad seq", build: func() error {
			o := validPrice
			o.Seq = "12a"
			_, err := buildReservePriceModifyRequest(o, nil)
			return err
		}, want: "invalid seq"},
		{name: "end date modify single", build: func() error {
			o := validEnd
			o.ReserveType = "single"
			_, err := buildReserveEndDateModifyRequest(o, nil)
			return err
		}, want: "end date modification supports only"},
		{name: "end date before start", build: func() error {
			o := validEnd
			o.EndDate = "20261201"
			_, err := buildReserveEndDateModifyRequest(o, nil)
			return err
		}, want: "must not be after end date"},
		{name: "cancel missing order date", build: func() error {
			_, err := buildReserveCancelRequest(reserveModifyOptions{RegisteredDate: "20261202", Seq: "1", ReserveType: "single"}, nil)
			return err
		}, want: "missing order date"},
		{name: "cancel missing registered date", build: func() error {
			_, err := buildReserveCancelRequest(reserveModifyOptions{OrderDate: "20261203", Seq: "1", ReserveType: "single"}, nil)
			return err
		}, want: "missing registered date"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.build()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}
