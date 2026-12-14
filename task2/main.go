package main

import (
	"fmt"
	"sort"
	"strings"
)

type Inventory map[string]map[string]int

func Add(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}

	if inv == nil {
		return fmt.Errorf("inventory is nil")
	}
	if inv[branch] == nil {
		inv[branch] = make(map[string]int)
	}
	inv[branch][isbn] += n
	return nil
}
func Remove(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf(
			"quantity must be positive, got %d", n,
		)
	}

	books, ok := inv[branch]

	if !ok {
		return fmt.Errorf("unknown branch %q", branch)
	}

	if books[isbn] < n {
		return fmt.Errorf(
			"branch %s has only %d copies of %s",
			branch, books[isbn], isbn,
		)
	}

	books[isbn] -= n

	if books[isbn] == 0 {
		delete(books, isbn)
	}

	if len(books) == 0 {
		delete(inv, branch)
	}

	return nil
}

func Transfer(inv Inventory, from, to, isbn string, n int) error {
	if from == to {
		return fmt.Errorf(
			"cannot transfer within branch %s", from,
		)
	}

	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}

	return Add(inv, to, isbn, n)
}
func Total(inv Inventory, isbn string) int {
	total := 0

	for _, books := range inv {
		total += books[isbn]
	}

	return total
}

func Report(inv Inventory) string {
	var branches []string

	for branch := range inv {
		branches = append(branches, branch)
	}

	sort.Strings(branches)

	var lines []string

	for _, branch := range branches {
		books := inv[branch]

		var ids []string

		for isbn := range books {
			ids = append(ids, isbn)
		}

		sort.Strings(ids)

		var entries []string

		for _, isbn := range ids {
			entries = append(
				entries,
				fmt.Sprintf("%s=%d", isbn, books[isbn]),
			)
		}

		lines = append(
			lines,
			branch+": "+strings.Join(entries, ", "),
		)
	}

	return strings.Join(lines, "\n")
}

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
	}
}

func main() {
	fmt.Println()

	inv := make(Inventory)

	const a = "0306406152"
	const b = "123456789X"

	// Add books
	check(Add(inv, "Astana", a, 5))
	check(Add(inv, "Astana", b, 2))
	check(Add(inv, "Almaty", a, 1))
	check(Add(inv, "Shymkent", b, 1))

	// Print report
	fmt.Println(Report(inv))
	fmt.Printf("total %s: %d\n", a, Total(inv, a))

	// Transfer books
	check(Transfer(inv, "Astana", "Almaty", a, 2))

	// Remove books
	check(Remove(inv, "Almaty", a, 3))
	check(Remove(inv, "Shymkent", b, 1))

	// Test errors
	check(Remove(inv, "Aktobe", b, 1))
	check(Add(inv, "Astana", b, -2))
	check(Transfer(inv, "Astana", "Almaty", b, 5))
	check(Transfer(inv, "Astana", "Astana", b, 1))

	// Final report
	fmt.Println("--- after changes ---")
	fmt.Println(Report(inv))
	fmt.Printf("branches: %d | total %s: %d\n", len(inv), a, Total(inv, a))
}
