package ast

import (
	"fmt"
	"math"
)

type BBox struct {
	Width    float64
	Height   float64
	Baseline float64
}

type Node interface {
	Measure() BBox
	Render(x, y float64) string
}

type NumberNode struct{ Value string }
type IdentNode struct{ Name string }
type FracNode struct{ Numerator, Denominator Node }
type SqrtNode struct{ Arg, Index Node }
type PowerNode struct{ Base, Exponent Node }
type AbsNode struct{ Value Node }
type NegNode struct{ Value Node }
type IntegralNode struct{ Body, LowerBound, UpperBound Node }
type SumNode struct{ Body, Variable, Start, End Node }
type ProdNode struct{ Body, Variable, Start, End Node }
type LimitNode struct{ Body, Variable, Approaches Node }
type DerivativeNode struct{ Body, Variable Node }
type MatrixNode struct{ Matrices [][]Node }
type VectorNode struct{ Body []Node }
type TextNode struct{ Content string }
type TeXLabelNode struct{ Parts []string }
type PlotNode struct{ Body, Lower, Upper Node }
type ScatterNode struct{ Points []Node }

const (
	FontSize     = 16.0
	SmallFont    = 11.0
	Padding      = 8.0
	BarThickness = 2.0
	SymbolWidth  = 20.0
	ColPadding   = 12.0
	RowPadding   = 8.0
)

// runeWidthMult overrides the default 0.6× width factor for glyphs that are
// significantly wider (or narrower) than a typical character at the same font-size.
var runeWidthMult = map[rune]float64{
	'⟹': 1.4, // LONG RIGHTWARDS DOUBLE ARROW
	'⟺': 1.8, // LONG LEFT RIGHT DOUBLE ARROW
	'→': 0.9,  // RIGHTWARDS ARROW
	'←': 0.9,  // LEFTWARDS ARROW
}

// measureText returns a BBox where Height = fontSize and Baseline = fontSize
// (distance from top to baseline, used by <text y="...">)
func measureText(s string, fontSize float64) BBox {
	w := 0.0
	for _, r := range s {
		if m, ok := runeWidthMult[r]; ok {
			w += fontSize * m
		} else {
			w += fontSize * 0.6
		}
	}
	return BBox{Width: w, Height: fontSize, Baseline: fontSize}
}

// text emits a <text> SVG element. y is the TOP of the element.
// We add bbox.Baseline to convert to SVG baseline coordinate.
func text(x, y, fontSize float64, content string) string {
	return fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f">%s</text>`,
		x, y+fontSize, fontSize, content)
}

// ── NumberNode ────────────────────────────────────────────────────────────────

func (n *NumberNode) Measure() BBox { return measureText(n.Value, FontSize) }
func (n *NumberNode) Render(x, y float64) string {
	return text(x, y, FontSize, n.Value)
}

// ── IdentNode ─────────────────────────────────────────────────────────────────

func (n *IdentNode) Measure() BBox { return measureText(n.Name, FontSize) }
func (n *IdentNode) Render(x, y float64) string {
	return fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f" font-style="italic">%s</text>`,
		x, y+FontSize, FontSize, n.Name)
}

// ── NegNode ───────────────────────────────────────────────────────────────────

func (n *NegNode) Measure() BBox {
	child := n.Value.Measure()
	mw := measureText("−", FontSize).Width
	return BBox{Width: mw + child.Width, Height: child.Height, Baseline: child.Baseline}
}
func (n *NegNode) Render(x, y float64) string {
	mw := measureText("−", FontSize).Width
	return text(x, y, FontSize, "−") + n.Value.Render(x+mw, y)
}

// ── FracNode ──────────────────────────────────────────────────────────────────

