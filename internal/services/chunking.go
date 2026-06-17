package services

import (
	"bytes"

	"github.com/kavya/content-engine/internal/logger"
	"github.com/kavya/content-engine/handlers"
	"github.com/ledongthuc/pdf"
)

type Document struct{
	Content string
	Metadata  map[string]interface{}
}

func loadDocument(content string, MetaData *handlers.MetaData) (*Document, error) {
	return &Document{
		Content: string(content),
		Metadata: MetaData,
	}, nil
}


func Chunking(filePath string) error{
	pdf, reader, err := pdf.Open(filePath)
	if err != nil {
		logger.ErrorLog.Println(err)
		return err
	}

	var buf bytes.Buffer
	b, err := reader.GetPlainText()
	if err != nil {
		panic(err)
	}
	buf.ReadFrom(b)
	content := buf.String()
	logger.InfoLog.Printf("Extracted text:\n", content)

	defer pdf.Close()
	
	return nil
}