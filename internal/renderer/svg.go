package renderer

import (
	"fmt"
	"strings"

	"github.com/sklyerx/mathex/internal/ast"
)

type Renderer struct {
	Padding float64
	Width   float64
}

func New() *Renderer {
	return &Renderer{
		Padding: 20.0,
		Width:   1200.0,
	}
}

func (r *Renderer) Render(nodes []ast.Node) string {
	totalHeight := r.Padding

	for _, n := range nodes {
		totalHeight += n.Measure().Height + r.Padding
	}

	innerWidth := r.Width - (r.Padding * 2)
	centerX := r.Padding + (innerWidth / 2)

	var content strings.Builder
	y := r.Padding

	for _, n := range nodes {
		bbox := n.Measure()
		content.WriteString(n.Render(centerX, y))
		y += bbox.Height + r.Padding
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%.2f" height="%.2f" viewBox="0 0 %.2f %.2f"><rect width="100%%" height="100%%" fill="white"/><g font-family="'STIX Two Math', 'Computer Modern', serif" font-size="%.2f">%s</g></svg>`,
		r.Width, totalHeight, r.Width, totalHeight, ast.FontSize, content.String())
}
