package spawn

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
)

var (
	openCodeWarmupPollInterval = 100 * time.Millisecond
	openCodeWarmupTimeout      = 5 * time.Second
)

type openCodeLocationAgentsEnvelope struct {
	Data []json.RawMessage `json:"data"`
}

type openCodeLocationModelEnvelope struct {
	Data json.RawMessage `json:"data"`
}

func WarmOpenCodeLocation(rail miso.Rail, directory string) {
	dir := strings.TrimSpace(directory)
	if dir == "" {
		return
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(rail, openCodeWarmupTimeout)
	defer cancel()
	if err := pollOpenCodeLocationWarmup(ctx, endpoint, dir); err != nil {
		rail.Warnf("OpenCode location warm-up for %s failed: %v", dir, err)
	}
}

func pollOpenCodeLocationWarmup(ctx context.Context, endpoint openCodeEndpoint, directory string) error {
	query := url.Values{"location[directory]": {directory}}.Encode()
	agentsReady := false
	modelReady := false
	var lastErr error
	for {
		var attemptErr error
		if !agentsReady {
			ready, err := openCodeLocationAgentsReady(ctx, endpoint, query)
			if err != nil {
				attemptErr = err
			} else {
				agentsReady = ready
			}
		}
		if !modelReady {
			ready, err := openCodeLocationDefaultModelReady(ctx, endpoint, query)
			if err != nil {
				attemptErr = err
			} else {
				modelReady = ready
			}
		}
		if agentsReady && modelReady {
			return nil
		}
		lastErr = attemptErr
		if ctx.Err() != nil {
			if lastErr != nil {
				return lastErr
			}
			return errs.NewErrf("timed out waiting for agents and default model")
		}
		timer := time.NewTimer(openCodeWarmupPollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			if lastErr != nil {
				return lastErr
			}
			return errs.NewErrf("timed out waiting for agents and default model")
		case <-timer.C:
		}
	}
}

func openCodeLocationAgentsReady(ctx context.Context, endpoint openCodeEndpoint, query string) (bool, error) {
	var envelope openCodeLocationAgentsEnvelope
	if err := openCodeWarmupGet(ctx, endpoint, "/api/agent", query, &envelope); err != nil {
		return false, err
	}
	return len(envelope.Data) > 0, nil
}

func openCodeLocationDefaultModelReady(ctx context.Context, endpoint openCodeEndpoint, query string) (bool, error) {
	var envelope openCodeLocationModelEnvelope
	if err := openCodeWarmupGet(ctx, endpoint, "/api/model/default", query, &envelope); err != nil {
		return false, err
	}
	data := strings.TrimSpace(string(envelope.Data))
	return data != "" && data != "null", nil
}

func openCodeWarmupGet(ctx context.Context, endpoint openCodeEndpoint, path, query string, out any) error {
	requestCtx, cancel := context.WithTimeout(ctx, openCodeRequestTimeout)
	defer cancel()
	target := endpoint.baseURL + path
	if query != "" {
		target += "?" + query
	}
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, target, nil)
	if err != nil {
		return errs.Wrapf(err, "failed to build OpenCode %s request", path)
	}
	req.SetBasicAuth("opencode", endpoint.password)
	resp, err := openCodeHTTPClient.Do(req)
	if err != nil {
		return errs.Wrapf(err, "failed to reach OpenCode service for %s", path)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errs.NewErrf("OpenCode %s request returned status %d", path, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return errs.Wrapf(err, "failed to decode OpenCode %s response", path)
	}
	return nil
}
