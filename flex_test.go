package furex

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// You can use this tool to draw layouts:
// https://asciiflow.com

func TestFlexAlignments(t *testing.T) {
	w, h := 100, 100
	child := &View{
		Width:  50,
		Height: 50,
	}

	var tests = []struct {
		name string
		flex *View
		want image.Rectangle
	}{
		{
			name: "Column - Center, Center",
			flex: &View{
				Width:      w,
				Height:     h,
				Direction:  Column,
				Justify:    JustifyCenter,
				AlignItems: AlignItemCenter,
			},
			want: image.Rect(25, 25, 75, 75),
		},
		{
			name: "Column - Start, End",
			flex: &View{
				Width:      w,
				Height:     h,
				Direction:  Column,
				Justify:    JustifyStart,
				AlignItems: AlignItemEnd,
			},
			want: image.Rect(50, 0, 100, 50),
		},
		{
			name: "Row - Center, Center",
			flex: &View{
				Width:      w,
				Height:     h,
				Direction:  Row,
				Justify:    JustifyCenter,
				AlignItems: AlignItemCenter,
			},
			want: image.Rect(25, 25, 75, 75),
		},
		{
			name: "Row - End, Start",
			flex: &View{
				Width:      w,
				Height:     h,
				Direction:  Row,
				Justify:    JustifyEnd,
				AlignItems: AlignItemStart,
			},
			want: image.Rect(50, 0, 100, 50),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flexItemBounds(tt.flex, child)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFlexWrap(t *testing.T) {
	flex := &View{
		Width:      200,
		Height:     200,
		Direction:  Row,
		Justify:    JustifyStart,
		AlignItems: AlignItemStart,
		Wrap:       Wrap,
	}

	mocks := [3]mockHandler{}
	flex.AddChild(&View{Width: 100, Height: 100, Handler: &mocks[0]})
	flex.AddChild(&View{Width: 100, Height: 100, Handler: &mocks[1]})
	flex.AddChild(&View{Width: 100, Height: 100, Handler: &mocks[2]})

	flex.Update()
	flex.Draw(nil)

	// (0,0)
	// ┌───────────────(100,0)───────────┐
	// │box1            │box2            │
	// │                │                │
	// │                │                │
	// │                │                │
	// │                │                │
	// (0,100)──────────┼────────────(200,100)
	// │box3            │                │
	// │                │                │
	// │                │                │
	// │                │                │
	// │                │                │
	// └──────────────(100,200)──────────┘
	// 															 (200,200)

	assert.Equal(t, image.Rect(0, 100, 100, 200), mocks[2].Frame)
}

func TestAbsolutePos(t *testing.T) {
	left, top := 20, 30
	f1 := &View{
		Width:      100,
		Height:     200,
		Left:       left,
		Top:        top,
		Position:   PositionAbsolute,
		Direction:  Row,
		Justify:    JustifyCenter,
		AlignItems: AlignItemCenter,
		Wrap:       Wrap,
	}

	mock := mockHandler{}

	f1.AddChild(&View{Width: 30, Height: 40, Handler: &mock})
	f1.Update()
	f1.Draw(nil)

	//  (0,0)
	//  ┌───────────────────────────────────┐
	//  │                                   │
	//  │                                   │
	//  │         (100,50)                  │
	//  │           ┌───────────────────────┤
	//  │           │ flex                  │
	//  │           │                       │
	//  │           │           item(30x40) │
	//  │           │      ┌─────────┐      │
	//  │           │      │         │      │
	//  │           │      │         │      │
	//  │           │      │  item   │      │
	//  │           │      │         │      │
	//  │           │      │         │      │
	//  │           │      └─────────┘      │
	//  │           │                       │
	//  └───────────┴───────────────────────┘
	//                                  (150,200)

	w, h := 30, 40
	x, y := 100/2-w/2+left, 200/2-h/2+top
	require.Equal(t, image.Rect(x, y, x+w, y+h), mock.Frame)
}

func TestAbsolutePosRightBottom(t *testing.T) {
	mock := mockHandler{}

	f1 := (&View{Width: 100, Height: 100}).addChild(
		&View{Position: PositionAbsolute, Width: 10, Height: 10, Right: Int(40), Bottom: Int(50), Handler: &mock},
	)

	f1.Update()
	f1.Draw(nil)

	assert.Equal(t, image.Rect(50, 40, 60, 50), mock.Frame)
}

func TestAbsolutePosNested(t *testing.T) {
	f1 := &View{
		Width:      150,
		Height:     200,
		Direction:  Row,
		Justify:    JustifyStart,
		AlignItems: AlignItemCenter,
		Wrap:       Wrap,
	}

	f2 := &View{
		Width:      50,
		Height:     150,
		Left:       100,
		Top:        50,
		Position:   PositionAbsolute,
		Direction:  Row,
		Justify:    JustifyCenter,
		AlignItems: AlignItemCenter,
		Wrap:       Wrap,
	}

	f1.AddChild(f2)

	mock := mockHandler{}

	f2.AddChild(&View{Width: 30, Height: 40, Handler: &mock})
	f1.Update()
	f1.Draw(nil)

	//  (0,0)
	//  ┌───────────────────────────────────┐
	//  │                                   │
	//  │                                   │
	//  │         (100,50)                  │
	//  │           ┌───────────────────────┤
	//  │           │ flex                  │
	//  │           │                       │
	//  │           │           item(30x40) │
	//  │           │      ┌─────────┐      │
	//  │           │      │         │      │
	//  │           │      │         │      │
	//  │           │      │  item   │      │
	//  │           │      │         │      │
	//  │           │      │         │      │
	//  │           │      └─────────┘      │
	//  │           │                       │
	//  └───────────┴───────────────────────┘
	//                                  (150,200)

	require.Equal(t, image.Rect(100, 50, 150, 200), f2.frame)

	w, h := 30, 40
	x, y := 100+50/2-w/2, 50+150/2-h/2
	require.Equal(t, image.Rect(x, y, x+w, y+h), mock.Frame)
}

func TestNesting(t *testing.T) {
	parent := &View{
		Width:      300,
		Height:     500,
		Direction:  Column,
		Justify:    JustifyCenter,
		AlignItems: AlignItemCenter,
		Left:       100,
		Top:        50,
		Position:   PositionAbsolute,
	}

	child := &View{
		Width:      100,
		Height:     200,
		Direction:  Column,
		Justify:    JustifyEnd,
		AlignItems: AlignItemEnd,
	}

	parent.AddChild(child)

	item := &mockHandler{}

	child.AddChild(&View{
		Width:   30,
		Height:  40,
		Handler: item,
	})

	parent.Update()
	parent.Draw(nil)

	// 	(0,0)
	// ┌───────────────────────────────────┐
	// │ view                              │
	// │      (100,50)                     │
	// │      ┌────────────────────────────┤
	// │      │flex(300x500)               │
	// │      │                            │
	// │      │                            │
	// │      │     (200,200)              │
	// │      │     ┌─────────────────┐    │
	// │      │     │flex2(100x200)   │    │
	// │      │     │                 │    │
	// │      │     │    ┌────────────┤    │
	// │      │     │    │item(30x40) │    │
	// │      │     │    │            │    │
	// │      │     │    │            │    │
	// │      │     │    │            │    │
	// │      │     │    │            │    │
	// │      │     │    │            │    │
	// │      │     └────┴────────────┘    │
	// │      │                  (300,400) │
	// │      │                            │
	// │      │                            │
	// └──────┴────────────────────────────┘
	//                                 (400,550)
	// expected item Frame:
	// x = 300-30 = 270 to 300
	// y = 400-40 = 360 to 400

	want := image.Rect(270, 360, 300, 400)
	require.Equal(t, want, item.Frame)
}

func TestMargin(t *testing.T) {
	var tests = []struct {
		Flex *View
		View *View
		Want image.Rectangle
	}{
		{
			Flex: &View{
				Width:      100,
				Height:     100,
				Direction:  Row,
				Justify:    JustifyCenter,
				AlignItems: AlignItemCenter,
			},
			View: &View{
				Width:      50,
				Height:     50,
				MarginLeft: 20,
			},
			Want: image.Rect(25+10, 25, 75+10, 75),
		},
		{
			Flex: &View{
				Width:      100,
				Height:     100,
				Direction:  Column,
				Justify:    JustifyCenter,
				AlignItems: AlignItemCenter,
			},
			View: &View{
				Width:     50,
				Height:    50,
				MarginTop: 20,
			},
			Want: image.Rect(25, 25+10, 75, 75+10),
		},
		{
			Flex: &View{
				Width:      100,
				Height:     100,
				Direction:  Row,
				Justify:    JustifyEnd,
				AlignItems: AlignItemStart,
			},
			View: &View{
				Width:       50,
				Height:      50,
				MarginTop:   10,
				MarginRight: 10,
			},
			Want: image.Rect(40, 10, 90, 60),
		},
		{
			Flex: &View{
				Width:      100,
				Height:     100,
				Direction:  Column,
				Justify:    JustifyEnd,
				AlignItems: AlignItemEnd,
			},
			View: &View{
				Width:        50,
				Height:       50,
				MarginRight:  10,
				MarginBottom: 10,
			},
			Want: image.Rect(40, 40, 90, 90),
		},
	}

	for _, tt := range tests {
		mock := &mockHandler{}
		tt.View.Handler = mock
		tt.Flex.AddChild(tt.View)
		tt.Flex.Update()
		tt.Flex.Draw(nil)

		assert.Equal(t, tt.Want, mock.Frame)
	}
}

func TestMarginedItemPosition(t *testing.T) {
	flex := &View{
		Width:      200,
		Height:     200,
		Direction:  Column,
		Justify:    JustifyStart,
		AlignItems: AlignItemCenter,
	}

	mocks := [2]mockHandler{}

	view1 := &View{
		Width:      200,
		Height:     50,
		MarginTop:  10,
		Direction:  Column,
		Justify:    JustifyStart,
		AlignItems: AlignItemCenter,
		Handler:    &mocks[0],
	}
	flex.addChild(view1)

	view2 := &View{
		Width:   200,
		Height:  10,
		Handler: &mocks[1],
	}
	view1.addChild(view2)

	flex.Update()
	flex.Draw(nil)

	require.Equal(t, image.Rect(0, 10, 200, 60), mocks[0].Frame)
	require.Equal(t, image.Rect(0, 10, 200, 20), mocks[1].Frame)
}

func TestMultiMarginedWrapRowItems(t *testing.T) {
	flex := &View{
		Width:        200,
		Height:       200,
		Direction:    Row,
		Justify:      JustifyStart,
		AlignItems:   AlignItemCenter,
		AlignContent: AlignContentCenter,
		Wrap:         Wrap,
	}

	mocks := [4]mockHandler{}
	view := View{
		Width:      85,
		Height:     85,
		MarginTop:  10,
		MarginLeft: 10,
	}

	for i := 0; i < 4; i++ {
		v := view
		v.Handler = &mocks[i]
		flex.AddChild(&v)
	}

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(10, 15, 10+85, 15+85), mocks[0].Frame)
	assert.Equal(t, image.Rect(105, 15, 105+85, 15+85), mocks[1].Frame)
	assert.Equal(t, image.Rect(10, 110, 10+85, 110+85), mocks[2].Frame)
	assert.Equal(t, image.Rect(105, 110, 105+85, 110+85), mocks[3].Frame)
}

func TestRemoveChild(t *testing.T) {
	w, h := 100, 100

	flex := &View{
		Width:      w,
		Height:     h,
		Direction:  Row,
		Justify:    JustifyCenter,
		AlignItems: AlignItemCenter,
	}

	mocks := [2]mockHandler{}
	views := [2]*View{}

	for i := 0; i < 2; i++ {
		views[i] = &View{
			Width:   50,
			Height:  50,
			Handler: &mocks[i],
		}
		flex.AddChild(views[i])
	}

	flex.Update()
	flex.Draw(nil)

	require.Equal(t, mocks[0].Frame, image.Rect(0, 25, 50, 75))
	require.Equal(t, mocks[1].Frame, image.Rect(50, 25, 100, 75))

	flex.RemoveChild(views[0])
	flex.Update()
	flex.Draw(nil)

	require.Equal(t, mocks[1].Frame, image.Rect(25, 25, 75, 75))
}

func TestAutoExpanding(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		Direction:  Row,
		Justify:    JustifyCenter,
		AlignItems: AlignItemStretch,
	}

	mocks := [2]mockHandler{}
	for i := 0; i < 2; i++ {
		v := &View{
			Grow:    1,
			Handler: &mocks[i],
		}
		flex.AddChild(v)
	}

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 500, 1000), mocks[0].Frame)
	assert.Equal(t, image.Rect(500, 0, 1000, 1000), mocks[1].Frame)
}

