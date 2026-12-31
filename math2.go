package gen

import (
	"math"
)

func ToRad(deg float64) float64 {
	return deg * math.Pi / 180.0
}

func ToDeg(rad float64) float64 {
	return rad * 180.0 / math.Pi
}

func AddAngle(x, y, angle, length float64) (float64, float64) {
	a := ToRad(angle)
	newX := length*math.Cos(a) + x
	newY := length*math.Sin(a) + y

	return newX, newY
}

func Angle(start, end *Point) float64 {
	x := end.X - start.X
	y := end.Y - start.Y

	return math.Atan2(y, x)
}

func SegmentAngle(s *Segment) float64 {
	return Angle(s.Start, s.End)
}

func SegmentMidPoint(s *Segment) (x float64, y float64) {
	if s.Radius != 0.0 && s.Origin != nil && s.Start != nil && s.End != nil {
		if s.Sweep != 0 {
			a1 := Angle(s.Origin, s.Start)
			theta := a1 + s.signedSweep()/2.0

			return s.Radius*math.Cos(theta) + s.Origin.X, s.Radius*math.Sin(theta) + s.Origin.Y
		}

		// A sweep rounded to zero (a very large radius) leaves the endpoints as
		// the only usable direction; take the minor arc as the best reading.
		return ArcMidPoint(s.Start, s.End, s.Origin, s.Radius)
	}

	return LineMidPoint(s.Start, s.End)
}

func MidPoint(start, end, center *Point, radius float64) (x float64, y float64) {
	if radius != 0.0 {
		x, y = ArcMidPoint(start, end, center, radius)
	} else {
		x, y = LineMidPoint(start, end)
	}
	return
}

func LineMidPoint(start, end *Point) (float64, float64) {
	x := start.X + ((end.X - start.X) / 2.0)
	y := start.Y + ((end.Y - start.Y) / 2.0)

	return x, y
}

// ArcMidPoint returns the midpoint of the minor arc between start and end on
// the circle with the given centre and radius. It has no sweep argument, so it
// cannot distinguish a clockwise from a counter-clockwise semicircle or a major
// arc; callers that know the direction (a Segment's sweep and AMP sign) should
// use SegmentMidPoint.
func ArcMidPoint(start, end, center *Point, radius float64) (float64, float64) {
	a1 := Angle(center, start)
	a2 := Angle(center, end)

	// atan2 returns each angle in [-π, π], so averaging them wraps across the
	// branch cut: 170° and -170° would average to 0°, placing the midpoint on
	// the opposite side of the circle. Normalise the travelled angle instead;
	// the comparisons are strict so exactly ±π keeps the historical choice.
	delta := a2 - a1
	if delta > math.Pi {
		delta -= 2 * math.Pi
	} else if delta < -math.Pi {
		delta += 2 * math.Pi
	}

	theta := a1 + delta/2.0

	newx := radius*math.Cos(theta) + center.X
	newy := radius*math.Sin(theta) + center.Y

	return newx, newy
}
