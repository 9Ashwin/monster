package main

import (
	"context"
	"fmt"
	"github.com/ashwinyue/monster/pkg/id"
)

func main() {
	o := func(*id.SonyflakeOptions) {
		id.WithSonyflakeMachineId(1) // Custom machine ID; defaults to auto-detection.
	}

	snowIns := id.NewSonyflake(o)
	id := snowIns.Id(context.Background())
	fmt.Print("id is :", id)
}
