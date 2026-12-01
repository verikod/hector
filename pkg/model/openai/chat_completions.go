package openai

// Chat Completions API implementation for OpenAI-compatible endpoints
// that do not support the newer Responses API (e.g. Azure OpenAI and other compatible gateways).
//
// Enabled via UseChatCompletions: true in Config.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"strings"

	"github.com/a2aproject/a2a-go/a2a"

	"github.com/verikod/hector/pkg/model"
	"github.com/verikod/hector/pkg/tool"
)

// --- Request types ---

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Stream      bool          `json:"stream,omitempty"`
	MaxTokens   *int          `json:"max_tokens,omitempty"`
	Temperature *float64      `json:"temperature,omitempty"`
	Tools       []chatTool    `json:"tools,omitempty"`
	ToolChoice  any           `json:"tool_choice,omitempty"`
}

type chatMessage struct {
	Role       string         `json:"role"`
	Content    any            `json:"content"`
	ToolCalls  []chatToolCall `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
}

type chatTool struct {
	Type     string           `json:"type"`
	Function chatToolFunction `json:"function"`
}

type chatToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type chatToolCall struct {
	Index    int              `json:"index,omitempty"`
	ID       string           `json:"id,omitempty"`
	Type     string           `json:"type,omitempty"`
	Function chatFunctionCall `json:"function"`
}

type chatFunctionCall struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

// --- Response types ---

type chatResponse struct {
	ID      string       `json:"id"`
	Choices []chatChoice `json:"choices"`
	Usage   *chatUsage   `json:"usage,omitempty"`
}

type chatChoice struct {
	Message      chatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type chatUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// --- Streaming chunk types ---

type chatChunk struct {
	Choices []chatChunkChoice `json:"choices"`
	Usage   *chatUsage        `json:"usage,omitempty"`
}

type chatChunkChoice struct {
	Delta        chatDelta `json:"delta"`
	FinishReason *string   `json:"finish_reason"`
}

type chatDelta struct {
	Content   *string        `json:"content"`
	ToolCalls []chatToolCall `json:"tool_calls,omitempty"`
}

// --- URL ---

func (c *Client) chatCompletionsURL() string {
	return c.baseURL + "/chat/completions"
}

// --- Non-streaming ---

func (c *Client) generateChat(ctx context.Context, req *model.Request) (*model.Response, error) {
	apiReq := c.buildChatRequest(req, false)
	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.chatCompletionsURL(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	c.setHeaders(httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if resp != nil {
			defer resp.Body.Close()
			bodyBytes, _ := io.ReadAll(resp.Body)
			if len(bodyBytes) > 0 {
				return nil, fmt.Errorf("request failed: %w - response: %s", err, string(bodyBytes))
			}
		}
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("request failed: HTTP %d - response: %s", resp.StatusCode, string(bodyBytes))
	}

	var apiResp chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return c.parseChatResponse(&apiResp)
}

// --- Streaming ---

func (c *Client) generateChatStream(ctx context.Context, req *model.Request) iter.Seq2[*model.Response, error] {
	aggregator := model.NewStreamingAggregator()

	return func(yield func(*model.Response, error) bool) {
		apiReq := c.buildChatRequest(req, true)
		body, err := json.Marshal(apiReq)
		if err != nil {
			yield(nil, fmt.Errorf("failed to marshal request: %w", err))
			return
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", c.chatCompletionsURL(), bytes.NewReader(body))
		if err != nil {
			yield(nil, fmt.Errorf("failed to create request: %w", err))
			return
		}
		c.setHeaders(httpReq)

		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			if resp != nil {
				defer resp.Body.Close()
				bodyBytes, _ := io.ReadAll(resp.Body)
				if len(bodyBytes) > 0 {
					yield(nil, fmt.Errorf("request failed: %w - response: %s", err, string(bodyBytes)))
					return
				}
			}
			yield(nil, fmt.Errorf("request failed: %w", err))
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			bodyBytes, _ := io.ReadAll(resp.Body)
			yield(nil, fmt.Errorf("request failed: HTTP %d - response: %s", resp.StatusCode, string(bodyBytes)))
			return
		}

		// Track tool calls by index across chunks
		type tcState struct {
			id   string
			name string
			args strings.Builder
		}
		toolCallsByIdx := map[int]*tcState{}

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				break
			}

			var chunk chatChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				continue
			}
			if len(chunk.Choices) == 0 {
				continue
			}

			choice := chunk.Choices[0]
			delta := choice.Delta

			// Accumulate tool call fragments
			for _, tc := range delta.ToolCalls {
				state, ok := toolCallsByIdx[tc.Index]
				if !ok {
					state = &tcState{}
					toolCallsByIdx[tc.Index] = state
				}
				if tc.ID != "" {
					state.id = tc.ID
				}
				if tc.Function.Name != "" {
					state.name = tc.Function.Name
				}
				state.args.WriteString(tc.Function.Arguments)
			}

			// Stream text delta
			if delta.Content != nil && *delta.Content != "" {
				for resp, err := range aggregator.ProcessTextDelta(*delta.Content) {
					if !yield(resp, err) {
						return
					}
				}
			}

			// Handle finish
			if choice.FinishReason != nil {
				switch *choice.FinishReason {
				case "tool_calls":
					var calls []tool.ToolCall
					for _, state := range toolCallsByIdx {
						var args map[string]any
						_ = json.Unmarshal([]byte(state.args.String()), &args)
						if args == nil {
							args = map[string]any{}
						}
						calls = append(calls, tool.ToolCall{
							ID:   state.id,
							Name: state.name,
							Args: args,
						})
					}
					final := aggregator.Close()
					if final == nil {
						final = &model.Response{}
					}
					final.ToolCalls = calls
					final.FinishReason = model.FinishReasonToolCalls
					final.TurnComplete = false
					yield(final, nil)
					return

				default:
					final := aggregator.Close()
					if final == nil {
						final = &model.Response{}
					}
					final.FinishReason = model.FinishReasonStop
					final.TurnComplete = true
					yield(final, nil)
					return
				}
			}
		}

		if err := scanner.Err(); err != nil {
			yield(nil, fmt.Errorf("stream read error: %w", err))
			return
		}

		// Emit final aggregated response if stream ended without finish_reason
		if final := aggregator.Close(); final != nil {
			final.TurnComplete = true
			yield(final, nil)
		}
	}
}

// --- Request building ---

func (c *Client) buildChatRequest(req *model.Request, stream bool) *chatRequest {
	apiReq := &chatRequest{
		Model:       c.modelName,
		Stream:      stream,
		Temperature: c.temperature,
	}
	if c.maxTokens > 0 {
		apiReq.MaxTokens = &c.maxTokens
	}

	var messages []chatMessage
	if req.SystemInstruction != "" {
		messages = append(messages, chatMessage{Role: "system", Content: req.SystemInstruction})
	}
	messages = append(messages, c.convertChatMessages(req.Messages)...)
	apiReq.Messages = messages

	if len(req.Tools) > 0 {
		apiReq.Tools = c.convertChatTools(req.Tools)
		apiReq.ToolChoice = "auto"
	}

	return apiReq
}

func (c *Client) convertChatMessages(messages []*a2a.Message) []chatMessage {
	var result []chatMessage

	for _, msg := range messages {
		if msg == nil {
			continue
		}

		// Tool results → role: tool
		if toolResults := c.extractToolResults(msg); len(toolResults) > 0 {
			for _, tr := range toolResults {
				content := tr.Content
				if c.maxToolOutputLength > 0 && len(content) > c.maxToolOutputLength {
					content = content[:c.maxToolOutputLength] + fmt.Sprintf("\n... [TRUNCATED: %d chars]", len(tr.Content))
				}
				result = append(result, chatMessage{
					Role:       "tool",
					Content:    content,
					ToolCallID: tr.ToolCallID,
				})
			}
			continue
		}

		// Agent messages with tool calls → role: assistant with tool_calls
		toolCalls := c.extractToolCalls(msg)
		if msg.Role == a2a.MessageRoleAgent && len(toolCalls) > 0 {
			text := c.extractText(msg)
			var contentVal any
			if text != "" {
				contentVal = text
			}
			var calls []chatToolCall
			for _, tc := range toolCalls {
				argsJSON, _ := json.Marshal(tc.Args)
				calls = append(calls, chatToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: chatFunctionCall{
						Name:      tc.Name,
						Arguments: string(argsJSON),
					},
				})
			}
			result = append(result, chatMessage{
				Role:      "assistant",
				Content:   contentVal,
				ToolCalls: calls,
			})
			continue
		}

		// Regular text message
		role := "user"
		if msg.Role == a2a.MessageRoleAgent {
			role = "assistant"
		}
		if text := c.extractText(msg); text != "" {
			result = append(result, chatMessage{Role: role, Content: text})
		}
	}

	return result
}

func (c *Client) convertChatTools(tools []tool.Definition) []chatTool {
	result := make([]chatTool, len(tools))
	for i, t := range tools {
		result[i] = chatTool{
			Type: "function",
			Function: chatToolFunction{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  t.Parameters,
			},
		}
	}
	return result
}

// --- Response parsing ---

func (c *Client) parseChatResponse(resp *chatResponse) (*model.Response, error) {
	if len(resp.Choices) == 0 {
		return &model.Response{TurnComplete: true}, nil
	}

	choice := resp.Choices[0]
	msg := choice.Message

	modelResp := &model.Response{
		Content:      &model.Content{Role: a2a.MessageRoleAgent},
		TurnComplete: true,
	}

	if content, ok := msg.Content.(string); ok && content != "" {
		modelResp.Content.Parts = append(modelResp.Content.Parts, a2a.TextPart{Text: content})
	}

	for _, tc := range msg.ToolCalls {
		var args map[string]any
		_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
		if args == nil {
			args = map[string]any{}
		}
		modelResp.ToolCalls = append(modelResp.ToolCalls, tool.ToolCall{
			ID:   tc.ID,
			Name: tc.Function.Name,
			Args: args,
		})
	}

	if len(modelResp.ToolCalls) > 0 {
		modelResp.FinishReason = model.FinishReasonToolCalls
		modelResp.TurnComplete = false
	}

	if resp.Usage != nil {
		modelResp.Usage = &model.Usage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		}
	}

	return modelResp, nil
}
