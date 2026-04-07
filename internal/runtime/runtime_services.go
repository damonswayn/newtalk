package runtime

import (
	"bytes"
	"io"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type ProcessResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

type ProcessRunner interface {
	Run(command string) (ProcessResult, error)
}

type RuntimeServices struct {
	Now           func() time.Time
	RandFloat64   func() float64
	HTTPClient    HTTPClient
	ProcessRunner ProcessRunner
	Exit          func(code int)
}

type shellProcessRunner struct{}

func (r shellProcessRunner) Run(command string) (ProcessResult, error) {
	cmd := exec.Command("sh", "-c", command)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			return ProcessResult{}, err
		}
		exitCode = exitErr.ExitCode()
	}

	return ProcessResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: exitCode,
	}, nil
}

func normalizeRuntimeServices(services RuntimeServices) RuntimeServices {
	if services.Now == nil {
		services.Now = time.Now
	}
	if services.RandFloat64 == nil {
		services.RandFloat64 = rand.Float64
	}
	if services.HTTPClient == nil {
		services.HTTPClient = http.DefaultClient
	}
	if services.ProcessRunner == nil {
		services.ProcessRunner = shellProcessRunner{}
	}
	if services.Exit == nil {
		services.Exit = os.Exit
	}
	return services
}

func newHTTPRequest(method string, url string, body io.Reader, contentType string) (*http.Request, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return req, nil
}

func newPostRequest(url string, body string, contentType string) (*http.Request, error) {
	return newHTTPRequest(http.MethodPost, url, strings.NewReader(body), contentType)
}
