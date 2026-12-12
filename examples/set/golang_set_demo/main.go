package main

import (
	"fmt"
	mapset "github.com/deckarep/golang-set"
)

func main() {
	// The default set is thread-safe; when that is not needed, create one with
	// NewThreadUnsafeSet. The usage is identical.
	s1 := mapset.NewSet(1, 2, 3, 4)
	fmt.Println("s1 contains 3: ", s1.Contains(3))
	fmt.Println("s1 contains 5: ", s1.Contains(5))

	// The interface parameter accepts any type.
	s1.Add("poloxue")
	fmt.Println("s1 contains poloxue: ", s1.Contains("poloxue"))
	s1.Remove(3)
	fmt.Println("s1 contains 3: ", s1.Contains(3))

	s2 := mapset.NewSet(1, 3, 4, 5)

	// Union
	fmt.Println(s1.Union(s2))
	mapset.NewThreadUnsafeSet()
}
