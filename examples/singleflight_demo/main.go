package main

import (
	"fmt"
	"golang.org/x/sync/singleflight"
	"sync"
)

func main() {
	var sg singleflight.Group
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			v, err, shared := sg.Do("key", func() (any, error) {
				// Your expensive work goes here, such as a database query.
				fmt.Println("get one")
				return "value", nil
			})
			if err != nil {
				panic(err)
			}
			fmt.Printf("v: %v, shared: %v\n", v, shared)
		})
	}
	wg.Wait()
}
