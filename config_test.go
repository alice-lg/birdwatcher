package main

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigs(t *testing.T) {
	t.Log("Loading configs")
	res, err := LoadConfigs([]string{
		"./etc/birdwatcher/birdwatcher.conf",
		"/etc/birdwatcher/birdwatcher.conf",
		"./etc/birdwatcher/birdwatcher.local.conf",
	})

	t.Log(res)
	t.Log(err)
}

func TestLoadConfigsRateLimitKeys(t *testing.T) {
	cases := []struct {
		name        string
		ratelimit   string
		wantEnabled bool
		wantMax     int
		wantLog     string
	}{
		{
			name:        "requests_per_second",
			ratelimit:   "enabled = true\nrequests_per_second = 20\n",
			wantEnabled: true,
			wantMax:     20,
		},
		{
			name:        "requests_per_minute",
			ratelimit:   "enabled = true\nrequests_per_minute = 10\n",
			wantEnabled: true,
			wantMax:     10,
			wantLog:     "requests_per_minute = 10 is applied per second",
		},
		{
			name:        "requests_per_minute with the limit disabled",
			ratelimit:   "enabled = false\nrequests_per_minute = 10\n",
			wantEnabled: false,
			wantMax:     10,
			wantLog:     "requests_per_minute = 10 is applied per second",
		},
		{
			name:        "requests_per_second and requests_per_minute",
			ratelimit:   "enabled = true\nrequests_per_minute = 10\nrequests_per_second = 20\n",
			wantEnabled: true,
			wantMax:     20,
			wantLog:     "ignoring requests_per_minute = 10",
		},
		{
			name:        "requests_per_second 0 and requests_per_minute",
			ratelimit:   "enabled = true\nrequests_per_minute = 10\nrequests_per_second = 0\n",
			wantEnabled: true,
			wantMax:     10,
			wantLog:     "requests_per_minute = 10 is applied per second",
		},
		{
			name:        "requests_per_minute 0",
			ratelimit:   "enabled = true\nrequests_per_minute = 0\n",
			wantEnabled: true,
			wantMax:     0,
		},
		{
			name:        "no limit set",
			ratelimit:   "enabled = true\n",
			wantEnabled: true,
			wantMax:     0,
		},
	}

	dir, err := ioutil.TempDir("", "birdwatcher-config-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filename := filepath.Join(dir, fmt.Sprintf("ratelimit-%d.conf", i))
			conf := "[ratelimit]\n" + tc.ratelimit
			if err := ioutil.WriteFile(filename, []byte(conf), 0644); err != nil {
				t.Fatal(err)
			}

			logged := &bytes.Buffer{}
			log.SetOutput(logged)
			res, err := LoadConfigs([]string{filename})
			log.SetOutput(os.Stderr)
			if err != nil {
				t.Fatal(err)
			}

			if res.Ratelimit.Enabled != tc.wantEnabled {
				t.Errorf("expected enabled %v, got %v", tc.wantEnabled, res.Ratelimit.Enabled)
			}
			if res.Ratelimit.Max != tc.wantMax {
				t.Errorf("expected %d requests per second, got %d", tc.wantMax, res.Ratelimit.Max)
			}
			if tc.wantLog == "" && strings.Contains(logged.String(), "requests_per_minute") {
				t.Errorf("expected no warning about requests_per_minute, got log: %q", logged.String())
			}
			if tc.wantLog != "" && !strings.Contains(logged.String(), tc.wantLog) {
				t.Errorf("expected a log line with %q, got log: %q", tc.wantLog, logged.String())
			}
		})
	}
}
