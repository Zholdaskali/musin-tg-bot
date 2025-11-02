package files

import (
	"encoding/gob"
	"errors"
	"fmt"
	"go-telegram/lib/e"
	"go-telegram/storage"
	"log"
	"os"
	"path/filepath"

	"math/rand"
)

type Storage struct {
	basePath string
}

const (
	defaultPerm = 0774
)

func New(basePath string) Storage {
	return Storage{basePath: basePath}
}

func (s Storage) Save(page *storage.Page) (err error) {
	fPath := filepath.Join(s.basePath, page.UserName)

	// TODO определить сообщение ошибки как константа или просто испрользовать сообщение e.Wrap
	if err := os.MkdirAll(fPath, defaultPerm); err != nil {
		return e.Wrap("", err)
	}

	fName, err := fileName(page)

	if err != nil {
		return e.Wrap("", err)
	}

	fPath = filepath.Join(fPath, fName)

	file, err := os.Create(fPath)
	if err != nil {
		e.Wrap("", err)
	}

	defer func() { _ = file.Close() }()

	if err := gob.NewEncoder(file).Encode(page); err != nil {
		return e.Wrap("", err)
	}

	return nil

}

func fileName(p *storage.Page) (string, error) {
	return p.Hash()
}

func (s Storage) PickRandom(UserName string) (page *storage.Page, err error) {
	defer func() { err = e.Wrap("can't pick random page", err) }()

	path := filepath.Join(s.basePath, UserName)

	log.Printf("Looking for files in: %s", path)

	files, err := os.ReadDir(path)
	if err != nil {
		log.Printf("Error reading directory: %v", err)
		return nil, err
	}

	log.Printf("Found %d files for user %s", len(files), UserName)

	if len(files) == 0 {
		return nil, storage.ErrNoSavedPages
	}

	n := rand.Intn(len(files))
	file := files[n]

	log.Printf("Selected random file: %s", file.Name())

	return s.decoderPage(filepath.Join(path, file.Name()))
}

func (s Storage) Remove(p *storage.Page) error {
	fileName, err := fileName(p)
	if err != nil {
		log.Printf("Remove: fileName error: %v", err)
		return e.Wrap("can't get file name", err)
	}

	path := filepath.Join(s.basePath, p.UserName, fileName)
	log.Printf("Remove: removing file: %s", path)

	if err := os.Remove(path); err != nil {
		log.Printf("Remove: os.Remove error: %v", err)
		return e.Wrap(fmt.Sprintf("can't remove file %s", path), err)
	}

	log.Printf("Remove: file removed successfully")
	return nil
}

func (s Storage) IsExists(p *storage.Page) (bool, error) {
	if p == nil {
		return false, e.Wrap("page is nil", errors.New("page is nil"))
	}

	fileName, err := fileName(p)
	if err != nil {
		return false, fmt.Errorf("can't get file name: %w", err)
	}

	path := filepath.Join(s.basePath, p.UserName, fileName)

	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}

		return false, fmt.Errorf("can't check file existence: %w", err)
	}

	return true, nil
}

func (s Storage) decoderPage(filePath string) (*storage.Page, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, e.Wrap("can't open file", err)
	}
	defer func() { _ = f.Close() }()

	var p storage.Page
	if err := gob.NewDecoder(f).Decode(&p); err != nil {
		return nil, e.Wrap("can't decode page", err)
	}

	// ДОБАВЬТЕ ОТЛАДКУ
	log.Printf("Decoded page: URL=%s, UserName=%s", p.URL, p.UserName)

	return &p, nil // ← УБЕДИТЕСЬ ЧТО ВОЗВРАЩАЕТЕ &p
}
