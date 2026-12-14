package catalog

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book
	Update(b Book) error
	Delete(id int) error
}

type MemoryStore struct {
	books  map[int]Book
	nextID int
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		books:  make(map[int]Book),
		nextID: 1,
	}
}

func cloneBook(b Book) Book {
	cp := b
	if b.Tags != nil {
		cp.Tags = make([]string, len(b.Tags))
		copy(cp.Tags, b.Tags)
	}
	return cp
}

func validateBook(b Book) error {
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("author must not be empty")
	}
	if b.Year < 1450 || b.Year > 2026 {
		return errors.New("year must be between 1450 and 2026")
	}
	return nil
}

func (m *MemoryStore) Add(b Book) (int, error) {
	if err := validateBook(b); err != nil {
		return 0, fmt.Errorf("add: %w", err)
	}
	id := m.nextID
	m.nextID++

	stored := cloneBook(b)
	stored.ID = id
	stored.Available = true
	m.books[id] = stored

	return id, nil
}

func (m *MemoryStore) Get(id int) (Book, error) {
	b, ok := m.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	return cloneBook(b), nil
}

func (m *MemoryStore) List() []Book {
	res := make([]Book, 0, len(m.books))
	for id := 1; id < m.nextID; id++ {
		if b, ok := m.books[id]; ok {
			res = append(res, cloneBook(b))
		}
	}
	return res
}

func (m *MemoryStore) Update(b Book) error {
	if _, ok := m.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	if err := validateBook(b); err != nil {
		return fmt.Errorf("update: %w", err)
	}
	m.books[b.ID] = cloneBook(b)
	return nil
}

func (m *MemoryStore) Delete(id int) error {
	if _, ok := m.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(m.books, id)
	return nil
}

func Search(s Store, query string) []Book {
	q := strings.ToLower(strings.TrimSpace(query))
	var res []Book
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) {
			res = append(res, b)
		}
	}
	return res
}

func TagIndex(s Store) map[string][]int {
	idx := make(map[string][]int)
	for _, b := range s.List() {
		for _, t := range b.Tags {
			idx[t] = append(idx[t], b.ID)
		}
	}
	return idx
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	return s.Update(b)
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available {
		return fmt.Errorf("return: book %d was not borrowed", id)
	}
	b.Available = true
	return s.Update(b)
}