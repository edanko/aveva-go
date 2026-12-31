package gen

import (
	"bufio"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const epsilon = 1e-9

func TestAngleConversion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		deg  float64
	}{
		{name: "zero", deg: 0},
		{name: "45", deg: 45},
		{name: "90", deg: 90},
		{name: "180", deg: 180},
		{name: "360", deg: 360},
		{name: "negative", deg: -135},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.InDelta(t, tt.deg, ToDeg(ToRad(tt.deg)), epsilon)
		})
	}
}

func TestAddAngle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		x, y   float64
		angle  float64
		length float64
		wantX  float64
		wantY  float64
	}{
		{name: "east", x: 0, y: 0, angle: 0, length: 10, wantX: 10, wantY: 0},
		{name: "north", x: 0, y: 0, angle: 90, length: 10, wantX: 0, wantY: 10},
		{name: "west", x: 0, y: 0, angle: 180, length: 10, wantX: -10, wantY: 0},
		{name: "south", x: 0, y: 0, angle: 270, length: 10, wantX: 0, wantY: -10},
		{name: "offset origin", x: 5, y: 5, angle: 0, length: 2, wantX: 7, wantY: 5},
		{name: "zero length", x: 3, y: 4, angle: 45, length: 0, wantX: 3, wantY: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotX, gotY := AddAngle(tt.x, tt.y, tt.angle, tt.length)
			require.InDelta(t, tt.wantX, gotX, epsilon)
			require.InDelta(t, tt.wantY, gotY, epsilon)
		})
	}
}

func TestAngle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		start Point
		end   Point
		want  float64
	}{
		{name: "east", start: Point{X: 0, Y: 0}, end: Point{X: 1, Y: 0}, want: 0},
		{name: "north", start: Point{X: 0, Y: 0}, end: Point{X: 0, Y: 1}, want: math.Pi / 2},
		{name: "diagonal", start: Point{X: 0, Y: 0}, end: Point{X: 1, Y: 1}, want: math.Pi / 4},
		{
			name:  "independent of magnitude",
			start: Point{X: 0, Y: 0},
			end:   Point{X: 100, Y: 100},
			want:  math.Pi / 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.InDelta(t, tt.want, Angle(&tt.start, &tt.end), epsilon)
		})
	}
}

func TestLineMidPoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		start, end Point
		wantX      float64
		wantY      float64
	}{
		{
			name:  "horizontal",
			start: Point{X: 0, Y: 0},
			end:   Point{X: 10, Y: 0},
			wantX: 5,
			wantY: 0,
		},
		{
			name:  "diagonal",
			start: Point{X: -2, Y: -4},
			end:   Point{X: 2, Y: 4},
			wantX: 0,
			wantY: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotX, gotY := LineMidPoint(&tt.start, &tt.end)
			require.InDelta(t, tt.wantX, gotX, epsilon)
			require.InDelta(t, tt.wantY, gotY, epsilon)
		})
	}
}

func TestArcMidPoint(t *testing.T) {
	t.Parallel()

	// Half circle of radius 1 about the origin, from (1,0) to (-1,0): the
	// midpoint lies at angle 90 degrees, i.e. (0,1).
	start := Point{X: 1, Y: 0}
	end := Point{X: -1, Y: 0}
	center := Point{X: 0, Y: 0}

	gotX, gotY := ArcMidPoint(&start, &end, &center, 1)
	require.InDelta(t, 0, gotX, epsilon)
	require.InDelta(t, 1, gotY, epsilon)

	// The midpoint must lie on the circle.
	require.InDelta(t, 1, math.Hypot(gotX, gotY), epsilon)
}

func TestSegmentMidPointDispatchesOnRadius(t *testing.T) {
	t.Parallel()

	start := Point{X: 0, Y: 0}
	end := Point{X: 10, Y: 0}

	// Radius 0 takes the straight-line branch.
	line := Segment{Start: &start, End: &end}
	x, y := SegmentMidPoint(&line)
	require.InDelta(t, 5, x, epsilon)
	require.InDelta(t, 0, y, epsilon)

	// Non-zero radius takes the arc branch, which uses Origin as the centre.
	center := Point{X: 5, Y: 0}
	arc := Segment{
		Start: &start, End: &end, Origin: &center, Radius: 5,
	}
	x, y = SegmentMidPoint(&arc)
	require.InDelta(t, 5, x, epsilon)
	require.InDelta(t, 5, y, epsilon, "arc midpoint must be offset from the chord")
}

func TestSegmentLength(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		seg  Segment
		want float64
	}{
		{
			name: "straight line",
			seg:  Segment{Start: &Point{X: 0, Y: 0}, End: &Point{X: 3, Y: 4}},
			want: 5,
		},
		{
			name: "quarter arc",
			seg:  Segment{Radius: 2, Sweep: math.Pi / 2},
			want: 2 * math.Pi / 2,
		},
		{
			name: "arc uses absolute sweep",
			seg:  Segment{Radius: 2, Sweep: -math.Pi / 2},
			want: 2 * math.Pi / 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.InDelta(t, tt.want, tt.seg.Length(), epsilon)
		})
	}
}

