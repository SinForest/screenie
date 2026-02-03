package config

import (
	"example.com/todo/screenie/internal/config/rotation"
	"example.com/todo/screenie/internal/config/split"
)

// PhysicalMonitor finds an output by certain criteria. Currently, only the output name used by xrandr is supported.
// TODO: add a map with output names per host, and finding by xrandr criteria (e.g. existing or non-existing modes and rates)
type PhysicalMonitor struct {
	// Output is the name of an output as used by xrandr.
	Output string `json:"output"`
	// Extent is the physical size of the display, needed for virtual monitor config (god knows why…)
	Extent *Point `json:"extent"`
}

type Output struct {
	OutputReference string            `json:"output_reference"`
	Mode            Point             `json:"mode"`
	Position        Point             `json:"position"`
	Primary         bool              `json:"primary,omitempty"`
	Rotation        rotation.Rotation `json:"rotation,omitempty"`
	Rate            float64           `json:"rate,omitempty"`
	Monitors        MonitorConfig     `json:"monitors,omitempty"`
}

// MonitorConfig describes the virtual monitors that are defined on an output.
// It can either be described by absolute Monitors (each with their own Geometry,
// which all need to reside inside the rectangle of the output), or by a Tree of splits.
// The MonitorConfig is invalid, if both are set.
type MonitorConfig struct {
	Monitors []RawMonitorConfig `json:"monitors,omitempty"`
	Tree     *split.Split       `json:"tree,omitempty"`
}

type RawMonitorConfig struct {
	Name     string   `json:"name"`
	Geometry Geometry `json:"geometry,omitempty"`
}
