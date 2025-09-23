package jobs

import (
	"net/http"
	"time"

	l "github.com/RedHatInsights/sources-api-go/logger"
	"github.com/labstack/echo/v4"
)

// legacy job queue name
const workQueue = "sources_api_jobs"

// Runs the background worker with scheduled jobs only
func Run(shutdown chan struct{}) {
	l.Log.Info("Starting background worker")
	l.Log.Info("Only scheduled jobs will run - job queue functionality disabled")

	go func() {
		// Continue running scheduled jobs
		runScheduledJobs()
	}()

	// Health checker
	healthCheck := BackgroundWorkerHealthChecker{timeStamp: time.Now(), timeChannel: make(chan time.Time, 10)}
	go healthCheck.healthChecker()

	<-shutdown
	shutdown <- struct{}{}
}

// Run a Job with a delay but in the background so it does _not_ block the
// calling routine.
func RunJobAsync(j Job) {
	l.Log.Infof("Running job asyncronously %v, %v", j.Name(), j.Arguments())

	go func() {
		RunJob(j)
	}()
}

// Run a job with a delay in front. This will block the calling thread. If you
// do not want to block use `RunJobAsync`
func RunJob(j Job) {
	l.Log.Infof("Waiting %v for %v, %v", j.Delay(), j.Name(), j.Arguments())
	time.Sleep(j.Delay())

	RunJobNow(j)
}

// Package level function to run a job - call this one directly instead of
// `Enqueue` if you want to run the job immediately.
func RunJobNow(j Job) {
	l.Log.Infof("Running Job %v with %v", j.Name(), j.Arguments())

	err := j.Run()
	if err != nil {
		l.Log.Warnf("Error running job [ %v ], args [ %v ] : [ %v ]", j.Name(), j.Arguments(), err)
		return
	}

	l.Log.Infof("Finished Job %v with %v", j.Name(), j.Arguments())
}

// BackgroundWorkerHealthChecker is a struct that contains the time for the health checker and a channel to pass the shared memory for the time through time channel
type BackgroundWorkerHealthChecker struct {
	timeStamp   time.Time
	timeChannel chan time.Time
}

func (hc *BackgroundWorkerHealthChecker) healthChecker() {
	//run healthcheck loop and consumer in the background
	go hc.healthcheckLoop()
	go hc.healthCheckConsumer()

	//create new GET request through echo with the same path name "/health"
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.GET("/health", func(c echo.Context) error {
		//health should return a 500 if there hasn't been a response from ping request within 30 seconds
		if hc.timeStamp.Before(time.Now().Add(-30 * time.Second)) {
			return c.String(http.StatusInternalServerError, "Background worker health check failed for more than 30 seconds.")
		}

		return c.String(http.StatusOK, "OK")
	})

	l.Log.Fatal(e.Start(":8000"))
}

// healthcheckConsumer runs a loop against the healthcheck time channel and updates the shared timestamp with the last time we received a response
func (hc *BackgroundWorkerHealthChecker) healthCheckConsumer() {
	for range hc.timeChannel {
		hc.timeStamp = time.Now()
	}
}

func (hc *BackgroundWorkerHealthChecker) healthcheckLoop() {
	// Background worker health check
	for range time.NewTicker(30 * time.Second).C {
		// Update timestamp to indicate worker is running
		hc.timeChannel <- time.Now()
		l.Log.Debug("Background worker health check - running normally")
	}
}
