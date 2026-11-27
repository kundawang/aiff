package aiff

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func ExampleDecoder_Duration() {
	path, _ := filepath.Abs("fixtures/kick.aif")
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	c := NewDecoder(f)
	d, _ := c.Duration()
	fmt.Printf("kick.aif has a duration of %f seconds\n", d.Seconds())
	// Output:
	// kick.aif has a duration of 0.203356 seconds
}

func ExampleDecoder_IsValidFile() {
	f, err := os.Open("fixtures/kick.aif")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	fmt.Printf("is this file valid: %t", NewDecoder(f).IsValidFile())
	// Output: is this file valid: true
}

func ExampleDecoder_IsALaw() {
	f, err := os.Open("fixtures/alaw.aiff")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	d := NewDecoder(f)
	buf, err := d.FullPCMBuffer()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("A-law: %t, stored %d bits, decoded %d bits\n",
		d.IsALaw(), d.SampleBitDepth(), d.DecodedBitDepth())
	fmt.Println(buf.Data[:4])
	// Output:
	// A-law: true, stored 8 bits, decoded 16 bits
	// [-5504 -5248 -32256 -8]
}

func ExampleDecoder_IsALaw_encode() {
	// 16 bit signed PCM samples are compressed to 8 bit A-law code words and
	// written to an AIFC container. Note that A-law is lossy: the decoded
	// values are the quantization cells, not the original samples.
	codeWords, err := EncodeALaw([]int{0, 1000, -1000})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("% x\n", codeWords)
	fmt.Println(DecodeALaw(codeWords))
	// Output:
	// d5 fa 7a
	// [8 1008 -1008]
}
