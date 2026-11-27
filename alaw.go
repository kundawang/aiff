package aiff

import "fmt"

// G.711 A-law companding, as used by the AIFC "alaw" and "ALAW" compression
// types.
//
// 8 bit A-law code words are decoded to 16 bit signed linear PCM values in the
// [-32256, 32256] range, which is the representation the rest of the package
// uses for decoded audio. Encoding accepts 16 bit signed linear PCM values and
// produces 8 bit code words.
//
// The tables are built from the reference G.711 algorithm (ITU-T G.711) so
// that decoding matches libsndfile/ffmpeg byte for byte and encoding picks the
// same code word as those implementations.

// alawSegAEnd holds the segment end points of the A-law encoder, as defined by
// the reference implementation (see libavcodec's pcm_tablegen.h).
var alawSegAEnd = [8]int{0x1F, 0x3F, 0x7F, 0xFF, 0x1FF, 0x3FF, 0x7FF, 0xFFF}

// alawDecodeTable maps an 8 bit A-law code word to its 16 bit linear value.
var alawDecodeTable = func() [256]int16 {
	var table [256]int16
	for i := range table {
		table[i] = int16(alaw2linear(uint8(i)))
	}
	return table
}()

// alaw2linear implements the G.711 A-law expansion of a single code word.
func alaw2linear(a uint8) int {
	// The code word is stored with every other bit inverted.
	a ^= 0x55
	// Extract the quantization bits and the segment number.
	t := int(a&0x0F) << 4
	seg := int(a&0x70) >> 4
	switch seg {
	case 0:
		t += 8
	case 1:
		t += 0x108
	default:
		t += 0x108
		t <<= seg - 1
	}
	// The most significant bit is the sign bit.
	if a&0x80 != 0 {
		return t
	}
	return -t
}

// alawEncodeTable maps a sample shifted right by 3 and offset by 4096 (so
// that it ranges over [0, 8192)) to its A-law code word. Only the 13 most
// significant bits of a 16 bit sample determine the code word.
var alawEncodeTable = func() [8192]uint8 {
	var table [8192]uint8
	for i := range table {
		// i is the biased 13 bit value, undo the bias to get the value the
		// reference encoder operates on.
		table[i] = alawEncode(i - 4096)
	}
	return table
}()

// alawEncode compresses a 13 bit signed linear value into an A-law code word.
func alawEncode(pcm int) byte {
	var mask int
	if pcm >= 0 {
		mask = 0xD5 // sign (7th) bit = 1
	} else {
		mask = 0x55 // sign bit = 0
		pcm = -pcm - 1
	}
	// Convert the scaled magnitude to a segment number.
	seg := 8
	for i, end := range alawSegAEnd {
		if pcm <= end {
			seg = i
			break
		}
	}
	if seg >= 8 {
		// Out of range, return the maximum value.
		return byte(0x7F ^ mask)
	}
	aval := seg << 4
	if seg < 2 {
		aval |= (pcm >> 1) & 0x0F
	} else {
		aval |= (pcm >> seg) & 0x0F
	}
	return byte(aval ^ mask)
}

// alawDecodeSample decodes an 8 bit A-law code word into 16 bit linear PCM.
func alawDecodeSample(b byte) int {
	return int(alawDecodeTable[b])
}

// alawEncodeSample encodes a 16 bit signed linear PCM sample into an 8 bit
// A-law code word. Values outside of the 16 bit signed range are clamped.
func alawEncodeSample(sample int) byte {
	if sample > 32767 {
		sample = 32767
	} else if sample < -32768 {
		sample = -32768
	}
	return alawEncodeTable[(sample+32768)>>3]
}

// DecodeALaw expands 8 bit G.711 A-law code words into 16 bit signed linear
// PCM samples, one value per code word. The code words are interpreted in
// order, so interleaved stereo stays interleaved.
func DecodeALaw(codeWords []byte) []int {
	out := make([]int, len(codeWords))
	for i, b := range codeWords {
		out[i] = alawDecodeSample(b)
	}
	return out
}

// EncodeALaw compresses 16 bit signed linear PCM samples into 8 bit G.711
// A-law code words. Samples are compressed in order, so interleaved stereo
// stays interleaved. Values outside of the 16 bit signed range are rejected
// with an ErrInvalidSample wrapped error rather than clamped.
func EncodeALaw(samples []int) ([]byte, error) {
	out := make([]byte, len(samples))
	for i, s := range samples {
		if s < -32768 || s > 32767 {
			return nil, fmt.Errorf("%w: %d can't be encoded as G.711, samples must be 16 bit signed PCM", ErrInvalidSample, s)
		}
		out[i] = alawEncodeSample(s)
	}
	return out, nil
}