func TestSegmentBulge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		seg  Segment
		want float64
	}{
		{name: "line has no bulge", seg: Segment{}, want: 0},
		{name: "quarter arc", seg: Segment{Radius: 1, Sweep: math.Pi / 2}, want: math.Tan(math.Pi / 8)},
		{name: "negative amp negates", seg: Segment{Radius: 1, Sweep: math.Pi / 2, Amp: -1}, want: -math.Tan(math.Pi / 8)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.InDelta(t, tt.want, tt.seg.Bulge(), epsilon)
		})
	}
}

func TestContourVerticesEmptyIsNil(t *testing.T) {
	t.Parallel()

	// Regression: these used to panic on a contour with no segments.
	c := Contour{}
	require.Nil(t, c.Vertices())
	require.Nil(t, c.Bulges())
	require.False(t, c.IsClockwise())

	// invert must tolerate an empty and a nil contour.
	c.invert()

	var nilContour *Contour
	nilContour.invert()
}

func TestContourVertices(t *testing.T) {
	t.Parallel()

	start := Point{X: 0, Y: 0}
	mid := Point{X: 10, Y: 0}
	end := Point{X: 10, Y: 10}

	c := Contour{Segments: []*Segment{
		{Start: &start, End: &mid},
		{Start: &mid, End: &end},
	}}

	vertices := c.Vertices()
	require.Len(t, vertices, 3, "one vertex per segment plus the start point")

	// Vertice() returns [x, y, z].
	require.Equal(t, []float64{0, 0, 0}, vertices[0])
	require.Equal(t, []float64{10, 0, 0}, vertices[1])
	require.Equal(t, []float64{10, 10, 0}, vertices[2])
}

func TestContourBulgesLengthMatchesVertices(t *testing.T) {
	t.Parallel()

	start := Point{X: 0, Y: 0}
	mid := Point{X: 10, Y: 0}
	end := Point{X: 10, Y: 10}

	c := Contour{Segments: []*Segment{
		{Start: &start, End: &mid},
		{Start: &mid, End: &end, Radius: 1, Sweep: math.Pi / 2},
	}}

	// A closed LWPOLYLINE needs one bulge per vertex.
	require.Len(t, c.Bulges(), len(c.Vertices()))

	// The trailing bulge closes the loop and must be zero.
	require.Zero(t, c.Bulges()[len(c.Bulges())-1])
}

func TestArcMidPointAcrossBranchCut(t *testing.T) {
	t.Parallel()

	center := Point{}
	radius := 10.0

	pointAt := func(deg float64) *Point {
		return &Point{
			X: radius * math.Cos(ToRad(deg)),
			Y: radius * math.Sin(ToRad(deg)),
		}
	}

	tests := []struct {
		name         string
		from, to     float64
		wantX, wantY float64
	}{
		{
			name: "across negative X axis",
			from: 170, to: -170,
			wantX: -radius, wantY: 0,
		},
		{
			name: "across negative X axis the other way",
			from: -170, to: 170,
			wantX: -radius, wantY: 0,
		},
		{
			name: "across positive X axis",
			from: 10, to: -10,
			wantX: radius, wantY: 0,
		},
		{
			name: "quarter arc",
			from: 0, to: 90,
			wantX: radius * math.Sqrt2 / 2, wantY: radius * math.Sqrt2 / 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotX, gotY := ArcMidPoint(pointAt(tt.from), pointAt(tt.to), &center, radius)
			require.InDelta(t, tt.wantX, gotX, epsilon)
			require.InDelta(t, tt.wantY, gotY, epsilon)
			require.InDelta(t, radius, math.Hypot(gotX, gotY), epsilon,
				"the midpoint must lie on the circle")
		})
	}
}

func TestSegmentMidPointFollowsSweepDirection(t *testing.T) {
	t.Parallel()

	center := Point{}

	tests := []struct {
		name         string
		seg          Segment
		wantX, wantY float64
	}{
		{
			name: "counter-clockwise semicircle",
			seg: Segment{
				Start: &Point{X: 1, Y: 0}, End: &Point{X: -1, Y: 0},
				Origin: &center, Radius: 1, Sweep: math.Pi, Amp: 1,
			},
			wantX: 0, wantY: 1,
		},
		{
			name: "clockwise semicircle",
			seg: Segment{
				Start: &Point{X: 1, Y: 0}, End: &Point{X: -1, Y: 0},
				Origin: &center, Radius: 1, Sweep: math.Pi, Amp: -1,
			},
			wantX: 0, wantY: -1,
		},
		{
			name: "major arc uses the full sweep",
			seg: Segment{
				Start: &Point{X: 1, Y: 0}, End: &Point{X: 0, Y: -1},
				Origin: &center, Radius: 1, Sweep: 3 * math.Pi / 2, Amp: 1,
			},
			wantX: -math.Sqrt2 / 2, wantY: math.Sqrt2 / 2,
		},
		{
			name: "zero sweep falls back to the minor arc",
			seg: Segment{
				Start: &Point{X: 1, Y: 0}, End: &Point{X: 0, Y: 1},
				Origin: &center, Radius: 1,
			},
			wantX: math.Sqrt2 / 2, wantY: math.Sqrt2 / 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotX, gotY := SegmentMidPoint(&tt.seg)
			require.InDelta(t, tt.wantX, gotX, epsilon)
			require.InDelta(t, tt.wantY, gotY, epsilon)
		})
	}
}

