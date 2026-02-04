package controller

import (
	"errors"
	"fmt"

	"example.com/todo/screenie/internal/config"
	"example.com/todo/screenie/internal/config/rotation"
	"example.com/todo/screenie/internal/config/split"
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
		usedOutputs := make(map[string]int, len(cp.Outputs)*2)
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
			phys, ok := ref[o.OutputReference]
			if !ok {
				//TODO: allow OutputReference to be an xrandr output directly? Needs to be verified by xrandr.
				return fmt.Errorf("reference %q (profile %q) is not assigned to an output", o.OutputReference, cp.Name)
			}
			if oldIdx, ok := usedOutputs[phys.output]; ok {
				return fmt.Errorf("xrandr output %q is defined for multiple outputs or monitors in profile %q: at least in output %d and %d", o.OutputReference, cp.Name, oldIdx, i)
			}
			usedOutputs[phys.output] = i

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

			// validate monitors
			monitors, err := evalMonitors(o.Monitors, config.RawMonitorConfig{
				Name: phys.output,
				Geometry: config.Geometry{
					Size:     o.Mode,
					Position: o.Position,
					Extent:   phys.extent,
				},
			})
			if err != nil {
				return err
			}
			for _, mon := range monitors {
				if i, ok := usedOutputs[mon.name]; ok {
					return fmt.Errorf("monitor %q shares name with output %d or one of its monitors", mon.name, i)
				}
				usedOutputs[mon.name] = i
			}
			outputs[i] = output{
				name:     phys.output,
				mode:     o.Mode,
				position: o.Position,
				primary:  o.Primary,
				rotation: o.Rotation,
				rate:     o.Rate,
				monitors: monitors,
			}
		}
		if !hasPrimary {
			return fmt.Errorf("no primary output for profile %q", cp.Name)
		}
		c.profiles[cp.Name] = profile{
			outputs: outputs,
		}
	}
	return nil
}