func TestNestedChildrenGrow(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		Direction:  Row,
		Justify:    JustifyCenter,
		AlignItems: AlignItemStretch,
	}

	child := &View{
		Direction:  Column,
		Justify:    JustifyCenter,
		AlignItems: AlignItemStretch,
		Grow:       1,
	}

	flex.AddChild(child)

	child2 := &View{
		Direction:  Row,
		Justify:    JustifyCenter,
		AlignItems: AlignItemStretch,
		Grow:       1,
	}

	child.AddChild(child2)

	mocks := [2]mockHandler{}
	for i := 0; i < 2; i++ {
		v := &View{
			Grow:    1,
			Handler: &mocks[i],
		}
		child2.AddChild(v)
	}

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 500, 1000), mocks[0].Frame)
	assert.Equal(t, image.Rect(500, 0, 1000, 1000), mocks[1].Frame)
}

func TestNestedChildGrow(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		Direction:  Column,
		AlignItems: AlignItemStretch,
		Justify:    JustifyCenter,
	}

	mock := mockHandler{}

	flex.AddChild(
		(&View{
			Direction:  Column,
			AlignItems: AlignItemStretch,
			Justify:    JustifyCenter,
			Grow:       1,
		}).AddChild(
			&View{
				Direction:  Row,
				AlignItems: AlignItemStretch,
				Justify:    JustifyCenter,
				Grow:       1,
				Handler:    &mock,
			},
		),
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 1000, 1000), mock.Frame)
}