func (n *FracNode) Measure() BBox {
	num := n.Numerator.Measure()
	den := n.Denominator.Measure()
	w := math.Max(num.Width, den.Width) + Padding*2
	h := num.Height + 2 + BarThickness + den.Height
	return BBox{Width: w, Height: h, Baseline: num.Height + 2 + BarThickness}
}
func (n *FracNode) Render(x, y float64) string {
	num := n.Numerator.Measure()
	den := n.Denominator.Measure()
	bbox := n.Measure()

	numX := x + (bbox.Width-num.Width)/2
	numY := y

	barY := y + num.Height + 2
	barX1, barX2 := x+Padding*0.5, x+bbox.Width-Padding*0.5

	denX := x + (bbox.Width-den.Width)/2
	denY := barY + BarThickness

	bar := fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="black" stroke-width="%.2f"/>`,
		barX1, barY, barX2, barY, BarThickness)

	return n.Numerator.Render(numX, numY) + bar + n.Denominator.Render(denX, denY)
}

// ── SqrtNode ──────────────────────────────────────────────────────────────────

func (n *SqrtNode) Measure() BBox {
	body := n.Arg.Measure()
	idx := n.Index.Measure()
	overhead := 6.0
	radGlyphW := (body.Height + overhead) * 0.6
	return BBox{
		Width:    idx.Width*0.7 + radGlyphW + 3 + body.Width + 4,
		Height:   body.Height + overhead,
		Baseline: body.Baseline + overhead,
	}
}
func (n *SqrtNode) Render(x, y float64) string {
	body := n.Arg.Measure()
	idx := n.Index.Measure()
	overhead := 6.0

	// small index top-left
	var idxStr string
	switch v := n.Index.(type) {
	case *NumberNode:
		idxStr = v.Value
	case *IdentNode:
		idxStr = v.Name
	default:
		idxStr = ""
	}
	idxSVG := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f">%s</text>`,
		x, y+idx.Height*0.8, SmallFont, idxStr)

	radX := x + idx.Width*0.7
	radY := y + overhead
	// radical glyph — y is baseline
	radical := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f">√</text>`,
		radX, radY+body.Height, body.Height+overhead)

	// overline bar — starts just past the radical glyph's right edge
	barX := radX + (body.Height+overhead)*0.6 + 1
	bar := fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="black" stroke-width="1.5"/>`,
		barX, radY-2, barX+body.Width+4, radY-2)

	bodySVG := n.Arg.Render(barX+2, radY)

	return idxSVG + radical + bar + bodySVG
}

// ── PowerNode ─────────────────────────────────────────────────────────────────

func (n *PowerNode) Measure() BBox {
	base := n.Base.Measure()
	exp := n.Exponent.Measure()
	return BBox{
		Width:    base.Width + exp.Width*0.8,
		Height:   base.Height + exp.Height*0.5,
		Baseline: base.Baseline + exp.Height*0.5,
	}
}
func (n *PowerNode) Render(x, y float64) string {
	exp := n.Exponent.Measure()
	baseSVG := n.Base.Render(x, y+exp.Height*0.5)
	expSVG := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f">%s</text>`,
		x+n.Base.Measure().Width, y+SmallFont, SmallFont,
		func() string {
			switch v := n.Exponent.(type) {
			case *NumberNode:
				return v.Value
			case *IdentNode:
				return v.Name
			default:
				return n.Exponent.Render(x+n.Base.Measure().Width, y)
			}
		}())
	return baseSVG + expSVG
}

// ── AbsNode ───────────────────────────────────────────────────────────────────

func (n *AbsNode) Measure() BBox {
	child := n.Value.Measure()
	pw := FontSize * 0.3
	return BBox{Width: pw*2 + child.Width, Height: child.Height, Baseline: child.Baseline}
}
func (n *AbsNode) Render(x, y float64) string {
	child := n.Value.Measure()
	pw := FontSize * 0.3
	left := text(x, y, child.Height, "|")
	right := text(x+pw+child.Width, y, child.Height, "|")
	return left + n.Value.Render(x+pw, y) + right
}

// ── IntegralNode ──────────────────────────────────────────────────────────────

func (n *IntegralNode) Measure() BBox {
	body := n.Body.Measure()
	upper := n.UpperBound.Measure()
	lower := n.LowerBound.Measure()
	bw := math.Max(upper.Width, lower.Width)
	return BBox{
		Width:    SymbolWidth + bw + Padding + body.Width,
		Height:   body.Height + upper.Height + lower.Height,
		Baseline: upper.Height + body.Baseline,
	}
}
func (n *IntegralNode) Render(x, y float64) string {
	upper := n.UpperBound.Measure()
	lower := n.LowerBound.Measure()
	body := n.Body.Measure()

	symH := body.Height + upper.Height + lower.Height*0.5
	symX, symY := x, y+upper.Height

	symbol := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f">∫</text>`,
		symX, symY+symH*0.8, symH)

	bx := x + SymbolWidth*0.5
	upperSVG := n.UpperBound.Render(bx, y)
	lowerSVG := n.LowerBound.Render(bx, y+upper.Height+symH*0.85)

	bw := math.Max(upper.Width, lower.Width)
	bodySVG := n.Body.Render(x+SymbolWidth+bw+Padding*0.5, y+upper.Height+(symH-body.Height)*0.5)

	return symbol + upperSVG + lowerSVG + bodySVG
}

// ── SumNode ───────────────────────────────────────────────────────────────────

