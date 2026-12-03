package fileutil

import (
	"errors"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	sanitizeRe = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1F]`)
)

type PathError fs.PathError

func (e PathError) Error() string {
	if e.Op == "" {
		e.Op = "failed to parse provided pathname"
	}
	return e.Op + e.Path + ": " + e.Err.Error()
}

func SanitizeFilename(filename string) string {
	v := sanitizeRe.ReplaceAllString(filename, "_")
	return strings.TrimSpace(v)
}

// func validateInputs(dir, name, ext string) error {
// 	if dir == "" {
// 		return fmt.Errorf("dir path not provided")
// 	}
// 	if _, err := os.Stat(dir); err != nil && os.IsNotExist(err) {
// 		return err
// 	}
// 	if name == "" {
// 		return fmt.Errorf("file name not provided")
// 	}
// 	if ext == "" {
// 		return fmt.Errorf("file ext not provided")
// 	}
// 	return nil
// }

// func open(dir, fname, ext string) (*os.File, error) {
// 	if !strings.HasPrefix(ext, ".") {
// 		ext = "." + ext
// 	}

// 	count := 0
// 	fname, _ = strings.CutSuffix(fname, filepath.Ext(fname))

// 	for {
// 		var checkname string
// 		if count > 0 {
// 			checkname = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", fname, count, ext))
// 		} else {
// 			checkname = filepath.Join(dir, fname+ext)
// 		}

// 		f, err := os.OpenFile(checkname, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
// 		if err != nil {
// 			if os.IsExist(err) {
// 				count++
// 				continue
// 			}
// 			return nil, err
// 		}

// 		return f, nil
// 	}
// }

// func Open(dir, fname, ext string) (*os.File, error) {
// 	dir = strings.TrimSpace(dir)
// 	fname = strings.TrimSpace(fname)
// 	ext = strings.TrimSpace(ext)
// 	if err := validateInputs(dir, fname, ext); err != nil {
// 		return nil, err
// 	}
// 	fname = sanitizeFilename(fname)
// 	return open(dir, fname, ext)
// }

func ValidatePath(pathname string) error {
	if pathname == "" {
		return PathError{Path: "", Err: errors.New("pathname must be provided")}
	}
	if filepath.Ext(pathname) != "" {
		return PathError{Path: "", Err: errors.New("provided path must be dir")}
	}
	return nil
}

// 	stat, err := os.Stat(pathname)
// 	if err != nil {
// 		if forceDir && os.IsNotExist(err) {
// 			return os.MkdirAll(pathname, 0755)
// 		}
// 		return err
// 	}

// 	if !stat.IsDir() {
// 		return PathError{Path: pathname, Err: errors.New("provided path must be dir")}
// 	}

// 	return nil
// }
