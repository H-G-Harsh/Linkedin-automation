package stealth

import (
	"fmt"
	"math"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	"linkedin-automation-poc/internal/logger"
	"linkedin-automation-poc/internal/utils"
)

// Point represents a 2D coordinate
type Point struct {
	X, Y float64
}

// MouseMover handles human-like mouse movements
// Note: Mouse movements are visual within the browser only - they don't move your physical cursor
// This is normal browser automation behavior. The important part is reliable clicking.
type MouseMover struct {
	page              *rod.Page
	bezierPoints      int
	overshootProb     float64
	currentX, currentY float64
}

// NewMouseMover creates a new mouse mover
func NewMouseMover(page *rod.Page, bezierPoints int, overshootProb float64) *MouseMover {
	return &MouseMover{
		page:          page,
		bezierPoints:  bezierPoints,
		overshootProb: overshootProb,
	}
}

// MoveToElement moves the mouse to an element with human-like behavior
func (m *MouseMover) MoveToElement(element *rod.Element) error {
	shape, err := element.Shape()
	if err != nil {
		return err
	}

	// Get the first quad (bounding box)
	if len(shape.Quads) == 0 {
		return fmt.Errorf("element has no shape")
	}

	quad := shape.Quads[0]
	
	// Calculate center of element
	centerX := (quad[0] + quad[2] + quad[4] + quad[6]) / 4
	centerY := (quad[1] + quad[3] + quad[5] + quad[7]) / 4

	// Add slight randomness
	targetX := centerX + utils.RandomFloat(-10, 10)
	targetY := centerY + utils.RandomFloat(-10, 10)

	return m.MoveTo(targetX, targetY)
}

// MoveTo moves the mouse to specific coordinates using Bezier curves
func (m *MouseMover) MoveTo(targetX, targetY float64) error {
	logger.Debugf("Moving mouse from (%.1f, %.1f) to (%.1f, %.1f)", m.currentX, m.currentY, targetX, targetY)

	// If starting position is 0,0, initialize to a random position
	if m.currentX == 0 && m.currentY == 0 {
		m.currentX = utils.RandomFloat(100, 500)
		m.currentY = utils.RandomFloat(100, 500)
		logger.Debugf("Initialized mouse position to (%.1f, %.1f)", m.currentX, m.currentY)
	}

	// Generate Bezier curve path
	path := m.generateBezierPath(m.currentX, m.currentY, targetX, targetY)
	logger.Debugf("Generated path with %d points", len(path))

	// Move along the path with variable speed
	for i, point := range path {
		// Calculate delay based on position in path (slower at start/end, faster in middle)
		progress := float64(i) / float64(len(path))
		speedFactor := 1.0 - math.Abs(2*progress-1) // Parabolic speed curve
		delay := time.Duration(utils.RandomFloat(5, 15) * (1 + speedFactor))

		// Move mouse by dispatching mouse move event
		err := m.page.Mouse.MoveLinear(proto.Point{X: point.X, Y: point.Y}, 1)
		if err != nil {
			logger.Warnf("Mouse move error at point %d: %v", i, err)
			// Continue anyway
		}

		time.Sleep(delay * time.Millisecond)
	}

	// Apply overshoot and correction
	if utils.RandomBool(m.overshootProb) {
		logger.Debug("Applying overshoot correction")
		m.applyOvershoot(targetX, targetY)
	}

	// Update current position
	m.currentX = targetX
	m.currentY = targetY

	logger.Debug("Mouse movement completed")
	return nil
}

// generateBezierPath creates a curved path using Bezier curves
func (m *MouseMover) generateBezierPath(startX, startY, endX, endY float64) []Point {
	// Generate random control points
	controlPoints := make([]Point, m.bezierPoints)
	controlPoints[0] = Point{startX, startY}
	controlPoints[m.bezierPoints-1] = Point{endX, endY}

	// Generate intermediate control points with randomness
	for i := 1; i < m.bezierPoints-1; i++ {
		t := float64(i) / float64(m.bezierPoints-1)
		baseX := startX + (endX-startX)*t
		baseY := startY + (endY-startY)*t

		// Add perpendicular offset for curve
		dx := endX - startX
		dy := endY - startY
		dist := math.Sqrt(dx*dx + dy*dy)
		perpX := -dy / dist
		perpY := dx / dist

		offset := utils.RandomFloat(-dist*0.2, dist*0.2)
		controlPoints[i] = Point{
			X: baseX + perpX*offset,
			Y: baseY + perpY*offset,
		}
	}

	// Sample points along the Bezier curve
	numSteps := int(math.Sqrt(math.Pow(endX-startX, 2)+math.Pow(endY-startY, 2)) / 10)
	if numSteps < 10 {
		numSteps = 10
	}
	if numSteps > 100 {
		numSteps = 100
	}

	path := make([]Point, numSteps)
	for i := 0; i < numSteps; i++ {
		t := float64(i) / float64(numSteps-1)
		path[i] = m.bezierPoint(controlPoints, t)
	}

	return path
}

