// Referenced code: https://github.com/golang/exp/blob/master/shiny/widget/flex/flex.go
package furex

import (
	"fmt"
	"image"
	"math"
)

// Direction is the direction in which flex items are laid out
type Direction uint8

const (
	Row Direction = iota
	Column
	RowReverse
	ColumnReverse
)

func (d Direction) String() string {
	switch d {
	case Row:
		return "row"
	case Column:
		return "column"
	case RowReverse:
		return "row-reverse"
	case ColumnReverse:
		return "column-reverse"
	default:
		return fmt.Sprintf("unknown direction: %d", d)
	}
}

// isRow reports whether the main axis is horizontal.
func (d Direction) isRow() bool {
	return d == Row || d == RowReverse
}

// isReverse reports whether the main-start and main-end sides are swapped.
func (d Direction) isReverse() bool {
	return d == RowReverse || d == ColumnReverse
}

// Justify aligns items along the main axis.
type Justify uint8

const (
	JustifyStart        Justify = iota // pack to start of line
	JustifyEnd                         // pack to end of line
	JustifyCenter                      // pack to center of line
	JustifySpaceBetween                // even spacing
	JustifySpaceAround                 // even spacing, half-size on each end
)

func (f Justify) String() string {
	switch f {
	case JustifyStart:
		return "flex-start"
	case JustifyEnd:
		return "flex-end"
	case JustifyCenter:
		return "center"
	case JustifySpaceBetween:
		return "space-between"
	case JustifySpaceAround:
		return "space-around"
	default:
		return fmt.Sprintf("unknown justify: %d", f)
	}
}

// FlexAlign represents align of flex children
type FlexAlign int

const (
	FlexCenter FlexAlign = iota
	FlexStart
	FlexEnd
	FlexSpaceBetween
)

func (f FlexAlign) String() string {
	switch f {
	case FlexCenter:
		return "center"
	case FlexStart:
		return "flex-start"
	case FlexEnd:
		return "flex-end"
	case FlexSpaceBetween:
		return "space-between"
	default:
		return fmt.Sprintf("unknown flex-align: %d", f)
	}
}

// AlignItem aligns items along the cross axis.
type AlignItem uint8

const (
	AlignItemStretch AlignItem = iota
	AlignItemStart
	AlignItemEnd
	AlignItemCenter
)

func (f AlignItem) String() string {
	switch f {
	case AlignItemStretch:
		return "stretch"
	case AlignItemStart:
		return "flex-start"
	case AlignItemEnd:
		return "flex-end"
	case AlignItemCenter:
		return "center"
	default:
		return fmt.Sprintf("unknown align-item: %d", f)
	}
}

// FlexWrap controls whether the container is single- or multi-line,
// and the direction in which the lines are laid out.
type FlexWrap uint8

const (
	NoWrap FlexWrap = iota
	Wrap
	WrapReverse
)

func (f FlexWrap) String() string {
	switch f {
	case NoWrap:
		return "nowrap"
	case Wrap:
		return "wrap"
	case WrapReverse:
		return "wrap-reverse"
	default:
		return fmt.Sprintf("unknown flex-wrap: %d", f)
	}
}

// AlignContent is the 'align-content' property.
// It aligns container lines when there is extra space on the cross-axis.
type AlignContent uint8

const (
	AlignContentStart AlignContent = iota
	AlignContentEnd
	AlignContentCenter
	AlignContentSpaceBetween
	AlignContentSpaceAround
	AlignContentStretch
)

func (f AlignContent) String() string {
	switch f {
	case AlignContentStart:
		return "start"
	case AlignContentEnd:
		return "end"
	case AlignContentCenter:
		return "center"
	case AlignContentSpaceBetween:
		return "space-between"
	case AlignContentSpaceAround:
		return "space-around"
	case AlignContentStretch:
		return "stretch"
	}
	return fmt.Sprintf("unknown align-content: %d", f)
}