func TestMerginWithChild(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		Direction:  Column,
		AlignItems: AlignItemEnd,
		Justify:    JustifyEnd,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}

	flex.AddChild(
		(&View{
			MarginRight:  50,
			MarginBottom: 100,
			Direction:    Column,
			AlignItems:   AlignItemEnd,
			Justify:      JustifyEnd,
			Handler:      &mock1,
		}).AddChild(
			&View{
				Grow:    1,
				Width:   100,
				Height:  100,
				Handler: &mock2,
			},
		),
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(850, 800, 950, 900), mock1.Frame)
	assert.Equal(t, image.Rect(850, 800, 950, 900), mock2.Frame)
}

func TestStretchAndMargin(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		AlignItems: AlignItemStretch,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}

	flex.AddChild(
		(&View{
			MarginRight:  50,
			MarginBottom: 100,
			Grow:         1,
			Direction:    Column,
			AlignItems:   AlignItemEnd,
			Justify:      JustifyEnd,
			Handler:      &mock1,
		}).AddChild(
			&View{
				Width:   100,
				Height:  100,
				Handler: &mock2,
			},
		),
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 950, 900), mock1.Frame)
	assert.Equal(t, image.Rect(850, 800, 950, 900), mock2.Frame)
}

func TestStretchAndMarginItems(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		AlignItems: AlignItemStretch,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}

	flex.AddChild(
		&View{
			MarginRight: 50,
			Grow:        1,
			Handler:     &mock1,
		},
		&View{
			MarginLeft: 50,
			Grow:       1,
			Handler:    &mock2,
		},
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 450, 1000), mock1.Frame)
	assert.Equal(t, image.Rect(550, 0, 1000, 1000), mock2.Frame)
}

func TestStretchAndMarginItemsMain(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		AlignItems: AlignItemStretch,
		Wrap:       Wrap,
		Direction:  Column,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}

	flex.AddChild(
		&View{
			Width:        1000,
			MarginBottom: 50,
			Grow:         1,
			Handler:      &mock1,
		},
		&View{
			Width:        1000,
			MarginBottom: 50,
			Grow:         1,
			Handler:      &mock2,
		},
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 1000, 450), mock1.Frame)
	assert.Equal(t, image.Rect(0, 500, 1000, 950), mock2.Frame)
}

func TestStretchAndMarginItemsCross(t *testing.T) {
	flex := &View{
		Width:        1000,
		Height:       1000,
		AlignItems:   AlignItemStretch,
		AlignContent: AlignContentStretch,
		Wrap:         Wrap,
		Direction:    Row,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}

	flex.AddChild(
		&View{
			Width:        1000,
			MarginBottom: 50,
			Grow:         1,
			Handler:      &mock1,
		},
		&View{
			Width:        1000,
			MarginBottom: 50,
			Grow:         1,
			Handler:      &mock2,
		},
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 1000, 450), mock1.Frame)
	assert.Equal(t, image.Rect(0, 500, 1000, 950), mock2.Frame)
}

