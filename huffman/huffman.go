package huffman

import (
	"bytes"
	"encoding/gob"
	"errors"
	"sort"
)

type Node struct {
	Char  byte
	Freq  int
	Left  *Node
	Right *Node
}

func buildTree(freqMap map[byte]int) *Node {
	nodes := []*Node{}
	for b, f := range freqMap {
		nodes = append(nodes, &Node{Char: b, Freq: f})
	}

	if len(nodes) == 1 {
		return &Node{
			Freq: nodes[0].Freq,
			Left: nodes[0],
		}
	}

	for len(nodes) > 1 {
		sort.Slice(nodes, func(i, j int) bool { return nodes[i].Freq < nodes[j].Freq })
		left := nodes[0]
		right := nodes[1]
		merged := &Node{Freq: left.Freq + right.Freq, Left: left, Right: right}
		nodes = append(nodes[2:], merged)
	}
	return nodes[0]
}

func buildCodes(node *Node, prefix string, codes map[byte]string) {
	if node.Left == nil && node.Right == nil {
		if prefix == "" {
			prefix = "0"
		}
		codes[node.Char] = prefix
		return
	}

	if node.Left != nil {
		buildCodes(node.Left, prefix+"0", codes)
	}
	if node.Right != nil {
		buildCodes(node.Right, prefix+"1", codes)
	}
}

func Encode(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty data")
	}

	freqMap := make(map[byte]int)
	for _, b := range data {
		freqMap[b]++
	}

	root := buildTree(freqMap)

	codes := make(map[byte]string)
	buildCodes(root, "", codes)

	var bitStr string
	for _, b := range data {
		bitStr += codes[b]
	}

	padding := (8 - len(bitStr)%8) % 8
	for i := 0; i < padding; i++ {
		bitStr += "0"
	}

	result := []byte{byte(padding)}

	for i := 0; i < len(bitStr); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			if i+j < len(bitStr) && bitStr[i+j] == '1' {
				b |= 1 << (7 - j)
			}
		}
		result = append(result, b)
	}

	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(codes); err != nil {
		return nil, err
	}

	final := append(buf.Bytes(), result...)

	return final, nil
}

func Decode(input []byte) ([]byte, error) {
	var codes map[byte]string
	buf := bytes.NewBuffer(input)

	dec := gob.NewDecoder(buf)
	if err := dec.Decode(&codes); err != nil {
		return nil, err
	}

	data := buf.Bytes()
	if len(data) == 0 {
		return nil, errors.New("no compressed data")
	}

	if len(codes) == 1 {
		var char byte
		for k := range codes {
			char = k
		}

		padding := int(data[0])
		totalBits := (len(data)-1)*8 - padding
		if totalBits < 0 {
			return nil, errors.New("corrupted padding")
		}

		return bytes.Repeat([]byte{char}, totalBits), nil
	}

	padding := int(data[0])
	data = data[1:]

	var bitStr string
	for _, b := range data {
		for i := 7; i >= 0; i-- {
			if (b>>i)&1 == 1 {
				bitStr += "1"
			} else {
				bitStr += "0"
			}
		}
	}

	if padding > 0 {
		bitStr = bitStr[:len(bitStr)-padding]
	}

	rev := make(map[string]byte)
	for k, v := range codes {
		rev[v] = k
	}

	var result []byte
	var current string

	for _, ch := range bitStr {
		current += string(ch)
		if val, ok := rev[current]; ok {
			result = append(result, val)
			current = ""
		}
	}

	return result, nil
}
