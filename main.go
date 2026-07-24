package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type FileInfo struct {
	Name string
	Size int64
}

func main() {

	fmt.Println("Starting Web Server...")
	files, err := scanDirectory("./FileShare/")
	if err != nil {
		fmt.Println("Error scanning directory:", err)
		return
	}
	if len(files) == 0 {
		fmt.Println("No files found in the directory.")
		return
	}

	for _, file := range files {
		fmt.Printf("File: %s, Size: %d bytes\n", file.Name, file.Size)
	}

	fmt.Println("Server is running on http://localhost:8080")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprintln(w, "<h1>File Share Service</h1>")
			for _, file := range files {
				fmt.Fprintf(w, "<a href=\"%s\">- %s</a><br>", file.Name, file.Name)
			}
		} else {

			requestedFileName := r.URL.Path[1:]

			allowed := false
			for _, f := range files {
				if f.Name == requestedFileName {
					allowed = true
					break
				}
			}

			if !allowed {
				http.NotFound(w, r)
				return
			}

			filePath := "./FileShare/" + requestedFileName
			file, err := os.Open(filePath)
			if err != nil {
				http.Error(w, "Error opening file", http.StatusInternalServerError)
				return
			}
			defer file.Close()

			io.Copy(w, file)
		}
	})
	http.ListenAndServe(":8080", nil)

}

func scanDirectory(path string) ([]FileInfo, error) {
	var fileInfos []FileInfo
	files, err := os.ReadDir(path)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return nil, err
	}
	for _, file := range files {

		info, err := file.Info()
		if err != nil {
			continue
		}
		fileInfos = append(fileInfos, FileInfo{
			Name: info.Name(),
			Size: info.Size(),
		})

	}
	return fileInfos, nil

}
