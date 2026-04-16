package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

const (
	DEFAULT_MODEL = "gemini-2.0-flash"
	DEFAULT_EMBEDDINGS_MODEL = "text-embedding-004"
)

var (
	harmCategories = []string{
		"HARM_CATEGORY_HATE_SPEECH",
		"HARM_CATEGORY_SEXUALLY_EXPLICIT",
		"HARM_CATEGORY_DANGEROUS_CONTENT",
		"HARM_CATEGORY_HARASSMENT",
		"HARM_CATEGORY_CIVIC_INTEGRITY",
	}
)

// 生成随机ID
func generateID() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	rand.Seed(time.Now().UnixNano())
	b := make([]byte, 29)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// 构建请求头
func makeHeaders(apiKey string) map[string]string {
	headers := map[string]string{
		"Content-Type":     "application/json",
		"x-goog-api-client": "genai-go/0.1.0",
	}
	if apiKey != "" {
		headers["x-goog-api-key"] = apiKey
	}
	return headers
}

// 处理聊天完成请求
func processCompletionRequest(req CompletionRequest, apiKey string) (*CompletionResponse, error) {
	// 确定模型
	model := DEFAULT_MODEL
	if req.Model != "" {
		switch {
		case strings.HasPrefix(req.Model, "models/"):
			model = strings.TrimPrefix(req.Model, "models/")
		case strings.HasPrefix(req.Model, "gemini-") || strings.HasPrefix(req.Model, "gemma-") || strings.HasPrefix(req.Model, "learnlm-"):
			model = req.Model
		}
	}

	// 检查是否需要搜索工具
	useSearch := false
	if strings.HasSuffix(model, ":search") {
		model = strings.TrimSuffix(model, ":search")
		useSearch = true
	}

	// 转换请求格式
	geminiReq, err := transformRequest(req)
	if err != nil {
		return nil, err
	}

	// 添加搜索工具
	if useSearch {
		geminiReq.Tools = append(geminiReq.Tools, ToolDefinition{
			GoogleSearch: &GoogleSearch{},
		})
	}

	// 调用Gemini API
	task := "generateContent"
	if req.Stream {
		task = "streamGenerateContent"
	}
	url := fmt.Sprintf("%s/%s/models/%s:%s", BASE_URL, API_VERSION, model, task)
	if req.Stream {
		url += "?alt=sse"
	}

	// 发送请求
	jsonData, err := json.Marshal(geminiReq)
	if err != nil {
		return nil, err
	}

	req2, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	for key, value := range makeHeaders(apiKey) {
		req2.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req2)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Gemini API returned status code: %d", resp.StatusCode)
	}

	// 处理流式响应
	if req.Stream {
		// 流式响应处理逻辑
		// 这里简化处理，实际需要处理SSE流
		return nil, errors.New("streaming not implemented yet")
	}

	// 处理非流式响应
	var geminiResp GeminiGenerateContentResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return nil, err
	}

	// 转换响应格式
	return transformResponse(geminiResp, model) 
}

// 处理嵌入请求
func processEmbeddingRequest(req EmbeddingRequest, apiKey string) (*EmbeddingResponse, error) {
	// 确定模型
	model := req.Model
	if !strings.HasPrefix(model, "models/") {
		if !strings.HasPrefix(model, "gemini-") {
			model = DEFAULT_EMBEDDINGS_MODEL
		}
		model = "models/" + model
	}

	// 准备输入
	inputs := []string{}
	switch v := req.Input.(type) {
	case string:
		inputs = append(inputs, v)
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok {
				inputs = append(inputs, s)
			}
		}
	}

	if len(inputs) == 0 {
		return nil, errors.New("invalid input")
	}

	// 构建请求
	geminiReq := GeminiBatchEmbedContentsRequest{
		Requests: make([]EmbedRequest, len(inputs)),
	}

	for i, input := range inputs {
		geminiReq.Requests[i] = EmbedRequest{
			Model: model,
			Content: GeminiContent{
				Parts: []GeminiPart{{Text: input}},
			},
			OutputDimensionality: req.Dimensions,
		}
	}

	// 调用Gemini API
	url := fmt.Sprintf("%s/%s/%s:batchEmbedContents", BASE_URL, API_VERSION, model)

	// 发送请求
	jsonData, err := json.Marshal(geminiReq)
	if err != nil {
		return nil, err
	}

	req2, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	for key, value := range makeHeaders(apiKey) {
		req2.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req2)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Gemini API returned status code: %d", resp.StatusCode)
	}

	// 处理响应
	var geminiResp GeminiBatchEmbedContentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return nil, err
	}

	// 转换响应格式
	response := &EmbeddingResponse{
		Object: "list",
		Data:   make([]Embedding, len(geminiResp.Embeddings)),
		Model:  req.Model,
	}

	for i, embedding := range geminiResp.Embeddings {
		response.Data[i] = Embedding{
			Object:    "embedding",
			Index:     i,
			Embedding: embedding.Values,
		}
	}

	return response, nil
}