// Position is the 'position' property
type Position uint8

const (
	PositionStatic Position = iota
	PositionAbsolute
)

func (p Position) String() string {
	switch p {
	case PositionStatic:
		return "static"
	case PositionAbsolute:
		return "absolute"
	}
	return fmt.Sprintf("unknown position: %d", p)
}

// Display is the 'display' property
type Display uint8

const (
	DisplayFlex Display = iota
	DisplayNone
)

func (d Display) String() string {
	switch d {
	case DisplayFlex:
		return "flex"
	case DisplayNone:
		return "none"
	}
	return fmt.Sprintf("unknown display: %d", d)
}

type flexEmbed struct {
	*View
}

// layout is the main routine that implements a subset of flexbox layout
// https://www.w3.org/TR/css-flexbox-1/#layout-algorithm
func (f *flexEmbed) layout(width, height int, container *containerEmbed) {
	// 9.2. Line Length Determination
	// Determine the available main and cross space for the flex items.
	containerMainSize := float64(f.mainSize(width, height))
	containerCrossSize := float64(f.crossSize(width, height))

	// Determine the flex base size and hypothetical main size of each item:
	var children []element
	for _, c := range container.children {
		if c.item.Display == DisplayNone {
			continue
		}
		if c.item.Position == PositionAbsolute {
			x := container.frame.Min.X
			if c.item.Left != 0 {
				x = container.frame.Min.X + c.item.Left
			} else if c.item.Right != nil {
				x = container.frame.Max.X - *c.item.Right - c.item.Width
			}
			y := container.frame.Min.Y
			if c.item.Top != 0 {
				y = container.frame.Min.Y + c.item.Top
			} else if c.item.Bottom != nil {
				y = container.frame.Max.Y - *c.item.Bottom - c.item.Height
			}
			c.bounds = image.Rect(x, y, x+c.item.Width, y+c.item.Height)
			c.item.frame = c.bounds
			c.absolute = true
			continue
		}
		c.absolute = false
		children = append(children, element{
			widthInPct:   c.item.WidthInPct,
			heightInPct:  c.item.HeightInPct,
			flexBaseSize: float64(f.flexBaseSize(c)),
			node:         c,
		})
	}

	// Depending on the flex container direction, apply calculation for width and height in percent.
	switch f.Direction {
	case Row, RowReverse:
		// Calculate the remaining width after taking out the fixed width items.
		remFree := width
		for _, c := range children {
			remFree -= (c.node.item.Width + c.node.item.MarginLeft + c.node.item.MarginRight)
		}
		// If there is remaining space, distribute it among the flexible items.
		if remFree > 0 {
			for i, c := range children {
				if c.widthInPct > 0 {
					v := float64(width) * c.widthInPct / 100.
					children[i].node.item.calculatedWidth = int(math.Min(v, float64(remFree)))
					children[i].flexBaseSize = float64(f.flexBaseSize(children[i].node))
				}
			}
		}
		// If the container is a row, calculate the height of each item.
		for _, c := range children {
			if c.heightInPct > 0 {
				// Calculate the new width based on the item's width percentage.
				c.node.item.calculatedHeight = int(float64(height) * c.node.item.HeightInPct / 100)
			}
		}
	case Column, ColumnReverse:
		// Calculate the remaining height after taking out the fixed width items.
		remFree := height
		for _, c := range children {
			remFree -= (c.node.item.Height + c.node.item.MarginTop + c.node.item.MarginBottom)
		}
		// If there is remaining space, distribute it among the flexible items.
		if remFree > 0 {
			for i, c := range children {
				if c.heightInPct > 0 {
					v := float64(height) * c.heightInPct / 100.
					children[i].node.item.calculatedHeight = int(math.Min(v, float64(remFree)))
					children[i].flexBaseSize = float64(f.flexBaseSize(children[i].node))
				}
			}
		}
		// If the container is a column, calculate the width of each item.
		for _, c := range children {
			if c.widthInPct > 0 {
				// Calculate the new width based on the item's width percentage.
				c.node.item.calculatedWidth = int(float64(width) * c.node.item.WidthInPct / 100)
			}
		}
	default:
		panic(fmt.Sprint("flex: bad direction ", f.Direction))
	}

	// The main size of an item that wraps along the cross axis depends on its
	// cross size.
	for i, c := range children {
		if f.needsMeasure(c.node.item, !f.Direction.isRow(), containerCrossSize) {
			f.measureMainSize(c.node, int(containerCrossSize))
			children[i].flexBaseSize = float64(f.flexBaseSize(c.node))
		}
	}

	// §9.3. Main Size Determination
	// Collect flex items into flex lines
	var lines []flexLine
	if f.Wrap == NoWrap {
		// Single line
		line := flexLine{child: make([]*element, len(children))}
		for i := range children {
			child := &children[i]
			child.mainMargin = f.mainMargin(child.node)
			line.child[i] = child
			line.mainSize += child.flexBaseSize +
				(child.mainMargin[0] + child.mainMargin[1])
		}
		lines = []flexLine{line}
	} else {
		// Multi line
		var line flexLine
		for i := range children {
			child := &children[i]
			child.mainMargin = f.mainMargin(child.node)

			// hypotheticalMainSize = flexBaseSize + main margin
			hypotheticalMainSize := child.flexBaseSize +
				(child.mainMargin[0] + child.mainMargin[1])

			if len(line.child) > 0 && line.mainSize+hypotheticalMainSize > containerMainSize {
				lines = append(lines, line)
				line = flexLine{}
			}
			line.child = append(line.child, child)
			line.mainSize += hypotheticalMainSize
		}

		if len(line.child) > 0 || len(children) == 0 {
			lines = append(lines, line)
		}
	}

	// §9.3.6 resolve flexible lengths (details in section §9.7)
	for l := range lines {
		line := &lines[l]

		grow := line.mainSize < containerMainSize // §9.7.1

		// §9.7.2 freeze inflexible children.
		for _, child := range line.child {
			mainSize := float64(f.mainSize(child.node.item.width(), child.node.item.height()))
			if grow {
				if child.node.item.Grow == 0 {
					child.frozen = true
					child.mainSize = mainSize
				}
			} else {
				if child.node.item.Shrink == 0 {
					child.frozen = true
					child.mainSize = mainSize
				}
			}
		}

		// §9.7.3 calculate initial free space
		freeSpace := float64(f.mainSize(width, height))
		for _, child := range line.child {
			freeSpace -= (float64(f.flexBaseSize(child.node)) +
				(child.mainMargin[0] + child.mainMargin[1]))
		}

		// §9.7.4 flex loop
		for {
			// Check for flexible items.
			allFrozen := true
			for _, child := range line.child {
				if !child.frozen {
					allFrozen = false
					break
				}
			}
			if allFrozen {
				break
			}

			// Calculate remaining free space.
			remFreeSpace := float64(f.mainSize(width, height))
			unfrozenFlexFactor := 0.0
			for _, child := range line.child {
				mainMargin := child.mainMargin[0] + child.mainMargin[1]
				if child.frozen {
					remFreeSpace -= (child.mainSize + mainMargin)
				} else {
					remFreeSpace -= (float64(f.mainSize(child.node.item.width(), child.node.item.height())) + mainMargin)
					if grow {
						unfrozenFlexFactor += child.node.item.Grow
					} else {
						unfrozenFlexFactor += child.node.item.Shrink
					}
				}
			}

			if unfrozenFlexFactor < 1 {
				p := freeSpace * unfrozenFlexFactor
				if math.Abs(p) < math.Abs(remFreeSpace) {
					remFreeSpace = p
				}
			}

			// Distribute free space proportional to flex factors.
			if grow {
				for _, child := range line.child {
					if child.frozen {
						continue
					}
					r := child.node.item.Grow / unfrozenFlexFactor
					child.mainSize = float64(f.mainSize(
						child.node.item.width(), child.node.item.height(),
					)) + r*remFreeSpace
				}
			} else {
				sumScaledShrinkFactor := 0.0
				for _, child := range line.child {
					if child.frozen {
						continue
					}
					scaledShrinkFactor := float64(f.mainSize(
						child.node.item.width(), child.node.item.height(),
					)) * child.node.item.Shrink
					sumScaledShrinkFactor += scaledShrinkFactor
				}
				for _, child := range line.child {
					if child.frozen {
						continue
					}
					scaledShrinkFactor := float64(f.mainSize(
						child.node.item.width(), child.node.item.height(),
					)) * child.node.item.Shrink
					// The sum is zero when no unfrozen item has any size to give up.
					r := 0.0
					if sumScaledShrinkFactor > 0 {
						r = scaledShrinkFactor / sumScaledShrinkFactor
					}
					child.mainSize = float64(f.mainSize(
						child.node.item.width(), child.node.item.height(),
					)) - r*math.Abs(float64(remFreeSpace))
				}
			}

			// Fix min violations. Items cannot shrink below zero, so freeze the
			// ones that would and share the rest among the remaining items.
			violated := false
			for _, child := range line.child {
				if !child.frozen && child.mainSize < 0 {
					child.mainSize = 0
					child.frozen = true
					violated = true
				}
			}
			if violated {
				continue
			}

			for _, child := range line.child {
				child.frozen = true
			}

		}
	}

	// §9.5. Main-Axis Alignment
	// This comes before the cross size, which can depend on the exact pixels
	// that an item covers on the main axis.
	for l := range lines {
		line := &lines[l]
		total := 0.0
		for _, child := range line.child {
			total += child.mainSize +
				(child.mainMargin[0] + child.mainMargin[1])
		}
		remFree := containerMainSize - total
		// Gaps cannot be negative. Overflowing items are packed from the start
		// instead of being pulled on top of each other.
		gapSpace := math.Max(0, remFree)
		off, spacing := 0.0, 0.0
		switch f.Justify {
		case JustifyStart:
		case JustifyEnd:
			off = remFree
		case JustifyCenter:
			off = remFree / 2
		case JustifySpaceBetween:
			spacing = gapSpace / float64(len(line.child)-1)
		case JustifySpaceAround:
			spacing = gapSpace / float64(len(line.child))
			off = spacing / 2
			// Overflowing items start at the left or top edge even when the
			// direction is reversed. That edge is the main-end side there.
			if remFree < 0 && f.Direction.isReverse() {
				off = remFree
			}
		}
		for _, child := range line.child {
			child.mainOffset = off + (child.mainMargin[0])
			off += spacing + child.mainSize +
				(child.mainMargin[0] + child.mainMargin[1])
		}
	}

	// §9.4. Cross Size Determination
	// Determine the hypothetical cross size of each item
	for l := range lines {
		for _, c := range lines[l].child {
			// The cross size of an item that wraps along the main axis depends
			// on its final main size.
			if !f.isCrossSizeFixed(c.node.item) && f.needsMeasure(c.node.item, f.Direction.isRow(), containerMainSize) {
				start, end := f.mainEdges(c, containerMainSize)
				f.measureCrossSize(c.node, end-start)
			}
			c.crossMargin = f.crossMargin(c.node)
			c.crossSize = float64(
				f.crossSize(c.node.item.width(), c.node.item.height()),
			)
			c.hypotheticalCrossSize = c.crossSize
		}
	}

	// §9.4.8 Calculate the cross size of each flex line.
	if len(lines) == 1 {
		// Single line
		lines[0].crossSize = containerCrossSize
	} else {
		// Multi line
		for l := range lines {
			line := &lines[l]
			max := 0.0
			for _, child := range line.child {
				outerCrossSize := child.crossSize +
					(child.crossMargin[0] + child.crossMargin[1])
				if outerCrossSize > max {
					max = outerCrossSize
				}
			}
			line.crossSize = max
		}
	}
	off := 0.0
	for l := range lines {
		line := &lines[l]
		line.intrinsicCrossSize = line.crossSize
		line.crossOffset = off
		off += line.crossSize
	}

	// §9.4.9 align-content: stretch
	remCrossSize := containerCrossSize - off
	if f.AlignContent == AlignContentStretch && remCrossSize > 0 {
		add := remCrossSize / float64(len(lines))
		for l := range lines {
			line := &lines[l]
			line.crossOffset += float64(l) * add
			line.crossSize += add
		}
	}

	// §9.4.11 align-item: stretch
	for l := range lines {
		line := &lines[l]
		for _, child := range line.child {
			if f.AlignItems == AlignItemStretch &&
				!f.isCrossSizeFixed(child.node.item) {
				crossMargin := child.crossMargin[0] + child.crossMargin[1]
				child.crossSize = line.crossSize - crossMargin
			}
		}
	}

	// §9.6. Cross axis alignment
	for l := range lines {
		line := &lines[l]
		for _, child := range line.child {
			child.crossOffset = line.crossOffset + (child.crossMargin[0])
			if child.crossSize == line.crossSize {
				continue
			}
			diff := line.crossSize - child.crossSize -
				(child.crossMargin[0] + child.crossMargin[1])
			switch f.AlignItems {
			case AlignItemStart:
				// already laid out correctly
			case AlignItemEnd:
				child.crossOffset = line.crossOffset + diff +
					(child.crossMargin[0])
			case AlignItemCenter:
				child.crossOffset = line.crossOffset + diff/2 +
					(child.crossMargin[0])
			}
		}
	}

	// §9.6.15 determine container cross size used
	crossSize := lines[len(lines)-1].crossOffset + lines[len(lines)-1].crossSize
	remFree := containerCrossSize - crossSize

	// §9.6.16 align flex lines, 'align-content'.
	if remFree > 0 {
		spacing, off := 0.0, 0.0
		switch f.AlignContent {
		case AlignContentStart:
			// already laid out correctly
		case AlignContentEnd:
			off = remFree
		case AlignContentCenter:
			off = remFree / 2
		case AlignContentSpaceBetween:
			spacing = remFree / float64(len(lines)-1)
		case AlignContentSpaceAround:
			spacing = remFree / float64(len(lines))
			off = spacing / 2
		}
		if f.AlignContent != AlignContentStart {
			for l := range lines {
				line := &lines[l]
				line.crossOffset += off
				for _, child := range line.child {
					child.crossOffset += off
				}
				off += spacing
			}
		}
	}

	// §9.9.1. Flex Container Intrinsic Main Sizes
	// The max-content main size is the largest sum of outer flex base sizes
	// of the items in a line.
	intrinsicMainSize := 0.0
	for _, line := range lines {
		lineSize := 0.0
		for _, child := range line.child {
			lineSize += child.flexBaseSize +
				(child.mainMargin[0] + child.mainMargin[1])
		}
		if lineSize > intrinsicMainSize {
			intrinsicMainSize = lineSize
		}
	}
	f.setMainSize(int(intrinsicMainSize))

	// §9.9.2. Flex Container Intrinsic Cross Sizes
	// The min-content/max-content cross size of a single-line flex container
	// is the largest min-content contribution/max-content contribution (respectively)
	// of its flex items.
	intrinsicCrossSize := 0.0
	for _, line := range lines {
		// For a single line, crossSize is the container's own cross size,
		// which must not leak into the intrinsic content size.
		if len(lines) > 1 {
			intrinsicCrossSize += line.intrinsicCrossSize
		}
		for _, child := range line.child {
			outerCrossSize := child.crossMargin[0] +
				child.hypotheticalCrossSize +
				child.crossMargin[1]
			if intrinsicCrossSize < outerCrossSize {
				intrinsicCrossSize = outerCrossSize
			}
		}
	}
	f.setCrossSize(int(intrinsicCrossSize))

	// TODO: Calculate min-content/max-content cross size for multi-line flex container.
	// For a multi-line flex container, the min-content/max-content cross size is
	// the sum of the flex line cross sizes resulting from sizing the flex container
	// under a cross-axis min-content constraint/max-content constraint (respectively).
	// However, if the flex container is flex-flow: column wrap;, then it’s sized
	// by first finding the largest min-content/max-content cross-size contribution
	// among the flex items (respectively), then using that size as the available
	// space in the cross axis for each of the flex items during layout.

	// Layout complete. Update children position
	for l := range lines {
		line := &lines[l]
		for _, child := range line.child {
			mainStart, mainEnd := f.mainEdges(child, containerMainSize)
			switch f.Direction {
			case Row, RowReverse:
				child.node.bounds = image.Rect(
					mainStart,
					round(child.crossOffset),
					mainEnd,
					round(child.crossOffset+child.crossSize))
			case Column, ColumnReverse:
				child.node.bounds = image.Rect(
					round(child.crossOffset),
					mainStart,
					round(child.crossOffset+child.crossSize),
					mainEnd)
			default:
				panic(fmt.Sprint("flex: bad direction ", f.Direction))
			}
			child.node.item.setFrame(child.node.bounds.Add(f.frame.Min))
		}
	}
}

