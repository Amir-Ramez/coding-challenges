package main

import (
	"io"
	"log"
	"os"
)

func countFrequencies(r io.Reader) (map[byte]int, error) {
	freq := make(map[byte]int)
	buf := make([]byte, 32*1024)

	for {
		n, err := r.Read(buf)

		for i := range n {
			freq[buf[i]]++
		}

		if err != nil {
			if err == io.EOF {
				return freq, nil
			}

			return nil, err
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalln("no file provided")
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
}
