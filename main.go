package main

import (
	"example.com/assignment1/catalog"
	"fmt"
)

func describe(f catalog.Finder, id int) string {
	// TODO: use only the interface. Return one line without a trailing newline.

	book, exists := f.Lookup(id)

	if !exists {
		return fmt.Sprintf("%d MISSING", id)
	}

	if book.LoanDays == 0 {
		return fmt.Sprintf("%d %s AVAILABLE", book.ID, book.Title)
	}
	return fmt.Sprintf("%d %s LOAN %d", book.ID, book.Title, book.LoanDays)
}

func printSummary(c *catalog.Catalog) {
	// TODO: compute the totals from the current books.
	books := c.Books()
	available := 0
	onLoan := 0

	for _, book := range books {
		if book.LoanDays == 0 {
			available++
		} else {
			onLoan++
		}

	}

	fmt.Println("TOTAL", len(books), "AVAILABLE", available, "ON_LOAN", onLoan)
}

func main() {
	// TODO: register two deferred calls and run the sequence in the brief.
	// Add the fmt import when you start printing.

	var c catalog.Catalog

	defer fmt.Println("CLOSED")
	defer printSummary(&c)

	fmt.Println("ADD", 42, c.Add(42, "Dune"))
	fmt.Println("ADD", 7, c.Add(7, "Solaris"))
	fmt.Println("ADD", 42, c.Add(42, "Other"))
	fmt.Println("ADD", 0, c.Add(0, "Dune"))

	requests := []struct {
		id   int
		days int
	}{
		{42, 14},
		{42, 7},
		{7, 0},
		{99, 10},
		{7, 30},
	}
	for _, req := range requests {
		fmt.Println("BORROW", req.id, req.days, c.Borrow(req.id, req.days))
	}

	fmt.Println("RETURN", 42, c.Return(42))
	

	for _, book := range c.Books() {
		fmt.Println(describe(&c, book.ID))
	}
	fmt.Println(describe(&c, 99))
}
