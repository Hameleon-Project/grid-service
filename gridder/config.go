package gridder

import (
	"image/color"
)

const (
	defaultGridWidth             = 500 * 2
	defaultGridHeight            = 500
	defaultGridMarginWidth       = 0
	defaultGridLineStrokeWidth   = 2.0
	defaultGridBorderStrokeWidth = 4.0

	defaultLineLength      = 10.0
	defaultLineStrokeWidth = 1.0

	defaultCircleRadius      = 10.0
	defaultCircleStrokeWidth = 1.0

	defaultRectangleWidth       = 20.0
	defaultRectangleHeight      = 20.0
	defaultRectangleStrokeWidth = 1.0
)

var (
	defaultGridBackgroundColor = color.White
	defaultGridBorderColor     = color.Black
	defaultGridLineColor       = color.NRGBA{R: 0, G: 0, B: 0, A: 255 / 4}

	defaultStringColor    = color.Gray{}
	defaultLineColor      = color.Gray{}
	defaultCircleColor    = color.Gray{}
	defaultRectangleColor = color.NRGBA{R: 0, G: 0, B: 0, A: 255 / 2}
)

type ImageConfig struct {
	Width  int
	Height int
	Name   string
}

func (g *ImageConfig) GetWidth() int {
	if g.Width <= 0 {
		return defaultGridWidth
	}
	return g.Width
}

func (g *ImageConfig) GetHeight() int {
	if g.Height <= 0 {
		return defaultGridHeight
	}
	return g.Height
}

func (g *ImageConfig) GetName() string {
	return g.Name
}

type GridConfig struct {
	Rows              int
	Columns           int
	MarginWidth       int
	LineDashes        float64
	LineStrokeWidth   float64
	BorderDashes      float64
	BorderStrokeWidth float64
	LineColor         color.Color
	BorderColor       color.Color
	BackgroundColor   color.Color
}

func (g *GridConfig) GetWidth(imageWidth int) int {
	return imageWidth - g.GetMarginWidth()*2
}

func (g *GridConfig) GetHeight(imageHeight int) int {
	return imageHeight - g.GetMarginWidth()*2
}

func (g *GridConfig) GetMarginWidth() int {
	if g.MarginWidth < 0 {
		return defaultGridMarginWidth
	}
	return g.MarginWidth
}

func (g *GridConfig) GetLineDashes() float64 {
	return g.LineDashes
}

func (g *GridConfig) GetLineStrokeWidth() float64 {
	if g.LineStrokeWidth < 0 {
		return defaultGridLineStrokeWidth
	}
	return g.LineStrokeWidth
}

func (g *GridConfig) GetBorderDashes() float64 {
	return g.BorderDashes
}

func (g *GridConfig) GetBorderStrokeWidth() float64 {
	if g.BorderStrokeWidth < 0 {
		return defaultGridBorderStrokeWidth
	}
	return g.BorderStrokeWidth
}

func (g *GridConfig) GetLineColor() color.Color {
	if g.LineColor == nil {
		return defaultGridLineColor
	}
	return g.LineColor
}

func (g *GridConfig) GetBorderColor() color.Color {
	if g.BorderColor == nil {
		return defaultGridBorderColor
	}
	return g.BorderColor
}

func (g *GridConfig) GetBackgroundColor() color.Color {
	if g.BackgroundColor == nil {
		return defaultGridBackgroundColor
	}
	return g.BackgroundColor
}

func (g *GridConfig) GetRows() int {
	if g.Rows < 0 {
		return 0
	}
	return g.Rows
}

func (g *GridConfig) GetColumns() int {
	if g.Columns < 0 {
		return 0
	}
	return g.Columns
}

type PathConfig struct {
	StrokeWidth float64
	Dashes      float64
	Color       color.Color
}

func (g *PathConfig) GetStrokeWidth() float64 {
	if g.StrokeWidth <= 0 {
		return defaultLineStrokeWidth
	}
	return g.StrokeWidth
}

