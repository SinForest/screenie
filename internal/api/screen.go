package api

import (
	"encoding/json"
	"fmt"
)

type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
}
type rect Rect

func (r *Rect) DecodeFromString(str string) error {
	var x, y int
	if _, err := fmt.Sscanf(str, "%dx%d", &x, &y); err != nil {
		return fmt.Errorf("invalid Rect string %q, expected \"<X>x<Y>\": %w", str, err)
	}
	r.X, r.Y = x, y
	return nil
}

func (r *Rect) DecodeFromPlain(p rect) error {
	*r = Rect(p)
	return nil
}

func (r *Rect) UnmarshalJSON(data []byte) error {
	return UnmarshalStringOrObject(data, r)
}

func (r *Rect) String() string {
	return fmt.Sprintf("%dx%d", r.X, r.Y)
}

func (r *Rect) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

type Geometry struct {
	Size     Rect `json:"size"`
	Position Rect `json:"pos"`
	Extent   Rect `json:"ext"`
}
type geometry Geometry

func (g *Geometry) DecodeFromString(str string) error {
	var x, y, w, h, realW, realH int
	if _, err := fmt.Sscanf(str, "%d/%dx%d/%d+%d+%d", &w, &realW, &h, &realH, &x, &y); err != nil {
		return fmt.Errorf("invalid Geometry string %q, expected \"<W>/<realW>x<H>/<realH>+<X>+<Y>\": %w", str, err)
	}
	g.Size.X, g.Size.Y = w, h
	g.Position.X, g.Position.Y = x, y
	g.Extent.X, g.Extent.Y = realW, realH
	return nil
}

func (g *Geometry) DecodeFromPlain(p geometry) error {
	*g = Geometry(p)
	return nil
}

func (g *Geometry) String() string {
	return fmt.Sprintf("%d/%dx%d/%d+%d+%d", g.Size.X, g.Extent.X, g.Size.Y, g.Extent.Y, g.Position.X, g.Position.Y)
}

func (g *Geometry) MarshalJSON() ([]byte, error) {
	return json.Marshal(g.String())
}
