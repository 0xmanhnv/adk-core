package flag

import "regexp"

// Detector can check multiple regex patterns and returns the first match.
type Detector struct{ res []*regexp.Regexp }

// New creates a detector with a single regex pattern (backwards-compatible).
func New(pattern string) (*Detector, error) { return NewMulti([]string{pattern}) }

// NewMulti creates a detector with multiple regex patterns. Empty patterns are ignored.
func NewMulti(patterns []string) (*Detector, error) {
    compiled := make([]*regexp.Regexp, 0, len(patterns))
    for _, p := range patterns {
        if p == "" { continue }
        re, err := regexp.Compile(p)
        if err != nil { return nil, err }
        compiled = append(compiled, re)
    }
    return &Detector{res: compiled}, nil
}

// Detect tries all patterns and returns the earliest match (by start index).
func (d *Detector) Detect(b []byte) (bool, string) {
    if len(d.res) == 0 { return false, "" }
    best := [2]int{-1, -1}
    for _, re := range d.res {
        if loc := re.FindIndex(b); loc != nil {
            if best[0] == -1 || loc[0] < best[0] { best = [2]int{loc[0], loc[1]} }
        }
    }
    if best[0] == -1 { return false, "" }
    ex := string(b[best[0]:best[1]])
    if len(ex) > 512 { ex = ex[:512] }
    return true, ex
}


