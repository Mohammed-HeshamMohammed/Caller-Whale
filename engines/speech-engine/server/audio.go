package server

import "encoding/binary"

// Phone audio as the carrier streams it: G.711 (PCMU or PCMA), 8 bits a sample, or L16, turned into samples from -1 to 1.

var ulaw, alaw [256]float32

func init() {
	for i := 0; i < 256; i++ {
		u := ^uint8(i)
		exp := int(u>>4) & 0x07
		mag := (((int(u&0x0F) << 3) + 0x84) << exp) - 0x84
		if u&0x80 != 0 {
			mag = -mag
		}
		ulaw[i] = float32(mag) / 32768

		a := i ^ 0x55
		e := (a >> 4) & 0x07
		m := a & 0x0F
		var v int
		if e == 0 {
			v = (m << 4) + 8
		} else {
			v = ((m << 4) + 0x108) << (e - 1)
		}
		if a&0x80 == 0 {
			v = -v
		}
		alaw[i] = float32(v) / 32768
	}
}

// Samples decodes a payload: PCMU unless the stream said PCMA or L16 (16-bit little-endian).
func Samples(payload []byte, encoding string) []float32 {
	switch encoding {
	case "L16":
		out := make([]float32, len(payload)/2)
		for i := range out {
			out[i] = float32(int16(binary.LittleEndian.Uint16(payload[2*i:]))) / 32768
		}
		return out
	case "PCMA":
		out := make([]float32, len(payload))
		for i, b := range payload {
			out[i] = alaw[b]
		}
		return out
	}
	out := make([]float32, len(payload))
	for i, b := range payload {
		out[i] = ulaw[b]
	}
	return out
}
