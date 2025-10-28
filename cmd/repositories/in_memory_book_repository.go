package repositories

import (
	"errors"
	"server/cmd/models"
)

type InMemoryBookRepository struct {
	books  map[int]models.Book
	nextID int
}

func NewInMemoryBookRepository() *InMemoryBookRepository {
	// Crear el repositorio
	repo := &InMemoryBookRepository{
		books:  make(map[int]models.Book),
		nextID: 4, // Empezar desde 4 porque vamos a agregar 3 libros
	}

	// Agregar libros de ejemplo
	repo.books[1] = models.Book{
		ID:     1,
		Title:  "Cien años de soledad",
		Author: "Gabriel García Márquez",
		Year:   1967,
	}

	repo.books[2] = models.Book{
		ID:     2,
		Title:  "1984",
		Author: "George Orwell",
		Year:   1949,
	}

	repo.books[3] = models.Book{
		ID:     3,
		Title:  "Don Quijote de la Mancha",
		Author: "Miguel de Cervantes",
		Year:   1605,
	}

	return repo
}

func (r *InMemoryBookRepository) GetAll() ([]models.Book, error) {
	books := make([]models.Book, 0, len(r.books))
	for _, book := range r.books {
		books = append(books, book)
	}
	return books, nil
}
func (r *InMemoryBookRepository) GetByID(id int) (*models.Book, error) {
	book, exists := r.books[id]
	if !exists {
		return &models.Book{}, errors.New("book not found")
	}
	return &book, nil
}

func (r *InMemoryBookRepository) Create(book *models.Book) (models.Book, error) {
	book.ID = r.nextID
	r.books[r.nextID] = *book
	r.nextID++
	return *book, nil
}

func (r *InMemoryBookRepository) Update(id int, book models.Book) (models.Book, error) {
	if _, exists := r.books[id]; !exists {
		return models.Book{}, errors.New("book not found")
	}

	book.ID = id
	r.books[id] = book
	return r.books[id], nil
}
func (r *InMemoryBookRepository) Delete(id int) error {
	if _, exists := r.books[id]; !exists {
		return errors.New("book not found")
	}
	delete(r.books, id)
	return nil
}
