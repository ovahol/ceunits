# ceunits

Unit conversion library for clinical and biomedical engineering. Pure Go, no
dependencies. Covers the units clinical engineers and healthcare technology
management (HTM) technicians work with day to day — pressure, temperature,
electrical safety test values, infusion/ventilator flow and volume, and more.

## Installation

```bash
go get github.com/ovahol/ceunits@latest
```

Requires Go 1.25.1 or later.

## Quick start

```go
package main

import (
	"fmt"

	"github.com/ovahol/ceunits/pressure"
)

func main() {
	kpa, err := pressure.Convert(14.7, pressure.PSI, pressure.Kilopascal)
	if err != nil {
		panic(err)
	}

	fmt.Println(kpa) // 101.352972
}
```

Most packages follow the same shape: a `Unit` string type, exported unit
constants, and a `Convert(value float64, from, to Unit) (float64, error)`
function that returns an error for an unrecognized unit. `electrical` and
`radiation` are the exception — each holds multiple independent
quantities and exposes one typed conversion function per quantity instead
(e.g. `ConvertCurrent`, `ConvertAbsorbedDose`); see the table below.

## Packages

| Package | Quantity | Units |
|---|---|---|
| [`pressure`](./pressure) | Pressure | `Pa` `kPa` `MPa` `bar` `mbar` `psi` `torr` `atm` `mmHg` `cmHg` `mmH2O` `cmH2O` |
| [`temperature`](./temperature) | Temperature | `C` `F` `K` |
| [`electrical`](./electrical) | Leakage current (`ConvertCurrent`) | `uA` `mA` `A` |
| [`electrical`](./electrical) | Ground resistance (`ConvertResistance`) | `mOhm` `Ohm` `kOhm` |
| [`electrical`](./electrical) | Power (`ConvertPower`) | `mW` `W` `kW` |
| [`electrical`](./electrical) | Apparent power (`ConvertApparentPower`) | `VA` `kVA` |
| [`volume`](./volume) | Volume | `uL` `mL` `cc` `dL` `L` `USfloz` |
| [`flow`](./flow) | Flow rate | `mL/hr` `mL/min` `L/hr` `L/min` |
| [`length`](./length) | Length (incl. French catheter gauge) | `mm` `cm` `m` `in` `Fr` |
| [`mass`](./mass) | Mass | `mg` `g` `kg` `lb` `oz` |
| [`energy`](./energy) | Energy | `mJ` `J` `kJ` `cal` `Wh` |
| [`frequency`](./frequency) | Frequency / rate | `Hz` `kHz` `MHz` `1/min` |
| [`concentration`](./concentration) | Dimensionless concentration | `frac` `%` `ppm` `ppb` |
| [`sound`](./sound) | Sound pressure level (dB SPL, ref. 20 µPa in air) | `Pa` `dB` `B` |
| [`radiation`](./radiation) | Absorbed dose (`ConvertAbsorbedDose`) | `mGy` `Gy` `rad` |
| [`radiation`](./radiation) | Equivalent dose (`ConvertEquivalentDose`) | `mSv` `Sv` `rem` |
| [`battery`](./battery) | Charge capacity | `mAh` `Ah` |
| [`torque`](./torque) | Torque | `N*m` `in*lb` `ft*lb` `kgf*cm` |

`electrical` and `radiation` each hold multiple, independently-typed
quantities in one package rather than one `Convert` per package — see
[Scope and limitations](#scope-and-limitations) for why.

## Command-line tool

A CLI is included for ad hoc conversions and scripting.

```bash
go install github.com/ovahol/ceunits/cmd/ceunits@latest
```

```bash
ceunits list                          # list available domains
ceunits list pressure                 # list units for a domain
ceunits pressure 14.7 psi kPa         # 14.7 psi = 101.352972 kPa
ceunits temperature 100 C F           # 100 C = 212 F
```

Domain names for the CLI: `pressure`, `temperature`, `current`,
`resistance`, `power`, `apparent-power`, `volume`, `flow`, `length`,
`mass`, `energy`, `frequency`, `concentration`, `sound`, `absorbed-dose`,
`equivalent-dose`, `battery`, `torque`.

## Scope and limitations

This library only implements conversions that are fixed ratios or fixed
formulas between units of the *same* physical quantity. A few conversions
that are sometimes lumped in with "unit conversion" are intentionally left
out because they depend on a value outside the two units involved, and
silently assuming that value would be wrong for some inputs:

- **Power (W) ↔ apparent power (VA)** — requires the load's power factor.
- **Absorbed dose (Gy) ↔ equivalent dose (Sv)** — requires a radiation
  weighting factor that depends on radiation type.
- **Battery charge (Ah) ↔ energy (Wh)** — requires the battery's nominal
  voltage.
- **Substance concentration by mass ↔ by molarity** (e.g. mg/dL ↔ mmol/L)
  — requires the substance's molar mass.
- **IV drip rate (gtt/min)** — requires the administration set's drop
  factor (gtt/mL).
- **Needle/wire gauge ↔ diameter** — gauge is a standardized lookup table
  with non-uniform steps, not a formula (unlike French catheter size,
  which is a fixed ratio and is supported).

If you need one of these, compute the extra parameter separately and feed
the result through the relevant package, rather than expecting a single
`Convert` call to do it.

**This is a unit conversion utility, not a validated clinical decision or
patient-safety tool.** Verify results independently before using them in
a context where an error could affect patient care or regulatory
compliance (e.g. electrical safety test pass/fail limits, drug dosing).

## Development

```bash
go build ./...
go test ./...
go vet ./...
```

To add a new unit domain, add a package following the existing pattern: a
`Unit` string type, exported constants, and a `Convert` function that
converts through one base unit (see [`pressure`](./pressure/pressure.go)
for the simplest example, or [`temperature`](./temperature/temperature.go)
for one with a non-multiplicative, affine conversion). Then wire it into
the `domains` map in [`cmd/ceunits/main.go`](./cmd/ceunits/main.go) so it's
reachable from the CLI.

## License

[MIT](./LICENSE)
