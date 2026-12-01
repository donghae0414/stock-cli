# Stock CLI Order 명령

`stock orders list`는 agent가 소비할 수 있도록 정규화된 Kiwoom 미체결 주문 row를
반환합니다. Kiwoom `ka10075`를 호출하고, 출력 전에 continuation page를 따라가며,
100 page safety limit까지 처리합니다.

`stock orders create cash`, `stock orders create credit`, `stock orders cancel
cash`, `stock orders cancel credit`은 live Kiwoom 주문 요청을 즉시 제출합니다.
확인, dry-run 정책, quote check, 현금 check, 담보 check, 대출 check, 보유수량
check, 가격제한 check는 이 CLI primitive가 아니라 이 CLI를 호출하는 Skill 또는
workflow의 책임입니다.

예약주문(`stock orders reserve ...`)은 아래 [예약주문 명령](#예약주문-명령) 절을
참고하세요.

## 명령

```sh
./bin/stock orders list
./bin/stock orders list --side buy
./bin/stock orders list --side sell --stock-code 005930
./bin/stock orders create cash --side buy --stock-code 005930 --order-type limit --quantity 1 --price 74100
./bin/stock orders create cash --side sell --stock-code 005930 --order-type market --quantity 1
./bin/stock orders cancel cash --stock-code 005930 --original-order-id 0000140
./bin/stock orders create credit --side buy --stock-code 005930 --order-type limit --quantity 1 --price 74100
./bin/stock orders create credit --side sell --stock-code 005930 --order-type limit --quantity 3 --price 6450 --loan-selection aggregate
./bin/stock orders create credit --side sell --stock-code 005930 --order-type limit --quantity 3 --price 6450 --loan-selection individual --loan-date 20260601
./bin/stock orders cancel credit --stock-code 005930 --original-order-id 0001615
```

옵션:

| 옵션 | 값 | 목적 |
| --- | --- | --- |
| `--side` | `all`, `buy`, `sell` | Kiwoom `trde_tp` 값 `0`, `2`, `1`로 mapping합니다. 기본값은 `all`입니다. |
| `--stock-code` | 6자리 숫자 | 한 종목으로 filter합니다. 없으면 모든 종목을 조회합니다. |

거래소 구분은 옵션으로 노출하지 않습니다. 요청은 항상 통합 거래소 값
`stex_tp: "0"`을 사용합니다.

## Cash Create 명령

`stock orders create cash`는 Kiwoom 현금 매수 또는 현금 매도 주문 API를
호출합니다.

옵션:

| 옵션 | 값 | 목적 |
| --- | --- | --- |
| `--side` | `buy`, `sell` | `buy`는 `kt10000`, `sell`은 `kt10001`을 호출합니다. |
| `--stock-code` | 6자리 숫자 | 필수 종목 코드입니다. |
| `--order-type` | `limit`, `market` | `limit`은 Kiwoom `trde_tp: "0"`, `market`은 `trde_tp: "3"`으로 mapping합니다. |
| `--quantity` | 양의 정수 | 정수 주식 주문수량입니다. |
| `--price` | 양의 정수 | 1주당 지정가 가격입니다. `limit`에서는 필수이고, `market`에서는 거부됩니다. 총 주문금액이 아닙니다. |
| `--trading-venue` | `SOR`, `KRX`, `NXT` | 기본값은 `SOR`이며 Kiwoom `dmst_stex_tp`로 mapping합니다. |

지정가 매수 예시:

```sh
./bin/stock orders create cash --side buy --stock-code 005930 --order-type limit --quantity 1 --price 74100
```

시장가 매도 예시:

```sh
./bin/stock orders create cash --side sell --stock-code 005930 --order-type market --quantity 1
```

`--order-type market`과 함께 `--price`를 전달하면 credential 로드나 Kiwoom 요청
전에 CLI validation error가 됩니다.

지정가 매수 요청 body:

```json
{
  "dmst_stex_tp": "SOR",
  "stk_cd": "005930",
  "ord_qty": "1",
  "ord_uv": "74100",
  "trde_tp": "0",
  "cond_uv": ""
}
```

시장가 매도 요청 body:

```json
{
  "dmst_stex_tp": "SOR",
  "stk_cd": "005930",
  "ord_qty": "1",
  "ord_uv": "",
  "trde_tp": "3",
  "cond_uv": ""
}
```

성공 출력은 정규화됩니다.

```json
{
  "order_id": "0000024",
  "trading_venue": "SOR"
}
```

## Cash Cancel 명령

`stock orders cancel cash`는 Kiwoom 현금 취소 API `kt10003`을 호출합니다.

옵션:

| 옵션 | 값 | 목적 |
| --- | --- | --- |
| `--stock-code` | 6자리 숫자 | 필수 종목 코드입니다. |
| `--original-order-id` | 숫자 | 필수 원주문 번호입니다. 선행 zero를 포함해 문자열로 보존합니다. |
| `--quantity` | 양의 정수 | 선택 취소 수량입니다. 생략하면 `cncl_qty: "0"`으로 잔량 전체를 취소합니다. |
| `--trading-venue` | `SOR`, `KRX`, `NXT` | 기본값은 `SOR`이며 Kiwoom `dmst_stex_tp`로 mapping합니다. |

잔량 전체 취소:

```sh
./bin/stock orders cancel cash --stock-code 005930 --original-order-id 0000140
```

요청 body:

```json
{
  "dmst_stex_tp": "SOR",
  "orig_ord_no": "0000140",
  "stk_cd": "005930",
  "cncl_qty": "0"
}
```

성공 출력은 정규화됩니다.

```json
{
  "order_id": "0000141",
  "base_original_order_id": "0000140",
  "cancelled_quantity": 1
}
```

## Credit Create 명령

`stock orders create credit`은 Kiwoom 신용 매수 또는 신용 매도 주문 API를
호출합니다.

옵션:

| 옵션 | 값 | 목적 |
| --- | --- | --- |
| `--side` | `buy`, `sell` | `buy`는 `kt10006`, `sell`은 `kt10007`을 호출합니다. |
| `--stock-code` | 6자리 숫자 | 필수 종목 코드입니다. |
| `--order-type` | `limit`, `market` | `limit`은 Kiwoom `trde_tp: "0"`, `market`은 `trde_tp: "3"`으로 mapping합니다. |
| `--quantity` | 양의 정수 | 정수 주식 주문수량입니다. |
| `--price` | 양의 정수 | 1주당 지정가 가격입니다. `limit`에서는 필수이고, `market`에서는 거부됩니다. 총 주문금액이 아닙니다. |
| `--trading-venue` | `SOR`, `KRX`, `NXT` | 기본값은 `SOR`이며 Kiwoom `dmst_stex_tp`로 mapping합니다. |
| `--loan-selection` | `individual`, `aggregate` | 신용 매도에서만 필수입니다. `individual`은 `crd_deal_tp: "33"`, `aggregate`는 `crd_deal_tp: "99"`로 mapping합니다. |
| `--loan-date` | `YYYYMMDD` | `--loan-selection individual`과 함께 필수입니다. `aggregate`에서는 거부되고, 신용 매수에서도 거부됩니다. |

신용 매수 지정가 예시:

```sh
./bin/stock orders create credit --side buy --stock-code 005930 --order-type limit --quantity 1 --price 74100
```

신용 매도 aggregate 예시:

```sh
./bin/stock orders create credit --side sell --stock-code 005930 --order-type limit --quantity 3 --price 6450 --loan-selection aggregate
```

신용 매도 individual loan-date 예시:

```sh
./bin/stock orders create credit --side sell --stock-code 005930 --order-type limit --quantity 3 --price 6450 --loan-selection individual --loan-date 20260601
```

`--order-type market`과 함께 `--price`를 전달하면 credential 로드나 Kiwoom 요청
전에 CLI validation error가 됩니다. `--loan-selection aggregate`와 함께
`--loan-date`를 전달하는 것도 credential 또는 network 전에 validation error가
됩니다.

신용 매수 지정가 주문 요청 body:

```json
{
  "dmst_stex_tp": "SOR",
  "stk_cd": "005930",
  "ord_qty": "1",
  "ord_uv": "74100",
  "trde_tp": "0",
  "cond_uv": ""
}
```

신용 매도 aggregate 지정가 주문 요청 body:

```json
{
  "dmst_stex_tp": "SOR",
  "stk_cd": "005930",
  "ord_qty": "3",
  "ord_uv": "6450",
  "trde_tp": "0",
  "crd_deal_tp": "99",
  "crd_loan_dt": "",
  "cond_uv": ""
}
```

신용 매도 individual 시장가 주문 요청 body:

```json
{
  "dmst_stex_tp": "SOR",
  "stk_cd": "005930",
  "ord_qty": "3",
  "ord_uv": "",
  "trde_tp": "3",
  "crd_deal_tp": "33",
  "crd_loan_dt": "20260601",
  "cond_uv": ""
}
```

성공 출력은 정규화됩니다.

```json
{
  "order_id": "0001615",
  "trading_venue": "SOR"
}
```

## Credit Cancel 명령

`stock orders cancel credit`은 Kiwoom 신용 취소 API `kt10009`를 호출합니다.

옵션:

| 옵션 | 값 | 목적 |
| --- | --- | --- |
| `--stock-code` | 6자리 숫자 | 필수 종목 코드입니다. |
| `--original-order-id` | 숫자 | 필수 원주문 번호입니다. 선행 zero를 포함해 문자열로 보존합니다. |
| `--quantity` | 양의 정수 | 선택 취소 수량입니다. 생략하면 `cncl_qty: "0"`으로 잔량 전체를 취소합니다. |
| `--trading-venue` | `SOR`, `KRX`, `NXT` | 기본값은 `SOR`이며 Kiwoom `dmst_stex_tp`로 mapping합니다. |

잔량 전체 취소:

```sh
./bin/stock orders cancel credit --stock-code 005930 --original-order-id 0001615
```

요청 body:

```json
{
  "dmst_stex_tp": "SOR",
  "orig_ord_no": "0001615",
  "stk_cd": "005930",
  "cncl_qty": "0"
}
```

성공 출력은 정규화됩니다.

```json
{
  "order_id": "0001695",
  "base_original_order_id": "0001615",
  "cancelled_quantity": 1
}
```

## 오류 출력

성공 JSON은 최소 필드만 유지하고 Kiwoom `return_code` 또는 `return_msg`를 포함하지
않습니다. 오류 출력은 다릅니다. Kiwoom이 nonzero business `return_code`를
반환하면 CLI는 parse된 Kiwoom `return_msg`를 error에 포함하여 사람과 CLI 사용
agent가 upstream API 실패를 진단할 수 있게 합니다.

오류 shape 예시:

```text
Kiwoom cash buy order failed return_code=9 return_msg="cash order rejected"
```

```text
Kiwoom credit sell order failed return_code=9 return_msg="credit order rejected"
```

HTTP error summary도 Kiwoom이 제공하는 경우 parse된 `return_msg`를 포함합니다.
전체 raw response body, 발급 token 필드, `authorization` 필드, app key, secret
key는 dump하지 않습니다. `return_msg`는 Kiwoom이 제어하는 diagnostic output으로
취급하세요. 복구 loop에는 유용하지만 public log에 그대로 복사할 대상은 아닙니다.

## Kiwoom API Mapping

`stock orders list`는 Kiwoom 주문 조회 요청 `ka10075`를 호출합니다.

```http
POST https://api.kiwoom.com/api/dostk/acnt
Content-Type: application/json;charset=UTF-8
authorization: Bearer <token>
cont-yn: N
next-key:
api-id: ka10075
```

`stock orders create cash`와 `stock orders cancel cash`는 현금 주문 endpoint를
호출합니다.

```http
POST https://api.kiwoom.com/api/dostk/ordr
Content-Type: application/json;charset=UTF-8
authorization: Bearer <token>
cont-yn: N
next-key:
api-id: kt10000 | kt10001 | kt10003
```

`stock orders create credit`과 `stock orders cancel credit`은 신용 주문
endpoint를 호출합니다.

```http
POST https://api.kiwoom.com/api/dostk/crdordr
Content-Type: application/json;charset=UTF-8
authorization: Bearer <token>
cont-yn: N
next-key:
api-id: kt10006 | kt10007 | kt10009
```

모든 종목과 모든 side 요청 body:

```json
{
  "all_stk_tp": "0",
  "trde_tp": "0",
  "stk_cd": "",
  "stex_tp": "0"
}
```

삼성전자 매수 주문 조회 body:

```json
{
  "all_stk_tp": "1",
  "trde_tp": "2",
  "stk_cd": "005930",
  "stex_tp": "0"
}
```

응답 header가 `cont-yn: Y`를 반환하면 명령은 반환된 `next-key`로 다음 page를
요청하고, 응답이 끝나거나 100 page safety limit에 도달할 때까지 모든 page의
row를 merge합니다. Public output에는 pagination metadata가 포함되지 않습니다.
반복되는 `next-key`는 같은 page를 무한 재생하지 않도록 upstream continuation
error로 처리합니다.

## 출력 계약

명령은 bare JSON array를 반환합니다. Item은 정규화된 `snake_case` 필드만
포함합니다.

| 필드 | Source | Notes |
| --- | --- | --- |
| `order_id` | `ord_no` | 선행 zero를 포함해 문자열로 보존합니다. |
| `original_order_id` | `orig_ord_no` | `0000000`을 포함해 문자열로 보존합니다. |
| `stock_code` | `stk_cd` | 종목 코드입니다. |
| `stock_name` | `stk_nm` | 종목명입니다. |
| `side` | `io_tp_nm` | `io_tp_nm`이 `매수`만 포함하면 `buy`, `매도`만 포함하면 `sell`, 그 외는 `unknown`입니다. 앞의 `+`/`-` marker는 side 분류에 사용하지 않습니다. |
| `trading_venue` | `stex_tp` | `stex_tp == "0"`이면 `SOR`, `stex_tp == "1"`이면 `KRX`, `stex_tp == "2"`이면 `NXT`입니다. 알 수 없는 non-empty 값은 `UNKNOWN_<raw>`로 보존하고 blank 값은 `UNKNOWN`이 됩니다. |
| `ordered_quantity` | `ord_qty` | 절댓값 숫자 수량으로 parse합니다. |
| `ordered_price` | `ord_pric` | 절댓값 숫자 가격으로 parse합니다. |
| `unfilled_quantity` | `oso_qty` | 절댓값 숫자 수량으로 parse합니다. |
| `funding_type` | `io_tp_nm` | `io_tp_nm`에 `신용`이 포함되면 `credit`, 그 외는 `cash`입니다. |
| `filled_quantity` | `cntr_qty` | 절댓값 숫자 수량으로 parse합니다. |
| `current_price` | `cur_prc` | 절댓값 숫자 가격으로 parse합니다. Kiwoom `+`/`-` prefix는 marker입니다. |

Raw `io_tp_nm`, raw `stex_tp`, 그 외 raw Kiwoom 응답 필드는 의도적으로 출력하지
않습니다. `trading_venue`는 향후 cancel 또는 amend 명령에 필요한 주문 venue/routing
값을 전달하는 안정적인 agent-facing 필드입니다. 알 수 없는 Kiwoom `stex_tp` 값은
전체 list를 실패시키는 대신 정규화된 필드에 보존하므로, agent가 나중 작업에
필요한 주문 번호를 유지하면서 unmapped venue를 분명히 볼 수 있습니다.

`side`와 `funding_type`은 안정적인 정규화 필드를 소비할 수 있도록 공개 schema의
일부입니다. 둘 다 Kiwoom `io_tp_nm` wording에서 파생됩니다. 예상하지 못했거나
모호한 side wording은 전체 list를 실패시키거나 buy/sell 방향을 추측하지 않고
`unknown`으로 출력합니다.

예시 shape:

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

## 예약주문 명령

`stock orders reserve`는 Kiwoom 국내주식 예약주문 TR을 호출합니다. create, modify, cancel은 live
예약주문을 즉시 등록/정정/취소합니다. 스펙은 Kiwoom API 가이드와 읽기 전용 실측으로
확인했습니다([확인 절차](kiwoom-api-spec-research.md)).

- 접수 가능 시간: 16:00 ~ 익영업일 07:30(주말·공휴일 접수 가능). 전송: NXT 08:00, KRX 08:20.
- 접수 시점에는 잔고·증거금·호가를 검증하지 않는 가주문입니다. 실제 접수·거부는 전송
  시각 이후 `reserve list`의 `status_message`로 확인합니다.
- 거래소는 `KRX`, `NXT`만 지원합니다. `SOR`은 validation error입니다.
- 기간예약은 지정가만 가능하고 종료일은 시작일 기준 최대 30일입니다. CLI는 시작일 ≤ 종료일만
  검사하고 30일 제한, 과거 날짜, 접수 시간은 Kiwoom 판정에 맡깁니다.
- 일자별 예약 조회 `kt03317`은 주문전송일 기준 `kt03318`과 조회 축이 같아 구현하지 않았습니다.

### `stock orders reserve create cash|credit`

`cash`는 `kt03311`(매수)/`kt03312`(매도), `credit`은 `kt03315`(매수)/`kt03316`(매도)을
호출합니다.

| 옵션 | 값 | 목적 |
| --- | --- | --- |
| `--side` | `buy`, `sell` | 필수. |
| `--stock-code` | 6자리 숫자 | 필수. |
| `--order-type` | `limit`, `market`, `conditional-limit` | 필수. `trde_tp` `00`/`03`/`05`. |
| `--quantity` | 양의 정수 | 필수. 문자열로 보존합니다. |
| `--price` | 양의 정수 | `limit`/`conditional-limit`에서 필수, `market`에서 거부. |
| `--trading-venue` | `KRX`, `NXT` | 생략하면 `ka10100`의 `nxtEnable == "Y"`일 때 `NXT`, 아니면 `KRX`. 조회가 실패하면 주문하지 않고 오류로 종료합니다. |
| `--reserve-type` | `single`, `period-remaining`, `period-quantity` | 기본값 `single`. `rsrv_ord_tp` `1`/`2`/`3`(일반/기간예약 잔량/기간예약 지정수량). |
| `--start-date`, `--end-date` | `YYYYMMDD` | `period-*`에서 필수, `single`에서 거부. `period-*`는 `limit`만 허용. |
| `--credit-type` (`credit`만) | 매수 `margin-buy`(03), `short-repay`(77) / 매도 `margin-repay`(33), `loan-repay`(88) | 기본값: 매수 `margin-buy`, 매도 `margin-repay`. side와 맞지 않으면 거부. |
| `--loan-date` (`credit`만) | `YYYYMMDD` | `short-repay`, `margin-repay`, `loan-repay`에서 필수, `margin-buy`에서 거부. |

기간예약 신용 매도 요청 body(`kt03316`):

```json
{
  "rsrv_ord_tp": "2",
  "trde_tp": "00",
  "crd_deal_tp": "33",
  "crd_loan_dt": "20261120",
  "stk_cd": "005930",
  "ord_qty": "3",
  "ord_uv": "6450",
  "strt_dt": "20261203",
  "end_dt": "20261219",
  "dmst_stex_tp": "NXT"
}
```

현금 예약 요청 body(`kt03311`/`kt03312`)는 `crd_deal_tp`, `crd_loan_dt`가 없고 나머지는
같습니다. 빈 값은 `""`로 보냅니다.

성공 출력:

```json
{
  "registered_date": "20261202",
  "registered_seq": "0034936",
  "trading_venue": "KRX"
}
```

### `stock orders reserve list`

`kt03318`을 주문전송일 기준(`base_dt_tp: "0"`), 전체 예약구분(`rsrv_ord_tp: "0"`)으로
호출합니다. 주문전송일 기준에서는 Kiwoom이 `base_dt`를 받지 않으므로(`1517: 기준일 구분이
주문전송일(0)인 경우 기준일자는 입력할 수 없습니다.`) 날짜 옵션이 없고 `base_dt: ""`를 보냅니다.
가이드 예시(`base_dt_tp: "0"`과 `base_dt` 동시 지정)는 실제 서버에서 거부됩니다.

| 옵션 | 값 | 목적 |
| --- | --- | --- |
| `--status` | `all`, `pending` | 기본값 `all`. `qry_tp` `0`/`1`. `all`은 취소된 예약도 포함합니다. |
| `--trading-venue` | `KRX`, `NXT` | 생략하면 KRX, NXT 순서로 각각 조회해 합칩니다. |

Kiwoom은 거래소 없이 전체를 조회할 수 없습니다(`1511 필수입력 파라미터=dmst_stex_tp`). 결과가
없으면 `return_code=20`,
`571396:예약주문내역이 없습니다.`를 반환하는데, CLI는 이를 빈 목록으로 처리합니다.

출력은 bare JSON array입니다. 필드명은 modify/cancel 플래그와 1:1로 맞춰 그대로 옮겨 쓸 수
있습니다.

| 필드 | Source | Notes |
| --- | --- | --- |
| `registered_date` | `rgst_dt` | `--registered-date` |
| `registered_seq` | `rgst_seq` | `--seq`. 문자열 보존. |
| `reserve_registered_date` | `rsrv_rgst_dt` | 예약 신청일. |
| `order_date` | `ord_dt` | 주문전송일. cancel의 `--order-date`. |
| `reserve_type` | `rsrv_ord_tp` | `single`/`period-remaining`/`period-quantity`, 그 외 `UNKNOWN_<raw>`. |
| `side` | `slby_tp` | `1` → `sell`, `2` → `buy`, 그 외 `UNKNOWN_<raw>`. |
| `order_type` | `trde_tp` | `limit`/`market`/`conditional-limit`, 그 외 `UNKNOWN_<raw>`. |
| `funding_type` | `crd_deal_tp` | `00`이면 `cash`, 그 외 `credit`. |
| `credit_type` | `crd_deal_tp` | `margin-buy`/`short-repay`/`margin-repay`/`loan-repay`, 현금은 `""`, 그 외 `UNKNOWN_<raw>`. |
| `loan_date` | `crd_loan_dt` | |
| `stock_code` | `stk_cd` | `A` 접두어 제거. |
| `stock_name` | `stk_nm` | |
| `ordered_quantity`, `ordered_price` | `orig_ord_qty`, `orig_ord_uv` | 최초 주문 값. 0-padding 제거 후 정수. |
| `order_quantity`, `order_price` | `ord_qty`, `ord_uv` | 실주문 값. 정수. |
| `filled_quantity` | `accm_cntr_qty` | 누적 체결량. 정수. |
| `start_date`, `end_date` | `strt_dt`, `end_dt` | |
| `trading_venue` | `dmst_stex_tp` | 비어 있으면 조회한 거래소. |
| `status_message` | `proc_cntn` | Kiwoom 원문(`미처리`, `취소`, `장내매수주문이 완료되었습니다.` 등). enum으로 바꾸지 않습니다. |

### `stock orders reserve modify price|end-date`

`price`는 `kt03320`, `end-date`는 `kt03321`을 호출합니다. 원예약주문 값을 모두 명시
플래그로 받습니다(조회로 보완하지 않음).

| 옵션 | `price` | `end-date` |
| --- | --- | --- |
| `--registered-date`, `--seq` | 필수 | 필수 |
| `--order-type` | 필수, `limit`/`conditional-limit`(시장가 예약은 단가 정정 불가) | 없음(`trde_tp: "00"` 고정) |
| `--stock-code` | 필수 | 필수 |
| `--reserve-type` | 필수 | 필수, `period-remaining`/`period-quantity`만 |
| `--trading-venue` | 필수, `KRX`/`NXT` | 필수, `KRX`/`NXT` |
| `--price` | 필수, 새 단가 | 없음 |
| `--start-date`, `--end-date` | 없음 | 필수. 시작일은 원주문 값(정정 불가), 종료일은 새 값 |

성공 출력은 create와 같은 `registered_date`, `registered_seq`, `trading_venue`입니다.

### `stock orders reserve cancel`

`kt03313`을 호출합니다. `--order-date`, `--registered-date`, `--seq`, `--reserve-type`이
모두 필수입니다. Kiwoom 응답에는 식별자가 없으므로 입력값으로 출력합니다.

```json
{
  "registered_date": "20261202",
  "registered_seq": "0034936",
  "cancelled": true
}
```

### 호출 한도

예약 명령은 한 프로세스 안의 모든 Kiwoom 호출(token 발급 포함) 사이에 최소 1초를 둡니다.
가이드의 TR별 한도는 주문 TR 초당 5회, `kt03318` 초당 1회이고, 오류코드상 그룹(`1702`)·전체
(`1701`) 한도도 있지만 값은 공개되어 있지 않아 가장 엄격한 값을 씁니다. 조회 TR(`kt03318`,
`ka10100`)은 `return_msg` 또는 HTTP 429에서 `1700`/`1701`/`1702`를 보면 1초 뒤 한 번만
재시도합니다. 주문 TR은 중복 주문을 막기 위해 재시도하지 않습니다.

### 미확인 사항

- 날짜 없는 주문전송일 기준 조회가 어떤 전송일 범위를 반환하는지. 2026-12-02 실측에서는 그날 전송
  예정(`order_date` 20261202)인 예약만 나왔습니다.
- 기간예약이 기간 내 매일 조회되는지.
- `rgst_seq`를 0-padding 없이 보내도 되는지. CLI는 입력한 문자열을 그대로 보냅니다. `reserve list`의
  `registered_seq` 값을 그대로 쓰세요.
- 유량 초과 오류(`1700`/`1701`/`1702`)의 실제 응답 형식.

## 검증 체크리스트

완료를 보고하기 전에:

```sh
gofmt -w <edited-go-files>
go test ./...
go vet ./...
go build -o bin/stock ./cmd/stock
```

선택적 live smoke 검증은 raw order row를 출력하지 않아야 합니다.

```sh
set -euo pipefail
umask 077
out="$(mktemp -t stock-orders-list.XXXXXX.json)"
export out
trap 'rm -f "$out"' EXIT
./bin/stock orders list > "$out"
python3 - <<'PY'
import json
import os

expected = {
    "order_id",
    "original_order_id",
    "stock_code",
    "stock_name",
    "side",
    "trading_venue",
    "ordered_quantity",
    "ordered_price",
    "unfilled_quantity",
    "funding_type",
    "filled_quantity",
    "current_price",
}

data = json.load(open(os.environ["out"]))
assert isinstance(data, list)
assert all(set(row) == expected for row in data)
assert all(isinstance(row["order_id"], str) for row in data)
assert all(isinstance(row["original_order_id"], str) for row in data)
assert all(row["side"] in {"buy", "sell", "unknown"} for row in data)
assert all(row["trading_venue"] in {"SOR", "KRX", "NXT", "UNKNOWN"} or row["trading_venue"].startswith("UNKNOWN_") for row in data)
print({"count": len(data), "schema": sorted(expected)})
PY
```

설정된 계좌에 미체결 주문이 없으면 `count`가 `0`일 수 있습니다. 이는 정상적인
live state이며 실패가 아닙니다.

예약주문 조회도 같은 방식으로 스키마만 확인합니다. 가이드 예시와 실제 서버 동작이 다를 수
있으므로(`base_dt` 1517 사례) 예약 조회 요청을 바꾼 뒤에는 이 읽기 전용 smoke를 한 번 실행하세요.

```sh
set -euo pipefail
umask 077
out="$(mktemp -t stock-orders-reserve-list.XXXXXX.json)"
export out
trap 'rm -f "$out"' EXIT
./bin/stock orders reserve list > "$out"
python3 - <<'PY'
import json
import os

expected = {
    "registered_date",
    "registered_seq",
    "reserve_registered_date",
    "order_date",
    "reserve_type",
    "side",
    "order_type",
    "funding_type",
    "credit_type",
    "loan_date",
    "stock_code",
    "stock_name",
    "ordered_quantity",
    "ordered_price",
    "order_quantity",
    "order_price",
    "filled_quantity",
    "start_date",
    "end_date",
    "trading_venue",
    "status_message",
}

data = json.load(open(os.environ["out"]))
assert isinstance(data, list)
assert all(set(row) == expected for row in data)
assert all(isinstance(row["registered_seq"], str) for row in data)
assert all(not row["stock_code"].startswith("A") for row in data)
assert all(row["trading_venue"] in {"KRX", "NXT"} for row in data)
print({"count": len(data), "venues": sorted({row["trading_venue"] for row in data})})
PY
```

예약주문이 없으면 `count`가 `0`입니다(Kiwoom `571396`을 빈 목록으로 처리).

기본적으로 live create/cancel smoke 검증과 예약 등록/정정/취소 smoke는 실행하지 마세요. 해당 명령은 실제
주문을 넣거나 취소할 수 있습니다. Live-order smoke를 부작용까지 명확히 인지하고
명시적으로 요청받은 경우가 아니라면 unit test와 local validation-only CLI check를
선호하세요.
