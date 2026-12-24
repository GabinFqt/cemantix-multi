// Package game holds the rules, without any network: the words, how close they
// are to each other, and the puzzle of finding one.
package game

import (
	"bytes"
	_ "embed"
	"fmt"
	"math"
	"strings"
)

//go:embed words.bin
var wordsFile []byte

//go:embed secrets.txt
var secretsFile string

//go:embed riddles.txt
var riddlesFile string

//go:embed links.txt
var linksFile string

// Model knows the words and their meaning, as vectors. It is read only, so all
// the rooms share it.
type Model struct {
	words    []string       // the most frequent first
	exact    map[string]int // index in words
	folded   map[string]int // same, without accents: the most frequent word wins
	family   []int          // by index in words, the same for all the forms of a word
	dims     int
	vectors  []byte // dims signed bytes per word
	norms    []float64
	Secrets  []string // the words worth guessing
	isSecret []bool   // same, by index in words
	riddles  map[string]string
	links    map[string]links
}

// Load reads the words built into the program.
func Load() (*Model, error) {
	m, err := parse(wordsFile, secretsFile)
	if err != nil {
		return nil, err
	}
	m.riddles = parseRiddles(riddlesFile)
	m.links, err = m.parseLinks(linksFile)
	return m, err
}

func parseRiddles(file string) map[string]string {
	riddles := map[string]string{}
	for line := range strings.Lines(file) {
		if word, riddle, ok := strings.Cut(strings.TrimSpace(line), ": "); ok && !strings.HasPrefix(line, "#") {
			riddles[word] = riddle
		}
	}
	return riddles
}

func parse(file []byte, secrets string) (*Model, error) {
	header, rest, _ := bytes.Cut(file, []byte("\n"))
	var n, dims int
	if _, err := fmt.Sscanf(string(header), "%d %d", &n, &dims); err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}
	m := &Model{dims: dims, words: make([]string, n), family: make([]int, n), norms: make([]float64, n), exact: make(map[string]int, n), folded: make(map[string]int, n)}
	families := map[string]int{}
	for i := range n {
		line, next, ok := bytes.Cut(rest, []byte("\n"))
		if !ok {
			return nil, fmt.Errorf("the list of words is cut short")
		}
		w, base, other := strings.Cut(string(line), " ")
		if !other {
			base = w
		}
		if _, ok := families[base]; !ok {
			families[base] = len(families)
		}
		m.family[i] = families[base]
		m.words[i], m.exact[w], rest = w, i, next
		if f := fold(w); f != "" {
			if _, taken := m.folded[f]; !taken {
				m.folded[f] = i
			}
		}
	}
	if len(rest) != n*dims {
		return nil, fmt.Errorf("%d bytes of vectors instead of %d", len(rest), n*dims)
	}
	m.vectors = rest
	for i := range n {
		m.norms[i] = math.Sqrt(float64(m.dot(i, i)))
	}
	seen := map[string]bool{}
	for line := range strings.Lines(secrets) {
		if strings.HasPrefix(line, "#") {
			continue
		}
		for _, w := range strings.Fields(line) {
			if _, ok := m.exact[w]; !ok {
				return nil, fmt.Errorf("secrets.txt: %q is not a word of the model", w)
			}
			if !seen[w] {
				seen[w] = true
				m.Secrets = append(m.Secrets, w)
			}
		}
	}
	if len(m.Secrets) == 0 {
		return nil, fmt.Errorf("secrets.txt has no word")
	}
	m.markSecrets()
	return m, nil
}

func (m *Model) dot(a, b int) (sum int32) {
	va, vb := m.vectors[a*m.dims:(a+1)*m.dims], m.vectors[b*m.dims:(b+1)*m.dims]
	for i, x := range va {
		sum += int32(int8(x)) * int32(int8(vb[i]))
	}
	return sum
}

// temp is how close two words are, from -100 to 100.
func (m *Model) temp(a, b int) float64 {
	return 100 * float64(m.dot(a, b)) / (m.norms[a] * m.norms[b])
}

// find returns the word that a player means. Accents are optional: phones make
// them tedious.
func (m *Model) find(typed string) (int, bool) {
	if i, ok := m.exact[typed]; ok {
		return i, true
	}
	i, ok := m.folded[fold(typed)]
	return i, ok
}

var unaccent = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i",
	"ô", "o", "ö", "o", "ù", "u", "û", "u", "ü", "u", "ÿ", "y", "ç", "c", "ñ", "n", "-", "",
)

func fold(s string) string { return unaccent.Replace(s) }

// tidy undoes what keyboards do to a word.
func tidy(s string) string {
	s = strings.ToLower(strings.TrimSpace(strings.ToValidUTF8(s, "")))
	return strings.NewReplacer("œ", "oe", "æ", "ae").Replace(strings.Trim(s, ".,;:!?'’\"« »"))
}
