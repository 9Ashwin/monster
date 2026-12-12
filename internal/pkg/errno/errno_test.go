package errno

import (
	"errors"
	"fmt"
	"testing"
)

func TestDecodeWrappedErrno(t *testing.T) {
	wrapped := fmt.Errorf("context: %w", ErrTemplateNotFound)

	http, code, message := Decode(wrapped)
	if http != ErrTemplateNotFound.HTTP || code != ErrTemplateNotFound.Code || message != ErrTemplateNotFound.Message {
		t.Fatalf("Decode(wrapped) = %d/%s/%s", http, code, message)
	}
}

func TestDecodeUnknownError(t *testing.T) {
	http, code, _ := Decode(errors.New("boom"))
	if http != InternalServerError.HTTP || code != InternalServerError.Code {
		t.Fatalf("Decode(unknown) = %d/%s", http, code)
	}
}

func TestWithMessageDoesNotMutateSharedValue(t *testing.T) {
	custom := ErrInvalidParameter.WithMessage("bad %s", "input")

	if custom.Message != "bad input" {
		t.Fatalf("custom message = %q", custom.Message)
	}
	if ErrInvalidParameter.Message == "bad input" {
		t.Fatal("WithMessage mutated the package-level error")
	}
	if custom == ErrInvalidParameter {
		t.Fatal("WithMessage returned the shared pointer")
	}
}
