package main

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func pcm(ch uint16) []byte {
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
func waveChunk(id string, p []byte) []byte {
	h := make([]byte, 8)
	copy(h, id)
	binary.LittleEndian.PutUint32(h[4:], uint32(len(p)))
	h = append(h, p...)
	if len(p)%2 == 1 {
		h = append(h, 0)
	}
	return h
}
func wave(chunks ...[]byte) []byte {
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
func TestExampleWave(t *testing.T) {
	b := wave(waveChunk("fmt ", pcm(1)), waveChunk("data", make([]byte, 10)))
	v, e := WaveInfo(bytes.NewReader(b))
	if e != nil || v != (Summary{1, 16000, 5}) {
		t.Errorf("%+v %v", v, e)
	}
}
