package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type FileInfo struct {
	Name  string
	Size  int64
	IsDir bool
}

type Config struct {
	Port      int64  `mapstructure:"port"`
	Directory string `mapstructure:"directory"`
}

func main() {

	config, err := loadConfig()
	if err != nil {
		fmt.Println("Error loading config:", err)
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

			fmt.Fprintln(w, "<h1>File Share Service</h1>")
			if r.URL.Path != "/" {
				cleanPath := strings.TrimRight(r.URL.Path, "/")
				parentPath := filepath.Dir(cleanPath)
				if parentPath == "." || parentPath == "" {
					parentPath = "/"
				}
				fmt.Fprintf(w, "<a href=\"%s\"> \\.. Back</a><br><br>", parentPath)
			}

			for _, file := range files {
				link := filepath.Join(r.URL.Path, file.Name)
				if r.URL.Path == "/" {
					link = "/" + file.Name
				}
				if file.IsDir {
					fmt.Fprintf(w, "📁 <a href=\"%s/\">%s/</a><br>", link, file.Name)
				} else {
					fmt.Fprintf(w, "📄 <a href=\"%s\">%s</a> (%d bytes)<br>", link, file.Name, file.Size)
				}
			}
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
	http.ListenAndServe(address, nil)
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
