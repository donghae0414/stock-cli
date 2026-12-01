package kiwoom

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordedSleeps struct {
	durations []time.Duration
}

func (s *recordedSleeps) sleep(_ context.Context, d time.Duration) error {
	s.durations = append(s.durations, d)
	return nil
}

func decodeStringBody(t *testing.T, r *http.Request) map[string]string {
	t.Helper()
	body := map[string]string{}
	require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
	return body
}

func TestReserveOrderRequestsUseSpecEndpointAPIIDAndBody(t *testing.T) {
	reserveBody := ReserveOrderRequest{ReserveOrderType: "2", TradeType: "00", StockCode: "005930", OrderQuantity: "1", OrderUnitPrice: "74100", StartDate: "20261203", EndDate: "20261219", DomesticExchangeType: "KRX"}
	reserveJSON := map[string]string{"rsrv_ord_tp": "2", "trde_tp": "00", "stk_cd": "005930", "ord_qty": "1", "ord_uv": "74100", "strt_dt": "20261203", "end_dt": "20261219", "dmst_stex_tp": "KRX"}
	creditBody := CreditReserveOrderRequest{ReserveOrderType: "1", TradeType: "03", CreditDealType: "33", CreditLoanDate: "20261120", StockCode: "005930", OrderQuantity: "3", DomesticExchangeType: "NXT"}
	creditJSON := map[string]string{"rsrv_ord_tp": "1", "trde_tp": "03", "crd_deal_tp": "33", "crd_loan_dt": "20261120", "stk_cd": "005930", "ord_qty": "3", "ord_uv": "", "strt_dt": "", "end_dt": "", "dmst_stex_tp": "NXT"}

	tests := []struct {
		name  string
		apiID string
		want  map[string]string
		call  func(context.Context, *Client) (ReserveOrderResponse, error)
	}{
		{name: "reserve buy", apiID: "kt03311", want: reserveJSON, call: func(ctx context.Context, c *Client) (ReserveOrderResponse, error) {
			return c.ReserveBuyOrder(ctx, reserveBody)
		}},
		{name: "reserve sell", apiID: "kt03312", want: reserveJSON, call: func(ctx context.Context, c *Client) (ReserveOrderResponse, error) {
			return c.ReserveSellOrder(ctx, reserveBody)
		}},
		{name: "credit reserve buy", apiID: "kt03315", want: creditJSON, call: func(ctx context.Context, c *Client) (ReserveOrderResponse, error) {
			return c.CreditReserveBuyOrder(ctx, creditBody)
		}},
		{name: "credit reserve sell", apiID: "kt03316", want: creditJSON, call: func(ctx context.Context, c *Client) (ReserveOrderResponse, error) {
			return c.CreditReserveSellOrder(ctx, creditBody)
		}},
		{name: "price modify", apiID: "kt03320", want: map[string]string{"rgst_dt": "20261202", "rgst_seq": "0034936", "trde_tp": "05", "stk_cd": "100090", "ord_uv": "7000", "orig_rsrv_ord_tp": "1", "dmst_stex_tp": "KRX"}, call: func(ctx context.Context, c *Client) (ReserveOrderResponse, error) {
			return c.ReservePriceModify(ctx, ReservePriceModifyRequest{RegisteredDate: "20261202", RegisteredSeq: "0034936", TradeType: "05", StockCode: "100090", OrderUnitPrice: "7000", OriginalReserveOrderType: "1", DomesticExchangeType: "KRX"})
		}},
		{name: "end date modify", apiID: "kt03321", want: map[string]string{"rgst_dt": "20261202", "rgst_seq": "94", "trde_tp": "00", "stk_cd": "000320", "strt_dt": "20261202", "end_dt": "20261212", "orig_rsrv_ord_tp": "3", "dmst_stex_tp": "NXT"}, call: func(ctx context.Context, c *Client) (ReserveOrderResponse, error) {
			return c.ReserveEndDateModify(ctx, ReserveEndDateModifyRequest{RegisteredDate: "20261202", RegisteredSeq: "94", TradeType: "00", StockCode: "000320", StartDate: "20261202", EndDate: "20261212", OriginalReserveOrderType: "3", DomesticExchangeType: "NXT"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/dostk/ordr", r.URL.Path)
				assert.Equal(t, tt.apiID, r.Header.Get("api-id"))
				assert.Equal(t, "Bearer cached-token", r.Header.Get("authorization"))
				assert.Equal(t, tt.want, decodeStringBody(t, r))
				_, _ = w.Write([]byte(`{"rgst_dt":"20261202","rgst_seq":"0034936","return_code":0,"return_msg":"ok"}`))
			}))
			defer server.Close()

			response, err := tt.call(context.Background(), newCachedOrderTestClient(t, server.URL))
			require.NoError(t, err)
			assert.Equal(t, "20261202", response.RegisteredDate)
			assert.Equal(t, "0034936", response.RegisteredSeq)
		})
	}
}

func TestReserveCancelSendsRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/dostk/ordr", r.URL.Path)
		assert.Equal(t, "kt03313", r.Header.Get("api-id"))
		assert.Equal(t, map[string]string{"ord_dt": "20261203", "rgst_dt": "20261202", "rgst_seq": "0034936", "rsrv_ord_tp": "1"}, decodeStringBody(t, r))
		_, _ = w.Write([]byte(`{"return_code":0,"return_msg":"cancelled"}`))
	}))
	defer server.Close()

	err := newCachedOrderTestClient(t, server.URL).ReserveCancel(context.Background(), ReserveCancelRequest{OrderDate: "20261203", RegisteredDate: "20261202", RegisteredSeq: "0034936", ReserveOrderType: "1"})
	require.NoError(t, err)
}

