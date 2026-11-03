package openlibrary

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"
)

// Tools
func isOnlyDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Constants
const baseURL = "https://openlibrary.org/"

// Structs
type OpenLibrary struct {
	ISBN string
}

type OpenLibraryRawBook struct {
	Title   string `json:"title"`
	Authors []struct {
		Key string `json:"key"`
	} `json:"authors"`
}
type OpenLibraryBook struct {
	Title   string
	Authors []string
}

type OpenLibraryAuthor struct {
	Name string `json:"name"`
}

func (o *OpenLibrary) apiURL() string {
	return baseURL + "isbn/" + o.ISBN + ".json"
}

var ErrInvalidISBNLength = errors.New("isbn must have 13 digits")
var ErrMissingISBN = errors.New("isbn required")
var ErrInvalidISBNDigits = errors.New("isbn must only contain digits from 0-9")
var ErrInvalidISBNCheckDigit = errors.New("isbn must contain a valid check digit")
var ErrFetchingBook = errors.New("unable to fetch book")

func NewOpenLibrary(isbn string) (*OpenLibrary, error) {
	if isbn == "" {
		return nil, ErrMissingISBN
	}
	if !isOnlyDigits(isbn) {
		return nil, ErrInvalidISBNDigits
	}
	if utf8.RuneCountInString(isbn) != 13 {
		return nil, ErrInvalidISBNLength
	}
	var total int = 0
	var last int
	for idx, char := range isbn {
		// last digit must exist by utf8.RuneCountInString
		if idx == 12 {
			last = int(char - '0')
			break
		}
		// char must be a number by isOnlyDigits(...)
		num := int(char - '0')
		if idx%2 == 1 {
			total = total + 3*num
		} else {
			total = total + num
		}

	}
	checkDigit := (10 - total%10) % 10
	if checkDigit != last {
		return nil, ErrInvalidISBNCheckDigit
	}
	return &OpenLibrary{
		ISBN: isbn,
	}, nil
}

func (o *OpenLibrary) GetAPIUrl() string {
	return o.apiURL()

}

func (o *OpenLibrary) FetchRawBooks() (*OpenLibraryRawBook, error) {
	url := o.GetAPIUrl()

	resp, err := http.Get(url)

	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFetchingBook, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%w: invalid status code (%d)", ErrFetchingBook, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFetchingBook, err)
	}

	var book OpenLibraryRawBook
	if err := json.Unmarshal(body, &book); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFetchingBook, err)

	}
	if book.Title == "" {
		return nil, fmt.Errorf("%w: failed to fetch title for book", ErrFetchingBook)

	}
	return &book, nil
}

func (o *OpenLibrary) FetchAuthors(book OpenLibraryRawBook) []string {
	authorPaths := book.Authors
	var authors []string
	for _, value := range authorPaths {
		url := baseURL + value.Key + ".json"
		resp, err := http.Get(url)
		// Soft fail on http errors
		if err != nil {
			fmt.Printf("Unable to fetch author (%s): %s\n", value.Key, err.Error())
			continue
		}
		defer resp.Body.Close()

		// Soft fail on non-200 status codes
		if resp.StatusCode != 200 {
			fmt.Printf("Unable to fetch author (%s): invalid status code (%d)\n", value.Key, resp.StatusCode)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		// Soft fail on body read errors
		if err != nil {
			fmt.Printf("Failed to read body from author request (%s): %s\n", value.Key, err.Error())
			continue
		}
		var author OpenLibraryAuthor

		// Soft fail on JSON parsing
		if err := json.Unmarshal(body, &author); err != nil {
			fmt.Printf("Failed to parse body: %s\n", err.Error())
			continue
		}

		// Soft fail on missing author name after JSON parsing
		if author.Name == "" {
			fmt.Printf("Failed to parse body: no author name")
			continue
		}

		authors = append(authors, author.Name)

	}
	return authors
}

func (o *OpenLibrary) FetchBook() (*OpenLibraryBook, error) {
	rawBook, err := o.FetchRawBooks()
	if err != nil {
		if errors.Is(err, ErrFetchingBook) {
			return nil, err // return the same error back
		}
		return nil, fmt.Errorf("%w: %w", ErrFetchingBook, err) // wrap error if something weird happens
	}
	authors := o.FetchAuthors(*rawBook)
	return &OpenLibraryBook{Title: rawBook.Title, Authors: authors}, nil

}
