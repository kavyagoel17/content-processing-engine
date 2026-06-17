package jobtracker

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

type Job struct {
	JobID string `mapstructure:"uuid"`
	Status string `mapstructure:"status"`
	FileName string `mapstructure:"file_name"`
	FileSize int64 `mapstructure:"file_size"`
	UploadTime *time.Time `mapstructure:"upload_time"`
	Error       string     `json:"error,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type JobStore struct{
	mu   sync.RWMutex
	jobs map[string]*Job
}

var Instance = &JobStore{
	jobs: make(map[string]*Job),
}

func (s *JobStore) SetJob(job *Job){
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.JobID]=job
}

func (s *JobStore) GetJob(jobID string) (*Job, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, exists := s.jobs[jobID]
	return job, exists
}

func (s *JobStore) UpdateStatus(JobID, status, errMsg string){
	s.mu.Lock()
	defer s.mu.Unlock()

	job, exists := s.jobs[JobID]
	if !exists{
		return
	}

	job.Status = status
	if errMsg != ""{
		job.Error=errMsg
	}

	if status == "completed" || status == "failed"{
		now:=time.Now()
		job.CompletedAt=&now
	}
}

func GetJobStatus(w http.ResponseWriter, r *http.Request) {
	jobID := r.URL.Query().Get("job_id")

	if jobID == "" {
		http.Error(w, "job_id is required", http.StatusBadRequest)
		return
	}

	job, exists := Instance.GetJob(jobID)
	if !exists {
		http.Error(w, "Job not found. Invalid Job ID.", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}