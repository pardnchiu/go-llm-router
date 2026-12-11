package llmrouter

import "context"

type Temperature int

const (
	TemperatureNone Temperature = iota
	TemperatureLow
	TemperatureHigh
)

type temperatureKey struct{}

func WithTemperature(ctx context.Context, t Temperature) context.Context {
	return context.WithValue(ctx, temperatureKey{}, t)
}

func ApplyTemperature(ctx context.Context, body map[string]any) {
	if body == nil {
		return
	}
	if _, ok := body["temperature"]; !ok {
		return
	}
	t, ok := ctx.Value(temperatureKey{}).(Temperature)
	if !ok {
		return
	}
	switch t {
	case TemperatureNone:
		delete(body, "temperature")
	case TemperatureLow:
		body["temperature"] = 0.2
	case TemperatureHigh:
		body["temperature"] = 0.5
	}
}
