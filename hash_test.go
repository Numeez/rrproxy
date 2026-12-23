package main

import (
	"fmt"
	"testing"
)

func TestMoveKeys(t *testing.T) {
	moveCounter := 0
	total := 100_000
	for i := 0; i < total; i++ {
		key := []byte(fmt.Sprintf("Key: %d", i))
		shardThree := shardFor(key, 3)
		shardFour := shardFor(key, 4)
		if shardThree != shardFour {
			moveCounter += 1
		}
	}
	t.Logf("moved %d of %d keys (%.1f%%)", moveCounter, total, 100*float64(moveCounter)/float64(total))
}

func TestMoveRingKeys(t *testing.T) {
	moveCounter := 0
	total := 100_000
	shardThree := NewRing(3, 100)
	shardFour := NewRing(4, 100)
	for i := 0; i < total; i++ {
		key := []byte(fmt.Sprintf("Key: %d", i))
		if shardThree.Get(key) != shardFour.Get(key) {
			moveCounter += 1
		}
	}
	t.Logf("moved %d of %d keys (%.1f%%)", moveCounter, total, 100*float64(moveCounter)/float64(total))
}