func TestNestedFlex(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		Justify:    JustifyCenter,
		AlignItems: AlignItemCenter,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}
	mock3 := mockHandler{}

	flex.AddChild(
		(&View{
			Width:      800,
			Height:     800,
			Justify:    JustifyCenter,
			AlignItems: AlignItemCenter,
			Handler:    &mock1,
		}).AddChild(
			(&View{
				Width:      100,
				Height:     100,
				Justify:    JustifyCenter,
				AlignItems: AlignItemCenter,
				Handler:    &mock2,
			}).AddChild(
				&View{
					Width:   10,
					Height:  10,
					Handler: &mock3,
				},
			),
		),
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(100, 100, 900, 900), mock1.Frame)
	assert.Equal(t, image.Rect(100+350, 100+350, 100+450, 100+450), mock2.Frame)
	assert.Equal(t, image.Rect(100+350+45, 100+350+45, 100+350+55, 100+350+55), mock3.Frame)
}

func TestAbsoluteViewChildren(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		Justify:    JustifyCenter,
		AlignItems: AlignItemCenter,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}
	mock3 := mockHandler{}

	flex.AddChild(
		(&View{
			Width:   800,
			Height:  800,
			Handler: &mock1,
		}).AddChild(
			(&View{
				Width:    100,
				Height:   100,
				Position: PositionAbsolute,
				Handler:  &mock2,
			}).AddChild(
				&View{
					Width:    10,
					Height:   10,
					Position: PositionAbsolute,
					Handler:  &mock3,
				},
			),
		),
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(100, 100, 900, 900), mock1.Frame)
	assert.Equal(t, image.Rect(100, 100, 200, 200), mock2.Frame)
	assert.Equal(t, image.Rect(100, 100, 110, 110), mock3.Frame)
}

func TestAutoHeightCalculation(t *testing.T) {
	flex := &View{
		Width:      1000,
		Height:     1000,
		Grow:       0,
		Shrink:     0,
		AlignItems: AlignItemStart,
		Justify:    JustifyStart,
		Direction:  Column,
	}

	mock1 := mockHandler{}
	mock2 := mockHandler{}

	firstRow := &View{
		Direction: Column,
		Grow:      0,
		Shrink:    0,
		Width:     100,
		Handler:   &mock1,
	}

	firstRow.AddChild(&View{
		Width:  100,
		Height: 100,
	})

	secondRow := &View{
		Direction: Row,
		Width:     200,
		Height:    200,
		Grow:      0,
		Shrink:    0,
		Handler:   &mock2,
	}

	flex.AddChild(
		firstRow,
		secondRow,
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 0, 100, 100), mock1.Frame)
	assert.Equal(t, image.Rect(0, 100, 200, 300), mock2.Frame)
}

func TestWidthInPctRow(t *testing.T) {
	flex := &View{
		Width:      500,
		Height:     500,
		Direction:  Row,
		Justify:    JustifyEnd,
		AlignItems: AlignItemEnd,
	}

	mock := mockHandler{}

	flex.AddChild(
		&View{
			WidthInPct: 100,
			Height:     100,
			Handler:    &mock,
		},
		&View{
			Width:  50,
			Height: 100,
		},
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 400, 450, 500), mock.Frame)
}

func TestWidthInPctCol(t *testing.T) {
	flex := &View{
		Width:      500,
		Height:     500,
		Direction:  Column,
		Justify:    JustifyEnd,
		AlignItems: AlignItemEnd,
	}

	mock := mockHandler{}

	flex.AddChild(
		&View{
			Width:  50,
			Height: 100,
		},
		&View{
			WidthInPct: 100,
			Height:     100,
			Handler:    &mock,
		},
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(0, 400, 500, 500), mock.Frame)
}

func TestHeightInPctRow(t *testing.T) {
	flex := &View{
		Width:      500,
		Height:     500,
		Direction:  Row,
		Justify:    JustifyEnd,
		AlignItems: AlignItemEnd,
	}

	mock := mockHandler{}

	flex.AddChild(
		&View{
			Width:       100,
			HeightInPct: 100,
			Handler:     &mock,
		},
		&View{
			Width:  50,
			Height: 100,
		},
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(350, 0, 450, 500), mock.Frame)
}

func TestHeightInPctCol(t *testing.T) {
	flex := &View{
		Width:      500,
		Height:     500,
		Direction:  Column,
		Justify:    JustifyEnd,
		AlignItems: AlignItemEnd,
	}

	mock := mockHandler{}

	flex.AddChild(
		&View{
			Width:  50,
			Height: 100,
		},
		&View{
			Width:       100,
			HeightInPct: 100,
			Handler:     &mock,
		},
	)

	flex.Update()
	flex.Draw(nil)

	assert.Equal(t, image.Rect(400, 100, 500, 500), mock.Frame)
}

func TestShrink(t *testing.T) {
	w, h, items := 128, 64, 5
	mock := mockHandler{}

	root := &View{
		Direction:  Row,
		AlignItems: AlignItemCenter,
	}

	palette := &View{
		Width:     w,
		Shrink:    1,
		Direction: Column,
		Justify:   JustifyCenter,
		Handler:   &mock,
	}
	palette.AddTo(root)

	for i := 0; i < items; i++ {
		bar := &View{
			Width:  w,
			Height: h,
		}
		bar.AddTo(palette)
	}

	root.UpdateWithSize(1000, 1000)
	root.Draw(nil)

	assert.Equal(t, image.Pt(w, h*items), mock.Frame.Size())
}

func TestResizeShrinkStretch(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
	}{
		{name: "row", direction: Row},
		{name: "column", direction: Column},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &View{Direction: tt.direction}
			child := &View{Grow: 1, Shrink: 1}
			root.AddChild(child)

			root.UpdateWithSize(800, 600)
			require.Equal(t, image.Rect(0, 0, 800, 600), child.Frame())

			root.UpdateWithSize(1000, 800)
			require.Equal(t, image.Rect(0, 0, 1000, 800), child.Frame())

			root.UpdateWithSize(400, 300)
			require.Equal(t, image.Rect(0, 0, 400, 300), child.Frame())

			root.UpdateWithSize(800, 600)
			require.Equal(t, image.Rect(0, 0, 800, 600), child.Frame())
		})
	}
}

