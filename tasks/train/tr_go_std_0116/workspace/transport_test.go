package dbaseliverows

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestFramedDocumentsKeepOrder(t *testing.T) {
	var in, out bytes.Buffer
	for _, text := range []string{"Z\nAwAAAAAAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADRo=", "CNT,NAME,CNT\nAwAAAAEAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADSAgQSAgMDA3Gg==", "CNT,NAME,CNT\nAwAAAAEAAABhAAgAAAAAAAAAAAAAAAAAAAAAAAAAAABOQU1FAAAAAAAAAEMAAAAABAAAAAAAAAAAAAAAAAAAAENOVAAAAAAAAAAATgAAAAADAAAAAAAAAAAAAAAAAAAADSAgQSAgMDA3Gg=="} {
		fmt.Fprintf(&in, "%d:%s,", len(text), text)
	}
	if err := Frames(&in, &out); err != nil {
		t.Fatal(err)
	}
	rd := json.NewDecoder(&out)
	for _, expected := range []any{nil, "[[\"7\",\" A\",\"7\"]]", "[[\"7\",\" A\",\"7\"]]"} {
		var got any
		if err := rd.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if got != expected {
			t.Errorf("frame: %#v want %#v", got, expected)
		}
	}
	var extra any
	if err := rd.Decode(&extra); err != io.EOF {
		t.Fatalf("trailing result: %v", err)
	}
}
func TestBrokenFrame(t *testing.T) {
	for _, sample := range []string{"x:", "02:ab,", "1048577:", "3:ab", "1:a;", "1:", "123", "0:."} {
		var out bytes.Buffer
		if err := Frames(strings.NewReader(sample), &out); err == nil {
			t.Errorf("accepted %q", sample)
		}
		if out.Len() != 0 {
			t.Errorf("incomplete frame produced %q", out.String())
		}
	}
}
func TestEmptyQueue(t *testing.T) {
	var out bytes.Buffer
	if err := Frames(strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("empty queue: %q", out.String())
	}
}
