// Copyright 2018 Google Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package linechart

import (
	"fmt"
	"math"

	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/widgets/linechart/internal/axes"
	"github.com/mum4k/termdash/widgets/linechart/internal/zoom"
)

// options.go contains configurable options for LineChart.

// Option is used to provide options to New().
type Option interface {
	// set sets the provided option.
	set(*options)
}

// options stores the provided options.
type options struct {
	axesCellOpts        []cell.Option
	xLabelCellOpts      []cell.Option
	xLabelOrientation   axes.LabelOrientation
	yLabelCellOpts      []cell.Option
	thresholdLine       *thresholdLine
	brailleOnly         bool
	xAxisUnscaled       bool
	yAxisMode           axes.YScaleMode
	yAxisCustomScale    *customScale
	yAxisValueFormatter ValueFormatter
	downsampler         downsamplerMode
	zoomHightlightColor cell.Color
	zoomStepPercent     int
}

// validate validates the provided options.
func (o *options) validate() error {
	if o.yAxisCustomScale != nil {
		if math.IsNaN(o.yAxisCustomScale.min) || math.IsNaN(o.yAxisCustomScale.max) {
			return fmt.Errorf("both the min(%v) and the max(%v) provided as custom Y scale must be valid numbers", o.yAxisCustomScale.min, o.yAxisCustomScale.max)
		}
		if o.yAxisMode == axes.YScaleModeFixed && (math.IsInf(o.yAxisCustomScale.min, 0) || math.IsInf(o.yAxisCustomScale.max, 0)) {
			return fmt.Errorf("the fixed Y scale bounds must be finite, got min(%v) and max(%v)", o.yAxisCustomScale.min, o.yAxisCustomScale.max)
		}
		if o.yAxisCustomScale.min >= o.yAxisCustomScale.max {
			return fmt.Errorf("the min(%v) must be less than the max(%v) provided as custom Y scale", o.yAxisCustomScale.min, o.yAxisCustomScale.max)
		}
	}
	if got, min, max := o.zoomStepPercent, 1, 100; got < min || got > max {
		return fmt.Errorf("invalid ZoomStepPercent %d, must be in range %d <= value <= %d", got, min, max)
	}
	return nil
}

// newOptions returns a new options instance.
func newOptions(opts ...Option) *options {
	opt := &options{
		zoomHightlightColor: cell.ColorNumber(235),
		zoomStepPercent:     zoom.DefaultScrollStep,
	}
	for _, o := range opts {
		o.set(opt)
	}
	return opt
}

// option implements Option.
type option func(*options)

// set implements Option.set.
func (o option) set(opts *options) {
	o(opts)
}

// AxesCellOpts set the cell options for the X and Y axes.
func AxesCellOpts(co ...cell.Option) Option {
	return option(func(opts *options) {
		opts.axesCellOpts = co
	})
}

// XLabelCellOpts set the cell options for the labels on the X axis.
func XLabelCellOpts(co ...cell.Option) Option {
	return option(func(opts *options) {
		opts.xLabelCellOpts = co
	})
}

// XLabelsVertical makes the labels under the X axis flow vertically.
// Defaults to labels that flow horizontally.
func XLabelsVertical() Option {
	return option(func(opts *options) {
		opts.xLabelOrientation = axes.LabelOrientationVertical
	})
}

// XLabelsHorizontal makes the labels under the X axis flow horizontally.
// This is the default option.
func XLabelsHorizontal() Option {
	return option(func(opts *options) {
		opts.xLabelOrientation = axes.LabelOrientationHorizontal
	})
}

// YLabelCellOpts set the cell options for the labels on the Y axis.
func YLabelCellOpts(co ...cell.Option) Option {
	return option(func(opts *options) {
		opts.yLabelCellOpts = co
	})
}

// YAxisAdaptive makes the Y axis adapt its base value depending on the
// provided series.
// Without this option, the Y axis always starts at the zero value regardless of
// values available in the series.
// When this option is specified and the series don't contain value zero, the Y
// axis will be adapted to the minimum value for all-positive series or the
// maximum value for all-negative series. The Y axis still starts at the zero
// value if the series contain both positive and negative values.
// YAxisAdaptive has no effect when YAxisCustomScaleFixed is set.
func YAxisAdaptive() Option {
	return option(func(opts *options) {
		if opts.yAxisMode != axes.YScaleModeFixed {
			opts.yAxisMode = axes.YScaleModeAdaptive
		}
	})
}

// customScale stores the bounds supplied by the custom Y scale options.
type customScale struct {
	min, max float64
}

// thresholdLine stores the horizontal guide rendered across the chart.
type thresholdLine struct {
	value    float64
	cellOpts []cell.Option
}

