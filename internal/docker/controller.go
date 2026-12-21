package docker

import (
	"context"
	"log/slog"
	"time"

	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/client"

	"github.com/home-operations/config-sidecar/internal/config"
	"github.com/home-operations/config-sidecar/internal/health"
	"github.com/home-operations/config-sidecar/internal/state"
)

// dockerClient is the subset of the Docker API used by the controller.
type dockerClient interface {
	ContainerList(ctx context.Context, options client.ContainerListOptions) (client.ContainerListResult, error)
	ContainerInspect(ctx context.Context, containerID string, options client.ContainerInspectOptions) (client.ContainerInspectResult, error)
	Events(ctx context.Context, options client.EventsListOptions) client.EventsResult
}

// Controller watches Docker containers and generates Gatus endpoints.
type Controller struct {
	client       dockerClient
	stateManager *state.Manager
	reporter     *health.Reporter
}

// New creates a new Docker controller.
func New(stateManager *state.Manager, dockerClient *client.Client) *Controller {
	return &Controller{
		client:       dockerClient,
		stateManager: stateManager,
	}
}

// SetHealth reports whether the controller is watching Docker events to r.
func (c *Controller) SetHealth(r *health.Reporter) {
	c.reporter = r
}

// Run starts the Docker controller: performs an initial sync, then watches for events.
func (c *Controller) Run(ctx context.Context, cfg *config.Config) error {
	if err := c.initialSync(ctx, cfg); err != nil {
		return err
	}
	return c.watchLoop(ctx, cfg)
}

func (c *Controller) initialSync(ctx context.Context, cfg *config.Config) error {
	result, err := c.client.ContainerList(ctx, client.ContainerListOptions{})
	if err != nil {
		return err
	}
	containers := result.Items

	changed := false
	for _, ctr := range containers {
		labels := ctr.Labels
		if !hasTraefikRouter(labels) && labels[gatusURLLabel] == "" {
			continue
		}
		if !isEnabled(labels, cfg.LabelEnabled) {
			continue
		}

		name := containerName(ctr.Names)
		key := stateKey(ctr.ID)
		e := buildEndpoint(name, labels, cfg)
		if c.stateManager.AddOrUpdate(key, e, false) {
			slog.Info("added docker container endpoint", "name", name, "id", ctr.ID[:12])
			changed = true
		}
	}

	// Write the snapshot even when nothing changed or it has no endpoints:
	// it replaces output left by an earlier run and proves the output path is
	// writable, which the health check requires before it reports healthy.
	c.stateManager.ForceWrite()

	slog.Info("docker initial sync complete", "containers", len(containers), "changed", changed)
	return nil
}

func (c *Controller) watchLoop(ctx context.Context, cfg *config.Config) error {
	f := make(client.Filters).
		Add("type", string(events.ContainerEventType)).
		Add("event", "start", "stop", "die", "destroy")

	for {
		if err := c.watchEvents(ctx, cfg, f); err != nil {
			c.reporter.SetWatching(false)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			slog.Warn("docker event stream error, reconnecting in 5s", "error", err)

			if syncErr := c.initialSync(ctx, cfg); syncErr != nil {
				slog.Error("re-sync after event stream error failed", "error", syncErr)
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(5 * time.Second):
			}
			continue
		}
		return nil
	}
}

func (c *Controller) watchEvents(ctx context.Context, cfg *config.Config, f client.Filters) error {
	stream := c.client.Events(ctx, client.EventsListOptions{Filters: f})
	slog.Info("watching docker events")
	c.reporter.SetWatching(true)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-stream.Err:
			return err
		case event := <-stream.Messages:
			c.handleEvent(ctx, cfg, event)
		}
	}
}

func (c *Controller) handleEvent(ctx context.Context, cfg *config.Config, event events.Message) {
	containerID := event.Actor.ID
	action := string(event.Action)
	key := stateKey(containerID)

	switch action {
	case "start":
		result, err := c.client.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
		if err != nil {
			slog.Error("failed to inspect container", "id", containerID[:12], "error", err)
			return
		}

		info := result.Container
		labels := info.Config.Labels
		if !hasTraefikRouter(labels) && labels[gatusURLLabel] == "" {
			return
		}
		if !isEnabled(labels, cfg.LabelEnabled) {
			return
		}

		name := info.Name
		e := buildEndpoint(name, labels, cfg)
		if c.stateManager.AddOrUpdate(key, e, true) {
			slog.Info("docker container started", "name", name, "id", containerID[:12])
		}

	case "stop", "die", "destroy":
		if c.stateManager.Remove(key) {
			slog.Info("docker container removed", "action", action, "id", containerID[:12])
		}
	}
}

func stateKey(containerID string) string {
	if len(containerID) > 12 {
		return "container-" + containerID[:12]
	}
	return "container-" + containerID
}

func containerName(names []string) string {
	if len(names) > 0 {
		return names[0]
	}
	return unknownContainerName
}
