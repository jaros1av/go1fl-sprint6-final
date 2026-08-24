package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const FIEL_FILE = "myFile"
const OUTPUT_EXT = ".txt"

func HandleMain(w http.ResponseWriter, r *http.Request) {
	html, err := os.ReadFile("../index.html")

	if err != nil {
		http.Error(w, "failed read index.html", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(html)
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errMsg := fmt.Sprintf("method %s not allowed", r.Method)

		http.Error(w, errMsg, http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(32 << 20) // 32 << 20 - максивальный размер для формы 32МБ
	if err != nil {
		http.Error(w, "failed processing form", http.StatusInternalServerError)
		return
	}

	file, _, err := r.FormFile(FIEL_FILE)
	if err != nil {
		http.Error(w, "failed processing file", http.StatusInternalServerError)
		return
	}

	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed read file", http.StatusInternalServerError)
		return
	}

	prepareFileData := strings.TrimSpace(string(data))
	if prepareFileData == "" {
		http.Error(w, "file empty, please set data and try again", http.StatusInternalServerError)
		return
	}

	convertedData, err := service.StringConvector(prepareFileData)
	if err != nil {
		http.Error(w, "conversion failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := fmt.Sprintf("converted success: from %s to %s", prepareFileData, convertedData)
	outputFileName := fmt.Sprintf("%s%s", time.Now().UTC().Format("2006_01_02_15_04_05"), OUTPUT_EXT)

	err = os.WriteFile(outputFileName, []byte(resp), 0755)
	if err != nil {
		http.Error(w, "failed write file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	w.Write([]byte(resp))
}
