package main

import (
	"fmt"
	"strings"
)

const MinYear, MaxYear = 1450, 2026

type Publisher struct {
	Name, City string
}

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Pages     int
	Publisher Publisher
	Available bool
}

func NewBook(id int, title, author string, year, pages int, pub Publisher) (Book, error) {
	title = strings.TrimSpace(title)
	author = strings.TrimSpace(author)

	if id <= 0 {
		return Book{}, fmt.Errorf("id must be positive, got %d", id)
	}
	if title == "" {
		return Book{}, fmt.Errorf("title must not be empty")
	}
	if author == "" {
		return Book{}, fmt.Errorf("author must not be empty")
	}
	if year < MinYear || year > MaxYear {
		return Book{}, fmt.Errorf("year %d out of range %d-%d", year, MinYear, MaxYear)
	}
	if pages <= 0 {
		return Book{}, fmt.Errorf("pages must be positive, got %d", pages)
	}

	return Book{id, title, author, year, pages, pub, true}, nil
}

func Borrow(b *Book) error {
	if !b.Available {
		return fmt.Errorf("book %d (\"%s\") is already borrowed", b.ID, b.Title)
	}
	b.Available = false
	return nil
}

func Return(b *Book) error {
	if b.Available {
		return fmt.Errorf("book %d (\"%s\") is not borrowed", b.ID, b.Title)
	}
	b.Available = true
	return nil
}

func Describe(b Book) string {
	status := "borrowed"
	if b.Available {
		status = "available"
	}
	return fmt.Sprintf("#%d %s by %s (%d, %s, %s), %d pages, %s",
		b.ID, b.Title, b.Author, b.Year, b.Publisher.Name, b.Publisher.City, b.Pages, status)
}

func main() {
	pub := Publisher{"Steppe Press", "Astana"}

	b, err := NewBook(1, " The Gopher's Handbook ", "A. Gopher", 2026, 352, pub)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(Describe(b))

	_, err = NewBook(2, "   ", "A. Gopher", 2026, 352, pub)
	fmt.Println("error:", err)
	_, err = NewBook(3, "Old Book", "A. Gopher", 1200, 352, pub)
	fmt.Println("error:", err)
	_, err = NewBook(0, "No ID", "A. Gopher", 2026, 352, pub)
	fmt.Println("error:", err)

	fmt.Println("borrow:", Borrow(&b))
	fmt.Println("borrow:", Borrow(&b))
	fmt.Println(Describe(b))

	fmt.Println("return:", Return(&b))
	fmt.Println("return:", Return(&b))

	c := b
	c.Title = "A Changed Copy"
	c.Publisher.City = "Almaty"
	fmt.Println("original:", b.Title, "/", b.Publisher.City)
	fmt.Println("copy:    ", c.Title, "/", c.Publisher.City)
	fmt.Println("equal after copy?", b == c)
}