// bezierPoint calculates a point on a Bezier curve
func (m *MouseMover) bezierPoint(points []Point, t float64) Point {
	n := len(points) - 1
	x, y := 0.0, 0.0

	for i := 0; i <= n; i++ {
		coefficient := m.binomialCoefficient(n, i) * math.Pow(1-t, float64(n-i)) * math.Pow(t, float64(i))
		x += coefficient * points[i].X
		y += coefficient * points[i].Y
	}

	// Add small jitter for realism
	x += utils.RandomFloat(-1, 1)
	y += utils.RandomFloat(-1, 1)

	return Point{x, y}
}

// binomialCoefficient calculates binomial coefficient
func (m *MouseMover) binomialCoefficient(n, k int) float64 {
	if k > n {
		return 0
	}
	if k == 0 || k == n {
		return 1
	}
	result := 1.0
	for i := 0; i < k; i++ {
		result *= float64(n - i)
		result /= float64(i + 1)
	}
	return result
}

// applyOvershoot simulates mouse overshoot and correction
func (m *MouseMover) applyOvershoot(targetX, targetY float64) {
	// Overshoot by a small amount
	overshootX := targetX + utils.RandomFloat(-20, 20)
	overshootY := targetY + utils.RandomFloat(-20, 20)

	m.page.Mouse.MoveLinear(proto.Point{X: overshootX, Y: overshootY}, 1)
	time.Sleep(time.Duration(utils.RandomInt(50, 150)) * time.Millisecond)

	// Correct back to target
	m.page.Mouse.MoveLinear(proto.Point{X: targetX, Y: targetY}, 1)
	time.Sleep(time.Duration(utils.RandomInt(20, 50)) * time.Millisecond)
}

// Hover simulates hovering over an element
func (m *MouseMover) Hover(element *rod.Element) error {
	if err := m.MoveToElement(element); err != nil {
		return err
	}

	// Hover for a random duration
	hoverTime := utils.RandomDuration(500*time.Millisecond, 2*time.Second)
	time.Sleep(hoverTime)

	return nil
}

// Click performs a human-like click
func (m *MouseMover) Click(element *rod.Element) error {
	logger.Debug("Attempting to click element")
	
	// Scroll element into view first
	err := element.ScrollIntoView()
	if err != nil {
		logger.Warnf("Failed to scroll element into view: %v", err)
	}
	
	// Wait for element to be stable
	err = element.WaitStable(time.Second * 2)
	if err != nil {
		logger.Warnf("Element not stable: %v", err)
	}
	
	// Small delay before click (think time)
	time.Sleep(time.Duration(utils.RandomInt(300, 800)) * time.Millisecond)

	// Try to move mouse to element (visual effect in browser)
	shape, err := element.Shape()
	if err == nil && len(shape.Quads) > 0 {
		quad := shape.Quads[0]
		centerX := (quad[0] + quad[2] + quad[4] + quad[6]) / 4
		centerY := (quad[1] + quad[3] + quad[5] + quad[7]) / 4
		
		// Move mouse in browser (not physical cursor)
		m.page.Mouse.MoveLinear(proto.Point{X: centerX, Y: centerY}, 5)
		time.Sleep(time.Duration(utils.RandomInt(100, 300)) * time.Millisecond)
	}

	// Perform the actual click
	err = element.Click(proto.InputMouseButtonLeft, 1)
	if err != nil {
		return fmt.Errorf("click failed: %w", err)
	}

	logger.Debug("Click successful")
	
	// Small delay after click
	time.Sleep(time.Duration(utils.RandomInt(200, 500)) * time.Millisecond)
	
	return nil
}

// IdleWander simulates idle mouse wandering
func (m *MouseMover) IdleWander() error {
	// Get page dimensions
	_, err := m.page.Info()
	if err != nil {
		return err
	}

	// Random position within viewport (use default viewport size if not available)
	width := 1920.0
	height := 1080.0
	
	// Random position
	targetX := utils.RandomFloat(100, width-100)
	targetY := utils.RandomFloat(100, height-100)

	return m.MoveTo(targetX, targetY)
}
