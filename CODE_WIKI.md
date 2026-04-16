# OpenAI-Gemini 项目 Code Wiki

## 1. 项目概述

OpenAI-Gemini 是一个提供 OpenAI 兼容 API 接口的项目，底层使用 Google Gemini API 作为后端服务。该项目的主要目的是让那些只支持 OpenAI API 的工具能够免费使用 Gemini API。

### 主要功能
- 提供与 OpenAI API 兼容的接口
- 支持多种部署方式（Vercel、Netlify、Cloudflare Workers、Deno、Node.js、Bun）
- 支持流式响应
- 支持工具调用（function calling）
- 支持视觉和音频输入
- 支持 web 搜索工具

## 2. 项目架构

### 整体架构

```
┌─────────────────────────┐
│      客户端应用         │
└─────────────┬───────────┘
              │
              ▼
┌─────────────────────────┐
│  OpenAI 兼容 API 接口    │
└─────────────┬───────────┘
              │
              ▼
┌─────────────────────────┐
│  请求转换层（OpenAI → Gemini） │
└─────────────┬───────────┘
              │
              ▼
┌─────────────────────────┐
│   Google Gemini API     │
└─────────────┬───────────┘
              │
              ▼
┌─────────────────────────┐
│  响应转换层（Gemini → OpenAI） │
└─────────────┬───────────┘
              │
              ▼
┌─────────────────────────┐
│      客户端应用         │
└─────────────────────────┘
```

### 部署架构

该项目支持多种部署方式，每种部署方式都有相应的入口文件：

