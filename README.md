# ghostfolio-saxo-sync

Imports a Saxo Bank client's transactions and cash balances into
[Ghostfolio](https://ghostfol.io), from Saxo's OpenAPI on LIVE. It only reads
from Saxo: every path it requests is on an allowlist of GET endpoints.

The binary is `saxo-sync`, a static Go program on the standard library only,
configured through environment variables and one JSON file. How it gets
scheduled is up to you: run `refresh` often enough to keep the session alive,
and `sync` once a day or so.

## Running it

Saxo's access tokens last about 20 minutes and its refresh tokens about an
hour, so a session lives as long as the refreshes keep coming: run `refresh`
every 10 minutes or so. When the session is lost, `refresh` fails and a new
browser login is due.

1. `saxo-sync login` prints the address to log in at.
2. Saxo then sends the browser to the app's redirect URL. Nothing has to
   answer there.
3. `saxo-sync login '<the URL the browser landed on>'` trades its code for
   tokens. With the URL in `SAXO_CALLBACK_URL` (or a file named by
   `SAXO_CALLBACK_URL_FILE`), plain `saxo-sync login` does the same and keeps
   the code out of the process arguments.

All commands keep their state in `SAXO_STATE_DIR`, so they must share it.

## Commands

```
saxo-sync login                 print the URL to log in with, in a browser
saxo-sync login <callback-url>  trade the code in the URL the browser landed on for tokens
saxo-sync refresh               refresh the session once
saxo-sync sync [--dry-run [--json]] [--from YYYY-MM-DD] [--to YYYY-MM-DD]
                                import the transactions and cash balances of the configured accounts
saxo-sync get <path> [k=v ...]  GET one allowlisted Saxo path and print the JSON
```

- `login` and `refresh` are the only commands that touch the refresh token.
  Saxo rotates it on every refresh, so they must never run concurrently:
  two rotations race for the same refresh token, and the loser ends the
  session. `refresh` exits 1 when the session is gone or about to go. A
  failure that the next run can still make up for only logs a warning.
- `sync` and `get` read the access token and never refresh it.
- `sync --dry-run` writes nothing: it sends the activities through
  Ghostfolio's own dry run, which shows the symbol each ISIN resolves to,
  and logs what it would import. With `--json` it prints the whole report
  (activities, deletions, balances, position differences) as JSON instead.

## Environment

| Variable | |
| --- | --- |
| `SAXO_APP_KEY`, `SAXO_APP_SECRET` | the app from Saxo's developer portal |
| `SAXO_REDIRECT_URI` | the app's redirect URL |
| `SAXO_STATE_DIR` | token and login state, default `/state` |
| `SAXO_CONFIG` | the config file, default `/config.json` |
| `GHOSTFOLIO_URL`, `GHOSTFOLIO_TOKEN` | the Ghostfolio instance and its security token |
| `SAXO_CALLBACK_URL` | for `login`: the URL the browser landed on, in place of the argument |

Any of them can be given as `<NAME>_FILE`, a file holding the value.

## Config

```json
{
  "accounts": [
    { "saxoAccountId": "123456INET", "ghostfolioName": "Saxo", "importFrom": "2026-01-01" }
  ],
  "symbols": { "<ISIN>": { "symbol": "<symbol>", "dataSource": "YAHOO" } },
  "ignore": ["saxo:trade:…"]
}
```

- `importFrom`: transactions before this date are never imported (history
  entered into Ghostfolio by hand).
- `symbols`: ISINs Ghostfolio already holds under a symbol of its own. The
  rest go to the import as the ISIN, which Ghostfolio resolves through its
  data provider.
- `ignore`: Saxo transactions to leave out on purpose, by the comment they
  would get (`saxo:trade:<TradeId>`, `saxo:ca:<CorporateActionId>`,
  `saxo:booking:<BookingId>`).

## What `sync` does

It reads every transaction of the configured accounts
(`/hist/v1/transactions`), maps those from `importFrom` on to Ghostfolio
activities, leaves out those Ghostfolio already has (by their `saxo:`
comment), and imports the rest. Then it sets each account's cash balance from
`/port/v1/balances` and compares Ghostfolio's quantities with Saxo's
positions, logging any difference. Anything it can't map stops the run before
it writes anything.

## Mapping

- Trades of stocks and ETFs: BUY or SELL in the instrument's currency at the
  fill's price and time. The fee is Saxo's `TotalCost` (commission, taxes such
  as the Italian FTT, and the currency conversion) converted to the
  instrument's currency at the trade's rate.
- Cash dividends: DIVIDEND in the dividend's currency, gross, with the
  withholding tax as its fee.
- Spin-offs: a BUY of the new shares at 0. Saxo books no cost for them.
- Interest received: INTEREST. Every other cash booking (custody, ADR and
  exchange fees, negative interest, ASK withholding tax): FEE, in a manual
  asset profile named after Saxo's booking type, as Ghostfolio's own form
  enters them (the amount as the fee). Ghostfolio reuses a profile of the same
  name.
- Deposits and withdrawals: no activity. The cash balance covers them.
- Instruments by ISIN: `symbols` maps the ones Ghostfolio already holds under
  a symbol of its own, the rest go to the import as the ISIN, which Ghostfolio
  resolves through its data provider. Once an instrument has `saxo:`
  activities, its later ones (and the position check) use the symbol
  Ghostfolio resolved it to.
- Reversed trades: the activity of the original trade is deleted.
- Options, splits, exchange offers and other corporate actions stop the run:
  map them, or list them in `ignore`.

## Logs

Structured, on stderr, in Go's `log/slog` text format (logfmt with upper-case
levels).

## Building

```sh
go install github.com/andsens/ghostfolio-saxo-sync/cmd/saxo-sync@latest
```

or with Nix, which builds a static binary:

```sh
nix build            # runs go test too
nix flake check -L
```
