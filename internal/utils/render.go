package utils

import (
	"bytes"
	"net/http"
	"path/filepath"
	"html/template"
	"os"
	"log"
	"github.com/joho/godotenv"
)

func Render(w http.ResponseWriter, tmp string, data interface{}) {

  err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}
	tmp_path := os.Getenv("TEMPLATE_PATH")

	layout := filepath.Join(tmp_path, "index.html")
	page := filepath.Join(tmp_path, tmp)

	tmps, err := template.ParseFiles(layout, page)
	if err != nil {
		http.Error(w, "Template parsing failed -> Error:"+err.Error(), http.StatusInternalServerError)
		return
	}


	var buf bytes.Buffer
	err = tmps.ExecuteTemplate(&buf, "layout", data)
	if err != nil{
		http.Error(w, "Template execution failed -> Error:"+err.Error(), http.StatusInternalServerError)
		return
	}

	buf.WriteTo(w)
}
