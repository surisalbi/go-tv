package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os/exec"
)

func main() {
    tmpl := template.Must(template.ParseFiles("templates/index.html"))

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        tmpl.Execute(w, nil)
    })

    http.HandleFunc("/shutdown", func(w http.ResponseWriter, r *http.Request) {
        go func() {
            cmd := exec.Command("adb", "shell", "reboot", "-p")
            err := cmd.Run()
            if err != nil {
                fmt.Println("Error mematikan TV:", err)
            } else {
                fmt.Println("TV dimatikan via API")
            }
        }()
        w.Write([]byte(`{"status":"OK","message":"TV akan dimatikan"}`))
    })

    fmt.Println("Server running di http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
