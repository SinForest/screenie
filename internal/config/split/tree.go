package split

import "fmt"

type Direction uint8

const (
	None Direction = iota
	Down
	Left
	Right
	Up
	Unknown
)

func (r Direction) String() string {
	switch r {
	case None:
		return ""
	case Down:
		return "down"
	case Left:
		return "left"
	case Right:
		return "right"
	case Up:
		return "up"
	default:
		return "unknown"
	}
}

func FromString(s string) (Direction, error) {
	switch s {
	case "none", "":
		return None, nil
	case "down":
		return Down, nil
	case "left":
		return Left, nil
	case "right":
		return Right, nil
	case "up":
		return Up, nil
	default:
		return Unknown, fmt.Errorf("unknown dirction %q", s)
	}
}

// Split defines a split of an output or virtual monitor into two virtual monitors.
//
// If a Split has Direction None, it represents a single virtual monitor that needs to have a Name.
// The other fields are ignored then.
//
// If a Split has a non-[None] Direction, Portion defines how big the virtual monitor in that Direction is.
// A Portion < 1 describes a ratio, while a Portion >= 1 describes the size in full pixels.
// The two child [Split]s This and Other need to be set, to split the resulting virtual monitors further, or give them names.
// The Name field of the parent is ignored then.
type Split struct {
	Direction Direction `json:"direction,omitempty"`
	Portion   float64   `json:"portion,omitempty"`
	Name      string    `json:"name,omitempty"`
	This      *Split    `json:"this,omitempty"`
	Other     *Split    `json:"other,omitempty"`
}
