package commands

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	cliconfig "github.com/docker/cli/cli/config"
	dcontext "github.com/docker/cli/cli/context"
	ddocker "github.com/docker/cli/cli/context/docker"
	ctxstore "github.com/docker/cli/cli/context/store"
	"github.com/moby/moby/client"
)

func TestDockerTransportPolicy(t *testing.T) {
	for _, tc := range []struct {
		host              string
		tls, insecure, ok bool
	}{
		{"unix:///var/run/docker.sock", false, false, true},
		{"ssh://operator@server", false, false, true},
		{"tcp://server:2375", false, false, false},
		{"tcp://server:2376", true, true, false},
		{"tcp://server:2376", true, false, true},
		{"http://server:2375", false, false, false},
		{"", false, false, false},
		{"unix://other/var/run/docker.sock", false, false, false},
	} {
		err := validateDockerTransport(tc.host, tc.tls, tc.insecure)
		if (err == nil) != tc.ok {
			t.Errorf("%q: %v", tc.host, err)
		}
	}
}

func TestContextTLSAndEndpointSelection(t *testing.T) {
	originalDir := cliconfig.Dir()
	cliconfig.SetDir(t.TempDir())
	t.Cleanup(func() { cliconfig.SetDir(originalDir) })
	t.Setenv("DOCKER_CONTEXT", "verified")
	t.Setenv("DOCKER_HOST", "")
	t.Setenv("DOCKER_API_VERSION", "")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_ping":
			w.Header().Set("API-Version", "1.40")
		case "/v1.40/containers/json":
			_, _ = w.Write([]byte("[]"))
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	config := ctxstore.NewConfig(func() interface{} { return &ddocker.EndpointMeta{} }, ctxstore.EndpointTypeGetter(ddocker.DockerEndpoint, func() interface{} { return &ddocker.EndpointMeta{} }))
	store := ctxstore.New(cliconfig.ContextStoreDir(), config)
	host := "tcp://" + strings.TrimPrefix(server.URL, "https://")
	err := store.CreateOrUpdate(ctxstore.Metadata{Name: "verified", Endpoints: map[string]interface{}{ddocker.DockerEndpoint: ddocker.EndpointMeta{Host: host}}})
	if err != nil {
		t.Fatal(err)
	}
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err = store.ResetEndpointTLSMaterial("verified", ddocker.DockerEndpoint, &ctxstore.EndpointTLSData{Files: map[string][]byte{"ca.pem": ca}}); err != nil {
		t.Fatal(err)
	}
	cli, err := selectedDockerClient()
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	if _, err = cli.ContainerList(t.Context(), client.ContainerListOptions{}); err != nil {
		t.Fatal(err)
	}
	if cli.DaemonHost() != host || os.Getenv("DOCKER_CONTEXT") != "verified" || os.Getenv("DOCKER_HOST") != "" {
		t.Fatal("SDK and CLI endpoint diverged")
	}

	// As in the Docker CLI, DOCKER_HOST takes precedence over DOCKER_CONTEXT.
	t.Setenv("DOCKER_CONTEXT", "verified")
	t.Setenv("DOCKER_HOST", "unix:///run/lazydocker-test.sock")
	hostCli, err := selectedDockerClient()
	if err != nil {
		t.Fatal(err)
	}
	hostCli.Close()
	if hostCli.DaemonHost() != "unix:///run/lazydocker-test.sock" || os.Getenv("DOCKER_CONTEXT") != "" {
		t.Fatal("DOCKER_HOST did not take precedence over DOCKER_CONTEXT")
	}
	t.Setenv("DOCKER_HOST", "tcp://discarded.invalid:2375")
	t.Setenv("DOCKER_CONTEXT", "verified")
	if hostCli, err = selectedDockerClient(); err == nil {
		hostCli.Close()
		t.Fatal("insecure DOCKER_HOST fell back to the context")
	}

	t.Setenv("DOCKER_HOST", "")
	t.Setenv("DOCKER_CONTEXT", "missing")
	if cli, err = selectedDockerClient(); err == nil {
		cli.Close()
		t.Fatal("missing context silently fell back")
	}

	err = store.CreateOrUpdate(ctxstore.Metadata{Name: "empty-host", Endpoints: map[string]interface{}{ddocker.DockerEndpoint: ddocker.EndpointMeta{}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCKER_CONTEXT", "empty-host")
	emptyHostCli, err := selectedDockerClient()
	if err != nil {
		t.Fatal(err)
	}
	emptyHostCli.Close()
	if emptyHostCli.DaemonHost() != defaultDockerHost {
		t.Fatalf("empty context host resolved to %q", emptyHostCli.DaemonHost())
	}
}

func TestTLSDoesNotAcceptUntrustedCertificate(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer server.Close()
	t.Setenv("DOCKER_API_VERSION", "")
	endpoint := ddocker.Endpoint{EndpointMeta: ddocker.EndpointMeta{Host: "tcp://" + strings.TrimPrefix(server.URL, "https://")}, TLSData: &dcontext.TLSData{}}
	cli, err := clientForEndpoint(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	if _, err = cli.ContainerList(t.Context(), client.ContainerListOptions{}); err == nil {
		t.Fatal("untrusted certificate accepted")
	}
}
