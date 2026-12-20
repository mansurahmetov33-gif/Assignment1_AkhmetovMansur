# Assignment 1. Library loans in Go

Open this folder in a terminal with Go 1.26 or later. Read the assignment brief before editing.

1. Implement the missing parts of catalog/catalog.go and main.go.
2. Run `go test -v ./...`. The five supplied checks fail until you implement the missing behavior. They cover only part of the brief.
3. Run `go run .` and compare all 16 lines with expected.txt. The program must calculate the results. Do not read the expected output as input.
4. Run `go fmt ./...` and repeat the checks. Keep the supplied tests in your submission.

## Student notes

Replace these prompts with your own answers in English.

- Your name, group and repository link
- How to run the program
- Why the slice and the map serve different purposes
- How you distinguish a missing ID from position zero
- Which two calls you defer, when their arguments are evaluated and why the summary reflects the final state
- Two additional checks with inputs, expected results and observed results
- Sources used and a written acknowledgement of any AI assistance


# Assignment 1 - Library Loans in Go

Student: Akhmetov Mansur
Group: SE2517
Course: Advanced Programming 1
Repository: https://github.com/mansurahmetov33-gif/A1_Starter

## Project Description

This project is a library management system written in Go.
The program allows users to add books, search for them by ID,
borrow books for a specific period and return them.

The project is divided into two packages: catalog, which contains
the main logic, and main, which demonstrates the operations
and displays the results.

## Run Instructions

To run the program:

go run .

To run the tests:

go test ./...

## Slice and Map

I used a slice to store books and preserve their insertion order.
The map stores book IDs as keys and their positions in the slice
as values. Using both collections allows the program to find
books efficiently while keeping them in the correct order.

## Missing Keys

To check whether a book exists, I used the comma-ok syntax.
The boolean variable exists shows whether the ID is present
in the map. Checking only the position would be incorrect
because 0 is a valid index in the slice.

## Defer

I used two deferred calls to display the final summary and
the CLOSED message. The summary function receives a pointer
to the catalog, which allows it to access the final state
after all operations are completed.

Deferred calls are executed in reverse order, which is why
CLOSED is printed after the summary.

## Additional Checks

### Check 1 - Repeated Return

Starting state: Book 42 has already been returned.
Request: Return(42)
Expected result: AVAILABLE
Actual result: AVAILABLE
Final state: LoanDays remains 0.

### Check 2 - Invalid Loan Period

Starting state: Book 7 is already on loan for 30 days.
Request: Borrow(7, 31)
Expected result: INVALID_DAYS
Actual result: INVALID_DAYS
Final state: LoanDays remains 30.

Both checks confirmed that unsuccessful operations do not
change the state of the books.

## Testing

I tested the program using go run . and go test ./...
The console output matches the expected output provided
in the assignment. All starter tests and both additional
checks passed successfully.