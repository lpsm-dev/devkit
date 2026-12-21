package gitlab

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type ExitStatus int

func (s ExitStatus) Error() string { return fmt.Sprintf("exit status %d", s) }

type usageError struct{ error }

func IsUsage(err error) bool {
	var usage usageError
	return errors.As(err, &usage)
}

func badUsage(message string) error { return usageError{errors.New(message)} }

const responseLimit = 16 << 20

type api struct {
	base   string
	token  string
	client *http.Client
}

func newAPI(endpoint, token string, timeout time.Duration) (api, error) {
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") ||
		u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return api{}, badUsage("expected an HTTP(S) GitLab URL without credentials, query or fragment")
	}
	return api{base: endpoint, token: token, client: &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

type httpStatus int

func (s httpStatus) Error() string { return fmt.Sprintf("GitLab returned HTTP %d", s) }

func (a api) request(ctx context.Context, method, endpoint string, payload []byte) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, errors.New("could not construct GitLab request")
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if a.token != "" {
		req.Header.Set("PRIVATE-TOKEN", a.token)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, nil, errors.New("GitLab request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, httpStatus(resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit+1))
	if err != nil || len(data) > responseLimit {
		return nil, nil, errors.New("could not read GitLab response within limit")
	}
	return data, resp.Header, nil
}
