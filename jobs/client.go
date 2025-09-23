package jobs

import (
	"encoding/json"
	"fmt"

	l "github.com/RedHatInsights/sources-api-go/logger"
)

type JobRequest struct {
	JobName string
	JobRaw  []byte
	Job     Job
}

// implementing binary mashaler/unmarshaler interfaces for legacy job encoding/decoding.
func (jr JobRequest) MarshalBinary() (data []byte, err error) {
	return json.Marshal(&jr)
}
func (jr *JobRequest) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, jr)
}

func (jr *JobRequest) Parse() error {
	switch jr.JobName {
	case "SuperkeyDestroyJob":
		sdj := SuperkeyDestroyJob{}

		err := json.Unmarshal([]byte(jr.JobRaw), &sdj)
		if err != nil {
			return err
		}

		jr.Job = &sdj
	case "AsyncDestroyJob":
		adj := AsyncDestroyJob{}

		err := json.Unmarshal(jr.JobRaw, &adj)
		if err != nil {
			return err
		}

		jr.Job = &adj
	default:
		l.Log.Warnf("Unsupported job: %v", jr.JobName)
		return fmt.Errorf("unsupported job %v", jr.JobName)
	}

	l.Log.Debugf("Successfully parsed job %v, args %v", jr.Job.Name(), jr.Job.Arguments())

	return nil
}

// Job queuing disabled
func Enqueue(j Job) {
	l.Log.Warnf("Job queuing disabled - job %v with args %v will not be queued", j.Name(), j.Arguments())
	l.Log.Info("Consider running jobs synchronously or implementing alternative queueing mechanism for production")
}
