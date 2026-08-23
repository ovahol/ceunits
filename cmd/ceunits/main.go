// Command ceunits converts values between units commonly used in clinical
// engineering / healthcare technology management.
package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"

	"github.com/ovahol/ceunits/battery"
	"github.com/ovahol/ceunits/concentration"
	"github.com/ovahol/ceunits/electrical"
	"github.com/ovahol/ceunits/energy"
	"github.com/ovahol/ceunits/flow"
	"github.com/ovahol/ceunits/frequency"
	"github.com/ovahol/ceunits/length"
	"github.com/ovahol/ceunits/mass"
	"github.com/ovahol/ceunits/pressure"
	"github.com/ovahol/ceunits/radiation"
	"github.com/ovahol/ceunits/sound"
	"github.com/ovahol/ceunits/temperature"
	"github.com/ovahol/ceunits/torque"
	"github.com/ovahol/ceunits/volume"
)

// domain wires one conversion package into the CLI: a string-based adapter
// around that package's typed Convert function, plus the unit strings it
// accepts (for the "list" command).
type domain struct {
	convert func(value float64, from, to string) (float64, error)
	units   []string
}

var domains = map[string]domain{
	"pressure": {
		units: []string{
			string(pressure.Pascal), string(pressure.Kilopascal), string(pressure.Megapascal),
			string(pressure.Bar), string(pressure.Millibar), string(pressure.PSI),
			string(pressure.Torr), string(pressure.Atm), string(pressure.MmHg),
			string(pressure.CmHg), string(pressure.MmH2O), string(pressure.CmH2O),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return pressure.Convert(value, pressure.Unit(from), pressure.Unit(to))
		},
	},
	"temperature": {
		units: []string{string(temperature.Celsius), string(temperature.Fahrenheit), string(temperature.Kelvin)},
		convert: func(value float64, from, to string) (float64, error) {
			return temperature.Convert(value, temperature.Unit(from), temperature.Unit(to))
		},
	},
	"current": {
		units: []string{string(electrical.Microampere), string(electrical.Milliampere), string(electrical.Ampere)},
		convert: func(value float64, from, to string) (float64, error) {
			return electrical.ConvertCurrent(value, electrical.CurrentUnit(from), electrical.CurrentUnit(to))
		},
	},
	"resistance": {
		units: []string{string(electrical.Milliohm), string(electrical.Ohm), string(electrical.Kiloohm)},
		convert: func(value float64, from, to string) (float64, error) {
			return electrical.ConvertResistance(value, electrical.ResistanceUnit(from), electrical.ResistanceUnit(to))
		},
	},
	"power": {
		units: []string{string(electrical.Milliwatt), string(electrical.Watt), string(electrical.Kilowatt)},
		convert: func(value float64, from, to string) (float64, error) {
			return electrical.ConvertPower(value, electrical.PowerUnit(from), electrical.PowerUnit(to))
		},
	},
	"apparent-power": {
		units: []string{string(electrical.VoltAmpere), string(electrical.KilovoltAmpere)},
		convert: func(value float64, from, to string) (float64, error) {
			return electrical.ConvertApparentPower(value, electrical.ApparentPowerUnit(from), electrical.ApparentPowerUnit(to))
		},
	},
	"volume": {
		units: []string{
			string(volume.Microliter), string(volume.Milliliter), string(volume.Cc),
			string(volume.Deciliter), string(volume.Liter), string(volume.FluidOunce),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return volume.Convert(value, volume.Unit(from), volume.Unit(to))
		},
	},
	"flow": {
		units: []string{
			string(flow.MilliliterPerHour), string(flow.MilliliterPerMinute),
			string(flow.LiterPerHour), string(flow.LiterPerMinute),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return flow.Convert(value, flow.Unit(from), flow.Unit(to))
		},
	},
	"length": {
		units: []string{
			string(length.Millimeter), string(length.Centimeter), string(length.Meter),
			string(length.Inch), string(length.French),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return length.Convert(value, length.Unit(from), length.Unit(to))
		},
	},
	"mass": {
		units: []string{
			string(mass.Milligram), string(mass.Gram), string(mass.Kilogram),
			string(mass.Pound), string(mass.Ounce),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return mass.Convert(value, mass.Unit(from), mass.Unit(to))
		},
	},
	"energy": {
		units: []string{
			string(energy.Millijoule), string(energy.Joule), string(energy.Kilojoule),
			string(energy.Calorie), string(energy.WattHour),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return energy.Convert(value, energy.Unit(from), energy.Unit(to))
		},
	},
	"frequency": {
		units: []string{
			string(frequency.Hertz), string(frequency.Kilohertz),
			string(frequency.Megahertz), string(frequency.PerMinute),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return frequency.Convert(value, frequency.Unit(from), frequency.Unit(to))
		},
	},
	"concentration": {
		units: []string{
			string(concentration.Fraction), string(concentration.Percent),
			string(concentration.PPM), string(concentration.PPB),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return concentration.Convert(value, concentration.Unit(from), concentration.Unit(to))
		},
	},
	"sound": {
		units: []string{string(sound.Pascal), string(sound.Decibel), string(sound.Bel)},
		convert: func(value float64, from, to string) (float64, error) {
			return sound.Convert(value, sound.Unit(from), sound.Unit(to))
		},
	},
	"absorbed-dose": {
		units: []string{string(radiation.Milligray), string(radiation.Gray), string(radiation.Rad)},
		convert: func(value float64, from, to string) (float64, error) {
			return radiation.ConvertAbsorbedDose(value, radiation.AbsorbedDoseUnit(from), radiation.AbsorbedDoseUnit(to))
		},
	},
	"equivalent-dose": {
		units: []string{string(radiation.Millisievert), string(radiation.Sievert), string(radiation.Rem)},
		convert: func(value float64, from, to string) (float64, error) {
			return radiation.ConvertEquivalentDose(value, radiation.EquivalentDoseUnit(from), radiation.EquivalentDoseUnit(to))
		},
	},
	"battery": {
		units: []string{string(battery.MilliampHour), string(battery.AmpHour)},
		convert: func(value float64, from, to string) (float64, error) {
			return battery.Convert(value, battery.Unit(from), battery.Unit(to))
		},
	},
	"torque": {
		units: []string{
			string(torque.NewtonMeter), string(torque.InchPound),
			string(torque.FootPound), string(torque.KilogramForceCm),
		},
		convert: func(value float64, from, to string) (float64, error) {
			return torque.Convert(value, torque.Unit(from), torque.Unit(to))
		},
	},
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	if os.Args[1] == "list" {
		runList(os.Args[2:])
		return
	}

	runConvert(os.Args[1:])
}

