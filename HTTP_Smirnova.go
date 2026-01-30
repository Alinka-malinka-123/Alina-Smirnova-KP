package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const logFilePath = "server.log"

func router(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		readLog(w, r)
	case http.MethodPost:
		writeLog(w, r)
	case http.MethodDelete:
		clearLog(w, r)
	default:
		http.Error(w, "Метод не дозволений", http.StatusMethodNotAllowed)
	}
}

func readLog(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(logFilePath)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "Журнал порожній\n")
		return
	}
	fmt.Fprint(w, string(data))
}

func writeLog(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()

	entry := formatLogEntry(
		r.FormValue("device_name"),
		r.FormValue("device_type"),
		r.FormValue("ip_address"),
		r.FormValue("routing_type"),
	)

	if err := appendToFile(logFilePath, entry); err != nil {
		http.Error(w, "Помилка запису", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, "Дані збережено\n")
}

func clearLog(w http.ResponseWriter, r *http.Request) {
	if err := os.WriteFile(logFilePath, nil, 0644); err != nil {
		http.Error(w, "Помилка очищення", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(w, "Журнал очищено\n")
}

func formatLogEntry(name, devType, ip, routing string) string {
	return fmt.Sprintf("[%s] %s | %s | %s | %s\n",
		time.Now().Format("2006-01-02 15:04:05"), name, devType, ip, routing)
}

func appendToFile(filename, content string) error {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(content)
	return err
}

func main() {
	http.HandleFunc("/", router)
	log.Println("Запуск на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
