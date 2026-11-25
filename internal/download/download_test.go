package download

import "testing"

func TestComputeChunks(t *testing.T) {
	cases := []struct {
		name  string
		total int64
		n     int
		want  int
	}{
		{"even split", 100, 4, 4},
		{"remainder distributed", 10, 3, 3},
		{"threads exceed bytes", 3, 10, 3},
		{"single byte", 1, 6, 1},
		{"single thread", 100, 1, 1},
		{"zero total", 0, 6, 0},
		{"non-positive n", 100, 0, 1},
		{"large file typical", 1024 * 1024 * 500, 10, 10},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			chunks := computeChunks(c.total, c.n)
			if len(chunks) != c.want {
				t.Fatalf("got %d chunks, want %d", len(chunks), c.want)
			}
			if c.total <= 0 {
				return
			}
			var covered int64
			for i, ch := range chunks {
				if ch.start > ch.end {
					t.Fatalf("chunk %d is empty: %+v", i, ch)
				}
				if i == 0 && ch.start != 0 {
					t.Fatalf("first chunk starts at %d, want 0", ch.start)
				}
				if i > 0 && ch.start != chunks[i-1].end+1 {
					t.Fatalf("gap/overlap between chunk %d and %d: %+v %+v",
						i-1, i, chunks[i-1], ch)
				}
				covered += ch.end - ch.start + 1
			}
			if last := chunks[len(chunks)-1]; last.end != c.total-1 {
				t.Fatalf("last chunk ends at %d, want %d", last.end, c.total-1)
			}
			if covered != c.total {
				t.Fatalf("covered %d bytes, want %d", covered, c.total)
			}
		})
	}
}

func TestComputeChunksSizesBalanced(t *testing.T) {
	// Remainder must be spread so chunk sizes differ by at most one.
	chunks := computeChunks(10, 3)
	sizes := make(map[int64]int)
	for _, ch := range chunks {
		sizes[ch.end-ch.start+1]++
	}
	if len(sizes) > 2 {
		t.Fatalf("chunk sizes differ by more than one: %v", sizes)
	}
	for size := range sizes {
		if size != 3 && size != 4 {
			t.Fatalf("unexpected chunk size %d (want 3 or 4)", size)
		}
	}
}