// 获取模型列表
func getModels(apiKey string) (*ModelsResponse, error) {
	// 调用Gemini API
	url := fmt.Sprintf("%s/%s/models", BASE_URL, API_VERSION)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	for key, value := range makeHeaders(apiKey) {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Gemini API returned status code: %d", resp.StatusCode)
	}

	// 处理响应
	var geminiResp GeminiModelListResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return nil, err
	}

	// 转换响应格式
	response := &ModelsResponse{
		Object: "list",
		Data:   make([]Model, len(geminiResp.Models)),
	}

	for i, model := range geminiResp.Models {
		id := model.Name
		if strings.HasPrefix(id, "models/") {
			id = strings.TrimPrefix(id, "models/")
		}
		response.Data[i] = Model{
			ID:      id,
			Object:  "model",
			Created: 0,
			OwnedBy: "",
		}
	}

	return response, nil
}

// 转换请求格式
func transformRequest(req CompletionRequest) (*GeminiGenerateContentRequest, error) {
	geminiReq := &GeminiGenerateContentRequest{
		SafetySettings: make([]SafetySetting, len(harmCategories)),
	}

	// 设置安全设置
	for i, category := range harmCategories {
		geminiReq.SafetySettings[i] = SafetySetting{
			Category:  category,
			Threshold: "BLOCK_NONE",
		}
	}

	// 转换消息
	contents, systemInstruction, err := transformMessages(req.Messages)
	if err != nil {
		return nil, err
	}
	geminiReq.Contents = contents
	geminiReq.SystemInstruction = systemInstruction

	// 转换配置
	geminiReq.GenerationConfig = transformConfig(req)

	// 转换工具
	tools, toolConfig := transformTools(req)
	geminiReq.Tools = tools
	geminiReq.ToolConfig = toolConfig

	return geminiReq, nil
}

// 转换消息
func transformMessages(messages []Message) ([]GeminiContent, *GeminiContent, error) {
	var contents []GeminiContent
	var systemInstruction *GeminiContent

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			// 处理系统消息
			parts, err := transformMessageContent(msg.Content)
			if err != nil {
				return nil, nil, err
			}
			systemInstruction = &GeminiContent{
				Parts: parts,
			}
		case "user":
			// 处理用户消息
			parts, err := transformMessageContent(msg.Content)
			if err != nil {
				return nil, nil, err
			}
			contents = append(contents, GeminiContent{
				Role:  "user",
				Parts: parts,
			})
		case "assistant":
			// 处理助手消息
			if msg.ToolCalls != nil {
				// 处理工具调用
				parts := transformToolCalls(msg.ToolCalls)
				contents = append(contents, GeminiContent{
					Role:  "model",
					Parts: parts,
				})
			} else {
				// 处理普通助手消息
				parts, err := transformMessageContent(msg.Content)
				if err != nil {
					return nil, nil, err
				}
				contents = append(contents, GeminiContent{
					Role:  "model",
					Parts: parts,
				})
			}
		case "tool":
			// 处理工具响应
			if len(contents) == 0 {
				return nil, nil, errors.New("tool message without prior assistant message")
			}
			lastContent := &contents[len(contents)-1]
			if lastContent.Role != "model" {
				// 添加一个空的model消息
				contents = append(contents, GeminiContent{
					Role:  "model",
					Parts: []GeminiPart{},
				})
				lastContent = &contents[len(contents)-1]
			}
			// 处理工具响应
			part, err := transformToolResponse(msg)
			if err != nil {
				return nil, nil, err
			}
			lastContent.Parts = append(lastContent.Parts, part)
		default:
			return nil, nil, fmt.Errorf("unknown message role: %s", msg.Role)
		}
	}

	// 如果有系统指令但没有用户消息，添加一个空的用户消息
	if systemInstruction != nil && len(contents) == 0 {
		contents = append(contents, GeminiContent{
			Role:  "user",
			Parts: []GeminiPart{{Text: " "}},
		})
	}

	return contents, systemInstruction, nil
}

