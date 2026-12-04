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

// selectedDockerClient follows Docker CLI precedence (resolveContextName in
// docker/cli): DOCKER_HOST, DOCKER_CONTEXT, saved current context, default
// socket. Errors never fall back to a different daemon. The chosen endpoint is
// pinned for subprocesses as well, so `docker` and lazydocker agree on it.
func selectedDockerClient() (*client.Client, error) {
	host := os.Getenv("DOCKER_HOST")
	contextName := ""
	if host == "" {
		contextName = os.Getenv("DOCKER_CONTEXT")
	}
	if host == "" && contextName == "" {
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
	// `docker context create x --docker host=` stores an empty host, which the
	// Docker CLI resolves to the platform default socket.
	if meta.Host == "" {
		meta.Host = defaultDockerHost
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
	// An empty DOCKER_HOST is treated as unset by the CLI; remove it so every
	// subprocess resolves the context pinned above.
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

// EndpointPolicyError reports a Docker endpoint that lazydocker refuses to use.
type EndpointPolicyError struct {
	Host   string
	Reason string
}

func (e *EndpointPolicyError) Error() string {
	return fmt.Sprintf("refusing Docker endpoint %q: %s", e.Host, e.Reason)
}

func validateDockerTransport(host string, hasTLS, insecure bool) error {
	refuse := func(reason string) error { return &EndpointPolicyError{Host: host, Reason: reason} }
	u, err := url.Parse(host)
	if err != nil {
		return refuse("it is not a valid URL")
	}
	switch u.Scheme {
	case "unix":
		if u.Path == "" || u.Host != "" {
			return refuse("invalid Docker socket endpoint")
		}
	case "npipe":
		if u.Path == "" {
			return refuse("invalid Docker named pipe endpoint")
		}
	case "ssh":
		if u.Hostname() == "" {
			return refuse("missing Docker SSH host")
		}
	case "tcp", "https":
		if u.Hostname() == "" || !hasTLS || insecure {
			return refuse("remote Docker requires TLS with certificate verification; use a verified TLS context or SSH")
		}
	default:
		return refuse(fmt.Sprintf("unsupported or insecure scheme %q", u.Scheme))
	}
	return nil
}