func TestShrinkFixedMainSize(t *testing.T) {
	root := &View{Direction: Column}
	child := &View{Height: 200, Shrink: 1}
	root.AddChild(child)

	root.UpdateWithSize(100, 100)

	require.Equal(t, image.Rect(0, 0, 100, 100), child.Frame())
}

func TestShrinkStopsAtZero(t *testing.T) {
	tests := []struct {
		name  string
		width int
		items []*View
		want  []image.Rectangle
	}{
		{
			name:  "remaining overflow goes to other items",
			width: 50,
			items: []*View{
				{Width: 100, Shrink: 1},
				{Width: 20, Shrink: 9},
			},
			want: []image.Rectangle{
				image.Rect(0, 0, 50, 10),
				image.Rect(50, 0, 50, 10),
			},
		},
		{
			name:  "fixed items overflow the container",
			width: 100,
			items: []*View{
				{Width: 80},
				{Width: 40, Shrink: 1},
				{Width: 30},
			},
			want: []image.Rectangle{
				image.Rect(0, 0, 80, 10),
				image.Rect(80, 0, 80, 10),
				image.Rect(80, 0, 110, 10),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &View{Width: tt.width, Height: 10}
			root.AddChild(tt.items...)

			root.Update()

			for i, item := range tt.items {
				assert.Equal(t, tt.want[i], item.Frame())
			}
		})
	}
}

func TestShrinkZeroSizeItem(t *testing.T) {
	root := &View{Width: 120, Height: 10}
	left := &View{Width: 80}
	spacer := &View{Grow: 1, Shrink: 1}
	right := &View{Width: 40}
	root.AddChild(left, spacer, right)

	root.Update()

	require.Equal(t, image.Rect(0, 0, 80, 10), left.Frame())
	require.Equal(t, image.Rect(80, 0, 80, 10), spacer.Frame())
	require.Equal(t, image.Rect(80, 0, 120, 10), right.Frame())
}

func TestJustifySpaceDistribution(t *testing.T) {
	tests := []struct {
		name    string
		justify Justify
		width   int
		want    []image.Rectangle
	}{
		{
			name:    "space-between with free space",
			justify: JustifySpaceBetween,
			width:   210,
			want: []image.Rectangle{
				image.Rect(0, 0, 80, 10),
				image.Rect(110, 0, 150, 10),
				image.Rect(180, 0, 210, 10),
			},
		},
		{
			name:    "space-around with free space",
			justify: JustifySpaceAround,
			width:   210,
			want: []image.Rectangle{
				image.Rect(10, 0, 90, 10),
				image.Rect(110, 0, 150, 10),
				image.Rect(170, 0, 200, 10),
			},
		},
		{
			name:    "space-between with overflow",
			justify: JustifySpaceBetween,
			width:   100,
			want: []image.Rectangle{
				image.Rect(0, 0, 80, 10),
				image.Rect(80, 0, 80, 10),
				image.Rect(80, 0, 110, 10),
			},
		},
		{
			name:    "space-around with overflow",
			justify: JustifySpaceAround,
			width:   100,
			want: []image.Rectangle{
				image.Rect(0, 0, 80, 10),
				image.Rect(80, 0, 80, 10),
				image.Rect(80, 0, 110, 10),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &View{Width: tt.width, Height: 10, Justify: tt.justify}
			items := []*View{
				{Width: 80},
				{Width: 40, Shrink: 1},
				{Width: 30},
			}
			root.AddChild(items...)

			root.Update()

			for i, item := range items {
				assert.Equal(t, tt.want[i], item.Frame())
			}
		})
	}
}

func TestResizeShrinkNestedGrow(t *testing.T) {
	root := &View{Direction: Column}
	children := make([]*View, 3)
	for i, grow := range []float64{1, 2, 3} {
		children[i] = &View{Grow: grow}
		root.AddChild(children[i])
	}
	innerChildren := make([]*View, 3)
	for i, grow := range []float64{1, 2, 3} {
		innerChildren[i] = &View{Grow: grow}
		children[2].AddChild(innerChildren[i])
	}

	root.UpdateWithSize(800, 600)
	require.Equal(t, image.Rect(0, 0, 800, 100), children[0].Frame())
	require.Equal(t, image.Rect(0, 100, 800, 300), children[1].Frame())
	require.Equal(t, image.Rect(0, 300, 800, 600), children[2].Frame())

	root.UpdateWithSize(1000, 800)
	require.Equal(t, image.Rect(0, 0, 1000, 133), children[0].Frame())
	require.Equal(t, image.Rect(0, 133, 1000, 400), children[1].Frame())
	require.Equal(t, image.Rect(0, 400, 1000, 800), children[2].Frame())

	root.UpdateWithSize(400, 300)
	require.Equal(t, image.Rect(0, 0, 400, 50), children[0].Frame())
	require.Equal(t, image.Rect(0, 50, 400, 150), children[1].Frame())
	require.Equal(t, image.Rect(0, 150, 400, 300), children[2].Frame())
	require.Equal(t, image.Rect(0, 150, 67, 300), innerChildren[0].Frame())
	require.Equal(t, image.Rect(67, 150, 200, 300), innerChildren[1].Frame())
	require.Equal(t, image.Rect(200, 150, 400, 300), innerChildren[2].Frame())
}

func TestResizeShrinkNestedSameDirection(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
	}{
		{name: "row", direction: Row},
		{name: "column", direction: Column},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &View{Direction: tt.direction}
			child := &View{Direction: tt.direction, Grow: 1}
			grand := &View{Grow: 1}
			child.AddChild(grand)
			root.AddChild(child)

			root.UpdateWithSize(800, 600)
			require.Equal(t, image.Rect(0, 0, 800, 600), child.Frame())
			require.Equal(t, image.Rect(0, 0, 800, 600), grand.Frame())

			root.UpdateWithSize(1000, 800)
			require.Equal(t, image.Rect(0, 0, 1000, 800), child.Frame())

			root.UpdateWithSize(400, 300)
			require.Equal(t, image.Rect(0, 0, 400, 300), child.Frame())
			require.Equal(t, image.Rect(0, 0, 400, 300), grand.Frame())
		})
	}
}

