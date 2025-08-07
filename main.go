package main

import (
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"time"
)

func sendEmailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	from := "gabito3197@gmail.com"                   // Reemplaza por tu correo
	password := "ednw fyub pxyp jiyo"                // Reemplaza por tu contraseña de aplicación
	to := []string{"gabriel.arguello3197@gmail.com"} // Reemplaza por el correo destino

	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// Hora actual
	currentTime := time.Now().Format("2006-01-02 15:04:05")

	subject := "Correo automático con hora"
	body := fmt.Sprintf("Este correo fue enviado automáticamente el día %s.", currentTime)

	// Formato del mensaje (Subject y cuerpo separados por doble línea)
	message := []byte(fmt.Sprintf("Subject: %s\r\n\r\n%s", subject, body))

	auth := smtp.PlainAuth("", from, password, smtpHost)

	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, message)
	if err != nil {
		http.Error(w, "Error al enviar correo: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Correo enviado con éxito a las " + currentTime))
}

func main() {
	http.HandleFunc("/send-email", sendEmailHandler)

	fmt.Println("Servidor escuchando en http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
