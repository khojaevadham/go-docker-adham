package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type APIError struct {
	Error string `json:"error"`
}

type APIInfo struct {
	Message string `json:"message"`
	Version string `json:"version"`
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserStore struct {
	mux    sync.Mutex
	nextID int
	users  map[int]User
}

func newUserStore() *UserStore {
	return &UserStore{
		nextID: 1,
		users:  make(map[int]User),
	}
}

func (s *UserStore) list() []User {
	s.mux.Lock()
	defer s.mux.Unlock()

	users := make([]User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}

	return users
}

func (s *UserStore) create(input UserInput) User {
	s.mux.Lock()
	defer s.mux.Unlock()

	user := User{
		ID:    s.nextID,
		Name:  input.Name,
		Email: input.Email,
	}
	s.users[user.ID] = user
	s.nextID++

	return user
}

func (s *UserStore) get(id int) (User, bool) {
	s.mux.Lock()
	defer s.mux.Unlock()

	user, ok := s.users[id]
	return user, ok
}

func (s *UserStore) update(id int, input UserInput) (User, bool) {
	s.mux.Lock()
	defer s.mux.Unlock()

	if _, ok := s.users[id]; !ok {
		return User{}, false
	}

	user := User{ID: id, Name: input.Name, Email: input.Email}
	s.users[id] = user
	return user, true
}

func (s *UserStore) delete(id int) bool {
	s.mux.Lock()
	defer s.mux.Unlock()

	if _, ok := s.users[id]; !ok {
		return false
	}

	delete(s.users, id)
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIError{Error: message})
}

func decodeUserInput(r *http.Request) (UserInput, error) {
	var input UserInput
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return UserInput{}, err
	}
	return input, nil
}

func validateUserInput(input UserInput) string {
	if strings.TrimSpace(input.Name) == "" {
		return "name is required"
	}
	if strings.TrimSpace(input.Email) == "" {
		return "email is required"
	}
	return ""
}

func parseUserID(path string) (int, error) {
	idPart := strings.TrimPrefix(path, "/api/users/")
	if idPart == "" || strings.Contains(idPart, "/") {
		return 0, http.ErrMissingFile
	}

	return strconv.Atoi(idPart)
}

func main() {
	store := newUserStore()
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		writeJSON(w, http.StatusOK, APIInfo{Message: "Go REST API is running", Version: "v1"})
	})

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, store.list())
		case http.MethodPost:
			input, err := decodeUserInput(r)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid JSON body")
				return
			}

			if validationMessage := validateUserInput(input); validationMessage != "" {
				writeError(w, http.StatusBadRequest, validationMessage)
				return
			}

			user := store.create(input)
			writeJSON(w, http.StatusCreated, user)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	mux.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUserID(r.URL.Path)
		if err != nil {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}

		switch r.Method {
		case http.MethodGet:
			user, ok := store.get(id)
			if !ok {
				writeError(w, http.StatusNotFound, "user not found")
				return
			}

			writeJSON(w, http.StatusOK, user)
		case http.MethodPut:
			input, err := decodeUserInput(r)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid JSON body")
				return
			}

			if validationMessage := validateUserInput(input); validationMessage != "" {
				writeError(w, http.StatusBadRequest, validationMessage)
				return
			}

			user, ok := store.update(id, input)
			if !ok {
				writeError(w, http.StatusNotFound, "user not found")
				return
			}

			writeJSON(w, http.StatusOK, user)
		case http.MethodDelete:
			if !store.delete(id) {
				writeError(w, http.StatusNotFound, "user not found")
				return
			}

			w.WriteHeader(http.StatusNoContent)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	})

	log.Println("server listening on :7070")
	if err := http.ListenAndServe(":7070", mux); err != nil {
		log.Fatal(err)
	}
}
