package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Запрос к корневому маршруту:", r.URL.Path)
	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Запрос на загрузку файла:", r.URL.Path)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		fmt.Println("Ошибка ParseMultipartForm:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		fmt.Println("Ошибка FormFile:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()
	fmt.Println("Файл получен:", header.Filename)

	data, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	result, err := service.Convert(string(data))
	if err != nil {
		fmt.Println("Ошибка в service.Convert:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Println("Результат конвертации:", result)

	newName := time.Now().UTC().Format("20060102150405") + filepath.Ext(header.Filename)
	if err := os.WriteFile(newName, []byte(result), 0644); err != nil {
		fmt.Println("Ошибка записи файла:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Println("Файл сохранён как:", newName)

	w.Write([]byte(result))
}
