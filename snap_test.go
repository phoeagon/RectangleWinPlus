package main

import (
	"reflect"
	"testing"

	"github.com/gonutz/w32/v2"
)

// helper to create a RECT
func rect(l, t, r, b int32) w32.RECT {
	return w32.RECT{Left: l, Top: t, Right: r, Bottom: b}
}

func TestToLeft(t *testing.T) {
	disp := rect(0, 0, 100, 100)
	got := toLeft(disp, 1, 2)
	want := rect(0, 0, 50, 100)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toLeft = %+v, want %+v", got, want)
	}
}

func TestToRight(t *testing.T) {
	disp := rect(0, 0, 100, 100)
	got := toRight(disp, 1, 2)
	want := rect(50, 0, 100, 100)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toRight = %+v, want %+v", got, want)
	}
}

func TestToTop(t *testing.T) {
	disp := rect(0, 0, 100, 100)
	got := toTop(disp, 1, 2)
	want := rect(0, 0, 100, 50)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toTop = %+v, want %+v", got, want)
	}
}

func TestToBottom(t *testing.T) {
	disp := rect(0, 0, 100, 100)
	got := toBottom(disp, 1, 2)
	want := rect(0, 50, 100, 100)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("toBottom = %+v, want %+v", got, want)
	}
}

func TestConvenienceWrappers(t *testing.T) {
	disp := rect(0, 0, 120, 120)
	tests := []struct {
		name string
		fn   func(w32.RECT, w32.RECT) w32.RECT
		want w32.RECT
	}{
		{"leftHalf", leftHalf, rect(0, 0, 60, 120)},
		{"leftOneThirds", leftOneThirds, rect(0, 0, 40, 120)},
		{"leftTwoThirds", leftTwoThirds, rect(0, 0, 80, 120)},
		{"topHalf", topHalf, rect(0, 0, 120, 60)},
		{"topOneThirds", topOneThirds, rect(0, 0, 120, 40)},
		{"topTwoThirds", topTwoThirds, rect(0, 0, 120, 80)},
		{"rightHalf", rightHalf, rect(60, 0, 120, 120)},
		{"rightOneThirds", rightOneThirds, rect(80, 0, 120, 120)},
		{"rightTwoThirds", rightTwoThirds, rect(40, 0, 120, 120)},
		{"bottomHalf", bottomHalf, rect(0, 60, 120, 120)},
		{"bottomOneThirds", bottomOneThirds, rect(0, 80, 120, 120)},
		{"bottomTwoThirds", bottomTwoThirds, rect(0, 40, 120, 120)},
	}
	for _, tt := range tests {
		got := tt.fn(disp, w32.RECT{})
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s = %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

func TestMerge(t *testing.T) {
	left := rect(0, 0, 50, 100)
	top := rect(0, 0, 100, 50)
	got := merge(left, top)
	want := rect(0, 0, 50, 50)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("merge = %+v, want %+v", got, want)
	}
}

func TestThirdLayouts(t *testing.T) {
	actions := []string{
		"moveToLeftThird", "moveToCenterThird", "moveToRightThird",
		"moveToLeftTwoThirds", "moveToCenterTwoThirds", "moveToRightTwoThirds",
	}
	tests := []struct {
		name   string
		disp   w32.RECT
		bounds [6][2]int32
	}{
		{
			name:   "divisible width",
			disp:   rect(0, 0, 120, 120),
			bounds: [6][2]int32{{0, 40}, {40, 80}, {80, 120}, {0, 80}, {20, 100}, {40, 120}},
		},
		{
			name:   "negative monitor with taskbar offset",
			disp:   rect(-150, 30, -49, 133),
			bounds: [6][2]int32{{-150, -117}, {-116, -83}, {-82, -49}, {-150, -83}, {-133, -66}, {-116, -49}},
		},
		{
			name:   "odd center margins",
			disp:   rect(40, -210, 140, -10),
			bounds: [6][2]int32{{40, 73}, {73, 106}, {107, 140}, {40, 106}, {57, 123}, {74, 140}},
		},
		{
			name:   "high resolution work area",
			disp:   rect(1920, 40, 5761, 2160),
			bounds: [6][2]int32{{1920, 3200}, {3200, 4480}, {4481, 5761}, {1920, 4480}, {2560, 5120}, {3201, 5761}},
		},
		{
			name:   "small work area",
			disp:   rect(-2, -3, 3, 4),
			bounds: [6][2]int32{{-2, -1}, {0, 1}, {2, 3}, {-2, 1}, {-1, 2}, {0, 3}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i, action := range actions {
				t.Run(action, func(t *testing.T) {
					fn, ok := thirdLayoutFuncs[action]
					if !ok {
						t.Fatalf("missing direct layout action %s", action)
					}
					want := rect(tt.bounds[i][0], tt.disp.Top, tt.bounds[i][1], tt.disp.Bottom)
					for _, cur := range []w32.RECT{
						{}, tt.disp, rect(-700, 12, -300, 400), leftHalf(tt.disp, w32.RECT{}), want,
					} {
						got := fn(tt.disp, cur)
						if got != want {
							t.Errorf("layout from %+v = %+v, want %+v", cur, got, want)
						}
						if got.Left < tt.disp.Left || got.Right > tt.disp.Right ||
							got.Top != tt.disp.Top || got.Bottom != tt.disp.Bottom || got.Width() <= 0 {
							t.Errorf("layout %+v is outside work area %+v or has invalid dimensions", got, tt.disp)
						}
						for repeat := 0; repeat < 3; repeat++ {
							got = fn(tt.disp, got)
							if got != want {
								t.Errorf("repeat %d = %+v, want %+v", repeat+1, got, want)
							}
						}
					}
				})
			}
		})
	}
}

func TestResizeByPercent(t *testing.T) {
	disp := rect(0, 0, 100, 100)
	cur := rect(0, 0, 100, 100)
	// make smaller (sign = -1)
	got := resizeByPercent(disp, cur, -1)
	want := rect(5, 5, 95, 95)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("resizeByPercent (shrink) = %+v, want %+v", got, want)
	}
	// make larger (sign = 1) should stay within bounds
	got2 := resizeByPercent(disp, cur, 1)
	if !reflect.DeepEqual(got2, cur) {
		t.Errorf("resizeByPercent (grow) = %+v, want %+v", got2, cur)
	}
}

func TestMakeLargerSmaller(t *testing.T) {
	disp := rect(0, 0, 100, 100)
	cur := rect(0, 0, 100, 100)
	if got := makeLarger(disp, cur); !reflect.DeepEqual(got, cur) {
		t.Errorf("makeLarger should not exceed bounds, got %+v", got)
	}
	if got := makeSmaller(disp, cur); !reflect.DeepEqual(got, rect(5, 5, 95, 95)) {
		t.Errorf("makeSmaller = %+v, want %+v", got, rect(5, 5, 95, 95))
	}
}