func (n *SumNode) Measure() BBox {
	body := n.Body.Measure()
	start := n.Start.Measure()
	end := n.End.Measure()
	bw := math.Max(24.0, math.Max(start.Width, end.Width))
	return BBox{
		Width:    bw + Padding + body.Width,
		Height:   body.Height + start.Height + end.Height,
		Baseline: end.Height + body.Baseline,
	}
}
func (n *SumNode) Render(x, y float64) string {
	upper := n.End.Measure()
	lower := n.Start.Measure()
	body := n.Body.Measure()

	symH := body.Height + upper.Height*0.5 + lower.Height*0.5
	symX, symY := x, y+upper.Height

	symbol := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f">Σ</text>`,
		symX, symY+symH*0.8, symH)

	bw := math.Max(24.0, math.Max(upper.Width, lower.Width))

	upperSVG := n.End.Render(x+(bw-upper.Width)*0.5, y)

	lowerY := y + upper.Height + symH*0.7
	var varName string
	switch v := n.Variable.(type) {
	case *IdentNode:
		varName = v.Name
	case *NumberNode:
		varName = v.Value
	}
	subFS := FontSize * 0.8
	varW := measureText(varName, subFS).Width
	varSVG := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f" font-style="italic">%s</text>`,
		x, lowerY+subFS, subFS, varName)
	eqSVG := text(x+varW, lowerY, subFS, "=")
	eqW := measureText("=", subFS).Width
	startSVG := n.Start.Render(x+varW+eqW, lowerY)

	bodyX := x + bw + Padding
	bodyY := y + upper.Height + (symH-body.Height)*0.5
	bodySVG := n.Body.Render(bodyX, bodyY)

	return symbol + upperSVG + varSVG + eqSVG + startSVG + bodySVG
}

// ── ProdNode ──────────────────────────────────────────────────────────────────

func (n *ProdNode) Measure() BBox {
	body := n.Body.Measure()
	start := n.Start.Measure()
	end := n.End.Measure()
	bw := math.Max(24.0, math.Max(start.Width, end.Width))
	return BBox{
		Width:    bw + Padding + body.Width,
		Height:   body.Height + start.Height + end.Height,
		Baseline: end.Height + body.Baseline,
	}
}
func (n *ProdNode) Render(x, y float64) string {
	upper := n.End.Measure()
	lower := n.Start.Measure()
	body := n.Body.Measure()

	symH := body.Height + upper.Height*0.5 + lower.Height*0.5
	symX, symY := x, y+upper.Height

	symbol := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f">Π</text>`,
		symX, symY+symH*0.8, symH)

	bw := math.Max(24.0, math.Max(upper.Width, lower.Width))

	upperSVG := n.End.Render(x+(bw-upper.Width)*0.5, y)

	lowerY := y + upper.Height + symH*0.7
	var varName string
	switch v := n.Variable.(type) {
	case *IdentNode:
		varName = v.Name
	case *NumberNode:
		varName = v.Value
	}
	subFS := FontSize * 0.8
	varW := measureText(varName, subFS).Width
	varSVG := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f" font-style="italic">%s</text>`,
		x, lowerY+subFS, subFS, varName)
	eqSVG := text(x+varW, lowerY, subFS, "=")
	eqW := measureText("=", subFS).Width
	startSVG := n.Start.Render(x+varW+eqW, lowerY)

	bodyX := x + bw + Padding
	bodyY := y + upper.Height + (symH-body.Height)*0.5
	bodySVG := n.Body.Render(bodyX, bodyY)

	return symbol + upperSVG + varSVG + eqSVG + startSVG + bodySVG
}

// ── LimitNode ─────────────────────────────────────────────────────────────────

func (n *LimitNode) Measure() BBox {
	body := n.Body.Measure()
	variable := n.Variable.Measure()
	approaches := n.Approaches.Measure()
	limW := measureText("lim", FontSize).Width
	arrowW := measureText("→", SmallFont).Width
	subW := variable.Width + arrowW + approaches.Width
	w := math.Max(limW, subW) + Padding + body.Width
	return BBox{Width: w, Height: FontSize + SmallFont + 2, Baseline: FontSize}
}
func (n *LimitNode) Render(x, y float64) string {
	variable := n.Variable.Measure()
	approaches := n.Approaches.Measure()
	body := n.Body.Measure()
	arrowW := measureText("→", SmallFont).Width
	limW := measureText("lim", FontSize).Width
	subW := variable.Width + arrowW + approaches.Width

	blockW := math.Max(limW, subW)

	limSVG := text(x+(blockW-limW)*0.5, y, FontSize, "lim")
	subY := y + FontSize + 2
	varSVG := n.Variable.Render(x+(blockW-subW)*0.5, subY)
	arrowSVG := text(x+(blockW-subW)*0.5+variable.Width, subY, SmallFont, "→")
	approachesSVG := n.Approaches.Render(x+(blockW-subW)*0.5+variable.Width+arrowW, subY)

	limH := FontSize + SmallFont + 2
	bodyY := y + (limH-body.Height)*0.5
	if bodyY < y {
		bodyY = y
	}
	bodySVG := n.Body.Render(x+blockW+Padding, bodyY)

	return limSVG + varSVG + arrowSVG + approachesSVG + bodySVG
}

