# Huffman Coding in Go

This repository implements a **lossless data compression tool** based on the **Huffman coding algorithm**. It features both a library for Go applications and a Command Line Interface (CLI) for compressing files.

---

## 📘 Features

- **Efficient Compression**: Reduces file size based on character frequency.
- **Serialization**: Uses `encoding/gob` to store the decoding map alongside the compressed data.
- **Bitwise Operations**: Handles bit-level packing for maximum space saving.
- **CLI Support**: Simple flags to encode and decode files directly from the terminal.

---

## 🧠 How It Works

The core of the algorithm is the construction of a binary tree based on character frequencies:

1.  **Frequency Analysis**: Count how many times each character appears in the data.
2.  **Leaf Nodes**: Create a node for each character.
3.  **Building the Tree**:
    - Sort nodes by frequency (ascending).
    - Take the two nodes with the lowest frequencies.
    - Merge them into a new parent node (sum of their frequencies).
    - Repeat until only one root node remains.
4.  **Assigning Codes**: Traverse the tree. Moving **left** adds a `0`, moving **right** adds a `1`.

### Visualization
Here is a visual representation of how a Huffman tree organizes characters based on frequency (example):

![Huffman Tree Visualization](./assets/huffman_tree.png)

*High-frequency characters (like 'a') end up near the top with short codes, while rarer characters are deeper with longer codes.*

---

## 🚀 CLI Usage

You can use the tool directly from the terminal to compress and decompress files.

### 1. Compression (Encode)
Read a text file and save the compressed binary data.

```bash
go run main.go -mode=encode -input="data.txt" -output="compressed.bin"
````

> **Output:** `The file was compressed successfully`

### 2\. Decompression (Decode)

Read the binary file and restore the original text.

```bash
go run main.go -mode=decode -input="compressed.bin" -output="restored.txt"
```

> **Output:** `The file was recovered successfully`

-----

## 🧩 Library Example

You can also use the `huffman` package in your own Go code.

### Encoding Data

```go
import (
    "fmt"
    "[github.com/Xlussov/HuffmanCode/huffman](https://github.com/Xlussov/HuffmanCode/huffman)"
)

func main() {
    text := []byte("beep boop beer!")
    
    // Returns compressed bytes (map + data)
    compressed, err := huffman.Encode(text)
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("Original: %d bytes, Compressed: %d bytes\n", len(text), len(compressed))
}
```

### Decoding Data

```go
func main() {
    // Assuming 'compressed' is your byte slice from the previous step
    restored, err := huffman.Decode(compressed)
    if err != nil {
        panic(err)
    }

    fmt.Println(string(restored)) // "beep boop beer!"
}
```

-----

## 🧪 Run Tests

To ensure everything is working correctly:

```bash
go test ./...
```

-----

© 2025 Danil Xlussov — Huffman compression implementation in Go.