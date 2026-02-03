package config

import (
	"encoding/json"
	"fmt"
)

type Point struct {
	X             int  `json:"x"`
	Y             int  `json:"y"`
	StringEncoded bool `json:"-"`
}
type point Point

func (p *Point) DecodeFromString(str string) error {
	var x, y int
	if _, err := fmt.Sscanf(str, "%dx%d", &x, &y); err != nil {
		return fmt.Errorf("invalid Point string %q, expected \"<X>x<Y>\": %w", str, err)
	}
	p.X, p.Y = x, y
	p.StringEncoded = true
	return nil
}

func (p *Point) DecodeFromPlain(q point) error {
	*p = Point(q)
	p.StringEncoded = false
	return nil
}

func (p *Point) UnmarshalJSON(data []byte) error {
	return UnmarshalStringOrObject(data, p)
}

func (p Point) String() string {
	return fmt.Sprintf("%dx%d", p.X, p.Y)
}

func (p Point) MarshalJSON() ([]byte, error) {
	if p.StringEncoded {
		return json.Marshal(p.String())
	}
	return json.Marshal(point(p))
}

type Geometry struct {
	Size          Point  `json:"size"`
	Position      Point  `json:"pos"`
	Extent        *Point `json:"ext"`
	StringEncoded bool   `json:"-"`
}
type geometry Geometry

func (g *Geometry) DecodeFromString(str string) error {
	var x, y, w, h, realW, realH int
	g.Extent = nil
	if _, err := fmt.Sscanf(str, "%dx%d+%d+%d", &w, &h, &x, &y); err != nil {
		if _, err := fmt.Sscanf(str, "%d/%dx%d/%d+%d+%d", &w, &realW, &h, &realH, &x, &y); err != nil {
			return fmt.Errorf("invalid Geometry string %q, expected \"<W>/<realW>x<H>/<realH>+<X>+<Y>\" or \"<W>x<H>+<X>+<Y>\"", str)
		}
		g.Extent = &Point{X: realW, Y: realH}
	}
	g.Size.X, g.Size.Y = w, h
	g.Position.X, g.Position.Y = x, y
	g.StringEncoded = true
	return nil
}

func (g *Geometry) DecodeFromPlain(p geometry) error {
	*g = Geometry(p)
	g.StringEncoded = false
	return nil
}

func (g *Geometry) String() string {
	if g.Extent == nil {
		return fmt.Sprintf("%dx%d+%d+%d", g.Size.X, g.Size.Y, g.Position.X, g.Position.Y)
	}
	return fmt.Sprintf("%d/%dx%d/%d+%d+%d", g.Size.X, g.Extent.X, g.Size.Y, g.Extent.Y, g.Position.X, g.Position.Y)
}

func (g *Geometry) MarshalJSON() ([]byte, error) {
	if g.StringEncoded {
		return json.Marshal(g.String())
	}
	return json.Marshal(geometry(*g))
}
