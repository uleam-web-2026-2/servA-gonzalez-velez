package modelos

import (
	"context"
	"fmt"
)

// OpenAI habla con la API oficial de OpenAI (/v1/chat/completions).
type OpenAI struct {
	URL    string // https://api.openai.com
	Clave  string // OPENAI_API_KEY
	Modelo string // por ejemplo, gpt-4o-mini
}

func (o OpenAI) Completar(ctx context.Context, instrucciones, texto string) (string, error) {
	type mensaje struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	cuerpo := map[string]any{
		"model": o.Modelo,
		"messages": []mensaje{
			{"system", instrucciones},
			{"user", texto},
		},
		"response_format": map[string]string{"type": "json_object"},
	}
	var r struct {
		Choices []struct {
			Message mensaje `json:"message"`
		} `json:"choices"`
	}
	err := enviar(ctx, o.URL+"/v1/chat/completions",
		map[string]string{"Authorization": "Bearer " + o.Clave}, cuerpo, &r)
	if err != nil {
		return "", fmt.Errorf("openai: %w", err)
	}
	if len(r.Choices) == 0 {
		return "", fmt.Errorf("openai: la respuesta no trae opciones")
	}
	return r.Choices[0].Message.Content, nil
}
