package validator

import (
	"strings"
	"testing"
)

type TestInput struct {
	Name  string `json:"name" validate:"required,min=2,max=100"`
	Email string `json:"email" validate:"required,email"`
	Price int64  `json:"price" validate:"required,min=1"`
}

func TestValidator_ValidInput(t *testing.T) {
	v := New()
	input := TestInput{
		Name:  "Iqbal",
		Email: "iqbal@example.com",
		Price: 15000,
	}

	errs := v.Validate(input)
	if errs != nil {
		t.Errorf("Expected nil, got errors: %v", errs)
	}
}

func TestValidator_AllFieldsEmpty(t *testing.T) {
	v := New()
	input := TestInput{}

	errs := v.Validate(input)
	if errs == nil {
		t.Fatal("Expected errors, got nil")
	}

	expectedKeys := []string{"name", "email", "price"}
	for _, key := range expectedKeys {
		if _, exists := errs[key]; !exists {
			t.Errorf("Expected error key %q not found", key)
		}
	}

	if len(errs) != 3 {
		t.Errorf("Expected exactly 3 errors, got %d", len(errs))
	}
}

func TestValidator_InvalidEmail(t *testing.T) {
	v := New()
	input := TestInput{
		Name:  "Iqbal",
		Email: "invalid-email-format",
		Price: 15000,
	}

	errs := v.Validate(input)
	if errs == nil {
		t.Fatal("Expected errors, got nil")
	}

	errMsg, exists := errs["email"]
	if !exists {
		t.Fatal("Expected error for email field")
	}

	expectedMsg := "format email tidak valid"
	if !strings.Contains(errMsg, expectedMsg) {
		t.Errorf("Expected error message to contain %q, got %q", expectedMsg, errMsg)
	}
}

func TestValidator_NameTooShort(t *testing.T) {
	v := New()
	input := TestInput{
		Name:  "A", // Hanya 1 karakter
		Email: "iqbal@example.com",
		Price: 15000,
	}

	errs := v.Validate(input)
	if errs == nil {
		t.Fatal("Expected errors, got nil")
	}

	errMsg, exists := errs["name"]
	if !exists {
		t.Fatal("Expected error for name field")
	}

	expectedMsg := "minimal 2 karakter"
	if !strings.Contains(errMsg, expectedMsg) {
		t.Errorf("Expected error message to contain %q, got %q", expectedMsg, errMsg)
	}
}
