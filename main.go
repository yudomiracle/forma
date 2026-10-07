package main

import "fmt"

func main() {
	store := NewFurnitureStore()

	store.Create(Furniture{Name: "Диван", Category: "Мягкая мебель", Price: 150000, Remainder: 5, Status: "in_stock"})
	store.Create(Furniture{Name: "Стол", Category: "Столы", Price: 80000, Remainder: 3, Status: "in_stock"})
	fmt.Println("после создания:", store.List())

	updated, ok := store.Update(1, Furniture{Name: "Большой диван", Category: "Мягкая мебель", Price: 200000, Remainder: 5, Status: "in_stock"})
	fmt.Println("update 1:", updated, ok)
	fmt.Println("после update:", store.List())

	_, ok = store.Update(99, Furniture{Name: "Призрак"})
	fmt.Println("update 99:", ok)

	deleted := store.Delete(2)
	fmt.Println("delete 2:", deleted)
	fmt.Println("после delete:", store.List())

	deleted = store.Delete(2)
	fmt.Println("delete 2 повторно:", deleted)

	_, ok = store.Get(2)
	fmt.Println("get 2 после удаления:", ok)
}
