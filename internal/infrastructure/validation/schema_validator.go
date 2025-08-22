package validation

import (
	"encoding/json"
	"fmt"

	"github.com/xeipuuv/gojsonschema"
)

type PayloadValidator interface {
	Validate(payload []byte) error
}
type JSONSchemaValidator struct {
	schema *gojsonschema.Schema
}

type OrderPayload struct {
	OrdemDeVenda string `json:"ordemDeVenda"`
	EtapaAtual   string `json:"etapaAtual"`
}

func NewJSONSchemaValidator() (*JSONSchemaValidator, error) {
	schemaJSON := `{
		"type": "object",
		"properties": {
			"ordemDeVenda": {
				"type": "string",
				"minLength": 1
			},
			"etapaAtual": {
				"type": "string",
				"minLength": 1
			}
		},
		"required": ["ordemDeVenda", "etapaAtual"],
		"additionalProperties": false
	}`

	schemaLoader := gojsonschema.NewStringLoader(schemaJSON)
	schema, err := gojsonschema.NewSchema(schemaLoader)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar schema: %w", err)
	}

	return &JSONSchemaValidator{schema: schema}, nil
}

func (v *JSONSchemaValidator) Validate(payload []byte) error {
	documentLoader := gojsonschema.NewBytesLoader(payload)

	result, err := v.schema.Validate(documentLoader)
	if err != nil {
		return fmt.Errorf("error validation: %w", err)
	}

	if !result.Valid() {
		errors := result.Errors()
		errorMessages := make([]string, len(errors))
		for i, err := range errors {
			errorMessages[i] = err.String()
		}
		return fmt.Errorf("payload falhou: %v", errorMessages)
	}

	return nil
}

func (v *JSONSchemaValidator) ParsePayload(payload []byte) (*OrderPayload, error) {
	if err := v.Validate(payload); err != nil {
		return nil, err
	}

	var orderPayload OrderPayload
	if err := json.Unmarshal(payload, &orderPayload); err != nil {
		return nil, fmt.Errorf(" unmarshal error payload: %w", err)
	}

	return &orderPayload, nil
}
