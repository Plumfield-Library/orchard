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
const baseUrl = "https://openlibrary.org/"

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
	return baseUrl + "isbn/" + o.ISBN + ".json"
}

var ErrInvalidISBNLength = errors.New("isbn must have 13 digits")
var ErrMissingISBN = errors.New("isbn required")
var ErrInvalidISBNDigits = errors.New("isbn must only contain digits from 0-9")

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
	return &OpenLibrary{
		ISBN: isbn,
	}, nil
}

func (o *OpenLibrary) GetAPIUrl() string {
	return o.apiURL()

}

var ErrFetchingRawBook = errors.New("Unable to fetch book")

func (o *OpenLibrary) FetchRawBooks() (*OpenLibraryRawBook, error) {
	url := o.GetAPIUrl()

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error fetching book: %s\n", err.Error())
		return nil, ErrFetchingRawBook
	}
	if resp.StatusCode != 200 {
		return nil, ErrFetchingRawBook
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Failed to read body: %s\n", err.Error())
		return nil, ErrFetchingRawBook
	}

	var book OpenLibraryRawBook
	if err := json.Unmarshal(body, &book); err != nil {
		fmt.Printf("Faild to parse body: %s\n", err.Error())
		return nil, ErrFetchingRawBook
	}
	if book.Title == "" {
		fmt.Printf("Failed to fetch title for book\n")
		return nil, ErrFetchingRawBook
	}
	return &book, nil
}

var ErrIssueFetchingAuthors = errors.New("Unable to fetch authors for book")

func (o *OpenLibrary) FetchAuthors(book OpenLibraryRawBook) ([]string, error) {
	authorPaths := book.Authors
	var authors []string
	for _, value := range authorPaths {
		url := baseUrl + value.Key + ".json"
		resp, err := http.Get(url)
		// Soft fail
		if err != nil {
			fmt.Printf("Unable to fetch author (%s): %s\n", value.Key, err.Error())
			continue
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		// Soft fail
		if err != nil {
			fmt.Printf("Failed to read body from author request (%s): %s\n", value.Key, err.Error())
			continue
		}
		var author OpenLibraryAuthor

		// Soft fail
		if err := json.Unmarshal(body, &author); err != nil {
			fmt.Printf("Faild to parse body: %s\n", err.Error())
			continue
		}
		authors = append(authors, author.Name)

	}
	return authors, nil
}

var ErrFetchingBook = errors.New("Unable to fetch book")

func (o *OpenLibrary) FetchBook() (*OpenLibraryBook, error) {
	rawBook, err := o.FetchRawBooks()
	if err != nil {
		fmt.Printf("Unable to fetch book: %s\n", err.Error())
		return nil, ErrFetchingBook
	}
	authors, err := o.FetchAuthors(*rawBook)
	if err != nil {
		fmt.Printf("Unable to fetch book: %s\n", err.Error())
		return nil, ErrFetchingBook
	}
	return &OpenLibraryBook{Title: rawBook.Title, Authors: authors}, nil

}
