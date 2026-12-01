package kiwoom

import (
	"context"
	"errors"
	"strings"
)

const (
	reserveBuyOrderAPIID       = "kt03311"
	reserveSellOrderAPIID      = "kt03312"
	reserveCancelAPIID         = "kt03313"
	creditReserveBuyAPIID      = "kt03315"
	creditReserveSellAPIID     = "kt03316"
	reserveListAPIID           = "kt03318"
	reservePriceModifyAPIID    = "kt03320"
	reserveEndDateModifyAPIID  = "kt03321"
	reserveListMaxPages        = 100
	reserveListNoRowsErrorCode = "571396"
)

type ReserveOrderRequest struct {
	ReserveOrderType     string `json:"rsrv_ord_tp"`
	TradeType            string `json:"trde_tp"`
	StockCode            string `json:"stk_cd"`
	OrderQuantity        string `json:"ord_qty"`
	OrderUnitPrice       string `json:"ord_uv"`
	StartDate            string `json:"strt_dt"`
	EndDate              string `json:"end_dt"`
	DomesticExchangeType string `json:"dmst_stex_tp"`
}

type CreditReserveOrderRequest struct {
	ReserveOrderType     string `json:"rsrv_ord_tp"`
	TradeType            string `json:"trde_tp"`
	CreditDealType       string `json:"crd_deal_tp"`
	CreditLoanDate       string `json:"crd_loan_dt"`
	StockCode            string `json:"stk_cd"`
	OrderQuantity        string `json:"ord_qty"`
	OrderUnitPrice       string `json:"ord_uv"`
	StartDate            string `json:"strt_dt"`
	EndDate              string `json:"end_dt"`
	DomesticExchangeType string `json:"dmst_stex_tp"`
}

type ReserveOrderResponse struct {
	RegisteredDate string `json:"rgst_dt"`
	RegisteredSeq  string `json:"rgst_seq"`
	ReturnCode     int    `json:"return_code"`
	ReturnMsg      string `json:"return_msg"`
}

type ReserveCancelRequest struct {
	OrderDate        string `json:"ord_dt"`
	RegisteredDate   string `json:"rgst_dt"`
	RegisteredSeq    string `json:"rgst_seq"`
	ReserveOrderType string `json:"rsrv_ord_tp"`
}

type ReservePriceModifyRequest struct {
	RegisteredDate           string `json:"rgst_dt"`
	RegisteredSeq            string `json:"rgst_seq"`
	TradeType                string `json:"trde_tp"`
	StockCode                string `json:"stk_cd"`
	OrderUnitPrice           string `json:"ord_uv"`
	OriginalReserveOrderType string `json:"orig_rsrv_ord_tp"`
	DomesticExchangeType     string `json:"dmst_stex_tp"`
}

type ReserveEndDateModifyRequest struct {
	RegisteredDate           string `json:"rgst_dt"`
	RegisteredSeq            string `json:"rgst_seq"`
	TradeType                string `json:"trde_tp"`
	StockCode                string `json:"stk_cd"`
	StartDate                string `json:"strt_dt"`
	EndDate                  string `json:"end_dt"`
	OriginalReserveOrderType string `json:"orig_rsrv_ord_tp"`
	DomesticExchangeType     string `json:"dmst_stex_tp"`
}

type ReserveListRequest struct {
	BaseDateType         string `json:"base_dt_tp"`
	QueryType            string `json:"qry_tp"`
	BaseDate             string `json:"base_dt"`
	ReserveOrderType     string `json:"rsrv_ord_tp"`
	DomesticExchangeType string `json:"dmst_stex_tp"`
}

type ReserveListRow struct {
	ReserveRegisteredDate string `json:"rsrv_rgst_dt"`
	RegisteredSeq         string `json:"rgst_seq"`
	ReserveOrderType      string `json:"rsrv_ord_tp"`
	SellBuyType           string `json:"slby_tp"`
	TradeType             string `json:"trde_tp"`
	CreditDealType        string `json:"crd_deal_tp"`
	CreditLoanDate        string `json:"crd_loan_dt"`
	StockCode             string `json:"stk_cd"`
	StockName             string `json:"stk_nm"`
	OriginalOrderQuantity string `json:"orig_ord_qty"`
	OriginalOrderPrice    string `json:"orig_ord_uv"`
	StartDate             string `json:"strt_dt"`
	EndDate               string `json:"end_dt"`
	AccumulatedFilledQty  string `json:"accm_cntr_qty"`
	OrderQuantity         string `json:"ord_qty"`
	OrderUnitPrice        string `json:"ord_uv"`
	ProcessContent        string `json:"proc_cntn"`
	OrderDate             string `json:"ord_dt"`
	RegisteredDate        string `json:"rgst_dt"`
	DomesticExchangeType  string `json:"dmst_stex_tp"`
}