func runConvert(args []string) {
	if len(args) != 4 {
		printUsage()
		os.Exit(1)
	}

	domainName, rawValue, from, to := args[0], args[1], args[2], args[3]

	d, ok := domains[domainName]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown domain: %s\n", domainName)
		fmt.Fprintln(os.Stderr, "run 'ceunits list' to see available domains")
		os.Exit(1)
	}

	value, err := strconv.ParseFloat(rawValue, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid value: %s\n", rawValue)
		os.Exit(1)
	}

	result, err := d.convert(value, from, to)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprintf(os.Stderr, "run 'ceunits list %s' to see available units\n", domainName)
		os.Exit(1)
	}

	fmt.Printf("%g %s = %g %s\n", value, from, result, to)
}

func runList(args []string) {
	if len(args) == 0 {
		names := make([]string, 0, len(domains))
		for name := range domains {
			names = append(names, name)
		}
		sort.Strings(names)

		fmt.Println("available domains:")
		for _, name := range names {
			fmt.Printf("  %s\n", name)
		}
		return
	}

	if len(args) > 1 {
		printUsage()
		os.Exit(1)
	}

	domainName := args[0]
	d, ok := domains[domainName]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown domain: %s\n", domainName)
		os.Exit(1)
	}

	fmt.Printf("units for %s:\n", domainName)
	for _, unit := range d.units {
		fmt.Printf("  %s\n", unit)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  ceunits <domain> <value> <from> <to>   convert a value")
	fmt.Fprintln(os.Stderr, "  ceunits list                           list available domains")
	fmt.Fprintln(os.Stderr, "  ceunits list <domain>                  list units for a domain")
	fmt.Fprintln(os.Stderr, "example:")
	fmt.Fprintln(os.Stderr, "  ceunits pressure 14.7 psi kPa")
}
