package id

import (
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func RandomNumeric(size int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	if size <= 0 {
		panic("{ size : " + strconv.Itoa(size) + " } must be more than 0 ")
	}
	var value strings.Builder
	for range size {
		value.WriteString(strconv.Itoa(r.Intn(10)))
	}

	return value.String()
}
