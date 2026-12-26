package anagrams

import (
	"reflect"
	"testing"
)

func TestGroup(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want [][]string
	}{
		{"example", []string{"listen", "Go", "silent", "act", "cat", "tac", "enlist"}, [][]string{{"act", "cat", "tac"}, {"enlist", "listen", "silent"}}},
		{"ignores case", []string{"Tea", "eat"}, [][]string{{"Tea", "eat"}}},
		{"same letters, different count", []string{"aab", "abb"}, nil},
		{"other alphabets", []string{"été", "tée", "téé"}, [][]string{{"téé", "été"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Group(tt.in)
			if len(got) == 0 && len(tt.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Group(%q)\n got %q\nwant %q", tt.in, got, tt.want)
			}
		})
	}
}
