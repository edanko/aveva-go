package gen

import (
	"bufio"
	"math"
)

type Contour struct {
	ExcessData  *Excess
	Segments    []*Segment
	Auxiliaries []Auxiliary
}

// func (c Contour) IsClosed() bool {
// 	if len(c.Segments) == 0 {
// 		return false
// 	}

// 	return c.Segments[0].Start == c.Segments[len(c.Segments)-1].End
// }

func (c Contour) Vertices() [][]float64 {
	if len(c.Segments) == 0 {
		return nil
	}

	vertices := make([][]float64, len(c.Segments)+1)
	vertices[0] = c.Segments[0].Start.Vertice()

	for i, s := range c.Segments {
		vertices[i+1] = s.End.Vertice()
	}

	return vertices
}

func (c Contour) Bulges() []float64 {
	if len(c.Segments) == 0 {
		return nil
	}

	bulges := make([]float64, 0, len(c.Segments))
	b := c.Segments[0].Bulge()
	bulges = append(bulges, b)

	for i := 0; i < len(c.Segments); i++ {
		b = 0
		if i < len(c.Segments)-1 {
			b = c.Segments[i+1].Bulge()
		}

		bulges = append(bulges, b)
	}
	return bulges
}

func (c Contour) IsClockwise() bool {
	if len(c.Segments) == 0 {
		return false
	}

	// Twice the signed area: positive is counter-clockwise, negative clockwise.
	// A straight segment contributes the shoelace term of its own endpoints; an
	// arc adds the circular segment between its chord and the arc, r²(θ − sin θ).
	// The arc term keeps the sign exact when the endpoints coincide (a closed
	// full-circle contour) and for arcs that are not the minor one.
	twiceArea := 0.0

	for _, s := range c.Segments {
		if s == nil || s.Start == nil || s.End == nil {
			continue
		}

		twiceArea += s.Start.X*s.End.Y - s.End.X*s.Start.Y

		if s.Radius != 0 {
			theta := s.signedSweep()
			twiceArea += s.Radius * s.Radius * (theta - math.Sin(theta))
		}
	}

	return twiceArea < 0
}

// for profile segment used only amp*, sweep, u and v.
type Segment struct {
	AmpU   float64
	AmpV   float64
	Amp    float64
	Radius float64
	Sweep  float64
	Origin *Point
	Start  *Point
	End    *Point
	Bevel  *Bevel
}

func (s Segment) Length() float64 {
	if s.Radius != 0 {
		return s.Radius * math.Abs(s.Sweep)
	}
	return s.Start.DistanceTo(s.End)
}

func (s Segment) Bulge() float64 {
	if s.Radius != 0 {
		return math.Tan(s.signedSweep() / 4)
	}

	return 0
}

// signedSweep returns the sweep in radians with the direction of travel:
// positive counter-clockwise, negative clockwise. The shipped plate files store
// a non-negative SWEEP and put the direction in the sign of AMP; a negative
// SWEEP is honoured too, so both signs contribute as Bulge already assumes.
func (s Segment) signedSweep() float64 {
	if s.Amp < 0 {
		return -s.Sweep
	}

	return s.Sweep
}

func (c *Contour) invert() {
	if c == nil {
		return
	}

	for _, s := range c.Segments {
		if s == nil {
			continue
		}

		s.Sweep = -s.Sweep

		if s.Origin != nil {
			s.Origin.X = -s.Origin.X
		}
		if s.Start != nil {
			s.Start.X = -s.Start.X
		}
		if s.End != nil {
			s.End.X = -s.End.X
		}

		if s.Bevel != nil && s.Bevel.BevelCode != 0 {
			b := s.Bevel

			b.BevelCode = -b.BevelCode
			b.AngleTS, b.AngleOS = b.AngleOS, b.AngleTS
			b.Angle2TS, b.Angle2OS = b.Angle2OS, b.Angle2TS
			b.DepthTS, b.DepthOS = b.DepthOS, b.DepthTS
			b.ChamferWidthTS, b.ChamferWidthOS = b.ChamferWidthOS, b.ChamferWidthTS
			b.Angle2Wts, b.Angle2Wos = b.Angle2Wos, b.Angle2Wts
			b.ChamferHeightTS, b.ChamferHeightOS = b.ChamferHeightOS, b.ChamferHeightTS
			s.Bevel = b
		}
	}
}

func readContour(s *bufio.Scanner) (*Contour, error) {
	contour := &Contour{}

	var currentBevel *Bevel

	segmentFinished := false
	seg := &Segment{}
	origin := &Point{}
	start := &Point{}
	end := &Point{}

next:
	for s.Scan() {
		key, value, found := nextKeyValue(s)

		switch key {
		case "BEVEL_DATA":
			var err error
			currentBevel, err = readBevel(s)
			if err != nil {
				return nil, err
			}
			continue next

		case "EXCESS_DATA":
			excess, err := readExcess(s)
			if err != nil {
				return nil, err
			}
			contour.ExcessData = excess
			continue next

		case "AUXILIARY_DATA":
			aux, err := readAuxiliary(s)
			if err != nil {
				return nil, err
			}
			contour.Auxiliaries = append(contour.Auxiliaries, aux)
			continue next
		}

		if !found {
			break
		}

		switch key {
		case "START_U":
			startX, err := atof(value)
			if err != nil {
				return nil, err
			}
			start.X = startX

		case "START_V":
			startY, err := atof(value)
			if err != nil {
				return nil, err
			}
			start.Y = startY

		case "AMP_U":
			ampU, err := atof(value)
			if err != nil {
				return nil, err
			}
			seg.AmpU = ampU

		case "AMP_V":
			ampV, err := atof(value)
			if err != nil {
				return nil, err
			}
			seg.AmpV = ampV

		case "AMP":
			amp, err := atof(value)
			if err != nil {
				return nil, err
			}
			seg.Amp = amp

		case "RADIUS":
			radius, err := atof(value)
			if err != nil {
				return nil, err
			}
			seg.Radius = radius

		case "SWEEP":
			sweep, err := atof(value)
			if err != nil {
				return nil, err
			}
			seg.Sweep = sweep

		case "ORIGIN_U":
			originX, err := atof(value)
			if err != nil {
				return nil, err
			}
			origin.X = originX

		case "ORIGIN_V":
			originY, err := atof(value)
			if err != nil {
				return nil, err
			}
			origin.Y = originY

		case "U":
			x, err := atof(value)
			if err != nil {
				return nil, err
			}
			end.X = x

		case "V":
			y, err := atof(value)
			if err != nil {
				return nil, err
			}
			end.Y = y
			segmentFinished = true
		}

		if segmentFinished {
			seg.End = end

			// Origin is the arc centre; a straight segment has none. Leaving it
			// nil instead of a zero Point matches manually built contours and
			// keeps callers from mistaking the origin for the start point.
			if seg.Radius != 0 {
				seg.Origin = origin
			}

			// Give the segment its own points instead of aliasing the previous
			// segment's End. Aliasing made mutating one segment silently change
			// its neighbour, and made Contour.invert negate shared points twice.
			src := start
			if len(contour.Segments) > 0 {
				src = contour.Segments[len(contour.Segments)-1].End
			}
			if src != nil {
				copied := *src
				seg.Start = &copied
			}

			seg.Bevel = currentBevel
			contour.Segments = append(contour.Segments, seg)

			seg = &Segment{}
			origin = &Point{}
			end = &Point{}
			segmentFinished = false
		}
	}
	return contour, nil
}
