# Orders

Use order commands to list, create, or cancel Kiwoom stock orders, and to register, list, modify, or
cancel reserve orders ([Reserve Orders](#reserve-orders-예약주문)).

`orders create`, `orders cancel`, and `orders reserve create|modify|cancel` are live trading commands. They submit Kiwoom requests
immediately, so the confirmation protocol in `SKILL.md` is mandatory.

The confirmation gate is enforced by the agent workflow, not by the `stock` binary. Do not tell the
user that direct CLI invocation is protected unless CLI-side confirmation has been implemented.

## Resolve Stock Names Before Code-Only Commands

If the user supplies a name instead of a six-digit code, load `codes.md` and use `stock codes lookup`
when credentials and scope allow. Continue automatically only for one `exact` candidate. Ask the
user to choose for `single_partial` or `ambiguous`; stop on `not_found` or errors. Never use a partial
match to prepare a live order.

## List Open Orders

Read-only:

```bash
stock orders list
stock orders list --side buy
stock orders list --side sell --stock-code 005930
```

Options:

| Option | Values | Purpose |
| --- | --- | --- |
| `--side` | `all`, `buy`, `sell` | Defaults to `all`. |
| `--stock-code` | six digits | Optional stock filter. |

Output:

```json
[
  {
    "order_id": "0000069",
    "original_order_id": "0000000",
    "stock_code": "005930",
    "stock_name": "삼성전자",
    "side": "buy",
    "trading_venue": "SOR",
    "ordered_quantity": 1,
    "ordered_price": 0,
    "unfilled_quantity": 1,
    "funding_type": "cash",
    "filled_quantity": 0,
    "current_price": 74100
  }
]
```

## Cash Buy/Sell

Live trading command:

```bash
stock orders create cash \
  --side buy \
  --stock-code 005930 \
  --order-type limit \
  --quantity 1 \
  --price 74100 \
  --trading-venue SOR
```

```bash
stock orders create cash \
  --side sell \
  --stock-code 005930 \
  --order-type market \
  --quantity 1 \
  --trading-venue SOR
```

Options:

| Option | Values | Purpose |
| --- | --- | --- |
| `--side` | `buy`, `sell` | Buy or sell. |
| `--stock-code` | six digits | Required stock code. |
| `--order-type` | `limit`, `market` | Limit or market order style. |
| `--quantity` | positive integer | Whole-share quantity. |
| `--price` | positive integer | Required for limit orders; rejected for market orders. It is a per-share price, not a total amount. |
| `--trading-venue` | `SOR`, `KRX`, `NXT` | Defaults to `SOR`. |

Limit orders require `--price`. Market orders must omit `--price`.

## Credit Buy/Sell

Live trading command:

```bash
stock orders create credit \
  --side buy \
  --stock-code 005930 \
  --order-type limit \
  --quantity 1 \
  --price 74100 \
  --trading-venue SOR
```

Credit sell requires loan selection:

```bash
stock orders create credit \
  --side sell \
  --stock-code 005930 \
  --order-type limit \
  --quantity 3 \
  --price 6450 \
  --trading-venue SOR \
  --loan-selection aggregate
```

```bash
stock orders create credit \
  --side sell \
  --stock-code 005930 \
  --order-type limit \
  --quantity 3 \
  --price 6450 \
  --trading-venue SOR \
  --loan-selection individual \
  --loan-date 20260601
```

Additional credit sell options:

| Option | Values | Purpose |
| --- | --- | --- |
| `--loan-selection` | `individual`, `aggregate` | Required for credit sell only. |
| `--loan-date` | `YYYYMMDD` | Required with `individual`; rejected with `aggregate`; invalid for credit buy. |

Use `stock accounts list --credit-detail` before individual-loan credit sells to find available
loan dates.

## Cancel Orders

Live trading command:

```bash
stock orders cancel cash \
  --stock-code 005930 \
  --original-order-id 0000140 \
  --trading-venue SOR
```

```bash
stock orders cancel credit \
  --stock-code 005930 \
  --original-order-id 0001615 \
  --trading-venue SOR
```

Options:

| Option | Values | Purpose |
| --- | --- | --- |
| `--stock-code` | six digits | Required stock code. |
| `--original-order-id` | digits | Required original order id; preserve leading zeros. |
| `--quantity` | positive integer | Optional cancel quantity. Omit to cancel all remaining quantity. |
| `--trading-venue` | `SOR`, `KRX`, `NXT` | Defaults to `SOR`. |

## Confirmation Template

Before live execution, send a message like:

```text
이 주문은 Kiwoom live 주문을 즉시 전송합니다. 아래 명령을 실행하려면 CONFIRM(대소문자 무관) 또는 확인 중 하나를 한 단어로만 입력해 주세요.
```

Then show:

```bash
stock orders create cash --side buy --stock-code 005930 --order-type limit --quantity 1 --price 74100 --trading-venue SOR
```

Risk summary:

- Side: buy
- Funding type: cash
- Stock code: 005930
- Order type: limit
- Quantity: 1
- Price behavior: per-share limit price 74100
- Trading venue: SOR

For a cancel command, show the exact cancel command and use cancel-specific fields:

- Funding type: cash or credit
- Stock code and known name
- Original order ID
- Cancel quantity, or all remaining when `--quantity` is omitted
- Trading venue

Include the original side and remaining quantity only when known from `orders list` or other
open-order evidence. Cancel commands do not accept side, order type, price, loan selection, or loan
date, so do not present those as cancel command inputs.

Run the command only if the next user message is a single-word confirmation:

```text
CONFIRM (case-insensitive: confirm, Confirm, CONFIRM, etc.)
확인
```

## Result Handling

Successful create output:

```json
{
  "order_id": "0000024",
  "trading_venue": "SOR"
}
```

Successful cancel output:

```json
{
  "order_id": "0000141",
  "base_original_order_id": "0000140",
  "cancelled_quantity": 1
}
```

Summarize returned order ids and trading venue. Do not claim fill status from create output alone;
use `orders list` or later account/order evidence when needed.

## Reserve Orders (예약주문)

Reserve orders are registered now and sent to the exchange later. `reserve create`, `reserve modify`,
and `reserve cancel` are live trading commands: apply the confirmation protocol in `SKILL.md`.
`reserve list` is read-only.

Timing and rules to tell the user when relevant:

- Accepted from 16:00 until 07:30 KST on the next business day (weekends and holidays included).
  Outside that window Kiwoom rejects the request; the CLI does not check the clock.
- Sent at 08:00 for NXT and 08:20 for KRX.
- Registration does not check cash, margin, holdings, or price limits. A successful create only
  means the reservation was registered.
- Period reserve orders (`period-remaining`, `period-quantity`) accept only `limit` orders, and the
  end date can be at most 30 days after the start date. The CLI checks only start date <= end date;
  Kiwoom enforces the 30-day limit.
- Only `KRX` and `NXT` are supported. `SOR` is rejected.

### Create

Omit `--trading-venue` by default. The CLI then looks up the stock (Kiwoom `ka10100`) and uses `NXT`
when the stock supports NXT, otherwise `KRX`. Pass `--trading-venue KRX|NXT` only when the user
names a venue.

```bash
stock orders reserve create cash \
  --side buy \
  --stock-code 005930 \
  --order-type limit \
  --quantity 1 \
  --price 74100
```

```bash
stock orders reserve create credit \
  --side sell \
  --stock-code 005930 \
  --order-type limit \
  --quantity 3 \
  --price 6450 \
  --loan-date 20261120
```

| Option | Values | Purpose |
| --- | --- | --- |
| `--side` | `buy`, `sell` | Required. |
| `--stock-code` | six digits | Required. |
| `--order-type` | `limit`, `market`, `conditional-limit` | Required. Period reserve types allow only `limit`. |
| `--quantity` | positive integer | Required. |
| `--price` | positive integer | Required for `limit` and `conditional-limit`; rejected for `market`. Per-share price. |
| `--trading-venue` | `KRX`, `NXT` | Omit by default (automatic choice). |
| `--reserve-type` | `single`, `period-remaining`, `period-quantity` | Defaults to `single`. |
| `--start-date`, `--end-date` | `YYYYMMDD` | Required for period types; rejected for `single`. |
| `--credit-type` (credit) | buy: `margin-buy`, `short-repay`; sell: `margin-repay`, `loan-repay` | Defaults to `margin-buy` for buy and `margin-repay` for sell. |
| `--loan-date` (credit) | `YYYYMMDD` | Required for `short-repay`, `margin-repay`, `loan-repay`; rejected for `margin-buy`. Find loan dates with `stock accounts list --credit-detail`. |

Output:

```json
{
  "registered_date": "20261202",
  "registered_seq": "0034936",
  "trading_venue": "NXT"
}
```

After a confirmed create, tell the user the reservation is registered but not yet sent, and suggest
checking `stock orders reserve list` after the send time (08:00 NXT / 08:20 KRX); `status_message`
shows Kiwoom's processing result.

### List

```bash
stock orders reserve list
stock orders reserve list --status pending
stock orders reserve list --trading-venue NXT
```

The list uses the order send date basis and has no date option; Kiwoom decides which send dates it
returns. Without `--trading-venue` it queries KRX and NXT and merges the rows. `--status all`
(default) includes cancelled reservations; `pending` shows unprocessed ones only.

Each row has `registered_date`, `registered_seq`, `reserve_registered_date`, `order_date`,
`reserve_type`, `side`, `order_type`, `funding_type`, `credit_type`, `loan_date`, `stock_code`,
`stock_name`, `ordered_quantity`, `ordered_price`, `order_quantity`, `order_price`,
`filled_quantity`, `start_date`, `end_date`, `trading_venue`, and `status_message` (Kiwoom text such
as `미처리` or `취소`).

### Modify and Cancel

Build modify and cancel commands from a `reserve list` row; the field names match the flags. Never
guess these values.

| Flag | List field |
| --- | --- |
| `--registered-date` | `registered_date` |
| `--seq` | `registered_seq` (copy as-is, keep leading zeros) |
| `--order-date` | `order_date` |
| `--reserve-type` | `reserve_type` |
| `--order-type` | `order_type` |
| `--stock-code` | `stock_code` |
| `--trading-venue` | `trading_venue` |
| `--start-date` | `start_date` |

```bash
stock orders reserve modify price \
  --registered-date 20261202 --seq 0034936 \
  --order-type limit --stock-code 100090 --reserve-type single --trading-venue KRX \
  --price 12500
```

```bash
stock orders reserve modify end-date \
  --registered-date 20261202 --seq 0000094 \
  --stock-code 000320 --reserve-type period-remaining --trading-venue NXT \
  --start-date 20261202 --end-date 20261224
```

```bash
stock orders reserve cancel \
  --order-date 20261202 --registered-date 20261202 --seq 0034936 --reserve-type single
```

`modify price` rejects `market` reservations. `modify end-date` works only for period reservations;
the start date cannot change. Modify output matches create output. Cancel output:

```json
{
  "registered_date": "20261202",
  "registered_seq": "0034936",
  "cancelled": true
}
```

### Reserve Risk Summary

For reserve create:

- Reserve order (예약주문), registered now and sent later; not checked for cash or price limits
- Side, funding type (cash or credit) and credit type with loan date when credit
- Stock code and known name
- Order type, quantity, and per-share price behavior
- Reserve type, and start/end dates for period reservations
- Trading venue: automatic (NXT when supported, else KRX) or the user's explicit choice

For reserve modify or cancel:

- Registered date and seq, stock code and known name, reserve type, trading venue
- The change: new price, new end date, or cancellation
