package main

import (
	"fmt"
	"slices"
)

type pocket struct {
	floor        []int
	width, depth int
}

// Close a straight cross-section between two observed walls. Let fog be
// passable so an unseen connection can only disqualify a candidate.
func pockets(board []byte, w int) []pocket {
	n := len(board)
	seen := make([]int, n)
	opposite := make([]int, n)
	depth := make([]int, n)
	queue := make([]int, 0, 2200)
	stamp := 0
	var found []pocket
	for p, tile := range board {
		if tile == wall || tile == unknown || p%w < 1 || p%w >= w-1 ||
			p < w || p >= n-w {
			continue
		}
		for _, axis := range []int{1, w} {
			if board[p-axis] != wall {
				continue
			}
			width := 1
			for ; width <= 4; width++ {
				i := p + width*axis
				if i >= n-w || i%w == 0 || board[i] == unknown || board[i] == wall {
					break
				}
			}
			end := p + width*axis
			if width > 4 || end >= n-w || end%w == 0 || board[end] != wall {
				continue
			}
			for _, side := range []int{w / axis, -w / axis} {
				stamp++
				queue = queue[:0]
				hasOpposite := false
				for j := range width {
					door := p + j*axis
					seen[door] = stamp
					far := door - side
					if board[far] != wall {
						opposite[far] = stamp
						hasOpposite = hasOpposite || board[far] != unknown
					}
					near := door + side
					if board[near] != wall {
						seen[near], depth[near] = stamp, 1
						queue = append(queue, near)
					}
				}
				if !hasOpposite {
					continue
				}
				size, longest, bypass := 0, 0, false
				for k := 0; k < len(queue) && len(queue) < 2200; k++ {
					i := queue[k]
					if opposite[i] == stamp {
						bypass = true
						break
					}
					if board[i] != unknown {
						size++
						longest = max(longest, depth[i])
					}
					for _, j := range [...]int{i - 1, i + 1, i - w, i + w} {
						if j < 0 || j >= n || abs(j-i) == 1 && j/w != i/w ||
							board[j] == wall || seen[j] == stamp {
							continue
						}
						seen[j], depth[j] = stamp, depth[i]+1
						queue = append(queue, j)
					}
				}
				if bypass || len(queue) >= 2200 || size < 20 || longest < 7 {
					continue
				}
				f := make([]int, 0, size)
				for _, c := range queue {
					if board[c] != unknown {
						f = append(f, c)
					}
				}
				found = append(found, pocket{f, width, longest})
			}
		}
	}
	slices.SortStableFunc(found, func(a, b pocket) int {
		return len(b.floor) - len(a.floor)
	})
	used := make([]bool, n)
	distinct := found[:0]
	for _, p := range found {
		if slices.ContainsFunc(p.floor, func(c int) bool { return used[c] }) {
			continue
		}
		for _, c := range p.floor {
			used[c] = true
		}
		distinct = append(distinct, p)
	}
	return distinct
}

func pocketStats(board []byte, w int) string {
	var counts [4]int
	area, depth, twoWide := 0, 0, 0
	for _, p := range pockets(board, w) {
		area, depth = max(area, len(p.floor)), max(depth, p.depth)
		if p.width == 2 {
			twoWide++
		}
		for j, threshold := range [...]int{20, 50, 100, 200} {
			if len(p.floor) >= threshold {
				counts[j]++
			}
		}
	}
	return fmt.Sprintf("pockets20/50/100/200=%v maxArea=%d maxDepth=%d twoWide=%d",
		counts, area, depth, twoWide)
}