func TestMarginsInIntrinsicSize(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		wantW     int
		wantH     int
	}{
		{
			name:      "row",
			direction: Row,
			wantW:     140,
			wantH:     40,
		},
		{
			name:      "column",
			direction: Column,
			wantW:     70,
			wantH:     80,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flex := &View{Direction: tt.direction}
			for i := 0; i < 2; i++ {
				flex.AddChild(&View{
					Width:        50,
					Height:       20,
					MarginTop:    10,
					MarginRight:  10,
					MarginBottom: 10,
					MarginLeft:   10,
				})
			}

			flex.Update()

			require.Equal(t, tt.wantW, flex.calculatedWidth)
			require.Equal(t, tt.wantH, flex.calculatedHeight)
		})
	}
}

func TestMarginsIncludedInParentSize(t *testing.T) {
	root := &View{Width: 480, Height: 480, Direction: Column}
	group := &View{}
	for i := 0; i < 4; i++ {
		group.AddChild(&View{
			Width:        50,
			Height:       20,
			MarginTop:    10,
			MarginRight:  10,
			MarginBottom: 10,
			MarginLeft:   10,
		})
	}
	below := &View{}
	root.AddChild(group, below)

	root.Update()

	require.Equal(t, 280, group.calculatedWidth)
	require.Equal(t, 40, group.calculatedHeight)
	require.Equal(t, 40, group.Frame().Dy())
	require.Equal(t, 40, below.Frame().Min.Y)
}

func TestWrapAfterZeroSizeItem(t *testing.T) {
	root := &View{Width: 100, Height: 20, Wrap: Wrap}
	empty := &View{Height: 10}
	wide := &View{Width: 120, Height: 10}
	root.AddChild(empty, wide)

	root.Update()

	assert.Equal(t, image.Rect(0, 0, 0, 10), empty.Frame())
	assert.Equal(t, image.Rect(0, 10, 120, 20), wide.Frame())
}

// A nested container is measured before its width is known. A zero-size item
// must not add a line to the measured height when everything fits in one line.
func TestZeroSizeItemKeepsNestedWrapHeight(t *testing.T) {
	root := &View{Width: 100, Height: 100, Direction: Column}
	row := &View{Wrap: Wrap}
	row.AddChild(&View{Height: 10}, &View{Width: 10, Height: 10})
	below := &View{Width: 10, Height: 10}
	root.AddChild(row, below)

	root.Update()

	assert.Equal(t, image.Rect(0, 0, 100, 10), row.Frame())
	assert.Equal(t, image.Rect(0, 10, 10, 20), below.Frame())
}

func wrapView(count, size int) *View {
	v := &View{Wrap: Wrap}
	for range count {
		v.AddChild(&View{Width: size, Height: 10})
	}
	return v
}

func growing(v *View) *View {
	v.Grow = 1
	return v
}

func TestNestedWrapSize(t *testing.T) {
	tests := []struct {
		name      string
		align     AlignItem
		row       *View
		wantRow   image.Rectangle
		wantBelow image.Rectangle
	}{
		{
			name:      "one line",
			row:       wrapView(2, 10),
			wantRow:   image.Rect(0, 0, 100, 10),
			wantBelow: image.Rect(0, 10, 10, 20),
		},
		{
			name:      "several lines",
			row:       wrapView(4, 30),
			wantRow:   image.Rect(0, 0, 100, 20),
			wantBelow: image.Rect(0, 20, 10, 30),
		},
		{
			name:      "one line not stretched",
			align:     AlignItemStart,
			row:       wrapView(2, 10),
			wantRow:   image.Rect(0, 0, 20, 10),
			wantBelow: image.Rect(0, 10, 10, 20),
		},
		{
			name:      "several lines not stretched",
			align:     AlignItemStart,
			row:       wrapView(4, 30),
			wantRow:   image.Rect(0, 0, 100, 20),
			wantBelow: image.Rect(0, 20, 10, 30),
		},
		{
			name:      "fixed height not stretched",
			align:     AlignItemStart,
			row:       (&View{Wrap: Wrap, Height: 40}).AddChild(&View{Width: 10, Height: 10}, &View{Width: 30, Height: 10}),
			wantRow:   image.Rect(0, 0, 40, 40),
			wantBelow: image.Rect(0, 40, 10, 50),
		},
		{
			name:  "item margins not stretched",
			align: AlignItemStart,
			row: (&View{Wrap: Wrap}).AddChild(
				&View{Width: 10, Height: 10, MarginRight: 5},
				&View{Width: 10, Height: 10, MarginRight: 5},
			),
			wantRow:   image.Rect(0, 0, 30, 10),
			wantBelow: image.Rect(0, 10, 10, 20),
		},
		{
			// The growing row is 60px wide, which is enough for three items.
			name: "growing inside a fixed width",
			row: (&View{Direction: Column, Width: 100}).AddChild(
				(&View{}).AddChild(growing(wrapView(4, 20)), growing(&View{})),
			),
			wantRow:   image.Rect(0, 0, 100, 20),
			wantBelow: image.Rect(0, 20, 10, 30),
		},
		{
			name:      "inside another container",
			row:       (&View{Direction: Column}).AddChild(wrapView(4, 30)),
			wantRow:   image.Rect(0, 0, 100, 20),
			wantBelow: image.Rect(0, 20, 10, 30),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &View{Width: 100, Height: 100, Direction: Column, AlignItems: tt.align}
			below := &View{Width: 10, Height: 10}
			root.AddChild(tt.row, below)

			root.Update()

			assert.Equal(t, tt.wantRow, tt.row.Frame())
			assert.Equal(t, tt.wantBelow, below.Frame())
		})
	}
}

