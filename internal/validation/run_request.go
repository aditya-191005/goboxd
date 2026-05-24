package validation

import (
	"errors"
	"strings"

	"github.com/aditya-191005/goboxd/internal/models"
)

func ValidateRunRequest(req *models.RunRequest) error {

	if req.Language == "" {
		return errors.New("language is required")
	}

	if req.Source == "" {
		return errors.New("source is required")
	}

	if len(req.Tests) == 0 {
		return errors.New("at least one test is required")
	}

	if err := validateFilename(req.SourceFilename); err != nil {
		return err
	}

	if err := validateFilename(req.ArtifactFilename); err != nil {
		return err
	}

	return nil
}

func validateFilename(name string) error {

	if name == "" {
		return nil
	}

	if strings.Contains(name, "/") ||
		strings.Contains(name, "\\") {
		return errors.New("filename must be a single path component")
	}

	if strings.HasPrefix(name, ".") {
		return errors.New("filename cannot start with dot")
	}

	return nil
}
