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
	"strconv"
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

// lexicon maps each word to its base form: "chevaux" to "cheval", "mange" to
// "manger". A word that is its own base form stays so ("porte" is not "porter"),
// unless hardly anybody uses it that way: "chiens" is also a rare adjective.
func lexicon(path string) (map[string]string, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	base, best := map[string]string{}, map[string]float64{}
	for line := range strings.Lines(string(body)) {
		// The columns are described in the first line of the file.
		f := strings.Split(line, "\t")
		word := f[0]
		if len(f) < 10 || len([]rune(word)) < 2 || strings.IndexFunc(word, func(r rune) bool { return !unicode.IsLower(r) && r != '-' }) >= 0 {
			continue
		}
		films, _ := strconv.ParseFloat(f[8], 64)
		books, _ := strconv.ParseFloat(f[9], 64)
		use := films + books
		if f[2] == word {
			use *= 10
		}
		if _, seen := base[word]; !seen || use > best[word] {
			base[word], best[word] = f[2], use
		}
	}
	for _, w := range extra {
		base[w] = w
	}
	return base, nil
}

// convert writes a header line "words dimensions", the words one per line, each
// followed by its base form if that is another word, then
// one signed byte per dimension: angles are all the game needs, and they
// survive the rounding.
func convert(path string, known map[string]string) (int, []byte, error) {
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
		base, ok := known[word]
		if !ok {
			continue
		}
		delete(known, word) // no duplicates
		kept++
		words.WriteString(word)
		if base != word {
			words.WriteString(" " + base)
		}
		words.WriteString("\n")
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
