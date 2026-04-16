package main

// OpenAI API 请求和响应结构

// CompletionRequest 聊天完成请求

type CompletionRequest struct {
	Model            string          `json:"model,omitempty"`
	Messages         []Message       `json:"messages,omitempty"`
	MaxTokens        int             `json:"max_tokens,omitempty"`
	MaxCompletionTokens int          `json:"max_completion_tokens,omitempty"`
	Temperature      float64         `json:"temperature,omitempty"`
	TopP             float64         `json:"top_p,omitempty"`
	N                int             `json:"n,omitempty"`
	Stream           bool            `json:"stream,omitempty"`
	StreamOptions    *StreamOptions  `json:"stream_options,omitempty"`
	Stop             interface{}     `json:"stop,omitempty"`
	PresencePenalty  float64         `json:"presence_penalty,omitempty"`
	FrequencyPenalty float64         `json:"frequency_penalty,omitempty"`
	Seed             int             `json:"seed,omitempty"`
	ResponseFormat   *ResponseFormat `json:"response_format,omitempty"`
	Tools            []Tool          `json:"tools,omitempty"`
	ToolChoice       interface{}     `json:"tool_choice,omitempty"`
}

// Message 消息结构

type Message struct {
	Role        string        `json:"role"`
	Content     interface{}   `json:"content,omitempty"`
	ToolCalls   []ToolCall    `json:"tool_calls,omitempty"`
	ToolCallID  string        `json:"tool_call_id,omitempty"`
}

// ToolCall 工具调用结构

type ToolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function 函数结构

type Function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// StreamOptions 流式选项

type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}

// ResponseFormat 响应格式

type ResponseFormat struct {
	Type       string       `json:"type"`
	JSONSchema *JSONSchema  `json:"json_schema,omitempty"`
}

// JSONSchema JSON模式

type JSONSchema struct {
	Schema      interface{} `json:"schema"`
	Name        string      `json:"name,omitempty"`
	Description string      `json:"description,omitempty"`
}

// Tool 工具结构

type Tool struct {
	Type     string     `json:"type"`
	Function *ToolFunction `json:"function,omitempty"`
}

// ToolFunction 工具函数

type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// CompletionResponse 聊天完成响应

type CompletionResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   *Usage   `json:"usage,omitempty"`
}

// Choice 选择结构

type Choice struct {
	Index        int         `json:"index"`
	Message      *Message    `json:"message,omitempty"`
	Delta        *Message    `json:"delta,omitempty"`
	FinishReason string      `json:"finish_reason"`
	Logprobs     interface{} `json:"logprobs,omitempty"`
}

// Usage 使用情况

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// EmbeddingRequest 嵌入请求

type EmbeddingRequest struct {
	Model      string      `json:"model"`
	Input      interface{} `json:"input"`
	Dimensions int         `json:"dimensions,omitempty"`
}

// EmbeddingResponse 嵌入响应

type EmbeddingResponse struct {
	Object string       `json:"object"`
	Data   []Embedding  `json:"data"`
	Model  string       `json:"model"`
	Usage  *Usage       `json:"usage,omitempty"`
}

// Embedding 嵌入结构

type Embedding struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float64 `json:"embedding"`
}

// ModelsResponse 模型列表响应

type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

// Model 模型结构

type Model struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	Created   int64  `json:"created"`
	OwnedBy   string `json:"owned_by"`
}

// Gemini API 请求和响应结构

// GeminiGenerateContentRequest Gemini生成内容请求

type GeminiGenerateContentRequest struct {
	Contents          []GeminiContent `json:"contents,omitempty"`
	SystemInstruction *GeminiContent `json:"system_instruction,omitempty"`
	GenerationConfig  *GenerationConfig `json:"generationConfig,omitempty"`
	SafetySettings    []SafetySetting `json:"safetySettings,omitempty"`
	Tools             []ToolDefinition `json:"tools,omitempty"`
	ToolConfig        *ToolConfig `json:"toolConfig,omitempty"`
}

// GeminiContent Gemini内容

type GeminiContent struct {
	Role  string         `json:"role,omitempty"`
	Parts []GeminiPart   `json:"parts,omitempty"`
}

// GeminiPart Gemini部分

type GeminiPart struct {
	Text          string                 `json:"text,omitempty"`
	InlineData    *InlineData            `json:"inlineData,omitempty"`
	FunctionCall  *GeminiFunctionCall    `json:"functionCall,omitempty"`
	FunctionResponse *GeminiFunctionResponse `json:"functionResponse,omitempty"`
}

