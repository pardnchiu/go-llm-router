package llmrouter

import "context"

type Temperature int

const (
	TemperatureNone Temperature = iota
	TemperatureLow
	TemperatureMedium
	TemperatureHigh
)

const (
	TEMPERATURE_LOW    = 0.3
	TEMPERATURE_MEDIUM = 0.7
	TEMPERATURE_HIGH   = 0.9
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
		body["temperature"] = TEMPERATURE_LOW
	case TemperatureMedium:
		body["temperature"] = TEMPERATURE_MEDIUM
	case TemperatureHigh:
		body["temperature"] = TEMPERATURE_HIGH
	}
}