func (g *PathConfig) GetColor() color.Color {
	if g.Color == nil {
		return defaultLineColor
	}
	return g.Color
}

func (g *PathConfig) GetDashes() float64 {
	return g.Dashes
}

type LineConfig struct {
	Length      float64
	Rotate      float64
	StrokeWidth float64
	Dashes      float64
	Color       color.Color
}

func (g *LineConfig) GetLength() float64 {
	if g.Length <= 0 {
		return defaultLineLength
	}
	return g.Length
}

func (g *LineConfig) GetRotate() float64 {
	return g.Rotate
}

func (g *LineConfig) GetStrokeWidth() float64 {
	if g.StrokeWidth <= 0 {
		return defaultLineStrokeWidth
	}
	return g.StrokeWidth
}

func (g *LineConfig) GetColor() color.Color {
	if g.Color == nil {
		return defaultLineColor
	}
	return g.Color
}

func (g *LineConfig) GetDashes() float64 {
	return g.Dashes
}

type CircleConfig struct {
	Radius      float64
	Color       color.Color
	Dashes      float64
	Stroke      bool
	StrokeWidth float64
}

func (g *CircleConfig) GetRadius() float64 {
	if g.Radius <= 0 {
		return defaultCircleRadius
	}
	return g.Radius
}

func (g *CircleConfig) GetDashes() float64 {
	return g.Dashes
}

func (g *CircleConfig) GetColor() color.Color {
	if g.Color == nil {
		return defaultCircleColor
	}
	return g.Color
}

func (g *CircleConfig) IsStroke() bool {
	return g.Stroke
}

func (g *CircleConfig) GetStrokeWidth() float64 {
	if g.StrokeWidth <= 0 {
		return defaultCircleStrokeWidth
	}
	return g.StrokeWidth
}

type RectangleConfig struct {
	Width       float64
	Height      float64
	Rotate      float64
	Dashes      float64
	Color       color.Color
	Stroke      bool
	StrokeWidth float64
}

func (g *RectangleConfig) GetWidth() float64 {
	if g.Width <= 0 {
		return defaultRectangleWidth
	}
	return g.Width
}

func (g *RectangleConfig) GetHeight() float64 {
	if g.Height <= 0 {
		return defaultRectangleHeight
	}
	return g.Height
}

func (g *RectangleConfig) GetRotate() float64 {
	return g.Rotate
}

func (g *RectangleConfig) GetDashes() float64 {
	return g.Dashes
}

func (g *RectangleConfig) GetColor() color.Color {
	if g.Color == nil {
		return defaultRectangleColor
	}
	return g.Color
}

func (g *RectangleConfig) IsStroke() bool {
	return g.Stroke
}

func (g *RectangleConfig) GetStrokeWidth() float64 {
	if g.StrokeWidth <= 0 {
		return defaultRectangleStrokeWidth
	}
	return g.StrokeWidth
}

type StringConfig struct {
	Rotate float64
	Color  color.Color
}

func (g *StringConfig) GetRotate() float64 {
	return g.Rotate
}

func (g *StringConfig) GetColor() color.Color {
	if g.Color == nil {
		return defaultStringColor
	}
	return g.Color
}

func getFirstRectangleConfig(configs ...RectangleConfig) RectangleConfig {
	if len(configs) == 0 {
		return RectangleConfig{}
	}
	return configs[0]
}

func getFirstCircleConfig(configs ...CircleConfig) CircleConfig {
	if len(configs) == 0 {
		return CircleConfig{}
	}
	return configs[0]
}

func getFirstPathConfig(configs ...PathConfig) PathConfig {
	if len(configs) == 0 {
		return PathConfig{}
	}
	return configs[0]
}

func getFirstLineConfig(configs ...LineConfig) LineConfig {
	if len(configs) == 0 {
		return LineConfig{}
	}
	return configs[0]
}

func getFirstStringConfig(configs ...StringConfig) StringConfig {
	if len(configs) == 0 {
		return StringConfig{}
	}
	return configs[0]
}
