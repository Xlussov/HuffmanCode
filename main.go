package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Xlussov/HuffmanCode/huffman"
)

func main() {
	mode := flag.String("mode", "encode", "encode or decode")
	inputFile := flag.String("input", "", "input file path")
	outputFile := flag.String("output", "", "output file path")
	flag.Parse()

	if *inputFile == "" || *outputFile == "" {
		log.Fatal("Specify input and output files")
	}

	data, err := os.ReadFile(*inputFile)
	if err != nil {
		log.Fatal(err)
	}

	switch *mode {
	case "encode":
		result, err := huffman.Encode(data)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(*outputFile, result, 0644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("The file was compressed successfully")
	case "decode":
		result, err := huffman.Decode(data)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(*outputFile, result, 0644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("The file was recovered successfully")
	default:
		log.Fatal("Unknown mode, use \"encode\" or \"decode\"")
	}
}