func TestNestedWrapColumnSize(t *testing.T) {
	root := &View{Width: 100, Height: 100}
	column := &View{Direction: Column, Wrap: Wrap}
	for range 4 {
		column.AddChild(&View{Width: 10, Height: 30})
	}
	right := &View{Width: 10, Height: 10}
	root.AddChild(column, right)

	root.Update()

	assert.Equal(t, image.Rect(0, 0, 20, 100), column.Frame())
	assert.Equal(t, image.Rect(20, 0, 30, 10), right.Frame())
}

func TestNestedWrapResize(t *testing.T) {
	root := &View{Direction: Column}
	row := wrapView(6, 30)
	root.AddChild(row)

	for _, tt := range []struct{ width, wantHeight int }{
		{width: 100, wantHeight: 20},
		{width: 40, wantHeight: 60},
		{width: 200, wantHeight: 10},
	} {
		root.UpdateWithSize(tt.width, 100)
		assert.Equal(t, image.Rect(0, 0, tt.width, tt.wantHeight), row.Frame())
	}
}

func TestNestedWrapGrowKeepsSize(t *testing.T) {
	root := &View{Width: 500, Height: 100}
	grid := growing(wrapView(20, 40))
	root.AddChild(grid, &View{Grow: 1})

	for range 3 {
		root.Layout()
		root.Update()
		assert.Equal(t, image.Rect(0, 0, 270, 100), grid.Frame())
	}
}

// Both items are 50.5px wide, so one covers 51px and the other 50px after
// rounding. The content is 51px wide and needs two lines in the narrow one.
func TestNestedWrapUsesRoundedWidth(t *testing.T) {
	for _, tt := range []struct {
		direction Direction
		want      image.Rectangle
	}{
		{direction: Row, want: image.Rect(51, 0, 101, 20)},
		{direction: RowReverse, want: image.Rect(0, 0, 51, 10)},
	} {
		t.Run(tt.direction.String(), func(t *testing.T) {
			root := &View{Width: 101, Height: 100, Direction: tt.direction, AlignItems: AlignItemStart}
			row := &View{Wrap: Wrap, Grow: 1}
			row.AddChild(&View{Width: 25, Height: 10}, &View{Width: 26, Height: 10})
			root.AddChild(&View{Width: 26, Grow: 1}, row)

			root.Update()

			assert.Equal(t, tt.want, row.Frame())
		})
	}
}

// Content that wraps along both axes must be measured once per level. Twice
// would double the work with every level, and this test would not finish.
func TestNestedWrapDeepTree(t *testing.T) {
	inner := (&View{Direction: Column, Wrap: Wrap}).AddChild(wrapView(2, 10))
	tree := inner
	for i := range 40 {
		tree = (&View{Direction: Direction(i % 2)}).AddChild(tree)
	}
	root := &View{Width: 100, Height: 100}
	root.AddChild(tree)

	root.Update()

	assert.False(t, inner.Frame().Empty())
}

func TestMarginsInWrappedLineCrossSize(t *testing.T) {
	flex := &View{
		Width:     120,
		Direction: Row,
		Wrap:      Wrap,
	}
	flex.AddChild(&View{Width: 60, Height: 60})
	flex.AddChild(&View{
		Width:        50,
		Height:       50,
		MarginTop:    20,
		MarginBottom: 20,
	})
	flex.AddChild(&View{Width: 60, Height: 30})

	flex.Update()

	require.Equal(t, 120, flex.calculatedHeight)
}

func TestReverseDirections(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		first     image.Rectangle
		second    image.Rectangle
	}{
		{
			name:      "row-reverse",
			direction: RowReverse,
			first:     image.Rect(50, 0, 100, 50),
			second:    image.Rect(0, 0, 50, 50),
		},
		{
			name:      "column-reverse",
			direction: ColumnReverse,
			first:     image.Rect(0, 50, 50, 100),
			second:    image.Rect(0, 0, 50, 50),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flex := &View{
				Width:      100,
				Height:     100,
				Direction:  tt.direction,
				Justify:    JustifyStart,
				AlignItems: AlignItemStart,
			}

			mocks := [2]mockHandler{}
			flex.AddChild(&View{Width: 50, Height: 50, Handler: &mocks[0]})
			flex.AddChild(&View{Width: 50, Height: 50, Handler: &mocks[1]})

			flex.Update()
			flex.Draw(nil)

			assert.Equal(t, tt.first, mocks[0].Frame)
			assert.Equal(t, tt.second, mocks[1].Frame)
		})
	}
}

func TestReverseJustify(t *testing.T) {
	flex := &View{
		Width:      200,
		Height:     100,
		Direction:  RowReverse,
		Justify:    JustifyEnd,
		AlignItems: AlignItemStart,
	}

	mocks := [2]mockHandler{}
	flex.AddChild(&View{Width: 50, Height: 50, Handler: &mocks[0]})
	flex.AddChild(&View{Width: 50, Height: 50, Handler: &mocks[1]})

	flex.Update()
	flex.Draw(nil)

	// justify-content: flex-end packs the items against the main-end (left) edge.
	assert.Equal(t, image.Rect(50, 0, 100, 50), mocks[0].Frame)
	assert.Equal(t, image.Rect(0, 0, 50, 50), mocks[1].Frame)
}

func TestReverseJustifyOverflow(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		justify   Justify
		want      []image.Rectangle
	}{
		{
			name:      "row-reverse space-between",
			direction: RowReverse,
			justify:   JustifySpaceBetween,
			want: []image.Rectangle{
				image.Rect(20, 0, 100, 10),
				image.Rect(-10, 0, 20, 10),
			},
		},
		{
			name:      "row-reverse space-around",
			direction: RowReverse,
			justify:   JustifySpaceAround,
			want: []image.Rectangle{
				image.Rect(30, 0, 110, 10),
				image.Rect(0, 0, 30, 10),
			},
		},
		{
			name:      "column-reverse space-between",
			direction: ColumnReverse,
			justify:   JustifySpaceBetween,
			want: []image.Rectangle{
				image.Rect(0, 20, 10, 100),
				image.Rect(0, -10, 10, 20),
			},
		},
		{
			name:      "column-reverse space-around",
			direction: ColumnReverse,
			justify:   JustifySpaceAround,
			want: []image.Rectangle{
				image.Rect(0, 30, 10, 110),
				image.Rect(0, 0, 10, 30),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := &View{Width: 100, Height: 10, Direction: tt.direction, Justify: tt.justify}
			items := []*View{{Width: 80}, {Width: 30}}
			if tt.direction == ColumnReverse {
				root.Width, root.Height = 10, 100
				items = []*View{{Height: 80}, {Height: 30}}
			}
			root.AddChild(items...)

			root.Update()

			for i, item := range items {
				assert.Equal(t, tt.want[i], item.Frame())
			}
		})
	}
}