// downsamplerMode determines how line series are reduced before drawing.
type downsamplerMode int

const (
	// downsamplerModeNone keeps every point in the visible series.
	downsamplerModeNone downsamplerMode = iota
	// downsamplerModeLTTB uses Largest-Triangle-Three-Buckets downsampling.
	downsamplerModeLTTB
)

// YAxisCustomScale when provided, the scale of the Y axis will be based on the
// specified minimum and maximum value instead of determining those from the
// LineChart series. Useful to visually stabilize the Y axis for LineChart
// applications that continuously feed values.
// The default behavior is to continuously determine the minimum and maximum
// value from the series before drawing the LineChart.
// Even when this option is provided, the LineChart would still rescale the Y
// axis if a value is encountered that is outside of the range specified here,
// i.e. smaller than the minimum or larger than the maximum.
// Both the minimum and the maximum must be valid numbers and the minimum must
// be smaller than the maximum.
//
// Providing this option also sets YAxisAdaptive.
func YAxisCustomScale(min, max float64) Option {
	return option(func(opts *options) {
		opts.yAxisCustomScale = &customScale{
			min: min,
			max: max,
		}
		opts.yAxisMode = axes.YScaleModeAdaptive
	})
}

// YAxisCustomScaleFixed fixes the Y axis to the inclusive range [min, max].
// Samples outside this range leave gaps in the line, and a ThresholdLine
// outside it is hidden. Both bounds must be finite and min must be less than max.
func YAxisCustomScaleFixed(min, max float64) Option {
	return option(func(opts *options) {
		opts.yAxisCustomScale = &customScale{min: min, max: max}
		opts.yAxisMode = axes.YScaleModeFixed
	})
}

// XAxisUnscaled when provided, stops the LineChart from rescaling the X axis
// when it can't fit all the values in the series, instead the LineCharts only
// displays the last n values that fit into its width. This is useful to create
// an impression of values rolling through the linechart right to left. Note
// that this results in hiding of values from the beginning of the series
// that didn't fit completely and might hide some shorter series as this
// effectively makes the X axis start at a non-zero value.
//
// The default behavior is to rescale the X axis to display all the values.
// This option takes no effect if all the values on the series fit into the
// LineChart area.
func XAxisUnscaled() Option {
	return option(func(opts *options) {
		opts.xAxisUnscaled = true
	})
}

// BrailleOnly makes the LineChart dedicate the full widget area to the
// braille plot, skipping the rendered X/Y axes and their labels.
//
// This maximizes the drawable resolution and is useful for dense telemetry
// displays where the surrounding container already provides context.
func BrailleOnly() Option {
	return option(func(opts *options) {
		opts.brailleOnly = true
	})
}

// ThresholdLine draws a horizontal guide across the plotted area at the
// provided Y value. With YAxisCustomScaleFixed, the line is visible only
// within the inclusive bounds.
//
// This is useful for alarm and watermark displays where callers want a stable
// visual threshold without managing a second synthetic series.
func ThresholdLine(value float64, co ...cell.Option) Option {
	return option(func(opts *options) {
		opts.thresholdLine = &thresholdLine{
			value:    value,
			cellOpts: co,
		}
	})
}

// DownsampleLTTB enables Largest-Triangle-Three-Buckets downsampling for
// visible series that exceed the current braille pixel capacity.
//
// When enabled, the LineChart preserves peaks and overall shape more
// accurately than naive point dropping while still drawing efficiently.
func DownsampleLTTB() Option {
	return option(func(opts *options) {
		opts.downsampler = downsamplerModeLTTB
	})
}

// ZoomHightlightColor sets the background color of the area that is selected
// with mouse in order to zoom the linechart.
// Defaults to color number 235.
func ZoomHightlightColor(c cell.Color) Option {
	return option(func(opts *options) {
		opts.zoomHightlightColor = c
	})
}

// ZoomStepPercent sets the zooming step on each mouse scroll event as the
// percentage of the size of the X axis.
// The value must be in range 0 < value <= 100.
// Defaults to zoom.DefaultScrollStep.
func ZoomStepPercent(perc int) Option {
	return option(func(opts *options) {
		opts.zoomStepPercent = perc
	})
}

// YAxisFormattedValues sets a value formatter for the Y axis values.
// If a formatter is set, it will format the values with the desired
// ValueFormatter and will use the retuning string from the formatter
// instead of the numeric value to represent this value on the Y axis.
func YAxisFormattedValues(vfmt ValueFormatter) Option {
	return option(func(opts *options) {
		opts.yAxisValueFormatter = vfmt
	})
}

// ValueFormatter will be used to format values onto string based
// representation.
// The received float64 value could be a math.NaN value.
type ValueFormatter func(value float64) string
