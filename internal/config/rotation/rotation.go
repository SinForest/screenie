package rotation

import (
	"encoding/json"
	"fmt"
)

type Rotation uint8

const (
	Down Rotation = iota
	Left
	Right
	Up
	Unknown
)

func (r Rotation) String() string {
	switch r {
	case Down:
		return "normal"
	case Left:
		return "left"
	case Right:
		return "right"
	case Up:
		return "inverted"
	default:
		return "unknown"
	}
}

func FromString(s string) (Rotation, error) {
	switch s {
	case "normal", "down":
		return Down, nil
	case "left":
		return Left, nil
	case "right":
		return Right, nil
	case "inverted", "up":
		return Up, nil
	default:
		return Unknown, fmt.Errorf("unknown rotation %q", s)
	}
}

func (r Rotation) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func (r *Rotation) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	raw, err := FromString(s)
	if err != nil {
		return err
	}
	*r = raw
	return nil
}
