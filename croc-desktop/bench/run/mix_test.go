package main

import "testing"

func TestParseMix(t *testing.T) {
	cases := map[string]struct{ in, want string }{
		"percent of raw bytes": {
			"[debug] croc.go:1: adaptive compression stats: raw=1000 wire=400 mix=stored=0 huffman=100 s2=400 zstd=500\n",
			"0/10/40/50",
		},
		"takes the last line": {
			"adaptive compression stats: raw=10 wire=5 mix=stored=10 huffman=0 s2=0 zstd=0\n" +
				"adaptive compression stats: raw=20 wire=5 mix=stored=0 huffman=0 s2=0 zstd=20\n",
			"0/0/0/100",
		},
		"absent":          {"nothing to see here", ""},
		"zero total":      {"adaptive compression stats: raw=0 wire=0 mix=stored=0 huffman=0 s2=0 zstd=0", ""},
		"malformed":       {"adaptive compression stats: mix=stored=x huffman=1", ""},
		"windows newline": {"adaptive compression stats: raw=2 wire=1 mix=stored=1 huffman=0 s2=1 zstd=0\r\n", "50/0/50/0"},
	}
	for name, c := range cases {
		if got := parseMix(c.in); got != c.want {
			t.Errorf("%s: parseMix = %q, want %q", name, got, c.want)
		}
	}
}
