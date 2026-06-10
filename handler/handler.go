package handler

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

//go:embed *.txt
var BannerFiles embed.FS

type Config struct {
	Text       string `json:"text"`
	BannerName string `json:"banner"`
}

type PageData struct {
	InputText string
	Result    string
}

type Application struct {
	Template *template.Template
}

func (app *Application) HandleHomepage(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Execute template
	renderTemplate(w, app.Template, &PageData{})
}

func (app *Application) HandleAscii(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	c, err := getConfigData(w, r)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Read the banner file
	bannerLines, errB := ReadBanner(c.BannerName)
	if errB != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	// Initialize a pointer to the response struct and generate the ascii art
	res := &PageData{
		InputText: c.Text,
		Result:    GenerateASCII(c, bannerLines),
	}

	if res.Result != "" {
		renderTemplate(w, app.Template, res)
	}
}

func DownloadAscii(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	c, _ := getConfigData(w, r)

	// Read the banner file
	bannerLines, err := ReadBanner(c.BannerName)
	if err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	result := GenerateASCII(c, bannerLines)

	// Set Headers
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=ascii.txt")
	w.Header().Set("Content-Length", fmt.Sprint(len(result)))
	w.Write([]byte(result))
}

func renderTemplate(w http.ResponseWriter, tmpl *template.Template, p *PageData) {
	// temporary buffer to hold template
	var buf bytes.Buffer

	err := tmpl.Execute(&buf, p)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	buf.WriteTo(w)
}

func getConfigData(w http.ResponseWriter, r *http.Request) (*Config, error) {
	// Parse the HTML form data
	err := r.ParseForm()

	// Check for errors
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return nil, err
	}

	// Get the "text" and "banner" values
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// A pointer to Config struct
	c := &Config{
		Text:       text,
		BannerName: banner,
	}

	return c, nil
}

func ReadBanner(filename string) ([]string, error) {
	data, err := BannerFiles.ReadFile(filename + ".txt")
	if err != nil {
		return nil, err
	}

	contentStr := strings.ReplaceAll(string(data), "\r", "")

	// Split the file content by newline characters
	content := strings.Split(contentStr, "\n")
	return content, nil // return file content
}

// GenerateASCII handles standard and colored printing (using ANSI color codes).
func GenerateASCII(config *Config, bannerLines []string) string {
	result := ""
	words := strings.Split(config.Text, "\\n")

	for _, word := range words {
		if word == "" {
			result += "\n"
			continue
		}

		// Print the 8 lines for each character
		for i := 0; i < 8; i++ {
			for _, char := range word {
				// skip non-printable ASCII characters
				if char < 32 || char > 126 {
					continue
				}

				// Find the exact line in the banner file to print
				lineIndex := i + (int(char-32) * 9) + 1

				result += bannerLines[lineIndex]

			}
			// Add a newline after each ASCII art row
			result += "\n"
		}
	}

	return result
}
