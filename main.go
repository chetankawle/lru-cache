package main

import (
	"fmt"

	"github.com/chetankawle/lru-cache/lru"
)

func main() {
	cache, err := lru.NewLRU[int, int](3)
	if err != nil {
		fmt.Println(err)
		return
	}
	cache.Put(1, 1)
	cache.Put(2, 2)
	cache.Put(3, 3)

	fmt.Println(cache.Len())
	fmt.Println(cache.Get(2))
	cache.Put(7, 7)
	cache.Put(78, 78)

	cache.Get(78)
	cache.Put(90, 90)

	type Product struct {
		Name  string
		Price float64
	}

	products, _ := lru.NewLRU[int, Product](100)
	products.Put(42, Product{"Widget", 9.99})

	if p, ok := products.Get(42); ok {
		fmt.Printf("Product: %s :- %f\n", p.Name, p.Price)
	}

}
