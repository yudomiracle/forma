package main

import "fmt"

func main() {
	store := NewFurnitureStore()

	created := store.Create(Furniture{
		Name:      "Рабочее кресло",
		Category:  "Кресла",
		Price:     150000,
		Remainder: 7,
		Status:    "в наличии",
	})

	fmt.Println("created id: " + fmt.Sprint(created.ID))

	f, ok := store.Get(1)
	fmt.Println(f, ok)

	f, ok = store.Get(99)
	fmt.Println(f, ok)
}