// 转换消息内容
func transformMessageContent(content interface{}) ([]GeminiPart, error) {
	var parts []GeminiPart

	switch v := content.(type) {
	case string:
		// 纯文本内容
		parts = append(parts, GeminiPart{Text: v})
	case []interface{}:
		// 多部分内容（文本、图像等）
		for _, item := range v {
			if itemMap, ok := item.(map[string]interface{}); ok {
				switch itemMap["type"] {
				case "text":
					if text, ok := itemMap["text"].(string); ok {
						parts = append(parts, GeminiPart{Text: text})
					}
				case "image_url":
					if imageURL, ok := itemMap["image_url"].(map[string]interface{}); ok {
						if url, ok := imageURL["url"].(string); ok {
							// 解析图像URL
							inlineData, err := parseImage(url)
							if err != nil {
								return nil, err
							}
							parts = append(parts, GeminiPart{InlineData: inlineData})
						}
					}
				case "input_audio":
					if audio, ok := itemMap["input_audio"].(map[string]interface{}); ok {
						if format, ok := audio["format"].(string); ok {
							if data, ok := audio["data"].(string); ok {
								parts = append(parts, GeminiPart{
									InlineData: &InlineData{
										MimeType: "audio/" + format,
										Data:     data,
									},
								})
							}
						}
					}
				default:
					return nil, fmt.Errorf("unknown content type: %v", itemMap["type"])
				}
			}
		}
		// 如果只有图像，添加一个空文本
		allImages := true
		for _, part := range parts {
			if part.Text != "" {
				allImages = false
				break
			}
		}
		if allImages {
			parts = append(parts, GeminiPart{Text: ""})
		}
	}

	return parts, nil
}

// 解析图像URL
func parseImage(url string) (*InlineData, error) {
	// 这里简化处理，实际需要实现图像URL的解析和转换
	// 支持HTTP URL和数据URL
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		// 这里应该下载图像并转换为base64
		// 简化处理，返回一个示例
		return &InlineData{
			MimeType: "image/jpeg",
			Data:     "base64encodeddata",
		}, nil
	} else if strings.HasPrefix(url, "data:") {
		// 解析数据URL
		// 简化处理，返回一个示例
		return &InlineData{
			MimeType: "image/jpeg",
			Data:     "base64encodeddata",
		}, nil
	}
	return nil, errors.New("invalid image URL")
}

// 转换工具调用
func transformToolCalls(toolCalls []ToolCall) []GeminiPart {
	var parts []GeminiPart

	for _, toolCall := range toolCalls {
		if toolCall.Type == "function" {
			// 解析函数参数
			var args map[string]interface{}
			json.Unmarshal([]byte(toolCall.Function.Arguments), &args)

			parts = append(parts, GeminiPart{
				FunctionCall: &GeminiFunctionCall{
					Name: toolCall.Function.Name,
					Args: args,
					ID:   toolCall.ID,
				},
			})
		}
	}

	return parts
}

// 转换工具响应
func transformToolResponse(msg Message) (GeminiPart, error) {
	if msg.ToolCallID == "" {
		return GeminiPart{}, errors.New("tool_call_id is required")
	}

	// 解析工具响应内容
	var response map[string]interface{}
	if content, ok := msg.Content.(string); ok {
		json.Unmarshal([]byte(content), &response)
	} else {
		response = make(map[string]interface{})
	}

	return GeminiPart{
		FunctionResponse: &GeminiFunctionResponse{
			Name:     "", // 这里需要从上下文获取函数名
			Response: response,
			ID:       msg.ToolCallID,
		},
	}, nil
}

// 转换配置
func transformConfig(req CompletionRequest) *GenerationConfig {
	config := &GenerationConfig{}

	// 映射参数
	if req.Temperature > 0 {
		config.Temperature = req.Temperature
	}
	if req.TopP > 0 {
		config.TopP = req.TopP
	}
	if req.MaxTokens > 0 {
		config.MaxOutputTokens = req.MaxTokens
	}
	if req.MaxCompletionTokens > 0 {
		config.MaxOutputTokens = req.MaxCompletionTokens
	}
	if req.N > 0 {
		config.CandidateCount = req.N
	}
	if req.Seed > 0 {
		config.Seed = req.Seed
	}
	if req.PresencePenalty > 0 {
		config.PresencePenalty = req.PresencePenalty
	}
	if req.FrequencyPenalty > 0 {
		config.FrequencyPenalty = req.FrequencyPenalty
	}

	// 处理stop参数
	switch v := req.Stop.(type) {
	case string:
		config.StopSequences = []string{v}
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok {
				config.StopSequences = append(config.StopSequences, s)
			}
		}
	}

	// 处理响应格式
	if req.ResponseFormat != nil {
		switch req.ResponseFormat.Type {
		case "json_object":
			config.ResponseMimeType = "application/json"
		case "json_schema":
			if req.ResponseFormat.JSONSchema != nil {
				config.ResponseSchema = req.ResponseFormat.JSONSchema.Schema
				config.ResponseMimeType = "application/json"
			}
		case "text":
			config.ResponseMimeType = "text/plain"
		}
	}

	return config
}

