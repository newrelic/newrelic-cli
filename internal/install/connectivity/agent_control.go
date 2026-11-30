package connectivity

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"

	"golang.org/x/net/http/httpproxy"
)

const (
	probeTimeout = 20 * time.Second
	jwksPath     = "r/blob-management/global/agentconfiguration/jwks.json"

	skipEnvVar = "NEW_RELIC_AGENT_CONTROL_SKIP_CONNECTIVITY_CHECK"
)

type proxyFunc func(*http.Request) (*url.URL, error)

// Settings holds what the check needs from the install environment.
type Settings struct {
	Region            string
	DownloadURL       string
	FleetEnabled      bool
	Skip              bool
	HasClientID       bool
	ProxyURL          string
	IgnoreSystemProxy bool
}

// SettingsFromEnv reads the Agent Control variables the recipe also uses.
func SettingsFromEnv(region, downloadURL string) Settings {
	return Settings{
		Region:            region,
		DownloadURL:       downloadURL,
		FleetEnabled:      os.Getenv("NEW_RELIC_AGENT_CONTROL_FLEET_ENABLED") != "false",
		Skip:              os.Getenv(skipEnvVar) == "true",
		HasClientID:       os.Getenv("NEW_RELIC_AUTH_PROVISIONED_CLIENT_ID") != "",
		ProxyURL:          os.Getenv("NEW_RELIC_AGENT_CONTROL_PROXY_URL"),
		IgnoreSystemProxy: os.Getenv("NEW_RELIC_AGENT_CONTROL_PROXY_IGNORE_SYSTEM") == "true",
	}
}

// Checker probes the hosts needed to install and run Agent Control.
type Checker struct {
	Settings Settings
	Out      io.Writer

	// newClient is replaced in tests.
	newClient func(proxyFunc) *http.Client
}

// NewChecker returns a Checker that writes progress to out.
func NewChecker(s Settings, out io.Writer) *Checker {
	return &Checker{Settings: s, Out: out, newClient: defaultClient}
}

func defaultClient(p proxyFunc) *http.Client {
	return &http.Client{
		Timeout: probeTimeout,
		Transport: &http.Transport{
			Proxy:             p,
			DisableKeepAlives: true,
		},
		// Like curl without -L: a redirect already proves the host answers.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Run returns an error describing the last unreachable host, or nil.
func (c *Checker) Run(ctx context.Context) error {
	dl := c.Settings.DownloadURL
	if err := c.checkDownloadServer(ctx, dl); err != nil {
		return err
	}

	if !c.Settings.FleetEnabled || c.Settings.Skip {
		return nil
	}

	failures := 0
	last := ""
	for _, e := range agentControlEndpoints(c.Settings.Region, !c.Settings.HasClientID) {
		host := strings.SplitN(e, "/", 2)[0]
		code, err := c.probe(ctx, "https://"+e, c.acProxy())

		switch {
		case err != nil:
			failures++
			last = fmt.Sprintf("Cannot reach %s, which Agent Control needs: %s.", host, explain(err))
			fmt.Fprintln(c.Out, last)
		case isGatewayError(code):
			failures++
			last = fmt.Sprintf("Cannot reach %s, which Agent Control needs: it answered HTTP %d, which usually means that the proxy could not reach the host.", host, code)
			fmt.Fprintln(c.Out, last)
		default:
			fmt.Fprintf(c.Out, "%s is reachable (HTTP %d).\n", host, code)
		}
	}

	if failures > 0 {
		return fmt.Errorf("%s Set %s=true to skip this check", last, skipEnvVar)
	}

	return nil
}

func (c *Checker) checkDownloadServer(ctx context.Context, dl string) error {
	u, err := url.Parse(dl)
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid download URL %q", dl)
	}

	code, err := c.probe(ctx, dl, http.ProxyFromEnvironment)
	if err != nil {
		return fmt.Errorf("Cannot reach the New Relic download server %s: %s.%s", u.Host, explain(err), c.proxyHint())
	}
	if isGatewayError(code) {
		return fmt.Errorf("Cannot reach the New Relic download server %s: it answered HTTP %d, which usually means that the proxy blocked or could not complete the request.%s", u.Host, code, c.proxyHint())
	}

	return nil
}

// acProxy mirrors the proxy settings Agent Control will use.
func (c *Checker) acProxy() proxyFunc {
	if c.Settings.ProxyURL != "" {
		if u, err := url.Parse(c.Settings.ProxyURL); err == nil {
			return http.ProxyURL(u)
		}
	}
	if c.Settings.IgnoreSystemProxy {
		return nil
	}

	return http.ProxyFromEnvironment
}

func (c *Checker) proxyHint() string {
	if c.Settings.ProxyURL != "" && httpproxy.FromEnvironment().HTTPSProxy == "" {
		return " Note that NEW_RELIC_AGENT_CONTROL_PROXY_URL is set but HTTPS_PROXY is not: the installation steps only use HTTPS_PROXY."
	}

	return ""
}

func (c *Checker) probe(ctx context.Context, target string, p proxyFunc) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.newClient(p).Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	return resp.StatusCode, nil
}