func TestReserveOrderBusinessErrorIncludesReturnMessageWithoutRetry(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"return_code":5,"return_msg":"[1700:허용된 API 요청 개수를 초과하였습니다]"}`))
	}))
	defer server.Close()

	sleeps := &recordedSleeps{}
	_, err := newCachedOrderTestClient(t, server.URL, WithSleep(sleeps.sleep)).ReserveBuyOrder(context.Background(), ReserveOrderRequest{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reserve buy order failed return_code=5")
	assert.Equal(t, 1, requests)
	assert.Empty(t, sleeps.durations)
}

func TestReserveListFollowsContinuationAndSendsRequest(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		assert.Equal(t, "/api/dostk/ordr", r.URL.Path)
		assert.Equal(t, "kt03318", r.Header.Get("api-id"))
		assert.Equal(t, map[string]string{"base_dt_tp": "0", "qry_tp": "1", "base_dt": "", "rsrv_ord_tp": "0", "dmst_stex_tp": "NXT"}, decodeStringBody(t, r))
		switch requests {
		case 1:
			w.Header().Set("cont-yn", "Y")
			w.Header().Set("next-key", "page-2")
			_, _ = w.Write([]byte(`{"result_list":[{"rgst_seq":"0034579","stk_cd":"A484810"}],"return_code":0,"return_msg":"ok"}`))
		case 2:
			assert.Equal(t, "page-2", r.Header.Get("next-key"))
			_, _ = w.Write([]byte(`{"result_list":[{"rgst_seq":"0034924","stk_cd":"A229640"}],"return_code":0,"return_msg":"ok"}`))
		default:
			t.Fatalf("unexpected request count %d", requests)
		}
	}))
	defer server.Close()

	rows, err := newCachedOrderTestClient(t, server.URL).ReserveList(context.Background(), ReserveListRequest{BaseDateType: "0", QueryType: "1", ReserveOrderType: "0", DomesticExchangeType: "NXT"})
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, "0034579", rows[0].RegisteredSeq)
	assert.Equal(t, "0034924", rows[1].RegisteredSeq)
}

func TestReserveListTreatsNoRowsErrorAsEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"return_code":20,"return_msg":"[2000](571396:예약주문내역이 없습니다.)"}`))
	}))
	defer server.Close()

	rows, err := newCachedOrderTestClient(t, server.URL).ReserveList(context.Background(), ReserveListRequest{DomesticExchangeType: "KRX"})
	require.NoError(t, err)
	assert.Empty(t, rows)
	assert.NotNil(t, rows)
}

func TestReserveListOtherBusinessErrorFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"return_code":20,"return_msg":"[2000](400277:등록일자를 확인하세요.)"}`))
	}))
	defer server.Close()

	_, err := newCachedOrderTestClient(t, server.URL).ReserveList(context.Background(), ReserveListRequest{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "400277")
}

func TestReserveListRetriesOnceAfterRateLimit(t *testing.T) {
	tests := []struct {
		name         string
		responses    []string
		wantErr      bool
		wantRequests int
	}{
		{name: "recovers on retry", responses: []string{`{"return_code":5,"return_msg":"[1702:허용된 그룹 요청 개수를 초과하였습니다]"}`, `{"result_list":[{"rgst_seq":"1"}],"return_code":0}`}, wantRequests: 2},
		{name: "gives up after one retry", responses: []string{`{"return_code":5,"return_msg":"[1700:limit]"}`, `{"return_code":5,"return_msg":"[1701:limit]"}`, `{"result_list":[],"return_code":0}`}, wantErr: true, wantRequests: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(tt.responses[requests]))
				requests++
			}))
			defer server.Close()

			sleeps := &recordedSleeps{}
			_, err := newCachedOrderTestClient(t, server.URL, WithSleep(sleeps.sleep)).ReserveList(context.Background(), ReserveListRequest{})
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantRequests, requests)
			assert.Equal(t, []time.Duration{time.Second}, sleeps.durations)
		})
	}
}

func TestStockDetailSendsRequestAndRetriesHTTPRateLimit(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		assert.Equal(t, stockInfoEndpoint, r.URL.Path)
		assert.Equal(t, "ka10100", r.Header.Get("api-id"))
		assert.Equal(t, map[string]string{"stk_cd": "005930"}, decodeStringBody(t, r))
		if requests == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"code":"005930","name":"삼성전자","nxtEnable":"Y","return_code":0,"return_msg":"ok"}`))
	}))
	defer server.Close()

	sleeps := &recordedSleeps{}
	detail, err := newCachedOrderTestClient(t, server.URL, WithSleep(sleeps.sleep)).StockDetail(context.Background(), "005930")
	require.NoError(t, err)
	assert.Equal(t, "Y", detail.NXTEnable)
	assert.Equal(t, 2, requests)
}

func TestMinRequestIntervalSpacesConsecutiveRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":"005930","nxtEnable":"N","return_code":0}`))
	}))
	defer server.Close()

	now := mustTime(t, "20260611100000")
	sleeps := &recordedSleeps{}
	c := newCachedOrderTestClient(t, server.URL,
		WithMinRequestInterval(time.Second),
		WithNow(func() time.Time { return now }),
		WithSleep(func(ctx context.Context, d time.Duration) error {
			now = now.Add(d)
			return sleeps.sleep(ctx, d)
		}),
	)

	_, err := c.StockDetail(context.Background(), "005930")
	require.NoError(t, err)
	now = now.Add(300 * time.Millisecond)
	_, err = c.StockDetail(context.Background(), "005930")
	require.NoError(t, err)
	now = now.Add(2 * time.Second)
	_, err = c.StockDetail(context.Background(), "005930")
	require.NoError(t, err)

	assert.Equal(t, []time.Duration{700 * time.Millisecond}, sleeps.durations)
}
