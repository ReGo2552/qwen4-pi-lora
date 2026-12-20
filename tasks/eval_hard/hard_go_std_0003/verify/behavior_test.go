package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func gradeCompareJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var actual, expected any
	dg := json.NewDecoder(bytes.NewReader(got))
	dg.UseNumber()
	if err := dg.Decode(&actual); err != nil {
		t.Fatalf("report is not JSON: %v: %s", err, got)
	}
	dw := json.NewDecoder(bytes.NewBufferString(want))
	dw.UseNumber()
	if err := dw.Decode(&expected); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("report = %s; want %s", got, want)
	}
}

type gradeCase struct {
	name    string
	request string
	want    string
}

func gradeSamples(t *testing.T, examples []gradeCase) {
	t.Helper()
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Execute(bytes.NewBufferString(ex.request), &out, Options{Format: "single"})
			if ex.want == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("invalid input: err=%v partial=%q", err, out.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("valid input rejected: %v", err)
			}
			gradeCompareJSON(t, out.Bytes(), ex.want)
		})
	}
}

var acceptanceCases = []gradeCase{
	{`merge touching`, `{"IfRange":"","Method":"GET","Range":"bytes=4-6, 2-3,3-5","Text":"abcdefghij"}`, `{"Body":"cdefg","Parts":[],"Range":"bytes 2-6/10","Status":206}`},
	{`disjoint and clipped`, `{"IfRange":"","Method":"GET","Range":"bytes=8-50, 1-2,99-100","Text":"abcdefghij"}`, `{"Body":"","Parts":["bytes 1-2/10=bc","bytes 8-9/10=ij"],"Range":"","Status":206}`},
	{`suffix`, `{"IfRange":"","Method":"GET","Range":"bytes=-3","Text":"abcdefghij"}`, `{"Body":"hij","Parts":[],"Range":"bytes 7-9/10","Status":206}`},
	{`large suffix`, `{"IfRange":"","Method":"GET","Range":"bytes=-20","Text":"abcdefghij"}`, `{"Body":"abcdefghij","Parts":[],"Range":"bytes 0-9/10","Status":206}`},
	{`valid condition`, `{"IfRange":"\"clip-7\"","Method":"GET","Range":"bytes=1-","Text":"abcdefghij"}`, `{"Body":"bcdefghij","Parts":[],"Range":"bytes 1-9/10","Status":206}`},
	{`stale condition`, `{"IfRange":"\"clip-6\"","Method":"GET","Range":"bytes=1-","Text":"abcdefghij"}`, `{"Body":"abcdefghij","Parts":[],"Range":"","Status":200}`},
	{`weak condition`, `{"IfRange":"W/\"clip-7\"","Method":"GET","Range":"bytes=0-1","Text":"abcdefghij"}`, `{"Body":"abcdefghij","Parts":[],"Range":"","Status":200}`},
	{`all outside`, `{"IfRange":"","Method":"GET","Range":"bytes=10-,-0","Text":"abcdefghij"}`, `{"Body":"","Parts":[],"Range":"bytes */10","Status":416}`},
	{`malformed item`, `{"IfRange":"","Method":"GET","Range":"bytes=0-2,5-3","Text":"abcdefghij"}`, `{"Body":"abcdefghij","Parts":[],"Range":"","Status":200}`},
	{`empty entity`, `{"IfRange":"","Method":"GET","Range":"bytes=0-","Text":""}`, `{"Body":"","Parts":[],"Range":"bytes */0","Status":416}`},
	{`head`, `{"IfRange":"","Method":"HEAD","Range":"bytes=2-4","Text":"abcdefghij"}`, `{"Body":"","Parts":[],"Range":"","Status":200}`},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }

// Compare the HTTP response with an independent, byte-at-a-time selection.
func TestCombinedByteSelections(t *testing.T) {
	text := "0123456789ABCDEF"
	for seed := 0; seed < 24; seed++ {
		mask := make([]bool, len(text))
		raw := []string{}
		for k := 0; k < 4; k++ {
			lo := (seed*7 + k*5) % 20
			hi := lo + (seed+k)%5
			raw = append(raw, fmt.Sprintf("%d-%d", lo, hi))
			for j := lo; j <= hi && j < len(mask); j++ {
				mask[j] = true
			}
		}
		req := httptest.NewRequest("GET", "/clip", nil)
		req.Header.Set("Range", "bytes="+strings.Join(raw, ","))
		rr := httptest.NewRecorder()
		clipHandler{text}.ServeHTTP(rr, req)
		ranges := [][]int{}
		for i := 0; i < len(mask); {
			if !mask[i] {
				i++
				continue
			}
			lo := i
			for i < len(mask) && mask[i] {
				i++
			}
			ranges = append(ranges, []int{lo, i - 1})
		}
		if len(ranges) == 0 {
			if rr.Code != 416 {
				t.Fatalf("set %d: status %d", seed, rr.Code)
			}
			continue
		}
		if rr.Code != 206 {
			t.Fatalf("set %d: status %d", seed, rr.Code)
		}
		if len(ranges) == 1 {
			r := ranges[0]
			if rr.Body.String() != text[r[0]:r[1]+1] {
				t.Fatalf("set %d: %s", seed, rr.Body.String())
			}
			continue
		}
		typ, params, err := mime.ParseMediaType(rr.Header().Get("Content-Type"))
		if err != nil || typ != "multipart/byteranges" {
			t.Fatalf("set %d: invalid multipart envelope", seed)
		}
		parts := multipart.NewReader(rr.Body, params["boundary"])
		for _, r := range ranges {
			part, err := parts.NextPart()
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(part)
			if err != nil {
				t.Fatal(err)
			}
			label := fmt.Sprintf("bytes %d-%d/%d", r[0], r[1], len(text))
			if string(b) != text[r[0]:r[1]+1] || part.Header.Get("Content-Range") != label {
				t.Fatalf("set %d: wrong part for %s", seed, label)
			}
		}
		if _, err := parts.NextPart(); err != io.EOF {
			t.Fatalf("set %d: trailing part", seed)
		}
	}
}
