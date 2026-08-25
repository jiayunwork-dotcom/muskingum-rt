# muskingum-rt

muskingum-rt is a Go Muskingum channel-routing calculator. It computes the
three fixed routing coefficients `C0`, `C1`, and `C2` from `K`, `X`, and `dt`,
then propagates an inflow hydrograph to outflow with
`O(j+1)=C0*I(j+1)+C1*I(j)+C2*O(j)`. The recurrence uses a volume-conserving
initial outflow so the discrete inflow and outflow volumes agree to a small
tolerance. The service reports peak time, peak attenuation, delay, and volume
error, and is available through HTTP JSON endpoints and CLI subcommands with no
web page.

## Usage

Run the HTTP server:

```bash
go run . serve -addr :8080
```

Evaluate from the command line:

```bash
go run . coeffs -K 2 -X 0.2 -dt 1
go run . route -K 2 -X 0.2 -dt 1 -file example/triangle-inflow.json
```

Run the triangle scenario:

```bash
go run . example -file example/triangle-inflow.json
```

The example uses a triangular inflow with peak 100, `K = 2`, `X = 0.2`, and
`dt = 1`; the outflow peak is lower and later than the inflow peak.

## HTTP API

```text
POST /api/coeffs  {"K":2,"X":0.2,"dt":1}
POST /api/route   {"K":2,"X":0.2,"dt":1,"inflow":[10,20,30]}
GET  /health
```

Invalid `K`, `dt`, `X` outside `[0,0.5]`, short inflows, or unstable negative
outflow return an error body with HTTP 400.

## Code Layout

```text
internal/routing   coefficient formulas, recurrence, volume conservation
internal/hydro     hydrograph shapes, CSV/JSON IO, peak and volume helpers
internal/verify    unit-sum, peak-delay, volume and stability checks
internal/server    HTTP handlers and JSON responses
internal/cli       subcommand parsing and terminal output
example/           offline scenario JSON files
```

## Build and Test

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

The Dockerfile builds the server binary and starts it on port 8080.
