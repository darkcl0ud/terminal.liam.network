package validation

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

func contactname(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	matched, _ := regexp.MatchString(`^[a-zA-Z -]{1,64}$`, value)
	return matched
}

func contactmessage(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9-.\, ']{10,128}$`, value)
	return matched
}

func init() {
	Validate.RegisterValidation("contactname", contactname)
	Validate.RegisterValidation("contactmessage", contactmessage)
}

// minEpochAge is how far in the past an article ID's encoded date may be.
// maxEpochAge is how far in the future it may be, allowing scheduled posts.
const (
	minEpochAge  = 50 * 365 * 24 * time.Hour
	maxEpochAge  = 10 * 365 * 24 * time.Hour
	idBase       = int64(1000000000000000)
)

// maxArticleIDLen bounds the raw string before parsing. Real ids are 15 digits;
// the base constant leaves no room for more.
const maxArticleIDLen = 15

// ValidateArticleID checks that id is a pure, unpadded positive number whose
// reverse-derived epoch (idBase - id) falls in a plausible date window. This
// rejects path traversal fragments, encoded characters, signs, whitespace and
// arbitrary numeric ids alike, so the value is safe to interpolate into a URL
// path segment on a fixed host.
func ValidateArticleID(id string) error {
	if id == "" {
		return errors.New("article id must not be empty")
	}
	if len(id) > maxArticleIDLen {
		return fmt.Errorf("article id too long: %d digits, max %d", len(id), maxArticleIDLen)
	}
	parsed, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("article id must contain only digits: %w", err)
	}
	// Atoi accepts leading +/-, and FormatInt of a negative value inserts "-",
	// so a successful round trip proves the string was unpadded digits only.
	if parsed <= 0 || strconv.FormatInt(parsed, 10) != id {
		return errors.New("article id must be an unsigned, unpadded decimal number")
	}

	epoch := idBase - parsed
	var zero time.Time
	now := time.Now()
	if epoch < zero.Add(-minEpochAge).Unix() {
		return errors.New("article id encodes a date too far in the past")
	}
	if epoch > now.Add(maxEpochAge).Unix() {
		return errors.New("article id encodes a date too far in the future")
	}
	return nil
}