// 转换工具
func transformTools(req CompletionRequest) ([]ToolDefinition, *ToolConfig) {
	var tools []ToolDefinition
	var toolConfig *ToolConfig

	// 处理工具
	if len(req.Tools) > 0 {
		var functionDeclarations []FunctionDeclaration
		for _, tool := range req.Tools {
			if tool.Type == "function" && tool.Function != nil {
				functionDeclarations = append(functionDeclarations, FunctionDeclaration{
					Name:        tool.Function.Name,
					Description: tool.Function.Description,
					Parameters:  tool.Function.Parameters,
				})
			}
		}
		if len(functionDeclarations) > 0 {
			tools = append(tools, ToolDefinition{
				FunctionDeclarations: functionDeclarations,
			})
		}
	}

	// 处理工具选择
	if req.ToolChoice != nil {
		switch v := req.ToolChoice.(type) {
		case string:
			toolConfig = &ToolConfig{
				FunctionCallingConfig: &FunctionCallingConfig{
					Mode: strings.ToUpper(v),
				},
			}
		case map[string]interface{}:
			if toolType, ok := v["type"].(string); ok {
				if toolType == "function" {
					if function, ok := v["function"].(map[string]interface{}); ok {
						if name, ok := function["name"].(string); ok {
							toolConfig = &ToolConfig{
								FunctionCallingConfig: &FunctionCallingConfig{
									Mode:                 "ANY",
									AllowedFunctionNames: []string{name},
								},
							}
						}
					}
				}
			}
		}
	}

	return tools, toolConfig
}

// 转换响应格式
func transformResponse(geminiResp GeminiGenerateContentResponse, model string) (*CompletionResponse, error) {
	response := &CompletionResponse{
		ID:      "chatcmpl-" + generateID(),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   geminiResp.ModelVersion,
		Choices: make([]Choice, len(geminiResp.Candidates)),
	}

	if geminiResp.ModelVersion == "" {
		response.Model = model
	}

	// 转换候选
	for i, candidate := range geminiResp.Candidates {
		choice := Choice{
			Index: candidate.Index,
		}

		// 处理内容
		if candidate.Content != nil {
			message := Message{
				Role:    "assistant",
				Content: "",
			}

			var contentParts []string
			for _, part := range candidate.Content.Parts {
				if part.Text != "" {
					contentParts = append(contentParts, part.Text)
				} else if part.FunctionCall != nil {
					// 处理函数调用
					if message.ToolCalls == nil {
						message.ToolCalls = []ToolCall{}
					}
					args, _ := json.Marshal(part.FunctionCall.Args)
					message.ToolCalls = append(message.ToolCalls, ToolCall{
						ID:   part.FunctionCall.ID,
						Type: "function",
						Function: Function{
							Name:      part.FunctionCall.Name,
							Arguments: string(args),
						},
					})
				}
			}

			if len(contentParts) > 0 {
				message.Content = strings.Join(contentParts, "\n\n|>")
			} else if len(message.ToolCalls) > 0 {
				message.Content = nil
			}

			choice.Message = &message
		}

		// 处理结束原因
		choice.FinishReason = transformFinishReason(candidate.FinishReason)
		if len(choice.Message.ToolCalls) > 0 {
			choice.FinishReason = "tool_calls"
		}

		response.Choices[i] = choice
	}

	// 处理提示反馈
	if len(response.Choices) == 0 && geminiResp.PromptFeedback != nil {
		response.Choices = append(response.Choices, Choice{
			Index:        0,
			FinishReason: "content_filter",
		})
	}

	// 处理使用情况
	if geminiResp.UsageMetadata != nil {
		response.Usage = &Usage{
			PromptTokens:     geminiResp.UsageMetadata.PromptTokenCount,
			CompletionTokens: geminiResp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      geminiResp.UsageMetadata.TotalTokenCount,
		}
	}

	return response, nil
}

// 转换结束原因
func transformFinishReason(reason string) string {
	switch reason {
	case "STOP":
		return "stop"
	case "MAX_TOKENS":
		return "length"
	case "SAFETY", "RECITATION":
		return "content_filter"
	default:
		return reason
	}
}