type reserveListPageResponse struct {
	Rows       []ReserveListRow `json:"result_list"`
	ReturnCode int              `json:"return_code"`
	ReturnMsg  string           `json:"return_msg"`
}

type reserveStatusResponse struct {
	ReturnCode int    `json:"return_code"`
	ReturnMsg  string `json:"return_msg"`
}

func (c *Client) ReserveBuyOrder(ctx context.Context, req ReserveOrderRequest) (ReserveOrderResponse, error) {
	return c.reserveOrder(ctx, req, reserveBuyOrderAPIID, "reserve buy order")
}

func (c *Client) ReserveSellOrder(ctx context.Context, req ReserveOrderRequest) (ReserveOrderResponse, error) {
	return c.reserveOrder(ctx, req, reserveSellOrderAPIID, "reserve sell order")
}

func (c *Client) CreditReserveBuyOrder(ctx context.Context, req CreditReserveOrderRequest) (ReserveOrderResponse, error) {
	return c.reserveOrder(ctx, req, creditReserveBuyAPIID, "credit reserve buy order")
}

func (c *Client) CreditReserveSellOrder(ctx context.Context, req CreditReserveOrderRequest) (ReserveOrderResponse, error) {
	return c.reserveOrder(ctx, req, creditReserveSellAPIID, "credit reserve sell order")
}

func (c *Client) ReservePriceModify(ctx context.Context, req ReservePriceModifyRequest) (ReserveOrderResponse, error) {
	return c.reserveOrder(ctx, req, reservePriceModifyAPIID, "reserve price modify")
}

func (c *Client) ReserveEndDateModify(ctx context.Context, req ReserveEndDateModifyRequest) (ReserveOrderResponse, error) {
	return c.reserveOrder(ctx, req, reserveEndDateModifyAPIID, "reserve end date modify")
}

func (c *Client) reserveOrder(ctx context.Context, req any, apiID string, operation string) (ReserveOrderResponse, error) {
	var response ReserveOrderResponse
	if err := c.PostJSON(ctx, orderEndpoint, req, orderHeaders(apiID), &response); err != nil {
		return ReserveOrderResponse{}, err
	}
	if response.ReturnCode != 0 {
		return ReserveOrderResponse{}, kiwoomReturnCodeError(operation, response.ReturnCode, response.ReturnMsg)
	}
	return response, nil
}

func (c *Client) ReserveCancel(ctx context.Context, req ReserveCancelRequest) error {
	var response reserveStatusResponse
	if err := c.PostJSON(ctx, orderEndpoint, req, orderHeaders(reserveCancelAPIID), &response); err != nil {
		return err
	}
	if response.ReturnCode != 0 {
		return kiwoomReturnCodeError("reserve cancel", response.ReturnCode, response.ReturnMsg)
	}
	return nil
}

// ReserveList returns reserve order rows for one trading venue merged from every
// continuation page. Kiwoom reports an empty result as return_code 20 with
// error 571396, which is returned here as no rows.
func (c *Client) ReserveList(ctx context.Context, req ReserveListRequest) ([]ReserveListRow, error) {
	var rows []ReserveListRow
	err := c.retryOnRateLimit(ctx, func() error {
		rows = []ReserveListRow{}
		return postJSONContinuationPages(ctx, c, orderEndpoint, req, reserveListAPIID, "Kiwoom reserve list request", reserveListMaxPages, func(response *reserveListPageResponse) error {
			if response.ReturnCode != 0 {
				if strings.Contains(response.ReturnMsg, reserveListNoRowsErrorCode) {
					return errReserveListNoRows
				}
				return kiwoomReturnCodeError("reserve list request", response.ReturnCode, response.ReturnMsg)
			}
			rows = append(rows, response.Rows...)
			return nil
		})
	})
	if errors.Is(err, errReserveListNoRows) {
		return rows, nil
	}
	if err != nil {
		return nil, err
	}
	return rows, nil
}

var errReserveListNoRows = errors.New("kiwoom reserve list has no rows")
