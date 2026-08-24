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
	"voltage": {
		units: []string{string(electrical.Millivolt), string(electrical.Volt), string(electrical.Kilovolt)},
		convert: func(value float64, from, to string) (float64, error) {
			return electrical.ConvertVoltage(value, electrical.VoltageUnit(from), electrical.VoltageUnit(to))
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

	switch os.Args[1] {
	case "list":
		runList(os.Args[2:])
	case "power-factor":
		runPowerFactor(os.Args[2:])
	case "ohms-law":
		runOhmsLaw(os.Args[2:])
	case "battery-runtime":
		runBatteryRuntime(os.Args[2:])
	case "battery-capacity":
		runBatteryCapacity(os.Args[2:])
	case "energy-power":
		runEnergyPower(os.Args[2:])
	case "energy-delivered":
		runEnergyDelivered(os.Args[2:])
	default:
		runConvert(os.Args[1:])
	}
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

var powerUnits = map[string]bool{
	string(electrical.Milliwatt): true,
	string(electrical.Watt):      true,
	string(electrical.Kilowatt):  true,
}

var apparentPowerUnits = map[string]bool{
	string(electrical.VoltAmpere):     true,
	string(electrical.KilovoltAmpere): true,
}

// runPowerFactor bridges real power (W) and apparent power (VA) given an
// explicit, caller-supplied power factor — the one cross-quantity
// conversion this CLI performs, and only because it takes the missing
// parameter as an argument rather than assuming one.
func runPowerFactor(args []string) {
	if len(args) != 4 {
		printUsage()
		os.Exit(1)
	}

	rawValue, from, to, rawPowerFactor := args[0], args[1], args[2], args[3]

	value, err := strconv.ParseFloat(rawValue, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid value: %s\n", rawValue)
		os.Exit(1)
	}

	powerFactor, err := strconv.ParseFloat(rawPowerFactor, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid power factor: %s\n", rawPowerFactor)
		os.Exit(1)
	}

	var result float64

	switch {
	case powerUnits[from] && apparentPowerUnits[to]:
		watts, err := electrical.ConvertPower(value, electrical.PowerUnit(from), electrical.Watt)
		if err == nil {
			var voltAmperes float64
			voltAmperes, err = electrical.ApparentPower(watts, powerFactor)
			if err == nil {
				result, err = electrical.ConvertApparentPower(voltAmperes, electrical.VoltAmpere, electrical.ApparentPowerUnit(to))
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case apparentPowerUnits[from] && powerUnits[to]:
		voltAmperes, err := electrical.ConvertApparentPower(value, electrical.ApparentPowerUnit(from), electrical.VoltAmpere)
		if err == nil {
			var watts float64
			watts, err = electrical.RealPower(voltAmperes, powerFactor)
			if err == nil {
				result, err = electrical.ConvertPower(watts, electrical.Watt, electrical.PowerUnit(to))
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "power-factor needs one power unit (mW, W, kW) and one apparent-power unit (VA, kVA)")
		fmt.Fprintln(os.Stderr, "for a same-quantity conversion, use the 'power' or 'apparent-power' domain instead")
		os.Exit(1)
	}

	fmt.Printf("%g %s = %g %s (power factor %g)\n", value, from, result, to, powerFactor)
}

var voltageUnits = map[string]bool{
	string(electrical.Millivolt): true,
	string(electrical.Volt):      true,
	string(electrical.Kilovolt):  true,
}

var currentUnitsSet = map[string]bool{
	string(electrical.Microampere): true,
	string(electrical.Milliampere): true,
	string(electrical.Ampere):      true,
}

var resistanceUnits = map[string]bool{
	string(electrical.Milliohm): true,
	string(electrical.Ohm):      true,
	string(electrical.Kiloohm):  true,
}

type electricalKind int

const (
	kindUnknown electricalKind = iota
	kindVoltage
	kindCurrent
	kindResistance
)

func classifyElectricalUnit(unit string) electricalKind {
	switch {
	case voltageUnits[unit]:
		return kindVoltage
	case currentUnitsSet[unit]:
		return kindCurrent
	case resistanceUnits[unit]:
		return kindResistance
	default:
		return kindUnknown
	}
}

func toBaseElectrical(value float64, unit string, kind electricalKind) (float64, error) {
	switch kind {
	case kindVoltage:
		return electrical.ConvertVoltage(value, electrical.VoltageUnit(unit), electrical.Volt)
	case kindCurrent:
		return electrical.ConvertCurrent(value, electrical.CurrentUnit(unit), electrical.Ampere)
	case kindResistance:
		return electrical.ConvertResistance(value, electrical.ResistanceUnit(unit), electrical.Ohm)
	default:
		return 0, fmt.Errorf("unrecognized electrical unit: %s", unit)
	}
}

// runOhmsLaw computes one of voltage, current, resistance, or power from
// the other two, given a purely resistive load. It accepts its two known
// quantities in either order, in any of the units the electrical package
// supports for that quantity.
func runOhmsLaw(args []string) {
	if len(args) != 5 {
		printUsage()
		os.Exit(1)
	}

	target := args[0]
	rawValue1, unit1, rawValue2, unit2 := args[1], args[2], args[3], args[4]

	value1, err := strconv.ParseFloat(rawValue1, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid value: %s\n", rawValue1)
		os.Exit(1)
	}

	value2, err := strconv.ParseFloat(rawValue2, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid value: %s\n", rawValue2)
		os.Exit(1)
	}

	kind1 := classifyElectricalUnit(unit1)
	kind2 := classifyElectricalUnit(unit2)

	if kind1 == kindUnknown || kind2 == kindUnknown || kind1 == kind2 {
		fmt.Fprintln(os.Stderr, "ohms-law needs two different known quantities: voltage (mV/V/kV), current (uA/mA/A), or resistance (mOhm/Ohm/kOhm)")
		os.Exit(1)
	}

	base1, err := toBaseElectrical(value1, unit1, kind1)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	base2, err := toBaseElectrical(value2, unit2, kind2)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	known := map[electricalKind]float64{kind1: base1, kind2: base2}
	voltage, hasVoltage := known[kindVoltage]
	current, hasCurrent := known[kindCurrent]
	resistance, hasResistance := known[kindResistance]

	var result float64
	var resultUnit string

	switch target {
	case "voltage":
		if !hasCurrent || !hasResistance {
			fmt.Fprintln(os.Stderr, "voltage requires current and resistance")
			os.Exit(1)
		}
		result, err = electrical.Voltage(current, resistance)
		resultUnit = "V"
	case "current":
		if !hasVoltage || !hasResistance {
			fmt.Fprintln(os.Stderr, "current requires voltage and resistance")
			os.Exit(1)
		}
		result, err = electrical.Current(voltage, resistance)
		resultUnit = "A"
	case "resistance":
		if !hasVoltage || !hasCurrent {
			fmt.Fprintln(os.Stderr, "resistance requires voltage and current")
			os.Exit(1)
		}
		result, err = electrical.Resistance(voltage, current)
		resultUnit = "Ohm"
	case "power":
		switch {
		case hasVoltage && hasCurrent:
			result, err = electrical.PowerFromVI(voltage, current)
		case hasCurrent && hasResistance:
			result, err = electrical.PowerFromIR(current, resistance)
		case hasVoltage && hasResistance:
			result, err = electrical.PowerFromVR(voltage, resistance)
		}
		resultUnit = "W"
	default:
		fmt.Fprintf(os.Stderr, "unknown ohms-law target: %s (want voltage, current, resistance, or power)\n", target)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%s = %g %s\n", target, result, resultUnit)
}

func runBatteryRuntime(args []string) {
	if len(args) != 4 {
		printUsage()
		os.Exit(1)
	}

	rawCapacity, capacityUnit, rawCurrent, currentUnit := args[0], args[1], args[2], args[3]

	capacityValue, err := strconv.ParseFloat(rawCapacity, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid capacity: %s\n", rawCapacity)
		os.Exit(1)
	}

	currentValue, err := strconv.ParseFloat(rawCurrent, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid current: %s\n", rawCurrent)
		os.Exit(1)
	}

	ampHours, err := battery.Convert(capacityValue, battery.Unit(capacityUnit), battery.AmpHour)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	amperes, err := electrical.ConvertCurrent(currentValue, electrical.CurrentUnit(currentUnit), electrical.Ampere)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	hours, err := battery.Runtime(ampHours, amperes)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%g %s at %g %s = %g hr runtime\n", capacityValue, capacityUnit, currentValue, currentUnit, hours)
}

func runBatteryCapacity(args []string) {
	if len(args) != 3 {
		printUsage()
		os.Exit(1)
	}

	rawCurrent, currentUnit, rawHours := args[0], args[1], args[2]

	currentValue, err := strconv.ParseFloat(rawCurrent, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid current: %s\n", rawCurrent)
		os.Exit(1)
	}

	hours, err := strconv.ParseFloat(rawHours, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid duration: %s\n", rawHours)
		os.Exit(1)
	}

	amperes, err := electrical.ConvertCurrent(currentValue, electrical.CurrentUnit(currentUnit), electrical.Ampere)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ampHours, err := battery.Capacity(amperes, hours)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%g %s for %g hr = %g Ah\n", currentValue, currentUnit, hours, ampHours)
}

func runEnergyPower(args []string) {
	if len(args) != 3 {
		printUsage()
		os.Exit(1)
	}

	rawEnergy, energyUnit, rawSeconds := args[0], args[1], args[2]

	energyValue, err := strconv.ParseFloat(rawEnergy, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid energy: %s\n", rawEnergy)
		os.Exit(1)
	}

	seconds, err := strconv.ParseFloat(rawSeconds, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid duration: %s\n", rawSeconds)
		os.Exit(1)
	}

	joules, err := energy.Convert(energyValue, energy.Unit(energyUnit), energy.Joule)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	watts, err := energy.Power(joules, seconds)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%g %s over %g s = %g W\n", energyValue, energyUnit, seconds, watts)
}

func runEnergyDelivered(args []string) {
	if len(args) != 3 {
		printUsage()
		os.Exit(1)
	}

	rawPower, powerUnitArg, rawSeconds := args[0], args[1], args[2]

	powerValue, err := strconv.ParseFloat(rawPower, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid power: %s\n", rawPower)
		os.Exit(1)
	}

	seconds, err := strconv.ParseFloat(rawSeconds, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid duration: %s\n", rawSeconds)
		os.Exit(1)
	}

	watts, err := electrical.ConvertPower(powerValue, electrical.PowerUnit(powerUnitArg), electrical.Watt)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	joules, err := energy.Delivered(watts, seconds)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("%g %s over %g s = %g J\n", powerValue, powerUnitArg, seconds, joules)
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
	fmt.Fprintln(os.Stderr, "  ceunits <domain> <value> <from> <to>                       convert a value")
	fmt.Fprintln(os.Stderr, "  ceunits power-factor <value> <from> <to> <pf>              convert real (W) <-> apparent (VA) power at power factor pf")
	fmt.Fprintln(os.Stderr, "  ceunits ohms-law <target> <v1> <u1> <v2> <u2>              compute voltage/current/resistance/power from the other two (resistive load)")
	fmt.Fprintln(os.Stderr, "  ceunits battery-runtime <capacity> <unit> <current> <unit> how long a battery lasts at a constant current draw")
	fmt.Fprintln(os.Stderr, "  ceunits battery-capacity <current> <unit> <hours>          capacity needed to sustain a current draw for a duration")
	fmt.Fprintln(os.Stderr, "  ceunits energy-power <energy> <unit> <seconds>             power needed to deliver an energy over a duration")
	fmt.Fprintln(os.Stderr, "  ceunits energy-delivered <power> <unit> <seconds>          energy delivered by a power sustained over a duration")
	fmt.Fprintln(os.Stderr, "  ceunits list                                               list available domains")
	fmt.Fprintln(os.Stderr, "  ceunits list <domain>                                      list units for a domain")
	fmt.Fprintln(os.Stderr, "examples:")
	fmt.Fprintln(os.Stderr, "  ceunits pressure 14.7 psi kPa")
	fmt.Fprintln(os.Stderr, "  ceunits power-factor 5 kW kVA 0.85")
	fmt.Fprintln(os.Stderr, "  ceunits ohms-law power 120 V 2 A")
	fmt.Fprintln(os.Stderr, "  ceunits battery-runtime 2.2 Ah 500 mA")
	fmt.Fprintln(os.Stderr, "  ceunits energy-delivered 200 W 5")
}
