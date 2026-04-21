package validator_test

import (
	"testing"

	"github.com/yourname/go-fiber-template/internal/domain"
	"github.com/yourname/go-fiber-template/pkg/validator"
)

type errSlice = []validator.ValidationError

func assertField(t *testing.T, errs errSlice, field string) {
	t.Helper()
	for _, e := range errs {
		if e.Field == field {
			return
		}
	}
	t.Errorf("expected validation error for field %q, got %+v", field, errs)
}

func TestValidate_RegisterRequest_Valid(t *testing.T) {
	req := domain.RegisterRequest{Name: "Alice", Email: "alice@example.com", Password: "secret123"}
	errs := validator.Validate(&req)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %+v", errs)
	}
}

func TestValidate_RegisterRequest_MissingEmail(t *testing.T) {
	req := domain.RegisterRequest{Name: "Alice", Password: "secret123"}
	assertField(t, validator.Validate(&req), "email")
}

func TestValidate_RegisterRequest_InvalidEmail(t *testing.T) {
	req := domain.RegisterRequest{Name: "Alice", Email: "not-an-email", Password: "secret123"}
	assertField(t, validator.Validate(&req), "email")
}

func TestValidate_RegisterRequest_ShortPassword(t *testing.T) {
	req := domain.RegisterRequest{Name: "Alice", Email: "a@b.com", Password: "short"}
	assertField(t, validator.Validate(&req), "password")
}

func TestValidate_RegisterRequest_ShortName(t *testing.T) {
	req := domain.RegisterRequest{Name: "A", Email: "a@b.com", Password: "secret123"}
	assertField(t, validator.Validate(&req), "name")
}

func TestValidate_LoginRequest_Valid(t *testing.T) {
	req := domain.LoginRequest{Email: "test@example.com", Password: "anypassword"}
	if errs := validator.Validate(&req); len(errs) != 0 {
		t.Errorf("expected no errors, got %+v", errs)
	}
}

func TestValidate_LoginRequest_MissingBoth(t *testing.T) {
	if errs := validator.Validate(&domain.LoginRequest{}); len(errs) < 2 {
		t.Errorf("expected at least 2 errors, got %d", len(errs))
	}
}

func TestValidate_UpdateRequest_AllOptional(t *testing.T) {
	if errs := validator.Validate(&domain.UpdateUserRequest{}); len(errs) != 0 {
		t.Errorf("expected no errors for empty update, got %+v", errs)
	}
}
