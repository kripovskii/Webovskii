package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type FileInfo struct {
	Name string
	Size int64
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

			filePath := filepath.Join(config.Directory, requestedFileName)
			file, err := os.Open(filePath)
			if err != nil {
				http.Error(w, "Error opening file", http.StatusInternalServerError)
				return
			}
			defer file.Close()

			io.Copy(w, file)
		}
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
