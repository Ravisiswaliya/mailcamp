package main

import (
	"encoding/csv"
	"os"
)

func loadRecipients(filePath string, mailChan chan Recipient) error {
	defer close(mailChan)
	fp, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer fp.Close()

	r := csv.NewReader(fp)
	records, err := r.ReadAll()
	if err != nil {
		return err
	}

	for _, record := range records[1:] {
		mailChan <- Recipient{
			Email: record[0],
			Name:  record[1],
		}
	}
	return nil
}
