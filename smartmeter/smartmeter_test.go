package smartmeter_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/koesie10/smartmeter/smartmeter"
)

// readFixture parses the first packet of the given test telegram.
func readFixture(t *testing.T, file string) *smartmeter.P1Packet {
	t.Helper()

	f, err := os.Open(filepath.Join("test", file))
	if err != nil {
		t.Fatalf("failed to open fixture %s: %v", file, err)
	}
	defer f.Close()

	sm, err := smartmeter.New(f)
	if err != nil {
		t.Fatalf("failed to create smart meter: %v", err)
	}

	packet, err := sm.Read()
	if err != nil {
		t.Fatalf("failed to read packet from %s: %v", file, err)
	}

	return packet
}

func checkString(t *testing.T, field, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %q, want %q", field, got, want)
	}
}

func checkInt(t *testing.T, field string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %d, want %d", field, got, want)
	}
}

func checkFloat(t *testing.T, field string, got, want float64) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}

// checkTime compares a timestamp as RFC3339, so both the instant and the UTC
// offset are verified.
func checkTime(t *testing.T, field string, got time.Time, want string) {
	t.Helper()
	if s := got.Format(time.RFC3339); s != want {
		t.Errorf("%s = %s, want %s", field, s, want)
	}
}

// TestDSMR22 covers the DSMR 2.2 telegram, which uses the old two-line gas
// format (0-1:24.3.0 followed by a separate value line).
func TestDSMR22(t *testing.T) {
	p := readFixture(t, "dsmr22.txt")

	checkString(t, "Electricity.EquipmentID", p.Electricity.EquipmentID, "205C4D246333034353537383234323121")
	checkInt(t, "Electricity.Tariff", p.Electricity.Tariff, 1)
	checkInt(t, "Electricity.SwitchPosition", p.Electricity.SwitchPosition, 1)
	checkFloat(t, "Electricity.Threshold", p.Electricity.Threshold, 999)
	checkString(t, "Electricity.ThresholdUnit", p.Electricity.ThresholdUnit, "A")
	checkFloat(t, "Electricity.CurrentConsumed", p.Electricity.CurrentConsumed, 0.98)
	checkFloat(t, "Electricity.CurrentProduced", p.Electricity.CurrentProduced, 0)

	if len(p.Electricity.Tariffs) != 2 {
		t.Fatalf("len(Electricity.Tariffs) = %d, want 2", len(p.Electricity.Tariffs))
	}
	checkFloat(t, "Electricity.Tariffs[0].Consumed", p.Electricity.Tariffs[0].Consumed, 185)
	checkFloat(t, "Electricity.Tariffs[0].Produced", p.Electricity.Tariffs[0].Produced, 13)
	checkFloat(t, "Electricity.Tariffs[1].Consumed", p.Electricity.Tariffs[1].Consumed, 84)
	checkFloat(t, "Electricity.Tariffs[1].Produced", p.Electricity.Tariffs[1].Produced, 19)

	checkString(t, "Gas.EquipmentID", p.Gas.EquipmentID, "3238313031453631373038389930337131")
	checkInt(t, "Gas.DeviceType", p.Gas.DeviceType, 3)
	checkFloat(t, "Gas.Consumed", p.Gas.Consumed, 124.477)
	// No W/S suffix, so the timestamp is interpreted as Europe/Amsterdam local
	// time, which is CEST (+02:00) on this date.
	checkTime(t, "Gas.MeasuredAt", p.Gas.MeasuredAt, "2012-05-17T02:00:00+02:00")
	checkInt(t, "Gas.ValvePosition", p.Gas.ValvePosition, 1)
}