// InlineData 内联数据

type InlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

// GeminiFunctionCall Gemini函数调用

type GeminiFunctionCall struct {
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args"`
	ID   string                 `json:"id,omitempty"`
}

// GeminiFunctionResponse Gemini函数响应

type GeminiFunctionResponse struct {
	Name     string                 `json:"name"`
	Response map[string]interface{} `json:"response"`
	ID       string                 `json:"id,omitempty"`
}

// GenerationConfig 生成配置

type GenerationConfig struct {
	Temperature      float64  `json:"temperature,omitempty"`
	TopP             float64  `json:"topP,omitempty"`
	TopK             int      `json:"topK,omitempty"`
	MaxOutputTokens  int      `json:"maxOutputTokens,omitempty"`
	StopSequences    []string `json:"stopSequences,omitempty"`
	Seed             int      `json:"seed,omitempty"`
	CandidateCount   int      `json:"candidateCount,omitempty"`
	PresencePenalty  float64  `json:"presencePenalty,omitempty"`
	FrequencyPenalty float64  `json:"frequencyPenalty,omitempty"`
	ResponseMimeType string   `json:"responseMimeType,omitempty"`
	ResponseSchema   interface{} `json:"responseSchema,omitempty"`
}

// SafetySetting 安全设置

type SafetySetting struct {
	Category   string `json:"category"`
	Threshold  string `json:"threshold"`
}

// ToolDefinition 工具定义

type ToolDefinition struct {
	FunctionDeclarations []FunctionDeclaration `json:"functionDeclarations,omitempty"`
	GoogleSearch        *GoogleSearch        `json:"googleSearch,omitempty"`
}

// FunctionDeclaration 函数声明

type FunctionDeclaration struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// GoogleSearch 谷歌搜索

type GoogleSearch struct {}

// ToolConfig 工具配置

type ToolConfig struct {
	FunctionCallingConfig *FunctionCallingConfig `json:"functionCallingConfig,omitempty"`
}

// FunctionCallingConfig 函数调用配置

type FunctionCallingConfig struct {
	Mode                 string   `json:"mode"`
	AllowedFunctionNames []string `json:"allowedFunctionNames,omitempty"`
}

// GeminiGenerateContentResponse Gemini生成内容响应

type GeminiGenerateContentResponse struct {
	Candidates     []GeminiCandidate `json:"candidates,omitempty"`
	PromptFeedback *PromptFeedback   `json:"promptFeedback,omitempty"`
	UsageMetadata  *UsageMetadata    `json:"usageMetadata,omitempty"`
	ModelVersion   string            `json:"modelVersion,omitempty"`
}

// GeminiCandidate Gemini候选

type GeminiCandidate struct {
	Content      *GeminiContent `json:"content,omitempty"`
	FinishReason string         `json:"finishReason,omitempty"`
	Index        int            `json:"index,omitempty"`
	SafetyRatings []SafetyRating `json:"safetyRatings,omitempty"`
}

// SafetyRating 安全评级

type SafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"`
	Blocked     bool   `json:"blocked,omitempty"`
}

// PromptFeedback 提示反馈

type PromptFeedback struct {
	BlockReason   string         `json:"blockReason,omitempty"`
	SafetyRatings []SafetyRating `json:"safetyRatings,omitempty"`
}

// UsageMetadata 使用元数据

type UsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

// GeminiModelListResponse Gemini模型列表响应

type GeminiModelListResponse struct {
	Models []GeminiModel `json:"models"`
}

// GeminiModel Gemini模型

type GeminiModel struct {
	Name string `json:"name"`
}

// GeminiBatchEmbedContentsRequest Gemini批量嵌入内容请求

type GeminiBatchEmbedContentsRequest struct {
	Requests []EmbedRequest `json:"requests"`
}

// EmbedRequest 嵌入请求

type EmbedRequest struct {
	Model              string         `json:"model"`
	Content            GeminiContent  `json:"content"`
	OutputDimensionality int           `json:"outputDimensionality,omitempty"`
}

// GeminiBatchEmbedContentsResponse Gemini批量嵌入内容响应

type GeminiBatchEmbedContentsResponse struct {
	Embeddings []GeminiEmbedding `json:"embeddings"`
}

// GeminiEmbedding Gemini嵌入

type GeminiEmbedding struct {
	Values []float64 `json:"values"`
}