// ── DerivativeNode ────────────────────────────────────────────────────────────

func (n *DerivativeNode) Measure() BBox {
	body := n.Body.Measure()
	variable := n.Variable.Measure()
	dW := measureText("d", FontSize).Width
	w := math.Max(dW+body.Width, dW+variable.Width) + Padding
	h := body.Height + Padding*0.5 + BarThickness + Padding*0.5 + variable.Height
	return BBox{Width: w, Height: h, Baseline: body.Height + Padding*0.5 + BarThickness}
}
func (n *DerivativeNode) Render(x, y float64) string {
	body := n.Body.Measure()
	variable := n.Variable.Measure()
	bbox := n.Measure()
	dW := measureText("d", FontSize).Width

	// numerator: d + body
	numW := dW + body.Width
	numX := x + (bbox.Width-numW)*0.5
	dNumSVG := text(numX, y+(body.Baseline-FontSize), FontSize, "d")
	bodySVG := n.Body.Render(numX+dW, y)

	barY := y + body.Height + Padding*0.5
	bar := fmt.Sprintf(`<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="black" stroke-width="%.2f"/>`,
		x+Padding*0.25, barY, x+bbox.Width-Padding*0.25, barY, BarThickness)

	// denominator: d + variable
	denW := dW + variable.Width
	denX := x + (bbox.Width-denW)*0.5
	denY := barY + BarThickness + Padding*0.5
	dDenSVG := text(denX, denY, FontSize, "d")
	varSVG := n.Variable.Render(denX+dW, denY)

	return dNumSVG + bodySVG + bar + dDenSVG + varSVG
}

// ── MatrixNode ────────────────────────────────────────────────────────────────

func (n *MatrixNode) Measure() BBox {
	if len(n.Matrices) == 0 {
		return BBox{}
	}
	cols := len(n.Matrices[0])
	colWidths := make([]float64, cols)
	rowHeights := make([]float64, len(n.Matrices))

	for i, row := range n.Matrices {
		for j, cell := range row {
			b := cell.Measure()
			if b.Width > colWidths[j] {
				colWidths[j] = b.Width
			}
			if b.Height > rowHeights[i] {
				rowHeights[i] = b.Height
			}
		}
	}
	tw := 0.0
	for _, w := range colWidths {
		tw += w + ColPadding
	}
	th := 0.0
	for _, h := range rowHeights {
		th += h + RowPadding
	}
	return BBox{Width: tw + FontSize*2 + Padding*2, Height: th + RowPadding, Baseline: (th + RowPadding) / 2}
}

func (n *MatrixNode) Render(x, y float64) string {
	if len(n.Matrices) == 0 {
		return ""
	}
	cols := len(n.Matrices[0])
	rows := len(n.Matrices)
	colWidths := make([]float64, cols)
	rowHeights := make([]float64, rows)

	for i, row := range n.Matrices {
		for j, cell := range row {
			b := cell.Measure()
			if b.Width > colWidths[j] {
				colWidths[j] = b.Width
			}
			if b.Height > rowHeights[i] {
				rowHeights[i] = b.Height
			}
		}
	}
	th := 0.0
	for _, h := range rowHeights {
		th += h + RowPadding
	}
	tw := 0.0
	for _, w := range colWidths {
		tw += w + ColPadding
	}

	bracketH := th + RowPadding
	contentX := x + FontSize + Padding

	serW, sw := 6.0, 1.5
	rightEdge := x + tw + FontSize*2 + Padding*2
	result := fmt.Sprintf(
		`<path d="M%.2f,%.2f L%.2f,%.2f L%.2f,%.2f L%.2f,%.2f" fill="none" stroke="black" stroke-width="%.2f"/>`,
		x+serW, y, x, y, x, y+bracketH, x+serW, y+bracketH, sw)
	result += fmt.Sprintf(
		`<path d="M%.2f,%.2f L%.2f,%.2f L%.2f,%.2f L%.2f,%.2f" fill="none" stroke="black" stroke-width="%.2f"/>`,
		rightEdge-serW, y, rightEdge, y, rightEdge, y+bracketH, rightEdge-serW, y+bracketH, sw)

	curY := y + RowPadding
	for i, row := range n.Matrices {
		curX := contentX
		for j, cell := range row {
			result += cell.Render(curX, curY)
			curX += colWidths[j] + ColPadding
		}
		curY += rowHeights[i] + RowPadding
	}
	return result
}

