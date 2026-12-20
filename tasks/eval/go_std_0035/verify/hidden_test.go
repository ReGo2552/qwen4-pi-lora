package main

import (
	"bytes"
	"encoding/binary"
	"testing"
	"testing/iotest"
)

func TestHoldoutWave(t *testing.T) {
	fmtPart := holdoutChunk("fmt ", holdoutPCM(2))
	data := holdoutChunk("data", make([]byte, 20))
	junk := holdoutChunk("LIST", []byte("tag"))
	ok := holdoutWave(junk, data, fmtPart)
	for _, tc := range []struct {
		name string
		b    []byte
		want Summary
		bad  bool
	}{{"odd plus reverse", append(append([]byte(nil), ok...), holdoutChunk("data", nil)...), Summary{2, 16000, 5}, false}, {"truncated", ok[:len(ok)-1], Summary{}, true}, {"incomplete frame", holdoutWave(fmtPart, holdoutChunk("data", []byte("abc"))), Summary{}, true}, {"duplicates", holdoutWave(fmtPart, data, data), Summary{}, true}, {"no fmt", holdoutWave(data), Summary{}, true}, {"wrong align", holdoutWave(holdoutChunk("fmt ", holdoutPCM(0)), data), Summary{}, true}} {
		t.Run(tc.name, func(t *testing.T) {
			v, e := WaveInfo(iotest.OneByteReader(bytes.NewReader(tc.b)))
			if tc.bad {
				if e == nil {
					t.Errorf("expected error, got %+v", v)
				}
				return
			}
			if e != nil || v != tc.want {
				t.Errorf("%+v != %+v, err=%v", v, tc.want, e)
			}
		})
	}
}
func holdoutPCM(ch uint16) []byte {
	f := make([]byte, 16)
	le := binary.LittleEndian
	le.PutUint16(f, 1)
	le.PutUint16(f[2:], ch)
	le.PutUint32(f[4:], 16000)
	le.PutUint32(f[8:], 16000*2*uint32(ch))
	le.PutUint16(f[12:], ch*2)
	le.PutUint16(f[14:], 16)
	return f
}
func holdoutChunk(id string, p []byte) []byte {
	h := make([]byte, 8)
	copy(h, id)
	binary.LittleEndian.PutUint32(h[4:], uint32(len(p)))
	h = append(h, p...)
	if len(p)%2 == 1 {
		h = append(h, 0)
	}
	return h
}
func holdoutWave(chunks ...[]byte) []byte {
	var content bytes.Buffer
	content.WriteString("WAVE")
	for _, c := range chunks {
		content.Write(c)
	}
	h := make([]byte, 8)
	copy(h, "RIFF")
	binary.LittleEndian.PutUint32(h[4:], uint32(content.Len()))
	return append(h, content.Bytes()...)
}
