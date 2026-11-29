package commands

import (
	"fmt"
	"net/url"
	"os"

	cliconfig "github.com/docker/cli/cli/config"
	ddocker "github.com/docker/cli/cli/context/docker"
	ctxstore "github.com/docker/cli/cli/context/store"
	"github.com/moby/moby/client"
)

// selectedDockerClient follows Docker CLI precedence: DOCKER_CONTEXT,
// DOCKER_HOST, saved context, default socket. Errors never fall back to a
// different daemon. The chosen context is pinned for subprocesses as well.
func selectedDockerClient() (*client.Client, error) {
	contextName := os.Getenv("DOCKER_CONTEXT")
	host := os.Getenv("DOCKER_HOST")
	if contextName == "" && host == "" {
		cfg, err := cliconfig.Load(cliconfig.Dir())
		if err != nil {
			return nil, fmt.Errorf("load Docker configuration: %w", err)
		}
		contextName = cfg.CurrentContext
	}
	if contextName == "" || contextName == "default" {
		if host == "" {
			host = defaultDockerHost
		}
		if err := validateDockerTransport(host, os.Getenv("DOCKER_CERT_PATH") != "", os.Getenv("DOCKER_TLS_VERIFY") == ""); err != nil {
			return nil, err
		}
		if err := os.Unsetenv("DOCKER_CONTEXT"); err != nil {
			return nil, err
		}
		if err := os.Setenv("DOCKER_HOST", host); err != nil {
			return nil, err
		}
		if u, err := url.Parse(host); err == nil && u.Scheme == "ssh" {
			ep := ddocker.Endpoint{EndpointMeta: ddocker.EndpointMeta{Host: host}}
			return clientForEndpoint(ep)
		}
		return newDockerClient(host)
	}
	config := ctxstore.NewConfig(func() interface{} { return &ddocker.EndpointMeta{} }, ctxstore.EndpointTypeGetter(ddocker.DockerEndpoint, func() interface{} { return &ddocker.EndpointMeta{} }))
	store := ctxstore.New(cliconfig.ContextStoreDir(), config)
	metadata, err := store.GetMetadata(contextName)
	if err != nil {
		return nil, fmt.Errorf("load Docker context %q: %w", contextName, err)
	}
	meta, err := ddocker.EndpointFromContext(metadata)
	if err != nil {
		return nil, err
	}
	endpoint, err := ddocker.WithTLSData(store, contextName, meta)
	if err != nil {
		return nil, err
	}
	cli, err := clientForEndpoint(endpoint)
	if err != nil {
		return nil, err
	}
	if err := os.Setenv("DOCKER_CONTEXT", contextName); err != nil {
		_ = cli.Close()
		return nil, err
	}
	// A context overrides DOCKER_HOST. Remove it so custom subprocesses cannot
	// accidentally use the discarded endpoint.
	if err := os.Unsetenv("DOCKER_HOST"); err != nil {
		_ = cli.Close()
		return nil, err
	}
	return cli, nil
}

func clientForEndpoint(endpoint ddocker.Endpoint) (*client.Client, error) {
	if err := validateDockerTransport(endpoint.Host, endpoint.TLSData != nil, endpoint.SkipTLSVerify); err != nil {
		return nil, err
	}
	opts, err := endpoint.ClientOpts()
	if err != nil {
		return nil, err
	}
	return client.New(opts...)
}

func validateDockerTransport(host string, hasTLS, insecure bool) error {
	u, err := url.Parse(host)
	if err != nil {
		return fmt.Errorf("invalid Docker endpoint: %w", err)
	}
	switch u.Scheme {
	case "unix":
		if u.Path == "" || u.Host != "" {
			return fmt.Errorf("invalid Docker socket endpoint")
		}
	case "npipe":
		if u.Path == "" {
			return fmt.Errorf("invalid Docker named pipe endpoint")
		}
	case "ssh":
		if u.Hostname() == "" {
			return fmt.Errorf("missing Docker SSH host")
		}
	case "tcp", "https":
		if u.Hostname() == "" || !hasTLS || insecure {
			return fmt.Errorf("remote Docker requires TLS with certificate verification; use a verified TLS context or SSH")
		}
	default:
		return fmt.Errorf("unsupported or insecure Docker endpoint scheme %q", u.Scheme)
	}
	return nil
}
