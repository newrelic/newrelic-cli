package connectivity

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAgentControlEndpoints(t *testing.T) {
	us := agentControlEndpoints("US", true)
	require.Contains(t, us, "opamp.service.newrelic.com/v1/opamp")
	require.Contains(t, us, "api.newrelic.com/graphql")

	require.Contains(t, agentControlEndpoints("eu", false), "opamp.service.eu.newrelic.com/v1/opamp")
	require.NotContains(t, agentControlEndpoints("eu", false), "api.eu.newrelic.com/graphql")
	require.Contains(t, agentControlEndpoints("JP", true), "api.jp.newrelic.com/graphql")
	require.Contains(t, agentControlEndpoints("stg", false), "staging-publickeys.newrelic.com/"+jwksPath)

	// Unknown regions fall back to US, like the recipe.
	require.Contains(t, agentControlEndpoints("GOV", false), "opamp.service.newrelic.com/v1/opamp")
}

func TestSettingsFromEnv(t *testing.T) {
	t.Setenv("NEW_RELIC_AGENT_CONTROL_FLEET_ENABLED", "false")
	t.Setenv(skipEnvVar, "true")
	t.Setenv("NEW_RELIC_AUTH_PROVISIONED_CLIENT_ID", "abc")
	t.Setenv("NEW_RELIC_AGENT_CONTROL_PROXY_URL", "http://p:3128")
	t.Setenv("NEW_RELIC_AGENT_CONTROL_PROXY_IGNORE_SYSTEM", "true")

	s := SettingsFromEnv("EU", "https://download.newrelic.com/")

	require.Equal(t, Settings{
		Region:            "EU",
		DownloadURL:       "https://download.newrelic.com/",
		FleetEnabled:      false,
		Skip:              true,
		HasClientID:       true,
		ProxyURL:          "http://p:3128",
		IgnoreSystemProxy: true,
	}, s)
}

func TestSettingsFromEnv_Defaults(t *testing.T) {
	for _, k := range []string{"NEW_RELIC_AGENT_CONTROL_FLEET_ENABLED", skipEnvVar, "NEW_RELIC_AUTH_PROVISIONED_CLIENT_ID", "NEW_RELIC_AGENT_CONTROL_PROXY_URL", "NEW_RELIC_AGENT_CONTROL_PROXY_IGNORE_SYSTEM"} {
		t.Setenv(k, "")
	}

	s := SettingsFromEnv("US", "x")

	require.True(t, s.FleetEnabled)
	require.False(t, s.Skip)
	require.False(t, s.HasClientID)
}

func TestExplain_TLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()

	c := NewChecker(Settings{}, &bytes.Buffer{})
	_, err := c.probe(context.Background(), srv.URL, nil)

	require.Error(t, err)
	require.Contains(t, explain(err), "TLS certificate is not trusted")
}

func TestExplain_ProxyAuthRequired(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusProxyAuthRequired)
	}))
	defer proxy.Close()

	pu, _ := url.Parse(proxy.URL)
	c := NewChecker(Settings{}, &bytes.Buffer{})
	_, err := c.probe(context.Background(), "https://example.invalid/", http.ProxyURL(pu))

	require.Error(t, err)
	require.Contains(t, explain(err), "HTTP 407")
}

func TestExplain_ProxyRefusesConnect(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer proxy.Close()

	pu, _ := url.Parse(proxy.URL)
	c := NewChecker(Settings{}, &bytes.Buffer{})
	_, err := c.probe(context.Background(), "https://example.invalid/", http.ProxyURL(pu))

	require.Error(t, err)
	require.Contains(t, explain(err), "refused the connection with HTTP 403")
}

func TestExplain_ConnectionRefused(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close()

	c := NewChecker(Settings{}, &bytes.Buffer{})
	_, err := c.probe(context.Background(), addr, nil)

	require.Error(t, err)
	require.Contains(t, explain(err), "connection was refused")
}

func TestProbe_StatusAndRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad":
			w.WriteHeader(http.StatusBadGateway)
		case "/moved":
			http.Redirect(w, r, "/ok", http.StatusFound)
		}
	}))
	defer srv.Close()

	c := NewChecker(Settings{}, &bytes.Buffer{})

	code, err := c.probe(context.Background(), srv.URL+"/bad", nil)
	require.NoError(t, err)
	require.True(t, isGatewayError(code))

	code, err = c.probe(context.Background(), srv.URL+"/moved", nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusFound, code)
}

func TestRun_FleetDisabledOnlyChecksDownloadServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()

	out := &bytes.Buffer{}
	c := NewChecker(Settings{DownloadURL: srv.URL + "/", FleetEnabled: false}, out)

	require.NoError(t, c.Run(context.Background()))
	require.Empty(t, out.String())
}

func TestRun_DownloadServerUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close()

	c := NewChecker(Settings{DownloadURL: addr + "/", FleetEnabled: true}, &bytes.Buffer{})
	err := c.Run(context.Background())

	require.Error(t, err)
	require.Contains(t, err.Error(), "Cannot reach the New Relic download server")
}

func TestRun_AgentControlHostsFailureSuggestsSkip(t *testing.T) {
	dl := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer dl.Close()

	// The proxy answers 503 to every request, so each AC host is reported as unreachable.
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer proxy.Close()

	out := &bytes.Buffer{}
	c := NewChecker(Settings{
		DownloadURL:  dl.URL + "/",
		FleetEnabled: true,
		Region:       "US",
		ProxyURL:     proxy.URL,
	}, out)

	err := c.Run(context.Background())

	require.Error(t, err)
	require.Contains(t, err.Error(), skipEnvVar)
	require.True(t, strings.Contains(out.String(), "opamp.service.newrelic.com"))
}
