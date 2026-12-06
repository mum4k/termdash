// Copyright 2022 Google LLC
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

package faketerm

import (
	"image"
	"testing"

	"github.com/mum4k/termdash/cell"
)

func TestDiff(t *testing.T) {
	tests := []struct {
		desc     string
		term1    *Terminal
		term2    *Terminal
		wantDiff bool
		// wantOut, when set, is the exact expected Diff output.
		wantOut string
	}{
		{
			desc: "no diff on equal terminals",
			term1: func() *Terminal {
				t := MustNew(image.Point{2, 2})
				t.SetCell(image.Point{0, 0}, 'a')
				return t
			}(),
			term2: func() *Terminal {
				t := MustNew(image.Point{2, 2})
				t.SetCell(image.Point{0, 0}, 'a')
				return t
			}(),
			wantDiff: false,
		},
		{
			desc: "reports diff on when cell runes differ",
			term1: func() *Terminal {
				t := MustNew(image.Point{2, 2})
				t.SetCell(image.Point{0, 0}, 'a')
				return t
			}(),
			term2: func() *Terminal {
				t := MustNew(image.Point{2, 2})
				t.SetCell(image.Point{1, 1}, 'a')
				return t
			}(),
			wantDiff: true,
		},
		{
			desc: "reports diff on when cell options differ",
			term1: func() *Terminal {
				t := MustNew(image.Point{2, 2})
				t.SetCell(image.Point{0, 0}, 'a', cell.Bold())
				return t
			}(),
			term2: func() *Terminal {
				t := MustNew(image.Point{2, 2})
				t.SetCell(image.Point{0, 0}, 'a')
				return t
			}(),
			wantDiff: true,
		},
		{
			desc: "keeps the grid aligned when a wide rune differs",
			term1: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{0, 0}, 'a')
				return t
			}(),
			term2: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{0, 0}, '世')
				return t
			}(),
			wantDiff: true,
			wantOut: "found differences between the two fake terminals.\n" +
				"   got:\n" +
				"世 \n" +
				"  want:\n" +
				"a  \n" +
				"  diff (unexpected cells highlighted with rune '࿃')\n" +
				"  note - this excludes cell options:\n" +
				"࿃  \n" +
				"  Found differences in some of the cell runes:\n" +
				"  cell(0, 0) => got '世' (rune 19990), want 'a' (rune 97)\n",
		},
		{
			desc: "skips a partial cell when its unchanged wide rune is printed",
			term1: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{0, 0}, '世')
				t.SetCell(image.Point{2, 0}, 'a')
				return t
			}(),
			term2: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{0, 0}, '世')
				t.SetCell(image.Point{2, 0}, 'b')
				return t
			}(),
			wantDiff: true,
			wantOut: "found differences between the two fake terminals.\n" +
				"   got:\n" +
				"世b\n" +
				"  want:\n" +
				"世a\n" +
				"  diff (unexpected cells highlighted with rune '࿃')\n" +
				"  note - this excludes cell options:\n" +
				"世࿃\n" +
				"  Found differences in some of the cell runes:\n" +
				"  cell(2, 0) => got 'b' (rune 98), want 'a' (rune 97)\n",
		},
		{
			desc: "marks a differing partial cell when its wide rune was replaced",
			term1: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{0, 0}, 'a')
				t.SetCell(image.Point{1, 0}, 'x')
				return t
			}(),
			term2: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{0, 0}, '世')
				return t
			}(),
			wantDiff: true,
			wantOut: "found differences between the two fake terminals.\n" +
				"   got:\n" +
				"世 \n" +
				"  want:\n" +
				"ax \n" +
				"  diff (unexpected cells highlighted with rune '࿃')\n" +
				"  note - this excludes cell options:\n" +
				"࿃࿃ \n" +
				"  Found differences in some of the cell runes:\n" +
				"  cell(0, 0) => got '世' (rune 19990), want 'a' (rune 97)\n" +
				"  cell(1, 0) => got '\x00' (rune 0), want 'x' (rune 120)\n",
		},
		{
			desc: "marks both cells when a hidden partial cell differs",
			term1: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{0, 0}, '世')
				return t
			}(),
			term2: func() *Terminal {
				t := MustNew(image.Point{3, 1})
				t.SetCell(image.Point{1, 0}, 'x')
				t.SetCell(image.Point{0, 0}, '世')
				return t
			}(),
			wantDiff: true,
			wantOut: "found differences between the two fake terminals.\n" +
				"   got:\n" +
				"世 \n" +
				"  want:\n" +
				"世 \n" +
				"  diff (unexpected cells highlighted with rune '࿃')\n" +
				"  note - this excludes cell options:\n" +
				"࿃࿃ \n" +
				"  Found differences in some of the cell runes:\n" +
				"  cell(1, 0) => got 'x' (rune 120), want '\x00' (rune 0)\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			gotDiff := Diff(tc.term1, tc.term2)
			if tc.wantOut != "" {
				if gotDiff != tc.wantOut {
					t.Errorf("Diff output mismatch (-want +got):\n got: %q\nwant: %q", gotDiff, tc.wantOut)
				}
			}
			if (gotDiff != "") != tc.wantDiff {
				t.Errorf("Diff -> unexpected diff while wantDiff:%v, the diff:\n%s", tc.wantDiff, gotDiff)
			}
		})
	}
}
