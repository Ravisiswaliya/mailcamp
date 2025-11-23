package main

import (
	"bytes"
	"fmt"
	"net/smtp"
	"sync"
	"text/template"
)

func sendEmail(recipient Recipient) error {
	t, err := template.ParseFiles("email-template.html")
	if err != nil {
		return err
	}

	var body bytes.Buffer
	err = t.Execute(&body, recipient)
	if err != nil {
		return err
	}

	from := "admin@user.com"
	to := recipient.Email
	subject := fmt.Sprintf("Welcome %s!", recipient.Name)

	msg := []byte("From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\"\r\n" +
		"\r\n" + body.String())

	err = smtp.SendMail("localhost:1025", nil, from, []string{to}, msg)
	if err != nil {
		return err
	}

	return nil
}

func emailWorker(id int, mailChan chan Recipient, wg *sync.WaitGroup) {
	defer wg.Done()
	for recipient := range mailChan {
		// Simulate sending email
		fmt.Printf("Worker %d: Sending email to %s <%s>\n", id, recipient.Name, recipient.Email)
		err := sendEmail(recipient)
		if err != nil {
			fmt.Printf("Worker %d: Failed to send email to %s <%s>: %v\n", id, recipient.Name, recipient.Email, err)
			continue
		}
		fmt.Printf("Worker %d: Sent email to %s <%s>\n", id, recipient.Name, recipient.Email)

	}
}
