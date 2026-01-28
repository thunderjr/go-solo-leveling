package main

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"html/template"
	"os"
	"sort"
	"strconv"
	"strings"
)

const mainTemplate = `<!DOCTYPE html>
<html>
<head>
    <style>
        body {
            display: flex;
            flex-direction: column;
            align-items: center;
        }
        img {
            width: 100vw;
        }
    </style>
</head>
<body>
{{ range .Imgs }}<img src="{{.}}" />{{ end }}
</body>
</html>`

func outputToScrollableHTML(chapter string) {
	folder := fmt.Sprintf("./output/%s", chapter)
	fileName := fmt.Sprintf("./output-html/%s.html", chapter)

	entries, err := os.ReadDir(folder)
	if err != nil {
		panic(fmt.Errorf("error reading chapter folder: %w", err))
	}

	files := []string{}
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, folder+"/"+entry.Name())
		}
	}

	sort.Slice(files, func(i, j int) bool {
		a := files[i]
		b := files[j]

		partsA := strings.Split(a, "/")
		partsB := strings.Split(b, "/")

		namePartsA := strings.Split(partsA[len(partsA)-1], ".")
		namePartsB := strings.Split(partsB[len(partsB)-1], ".")

		nameA, err := strconv.Atoi(namePartsA[0])
		if err != nil {
			return false
		}

		nameB, err := strconv.Atoi(namePartsB[0])
		if err != nil {
			return false
		}

		return nameA < nameB
	})

	var imgs []template.URL
	for _, f := range files {
		if strings.HasSuffix(f, "html") {
			continue
		}

		content, err := os.ReadFile(f)
		if err != nil {
			panic(fmt.Errorf("error reading chapter page: %w", err))
		}

		encoded := make([]byte, base64.StdEncoding.EncodedLen(len(content)))
		base64.StdEncoding.Encode(encoded, content)

		parts := strings.Split(f, ".")
		ext := parts[len(parts)-1]

		if ext == "jpg" {
			ext = "jpeg"
		}

		imgs = append(imgs, template.URL(fmt.Sprintf("data:image/%s;base64,%s", ext, encoded)))
	}

	t, err := template.New(chapter).Parse(mainTemplate)
	if err != nil {
		panic(fmt.Errorf("error parsing template: %w", err))
	}

	outFile, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		panic(fmt.Errorf("error creating out file: %w", err))
	}
	defer outFile.Close()

	out := bufio.NewWriter(outFile)
	if err := t.Execute(out, struct{ Imgs []template.URL }{imgs}); err != nil {
		panic(fmt.Errorf("error writing to out file: %w", err))
	}

	if err := out.Flush(); err != nil {
		panic(fmt.Errorf("error flushing deez: %w", err))
	}
}
