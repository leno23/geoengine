package application

import (
"bytes"
"context"
"encoding/json"
"net/http"
"net/url"
"strings"
"time"

platformerrors "github.com/tidwall/geoengine/internal/platform/errors"
"github.com/tidwall/geoengine/internal/platform/event"
"github.com/tidwall/geoengine/internal/platform/logger"
)

// HookService dispatches webhook events.
type HookService struct {
registry *event.Registry
client   *http.Client
log      logger.Logger
}

// NewHookService constructs a HookService.
func NewHookService(registry *event.Registry, log logger.Logger) *HookService {
return &HookService{
registry: registry,
client:   &http.Client{Timeout: 3 * time.Second},
log:      log.WithComponent("hook_service"),
}
}

// RegisterHook adds a new webhook subscription.
func (s *HookService) RegisterHook(ctx context.Context, target string, events []event.Type) (event.Hook, error) {
_ = ctx
if strings.TrimSpace(target) == "" {
return event.Hook{}, platformerrors.NewValidation("hook url is required", nil)
}
parsed, err := url.Parse(target)
if err != nil || parsed.Scheme == "" || parsed.Host == "" {
return event.Hook{}, platformerrors.NewValidation("hook url invalid", err)
}
return s.registry.Register(target, events), nil
}

// RemoveHook deletes a webhook subscription.
func (s *HookService) RemoveHook(ctx context.Context, id string) bool {
_ = ctx
return s.registry.Remove(id)
}

// ListHooks lists all registered hooks.
func (s *HookService) ListHooks(ctx context.Context) []event.Hook {
_ = ctx
return s.registry.List()
}

// Dispatch sends an event payload to registered hooks.
func (s *HookService) Dispatch(payload event.Payload) {
hooks := s.registry.List()
for _, hook := range hooks {
if !hookMatches(hook, payload.Type) {
continue
}
hookCopy := hook
go s.sendHook(hookCopy, payload)
}
}

func (s *HookService) sendHook(hook event.Hook, payload event.Payload) {
body, err := json.Marshal(payload)
if err != nil {
s.log.Error("hook payload marshal failed", "error", err)
return
}

ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

req, err := http.NewRequestWithContext(ctx, http.MethodPost, hook.URL, bytes.NewReader(body))
if err != nil {
s.log.Error("hook request creation failed", "error", err)
return
}
req.Header.Set("Content-Type", "application/json")

resp, err := s.client.Do(req)
if err != nil {
s.log.Warn("hook dispatch failed", "url", hook.URL, "error", err)
return
}
_ = resp.Body.Close()
if resp.StatusCode >= http.StatusMultipleChoices {
s.log.Warn("hook returned error", "url", hook.URL, "status", resp.StatusCode)
}
}

func hookMatches(hook event.Hook, eventType event.Type) bool {
if len(hook.Events) == 0 {
return true
}
for _, supported := range hook.Events {
if supported == eventType {
return true
}
}
return false
}
