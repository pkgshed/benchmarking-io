// Package smart captures drive health with smartctl before and after a
// run, so the report can show temperature, wear and data written.
//
// smartctl's JSON output is used because it covers NVMe and ATA drives
// with one stable format. Every numeric field of the NVMe health log and
// every ATA attribute is kept, rather than a hand-picked list, so nothing
// depends on guessing field names.
package smart

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// Attribute is one numeric health value.
type Attribute struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// Snapshot is the parsed health of one disk at one moment.
type Snapshot struct {
	Model        string      `json:"model,omitempty"`
	Firmware     string      `json:"firmware,omitempty"`
	TemperatureC *float64    `json:"temperature_c,omitempty"`
	Attributes   []Attribute `json:"attributes"`
}

// Capture runs smartctl for /dev/<disk> and returns its JSON output.
func Capture(ctx context.Context, smartctlPath, disk string) ([]byte, error) {
	command := exec.CommandContext(ctx, smartctlPath, "--all", "--json", "/dev/"+disk)
	output, err := command.Output()

	// smartctl's exit status is a bit mask that is non-zero for many
	// harmless reasons, for example an error log with old entries. The
	// JSON document says whether the device could be read at all, so only
	// a failure to run smartctl is an error here.
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		return nil, fmt.Errorf("run smartctl for %s: %w", disk, err)
	}
	if err := checkReadable(output); err != nil {
		return nil, fmt.Errorf("run smartctl for %s: %w", disk, err)
	}
	return output, nil
}

// checkReadable fails when smartctl could not parse its command line or
// open the device: bits 0 and 1 of its exit status.
func checkReadable(output []byte) error {
	var envelope struct {
		Smartctl struct {
			ExitStatus int `json:"exit_status"`
			Messages   []struct {
				String string `json:"string"`
			} `json:"messages"`
		} `json:"smartctl"`
	}
	if err := json.Unmarshal(output, &envelope); err != nil {
		return fmt.Errorf("decode output: %w", err)
	}

	const unusable = 0b11
	if envelope.Smartctl.ExitStatus&unusable == 0 {
		return nil
	}

	var messages []string
	for _, message := range envelope.Smartctl.Messages {
		messages = append(messages, message.String)
	}
	return fmt.Errorf("device unreadable: %s", strings.Join(messages, "; "))
}

// Parse extracts a snapshot from smartctl's JSON output.
func Parse(data []byte) (Snapshot, error) {
	var document struct {
		ModelName       string `json:"model_name"`
		FirmwareVersion string `json:"firmware_version"`
		Temperature     *struct {
			Current *float64 `json:"current"`
		} `json:"temperature"`
		NVMeHealth    map[string]json.RawMessage `json:"nvme_smart_health_information_log"`
		ATAAttributes *struct {
			Table []struct {
				Name string `json:"name"`
				Raw  struct {
					Value float64 `json:"value"`
				} `json:"raw"`
			} `json:"table"`
		} `json:"ata_smart_attributes"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&document); err != nil {
		return Snapshot{}, fmt.Errorf("decode smartctl output: %w", err)
	}

	snapshot := Snapshot{Model: document.ModelName, Firmware: document.FirmwareVersion}
	if document.Temperature != nil {
		snapshot.TemperatureC = document.Temperature.Current
	}
	snapshot.Attributes = numericFields(document.NVMeHealth)
	if document.ATAAttributes != nil {
		for _, row := range document.ATAAttributes.Table {
			snapshot.Attributes = append(snapshot.Attributes, Attribute{Name: row.Name, Value: row.Raw.Value})
		}
	}
	return snapshot, nil
}

// numericFields keeps the plain numbers of a JSON object, sorted by name.
// Nested arrays such as temperature_sensors are skipped.
func numericFields(object map[string]json.RawMessage) []Attribute {
	var attributes []Attribute
	for name, raw := range object {
		var value float64
		if err := json.Unmarshal(raw, &value); err != nil {
			continue
		}
		attributes = append(attributes, Attribute{Name: name, Value: value})
	}
	slices.SortFunc(attributes, func(a, b Attribute) int { return strings.Compare(a.Name, b.Name) })
	return attributes
}

// Change is one attribute before and after a run.
type Change struct {
	Name   string  `json:"name"`
	Before float64 `json:"before"`
	After  float64 `json:"after"`
}

// Compare pairs the attributes present in both snapshots, in the order
// of the earlier one.
func Compare(before, after Snapshot) []Change {
	afterValues := map[string]float64{}
	for _, attribute := range after.Attributes {
		afterValues[attribute.Name] = attribute.Value
	}

	var changes []Change
	for _, attribute := range before.Attributes {
		value, present := afterValues[attribute.Name]
		if !present {
			continue
		}
		changes = append(changes, Change{Name: attribute.Name, Before: attribute.Value, After: value})
	}
	return changes
}
