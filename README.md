# stock-cli

이 프로젝트는 사용자 요청을 주식 작업으로 안내하는 Agent Skill과 Kiwoom REST API를 실행하는 `stock` CLI, 두 부분으로 구성됩니다.

## Agent Skill

Agent Skill 원본은 [kiwoom-domestic-stock](https://github.com/donghae0414/stock-cli/tree/main/.agents/skills/kiwoom-domestic-stock)에서 확인할 수 있습니다. 종목명·종목코드 조회, 보유종목 및 미체결 주문 조회, 차트 조회, 호가 단위 계산, 현금/신용 주문과 예약주문 준비 및 실행 흐름을 지원합니다.

사용 전 `stock` CLI를 설치하고 `stock --version`, `stock --help`로 동작을 확인해야 합니다. npm은 CLI만 설치하며 Agent Skill을 설치하거나 로드하는 별도 Agent 플랫폼 명령은 이 저장소에서 정의하지 않습니다.

종목명 조회는 정확히 하나의 `exact` 후보일 때만 자동으로 진행합니다. `single_partial` 또는 `ambiguous` 결과는 후보를 보여주고 선택을 요청하며, `not_found`나 오류에서는 중단합니다.

주문 생성·취소와 예약주문 등록·정정·취소 명령은 CLI에서 Kiwoom 요청을 즉시 전송합니다. CLI 바이너리 자체에는 dry-run이나 내장 확인 프롬프트, 잔고·보유종목·담보·호가·가격 제한 검사가 없습니다. Agent Skill의 실주문 확인 절차에서는 최종 명령과 위험 요약을 먼저 보여준 뒤, 새 메시지가 대소문자를 구분하지 않는 단일 토큰 `CONFIRM` 또는 정확히 `확인`일 때만 실행합니다.

CLI는 장기 credential을 `~/.stock/config`에 저장하고, 발급된 access token을 `~/.stock/token.json`에 별도로 cache합니다. Agent는 이 값들을 출력·요약하지 않으며 문서·로그·commit에 기록하지 않습니다. 설정 확인에는 마스킹된 출력만 사용합니다.

## stock CLI

### Installation

#### npm package

npm 배포 후에는 package manager로 설치할 수 있습니다.

```sh
npm install -g @donghae0414/stock-cli
stock --help
```

Node.js 18 이상이 필요합니다. npm package는 플랫폼별 `stock` binary를 포함하고,
설치 후 `stock` 명령을 제공합니다.

#### Go source build

소스에서 바로 빌드하려면 Go toolchain이 필요합니다.

```sh
git clone https://github.com/donghae0414/stock-cli.git
cd stock-cli
go test ./...
go build -o bin/stock ./cmd/stock
./bin/stock --help
```

아래 예시는 설치된 binary를 `stock`으로 표기합니다. 소스 빌드만 사용한다면
`stock` 대신 `./bin/stock`을 사용하면 됩니다.

### Quick Start

1. Kiwoom REST API credential을 저장합니다.

```sh
stock config set
```

2. 설정 저장 위치와 마스킹된 설정을 확인합니다.

```sh
stock config path
stock config show
```

3. read-only 명령으로 동작을 확인합니다.

```sh
stock market tick --price 353333
stock codes lookup --name 삼성전자
stock accounts list
```

`stock accounts list`, `stock codes lookup`, `stock chart ...`, `stock orders ...`
명령은 Kiwoom credential이 필요합니다. `stock market tick`은 로컬 계산만 수행하며
credential이나 token cache를 읽지 않습니다.

### Credential and Token Safety

`stock config set`은 Kiwoom App Key와 Secret Key를 `~/.stock/config`에 저장합니다.
설정 디렉토리는 `0700`, 설정 파일은 `0600` 권한으로 보정됩니다.

발급된 Kiwoom access token은 `~/.stock/token.json`에 별도로 cache됩니다.
`~/.stock/config`에는 장기 credential만 저장하며 token 값은 저장하지 않습니다.
문서, 로그, commit, issue에 App Key, Secret Key, access token을 넣지 마세요.

자세한 token 발급/캐시 정책은 [docs/config-commands.md](docs/config-commands.md)와
[docs/account-commands.md](docs/account-commands.md)를 참고하세요.

### Command Shape

```sh
stock [resource] <command> [options]
```

Global options:

| Option | Description |
| --- | --- |
| `--help`, `-h` | Show help. |
| `--version`, `-v` | Print the CLI version. |

Top-level command groups:

| Group | Purpose |
| --- | --- |
| `config` | Manage Kiwoom credential configuration. |
| `accounts` | Read normalized Kiwoom account holdings. |
| `codes` | Resolve Korean stock names to six-digit stock codes. |
| `market` | Run local market-rule helpers. |
| `chart` | Read normalized Kiwoom chart candles. |
| `orders` | Read, create, and cancel Kiwoom orders, and register, list, modify, and cancel reserve orders. |

### Config Commands

`stock config` stores and displays Kiwoom credential configuration.

#### Commands

| Command | Description |
| --- | --- |
| `stock config set` | Interactively save Kiwoom App Key and Secret Key. |
| `stock config show` | Show masked credential values and their source. |
| `stock config path` | Print the config file path. |

#### Options

| Command | Options |
| --- | --- |
| `stock config set` | none |
| `stock config show` | none |
| `stock config path` | none |

#### Example input

```sh
stock config path
stock config show
```

#### Example output

```text
/Users/alice/.stock/config
```

```text
appkey:      abcd****wxyz  (source: /Users/alice/.stock/config)
secretkey:   ****          (source: /Users/alice/.stock/config)
config_file: ~/.stock/config
```

Detailed config behavior is documented in [docs/config-commands.md](docs/config-commands.md).

### Account Commands

`stock accounts list` calls Kiwoom account APIs and prints normalized holdings as
a JSON array.

#### Commands

| Command | Description |
| --- | --- |
| `stock accounts list` | Return current holdings, excluding zero-quantity and Kiwoom detail rows. |
| `stock accounts list --credit-detail` | Return cash rows plus credit loan-date detail rows. |

#### Options

| Option | Description |
| --- | --- |
| `--credit-detail` | Show credit holdings by loan date. Defaults to `false`. |

#### Example input

```sh
stock accounts list
stock accounts list --credit-detail
```

#### Example output

```json
[
  {
    "stock_code": "005930",
    "stock_name": "삼성전자",
    "current_price": 74100,
    "purchase_price": 70000,
    "profit_rate": 5.86,
    "purchase_amount": 70000,
    "holding_quantity": 1,
    "orderable_quantity": 1,
    "funding_type": "cash"
  }
]
```

Credit detail output adds `loan_date`:

```json
[
  {
    "stock_code": "005930",
    "stock_name": "삼성전자",
    "current_price": 74100,
    "purchase_price": 70000,
    "profit_rate": 5.86,
    "purchase_amount": 70000,
    "holding_quantity": 1,
    "orderable_quantity": 1,
    "funding_type": "credit",
    "loan_date": "20260601"
  }
]
```

Detailed account API mapping and filtering rules are documented in
[docs/account-commands.md](docs/account-commands.md).

### Code Lookup Commands

`stock codes lookup` resolves Korean stock names to Kiwoom six-digit stock
codes.

#### Commands

| Command | Description |
| --- | --- |
| `stock codes lookup` | Return exact, partial, ambiguous, or not-found candidates for one or more names. |

#### Options

| Option | Description |
| --- | --- |
| `--name string` | Stock name query. Repeat for multiple names. Required at least once. |
| `--limit string` | Maximum candidates per query. Defaults to `10`. |

#### Example input

```sh
stock codes lookup --name 삼성전자
stock codes lookup --name 삼성전자 --name 하이닉스 --limit 10
```

#### Example output

```json
{
  "ok": true,
  "queries": [
    {
      "query": "삼성전자",
      "status": "exact",
      "match_type": "exact",
      "candidates": [
        {
          "code": "005930",
          "name": "삼성전자",
          "market_name": "거래소",
          "match_type": "exact",
          "up_name": "전기전자"
        }
      ],
      "total_candidates": 1,
      "truncated": false
    }
  ],
  "errors": []
}
```

If `status` is `ambiguous`, choose a candidate before running stock-code-only
commands such as `chart` or `orders`.

Detailed lookup ranking and error output are documented in
[docs/codes-commands.md](docs/codes-commands.md).

### Market Helper Commands

`stock market` contains local helper commands. These commands do not call
Kiwoom, do not read credentials, and do not touch token cache.

#### Commands

| Command | Description |
| --- | --- |
| `stock market tick` | Calculate the Korean stock tick size and nearest valid tick prices. |

#### Options

| Option | Description |
| --- | --- |
| `--price string` | Positive whole-won stock price. Required. |

#### Example input

```sh
stock market tick --price 353333
```

#### Example output

```json
{
  "price": 353333,
  "tick_size": 500,
  "lower_price": 353000,
  "upper_price": 353500,
  "is_valid_tick": false
}
```

Detailed tick-size boundaries are documented in
[docs/market-commands.md](docs/market-commands.md).

### Chart Commands

`stock chart` returns normalized Kiwoom candle data.

#### Commands

| Command | Description |
| --- | --- |
| `stock chart day` | Return daily candles. |
| `stock chart week` | Return weekly candles. |
| `stock chart minute` | Return minute candles. |

#### Options

| Option | Commands | Description |
| --- | --- | --- |
| `--stock-code string` | day, week, minute | Six-digit stock code. Required. |
| `--count int` | day, week, minute | Number of candles, `1..600`. Defaults to `120`. |
| `--to string` | day, week | End date in `YYYYMMDD`. Defaults to current local date. |
| `--interval int` | minute | Minute interval: `1`, `3`, `5`, `10`, `15`, `30`, `45`, or `60`. Required. |
| `--to string` | minute | End time in `YYYYMMDD` or `YYYYMMDDHHmmss`. Defaults to current local date. |

#### Example input

```sh
stock chart day --stock-code 005930 --count 2
stock chart week --stock-code 005930 --count 2 --to 20260618
stock chart minute --stock-code 005930 --interval 1 --count 2 --to 20260618132000
```

#### Example output

Day/week:

```json
{
  "stock_code": "005930",
  "chart": "day",
  "to": "20260618",
  "count": 2,
  "candles": [
    {
      "date": "20260618",
      "close_price": 70100,
      "open_price": 69800,
      "high_price": 70500,
      "low_price": 69600,
      "trade_amount": 648525
    }
  ]
}
```

Minute:

```json
{
  "stock_code": "005930",
  "chart": "minute",
  "to": "20260618132000",
  "count": 2,
  "candles": [
    {
      "timestamp": "20260618132000",
      "close_price": 78800,
      "open_price": 78850,
      "high_price": 78900,
      "low_price": 78800
    }
  ],
  "interval": 1
}
```

Detailed chart API mapping and normalization rules are documented in
[docs/chart-commands.md](docs/chart-commands.md).

### Order Commands

`stock orders` reads open orders and can submit live Kiwoom order requests.

Important: `stock orders create ...` places real Kiwoom orders immediately, and
`stock orders cancel ...` sends real cancellation requests immediately. The CLI
does not perform confirmation, dry-run, quote checks, cash checks, collateral
checks, loan checks, holdings checks, or price-limit checks. Those safety checks
belong in the workflow or human process that calls this CLI.

#### Commands

| Command | Description |
| --- | --- |
| `stock orders list` | Return current open/unfilled order rows. |
| `stock orders create cash` | Submit a cash buy or sell order. |
| `stock orders create credit` | Submit a credit buy or sell order. |
| `stock orders cancel cash` | Cancel a cash order. |
| `stock orders cancel credit` | Cancel a credit order. |
| `stock orders reserve create cash` | Register a cash reserve (예약) buy or sell order. |
| `stock orders reserve create credit` | Register a credit/loan reserve buy or sell order. |
| `stock orders reserve list` | Return reserve orders for one order send date (KRX and NXT merged). |
| `stock orders reserve modify price` | Change the price of a reserve order. |
| `stock orders reserve modify end-date` | Change the end date of a period reserve order. |
| `stock orders reserve cancel` | Cancel a reserve order. |

#### Options

`stock orders list`:

| Option | Description |
| --- | --- |
| `--side string` | `all`, `buy`, or `sell`. Defaults to `all`. |
| `--stock-code string` | Optional six-digit stock code filter. |

`stock orders create cash`:

| Option | Description |
| --- | --- |
| `--side string` | `buy` or `sell`. Required. |
| `--stock-code string` | Six-digit stock code. Required. |
| `--order-type string` | `limit` or `market`. Required. |
| `--quantity string` | Positive whole-share quantity. Required. |
| `--price string` | Per-share limit price. Required for `limit`; invalid for `market`. |
| `--trading-venue string` | `SOR`, `KRX`, or `NXT`. Defaults to `SOR`. |

`stock orders create credit` adds:

| Option | Description |
| --- | --- |
| `--loan-selection string` | Credit sell only: `individual` or `aggregate`. |
| `--loan-date string` | Required for `--loan-selection individual`; invalid with `aggregate` and credit buy. |

`stock orders cancel cash` and `stock orders cancel credit`:

| Option | Description |
| --- | --- |
| `--stock-code string` | Six-digit stock code. Required. |
| `--original-order-id string` | Original order identifier. Required and preserved as a string. |
| `--quantity string` | Positive cancel quantity. Omit to cancel all remaining quantity. |
| `--trading-venue string` | `SOR`, `KRX`, or `NXT`. Defaults to `SOR`. |

#### Example input

Read-only order list:

```sh
stock orders list
stock orders list --side buy --stock-code 005930
```

Live order examples:

```sh
stock orders create cash --side buy --stock-code 005930 --order-type limit --quantity 1 --price 74100
stock orders create credit --side sell --stock-code 005930 --order-type limit --quantity 3 --price 6450 --loan-selection aggregate
stock orders cancel cash --stock-code 005930 --original-order-id 0000140
stock orders cancel credit --stock-code 005930 --original-order-id 0001615
```

#### Example output

Order list:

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

Create order:

```json
{
  "order_id": "0000024",
  "trading_venue": "SOR"
}
```

Cancel order:

```json
{
  "order_id": "0000141",
  "base_original_order_id": "0000140",
  "cancelled_quantity": 1
}
```

#### Reserve orders

Reserve orders are accepted from 16:00 to 07:30 KST on the next business day
and sent at 08:00 (NXT) or 08:20 (KRX). Kiwoom does not check balance, margin,
or price limits at registration, so a successful `reserve create` only means
the reservation was registered; check `stock orders reserve list` after the
send time. Reserve commands support only `KRX` and `NXT`.

```sh
stock orders reserve create cash --side buy --stock-code 005930 --order-type limit --quantity 1 --price 74100
stock orders reserve create credit --side sell --stock-code 005930 --order-type limit --quantity 3 --price 6450 --loan-date 20261120 \
  --reserve-type period-remaining --start-date 20261203 --end-date 20261219
stock orders reserve list --status pending
stock orders reserve modify price --registered-date 20261202 --seq 0034936 --order-type limit --stock-code 100090 --reserve-type single --trading-venue KRX --price 12500
stock orders reserve cancel --order-date 20261202 --registered-date 20261202 --seq 0034936 --reserve-type single
```

When `--trading-venue` is omitted, `reserve create` looks up the stock with
Kiwoom `ka10100` and uses `NXT` when the stock supports it, otherwise `KRX`.

Reserve create/modify output:

```json
{
  "registered_date": "20261202",
  "registered_seq": "0034936",
  "trading_venue": "KRX"
}
```

Detailed order API mapping, validation rules, and live smoke cautions are
documented in [docs/order-commands.md](docs/order-commands.md).
