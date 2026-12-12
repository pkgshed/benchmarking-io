package report

import (
	"maps"
	"slices"

	"github.com/pkgshed/diskbench/internal/manifest"
	"github.com/pkgshed/diskbench/internal/results"
)

func runModelOf(run results.Run) RunModel {
	record := run.Manifest
	model := RunModel{
		Name:      record.Name,
		Labels:    maps.Clone(record.Labels),
		Tool:      record.Tool,
		Status:    string(record.Status),
		StartedAt: record.StartedAt.UTC().Format("2006-01-02 15:04 UTC"),
		Profile: ProfileModel{
			Name:       record.Profile.Name,
			SizeBytes:  record.Profile.SizeBytes,
			RampTime:   record.Profile.RampTime,
			SettleTime: record.Profile.SettleTime,
			Runtimes:   record.Profile.Runtimes,
		},
		IOEngine: record.IOEngine,
		Target:   targetModelOf(record),
		System: SystemModel{
			Hostname:    record.System.Hostname,
			OS:          record.System.OS,
			Kernel:      record.System.Kernel,
			CPUModel:    record.System.CPUModel,
			CPUs:        record.System.CPUs,
			MemoryBytes: record.System.MemoryBytes,
			FioVersion:  record.System.FioVersion,
		},
		Health:    healthModelsOf(run.Health),
		Notes:     append([]string{}, record.Notes...),
		Skipped:   []SkippedModel{},
		Failed:    []SkippedModel{},
		Variables: []VariableModel{},
	}
	if model.Labels == nil {
		// An empty map encodes as {}, so the page always finds an object.
		model.Labels = map[string]string{}
	}
	if !record.FinishedAt.IsZero() {
		model.DurationS = rounded(record.FinishedAt.Sub(record.StartedAt).Seconds(), 0)
	}

	for _, test := range run.Tests {
		entry := SkippedModel{ID: test.Job.ID, Reason: test.Reason}
		switch test.Status {
		case manifest.JobSkipped:
			model.Skipped = append(model.Skipped, entry)
		case manifest.JobFailed, manifest.JobInterrupted:
			model.Failed = append(model.Failed, entry)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(record.Variables)) {
		model.Variables = append(model.Variables, VariableModel{Name: name, Value: record.Variables[name]})
	}
	return model
}

func targetModelOf(record manifest.Run) TargetModel {
	inspected := record.Target
	model := TargetModel{Kind: string(inspected.Kind), Path: inspected.Path, Disks: []DiskModel{}}
	if inspected.Mount != nil {
		model.FSType = inspected.Mount.FSType
		model.MountOptions = inspected.Mount.Options + " / " + inspected.Mount.SuperOptions
	}
	if inspected.Device == nil {
		return model
	}

	model.Device = inspected.Device.Name
	for _, disk := range inspected.Device.Disks {
		model.Disks = append(model.Disks, DiskModel{
			Name:       disk.Name,
			Model:      disk.Model,
			Firmware:   disk.Firmware,
			Transport:  disk.Transport,
			SizeBytes:  disk.SizeBytes,
			Rotational: disk.Rotational,
			Scheduler:  disk.Scheduler,
			WriteCache: disk.WriteCache,
			Discard:    disk.DiscardMaxBytes > 0,
		})
	}
	return model
}

func healthModelsOf(health []results.DiskHealth) []HealthModel {
	models := []HealthModel{}
	for _, disk := range health {
		model := HealthModel{Disk: disk.Disk, Model: disk.Model, Firmware: disk.Firmware, Error: disk.Error, Changes: []ChangeModel{}}
		for _, change := range disk.Changes {
			model.Changes = append(model.Changes, ChangeModel{Name: change.Name, Before: Float(change.Before), After: Float(change.After)})
		}
		models = append(models, model)
	}
	return models
}