// squareSegments builds a closed 10x10 square. The outline is counter-clockwise
// unless clockwise is set. withOrigin reproduces contours parsed before straight
// segments stopped carrying a zero origin.
func squareSegments(clockwise, withOrigin bool) []*Segment {
	points := []Point{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}, {X: 0, Y: 10}}
	if clockwise {
		points = []Point{{X: 0, Y: 0}, {X: 0, Y: 10}, {X: 10, Y: 10}, {X: 10, Y: 0}}
	}

	segments := make([]*Segment, 0, len(points))
	for i := range points {
		start := points[i]
		end := points[(i+1)%len(points)]

		seg := &Segment{Start: &start, End: &end}
		if withOrigin {
			seg.Origin = &Point{}
		}
		segments = append(segments, seg)
	}

	return segments
}

func TestContourIsClockwise(t *testing.T) {
	t.Parallel()

	semicircle := func(amp float64) Contour {
		return Contour{Segments: []*Segment{
			{
				Start: &Point{X: 1, Y: 0}, End: &Point{X: -1, Y: 0},
				Origin: &Point{}, Radius: 1, Sweep: math.Pi, Amp: amp,
			},
			{Start: &Point{X: -1, Y: 0}, End: &Point{X: 1, Y: 0}},
		}}
	}

	fullCircle := func(amp float64) Contour {
		return Contour{Segments: []*Segment{{
			Start: &Point{X: 1, Y: 0}, End: &Point{X: 1, Y: 0},
			Origin: &Point{}, Radius: 1, Sweep: 2 * math.Pi, Amp: amp,
		}}}
	}

	tests := []struct {
		name    string
		contour Contour
		want    bool
	}{
		{
			name:    "clockwise square with nil origin",
			contour: Contour{Segments: squareSegments(true, false)},
			want:    true,
		},
		{
			name:    "counter-clockwise square with nil origin",
			contour: Contour{Segments: squareSegments(false, false)},
			want:    false,
		},
		{
			name:    "clockwise square with zero origin",
			contour: Contour{Segments: squareSegments(true, true)},
			want:    true,
		},
		{
			name:    "counter-clockwise square with zero origin",
			contour: Contour{Segments: squareSegments(false, true)},
			want:    false,
		},
		{
			name:    "counter-clockwise half disc",
			contour: semicircle(1),
			want:    false,
		},
		{
			name:    "clockwise half disc",
			contour: semicircle(-1),
			want:    true,
		},
		{
			name:    "counter-clockwise full circle",
			contour: fullCircle(1),
			want:    false,
		},
		{
			name:    "clockwise full circle",
			contour: fullCircle(-1),
			want:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, tt.contour.IsClockwise())
		})
	}
}

func TestContourIsClockwiseToleratesMissingPoints(t *testing.T) {
	t.Parallel()

	c := Contour{Segments: []*Segment{
		nil,
		{Start: nil, End: &Point{X: 1}},
		{Start: &Point{Y: 1}, End: nil},
	}}

	require.False(t, c.IsClockwise())
}

func TestReadContourOriginOnlyForArcs(t *testing.T) {
	t.Parallel()

	in := strings.Join([]string{
		"NO_OF_SEG=2",
		"START_U=0",
		"START_V=0",
		"AMP_U=0",
		"AMP_V=0",
		"AMP=0",
		"RADIUS=0",
		"SWEEP=0",
		"ORIGIN_U=0",
		"ORIGIN_V=0",
		"U=10",
		"V=0",
		"AMP_U=0",
		"AMP_V=0",
		"AMP=1",
		"RADIUS=5",
		"SWEEP=3.14159",
		"ORIGIN_U=10",
		"ORIGIN_V=5",
		"U=10",
		"V=10",
		"END_OF_CONTOUR",
	}, "\r\n")

	contour, err := readContour(bufio.NewScanner(strings.NewReader(in)))
	require.NoError(t, err)
	require.Len(t, contour.Segments, 2)

	require.Nil(t, contour.Segments[0].Origin, "a straight segment has no arc centre")
	require.NotNil(t, contour.Segments[1].Origin, "an arc keeps its centre")
	require.Equal(t, 10.0, contour.Segments[1].Origin.X)
	require.Equal(t, 5.0, contour.Segments[1].Origin.Y)
}
