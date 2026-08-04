package data

import (
	"archive/zip"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"roguefront/pkg/set"
)

var ()

func SearchPak(path string, prefix string, postfix string) (sets []*set.Set) {
	r, err := zip.OpenReader(path)
	if err != nil {
		log.Printf("Error on %s: %+v\n", path, err)
		return nil
	}
	defer r.Close()

	for _, f := range r.File {
		split := strings.Split(f.Name, "/")
		if strings.HasPrefix(f.Name, prefix) && strings.HasSuffix(f.Name, postfix) && !strings.HasPrefix(split[len(split)-1], ".") {
			fr, err := f.Open()
			if err != nil {
				log.Printf("Error on %s: %+v\n", path+"/"+f.Name, err)
			}

			data, err := io.ReadAll(fr)
			fr.Close()
			if err != nil {
				log.Printf("Error on %s: %+v\n", path+"/"+f.Name, err)
			}
			s, err := set.Parse(path+"/"+f.Name, data)
			if err != nil {
				log.Printf("Error on %s: %+v\n", path+"/"+f.Name, err)
			} else {
				sets = append(sets, s)
			}
		}
	}
	return sets
}

func FindPaks(path string, prefix string, postfix string) (sets []*set.Set) {
	entries, err := os.ReadDir(path)
	if err != nil {
		log.Printf("Error on %s: %+v\n", path, err)
		return nil
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".pak") {
			sets = append(sets, SearchPak(path+"/"+entry.Name(), prefix, postfix)...)
		}
	}

	return sets
}

func FindLoose(path string, prefix string, postfix string) (sets []*set.Set) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) && strings.HasSuffix(entry.Name(), postfix) && !strings.HasPrefix(entry.Name(), ".") {
			data, err := os.ReadFile(path + "/" + entry.Name())
			if err != nil {
				log.Printf("Error on %s: %+v\n", path+"/"+entry.Name(), err)
			}
			s, err := set.Parse(path+"/"+entry.Name(), data)
			if err != nil {
				log.Printf("Error on %s: %+v\n", path+"/"+entry.Name(), err)
			} else {
				sets = append(sets, s)
			}
		}
		if entry.IsDir() && prefix == "" && !strings.HasPrefix(entry.Name(), ".") {
			sets = append(sets, FindLoose(path+"/"+entry.Name(), prefix, postfix)...)
		}
	}

	return sets
}

func SearchContent(game string, mods []Mod, search string, ft string) (sets []*set.Set) {
	split := strings.Split(search, "/")
	end := split[len(split)-1]
	root := strings.Join(split[0:2], "/")
	prefix := strings.Join(split[0:len(split)-1], "/")
	postfix := strings.Join(split[2:], "/")

	sets = append(FindPaks(game+root, postfix, end+ft), FindLoose(game+prefix, end, ft)...)
	for _, mod := range mods {
		if mod.Enabled {
			sets = append(sets, FindPaks(mod.Path+root, postfix, end+ft)...)
			sets = append(sets, FindLoose(mod.Path+prefix, end, ft)...)
		}
	}

	return sets
}

func FieldValue(line string) string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "{")

	parts := strings.SplitN(line, " ", 2)
	if len(parts) != 2 {
		return ""
	}

	return strings.TrimSpace(strings.TrimSuffix(parts[1], "}"))
}

func ParseHex(line string) int64 {
	n, _ := strconv.ParseInt(FieldValue(line), 16, 64)
	return n
}

func ParseInt64(line string) int64 {
	n, _ := strconv.ParseInt(FieldValue(line), 10, 64)
	return n
}

func ParseFloat(line string) float64 {
	f, _ := strconv.ParseFloat(FieldValue(line), 64)
	return f
}

func ParseString(line string) string {
	return strings.Trim(FieldValue(line), "\"")
}