type element struct {
	node                  *child
	flexBaseSize          float64
	mainSize              float64
	mainOffset            float64
	mainMargin            []float64
	crossSize             float64
	hypotheticalCrossSize float64
	crossOffset           float64
	crossMargin           []float64
	frozen                bool
	widthInPct            float64
	heightInPct           float64
}

type flexLine struct {
	mainSize           float64
	crossSize          float64
	intrinsicCrossSize float64
	crossOffset        float64
	child              []*element
}

func (f *flexEmbed) mainSize(x, y int) int {
	switch f.Direction {
	case Row, RowReverse:
		return x
	case Column, ColumnReverse:
		return y
	default:
		panic(fmt.Sprint("flex: bad direction ", f.Direction))
	}
}

func (f *flexEmbed) setCrossSize(v int) {
	switch f.Direction {
	case Row, RowReverse:
		f.calculatedHeight = v
	case Column, ColumnReverse:
		f.calculatedWidth = v
	default:
		panic(fmt.Sprint("flex: bad direction ", f.Direction))
	}
}

func (f *flexEmbed) setMainSize(v int) {
	switch f.Direction {
	case Row, RowReverse:
		f.calculatedWidth = v
	case Column, ColumnReverse:
		f.calculatedHeight = v
	default:
		panic(fmt.Sprint("flex: bad direction ", f.Direction))
	}
}

