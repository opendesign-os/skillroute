package dotenv

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/joho/godotenv"
)

func Load() error {
	var errs []error
	for _, path := range []string{".env", "../../.env"} {
		if err := godotenv.Load(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, fmt.Errorf("cannot read or parse %s", path))
		}
	}
	return errors.Join(errs...)
}