// TestDSMR40 covers the DSMR 4.0 telegram, which uses the single-line gas
// format and includes per-phase data and a multi-line text message.
func TestDSMR40(t *testing.T) {
	p := readFixture(t, "dsmr40.txt")

	// No 0-0:1.0.0 fallback: the telegram carries an explicit 'W' (CET) stamp.
	checkTime(t, "Timestamp", p.Timestamp, "2010-12-09T11:30:20+01:00")
	checkString(t, "Electricity.EquipmentID", p.Electricity.EquipmentID, "4B384547303034303436333935353037")
	checkInt(t, "Electricity.Tariff", p.Electricity.Tariff, 2)
	checkInt(t, "Electricity.SwitchPosition", p.Electricity.SwitchPosition, 1)
	checkFloat(t, "Electricity.Threshold", p.Electricity.Threshold, 16.1)
	checkString(t, "Electricity.ThresholdUnit", p.Electricity.ThresholdUnit, "kW")
	checkFloat(t, "Electricity.CurrentConsumed", p.Electricity.CurrentConsumed, 1.193)
	checkFloat(t, "Electricity.CurrentProduced", p.Electricity.CurrentProduced, 0)
	checkInt(t, "Electricity.NumberOfPowerFailures", p.Electricity.NumberOfPowerFailures, 4)
	checkInt(t, "Electricity.NumberOfLongPowerFailures", p.Electricity.NumberOfLongPowerFailures, 2)

	if len(p.Electricity.Tariffs) != 2 {
		t.Fatalf("len(Electricity.Tariffs) = %d, want 2", len(p.Electricity.Tariffs))
	}
	// This telegram reports the same totals for both tariffs.
	checkFloat(t, "Electricity.Tariffs[0].Consumed", p.Electricity.Tariffs[0].Consumed, 123456.789)
	checkFloat(t, "Electricity.Tariffs[0].Produced", p.Electricity.Tariffs[0].Produced, 123456.789)
	checkFloat(t, "Electricity.Tariffs[1].Consumed", p.Electricity.Tariffs[1].Consumed, 123456.789)
	checkFloat(t, "Electricity.Tariffs[1].Produced", p.Electricity.Tariffs[1].Produced, 123456.789)

	if len(p.Electricity.Phases) != 3 {
		t.Fatalf("len(Electricity.Phases) = %d, want 3", len(p.Electricity.Phases))
	}
	checkInt(t, "Electricity.Phases[0].NumberOfVoltageSags", p.Electricity.Phases[0].NumberOfVoltageSags, 2)
	checkInt(t, "Electricity.Phases[1].NumberOfVoltageSags", p.Electricity.Phases[1].NumberOfVoltageSags, 1)
	checkInt(t, "Electricity.Phases[0].NumberOfVoltageSwells", p.Electricity.Phases[0].NumberOfVoltageSwells, 0)
	checkInt(t, "Electricity.Phases[1].NumberOfVoltageSwells", p.Electricity.Phases[1].NumberOfVoltageSwells, 3)

	checkString(t, "Gas.EquipmentID", p.Gas.EquipmentID, "3232323241424344313233343536373839")
	checkInt(t, "Gas.DeviceType", p.Gas.DeviceType, 3)
	checkFloat(t, "Gas.Consumed", p.Gas.Consumed, 12785.123)
	checkTime(t, "Gas.MeasuredAt", p.Gas.MeasuredAt, "2010-12-09T11:00:00+01:00")
	checkInt(t, "Gas.ValvePosition", p.Gas.ValvePosition, 1)

	checkString(t, "Message.Code", p.Message.Code, "3031203631203831")
}