// mainEdges returns the pixels where an item starts and ends on the main axis.
func (f *flexEmbed) mainEdges(c *element, containerMainSize float64) (int, int) {
	start, end := c.mainOffset, c.mainOffset+c.mainSize
	if f.Direction.isReverse() {
		// Mirror both edges so that adjacent items round their shared
		// edge to the same pixel.
		start, end = containerMainSize-end, containerMainSize-start
	}
	return round(start), round(end)
}

// needsMeasure reports whether the size of an item depends on how it wraps
// along the given axis. There is nothing to measure against while the container
// size is unknown. The container is then measured again once its parent knows
// the size, and measuring at every level until then would make deep trees slow.
func (f *flexEmbed) needsMeasure(item *View, row bool, containerSize float64) bool {
	return containerSize > 0 && item.hasWrap(row)
}

// measureMainSize calculates the main size of the content of an item, and the
// cross size if the item is not stretched. A fixed main size is kept.
func (f *flexEmbed) measureMainSize(c *child, containerCrossSize int) {
	item, row := c.item, f.Direction.isRow()
	margin := f.crossMargin(c)
	crossSize := max(0, containerCrossSize-int(margin[0]+margin[1]))
	stretched := f.AlignItems == AlignItemStretch && !f.isCrossSizeFixed(item)
	if !stretched {
		crossSize = item.fitSize(!row, crossSize)
	}

	if !f.isMainSizeFixed(item) {
		if row {
			item.layout(0, crossSize, &item.containerEmbed)
		} else {
			item.layout(crossSize, 0, &item.containerEmbed)
		}
	}
	if !stretched {
		if row {
			item.calculatedHeight = crossSize
		} else {
			item.calculatedWidth = crossSize
		}
	}
}

