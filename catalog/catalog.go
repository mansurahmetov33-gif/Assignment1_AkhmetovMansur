package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	// TODO: add private storage for ordered books and an ID index.

	books []Book
	index map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	// TODO: validate the record and add it once.
	if id <0 || title == ""{
		return false
	}

	if c.index == nil{
		c.index = make(map[int]int)
	}

	_, exists := c.index[id]

	if exists == true{
		return false
	}

	c.books = append(c.books, Book{id, title, 0})

	c.index[id] = len(c.books) - 1
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	// TODO: find the ID using your index.
	
	pos, exists := c.index[id]

	if !exists{
		return Book{}, false
	}

	return c.books[pos], true
}

func (c *Catalog) Books() []Book {
	// TODO: return an independent copy in arrival order.
	result := make([]Book, len(c.books))
	copy(result, c.books)

	return result
}

func ValidPeriod(days int) bool {
	// TODO: check both limits.

	return days >= 1 && days <= 30
}

func (c *Catalog) Borrow(id, days int) string {
	// TODO: check errors in the order given in the brief.
	pos, exists := c.index[id]

	if !exists{
		return "MISSING"
	}

	if !ValidPeriod(days){
		return "INVALID_DAYS"
	}

	if c.books[pos].LoanDays > 0{
		return "ON_LOAN"
	}

	c.books[pos].LoanDays = days
	return "OK"
}

func (c *Catalog) Return(id int) string {
	// TODO: update the book only on a successful return.
	pos, exists := c.index[id]

	if !exists{
		return "MISSING"
	}

	if c.books[pos].LoanDays == 0{
		return "AVAILABLE"
	}
	c.books[pos].LoanDays = 0

	return "OK"
}