func TestReverseSpaceAroundFreeSpace(t *testing.T) {
	root := &View{Width: 200, Height: 10, Direction: RowReverse, Justify: JustifySpaceAround}
	first, second := &View{Width: 50}, &View{Width: 50}
	root.AddChild(first, second)

	root.Update()

	assert.Equal(t, image.Rect(125, 0, 175, 10), first.Frame())
	assert.Equal(t, image.Rect(25, 0, 75, 10), second.Frame())
}

func TestReverseMargins(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		width     int
		height    int
		margin    func(v *View)
		first     image.Rectangle
		second    image.Rectangle
	}{
		{
			name:      "row-reverse",
			direction: RowReverse,
			width:     200,
			height:    100,
			margin: func(v *View) {
				v.MarginLeft = 10
				v.MarginRight = 20
			},
			first:  image.Rect(130, 0, 180, 50),
			second: image.Rect(50, 0, 100, 50),
		},
		{
			name:      "column-reverse",
			direction: ColumnReverse,
			width:     100,
			height:    200,
			margin: func(v *View) {
				v.MarginTop = 10
				v.MarginBottom = 20
			},
			first:  image.Rect(0, 130, 50, 180),
			second: image.Rect(0, 50, 50, 100),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flex := &View{
				Width:      tt.width,
				Height:     tt.height,
				Direction:  tt.direction,
				Justify:    JustifyStart,
				AlignItems: AlignItemStart,
			}

			mocks := [2]mockHandler{}
			for i := range mocks {
				v := &View{Width: 50, Height: 50, Handler: &mocks[i]}
				tt.margin(v)
				flex.AddChild(v)
			}

			flex.Update()
			flex.Draw(nil)

			// The trailing margin of each item on the main axis faces main-start.
			assert.Equal(t, tt.first, mocks[0].Frame)
			assert.Equal(t, tt.second, mocks[1].Frame)
		})
	}
}

func TestReverseSizeInPct(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		want      image.Rectangle
	}{
		{
			name:      "row-reverse",
			direction: RowReverse,
			want:      image.Rect(50, 0, 500, 500),
		},
		{
			name:      "column-reverse",
			direction: ColumnReverse,
			want:      image.Rect(0, 50, 500, 500),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flex := &View{
				Width:      500,
				Height:     500,
				Direction:  tt.direction,
				Justify:    JustifyStart,
				AlignItems: AlignItemStart,
			}

			mock := mockHandler{}
			flex.AddChild(
				&View{WidthInPct: 100, HeightInPct: 100, Handler: &mock},
				&View{Width: 50, Height: 50},
			)

			flex.Update()
			flex.Draw(nil)

			// Only the main size is limited to the space left by the sibling.
			assert.Equal(t, tt.want, mock.Frame)
		})
	}
}

func TestReverseAdjacentItemsShareEdge(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		mainAxis  func(p image.Point) int
	}{
		{
			name:      "row-reverse",
			direction: RowReverse,
			mainAxis:  func(p image.Point) int { return p.X },
		},
		{
			name:      "column-reverse",
			direction: ColumnReverse,
			mainAxis:  func(p image.Point) int { return p.Y },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// These sizes put the edge between the last two items on a half pixel.
			flex := &View{Width: 22, Height: 22, Direction: tt.direction}

			mocks := [3]mockHandler{}
			for i, grow := range []float64{5, 4, 3} {
				flex.AddChild(&View{Grow: grow, Handler: &mocks[i]})
			}

			flex.Update()
			flex.Draw(nil)

			assert.Equal(t, tt.mainAxis(mocks[0].Frame.Min), tt.mainAxis(mocks[1].Frame.Max))
			assert.Equal(t, tt.mainAxis(mocks[1].Frame.Min), tt.mainAxis(mocks[2].Frame.Max))
		})
	}
}

func TestReverseAutoSizedContainer(t *testing.T) {
	tests := []struct {
		name      string
		direction Direction
		first     image.Rectangle
		second    image.Rectangle
	}{
		{
			name:      "row-reverse",
			direction: RowReverse,
			first:     image.Rect(30, 0, 60, 20),
			second:    image.Rect(0, 0, 30, 20),
		},
		{
			name:      "column-reverse",
			direction: ColumnReverse,
			first:     image.Rect(0, 20, 30, 40),
			second:    image.Rect(0, 0, 30, 20),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mocks := [2]mockHandler{}
			first := &View{Width: 30, Height: 20, Handler: &mocks[0]}
			// The second item has no cross size, so it stretches to the first.
			second := &View{Width: 30, Handler: &mocks[1]}
			if tt.direction == ColumnReverse {
				second = &View{Height: 20, Handler: &mocks[1]}
			}

			root := &View{Width: 200, Height: 200, AlignItems: AlignItemStart}
			root.AddChild((&View{Direction: tt.direction}).AddChild(first, second))

			root.Update()
			root.Draw(nil)

			assert.Equal(t, tt.first, mocks[0].Frame)
			assert.Equal(t, tt.second, mocks[1].Frame)
		})
	}
}

func flexItemBounds(parent *View, child *View) image.Rectangle {
	mock := &mockHandler{}
	child.Handler = mock

	parent.AddChild(child)
	parent.Update()
	parent.Draw(nil)

	return mock.Frame
}
