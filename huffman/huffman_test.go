package huffman

import (
	"bytes"
	"testing"
)

func encodeDecodeCheck(t *testing.T, input []byte) {
	encoded, err := Encode(input)
	if err != nil {
		t.Fatalf("Encode returned error: %v", err)
	}

	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatalf("Decode returned error: %v", err)
	}

	if !bytes.Equal(input, decoded) {
		t.Fatalf("Decoded output mismatch:\nExpected: %v\nGot:      %v", input, decoded)
	}
}

func TestSimpleString(t *testing.T) {
	input := []byte("hello world")
	encodeDecodeCheck(t, input)
}

func TestRepeatingCharacters(t *testing.T) {
	input := []byte("aaaaaaaaabbbbcc")
	encodeDecodeCheck(t, input)
}

func TestSingleCharacter(t *testing.T) {
	input := []byte("aaaaaa")
	encodeDecodeCheck(t, input)
}

func TestBinaryData(t *testing.T) {
	input := []byte{0x00, 0xFF, 0x10, 0x10, 0x10, 0xAB, 0xCD}
	encodeDecodeCheck(t, input)
}

func TestUnicodeBytes(t *testing.T) {
	input := []byte{240, 159, 152, 128}
	encodeDecodeCheck(t, input)
}

func TestLongText(t *testing.T) {
	input := bytes.Repeat([]byte("GoLang Huffman Test! "), 1000)
	encodeDecodeCheck(t, input)
}

func TestEmptyData(t *testing.T) {
	_, err := Encode([]byte{})
	if err == nil {
		t.Fatalf("Encode should return error on empty input")
	}
}

func TestDecodeInvalid(t *testing.T) {
	_, err := Decode([]byte{1, 2, 3})
	if err == nil {
		t.Fatalf("Decode must fail on invalid input")
	}
}
