package furex

import (
	"fmt"
	"image"
	"iter"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// View represents a UI element.
// You can set flex options, size, position and so on.
// Handlers can be set to create custom component such as button or list.
type View struct {
	// TODO: Remove these fields in the future.
	Left         int
	Right        *int
	Top          int
	Bottom       *int
	Width        int
	WidthInPct   float64
	Height       int
	HeightInPct  float64
	MarginLeft   int
	MarginTop    int
	MarginRight  int
	MarginBottom int
	Position     Position
	Direction    Direction
	Wrap         FlexWrap
	Justify      Justify
	AlignItems   AlignItem
	AlignContent AlignContent
	Grow         float64
	Shrink       float64
	Display      Display

	ID      string
	Raw     string
	TagName string
	Text    string
	Attrs   map[string]string
	Hidden  bool

	Handler Handler

	containerEmbed
	flexEmbed
	lock      sync.Mutex
	hasParent bool
	parent    *View

	// Set by measureChildren, and read through hasWrap.
	wrapsRows    bool
	wrapsColumns bool
}

// Update updates the view
func (v *View) Update() {
	if v.isDirty {
		v.startLayout()
	}
	if !v.hasParent {
		v.processHandler()
	}
	for _, v := range v.children {
		v.item.Update()
		v.item.processHandler()
	}
	if !v.hasParent {
		// A handler may have been assigned by another handler's Update after
		// its own view was processed.
		v.bindHandlers()
		v.processEvent()
	}
}

func (v *View) processHandler() {
	v.bindHandler()
	if u, ok := v.Handler.(UpdateHandler); ok {
		u.HandleUpdate()
		return
	}
	if u, ok := v.Handler.(Updater); ok {
		u.Update(v)
		return
	}
}

func (v *View) bindHandler() {
	if b, ok := v.Handler.(ViewBinder); ok {
		b.BindView(v)
	}
}

func (v *View) bindHandlers() {
	v.bindHandler()
	for _, c := range v.children {
		c.item.bindHandlers()
	}
}

func (v *View) startLayout() {
	v.lock.Lock()
	defer v.lock.Unlock()
	if !v.hasParent {
		v.frame = image.Rect(v.Left, v.Top, v.Left+v.Width, v.Top+v.Height)
	}
	v.measureChildren()
	v.layout(v.frame.Dx(), v.frame.Dy(), &v.containerEmbed)
	v.isDirty = false

	// Measuring leaves temporary frames inside the children. Replace them now,
	// because handlers can read the frame of any view.
	for _, child := range v.children {
		if child.item.isDirty {
			child.item.startLayout()
		}
	}
}

// measure calculates the size of the content before the parent is laid out.
func (v *View) measure() {
	v.lock.Lock()
	defer v.lock.Unlock()
	v.measureChildren()

	size := v.frame.Size()
	if v.hasWrap(true) || v.hasWrap(false) {
		// The frame is from the previous layout, and lines must not break at
		// its size. Zero stands for a size that is not known yet.
		size = image.Pt(v.Width, v.Height)
	}
	v.layout(size.X, size.Y, &v.containerEmbed)
	v.isDirty = false
}

func (v *View) measureChildren() {
	v.flexEmbed.View = v
	v.wrapsRows = v.Wrap != NoWrap && v.Direction.isRow()
	v.wrapsColumns = v.Wrap != NoWrap && !v.Direction.isRow()
	for _, child := range v.children {
		if child.item.Position == PositionStatic {
			child.item.measure()
			v.wrapsRows = v.wrapsRows || child.item.wrapsRows
			v.wrapsColumns = v.wrapsColumns || child.item.wrapsColumns
		}
	}
}

// hasWrap reports whether v or a view inside it wraps rows, or columns if
// row is false. The height of wrapped rows depends on their width, and the
// width of wrapped columns depends on their height.
func (v *View) hasWrap(row bool) bool {
	if row {
		return v.wrapsRows
	}
	return v.wrapsColumns
}

// fitSize returns the width of v when it is not stretched, or the height if
// row is false. Lines break only when they need more than the available size.
func (v *View) fitSize(row bool, available int) int {
	size, fixed := v.width(), v.isWidthFixed()
	if !row {
		size, fixed = v.height(), v.isHeightFixed()
	}
	alongMain := v.Direction.isRow() == row
	if fixed || !v.hasWrap(row) || (alongMain && v.Wrap == NoWrap) {
		return size
	}

	total, largest := 0, 0
	for _, child := range v.children {
		c := child.item
		if c.Position != PositionStatic || c.Display == DisplayNone {
			continue
		}
		childSize, margin := c.width(), c.MarginLeft+c.MarginRight
		if !row {
			childSize, margin = c.height(), c.MarginTop+c.MarginBottom
		}
		if !alongMain {
			childSize = c.fitSize(row, available-margin)
		}
		total += childSize + margin
		largest = max(largest, childSize+margin)
	}
	if alongMain {
		return min(total, max(available, largest))
	}
	return largest
}

// UpdateWithSize the view with modified height and width
func (v *View) UpdateWithSize(width, height int) {
	if !v.hasParent && (v.Width != width || v.Height != height) {
		v.Height = height
		v.Width = width
		v.isDirty = true
	}
	v.Update()
}

// Layout marks the view as dirty
func (v *View) Layout() {
	v.isDirty = true
	if v.hasParent {
		v.parent.isDirty = true
	}
}

// Draw draws the view
func (v *View) Draw(screen *ebiten.Image) {
	if v.isDirty {
		v.startLayout()
	}
	if !v.hasParent {
		v.handleDrawRoot(screen, v.frame)
	}
	if !v.Hidden && v.Display != DisplayNone {
		v.containerEmbed.Draw(screen)
	}
	if Debug && !v.hasParent && v.Display != DisplayNone {
		debugBorders(screen, v.containerEmbed)
	}
}

// AddTo add itself to a parent view
func (v *View) AddTo(parent *View) *View {
	if v.hasParent {
		panic("this view has been already added to a parent")
	}
	parent.AddChild(v)
	return v
}

// Parent returns the parent view of v.
// If v has no parent (i.e., it's the top-level view), Parent returns nil.
func (v *View) Parent() *View {
	return v.parent
}

// AddChild adds one or multiple child views
func (v *View) AddChild(views ...*View) *View {
	for _, vv := range views {
		v.addChild(vv)
	}
	return v
}

// RemoveChild removes a specified view
func (v *View) RemoveChild(cv *View) bool {
	for i, child := range v.children {
		if child.item == cv {
			v.children = append(v.children[:i], v.children[i+1:]...)
			v.isDirty = true
			cv.hasParent = false
			cv.parent = nil
			return true
		}
	}
	return false
}

// RemoveAll removes all children view
func (v *View) RemoveAll() {
	v.isDirty = true
	for _, child := range v.children {
		child.item.hasParent = false
		child.item.parent = nil
	}
	v.children = []*child{}
}

// PopChild remove the last child view add to this view
func (v *View) PopChild() *View {
	if len(v.children) == 0 {
		return nil
	}
	c := v.children[len(v.children)-1]
	v.children = v.children[:len(v.children)-1]
	v.isDirty = true
	c.item.hasParent = false
	c.item.parent = nil
	return c.item
}

func (v *View) addChild(cv *View) *View {
	// Bind before changing the tree so a rebind panic leaves it untouched.
	cv.bindHandler()
	child := &child{item: cv, handledTouchID: -1}
	v.children = append(v.children, child)
	v.isDirty = true
	cv.hasParent = true
	cv.parent = v
	return v
}

func (v *View) isWidthFixed() bool {
	return v.Width != 0 || v.WidthInPct != 0
}

func (v *View) width() int {
	if v.Width == 0 {
		return v.calculatedWidth
	}
	return v.Width
}

func (v *View) isHeightFixed() bool {
	return v.Height != 0 || v.HeightInPct != 0
}

func (v *View) height() int {
	if v.Height == 0 {
		return v.calculatedHeight
	}
	return v.Height
}

func (v *View) getChildren() []*View {
	if v == nil || v.children == nil {
		return nil
	}
	ret := make([]*View, len(v.children))
	for i, child := range v.children {
		ret[i] = child.item
	}
	return ret
}

// Children returns an iterator over all direct child views of v.
//
// IMPORTANT: Do NOT call AddChild, RemoveChild, or any method that modifies
// the children list during iteration, as this may cause data races, skipped
// elements, or other undefined behavior.
// If you need to modify the children list, collect the nodes to be added or removed
// into a slice first, then apply all changes after the iteration completes.
func (v *View) Children() iter.Seq[*View] {
	return func(yield func(*View) bool) {
		for _, child := range v.children {
			if !yield(child.item) {
				return
			}
		}
	}
}

// GetByID returns the view with the specified id.
// It returns nil if not found.
func (v *View) GetByID(id string) (*View, bool) {
	if v.ID == id {
		return v, true
	}
	for _, child := range v.children {
		if v, ok := child.item.GetByID(id); ok {
			return v, true
		}
	}
	return nil, false
}

// MustGetByID returns the view with the specified id.
// It panics if not found.
func (v *View) MustGetByID(id string) *View {
	vv, ok := v.GetByID(id)
	if !ok {
		panic("view not found")
	}
	return vv
}

// SetLeft sets the left position of the view.
func (v *View) SetLeft(left int) {
	v.Left = left
	v.Layout()
}

// SetRight sets the right position of the view.
func (v *View) SetRight(right int) {
	v.Right = Int(right)
	v.Layout()
}

// SetTop sets the top position of the view.
func (v *View) SetTop(top int) {
	v.Top = top
	v.Layout()
}

// SetBottom sets the bottom position of the view.
func (v *View) SetBottom(bottom int) {
	v.Bottom = Int(bottom)
	v.Layout()
}

// SetWidth sets the width of the view.
func (v *View) SetWidth(width int) {
	v.Width = width
	v.Layout()
}

// SetHeight sets the height of the view.
func (v *View) SetHeight(height int) {
	v.Height = height
	v.Layout()
}

// SetMargin sets the margins using shorthand syntax
func (v *View) SetMargin(margin ...int) {
	top, right, bottom, left, ok := v.expandBoxValues(margin...)
	if !ok {
		return
	}

	v.MarginTop = top
	v.MarginBottom = bottom
	v.MarginLeft = left
	v.MarginRight = right
	v.Layout()
}

// SetMarginLeft sets the left margin of the view.
func (v *View) SetMarginLeft(marginLeft int) {
	v.MarginLeft = marginLeft
	v.Layout()
}

// SetMarginTop sets the top margin of the view.
func (v *View) SetMarginTop(marginTop int) {
	v.MarginTop = marginTop
	v.Layout()
}

// SetMarginRight sets the right margin of the view.
func (v *View) SetMarginRight(marginRight int) {
	v.MarginRight = marginRight
	v.Layout()
}

// SetMarginBottom sets the bottom margin of the view.
func (v *View) SetMarginBottom(marginBottom int) {
	v.MarginBottom = marginBottom
	v.Layout()
}

// SetPosition sets the position of the view.
func (v *View) SetPosition(position Position) {
	v.Position = position
	v.Layout()
}

// SetDirection sets the direction of the view.
func (v *View) SetDirection(direction Direction) {
	v.Direction = direction
	v.Layout()
}

// SetWrap sets the wrap property of the view.
func (v *View) SetWrap(wrap FlexWrap) {
	v.Wrap = wrap
	v.Layout()
}

// SetJustify sets the justify property of the view.
func (v *View) SetJustify(justify Justify) {
	v.Justify = justify
	v.Layout()
}

// SetAlignItems sets the align items property of the view.
func (v *View) SetAlignItems(alignItems AlignItem) {
	v.AlignItems = alignItems
	v.Layout()
}

// SetAlignContent sets the align content property of the view.
func (v *View) SetAlignContent(alignContent AlignContent) {
	v.AlignContent = alignContent
	v.Layout()
}

// SetGrow sets the grow property of the view.
func (v *View) SetGrow(grow float64) {
	v.Grow = grow
	v.Layout()
}

// SetShrink sets the shrink property of the view.
func (v *View) SetShrink(shrink float64) {
	v.Shrink = shrink
	v.Layout()
}

// SetDisplay sets the display property of the view.
func (v *View) SetDisplay(display Display) {
	v.Display = display
	v.Layout()
}

// SetHidden sets the hidden property of the view.
func (v *View) SetHidden(hidden bool) {
	v.Hidden = hidden
	v.Layout()
}

func (v *View) Config() ViewConfig {
	cfg := ViewConfig{
		TagName:      v.TagName,
		ID:           v.ID,
		Left:         v.Left,
		Right:        v.Right,
		Top:          v.Top,
		Bottom:       v.Bottom,
		Width:        v.Width,
		Height:       v.Height,
		MarginLeft:   v.MarginLeft,
		MarginTop:    v.MarginTop,
		MarginRight:  v.MarginRight,
		MarginBottom: v.MarginBottom,
		Position:     v.Position,
		Direction:    v.Direction,
		Wrap:         v.Wrap,
		Justify:      v.Justify,
		AlignItems:   v.AlignItems,
		AlignContent: v.AlignContent,
		Grow:         v.Grow,
		Shrink:       v.Shrink,
		children:     []ViewConfig{},
	}
	for _, child := range v.getChildren() {
		cfg.children = append(cfg.children, child.Config())
	}
	return cfg
}

func (v *View) handleDrawRoot(screen *ebiten.Image, b image.Rectangle) {
	if h, ok := v.Handler.(DrawHandler); ok {
		h.HandleDraw(screen, b)
		return
	}
	if h, ok := v.Handler.(Drawer); ok {
		h.Draw(screen, b, v)
	}
}

func (v *View) expandBoxValues(values ...int) (top, right, bottom, left int, ok bool) {
	switch len(values) {
	case 1:
		top = values[0]
		bottom = values[0]
		left = values[0]
		right = values[0]
		ok = true
	case 2:
		top = values[0]
		bottom = values[0]
		left = values[1]
		right = values[1]
		ok = true
	case 3:
		top = values[0]
		left = values[1]
		right = values[1]
		bottom = values[2]
		ok = true
	case 4:
		top = values[0]
		right = values[1]
		bottom = values[2]
		left = values[3]
		ok = true
	}
	return top, right, bottom, left, ok
}

// This is for debugging and testing.
type ViewConfig struct {
	TagName      string
	ID           string
	Left         int
	Right        *int
	Top          int
	Bottom       *int
	Width        int
	Height       int
	MarginLeft   int
	MarginTop    int
	MarginRight  int
	MarginBottom int
	Position     Position
	Direction    Direction
	Wrap         FlexWrap
	Justify      Justify
	AlignItems   AlignItem
	AlignContent AlignContent
	Grow         float64
	Shrink       float64
	children     []ViewConfig
}

func (cfg ViewConfig) Tree() string {
	return cfg.tree("")
}

// TODO: This is a bit of a mess. Clean it up.
func (cfg ViewConfig) tree(indent string) string {
	sb := &strings.Builder{}
	sb.WriteString(fmt.Sprintf("%s<%s ", indent, cfg.TagName))
	if cfg.ID != "" {
		sb.WriteString(fmt.Sprintf("id=\"%s\" ", cfg.ID))
	}
	sb.WriteString("style=\"")
	sb.WriteString(
		fmt.Sprintf("left: %d, right: %d, top: %d, bottom: %d, width: %d, height: %d, marginLeft: %d, marginTop: %d, marginRight: %d, marginBottom: %d, position: %s, direction: %s, wrap: %s, justify: %s, alignItems: %s, alignContent: %s, grow: %f, shrink: %f",
			cfg.Left, *cfg.Right, cfg.Top, *cfg.Bottom, cfg.Width, cfg.Height, cfg.MarginLeft, cfg.MarginTop, cfg.MarginRight, cfg.MarginBottom, cfg.Position, cfg.Direction, cfg.Wrap, cfg.Justify, cfg.AlignItems, cfg.AlignContent, cfg.Grow, cfg.Shrink))
	sb.WriteString("\">\n")
	for _, child := range cfg.children {
		sb.WriteString(child.tree(indent + "  "))
		sb.WriteString("\n")
	}
	sb.WriteString(fmt.Sprintf("%s</%s>", indent, cfg.TagName))
	sb.WriteString("\n")
	return sb.String()
}