// TestESMR50 covers the DSMR 5.0 telegram, which adds per-phase voltage,
// current and instantaneous power.
func TestESMR50(t *testing.T) {
	p := readFixture(t, "esmr50.txt")

	checkString(t, "DSMRVersion", p.DSMRVersion, "50")
	checkTime(t, "Timestamp", p.Timestamp, "2018-01-08T20:25:37+01:00")
	checkString(t, "Electricity.EquipmentID", p.Electricity.EquipmentID, "serienummer")
	checkInt(t, "Electricity.Tariff", p.Electricity.Tariff, 2)
	checkFloat(t, "Electricity.CurrentConsumed", p.Electricity.CurrentConsumed, 0.134)
	checkFloat(t, "Electricity.CurrentProduced", p.Electricity.CurrentProduced, 0)
	checkInt(t, "Electricity.NumberOfPowerFailures", p.Electricity.NumberOfPowerFailures, 8)
	checkInt(t, "Electricity.NumberOfLongPowerFailures", p.Electricity.NumberOfLongPowerFailures, 4)

	if len(p.Electricity.Tariffs) != 2 {
		t.Fatalf("len(Electricity.Tariffs) = %d, want 2", len(p.Electricity.Tariffs))
	}
	checkFloat(t, "Electricity.Tariffs[0].Consumed", p.Electricity.Tariffs[0].Consumed, 0.855)
	checkFloat(t, "Electricity.Tariffs[0].Produced", p.Electricity.Tariffs[0].Produced, 0.084)
	checkFloat(t, "Electricity.Tariffs[1].Consumed", p.Electricity.Tariffs[1].Consumed, 0.693)
	checkFloat(t, "Electricity.Tariffs[1].Produced", p.Electricity.Tariffs[1].Produced, 0)

	if len(p.Electricity.Phases) != 3 {
		t.Fatalf("len(Electricity.Phases) = %d, want 3", len(p.Electricity.Phases))
	}
	checkFloat(t, "Electricity.Phases[0].InstantaneousVoltage", p.Electricity.Phases[0].InstantaneousVoltage, 229)
	checkFloat(t, "Electricity.Phases[1].InstantaneousVoltage", p.Electricity.Phases[1].InstantaneousVoltage, 226)
	checkFloat(t, "Electricity.Phases[2].InstantaneousVoltage", p.Electricity.Phases[2].InstantaneousVoltage, 229)
	checkFloat(t, "Electricity.Phases[0].InstantaneousCurrent", p.Electricity.Phases[0].InstantaneousCurrent, 0)
	checkFloat(t, "Electricity.Phases[0].InstantaneousActivePositivePower", p.Electricity.Phases[0].InstantaneousActivePositivePower, 0.094)
	checkFloat(t, "Electricity.Phases[1].InstantaneousActivePositivePower", p.Electricity.Phases[1].InstantaneousActivePositivePower, 0.04)
	checkFloat(t, "Electricity.Phases[2].InstantaneousActivePositivePower", p.Electricity.Phases[2].InstantaneousActivePositivePower, 0)
	checkFloat(t, "Electricity.Phases[0].InstantaneousActiveNegativePower", p.Electricity.Phases[0].InstantaneousActiveNegativePower, 0)

	if len(p.Electricity.PowerFailureEventLog) != 1 {
		t.Fatalf("len(Electricity.PowerFailureEventLog) = %d, want 1", len(p.Electricity.PowerFailureEventLog))
	}
	// The 'S' suffix marks CEST (+02:00) on this date.
	checkTime(t, "Electricity.PowerFailureEventLog[0].Timestamp", p.Electricity.PowerFailureEventLog[0].Timestamp, "2017-10-24T20:46:25+02:00")
	if d := p.Electricity.PowerFailureEventLog[0].Duration; d != 305*time.Second {
		t.Errorf("Electricity.PowerFailureEventLog[0].Duration = %v, want %v", d, 305*time.Second)
	}

	checkString(t, "Gas.EquipmentID", p.Gas.EquipmentID, "serienummer")
	checkInt(t, "Gas.DeviceType", p.Gas.DeviceType, 3)
	checkFloat(t, "Gas.Consumed", p.Gas.Consumed, 1.29)
	checkTime(t, "Gas.MeasuredAt", p.Gas.MeasuredAt, "2018-01-08T20:55:00+01:00")
	checkInt(t, "Gas.ValvePosition", p.Gas.ValvePosition, 0)
}

// TestRawContainsDatagram verifies that the raw lines of the datagram are kept,
// because publishers use them for diagnostics.
func TestRawContainsDatagram(t *testing.T) {
	p := readFixture(t, "esmr50.txt")

	if len(p.Raw) == 0 {
		t.Fatal("Raw is empty, want the raw datagram lines")
	}
	if !strings.Contains(string(p.Raw[0]), "Ene5") {
		t.Errorf("Raw[0] = %q, want it to contain the telegram header", p.Raw[0])
	}
}

// TestConsecutivePackets verifies that a single reader can be used to parse
// multiple packets in sequence, which is how the publish command consumes the
// serial port.
func TestConsecutivePackets(t *testing.T) {
	const input = "/HDR-ONE\r\n" +
		"1-3:0.2.8(50)\r\n" +
		"0-0:96.14.0(0001)\r\n" +
		"1-0:1.7.0(00.111*kW)\r\n" +
		"!1111\r\n" +
		"/HDR-TWO\r\n" +
		"1-3:0.2.8(42)\r\n" +
		"0-0:96.14.0(0002)\r\n" +
		"1-0:1.7.0(00.222*kW)\r\n" +
		"!2222\r\n"

	sm, err := smartmeter.New(strings.NewReader(input))
	if err != nil {
		t.Fatalf("failed to create smart meter: %v", err)
	}

	first, err := sm.Read()
	if err != nil {
		t.Fatalf("failed to read first packet: %v", err)
	}
	checkString(t, "first DSMRVersion", first.DSMRVersion, "50")
	checkInt(t, "first Electricity.Tariff", first.Electricity.Tariff, 1)
	checkFloat(t, "first Electricity.CurrentConsumed", first.Electricity.CurrentConsumed, 0.111)

	second, err := sm.Read()
	if err != nil {
		t.Fatalf("failed to read second packet: %v", err)
	}
	checkString(t, "second DSMRVersion", second.DSMRVersion, "42")
	checkInt(t, "second Electricity.Tariff", second.Electricity.Tariff, 2)
	checkFloat(t, "second Electricity.CurrentConsumed", second.Electricity.CurrentConsumed, 0.222)

	// The stream is exhausted, so the next read must report an error rather
	// than returning a partially filled packet.
	if _, err := sm.Read(); err == nil {
		t.Fatal("third Read() returned no error after the stream was exhausted")
	}
}

