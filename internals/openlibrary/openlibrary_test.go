package openlibrary

import (
	"errors"
	"fmt"
	"testing"
)

func TestOpenLibraryInit(t *testing.T) {
	got, err := NewOpenLibrary("9798999577061")
	if err != nil {
		t.Fatalf("Unable to init OpenLibrary: %s", err.Error())
	}
	if got == nil {
		t.Fatalf("Unable to init OpenLibrary: result is nil with no errors")
	}
}

func TestApiUrlGen(t *testing.T) {
	ol, err := NewOpenLibrary("9798999577061")
	if err != nil {
		t.Fatalf("Unable to init OpenLibrary: %s", err.Error())
	}
	got := ol.GetAPIUrl()
	if got != "https://openlibrary.org/isbn/9798999577061.json" {
		t.Fatalf("Invalid API url: %s", got)
	}
}

func TestZeroValueISBN(t *testing.T) {
	_, err := NewOpenLibrary("")
	if err == nil {
		t.Fatalf("Failed to reject missing ISBN")
	}
	if !errors.Is(err, ErrMissingISBN) {
		t.Fatalf("Unexpected error: %s", err.Error())
	}
}

func TestInvalidISBNLen(t *testing.T) {
	_, err := NewOpenLibrary("123")
	if err == nil {
		t.Fatalf("Failed to reject invalid ISBN")
	}
	if !errors.Is(err, ErrInvalidISBNLength) {
		t.Fatalf("Unexpected error: %s", err.Error())
	}
}

func TestInvalidISBNDigitType(t *testing.T) {
	_, err := NewOpenLibrary("test!")
	if err == nil {
		t.Fatalf("Failed to reject invalid ISBN")
	}
	if !errors.Is(err, ErrInvalidISBNDigits) {
		t.Fatalf("Unexpected error: %s", err.Error())
	}

}

func TestInvalidISBNCheckDigit(t *testing.T) {
	_, err := NewOpenLibrary("9798999577063")
	if err == nil {
		t.Fatalf("Failed to reject invalid check digit")
	}
	if !errors.Is(err, ErrInvalidISBNCheckDigit) {
		t.Fatalf("Invalid error code for check digit test: %v", err)
	}
}
func TestRawBookFetch(t *testing.T) {
	ol, err := NewOpenLibrary("9798999577061")
	if err != nil {
		t.Fatalf("Unable to init OpenLibrary: %s", err.Error())
	}
	b, e := ol.FetchRawBooks()
	if e != nil {
		t.Errorf("Error fetching book: %s", e.Error())

	}
	if b == nil && e == nil {
		t.Fatalf("Both book and error are nil; method failed unexpectedly")
	}
	fmt.Printf("Title: %s\nAuthor Paths: %v\n", b.Title, b.Authors)

}
func TestBookFetch(t *testing.T) {
	ol, err := NewOpenLibrary("9798999577061")
	if err != nil {
		t.Fatalf("Unable to init OpenLibrary: %s", err.Error())
	}
	b, e := ol.FetchBook()
	if e != nil {
		t.Errorf("Error fetching book: %s", e.Error())

	}
	if b == nil && e == nil {
		t.Fatalf("Both book and error are nil; method failed unexpectedly")
	}
	fmt.Printf("Title: %s\nAuthors: %v\n", b.Title, b.Authors)
}
