// Copyright 2026 Google LLC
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
	"strings"
	"testing"
)

func TestOutputOmitsPartialWideRuneCells(t *testing.T) {
	got := MustNew(image.Point{3, 1})
	if err := got.SetCell(image.Point{0, 0}, '世'); err != nil {
		t.Fatalf("SetCell => %v", err)
	}

	partial, err := got.BackBuffer().IsPartial(image.Point{1, 0})
	if err != nil {
		t.Fatalf("IsPartial => %v", err)
	}
	if !partial {
		t.Fatal("SetCell did not mark the second wide-rune cell as partial")
	}

	if want, gotString := "世 \n", got.String(); gotString != want {
		t.Errorf("String => %q, want %q", gotString, want)
	}

	want := MustNew(image.Point{3, 1})
	if err := want.SetCell(image.Point{0, 0}, 'a'); err != nil {
		t.Fatalf("SetCell => %v", err)
	}
	if diff := Diff(want, got); strings.ContainsRune(diff, 0) {
		t.Errorf("Diff output contains a NUL for a partial cell:\n%s", diff)
	}
}
