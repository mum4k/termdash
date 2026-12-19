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
	"image"
	"math"
	"testing"

	"github.com/kylelemons/godebug/pretty"
	"github.com/mum4k/termdash/cell"
	"github.com/mum4k/termdash/mouse"
	"github.com/mum4k/termdash/private/canvas"
	"github.com/mum4k/termdash/private/canvas/braille/testbraille"
	"github.com/mum4k/termdash/private/canvas/testcanvas"
	"github.com/mum4k/termdash/private/draw"
	"github.com/mum4k/termdash/private/draw/testdraw"
	"github.com/mum4k/termdash/private/faketerm"
	"github.com/mum4k/termdash/terminal/terminalapi"
	"github.com/mum4k/termdash/widgetapi"
)

func TestLineChartDraws(t *testing.T) {
	tests := []struct {
		desc         string
		canvas       image.Rectangle
		meta         *widgetapi.Meta
		opts         []Option
		writes       func(*LineChart) error
		want         func(size image.Point) *faketerm.Terminal
		wantCapacity int
		wantErr      bool
		wantWriteErr bool
		wantDrawErr  bool
	}{
		{
			desc:   "fails with scroll step too low",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				ZoomStepPercent(0),
			},
			wantErr: true,
		},
		{
			desc:   "fails with scroll step too high",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				ZoomStepPercent(101),
			},
			wantErr: true,
		},
		{
			desc:   "fails with custom scale where min is NaN",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				YAxisCustomScale(math.NaN(), 1),
			},
			wantErr: true,
		},
		{
			desc:   "fails with custom scale where max is NaN",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				YAxisCustomScale(0, math.NaN()),
			},
			wantErr: true,
		},
		{
			desc:   "fails with custom scale where min > max",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				YAxisCustomScale(1, 0),
			},
			wantErr: true,
		},
		{
			desc:   "fails with custom scale where min == max",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				YAxisCustomScale(1, 1),
			},
			wantErr: true,
		},
		{
			desc:    "rejects an infinite bound for a fixed scale",
			canvas:  image.Rect(0, 0, 3, 4),
			opts:    []Option{YAxisCustomScaleFixed(-20, math.Inf(1))},
			wantErr: true,
		},
		{
			desc:    "rejects equal bounds for a fixed scale",
			canvas:  image.Rect(0, 0, 3, 4),
			opts:    []Option{YAxisCustomScaleFixed(20, 20)},
			wantErr: true,
		},
		{
			desc:   "series fails without name for the series",
			canvas: image.Rect(0, 0, 3, 4),
			writes: func(lc *LineChart) error {
				return lc.Series("", nil)
			},
			wantWriteErr: true,
		},
		{
			desc:   "series fails when custom label has negative key",
			canvas: image.Rect(0, 0, 3, 4),
			writes: func(lc *LineChart) error {
				return lc.Series("series", nil, SeriesXLabels(map[int]string{-1: "text"}))
			},
			wantWriteErr: true,
		},
		{
			desc:   "series fails when custom label has empty value",
			canvas: image.Rect(0, 0, 3, 4),
			writes: func(lc *LineChart) error {
				return lc.Series("series", nil, SeriesXLabels(map[int]string{1: ""}))
			},
			wantWriteErr: true,
		},
		{
			desc:   "draws resize needed character when canvas is smaller than requested",
			canvas: image.Rect(0, 0, 1, 1),
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				testdraw.MustResizeNeeded(c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:         "empty without series",
			canvas:       image.Rect(0, 0, 3, 4),
			wantCapacity: 2,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{1, 0}, End: image.Point{1, 2}},
					{Start: image.Point{1, 2}, End: image.Point{2, 2}},
				}
				testdraw.MustHVLines(c, lines)

				// Zero value labels.
				testdraw.MustText(c, "0", image.Point{0, 1})
				testdraw.MustText(c, "0", image.Point{2, 3})

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "empty with just one point",
			canvas: image.Rect(0, 0, 3, 4),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{1})
			},
			wantCapacity: 2,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{1, 0}, End: image.Point{1, 2}},
					{Start: image.Point{1, 2}, End: image.Point{2, 2}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "…", image.Point{0, 0})
				testdraw.MustText(c, "0", image.Point{0, 1})
				testdraw.MustText(c, "0", image.Point{2, 3})

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "sets axes cell options",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				AxesCellOpts(
					cell.BgColor(cell.ColorRed),
					cell.FgColor(cell.ColorGreen),
				),
			},
			wantCapacity: 2,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{1, 0}, End: image.Point{1, 2}},
					{Start: image.Point{1, 2}, End: image.Point{2, 2}},
				}
				testdraw.MustHVLines(c, lines, draw.HVLineCellOpts(cell.BgColor(cell.ColorRed), cell.FgColor(cell.ColorGreen)))

				// Zero value labels.
				testdraw.MustText(c, "0", image.Point{0, 1})
				testdraw.MustText(c, "0", image.Point{2, 3})

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "sets label cell options",
			canvas: image.Rect(0, 0, 3, 4),
			opts: []Option{
				XLabelCellOpts(
					cell.BgColor(cell.ColorYellow),
					cell.FgColor(cell.ColorBlue),
				),
				YLabelCellOpts(
					cell.BgColor(cell.ColorRed),
					cell.FgColor(cell.ColorGreen),
				),
			},
			wantCapacity: 2,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{1, 0}, End: image.Point{1, 2}},
					{Start: image.Point{1, 2}, End: image.Point{2, 2}},
				}
				testdraw.MustHVLines(c, lines)

				// Zero value labels.
				testdraw.MustText(c, "0", image.Point{0, 1}, draw.TextCellOpts(cell.BgColor(cell.ColorRed), cell.FgColor(cell.ColorGreen)))
				testdraw.MustText(c, "0", image.Point{2, 3}, draw.TextCellOpts(cell.BgColor(cell.ColorYellow), cell.FgColor(cell.ColorBlue)))

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "two Y and X labels",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "fixed positive bounds and a threshold with downsampling",
			opts: []Option{
				YAxisCustomScaleFixed(10, 20),
				ThresholdLine(15, cell.FgColor(cell.ColorRed)),
				DownsampleLTTB(),
			},
			canvas: image.Rect(0, 0, 11, 10),
			writes: func(lc *LineChart) error {
				// More samples than the 16 available Braille columns.
				values := make([]float64, 20)
				for i := range values {
					values[i] = 20
				}
				return lc.Series("first", values)
			},
			wantCapacity: 16,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())
				testdraw.MustHVLines(c, []draw.HVLine{
					{Start: image.Pt(2, 0), End: image.Pt(2, 8)},
					{Start: image.Pt(2, 8), End: image.Pt(10, 8)},
				})
				testdraw.MustText(c, "10", image.Pt(0, 7))
				testdraw.MustText(c, "20", image.Pt(0, 0))
				testdraw.MustText(c, "0", image.Pt(3, 9))
				testdraw.MustText(c, "10", image.Pt(7, 9))

				bc := testbraille.MustNew(image.Rect(3, 0, 11, 8))
				testdraw.MustBrailleLine(bc, image.Pt(0, 0), image.Pt(15, 0))
				testdraw.MustBrailleLine(bc, image.Pt(0, 15), image.Pt(15, 15), draw.BrailleLineCellOpts(cell.FgColor(cell.ColorRed)))
				testbraille.MustCopyTo(bc, c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "custom Y scale, zero based positive, values fit",
			opts: []Option{
				YAxisCustomScale(0, 200),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 26,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{6, 0}, End: image.Point{6, 8}},
					{Start: image.Point{6, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{5, 7})
				testdraw.MustText(c, "103.36", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{7, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(7, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{25, 16})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "custom Y scale, zero based negative, values fit",
			opts: []Option{
				YAxisCustomScale(-200, 0),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, -200})
			},
			wantCapacity: 26,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{6, 0}, End: image.Point{6, 8}},
					{Start: image.Point{6, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "-200", image.Point{2, 7})
				testdraw.MustText(c, "-96.64", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{7, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(7, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 0}, image.Point{25, 31})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "custom Y scale, negative and positive, values fit",
			opts: []Option{
				YAxisCustomScale(-200, 200),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 30,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "-200", image.Point{0, 7})
				testdraw.MustText(c, "6.57", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{5, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 16}, image.Point{29, 8})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "custom Y scale, negative only, values fit",
			opts: []Option{
				YAxisCustomScale(-200, -100),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{-200, -100})
			},
			wantCapacity: 24,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{7, 0}, End: image.Point{7, 8}},
					{Start: image.Point{7, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "-200", image.Point{3, 7})
				testdraw.MustText(c, "-148.32", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{8, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(8, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{23, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "custom Y scale, negative and positive, values don't fit so adjusted",
			opts: []Option{
				YAxisCustomScale(-200, 200),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{-400, 400})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "-400", image.Point{1, 7})
				testdraw.MustText(c, "12.96", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "draws anchored Y axis",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{1600, 1900})
			},
			wantCapacity: 26,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{6, 0}, End: image.Point{6, 8}},
					{Start: image.Point{6, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{5, 7})
				testdraw.MustText(c, "980.80", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{7, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(7, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 5}, image.Point{25, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "draws adaptive Y axis",
			opts: []Option{
				YAxisAdaptive(),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{1600, 1900})
			},
			wantCapacity: 24,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{7, 0}, End: image.Point{7, 8}},
					{Start: image.Point{7, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "1600", image.Point{3, 7})
				testdraw.MustText(c, "1754.88", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{8, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(8, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{23, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "custom X labels, horizontal by default",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100}, SeriesXLabels(map[int]string{
					0: "start",
					1: "end",
				}))
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "start", image.Point{6, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "custom X labels, horizontal with option",
			opts: []Option{
				XLabelsHorizontal(),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100}, SeriesXLabels(map[int]string{
					0: "start",
					1: "end",
				}))
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "start", image.Point{6, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "custom X labels, vertical",
			opts: []Option{
				XLabelsVertical(),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100}, SeriesXLabels(map[int]string{
					0: "start",
					1: "end",
				}))
			},
			wantCapacity: 26,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{6, 0}, End: image.Point{6, 4}},
					{Start: image.Point{6, 4}, End: image.Point{19, 4}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{5, 3})
				testdraw.MustText(c, "80.040", image.Point{0, 0})
				testdraw.MustVerticalText(c, "start", image.Point{7, 5})
				testdraw.MustVerticalText(c, "end", image.Point{19, 5})

				// Braille line.
				graphAr := image.Rect(7, 0, 20, 4)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 15}, image.Point{25, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "sets series cell options",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100}, SeriesCellOpts(cell.BgColor(cell.ColorRed), cell.FgColor(cell.ColorGreen)))
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0}, draw.BrailleLineCellOpts(cell.BgColor(cell.ColorRed), cell.FgColor(cell.ColorGreen)))
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "multiple Y and X labels",
			canvas: image.Rect(0, 0, 20, 11),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 50, 100})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 9}},
					{Start: image.Point{5, 9}, End: image.Point{19, 9}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 8})
				testdraw.MustText(c, "45.76", image.Point{0, 4})
				testdraw.MustText(c, "91.52", image.Point{0, 0})
				testdraw.MustText(c, "0", image.Point{6, 10})
				testdraw.MustText(c, "1", image.Point{12, 10})
				testdraw.MustText(c, "2", image.Point{19, 10})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 9)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 35}, image.Point{13, 18})
				testdraw.MustBrailleLine(bc, image.Point{13, 18}, image.Point{27, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "Y labels are trimmed",
			canvas: image.Rect(0, 0, 5, 4),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 2,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{3, 0}, End: image.Point{3, 2}},
					{Start: image.Point{3, 2}, End: image.Point{4, 2}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{2, 1})
				testdraw.MustText(c, "57…", image.Point{0, 0})
				testdraw.MustText(c, "0", image.Point{4, 3})

				// Braille line.
				graphAr := image.Rect(4, 0, 5, 2)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 7}, image.Point{1, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "draw multiple series",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 50, 100}); err != nil {
					return err
				}
				return lc.Series("second", []float64{100, 0})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{12, 9})
				testdraw.MustText(c, "2", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{27, 0})
				testdraw.MustBrailleLine(bc, image.Point{0, 0}, image.Point{13, 31})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "draw multiple series with different cell options, last series wins where they cross",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 50, 100}, SeriesCellOpts(cell.FgColor(cell.ColorRed))); err != nil {
					return err
				}
				return lc.Series("second", []float64{100, 0}, SeriesCellOpts(cell.FgColor(cell.ColorBlue)))
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{12, 9})
				testdraw.MustText(c, "2", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{27, 0}, draw.BrailleLineCellOpts(cell.FgColor(cell.ColorRed)))
				testdraw.MustBrailleLine(bc, image.Point{0, 0}, image.Point{13, 31}, draw.BrailleLineCellOpts(cell.FgColor(cell.ColorBlue)))
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "draw multiple series, the second has smaller scale than the first",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 50, 100}); err != nil {
					return err
				}
				return lc.Series("second", []float64{10, 20})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{12, 9})
				testdraw.MustText(c, "2", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{13, 16})
				testdraw.MustBrailleLine(bc, image.Point{13, 16}, image.Point{27, 0})
				testdraw.MustBrailleLine(bc, image.Point{0, 28}, image.Point{13, 25})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "draw multiple series, the second has larger scale than the first",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 50, 100}); err != nil {
					return err
				}
				return lc.Series("second", []float64{-10, 200})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "-10", image.Point{2, 7})
				testdraw.MustText(c, "98.48", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{12, 9})
				testdraw.MustText(c, "2", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 30}, image.Point{13, 22})
				testdraw.MustBrailleLine(bc, image.Point{13, 22}, image.Point{27, 15})
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{13, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "more values than capacity, X rescales",
			canvas: image.Rect(0, 0, 11, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19})
			},
			wantCapacity: 12,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{10, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "9.92", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{5, 9})
				testdraw.MustText(c, "14", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 11, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{1, 29})
				testdraw.MustBrailleLine(bc, image.Point{1, 29}, image.Point{1, 28})
				testdraw.MustBrailleLine(bc, image.Point{1, 28}, image.Point{2, 26})
				testdraw.MustBrailleLine(bc, image.Point{2, 26}, image.Point{2, 25})
				testdraw.MustBrailleLine(bc, image.Point{2, 25}, image.Point{3, 23})
				testdraw.MustBrailleLine(bc, image.Point{3, 23}, image.Point{3, 21})
				testdraw.MustBrailleLine(bc, image.Point{3, 21}, image.Point{4, 20})
				testdraw.MustBrailleLine(bc, image.Point{4, 20}, image.Point{5, 18})
				testdraw.MustBrailleLine(bc, image.Point{5, 18}, image.Point{5, 16})
				testdraw.MustBrailleLine(bc, image.Point{5, 16}, image.Point{6, 15})
				testdraw.MustBrailleLine(bc, image.Point{6, 15}, image.Point{6, 13})
				testdraw.MustBrailleLine(bc, image.Point{6, 13}, image.Point{7, 12})
				testdraw.MustBrailleLine(bc, image.Point{7, 12}, image.Point{8, 10})
				testdraw.MustBrailleLine(bc, image.Point{8, 10}, image.Point{8, 8})
				testdraw.MustBrailleLine(bc, image.Point{8, 8}, image.Point{9, 7})
				testdraw.MustBrailleLine(bc, image.Point{9, 7}, image.Point{9, 5})
				testdraw.MustBrailleLine(bc, image.Point{9, 5}, image.Point{10, 4})
				testdraw.MustBrailleLine(bc, image.Point{10, 4}, image.Point{10, 2})
				testdraw.MustBrailleLine(bc, image.Point{10, 2}, image.Point{11, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "more values than capacity, X unscaled",
			opts: []Option{
				XAxisUnscaled(),
			},
			canvas: image.Rect(0, 0, 11, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19})
			},
			wantCapacity: 12,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{10, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "9.92", image.Point{0, 3})
				testdraw.MustText(c, "8", image.Point{5, 9})
				testdraw.MustText(c, "16", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 11, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 18}, image.Point{1, 16})
				testdraw.MustBrailleLine(bc, image.Point{1, 16}, image.Point{2, 15})
				testdraw.MustBrailleLine(bc, image.Point{2, 15}, image.Point{3, 13})
				testdraw.MustBrailleLine(bc, image.Point{3, 13}, image.Point{4, 12})
				testdraw.MustBrailleLine(bc, image.Point{4, 12}, image.Point{5, 10})
				testdraw.MustBrailleLine(bc, image.Point{5, 10}, image.Point{6, 8})
				testdraw.MustBrailleLine(bc, image.Point{6, 8}, image.Point{7, 7})
				testdraw.MustBrailleLine(bc, image.Point{7, 7}, image.Point{8, 5})
				testdraw.MustBrailleLine(bc, image.Point{8, 5}, image.Point{9, 4})
				testdraw.MustBrailleLine(bc, image.Point{9, 4}, image.Point{10, 2})
				testdraw.MustBrailleLine(bc, image.Point{10, 2}, image.Point{11, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "more values than capacity, X unscaled, hides shorter series",
			opts: []Option{
				XAxisUnscaled(),
			},
			canvas: image.Rect(0, 0, 11, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19}); err != nil {
					return err
				}
				return lc.Series("shorter", []float64{8, 7, 6, 5, 4, 3, 2, 1, 0})
			},
			wantCapacity: 12,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{10, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "9.92", image.Point{0, 3})
				testdraw.MustText(c, "8", image.Point{5, 9})
				testdraw.MustText(c, "16", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 11, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 18}, image.Point{1, 16})
				testdraw.MustBrailleLine(bc, image.Point{1, 16}, image.Point{2, 15})
				testdraw.MustBrailleLine(bc, image.Point{2, 15}, image.Point{3, 13})
				testdraw.MustBrailleLine(bc, image.Point{3, 13}, image.Point{4, 12})
				testdraw.MustBrailleLine(bc, image.Point{4, 12}, image.Point{5, 10})
				testdraw.MustBrailleLine(bc, image.Point{5, 10}, image.Point{6, 8})
				testdraw.MustBrailleLine(bc, image.Point{6, 8}, image.Point{7, 7})
				testdraw.MustBrailleLine(bc, image.Point{7, 7}, image.Point{8, 5})
				testdraw.MustBrailleLine(bc, image.Point{8, 5}, image.Point{9, 4})
				testdraw.MustBrailleLine(bc, image.Point{9, 4}, image.Point{10, 2})
				testdraw.MustBrailleLine(bc, image.Point{10, 2}, image.Point{11, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "more values than capacity, X unscaled, shorter series displayed partially",
			opts: []Option{
				XAxisUnscaled(),
			},
			canvas: image.Rect(0, 0, 11, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19}); err != nil {
					return err
				}
				return lc.Series("shorter", []float64{9, 8, 7, 6, 5, 4, 3, 2, 1, 0})
			},
			wantCapacity: 12,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{10, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "9.92", image.Point{0, 3})
				testdraw.MustText(c, "8", image.Point{5, 9})
				testdraw.MustText(c, "16", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 11, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 18}, image.Point{1, 16})
				testdraw.MustBrailleLine(bc, image.Point{1, 16}, image.Point{2, 15})
				testdraw.MustBrailleLine(bc, image.Point{2, 15}, image.Point{3, 13})
				testdraw.MustBrailleLine(bc, image.Point{3, 13}, image.Point{4, 12})
				testdraw.MustBrailleLine(bc, image.Point{4, 12}, image.Point{5, 10})
				testdraw.MustBrailleLine(bc, image.Point{5, 10}, image.Point{6, 8})
				testdraw.MustBrailleLine(bc, image.Point{6, 8}, image.Point{7, 7})
				testdraw.MustBrailleLine(bc, image.Point{7, 7}, image.Point{8, 5})
				testdraw.MustBrailleLine(bc, image.Point{8, 5}, image.Point{9, 4})
				testdraw.MustBrailleLine(bc, image.Point{9, 4}, image.Point{10, 2})
				testdraw.MustBrailleLine(bc, image.Point{10, 2}, image.Point{11, 0})
				testdraw.MustBrailleLine(bc, image.Point{0, 29}, image.Point{1, 31})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "values fit capacity, X unscaled takes no effect",
			opts: []Option{
				XAxisUnscaled(),
			},
			canvas: image.Rect(0, 0, 11, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11})
			},
			wantCapacity: 12,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{10, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "5.76", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{5, 9})
				testdraw.MustText(c, "8", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 11, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{1, 28})
				testdraw.MustBrailleLine(bc, image.Point{1, 28}, image.Point{2, 25})
				testdraw.MustBrailleLine(bc, image.Point{2, 25}, image.Point{3, 23})
				testdraw.MustBrailleLine(bc, image.Point{3, 23}, image.Point{4, 20})
				testdraw.MustBrailleLine(bc, image.Point{4, 20}, image.Point{5, 17})
				testdraw.MustBrailleLine(bc, image.Point{5, 17}, image.Point{6, 14})
				testdraw.MustBrailleLine(bc, image.Point{6, 14}, image.Point{7, 12})
				testdraw.MustBrailleLine(bc, image.Point{7, 12}, image.Point{8, 9})
				testdraw.MustBrailleLine(bc, image.Point{8, 9}, image.Point{9, 6})
				testdraw.MustBrailleLine(bc, image.Point{9, 6}, image.Point{10, 3})
				testdraw.MustBrailleLine(bc, image.Point{10, 3}, image.Point{11, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "highlights area for zoom",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 100}); err != nil {
					return err
				}
				// Draw once so zoom tracker is initialized.
				cvs := testcanvas.MustNew(image.Rect(0, 0, 20, 10))
				if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
					return err
				}
				return lc.Mouse(&terminalapi.Mouse{
					Position: image.Point{6, 5},
					Button:   mouse.ButtonLeft,
				}, &widgetapi.EventMeta{})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})

				// Highlighted area for zoom.
				testbraille.MustSetAreaCellOpts(bc, image.Rect(0, 0, 1, 8), cell.BgColor(cell.ColorNumber(235)))

				testbraille.MustCopyTo(bc, c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "highlights area for zoom to a custom color",
			opts: []Option{
				ZoomHightlightColor(cell.ColorNumber(13)),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 100}); err != nil {
					return err
				}
				// Draw once so zoom tracker is initialized.
				cvs := testcanvas.MustNew(image.Rect(0, 0, 20, 10))
				if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
					return err
				}
				return lc.Mouse(&terminalapi.Mouse{
					Position: image.Point{6, 5},
					Button:   mouse.ButtonLeft,
				}, &widgetapi.EventMeta{})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})

				// Highlighted area for zoom.
				testbraille.MustSetAreaCellOpts(bc, image.Rect(0, 0, 1, 8), cell.BgColor(cell.ColorNumber(13)))

				testbraille.MustCopyTo(bc, c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "zooms in on scroll up",
			opts: []Option{
				ZoomStepPercent(50),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 25, 75, 100}); err != nil {
					return err
				}
				// Draw once so zoom tracker is initialized.
				cvs := testcanvas.MustNew(image.Rect(0, 0, 20, 10))
				if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
					return err
				}
				return lc.Mouse(&terminalapi.Mouse{
					Position: image.Point{8, 5},
					Button:   mouse.ButtonWheelUp,
				}, &widgetapi.EventMeta{})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{12, 9})
				testdraw.MustText(c, "2", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{13, 23})
				testdraw.MustBrailleLine(bc, image.Point{13, 23}, image.Point{27, 8})

				testbraille.MustCopyTo(bc, c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "tracks mouse clicks when canvas size increases, regression for #148",
			opts: []Option{
				ZoomHightlightColor(cell.ColorNumber(13)),
			},
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				if err := lc.Series("first", []float64{0, 100}); err != nil {
					return err
				}
				// Draw twice with different canvas size to simulate resize.
				{
					cvs := testcanvas.MustNew(image.Rect(0, 0, 20, 7))
					if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
						return err
					}
				}
				{
					cvs := testcanvas.MustNew(image.Rect(0, 0, 20, 10))
					if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
						return err
					}
				}
				return lc.Mouse(&terminalapi.Mouse{
					Position: image.Point{6, 7},
					Button:   mouse.ButtonLeft,
				}, &widgetapi.EventMeta{})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})

				// Highlighted area for zoom.
				testbraille.MustSetAreaCellOpts(bc, image.Rect(0, 0, 1, 8), cell.BgColor(cell.ColorNumber(13)))

				testbraille.MustCopyTo(bc, c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "zoom in on unscaled X axis",
			opts: []Option{
				XAxisUnscaled(),
				ZoomStepPercent(80),
			},
			canvas: image.Rect(0, 0, 10, 10),
			writes: func(lc *LineChart) error {
				var values []float64
				for v := 0; v < 8; v++ {
					values = append(values, float64(v))
				}
				if err := lc.Series("first", values); err != nil {
					return err
				}

				// Draw once so zoom tracker is initialized.
				cvs := testcanvas.MustNew(image.Rect(0, 0, 11, 10))
				if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
					return err
				}
				return lc.Mouse(&terminalapi.Mouse{
					Position: image.Point{5, 0},
					Button:   mouse.ButtonWheelUp,
				}, &widgetapi.EventMeta{})
			},
			wantCapacity: 10,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{9, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "3.68", image.Point{0, 3})
				testdraw.MustText(c, "1", image.Point{5, 9})
				testdraw.MustText(c, "3", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 10, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 27}, image.Point{4, 22})
				testdraw.MustBrailleLine(bc, image.Point{4, 22}, image.Point{9, 18})

				testbraille.MustCopyTo(bc, c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc: "shifts zoom when values on unscaled X axis roll out of the base axis view",
			opts: []Option{
				XAxisUnscaled(),
				ZoomStepPercent(80),
			},
			canvas: image.Rect(0, 0, 10, 10),
			writes: func(lc *LineChart) error {
				var values []float64
				for v := 0; v < 8; v++ {
					values = append(values, float64(v))
				}
				if err := lc.Series("first", values); err != nil {
					return err
				}

				// Draw once so zoom tracker is initialized.
				cvs := testcanvas.MustNew(image.Rect(0, 0, 11, 10))
				if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
					return err
				}
				if err := lc.Mouse(&terminalapi.Mouse{
					Position: image.Point{5, 0},
					Button:   mouse.ButtonWheelUp,
				}, &widgetapi.EventMeta{}); err != nil {
					return err
				}

				// Add move values
				for v := 0; v < 8; v++ {
					values = append(values, float64(v))
				}
				return lc.Series("first", values)
			},
			wantCapacity: 10,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{9, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "3.68", image.Point{0, 3})
				testdraw.MustText(c, "6", image.Point{5, 9})
				testdraw.MustText(c, "7", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 10, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 5}, image.Point{8, 1})

				testbraille.MustCopyTo(bc, c)
				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "regression for #174, protects against external data mutation",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				values := []float64{0, 100}
				labels := map[int]string{
					0: "start",
					1: "end",
				}
				if err := lc.Series("first", values, SeriesXLabels(labels)); err != nil {
					return err
				}

				// Modify the values after they were passed in.
				// Increase above the previous maximum to run out of the Y axis.
				// The linechart should not use the original values.
				values[1] = 1000
				labels[0] = "bad"
				return nil
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "51.68", image.Point{0, 3})
				testdraw.MustText(c, "start", image.Point{6, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "all NaN values",
			canvas: image.Rect(0, 0, 20, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()})
			},
			wantCapacity: 36,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{1, 0}, End: image.Point{1, 8}},
					{Start: image.Point{1, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{0, 7})
				testdraw.MustText(c, "0", image.Point{2, 9})
				testdraw.MustText(c, "1", image.Point{6, 9})
				testdraw.MustText(c, "2", image.Point{10, 9})
				testdraw.MustText(c, "3", image.Point{14, 9})
				testdraw.MustText(c, "4", image.Point{18, 9})

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "first and last NaN values",
			canvas: image.Rect(0, 0, 28, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{math.NaN(), math.NaN(), 100, 150, math.NaN()})
			},
			wantCapacity: 44,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{27, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{4, 7})
				testdraw.MustText(c, "77.44", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{11, 9})
				testdraw.MustText(c, "2", image.Point{16, 9})
				testdraw.MustText(c, "3", image.Point{22, 9})
				testdraw.MustText(c, "4", image.Point{27, 9})

				graphAr := image.Rect(6, 0, 25, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{21, 10}, image.Point{32, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "more values than capacity, X rescales with NaN values ignored",
			canvas: image.Rect(0, 0, 11, 10),
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 1, 2, 3, 4, 5, 6, 7, math.NaN(), math.NaN(), math.NaN(), math.NaN(), 12, 13, 14, 15, 16, 17, 18, 19})
			},
			wantCapacity: 12,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{4, 0}, End: image.Point{4, 8}},
					{Start: image.Point{4, 8}, End: image.Point{10, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{3, 7})
				testdraw.MustText(c, "9.92", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{5, 9})
				testdraw.MustText(c, "14", image.Point{9, 9})

				// Braille line.
				graphAr := image.Rect(5, 0, 11, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{1, 29})
				testdraw.MustBrailleLine(bc, image.Point{1, 29}, image.Point{1, 28})
				testdraw.MustBrailleLine(bc, image.Point{1, 28}, image.Point{2, 26})
				testdraw.MustBrailleLine(bc, image.Point{2, 26}, image.Point{2, 25})
				testdraw.MustBrailleLine(bc, image.Point{2, 25}, image.Point{3, 23})
				testdraw.MustBrailleLine(bc, image.Point{3, 23}, image.Point{3, 21})
				testdraw.MustBrailleLine(bc, image.Point{3, 21}, image.Point{4, 20})
				testdraw.MustBrailleLine(bc, image.Point{7, 12}, image.Point{8, 10})
				testdraw.MustBrailleLine(bc, image.Point{8, 10}, image.Point{8, 8})
				testdraw.MustBrailleLine(bc, image.Point{8, 8}, image.Point{9, 7})
				testdraw.MustBrailleLine(bc, image.Point{9, 7}, image.Point{9, 5})
				testdraw.MustBrailleLine(bc, image.Point{9, 5}, image.Point{10, 4})
				testdraw.MustBrailleLine(bc, image.Point{10, 4}, image.Point{10, 2})
				testdraw.MustBrailleLine(bc, image.Point{10, 2}, image.Point{11, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "custom Y-axis labels using a value formatter",
			canvas: image.Rect(0, 0, 20, 10),
			opts: []Option{
				YAxisFormattedValues(func(v float64) string {
					if v == 0 || math.IsNaN(v) {
						return "∅"
					}
					return fmt.Sprintf("%.1fs", v+10)
				}),
			},
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 28,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{5, 0}, End: image.Point{5, 8}},
					{Start: image.Point{5, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "∅", image.Point{4, 7})
				testdraw.MustText(c, "61.7s", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{6, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(6, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{26, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "custom Y-axis labels using a value formatter that returns empty labels",
			canvas: image.Rect(0, 0, 20, 10),
			opts: []Option{
				YAxisFormattedValues(func(v float64) string { return "" }),
			},
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 38,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{0, 0}, End: image.Point{0, 8}},
					{Start: image.Point{0, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{1, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(1, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{36, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "custom Y-axis labels using a value formatter that returns very long strings",
			canvas: image.Rect(0, 0, 20, 10),
			opts: []Option{
				YAxisFormattedValues(func(v float64) string {
					if v == 0 || math.IsNaN(v) {
						return "0"
					}
					return fmt.Sprintf("%.20f", v)
				}),
			},
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 2,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{18, 0}, End: image.Point{18, 8}},
					{Start: image.Point{18, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "0", image.Point{17, 7})
				testdraw.MustText(c, "51.67999999999999…", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(19, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{1, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
		{
			desc:   "custom Y-axis labels using a value formatter with non printable strings (\\n)",
			canvas: image.Rect(0, 0, 20, 10),
			opts: []Option{
				YAxisFormattedValues(func(v float64) string { return "\n" }),
			},
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantDrawErr: true,
		},
		{
			desc:   "custom Y-axis labels using a value formatter with non printable strings (\\t)",
			canvas: image.Rect(0, 0, 20, 10),
			opts: []Option{
				YAxisFormattedValues(func(v float64) string { return "\ta" }),
			},
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantDrawErr: true,
		},
		{
			desc:   "custom Y-axis labels using a value formatter with non printable strings (control characters)",
			canvas: image.Rect(0, 0, 20, 10),
			opts: []Option{
				YAxisFormattedValues(func(v float64) string { return fmt.Sprintf("%ca", 0x007f) }),
			},
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantDrawErr: true,
		},
		{
			desc:   "custom Y-axis labels using a value formatter that returns unicode strings",
			canvas: image.Rect(0, 0, 20, 10),
			opts: []Option{
				YAxisFormattedValues(func(v float64) string {
					if v == 0 {
						return "abc"
					}
					return "世世世世"
				}),
			},
			writes: func(lc *LineChart) error {
				return lc.Series("first", []float64{0, 100})
			},
			wantCapacity: 22,
			want: func(size image.Point) *faketerm.Terminal {
				ft := faketerm.MustNew(size)
				c := testcanvas.MustNew(ft.Area())

				// Y and X axis.
				lines := []draw.HVLine{
					{Start: image.Point{8, 0}, End: image.Point{8, 8}},
					{Start: image.Point{8, 8}, End: image.Point{19, 8}},
				}
				testdraw.MustHVLines(c, lines)

				// Value labels.
				testdraw.MustText(c, "abc", image.Point{5, 7})
				testdraw.MustText(c, "世世世世", image.Point{0, 3})
				testdraw.MustText(c, "0", image.Point{9, 9})
				testdraw.MustText(c, "1", image.Point{19, 9})

				// Braille line.
				graphAr := image.Rect(9, 0, 20, 8)
				bc := testbraille.MustNew(graphAr)
				testdraw.MustBrailleLine(bc, image.Point{0, 31}, image.Point{21, 0})
				testbraille.MustCopyTo(bc, c)

				testcanvas.MustApply(c, ft)
				return ft
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			c, err := canvas.New(tc.canvas)
			if err != nil {
				t.Fatalf("canvas.New => unexpected error: %v", err)
			}

			widget, err := New(tc.opts...)
			if (err != nil) != tc.wantErr {
				t.Errorf("New => unexpected error: %v, wantErr: %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}

			if tc.writes != nil {
				err := tc.writes(widget)
				if (err != nil) != tc.wantWriteErr {
					t.Errorf("Series => unexpected error: %v, wantWriteErr: %v", err, tc.wantWriteErr)
				}
				if err != nil {
					return
				}
			}

			{
				err := widget.Draw(c, tc.meta)
				if (err != nil) != tc.wantDrawErr {
					t.Fatalf("Draw => unexpected error: %v, wantDrawErr: %v", err, tc.wantDrawErr)
				}
				if err != nil {
					return
				}
			}

			got, err := faketerm.New(c.Size())
			if err != nil {
				t.Fatalf("faketerm.New => unexpected error: %v", err)
			}

			if err := c.Apply(got); err != nil {
				t.Fatalf("Apply => unexpected error: %v", err)
			}

			want := faketerm.MustNew(c.Size())
			if tc.want != nil {
				want = tc.want(c.Size())
			}
			if diff := faketerm.Diff(want, got); diff != "" {
				t.Errorf("Draw => %v", diff)
			}

			gotCapacity := widget.ValueCapacity()
			if gotCapacity != tc.wantCapacity {
				t.Errorf("ValueCapacity => %v, want %v", gotCapacity, tc.wantCapacity)
			}
		})
	}
}

func TestFixedYAxisLeavesGaps(t *testing.T) {
	for _, outlier := range []float64{-30, 100} {
		t.Run(fmt.Sprint(outlier), func(t *testing.T) {
			lc, err := New(BrailleOnly(), YAxisCustomScaleFixed(-20, 20), YAxisAdaptive(),
				ThresholdLine(25, cell.FgColor(cell.ColorRed)))
			if err != nil {
				t.Fatalf("New => %v", err)
			}
			values := []float64{20, 20, outlier, -20, -20}
			if err := lc.Series("amplitude", values); err != nil {
				t.Fatalf("Series => %v", err)
			}
			if values[2] != outlier {
				t.Fatalf("Series changed the input value %v, want %v", values[2], outlier)
			}

			cvs := testcanvas.MustNew(image.Rect(0, 0, 11, 5))
			if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
				t.Fatalf("Draw => %v", err)
			}
			ft := faketerm.MustNew(cvs.Size())
			testcanvas.MustApply(cvs, ft)
			if got := countCellsWithFGColor(ft, cell.ColorRed); got != 0 {
				t.Errorf("out-of-range guide drew %d red cells", got)
			}

			for _, point := range []struct {
				pos   image.Point
				value float64
			}{{image.Pt(1, 0), 20}, {image.Pt(9, 4), -20}} {
				got, ok := lc.ValueAt(cvs.Size(), point.pos)
				if !ok || got.Y != point.value {
					t.Errorf("ValueAt(%v) = %+v, %t, want Y = %v", point.pos, got, ok, point.value)
				}
			}
			for y, c := range ft.BackBuffer()[5] {
				if c.Rune != 0 && c.Rune != ' ' {
					t.Errorf("gap contains %q at (5, %d)", c.Rune, y)
				}
				if sample, ok := lc.ValueAt(cvs.Size(), image.Pt(5, y)); ok {
					t.Errorf("ValueAt reports %+v in the gap at (5, %d)", sample, y)
				}
			}
		})
	}
}

func TestFixedYAxisHoverBesideGap(t *testing.T) {
	lc, err := New(BrailleOnly(), YAxisCustomScaleFixed(-1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if err := lc.Series("amplitude", []float64{2, 2, 0, 0}); err != nil {
		t.Fatal(err)
	}
	cvs := testcanvas.MustNew(image.Rect(0, 0, 3, 5))
	if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
		t.Fatal(err)
	}
	if got, ok := lc.ValueAt(cvs.Size(), image.Pt(1, 2)); !ok || got.X != 3 || got.Y != 0 {
		t.Errorf("ValueAt => %+v, %t, want first visible sample (3, 0)", got, ok)
	}
}

func TestFixedYAxisHoverAtLowerBound(t *testing.T) {
	for _, tc := range []struct {
		min, max float64
	}{
		{1, 1e20},
		{0.1, 100},
	} {
		t.Run(fmt.Sprintf("%g to %g", tc.max, tc.min), func(t *testing.T) {
			lc, err := New(BrailleOnly(), YAxisCustomScaleFixed(tc.min, tc.max))
			if err != nil {
				t.Fatalf("New => %v", err)
			}
			if err := lc.Series("amplitude", []float64{tc.max, tc.min}); err != nil {
				t.Fatalf("Series => %v", err)
			}
			cvs := testcanvas.MustNew(image.Rect(0, 0, 3, 10))
			if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
				t.Fatalf("Draw => %v", err)
			}
			if got, ok := lc.ValueAt(cvs.Size(), image.Pt(2, 9)); !ok || got.Y != tc.min {
				t.Errorf("ValueAt => %+v, %t, want Y = %g", got, ok, tc.min)
			}
		})
	}
}

func TestFixedYAxisHoverWithLargeBounds(t *testing.T) {
	lc, err := New(BrailleOnly(), YAxisCustomScaleFixed(-math.MaxFloat64, math.MaxFloat64))
	if err != nil {
		t.Fatalf("New => %v", err)
	}
	if err := lc.Series("amplitude", []float64{-math.MaxFloat64, math.MaxFloat64}); err != nil {
		t.Fatalf("Series => %v", err)
	}
	cvs := testcanvas.MustNew(image.Rect(0, 0, 11, 5))
	if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
		t.Fatalf("Draw => %v", err)
	}
	_, sample, ok := firstHoverableCell(lc, cvs.Size())
	if !ok || math.IsInf(sample.Y, 0) || math.IsNaN(sample.Y) {
		t.Errorf("hovered sample = %+v, %t, want a finite sample", sample, ok)
	}
}

func TestThresholdLineDrawsAndClears(t *testing.T) {
	lc, err := New(
		BrailleOnly(),
		ThresholdLine(50, cell.FgColor(cell.ColorRed)),
	)
	if err != nil {
		t.Fatalf("New => unexpected error: %v", err)
	}
	if err := lc.Series("first", []float64{0, 100}); err != nil {
		t.Fatalf("Series => unexpected error: %v", err)
	}

	cvs := testcanvas.MustNew(image.Rect(0, 0, 8, 4))
	if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
		t.Fatalf("Draw with threshold => unexpected error: %v", err)
	}

	withThreshold := faketerm.MustNew(cvs.Size())
	if err := cvs.Apply(withThreshold); err != nil {
		t.Fatalf("cvs.Apply => unexpected error: %v", err)
	}
	if got := countCellsWithFGColor(withThreshold, cell.ColorRed); got == 0 {
		t.Fatal("threshold line drew zero red cells, want visible guide")
	}

	lc.ClearThresholdLine()
	cvs = testcanvas.MustNew(image.Rect(0, 0, 8, 4))
	if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
		t.Fatalf("Draw after ClearThresholdLine => unexpected error: %v", err)
	}

	cleared := faketerm.MustNew(cvs.Size())
	if err := cvs.Apply(cleared); err != nil {
		t.Fatalf("cvs.Apply after ClearThresholdLine => unexpected error: %v", err)
	}
	if got := countCellsWithFGColor(cleared, cell.ColorRed); got != 0 {
		t.Fatalf("threshold line left %d red cells after clear, want 0", got)
	}
}

func countCellsWithFGColor(ft *faketerm.Terminal, want cell.Color) int {
	count := 0
	buffer := ft.BackBuffer()
	for x := range buffer {
		for y := range buffer[x] {
			if buffer[x][y].Opts.FgColor == want {
				count++
			}
		}
	}
	return count
}

func TestValueAtOnlyHitsRenderedLineAndDoesNotBlockScroll(t *testing.T) {
	lc, err := New(BrailleOnly(), XAxisUnscaled())
	if err != nil {
		t.Fatalf("New => unexpected error: %v", err)
	}
	if err := lc.Series("series", []float64{120, 240, 180, 320, 260, 420, 300, 500}); err != nil {
		t.Fatalf("Series => unexpected error: %v", err)
	}

	cvs := testcanvas.MustNew(image.Rect(0, 0, 10, 4))
	if err := lc.Draw(cvs, &widgetapi.Meta{}); err != nil {
		t.Fatalf("Draw => unexpected error: %v", err)
	}

	ft := faketerm.MustNew(cvs.Size())
	if err := cvs.Apply(ft); err != nil {
		t.Fatalf("cvs.Apply => unexpected error: %v", err)
	}

	hit, sample, ok := firstHoverableCell(lc, cvs.Size())
	if !ok {
		t.Fatal("firstHoverableCell => none, want visible plotted cell")
	}
	if sample.X < 1 || sample.Y <= 0 {
		t.Fatalf("ValueAt(rendered cell) = %+v, want positive sample", sample)
	}

	miss, ok := firstEmptyCell(ft)
	if !ok {
		t.Fatal("firstEmptyCell => none, want unused graph cell")
	}
	if _, ok := lc.ValueAt(cvs.Size(), miss); ok {
		t.Fatalf("ValueAt(empty cell %v) = ok, want !ok", miss)
	}

	if err := lc.Mouse(&terminalapi.Mouse{
		Button:   mouse.ButtonWheelUp,
		Position: hit,
	}, &widgetapi.EventMeta{}); err != nil {
		t.Fatalf("Mouse(wheel up) => unexpected error: %v", err)
	}
	if lc.zoom == nil || lc.zoom.Zoom() == nil {
		t.Fatal("wheel scroll did not update zoom after hover hit-testing")
	}
}

func firstHoverableCell(lc *LineChart, size image.Point) (image.Point, Sample, bool) {
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			pos := image.Point{X: x, Y: y}
			if sample, ok := lc.ValueAt(size, pos); ok {
				return pos, sample, true
			}
		}
	}
	return image.Point{}, Sample{}, false
}

func firstEmptyCell(ft *faketerm.Terminal) (image.Point, bool) {
	buffer := ft.BackBuffer()
	for y := 0; y < len(buffer[0]); y++ {
		for x := 0; x < len(buffer); x++ {
			if buffer[x][y].Rune == 0 || buffer[x][y].Rune == ' ' {
				return image.Point{X: x, Y: y}, true
			}
		}
	}
	return image.Point{}, false
}

func TestKeyboard(t *testing.T) {
	lc, err := New()
	if err != nil {
		t.Fatalf("New => unexpected error: %v", err)
	}
	if err := lc.Keyboard(&terminalapi.Keyboard{}, &widgetapi.EventMeta{}); err == nil {
		t.Errorf("Keyboard => got nil err, wanted one")
	}
}

func TestMouseDoesNothingWithoutZoomTracker(t *testing.T) {
	lc, err := New()
	if err != nil {
		t.Fatalf("New => unexpected error: %v", err)
	}
	if err := lc.Mouse(&terminalapi.Mouse{}, &widgetapi.EventMeta{}); err != nil {
		t.Errorf("Mouse => unexpected error: %v", err)
	}
}

func TestOptions(t *testing.T) {
	tests := []struct {
		desc string
		opts []Option
		// if not nil, executed before obtaining the options.
		addSeries func(*LineChart) error
		want      widgetapi.Options
	}{
		{
			desc: "reserves space for axis without series",
			want: widgetapi.Options{
				MinimumSize: image.Point{3, 4},
				WantMouse:   widgetapi.MouseScopeGlobal,
			},
		},
		{
			desc: "reserves space for longer Y labels",
			addSeries: func(lc *LineChart) error {
				return lc.Series("series", []float64{0, 100})
			},
			want: widgetapi.Options{
				MinimumSize: image.Point{5, 4},
				WantMouse:   widgetapi.MouseScopeGlobal,
			},
		},
		{
			desc: "reserves space for negative Y labels",
			addSeries: func(lc *LineChart) error {
				return lc.Series("series", []float64{-100, 100})
			},
			want: widgetapi.Options{
				MinimumSize: image.Point{6, 4},
				WantMouse:   widgetapi.MouseScopeGlobal,
			},
		},
		{
			desc: "reserves space for longer vertical X labels",
			opts: []Option{
				XLabelsVertical(),
			},
			addSeries: func(lc *LineChart) error {
				return lc.Series("series", []float64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
			},
			want: widgetapi.Options{
				MinimumSize: image.Point{4, 5},
				WantMouse:   widgetapi.MouseScopeGlobal,
			},
		},
		{
			desc: "reserves space for longer custom vertical X labels",
			opts: []Option{
				XLabelsVertical(),
			},
			addSeries: func(lc *LineChart) error {
				return lc.Series("series", []float64{0, 100}, SeriesXLabels(map[int]string{0: "text"}))
			},
			want: widgetapi.Options{
				MinimumSize: image.Point{5, 7},
				WantMouse:   widgetapi.MouseScopeGlobal,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			lc, err := New(tc.opts...)
			if err != nil {
				t.Fatalf("New => unexpected error: %v", err)
			}

			if tc.addSeries != nil {
				if err := tc.addSeries(lc); err != nil {
					t.Fatalf("tc.addSeries => %v", err)
				}
			}
			got := lc.Options()
			if diff := pretty.Compare(tc.want, got); diff != "" {
				t.Errorf("Options => unexpected diff (-want, +got):\n%s", diff)
			}
		})
	}
}
