package main

import (
	"errors"
	"fmt"
	"sort"

	"github.com/CludeIK/ap1-assignment1/task2/catalog"
)

func printBooks(books []catalog.Book) {
	for _, b := range books {
		status := "available"
		if !b.Available {
			status = "borrowed"
		}
		fmt.Printf("  #%d %-26s %-10s %d %s %v\n", b.ID, b.Title, b.Author, b.Year, status, b.Tags)
	}
}

func main() {
	var store catalog.Store = catalog.NewMemoryStore()

	tags := []string{"go", "beginner"}
	toAdd := []catalog.Book{
		{Title: "The Gopher's Handbook", Author: "A. Gopher", Year: 2026, Tags: tags},
		{Title: "Web Apps with Gin", Author: "D. Coder", Year: 2024, Tags: []string{"go", "web"}},
		{Title: "", Author: "Nobody", Year: 2020, Tags: []string{"invalid"}},
		{Title: "Concurrency in Practice", Author: "A. Gopher", Year: 2019, Tags: []string{"go", "concurrency"}},
		{Title: "SQL for Everyone", Author: "B. Data", Year: 2021, Tags: []string{"databases"}},
	}

	for _, b := range toAdd {
		id, err := store.Add(b)
		if err != nil {
			fmt.Printf("error: %v\n", err)
			continue
		}
		fmt.Printf("added %d %s\n", id, b.Title)
	}

	tags[0] = "CHANGED"

	fmt.Println("list:")
	printBooks(store.List())

	fmt.Println(`search "gopher":`)
	printBooks(catalog.Search(store, "gopher"))

	idx := catalog.TagIndex(store)
	sortedTags := make([]string, 0, len(idx))
	for t := range idx {
		sortedTags = append(sortedTags, t)
	}
	sort.Strings(sortedTags)
	for _, t := range sortedTags {
		fmt.Printf("tag %-14s %v\n", t, idx[t])
	}

	fmt.Printf("borrow 2: %v\n", catalog.Borrow(store, 2))
	fmt.Printf("borrow 2: %v\n", catalog.Borrow(store, 2))
	fmt.Printf("return 2: %v\n", catalog.Return(store, 2))
	fmt.Printf("delete 4: %v\n", store.Delete(4))

	_, err := store.Get(4)
	fmt.Printf("get 4: %v | is ErrNotFound: %v\n", err, errors.Is(err, catalog.ErrNotFound))

	fmt.Printf("borrow 9: %v\n", catalog.Borrow(store, 9))

	fmt.Println("final list:")
	printBooks(store.List())
}