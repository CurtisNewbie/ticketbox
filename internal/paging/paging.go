package paging

import "github.com/curtisnewbie/miso/errs"

const (
	DefaultSize = 15
	MaxSize     = 200
)

const ErrCodeValidationFailed = "VALIDATION_FAILED"

func Normalize(page, size int) (int, int, error) {
	if page < 0 {
		return 0, 0, errs.NewErrfCode(ErrCodeValidationFailed, "Page must not be negative")
	}
	if size < 0 {
		return 0, 0, errs.NewErrfCode(ErrCodeValidationFailed, "Size must not be negative")
	}
	if size > MaxSize {
		return 0, 0, errs.NewErrfCode(ErrCodeValidationFailed, "Size must be at most %d", MaxSize)
	}
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = DefaultSize
	}
	return page, size, nil
}