func evalMonitors(cfg config.MonitorConfig, parent config.RawMonitorConfig) ([]monitor, error) {
	//TODO: aggregate errors and return joint error
	switch {
	case len(cfg.Monitors) > 0 && cfg.Tree != nil:
		return nil, errors.New("cannot define monitors over list and tree")
	case len(cfg.Monitors) > 0:
		out := make([]monitor, 0, len(cfg.Monitors))
		usedMonitors := make(map[string]struct{})
		for i, m := range cfg.Monitors {
			if _, ok := usedMonitors[m.Name]; ok {
				return nil, fmt.Errorf("duplicate monitor name %q in output %q", m.Name, parent.Name)
			}
			if m.Geometry.Size.X < 0 || m.Geometry.Size.Y < 0 {
				return nil, fmt.Errorf("monitor %q on output %q has negative sides: %s", m.Name, parent.Name, m.Geometry.Size)
			}
			if m.Geometry.Position.X < parent.Geometry.Position.X ||
				m.Geometry.Position.Y < parent.Geometry.Position.Y ||
				m.Geometry.Position.X+m.Geometry.Size.X > parent.Geometry.Position.X+m.Geometry.Size.X ||
				m.Geometry.Position.Y+m.Geometry.Size.Y > parent.Geometry.Position.Y+m.Geometry.Size.Y {
				return nil, fmt.Errorf("monitor %q extends over its output %q: %s is outside %s", m.Name, parent.Name, m.Geometry, parent.Geometry)
			}
			for _, m2 := range cfg.Monitors[:i] {
				// compare to already validated monitors for overlapping
				if m.Geometry.Position.X >= m2.Geometry.Position.X+m2.Geometry.Size.X || // m is fully right of m2
					m.Geometry.Position.Y >= m2.Geometry.Position.Y+m2.Geometry.Size.Y || // m is fully under m2
					m2.Geometry.Position.X >= m.Geometry.Position.X+m.Geometry.Size.X || // m is fully left of m2
					m2.Geometry.Position.Y >= m.Geometry.Position.Y+m.Geometry.Size.Y { // m is fully above m2
					continue
				}
				return nil, fmt.Errorf("monitors %q and %q on output %q are intersecting", m.Name, m2.Name, parent.Name)
			}
			if m.Geometry.Extent == nil {
				if parent.Geometry.Extent != nil {
					m.Geometry.Extent = &config.Point{
						X: int(float64(m.Geometry.Size.X) / float64(parent.Geometry.Size.X) * float64(parent.Geometry.Extent.X)),
						Y: int(float64(m.Geometry.Size.Y) / float64(parent.Geometry.Size.Y) * float64(parent.Geometry.Extent.Y)),
					}
				}
			}
			out = append(out, monitor{
				name:     m.Name,
				geometry: m.Geometry,
			})
			usedMonitors[m.Name] = struct{}{}
		}
		return out, nil
	case cfg.Tree != nil:
		if parent.Geometry.Extent == nil {
			return nil, fmt.Errorf("cannot evaluate montior tree for output %s: does not have physical extent", parent.Name)
		}
		var out []monitor
		usedMonitors := make(map[string]struct{})
		var f func(*split.Split, config.Geometry) error
		f = func(s *split.Split, geom config.Geometry) error {
			//TODO: hand down slice of directions/thisthat, so a split can be identified in an error?
			if s.Direction == split.None {
				if s.Name == "" {
					return errors.New("split has direction None and no Name")
				}
				out = append(out, monitor{
					name:     s.Name,
					geometry: geom,
				})
				if _, ok := usedMonitors[s.Name]; ok {
					return fmt.Errorf("duplicate montior name %q in output %q", s.Name, parent.Name)
				}
				return nil
			}

			if s.Portion <= 0 {
				return fmt.Errorf("split has non-positive portion: %.2f", s.Portion)
			}
			if s.This == nil || s.Other == nil {
				return fmt.Errorf("non-None splits need to have children splits")
			}

			var this, that config.Geometry
			switch s.Direction {
			case split.Up, split.Down:
				portion := int(s.Portion)
				if s.Portion < 1 {
					portion = int(float64(geom.Size.Y) * s.Portion)
				}
				if portion > geom.Size.Y {
					return fmt.Errorf("split has portion exceeding parent: %d vs %d", portion, geom.Size.Y)
				}

				// define this and that for split.Up
				this = config.Geometry{
					Size: config.Point{
						X: geom.Size.X,
						Y: portion,
					},
					Position: config.Point{
						X: geom.Position.X,
						Y: geom.Position.Y,
					},
					Extent: &config.Point{
						X: geom.Extent.X,
						Y: int(float64(portion) / float64(geom.Size.Y) * float64(geom.Extent.Y)),
					},
				}
				that = config.Geometry{
					Size: config.Point{
						X: geom.Size.X,
						Y: geom.Size.Y - portion,
					},
					Position: config.Point{
						X: geom.Position.X,
						Y: geom.Position.Y + portion,
					},
					Extent: &config.Point{
						X: geom.Extent.X,
						Y: int(float64(geom.Size.Y-portion) / float64(geom.Size.Y) * float64(geom.Extent.Y)),
					},
				}

				// swap sizes and shift splitting axis for split.Down
				if s.Direction == split.Down {
					this.Size.Y, that.Size.Y = that.Size.Y, this.Size.Y
					this.Extent.Y, that.Extent.Y = that.Extent.Y, this.Extent.Y
					that.Position.Y = geom.Position.Y + geom.Size.Y - portion
				}

			case split.Left, split.Right:
				portion := int(s.Portion)
				if s.Portion < 1 {
					portion = int(float64(geom.Size.X) * s.Portion)
				}
				if portion > geom.Size.X {
					return fmt.Errorf("split has portion exceeding parent: %d vs %d", portion, geom.Size.Y)
				}

				// define this and that for split.Left
				this = config.Geometry{
					Size: config.Point{
						X: portion,
						Y: geom.Size.Y,
					},
					Position: config.Point{
						X: geom.Position.X,
						Y: geom.Position.Y,
					},
					Extent: &config.Point{
						X: int(float64(portion) / float64(geom.Size.X) * float64(geom.Extent.X)),
						Y: geom.Extent.Y,
					},
				}
				that = config.Geometry{
					Size: config.Point{
						X: geom.Size.X - portion,
						Y: geom.Size.Y,
					},
					Position: config.Point{
						X: geom.Position.X + portion,
						Y: geom.Position.Y,
					},
					Extent: &config.Point{
						X: int(float64(geom.Size.X-portion) / float64(geom.Size.X) * float64(geom.Extent.X)),
						Y: geom.Extent.Y,
					},
				}

				// swap sizes and shift splitting axis for split.Right
				if s.Direction == split.Right {
					this.Size.X, that.Size.X = that.Size.X, this.Size.X
					this.Extent.X, that.Extent.X = that.Extent.X, this.Extent.X
					that.Position.X = geom.Position.X + geom.Size.X - portion
				}

			default:
				return fmt.Errorf("unknown split direction %d", s.Direction)
			}
			err := f(s.This, this)
			if err != nil {
				return err
			}
			return f(s.Other, that)
		}
		if err := f(cfg.Tree, parent.Geometry); err != nil {
			return nil, err
		}
		return out, nil
	}
	return nil, nil // no monitors defined
}

type physicalMonitor struct {
	output string
	extent *config.Point
}

func evalReferences(phys map[string]config.PhysicalMonitor) (map[string]physicalMonitor, error) {
	ref := make(map[string]physicalMonitor)
	for name, monitor := range phys {
		//TODO: if there are more ways to config physical monitors, eval them here
		ref[name] = physicalMonitor{
			output: monitor.Output,
			extent: monitor.Extent, //TODO: this is a pointer… do we want to deep copy here?
		}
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