// TestLFFormattedInput verifies that telegrams with bare LF line endings are
// parsed as well as the CRLF telegrams emitted by the meter.
func TestLFFormattedInput(t *testing.T) {
	const input = "/HDR\n" +
		"1-3:0.2.8(50)\n" +
		"1-0:1.7.0(00.5*kW)\n" +
		"!AAAA\n"

	sm, err := smartmeter.New(strings.NewReader(input))
	if err != nil {
		t.Fatalf("failed to create smart meter: %v", err)
	}

	p, err := sm.Read()
	if err != nil {
		t.Fatalf("failed to read packet: %v", err)
	}
	checkString(t, "DSMRVersion", p.DSMRVersion, "50")
	checkFloat(t, "Electricity.CurrentConsumed", p.Electricity.CurrentConsumed, 0.5)
}

// TestTruncatedInput verifies that a stream that ends without a telegram
// terminator yields an error.
func TestTruncatedInput(t *testing.T) {
	const input = "/HDR\r\n" +
		"1-3:0.2.8(50)\r\n" +
		"1-0:1.7.0(00.111*kW)\r\n"

	sm, err := smartmeter.New(strings.NewReader(input))
	if err != nil {
		t.Fatalf("failed to create smart meter: %v", err)
	}

	if _, err := sm.Read(); err == nil {
		t.Fatal("Read() returned no error for a truncated telegram")
	}
}

// TestParseErrorIsRecoverable verifies that a malformed field is reported as a
// *ParseError. The publish command relies on this type to skip a single bad
// telegram instead of terminating.
func TestParseErrorIsRecoverable(t *testing.T) {
	const input = "/HDR\r\n" +
		"0-0:1.0.0(not-a-timestamp)\r\n" +
		"!AAAA\r\n"

	sm, err := smartmeter.New(strings.NewReader(input))
	if err != nil {
		t.Fatalf("failed to create smart meter: %v", err)
	}

	_, err = sm.Read()
	if err == nil {
		t.Fatal("Read() returned no error for an unparsable timestamp")
	}

	var parseErr *smartmeter.ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("Read() error = %T (%v), want *smartmeter.ParseError", err, err)
	}
	checkString(t, "ParseError.Type", parseErr.Type, "timestamp")
	checkString(t, "ParseError.Value", parseErr.Value, "not-a-timestamp")
}

// TestInvalidUnitRejected verifies that a measurement with an unexpected unit
// is rejected instead of being silently stored as if it had the expected unit.
func TestInvalidUnitRejected(t *testing.T) {
	const input = "/HDR\r\n" +
		"1-0:1.7.0(0000.98*Wh)\r\n" +
		"!AAAA\r\n"

	sm, err := smartmeter.New(strings.NewReader(input))
	if err != nil {
		t.Fatalf("failed to create smart meter: %v", err)
	}

	_, err = sm.Read()
	if err == nil {
		t.Fatal("Read() returned no error for an unexpected unit")
	}
	if !strings.Contains(err.Error(), "Wh") {
		t.Errorf("Read() error = %v, want it to mention the offending unit", err)
	}
}

// TestGasValueLineMissing verifies that an old-style gas reading without its
// follow-up value line is reported as an error instead of panicking.
func TestGasValueLineMissing(t *testing.T) {
	const input = "/HDR\r\n" +
		"0-1:24.3.0(120517020000)\r\n" +
		"!AAAA\r\n"

	sm, err := smartmeter.New(strings.NewReader(input))
	if err != nil {
		t.Fatalf("failed to create smart meter: %v", err)
	}

	if _, err := sm.Read(); err == nil {
		t.Fatal("Read() returned no error for a gas reading without a value line")
	}
}
