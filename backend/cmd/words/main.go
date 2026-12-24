// Command words builds internal/game/words.bin, the word vectors of the game.
// It is only needed to change the vocabulary: the result is in the repository.
//
//	go run ./cmd/words frWac.bin Lexique383.tsv internal/game/words.bin
//
// It keeps the words that are both in the frWac model (word2vec format, most
// frequent first) and in the Lexique dictionary, which removes names and typos.
// See the README for the sources.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"strings"
	"unicode"
)

// extra are everyday words that Lexique is too old, or too strict, to have.
var extra = []string{"blog", "smartphone", "wifi", "tablette", "covoiturage", "selfie", "emoji", "podcast"}

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: words vectors.bin Lexique383.tsv words.bin")
	}
	known, err := lexicon(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	n, out, err := convert(os.Args[1], known)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(os.Args[3], out, 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("%d words, %d MB", n, len(out)>>20)
}

func lexicon(path string) (map[string]bool, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, w := range extra {
		known[w] = true
	}
	for line := range strings.Lines(string(body)) {
		word, _, _ := strings.Cut(line, "\t")
		if len([]rune(word)) > 1 && strings.IndexFunc(word, func(r rune) bool { return !unicode.IsLower(r) && r != '-' }) < 0 {
			known[word] = true
		}
	}
	return known, nil
}

// convert writes a header line "words dimensions", the words one per line, then
// one signed byte per dimension: angles are all the game needs, and they
// survive the rounding.
func convert(path string, known map[string]bool) (int, []byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, nil, err
	}
	defer f.Close()
	in := bufio.NewReaderSize(f, 1<<20)
	var total, dims int
	if _, err := fmt.Fscanf(in, "%d %d\n", &total, &dims); err != nil {
		return 0, nil, err
	}
	var words, vectors bytes.Buffer
	kept, raw := 0, make([]byte, 4*dims)
	for range total {
		word, err := in.ReadString(' ')
		if err != nil {
			return 0, nil, err
		}
		if _, err := io.ReadFull(in, raw); err != nil {
			return 0, nil, err
		}
		word = strings.TrimSpace(word)
		if !known[word] {
			continue
		}
		delete(known, word) // no duplicates
		kept++
		words.WriteString(word + "\n")
		values, peak := make([]float64, dims), 0.0
		for i := range values {
			values[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:])))
			peak = max(peak, math.Abs(values[i]))
		}
		for _, v := range values {
			vectors.WriteByte(byte(int8(math.Round(v / peak * 127))))
		}
	}
	out := fmt.Appendf(nil, "%d %d\n", kept, dims)
	return kept, append(append(out, words.Bytes()...), vectors.Bytes()...), nil
}