| 部署平台 | 入口文件 | 路径 |
|---------|---------|------|
| Node.js | node.mjs | [node.mjs](file:///workspace/node.mjs) |
| Deno | deno.mjs | [deno.mjs](file:///workspace/deno.mjs) |
| Bun | bun.mjs | [bun.mjs](file:///workspace/bun.mjs) |
| Vercel | handler.mjs | [api/handler.mjs](file:///workspace/api/handler.mjs) |
| Netlify Functions | handler.mjs | [netlify/functions/handler.mjs](file:///workspace/netlify/functions/handler.mjs) |
| Netlify Edge Functions | handler.mjs | [netlify/edge-functions/handler.mjs](file:///workspace/netlify/edge-functions/handler.mjs) |
| Cloudflare Workers | worker.mjs | [src/worker.mjs](file:///workspace/src/worker.mjs) |

## 3. 核心模块

### 3.1 主处理模块

#### src/worker.mjs

这是项目的核心文件，包含了所有的请求处理逻辑。主要功能包括：

- 处理 HTTP 请求和响应
- 路由请求到相应的处理函数
- 处理 CORS 请求
- 错误处理

**主要函数：**
- `fetch(request)`: 主入口函数，处理所有 HTTP 请求
- `handleCompletions(req, apiKey)`: 处理聊天完成请求
- `handleEmbeddings(req, apiKey)`: 处理嵌入请求
- `handleModels(apiKey)`: 处理模型列表请求

### 3.2 部署适配模块

#### node.mjs
- Node.js 运行时的入口文件
- 使用 `@whatwg-node/server` 创建 HTTP 服务器

#### deno.mjs
- Deno 运行时的入口文件
- 使用 Deno 的内置 `serve` 函数

#### bun.mjs
- Bun 运行时的入口文件
- 使用 Bun 的内置 `serve` 函数

#### API 处理模块
- api/handler.mjs: Vercel Edge Function 入口
- netlify/functions/handler.mjs: Netlify Functions 入口
- netlify/edge-functions/handler.mjs: Netlify Edge Functions 入口

## 4. 关键类与函数

### 4.1 核心处理函数

#### fetch(request)
- **功能**: 主入口函数，处理所有 HTTP 请求
- **参数**: `request` - HTTP 请求对象
- **返回值**: HTTP 响应对象
- **处理流程**:
  1. 处理 OPTIONS 请求（CORS 预检）
  2. 提取 API 密钥
  3. 根据路径路由到相应的处理函数
  4. 处理错误并返回适当的响应

#### handleCompletions(req, apiKey)
- **功能**: 处理聊天完成请求
- **参数**:
  - `req` - 请求体对象
  - `apiKey` - Gemini API 密钥
- **返回值**: HTTP 响应对象
- **处理流程**:
  1. 确定使用的模型
  2. 转换请求格式（OpenAI → Gemini）
  3. 调用 Gemini API
  4. 转换响应格式（Gemini → OpenAI）
  5. 处理流式响应（如果需要）

#### handleEmbeddings(req, apiKey)
- **功能**: 处理嵌入请求
- **参数**:
  - `req` - 请求体对象
  - `apiKey` - Gemini API 密钥
- **返回值**: HTTP 响应对象
- **处理流程**:
  1. 确定使用的模型
  2. 转换请求格式（OpenAI → Gemini）
  3. 调用 Gemini API
  4. 转换响应格式（Gemini → OpenAI）

#### handleModels(apiKey)
- **功能**: 处理模型列表请求
- **参数**: `apiKey` - Gemini API 密钥
- **返回值**: HTTP 响应对象
- **处理流程**:
  1. 调用 Gemini API 获取模型列表
  2. 转换响应格式（Gemini → OpenAI）

### 4.2 辅助函数

#### transformRequest(req)
- **功能**: 将 OpenAI 格式的请求转换为 Gemini 格式
- **参数**: `req` - OpenAI 格式的请求对象
- **返回值**: Gemini 格式的请求对象
- **处理内容**:
  - 转换消息格式
  - 转换配置参数
  - 转换工具调用

#### transformMessages(messages)
- **功能**: 转换消息格式
- **参数**: `messages` - OpenAI 格式的消息数组
- **返回值**: 包含 `system_instruction` 和 `contents` 的对象

#### transformCandidates(key, cand)
- **功能**: 转换候选响应格式
- **参数**:
  - `key` - 键名（"message" 或 "delta"）
  - `cand` - Gemini 格式的候选响应
- **返回值**: OpenAI 格式的候选响应

#### parseImg(url)
- **功能**: 解析图像 URL 或数据 URL
- **参数**: `url` - 图像 URL 或数据 URL
- **返回值**: 包含 `inlineData` 的对象

#### generateId()
- **功能**: 生成唯一 ID
- **返回值**: 随机字符串

## 5. 依赖关系

### 5.1 项目依赖

| 依赖 | 版本 | 用途 | 路径 |
|-----|------|-----|------|
| @whatwg-node/server | 0.9 | Node.js 运行时的 HTTP 服务器适配器 | [package.json](file:///workspace/package.json) |

### 5.2 开发依赖

| 依赖 | 版本 | 用途 | 路径 |
|-----|------|-----|------|
| nodemon | 3 | 开发时自动重启服务器 | [package.json](file:///workspace/package.json) |

### 5.3 外部 API 依赖

| API | 版本 | 用途 | 路径 |
|-----|------|-----|------|
| Google Gemini API | v1beta | 提供 AI 模型服务 | [src/worker.mjs#L67](file:///workspace/src/worker.mjs#L67) |

## 6. 支持的 API 端点

### 6.1 已实现的端点

| 端点 | 方法 | 功能 | 支持的参数 |
|-----|------|-----|-----------|
| /chat/completions | POST | 聊天完成 | messages, model, frequency_penalty, max_tokens, max_completion_tokens, n, presence_penalty, response_format, seed, stop, stream, stream_options, temperature, top_p, tools, tool_choice |
| /embeddings | POST | 生成嵌入向量 | model, input, dimensions |
| /models | GET | 获取模型列表 | - |

### 6.2 未实现的端点

| 端点 | 方法 | 功能 |
|-----|------|-----|
| /completions | POST | 文本完成 |

## 7. 模型映射

### 7.1 默认模型

| 端点 | 默认模型 | 路径 |
|-----|---------|------|
| /chat/completions | gemini-2.0-flash | [src/worker.mjs#L142](file:///workspace/src/worker.mjs#L142) |
| /embeddings | text-embedding-004 | [src/worker.mjs#L98](file:///workspace/src/worker.mjs#L98) |

### 7.2 模型名称处理

- 如果模型名称以 "gemini-", "gemma-", "learnlm-" 或 "models/" 开头，则直接使用
- 否则使用默认模型

## 8. 特殊功能

### 8.1 Web 搜索工具

要使用 web 搜索工具，在模型名称后添加 ":search"，例如 "gemini-2.0-flash:search"。

### 8.2 媒体支持

支持视觉和音频输入，实现方式与 OpenAI API 规范一致，通过 `inlineData` 传递数据。

## 9. 部署指南

### 9.1 环境变量

| 变量名 | 描述 | 默认值 |
|-------|-----|--------|
| PORT | 服务器端口 | 8080 |
| NODE_ENV | 运行环境 | development |

### 9.2 部署命令

#### Vercel
```bash
# 按钮部署
# 或使用 CLI
vercel deploy

# 本地开发
vercel dev
```

#### Netlify
```bash
# 按钮部署
# 或使用 CLI
netlify deploy

# 本地开发
netlify dev
```

#### Cloudflare Workers
```bash
# 按钮部署
# 或使用 CLI
wrangler deploy

# 本地开发
wrangler dev
```

#### 本地部署

```bash
# Node.js
npm install
npm run start

# Deno
deno --allow-env --allow-net deno.mjs

# Bun
bun bun.mjs
```

#### 开发模式

```bash
# Node.js
npm install --include=dev
npm run dev

# Deno
deno --watch --allow-env --allow-net deno.mjs

# Bun
bun --watch bun.mjs
```

## 10. 使用指南

### 10.1 API 基础 URL

部署后，API 基础 URL 格式为：
```
https://your-deployment-url.com/v1
```

### 10.2 环境变量设置

对于命令行工具，可能需要设置环境变量：
```bash
OPENAI_BASE_URL="https://your-deployment-url.com/v1"
# 或
OPENAI_API_BASE="https://your-deployment-url.com/v1"
```

### 10.3 API 密钥

使用 Google Gemini API 密钥作为 API 密钥，在请求头中传递：
```
Authorization: Bearer YOUR_GEMINI_API_KEY
```

## 11. 代码示例

### 11.1 聊天完成请求

```javascript
const response = await fetch('https://your-deployment-url.com/v1/chat/completions', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer YOUR_GEMINI_API_KEY'
  },
  body: JSON.stringify({
    model: 'gemini-2.0-flash',
    messages: [
      { role: 'user', content: 'Hello, how are you?' }
    ]
  })
});

const data = await response.json();
console.log(data.choices[0].message.content);
```

### 11.2 嵌入请求

```javascript
const response = await fetch('https://your-deployment-url.com/v1/embeddings', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer YOUR_GEMINI_API_KEY'
  },
  body: JSON.stringify({
    model: 'text-embedding-004',
    input: 'Hello, world!'
  })
});

const data = await response.json();
console.log(data.data[0].embedding);
```

### 11.3 模型列表请求

```javascript
const response = await fetch('https://your-deployment-url.com/v1/models', {
  headers: {
    'Authorization': 'Bearer YOUR_GEMINI_API_KEY'
  }
});

const data = await response.json();
console.log(data.data);
```

## 12. 限制与注意事项

### 12.1 API 限制

- 受限于 Google Gemini API 的限制
- 不同部署平台有不同的限制（详见各平台文档）

### 12.2 未实现的功能

- `completions` 端点
- `logit_bias`、`logprobs`、`top_logprobs` 参数
- `parallel_tool_calls` 参数（Gemini 始终启用）
- `annotations` 消息属性

### 12.3 注意事项

- 需要 Google Gemini API 密钥
- 即使在不支持的地区，也可以使用 VPN 获取 API 密钥
- 部署后在浏览器中访问会显示 404 Not Found，这是正常的，API 不是为直接浏览器访问设计的

## 13. 故障排除

### 13.1 常见错误

| 错误信息 | 可能原因 | 解决方案 |
|---------|---------|---------|
| 400 Bad Request | 请求格式错误 | 检查请求参数是否正确 |
| 401 Unauthorized | API 密钥无效 | 检查 API 密钥是否正确 |
| 404 Not Found | 端点不存在 | 检查 URL 是否正确 |
| 500 Internal Server Error | 服务器内部错误 | 检查日志获取详细信息 |

### 13.2 调试技巧

- 检查部署平台的日志
- 确保 API 密钥正确
- 验证请求格式是否符合 OpenAI API 规范
- 检查网络连接是否正常

## 14. 总结

OpenAI-Gemini 项目提供了一个便捷的方式，让那些只支持 OpenAI API 的工具能够免费使用 Google Gemini API。通过提供 OpenAI 兼容的接口，该项目大大扩展了 Gemini API 的应用范围，同时也为用户节省了成本。

该项目的设计灵活，支持多种部署方式，适应不同的运行环境需求。核心实现简洁明了，通过请求和响应的格式转换，实现了两个 API 之间的无缝桥接。

随着 Gemini API 的不断发展，该项目也可以相应地进行更新，以支持新的功能和模型，为用户提供更好的体验。