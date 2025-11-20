package modules

import (
	"fmt"
	"math/rand"
	"time"
)

func RaandomGolang() {
	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	fmt.Println("Random int:", r.Int())
	fmt.Println("Random int n:", r.Intn(100))
	fmt.Println("Random float:", r.Float64())
}