// measureCrossSize calculates the cross size of the content of an item. It
// keeps the main size, which is the base size if the item is measured again.
func (f *flexEmbed) measureCrossSize(c *child, mainSize int) {
	item := c.item
	if f.Direction.isRow() {
		width := item.calculatedWidth
		item.layout(mainSize, 0, &item.containerEmbed)
		item.calculatedWidth = width
	} else {
		height := item.calculatedHeight
		item.layout(0, mainSize, &item.containerEmbed)
		item.calculatedHeight = height
	}
}

func (f *flexEmbed) isMainSizeFixed(v *View) bool {
	switch f.Direction {
	case Row, RowReverse:
		return v.isWidthFixed()
	case Column, ColumnReverse:
		return v.isHeightFixed()
	default:
		panic(fmt.Sprint("flex: bad direction ", f.Direction))
	}
}

func (f *flexEmbed) isCrossSizeFixed(v *View) bool {
	switch f.Direction {
	case Row, RowReverse:
		return v.isHeightFixed()
	case Column, ColumnReverse:
		return v.isWidthFixed()
	default:
		panic(fmt.Sprint("flex: bad direction ", f.Direction))
	}
}

func (f *flexEmbed) crossSize(x, y int) int {
	switch f.Direction {
	case Row, RowReverse:
		return y
	case Column, ColumnReverse:
		return x
	default:
		panic(fmt.Sprint("flex: bad direction ", f.Direction))
	}
}