// ── VectorNode ────────────────────────────────────────────────────────────────

func (n *VectorNode) Measure() BBox {
	mw, th := 0.0, 0.0
	for _, el := range n.Body {
		b := el.Measure()
		if b.Width > mw {
			mw = b.Width
		}
		th += b.Height + RowPadding
	}
	return BBox{Width: mw + FontSize*2 + Padding*2, Height: th + RowPadding, Baseline: (th + RowPadding) / 2}
}
func (n *VectorNode) Render(x, y float64) string {
	mw, th := 0.0, 0.0
	for _, el := range n.Body {
		b := el.Measure()
		if b.Width > mw {
			mw = b.Width
		}
		th += b.Height + RowPadding
	}

	bracketH := th + RowPadding
	contentX := x + FontSize + Padding

	serW, sw := 6.0, 1.5
	rightEdge := x + mw + FontSize*2 + Padding*2
	result := fmt.Sprintf(
		`<path d="M%.2f,%.2f L%.2f,%.2f L%.2f,%.2f L%.2f,%.2f" fill="none" stroke="black" stroke-width="%.2f"/>`,
		x+serW, y, x, y, x, y+bracketH, x+serW, y+bracketH, sw)
	result += fmt.Sprintf(
		`<path d="M%.2f,%.2f L%.2f,%.2f L%.2f,%.2f L%.2f,%.2f" fill="none" stroke="black" stroke-width="%.2f"/>`,
		rightEdge-serW, y, rightEdge, y, rightEdge, y+bracketH, rightEdge-serW, y+bracketH, sw)

	curY := y + RowPadding
	for _, el := range n.Body {
		b := el.Measure()
		result += el.Render(contentX+(mw-b.Width)*0.5, curY)
		curY += b.Height + RowPadding
	}
	return result
}

// ── TextNode ──────────────────────────────────────────────────────────────────

func (n *TextNode) Measure() BBox { return measureText(n.Content, FontSize) }
func (n *TextNode) Render(x, y float64) string {
	return fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f" font-family="sans-serif">%s</text>`,
		x, y+FontSize, FontSize, n.Content)
}

// ── TeXLabelNode ──────────────────────────────────────────────────────────────

var shorthands = map[string]string{
	"forall": "∀", "exists": "∃", "st": "∋", "implies": "⟹", "iff": "⟺",
	"eps": "ε", "delta": "δ", "lambda": "λ", "theta": "θ", "inf": "∞",
	"in": "∈", "notin": "∉", "subset": "⊂", "union": "∪", "intersect": "∩",
	"alpha": "α", "beta": "β", "gamma": "γ", "pi": "π", "sigma": "σ", "omega": "ω",
}

func (n *TeXLabelNode) Measure() BBox {
	w := 0.0
	for _, p := range n.Parts {
		s := p
		if v, ok := shorthands[p]; ok {
			s = v
		}
		w += measureText(s, FontSize).Width + Padding*0.5
	}
	return BBox{Width: w, Height: FontSize, Baseline: FontSize}
}
func (n *TeXLabelNode) Render(x, y float64) string {
	result, curX := "", x
	for _, p := range n.Parts {
		s := p
		if v, ok := shorthands[p]; ok {
			s = v
		}
		result += fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f" font-family="sans-serif">%s</text>`,
			curX, y+FontSize, FontSize, s)
		curX += measureText(s, FontSize).Width + Padding*0.5
	}
	return result
}

// ── PlotNode / ScatterNode ────────────────────────────────────────────────────

func (n *PlotNode) Measure() BBox { return BBox{Width: 400, Height: 300, Baseline: 300} }
func (n *PlotNode) Render(x, y float64) string {
	return fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="400" height="300" fill="none" stroke="black"/>`, x, y)
}
func (n *ScatterNode) Measure() BBox { return BBox{Width: 400, Height: 300, Baseline: 300} }
func (n *ScatterNode) Render(x, y float64) string {
	return fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="400" height="300" fill="none" stroke="black"/>`, x, y)
}
