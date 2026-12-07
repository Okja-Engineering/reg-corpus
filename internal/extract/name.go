package extract

import (
	"fmt"
	"strings"
)

// namePrefix is the anchor ID prefix of 1024.41 and its comments, the only
// anchors a record's name is taken from.
const namePrefix = "1024-41-"

// NameFor is the name in a record's ID, RX-41-<name>-NN, for a record
// whose action's first cite is anchor (ADR 0023, decision 16; the
// rulings' H1): the anchor ID's segments after "1024-41-", each
// upper-cased and joined by "-", a segment that starts with a digit glued
// to the one before it. So 1024-41-c-2-i gives C2-I, 1024-41-c-2-v-A-1
// gives C2-V-A1 and 1024-41-b-1-interp-1-i gives B1-INTERP1-I: it reads
// as the anchor ID the person sees, level by level, and carries nothing a
// model wrote. Every anchor of 1024.41 and its comments maps to a distinct
// name registry.ParseID accepts (TestNameFor). Any other string, an
// anchor of another section among them, is an error.
func NameFor(anchor string) (string, error) {
	rest, ok := strings.CutPrefix(anchor, namePrefix)
	if !ok {
		return "", fmt.Errorf("%q is not an anchor of 1024.41 or its comments", anchor)
	}
	var toks []string
	for _, seg := range strings.Split(rest, "-") {
		switch {
		case seg == "":
			return "", fmt.Errorf("%q has an empty segment", anchor)
		case seg[0] >= '0' && seg[0] <= '9':
			if len(toks) == 0 {
				return "", fmt.Errorf("%q starts with a number after 1024-41", anchor)
			}
			toks[len(toks)-1] += seg
		default:
			toks = append(toks, strings.ToUpper(seg))
		}
	}
	return strings.Join(toks, "-"), nil
}