func isGatewayError(code int) bool {
	return code == http.StatusBadGateway || code == http.StatusServiceUnavailable || code == http.StatusGatewayTimeout
}

// agentControlEndpoints lists the host/path pairs Agent Control uses per region.
// The real paths are probed because some of these hosts do not answer on "/".
func agentControlEndpoints(region string, withAPI bool) []string {
	var eps []string
	var api string

	switch strings.ToLower(region) {
	case "eu":
		eps = []string{"opamp.service.eu.newrelic.com/v1/opamp", "publickeys.eu.newrelic.com/" + jwksPath, "system-identity-oauth.service.newrelic.com/oauth2/token"}
		api = "api.eu.newrelic.com/graphql"
	case "jp":
		eps = []string{"opamp.service.jp.newrelic.com/v1/opamp", "publickeys.jp.newrelic.com/" + jwksPath, "system-identity-oauth.service.newrelic.com/oauth2/token"}
		api = "api.jp.newrelic.com/graphql"
	case "staging", "stg":
		eps = []string{"opamp.staging-service.newrelic.com/v1/opamp", "staging-publickeys.newrelic.com/" + jwksPath, "system-identity-oauth.staging-service.newrelic.com/oauth2/token"}
		api = "staging-api.newrelic.com/graphql"
	default:
		eps = []string{"opamp.service.newrelic.com/v1/opamp", "publickeys.newrelic.com/" + jwksPath, "system-identity-oauth.service.newrelic.com/oauth2/token"}
		api = "api.newrelic.com/graphql"
	}

	if withAPI {
		eps = append(eps, api)
	}

	return eps
}

// explain turns a transport error into a sentence a user can act on.
func explain(err error) string {
	var (
		unknownAuth x509.UnknownAuthorityError
		certInvalid x509.CertificateInvalidError
		hostname    x509.HostnameError
		tlsVerify   *tls.CertificateVerificationError
		dnsErr      *net.DNSError
	)

	msg := strings.ToLower(err.Error())

	switch {
	case errors.As(err, &unknownAuth), errors.As(err, &certInvalid), errors.As(err, &hostname), errors.As(err, &tlsVerify):
		return "the TLS certificate is not trusted. If the proxy inspects TLS, its CA must be in the system trust store"
	case strings.Contains(msg, "proxy authentication required"):
		return "the proxy requires authentication (HTTP 407)"
	case strings.Contains(msg, "proxyconnect") && errors.As(err, &dnsErr):
		return "the proxy host name could not be resolved"
	case strings.Contains(msg, "proxyconnect") && errors.Is(err, syscall.ECONNREFUSED):
		return "the connection was refused before reaching the proxy or the host"
	case errors.As(err, &dnsErr):
		return "the host name could not be resolved and no proxy is being used for it"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "the connection was refused before reaching the proxy or the host"
	case isTimeout(err):
		return "the connection timed out"
	}

	if code := connectStatus(msg); code != 0 {
		return fmt.Sprintf("the proxy refused the connection with HTTP %d, check that it allows this host", code)
	}

	return truncate(err.Error(), 160)
}

// connectStatus finds a refused CONNECT: Go reports it as the status text of the proxy response.
func connectStatus(msg string) int {
	for code := 400; code < 600; code++ {
		if text := http.StatusText(code); text != "" && strings.HasSuffix(msg, ": "+strings.ToLower(text)) {
			return code
		}
	}

	return 0
}

func isTimeout(err error) bool {
	var ne net.Error

	return errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout())
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > n {
		return s[:n]
	}

	return s
}
