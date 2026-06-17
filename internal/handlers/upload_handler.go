package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/kavya/content-engine/internal/jobtracker"
	"github.com/kavya/content-engine/internal/logger"
	"github.com/kavya/content-engine/internal/services"
)

type FileMetadata struct {
	UUID        string `json:"uuid"`
	Filename    string `json:"filename"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	logger.InfoLog.Printf("Uploading File")
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		logger.ErrorLog.Println(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	logger.InfoLog.Printf("Uploaded File: %s", handler.Filename)
	logger.InfoLog.Printf("File Size: %d", handler.Size)
	logger.InfoLog.Printf("MIME Header: %v", handler.Header)

	jobID := uuid.NewString()
	jobtracker.Instance.SetJob(&jobtracker.Job{
		JobID:       jobID,
		Status:      "processing",
		FileName:    handler.Filename,
		FileSize:    handler.Size,
		UploadTime:  &now,
		Error:       "",
		CompletedAt: nil,
	})

	metadata := FileMetadata{
		UUID:        jobID,
		Filename:    handler.Filename,
		Size:        handler.Size,
		ContentType: handler.Header.Get("Content-Type"),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(metadata)

	dst, filePath, err := CreateFile(handler.Filename)
	if err != nil {
		http.Error(w, "Error saving the file", http.StatusInternalServerError)
		jobtracker.Instance.UpdateStatus(jobID, "failed", err.Error())
		return
	}

	logger.InfoLog.Printf("Reading file: %s", filePath)
	defer dst.Close()

	if _, err := dst.ReadFrom(file); err != nil {
		http.Error(w, "Error saving the file", http.StatusInternalServerError)
		jobtracker.Instance.UpdateStatus(jobID, "failed", err.Error())
	}

	go func() {
		logger.InfoLog.Printf("Processing file for job: %s", jobID)

		content, err := services.Extractor(filePath)
		if err != nil {
			logger.ErrorLog.Printf("Extraction failed for job %s: %v", jobID, err)
			jobtracker.Instance.UpdateStatus(jobID, "failed", err.Error())
			return
		}
		metadataMap := map[string]interface{}{
			"uuid":         metadata.UUID,
			"filename":     metadata.Filename,
			"size":         metadata.Size,
			"content_type": metadata.ContentType,
		}
		Document, err := services.LoadDocument(content, metadataMap)
		if err != nil {
			logger.ErrorLog.Printf("Loading document failed for job %s: %v", jobID, err)
			jobtracker.Instance.UpdateStatus(jobID, "failed", err.Error())
			return
		}
		chunks := services.Chunking(Document, 500, 50)
		logger.InfoLog.Printf("Number of chunks generated: %d", len(chunks))
		for i, chunk := range chunks {
			logger.InfoLog.Printf("Chunk %d: %s", i+1, chunk.Content)
		}

		embeddings, err := services.GenerateEmbeddings(context.Background(), chunks)
		if err != nil {
			logger.ErrorLog.Printf("Embedding generation failed for job %s: %v", jobID, err)
			jobtracker.Instance.UpdateStatus(jobID, "failed", err.Error())
			return
		}
		logger.InfoLog.Printf("Embeddings generated for %d chunks", len(embeddings))
		logger.InfoLog.Printf("Embeddings generated %s", embeddings)
		jobtracker.Instance.UpdateStatus(jobID, "completed", "")
	}()
}

func CreateFile(filename string) (*os.File, string, error) {
	if _, err := os.Stat("uploads"); os.IsNotExist(err) {
		os.Mkdir("uploads", 0755)
	}

	path := filepath.Join("uploads", filename)
	dst, err := os.Create(path)
	if err != nil {
		return nil, "", err
	}
	return dst, path, nil

}

func IsValidFileType(file []byte) bool {
	fileType := http.DetectContentType(file)

	return fileType == "application/pdf"
}

func SetupRoutes(port int) {
	http.HandleFunc("/upload", UploadFile)
	http.HandleFunc("/upload/status", jobtracker.GetJobStatus)

	addr := fmt.Sprintf(":%d", port)

	logger.InfoLog.Printf("Server starting on %s", addr)

	log.Fatal(http.ListenAndServe(addr, nil))
}
