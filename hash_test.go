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