func (f *flexEmbed) mainMargin(c *child) []float64 {
	switch f.Direction {
	case Row:
		return []float64{
			float64(c.item.MarginLeft),
			float64(c.item.MarginRight)}
	case RowReverse:
		return []float64{
			float64(c.item.MarginRight),
			float64(c.item.MarginLeft)}
	case Column:
		return []float64{
			float64(c.item.MarginTop),
			float64(c.item.MarginBottom)}
	case ColumnReverse:
		return []float64{
			float64(c.item.MarginBottom),
			float64(c.item.MarginTop)}
	default:
		panic("unreachable")
	}
}

func (f *flexEmbed) crossMargin(c *child) []float64 {
	switch f.Direction {
	case Row, RowReverse:
		return []float64{
			float64(c.item.MarginTop),
			float64(c.item.MarginBottom)}
	case Column, ColumnReverse:
		return []float64{
			float64(c.item.MarginLeft),
			float64(c.item.MarginRight)}
	default:
		panic("unreachable")
	}
}

func (f *flexEmbed) flexBaseSize(c *child) int {
	w := c.item.Width
	if w == 0 {
		w = c.item.calculatedWidth
	}
	h := c.item.Height
	if h == 0 {
		h = c.item.calculatedHeight
	}
	return f.mainSize(w, h)
}

func (f *flexEmbed) clampSize(size, width, height int) int {
	minSize := f.mainSize(width, height)
	if minSize > size {
		size = minSize
	}
	if size < 0 {
		return 0
	}
	return size
}

func round(f float64) int {
	return int(math.Floor(f + .5))
}
