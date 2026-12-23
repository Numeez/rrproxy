package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"

	"github.com/cespare/xxhash/v2"
)

type Ring struct {
	points []point
}

type point struct {
	pos     uint64
	backend int
}

func NewRing(n, virtualNode int) Ring {
	points := make([]point, 0, n*virtualNode)
	for i := range n {
		for j := range virtualNode {

			points = append(points, point{
				pos:     xxhash.Sum64([]byte(fmt.Sprintf("shard-hash-%d:%d", i, j))),
				backend: i,
			})

		}
	}
	slices.SortFunc(points, func(a, b point) int { return cmp.Compare(a.pos, b.pos) })
	return Ring{
		points: points,
	}
}

func (r Ring) Get(key []byte) int {
	h := xxhash.Sum64(key)
	i := sort.Search(len(r.points), func(i int) bool {
		return r.points[i].pos >= h
	})
	if i == len(r.points) {
		i = 0
	}
	return r.points[i].backend
}
