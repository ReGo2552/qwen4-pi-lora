package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

func testLabel(i int, raw string) string {
	r := []rune(raw)
	if len(r) > 28 {
		r = r[:28]
	}
	return fmt.Sprintf("%02d/%s", i, string(r))
}
func TestARMembersAsCommand(t *testing.T) {
	var out bytes.Buffer
	if err := runARMembers(nil, strings.NewReader("ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAzICAgICAgICAgYAoxMjMKYi8gICAgICAgICAgICAgIDAgICAgICAgICAgIDAgICAgIDAgICAgIDEwMDY0NCAgMSAgICAgICAgIGAKeAo="), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "a,b" {
		t.Fatalf("stdout: %q", out.String())
	}
}
func TestARMembersBatchOption(t *testing.T) {
	raw, _ := json.Marshal([]string{"ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAzICAgICAgICAgYAoxMjMKYi8gICAgICAgICAgICAgIDAgICAgICAgICAgIDAgICAgIDAgICAgIDEwMDY0NCAgMSAgICAgICAgIGAKeAo=", "ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAzICAgICAgICAgYAoxMjMKYi8gICAgICAgICAgICAgIDAgICAgICAgICAgIDAgICAgIDAgICAgIDEwMDY0NCAgMSAgICAgICAgIGAKeAo="})
	var output bytes.Buffer
	if err := runARMembers([]string{"-list"}, bytes.NewReader(raw), &output); err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output.Bytes(), &got); err != nil || len(got) != 2 || got[0] != "a,b" || got[1] != "a,b" {
		t.Fatalf("list: %q, %v", output.Bytes(), err)
	}
}
func TestARMembersRejectsUnknownOption(t *testing.T) {
	var out bytes.Buffer
	err := runARMembers([]string{"--missing-argument-mode"}, strings.NewReader("ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAzICAgICAgICAgYAoxMjMKYi8gICAgICAgICAgICAgIDAgICAgICAgICAgIDAgICAgIDAgICAgIDEwMDY0NCAgMSAgICAgICAgIGAKeAo="), &out)
	if err == nil || out.Len() != 0 {
		t.Fatalf("usage should fail without output: %q, %v", out.String(), err)
	}
}

type rejectedARMembersWriter struct{}

func (rejectedARMembersWriter) Write(b []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestARMembersPropagatesOutputFailure(t *testing.T) {
	if err := runARMembers(nil, strings.NewReader("ITxhcmNoPgphLyAgICAgICAgICAgICAgMCAgICAgICAgICAgMCAgICAgMCAgICAgMTAwNjQ0ICAzICAgICAgICAgYAoxMjMKYi8gICAgICAgICAgICAgIDAgICAgICAgICAgIDAgICAgIDAgICAgIDEwMDY0NCAgMSAgICAgICAgIGAKeAo="), rejectedARMembersWriter{}); err == nil {
		t.Fatal("lost output error")
	}
}
