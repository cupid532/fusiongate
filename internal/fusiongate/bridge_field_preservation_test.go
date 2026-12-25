package fusiongate

import (
	"encoding/json"
	"testing"
)

func matrixChatValue(field string) any {
	switch field {
	case "model":
		return "public-model"
	case "messages":
		return []any{map[string]any{"role": "user", "content": "hi"}}
	case "stream":
		return true
	case "tools":
		return []any{map[string]any{"type": "function", "function": map[string]any{
			"name": "shell", "parameters": map[string]any{"type": "object", "properties": map[string]any{}},
		}}}
	case "tool_choice":
		return map[string]any{"type": "function", "function": map[string]any{"name": "shell"}}
	case "temperature", "top_p":
		return 0.5
	case "max_tokens", "max_completion_tokens":
		return 128
	case "stop":
		return []any{"END"}
	case "prompt_cache_key":
		return "cache-1"
	case "parallel_tool_calls":
		return true
	case "store":
		return false
	case "response_format":
		return map[string]any{"type": "json_object"}
	case "service_tier":
		return "priority"
	case "reasoning_effort":
		return "high"
	default:
		return map[string]any{"present": true}
	}
}

func matrixFieldSurvived(target, field string, upstream map[string]any) bool {
	switch target {
	case wireResponses:
		switch field {
		case "messages":
			return len(anySlice(upstream["input"])) > 0
		case "max_tokens", "max_completion_tokens":
			return upstream["max_output_tokens"] != nil
		case "response_format":
			return asMap(upstream["text"])["format"] != nil
		case "reasoning_effort":
			return asString(asMap(upstream["reasoning"])["effort"]) == "high"
		}
	case wireMessages:
		switch field {
		case "messages":
			return len(anySlice(upstream["messages"])) > 0
		case "max_tokens", "max_completion_tokens":
			return upstream["max_tokens"] != nil
		case "stop":
			return len(anySlice(upstream["stop_sequences"])) > 0
		}
	}
	return upstream[field] != nil
}

// A field the chat-body policy calls keep must actually reach the target body.
// The policy is what route validation and the audit read; if the converter
// quietly drops a kept field, the request is accepted and the loss is invisible.
func TestChatBodyPolicyKeepFieldsSurviveConversion(t *testing.T) {
	for _, target := range []string{wireResponses, wireMessages} {
		for _, rule := range bridgeChatFieldPolicy {
			if rule.disposition != bridgeKeep || !rule.covers(target) {
				continue
			}
			t.Run(target+"/"+rule.path, func(t *testing.T) {
				chat := map[string]any{
					"model":    "public-model",
					"messages": matrixChatValue("messages"),
					"stream":   true,
					"tools":    matrixChatValue("tools"),
				}
				chat[rule.path] = matrixChatValue(rule.path)
				encoded, _, err := bridgeUpstreamBody(target, chat, resolvedRoute{
					Provider: Provider{Type: "openai_compatible"},
					Route:    Route{UpstreamModel: "upstream-model"},
				})
				if err != nil {
					t.Fatal(err)
				}
				var upstream map[string]any
				if err := json.Unmarshal(encoded, &upstream); err != nil {
					t.Fatal(err)
				}
				if !matrixFieldSurvived(target, rule.path, upstream) {
					t.Fatalf("policy keep %q but converter dropped it: %v", rule.path, upstream)
				}
			})
		}
	}
}
