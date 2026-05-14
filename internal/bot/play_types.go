package bot

import (
	"sort"
	"strconv"
	"strings"
)

type playCandidate struct {
	cardIDs []int
	score   float64
	kind    string
}

func (c playCandidate) key() string {
	ids := append([]int(nil), c.cardIDs...)
	sort.Ints(ids)
	sb := strings.Builder{}
	sb.WriteString(strconv.Itoa(len(ids)))
	sb.WriteByte(':')
	for i, id := range ids {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.Itoa(id))
	}
	return sb.String()
}

func hasDupSorted(ids []int) bool {
	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			return true
		}
	}
	return false
}
