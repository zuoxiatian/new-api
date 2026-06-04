package common

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	commonutil "github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
)

func ExtractUserInputLogContent(request dto.Request) string {
	return serializeLogContent(request)
}

func ConsumeLogContent(relayInfo *RelayInfo, fallback string) string {
	if relayInfo == nil {
		return fallback
	}
	if relayInfo.RequestLogContent != "" {
		return relayInfo.RequestLogContent
	}
	return fallback
}

func ExtractAnyUserInputLogContent(v any) string {
	return serializeLogContent(v)
}

func serializeLogContent(v any) string {
	if v == nil {
		return ""
	}
	data, err := commonutil.Marshal(v)
	if err == nil {
		return string(data)
	}
	return fmt.Sprintf("%v", v)
}

func appendOpenAIUserInput(parts *[]string, r *dto.GeneralOpenAIRequest) {
	if r == nil {
		return
	}
	for _, message := range r.Messages {
		if message.Role != "user" {
			continue
		}
		appendOpenAIMessageText(parts, &message)
	}
	appendAnyInput(parts, r.Prompt)
	appendAnyInput(parts, r.Input)
	appendAnyInput(parts, r.Prefix)
	appendAnyInput(parts, r.Suffix)
	if r.Instruction != "" {
		*parts = append(*parts, r.Instruction)
	}
}

func appendOpenAIMessageText(parts *[]string, message *dto.Message) {
	if message == nil {
		return
	}
	for _, content := range message.ParseContent() {
		if content.Type == dto.ContentTypeText {
			*parts = append(*parts, content.Text)
		}
	}
}

func appendClaudeUserInput(parts *[]string, r *dto.ClaudeRequest) {
	if r == nil {
		return
	}
	for _, message := range r.Messages {
		if message.Role != "user" {
			continue
		}
		if message.IsStringContent() {
			*parts = append(*parts, message.GetStringContent())
			continue
		}
		contents, _ := message.ParseContent()
		for _, content := range contents {
			if content.Type == dto.ContentTypeText || content.Type == "text" {
				*parts = append(*parts, content.GetText())
			}
		}
	}
}

func appendGeminiChatUserInput(parts *[]string, r *dto.GeminiChatRequest) {
	if r == nil {
		return
	}
	if len(r.Requests) > 0 {
		for i := range r.Requests {
			appendGeminiChatUserInput(parts, &r.Requests[i])
		}
		return
	}
	for _, content := range r.Contents {
		if content.Role != "" && content.Role != "user" {
			continue
		}
		appendGeminiContentText(parts, content)
	}
}

func appendGeminiContentText(parts *[]string, content dto.GeminiChatContent) {
	for _, part := range content.Parts {
		if part.Text != "" {
			*parts = append(*parts, part.Text)
		}
	}
}

func appendResponsesInput(parts *[]string, raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}

	switch commonutil.GetJsonType(raw) {
	case "string":
		var text string
		if commonutil.Unmarshal(raw, &text) == nil {
			*parts = append(*parts, text)
		}
	case "array":
		appendResponsesInputArray(parts, raw)
	}
}

func appendResponsesInputArray(parts *[]string, raw json.RawMessage) {
	before := len(*parts)
	var inputs []dto.Input
	if commonutil.Unmarshal(raw, &inputs) == nil {
		for _, input := range inputs {
			if input.Role != "" && input.Role != "user" {
				continue
			}
			appendResponsesContent(parts, input.Type, input.Content)
		}
	}
	if len(*parts) > before {
		return
	}

	var items []map[string]any
	if commonutil.Unmarshal(raw, &items) != nil {
		return
	}
	for _, item := range items {
		role, _ := item["role"].(string)
		if role != "" && role != "user" {
			continue
		}
		itemType, _ := item["type"].(string)
		if itemType == "input_text" || itemType == "text" {
			if text, ok := item["text"].(string); ok {
				*parts = append(*parts, text)
			}
			continue
		}
		if content, ok := item["content"]; ok {
			appendAnyInput(parts, content)
		}
	}
}

func appendResponsesContent(parts *[]string, itemType string, content json.RawMessage) {
	if len(content) == 0 {
		return
	}
	if itemType == "input_text" || itemType == "text" {
		appendResponsesInput(parts, content)
		return
	}
	switch commonutil.GetJsonType(content) {
	case "string":
		var text string
		if commonutil.Unmarshal(content, &text) == nil {
			*parts = append(*parts, text)
		}
	case "array":
		var items []map[string]any
		if commonutil.Unmarshal(content, &items) != nil {
			return
		}
		for _, item := range items {
			itemType, _ := item["type"].(string)
			if itemType != "input_text" && itemType != "text" {
				continue
			}
			if text, ok := item["text"].(string); ok {
				*parts = append(*parts, text)
			}
		}
	}
}

func appendAnyInput(parts *[]string, input any) {
	switch v := input.(type) {
	case nil:
		return
	case string:
		*parts = append(*parts, v)
	case []string:
		*parts = append(*parts, v...)
	case []any:
		for _, item := range v {
			appendAnyInput(parts, item)
		}
	case map[string]any:
		if text, ok := v["text"].(string); ok {
			*parts = append(*parts, text)
			return
		}
		if content, ok := v["content"]; ok {
			appendAnyInput(parts, content)
		}
	case json.RawMessage:
		appendResponsesInput(parts, v)
	default:
		*parts = append(*parts, anyToLogText(v))
	}
}

func anyToLogText(v any) string {
	if v == nil {
		return ""
	}
	if text, ok := v.(string); ok {
		return text
	}
	data, err := commonutil.Marshal(v)
	if err == nil {
		return string(data)
	}
	return fmt.Sprintf("%v", v)
}

func compactLogParts(parts []string) string {
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		result = append(result, part)
	}
	return strings.Join(result, "\n")
}

func appendNamedInputFields(parts *[]string, value reflect.Value) {
	if !value.IsValid() {
		return
	}
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return
		}
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.Struct:
		valueType := value.Type()
		for i := 0; i < value.NumField(); i++ {
			field := value.Field(i)
			structField := valueType.Field(i)
			if structField.PkgPath != "" {
				continue
			}
			if isUserInputFieldName(structField.Name) {
				appendReflectValue(parts, field)
				continue
			}
			if field.Kind() == reflect.Struct || field.Kind() == reflect.Pointer || field.Kind() == reflect.Interface || field.Kind() == reflect.Slice {
				appendNamedInputFields(parts, field)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < value.Len(); i++ {
			appendNamedInputFields(parts, value.Index(i))
		}
	case reflect.Map:
		for _, key := range value.MapKeys() {
			if key.Kind() != reflect.String || !isUserInputFieldName(key.String()) {
				continue
			}
			appendReflectValue(parts, value.MapIndex(key))
		}
	}
}

func appendReflectValue(parts *[]string, value reflect.Value) {
	if !value.IsValid() {
		return
	}
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return
		}
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.String:
		*parts = append(*parts, value.String())
	case reflect.Slice, reflect.Array:
		for i := 0; i < value.Len(); i++ {
			appendReflectValue(parts, value.Index(i))
		}
	default:
		if value.CanInterface() {
			*parts = append(*parts, anyToLogText(value.Interface()))
		}
	}
}

func isUserInputFieldName(name string) bool {
	switch strings.ToLower(name) {
	case "prompt", "negativeprompt", "negative_prompt", "gptdescriptionprompt", "gpt_description_prompt", "content", "input", "query", "text", "description":
		return true
	default:
		return false
	}
}
