package main

import (
	_ "embed"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

//go:embed index.html
var htmlTemplate string

type FileInfo struct {
	Name          string
	Link          string
	Size          int64
	FormattedSize string
	IsDir         bool
}

type Config struct {
	Port      int64  `mapstructure:"port"`
	Directory string `mapstructure:"directory"`
}

type PageData struct {
	ShowBack bool
	BackLink string
	Files    []FileInfo
}

func main() {

	config, err := loadConfig()
	if err != nil {
		fmt.Println("Error loading config:", err)
		return
	}

	tpl, err := template.New("webpage").Parse(htmlTemplate)
	if err != nil {
		fmt.Println("Error parsing template:", err)
		return
	}

	fmt.Println("Starting Web Server...")
	files, err := scanDirectory(config.Directory)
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
	address := fmt.Sprintf(":%d", config.Port)

	fmt.Println("Server is running on http://localhost" + address)

	rootDir, _ := filepath.Abs(config.Directory)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requestPath := filepath.Join(config.Directory, r.URL.Path[1:])
		absRequestPath, err := filepath.Abs(requestPath)
		if err != nil || (!strings.HasPrefix(absRequestPath, filepath.Clean(rootDir)+string(os.PathSeparator)) && absRequestPath != filepath.Clean(rootDir)) {
			http.NotFound(w, r)
			return
		}

		fileInfo, err := os.Stat(absRequestPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		if fileInfo.IsDir() {
			files, err := scanDirectory(absRequestPath)
			if err != nil {
				http.Error(w, "Error reading directory", http.StatusInternalServerError)
				return
			}

			var pageData PageData

			if r.URL.Path != "/" {
				pageData.ShowBack = true
				cleanPath := strings.TrimRight(r.URL.Path, "/")
				parentPath := filepath.Dir(cleanPath)
				if parentPath == "." || parentPath == "" {
					parentPath = "/"
				}
				pageData.BackLink = parentPath
			}

			for _, file := range files {
				link := filepath.Join(r.URL.Path, file.Name)
				if r.URL.Path == "/" {
					link = "/" + file.Name
				}

				pageData.Files = append(pageData.Files, FileInfo{
					Name:          file.Name,
					Link:          link,
					FormattedSize: formatFileSize(file.Size),
					IsDir:         file.IsDir,
				})
			}

			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			tpl.Execute(w, pageData)
			return
		}

		file, err := os.Open(absRequestPath)
		if err != nil {
			http.Error(w, "Error opening file", http.StatusInternalServerError)
			return
		}
		defer file.Close()
		io.Copy(w, file)
	})

	if err := http.ListenAndServe(address, nil); err != nil {
		fmt.Println("Server failed to start:", err)
	}
}

func formatFileSize(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func loadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.SetDefault("port", 8080)
	viper.SetDefault("directory", "./FileShare/")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Println("Config file not found, using default values.")
		} else {
			fmt.Println("Error reading config file:", err)
			return nil, err
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		fmt.Println("Error unmarshalling config:", err)
		return nil, err
	}

	return &config, nil
}

func scanDirectory(path string) ([]FileInfo, error) {
	var fileInfos []FileInfo
	dirToRead := filepath.Clean(path)
	files, err := os.ReadDir(dirToRead)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return nil, err
	}
	for _, file := range files {

		info, err := file.Info()
		if err != nil {
			continue
		}
		size := int64(0)
		if !info.IsDir() {
			size = info.Size()
		}

		fileInfos = append(fileInfos, FileInfo{
			Name:  info.Name(),
			Size:  size,
			IsDir: info.IsDir(),
		})

	}
	return fileInfos, nil

}
