package res

import (
	"archive/zip"
	"bytes"
	"embed"
	"fmt"
	"image"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type resource struct {
	data interface{}
	err  error
}

var (
	resources map[string]resource = map[string]resource{}
)

const tmp = ".tmp/"

//go:embed */**
var resfs embed.FS

func Init() error {
	err := LoadDir(".")
	if err != nil {
		log.Printf("%+v\n", err)
	}
	files, err := os.ReadDir("lib")
	if err != nil {
		log.Printf("%+v\n", err)
	}
	for _, entry := range files {
		if entry.Name() == ".gitkeep" {
			continue
		}
		err = ReadArchive("lib/" + entry.Name())
		if err != nil {
			log.Printf("%+v\n", err)
		}
	}

	return nil
}

func WriteFs() error {
	for path, res := range resources {
		if res.err == nil {
			err := os.MkdirAll(filepath.Dir(tmp+path), os.ModePerm)
			if err != nil {
				return err
			}

			err = os.WriteFile(tmp+path, res.data.([]byte), 0644)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func CleanFs() {
	os.RemoveAll(tmp)
}

func LoadDir(cwd string) error {
	dir, err := resfs.ReadDir(cwd)
	if err != nil {
		return err
	}
	for _, file := range dir {
		path := file.Name()
		if cwd != "." {
			path = cwd + "/" + path
		}
		if file.IsDir() {
			LoadDir(path)
		} else {
			data, err := resfs.ReadFile(path)
			resources[path] = resource{data, err}
		}
	}
	return nil
}

func getRes(path string) (interface{}, error) {
	if res, ok := resources[path]; ok {
		if res.err == nil && strings.Contains(path, ".png") {
			data, ok := res.data.([]byte)
			if !ok {
				return nil, fmt.Errorf("(%s) was of wrong type, expected []byte, got %T\n", path, res.data)
			}
			reader := bytes.NewReader(data)
			img, _, err := image.Decode(reader)
			return img, err
		}
		if res.err == nil && strings.Contains(path, ".jpeg") {
			data, ok := res.data.([]byte)
			if !ok {
				return nil, fmt.Errorf("(%s) was of wrong type, expected []byte, got %T\n", path, res.data)
			}
			reader := bytes.NewReader(data)
			img, _, err := image.Decode(reader)
			return img, err
		}
		if res.err == nil && strings.Contains(path, ".gif") {
			data, ok := res.data.([]byte)
			if !ok {
				return nil, fmt.Errorf("(%s) was of wrong type, expected []byte, got %T\n", path, res.data)
			}
			reader := bytes.NewReader(data)
			img, _, err := image.Decode(reader)
			return img, err
		}
		if res.err != nil {
			return nil, res.err
		}
	}
	return nil, fmt.Errorf("Resource not found: %s\n", path)
}

func GetRes[T any](path string, i T) (*T, error) {
	data, err := getRes(path)
	if err != nil {
		return nil, err
	}
	t, ok := data.(*T)
	if !ok {
		return nil, fmt.Errorf("(%s) was of wrong type, expected %T, got %T\n", path, i, data)
	}
	return t, nil
}

func ReadArchive(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.Contains(path, ".zip") {
		return ReadZip(data)
	}
	return fmt.Errorf("Archive not supported: %s\n", path)
}

func ReadZip(data []byte) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		data, err := readZipFile(f)
		resources[f.Name] = resource{data, err}
	}
	return nil
}

func readZipFile(f *zip.File) (interface{}, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	b, readErr := io.ReadAll(rc)
	closeErr := rc.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return b, nil
}
