package controller

import (
	"errors"
	"fmt"

	"example.com/todo/screenie/internal/config"
	"example.com/todo/screenie/internal/config/rotation"
)

type Controller struct {
	profiles map[string]profile
	aliases  map[string]string //TODO
}

func (c *Controller) LoadProfiles(cfg config.Config) error {
	//TODO: aggregate errors and return joint error?
	ref, err := evalReferences(cfg.References)
	if err != nil {
		return fmt.Errorf("cannot evaluate physical monitors: %w", err)
	}

	for _, cp := range cfg.Profiles {
		if _, ok := c.profiles[cp.Name]; ok {
			return fmt.Errorf("profile %q already exists", cp.Name)
		}
		outputs := make([]output, len(cp.Outputs))
		usedOutputs := make(map[string]int, len(cp.Outputs))
		hasPrimary := false
		for i, o := range cp.Outputs {
			// handle primary output
			if cp.Primary != "" && o.Primary && cp.Primary != o.OutputReference {
				// if the profile defines a primary output, only that output can define itself as primary
				return fmt.Errorf("profile %q defines output %q as primary, but output %d (%q) is also set as primary", cp.Name, cp.Primary, i, o.OutputReference)
			}
			if cp.Primary == o.OutputReference {
				o.Primary = true
			}
			if o.Primary {
				hasPrimary = true
			}

			// verify each output is only used once
			out, ok := ref[o.OutputReference]
			if !ok {
				//TODO: allow OutputReference to be an xrandr output directly? Needs to be verified by xrandr.
				return fmt.Errorf("reference %q (profile %q) is not assigned to an output", o.OutputReference, cp.Name)
			}
			if oldIdx, ok := usedOutputs[out]; ok {
				return fmt.Errorf("xrandr output %q is defined multiple times in profile %q: at least in output %d and %d", o.OutputReference, cp.Name, oldIdx, i)
			}
			usedOutputs[out] = i
			// verify fields
			if o.Mode.X < 1 || o.Mode.Y < 1 {
				return fmt.Errorf("mode of output %q in profile %q has non-positive components: %s", o.OutputReference, cp.Name, o.Mode)
			}
			if o.Position.X < 0 || o.Position.Y < 0 {
				//TODO: allow negative Positions by iterating over all positions afterwards and add min pos
				return fmt.Errorf("position of output %q in profile %q has negative components: %s", o.OutputReference, cp.Name, o.Position)
			}
			if o.Rotation >= rotation.Unknown {
				return fmt.Errorf("rotation of output %q in profile %q is unknown: %d", o.OutputReference, cp.Name, o.Rotation)
			}
			if o.Rate < 0 {
				return fmt.Errorf("rate of output %q in profile %q is negative: %d", o.OutputReference, cp.Name, o.Rate)
			}
			// TODO: eval monitors
			// TODO: add monitor names to usedOutputs and check
		}
		if !hasPrimary {
			return fmt.Errorf("no primary output for profile %q", cp.Name)
		}

	}
	//TODO
}

func evalMonitors(cfg config.MonitorConfig, parent config.RawMonitorConfig) ([]monitor, error) {
	//TODO: aggregate errors and return joint error
	switch {
	case len(cfg.Monitors) > 0 && cfg.Tree != nil:
		return nil, errors.New("cannot define monitors over list and tree")
	case len(cfg.Monitors) > 0:
		out := make([]monitor, 0, len(cfg.Monitors))
		//TODO: check intersections
		for _, m := range cfg.Monitors {
			if m.Geometry.Position.X < parent.Geometry.Position.X ||
				m.Geometry.Position.Y < parent.Geometry.Position.Y ||
				m.Geometry.Position.X+m.Geometry.Size.X > parent.Geometry.Position.X+m.Geometry.Size.X ||
				m.Geometry.Position.Y+m.Geometry.Size.Y > parent.Geometry.Position.Y+m.Geometry.Size.Y {
				return nil, fmt.Errorf("monitor %q extends over its output %q: %s is outside %s", m.Name, parent.Name, m.Geometry, parent.Geometry)
			}
		}
		//TODO
	}
}

func evalReferences(phys map[string]config.PhysicalMonitor) (map[string]string, error) {
	ref := make(map[string]string)
	for name, monitor := range phys {
		//TODO: if there are more ways to config physical monitors, eval them here
		ref[name] = monitor.Output
	}
	return ref, nil
}

type profile struct {
	outputs     []output
	postHooks   any                //TODO: allow execution of scripts, after profile is activated
	subProfiles map[string]profile //TODO: non-nil fields in sub profile are overrides
}

type output struct {
	// name is the xrandr name of the output to modify
	name string
	// mode is the resolution to set the output to
	mode config.Point
	// position of the output on the display
	position config.Point
	// primary is true, if this output is the primary monitor
	primary bool
	// rotation is where the bottom side of the physical monitor is facing
	rotation rotation.Rotation
	// rate is the refresh rate of the output
	rate float64
	// monitors are the virtual monitors that are shown on this output. nil means, the whole output is one monitor.
	monitors []monitor
}

func (o *output) monitorFlags() [][]string {
	out := make([][]string, len(o.monitors))
	for i, m := range o.monitors {
		out[i] = []string{"--setmontior", m.name, m.geometry.String(), "none"}
		if i == 0 {
			out[i][3] = o.name
		}
	}
	return out
}

type monitor struct {
	name     string
	geometry config.Geometry
	// if wasTree is true, this monitor needs to be encoded as a tree, when persisting
	// wasTree bool //TODO: implement, when implementing persisting
}
