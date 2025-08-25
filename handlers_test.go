// handlers_test.go
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// A helper function to reset the state before each test
func resetState() {
	users = make(map[int]User)
	nextID = 1
}

func TestCreateUserHandler(t *testing.T) {
	resetState()

	// 1. Define the user we want to create
	userPayload := `{"name": "John Doe"}`
	req, err := http.NewRequest("POST", "/users", bytes.NewBufferString(userPayload))
	if err != nil {
		t.Fatal(err)
	}

	// 2. Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()

	// 3. Create a router and serve the request
	router := chi.NewRouter()
	router.Post("/users", createUserHandler)
	router.ServeHTTP(rr, req)

	// 4. Check the status code
	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	// 5. Check the response body
	var createdUser User
	if err := json.NewDecoder(rr.Body).Decode(&createdUser); err != nil {
		t.Fatal(err)
	}

	if createdUser.Name != "John Doe" {
		t.Errorf("handler returned unexpected body: got name %v want %v", createdUser.Name, "John Doe")
	}

	if createdUser.ID != 1 {
		t.Errorf("handler returned unexpected body: got id %v want %v", createdUser.ID, 1)
	}
}

func TestGetUserHandler(t *testing.T) {
	resetState()

	// First, create a user to fetch
	users[1] = User{ID: 1, Name: "Jane Doe"}

	// Test case 1: User found
	t.Run("User Found", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users/1", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Get("/users/{id}", getUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var foundUser User
		json.NewDecoder(rr.Body).Decode(&foundUser)
		if foundUser.Name != "Jane Doe" {
			t.Errorf("handler returned unexpected body: got %v want %v", foundUser.Name, "Jane Doe")
		}
	})

	// Test case 2: User not found
	t.Run("User Not Found", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users/99", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Get("/users/{id}", getUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}

func TestGetAllUsersHandler(t *testing.T) {
	resetState()

	// Test case 1: Empty users list
	t.Run("Empty Users List", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(getAllUsersHandler)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var result []User
		if err := json.NewDecoder(rr.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}

		if len(result) != 0 {
			t.Errorf("Expected empty list, got %d users", len(result))
		}
	})

	// Test case 2: Multiple users
	t.Run("Multiple Users", func(t *testing.T) {
		resetState()
		users[1] = User{ID: 1, Name: "John Doe"}
		users[2] = User{ID: 2, Name: "Jane Doe"}

		req, err := http.NewRequest("GET", "/users", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(getAllUsersHandler)
		handler.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var result []User
		if err := json.NewDecoder(rr.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}

		if len(result) != 2 {
			t.Errorf("Expected 2 users, got %d", len(result))
		}
	})
}

func TestCreateUserHandler_ErrorCases(t *testing.T) {
	resetState()

	// Test case: Invalid JSON payload
	t.Run("Invalid JSON", func(t *testing.T) {
		req, err := http.NewRequest("POST", "/users", bytes.NewBufferString(`{"name": invalid json`))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Post("/users", createUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	// Test case: Empty payload
	t.Run("Empty Payload", func(t *testing.T) {
		req, err := http.NewRequest("POST", "/users", bytes.NewBufferString(""))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Post("/users", createUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})
}

func TestGetUserHandler_ErrorCases(t *testing.T) {
	resetState()

	// Test case: Invalid ID format
	t.Run("Invalid ID Format", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/users/abc", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Get("/users/{id}", getUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})
}

func TestUpdateUserHandler(t *testing.T) {
	resetState()

	// Test case 1: Successful update
	t.Run("Successful Update", func(t *testing.T) {
		users[1] = User{ID: 1, Name: "Original Name"}

		updatedUser := User{Name: "Updated Name"}
		userJSON, _ := json.Marshal(updatedUser)

		req, err := http.NewRequest("PUT", "/users/1", bytes.NewBuffer(userJSON))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Put("/users/{id}", updateUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}

		var result User
		if err := json.NewDecoder(rr.Body).Decode(&result); err != nil {
			t.Fatal(err)
		}

		if result.Name != "Updated Name" {
			t.Errorf("Expected name 'Updated Name', got %s", result.Name)
		}
	})

	// Test case 2: Invalid ID format
	t.Run("Invalid ID Format", func(t *testing.T) {
		userJSON := `{"name": "Test"}`
		req, err := http.NewRequest("PUT", "/users/abc", bytes.NewBufferString(userJSON))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Put("/users/{id}", updateUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	// Test case 3: Invalid JSON payload
	t.Run("Invalid JSON", func(t *testing.T) {
		req, err := http.NewRequest("PUT", "/users/1", bytes.NewBufferString(`{"name": invalid`))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Put("/users/{id}", updateUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	// Test case 4: User not found
	t.Run("User Not Found", func(t *testing.T) {
		resetState()
		userJSON := `{"name": "Test"}`
		req, err := http.NewRequest("PUT", "/users/999", bytes.NewBufferString(userJSON))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Put("/users/{id}", updateUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}

func TestDeleteUserHandler(t *testing.T) {
	resetState()

	// Test case 1: Successful deletion
	t.Run("Successful Deletion", func(t *testing.T) {
		users[1] = User{ID: 1, Name: "To Be Deleted"}

		req, err := http.NewRequest("DELETE", "/users/1", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Delete("/users/{id}", deleteUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNoContent {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNoContent)
		}

		// Verify the user was actually deleted
		if _, ok := users[1]; ok {
			t.Error("user was not deleted from the map")
		}
	})

	// Test case 2: Invalid ID format
	t.Run("Invalid ID Format", func(t *testing.T) {
		req, err := http.NewRequest("DELETE", "/users/abc", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Delete("/users/{id}", deleteUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
		}
	})

	// Test case 3: User not found
	t.Run("User Not Found", func(t *testing.T) {
		resetState()
		req, err := http.NewRequest("DELETE", "/users/999", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := chi.NewRouter()
		router.Delete("/users/{id}", deleteUserHandler)
		router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusNotFound {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusNotFound)
		}
	})
}