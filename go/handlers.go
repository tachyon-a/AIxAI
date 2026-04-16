package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

const (
	BASE_URL    = "https://generativelanguage.googleapis.com"
	API_VERSION = "v1beta"
)

// 错误处理函数
func errorHandler(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// 提取API密钥
func getAPIKey(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}
	parts := strings.Split(auth, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ""
	}
	return parts[1]
}

// 处理聊天完成请求
func handleCompletions(w http.ResponseWriter, r *http.Request) {
	// 应用CORS中间件
	corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			errorHandler(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		apiKey := getAPIKey(r)
		if apiKey == "" {
			errorHandler(w, http.StatusUnauthorized, "API key is required")
			return
		}

		var req CompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			errorHandler(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// 转换请求格式并调用Gemini API
		response, err := processCompletionRequest(req, apiKey)
		if err != nil {
			errorHandler(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})(w, r)
}

// 处理嵌入请求
func handleEmbeddings(w http.ResponseWriter, r *http.Request) {
	// 应用CORS中间件
	corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			errorHandler(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		apiKey := getAPIKey(r)
		if apiKey == "" {
			errorHandler(w, http.StatusUnauthorized, "API key is required")
			return
		}

		var req EmbeddingRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			errorHandler(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// 转换请求格式并调用Gemini API
		response, err := processEmbeddingRequest(req, apiKey)
		if err != nil {
			errorHandler(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})(w, r)
}

// 处理模型列表请求
func handleModels(w http.ResponseWriter, r *http.Request) {
	// 应用CORS中间件
	corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			errorHandler(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		apiKey := getAPIKey(r)
		if apiKey == "" {
			errorHandler(w, http.StatusUnauthorized, "API key is required")
			return
		}

		// 调用Gemini API获取模型列表
		response, err := getModels(apiKey)
		if err != nil {
			errorHandler(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})(w, r)
}
