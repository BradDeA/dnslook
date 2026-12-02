package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
)

func TestToString(t *testing.T) {
	input := []int{1, 2, 3}
	got := ToString(input, strconv.Itoa)
	want := []string{"1", "2", "3"}

	emptyInt := []int{}
	i := ToString(emptyInt, strconv.Itoa)
	o := []string{}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if !slices.Equal(i, o) {
		t.Errorf("got %v, want %v", i, o)
	}
}

func TestCheckURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	status, _, err := checkURL(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK {
		t.Errorf("got status %d, want %d", status, http.StatusOK)
	}
}

func TestCheckURL_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	status, _, err := checkURL(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusInternalServerError {
		t.Errorf("got status %d, want %d", status, http.StatusInternalServerError)
	}
}

func TestIsDown(t *testing.T) {
	tests := []struct {
		name   string
		status int
		want   bool
	}{
		{"200 ok", 200, false},
		{"500 internal error", 500, true},
		{"503 unavailable", 503, true},
		{"403 forbidden", 403, false},
		{"404 not found", 404, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isDown(tc.status)
			if got != tc.want {
				t.Errorf("isDown(%d) = %v, want %v", tc.status, got, tc.want)
			}
		})
	}
}
