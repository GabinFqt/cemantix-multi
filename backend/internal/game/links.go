package game

import (
	"fmt"
	"strings"
)

// links are words that anybody would relate to a secret, and that the model may
// miss: it only knows the waiter ("serveur") as a computer. They are families
// of words, the closest first.
type links struct{ strong, fair []int }

// parseLinks reads lines such as "secret: strong words / fair words".
func (m *Model) parseLinks(file string) (map[string]links, error) {
	all := map[string]links{}
	for line := range strings.Lines(file) {
		secret, words, ok := strings.Cut(strings.TrimSpace(line), ": ")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		own, ok := m.exact[secret]
		if _, twice := all[secret]; twice || !ok {
			return nil, fmt.Errorf("links.txt: %q is unknown, or comes twice", secret)
		}
		seen := map[int]bool{m.family[own]: true}
		families := func(words string) (out []int, err error) {
			for _, w := range strings.Fields(words) {
				i, ok := m.exact[w]
				if !ok || seen[m.family[i]] {
					return nil, fmt.Errorf("links.txt, %s: %q is unknown, or comes twice", secret, w)
				}
				seen[m.family[i]] = true
				out = append(out, m.family[i])
			}
			return out, nil
		}
		strong, fair, _ := strings.Cut(words, "/")
		var l links
		var err error
		if l.strong, err = families(strong); err != nil {
			return nil, err
		}
		if l.fair, err = families(fair); err != nil {
			return nil, err
		}
		all[secret] = l
	}
	return all, nil
}

// raise returns the degrees to add to each family so that it gets the rank it
// deserves. best holds the degrees of each family, order the same ones sorted.
// The words that were there slide down a little.
func (l links) raise(best map[int]float64, order []float64) map[int]float64 {
	raised := map[int]float64{}
	spread := func(families []int, top, bottom int) {
		for i, f := range families {
			rank := top - (top-bottom)*i/len(families)
			if more := order[min(Found-rank, len(order)-1)] - best[f]; more > 0 {
				raised[f] = more
			}
		}
	}
	spread(l.strong, 990, 930)
	spread(l.fair, 900, 750)
	return raised
}
