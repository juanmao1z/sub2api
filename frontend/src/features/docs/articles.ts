export interface DocsArticleSection {
  id: string
  title: string
  paragraphs?: string[]
  bullets?: string[]
  code?: Array<{ language: string; code: string; label?: string }>
  table?: {
    columns: string[]
    rows: string[][]
  }
}

export interface DocsArticle {
  id: string
  category: string
  title: string
  description: string
  sections: DocsArticleSection[]
  metadataOnly?: boolean
}

export function buildArticles(origin: string, isZh: boolean) {
  const base = origin.replace(/\/+$/, '')
  const text = (zh: string, en: string) => isZh ? zh : en
  const article = (
    id: string,
    category: string,
    titleZh: string,
    titleEn: string,
    descriptionZh: string,
    descriptionEn: string,
    sections: DocsArticleSection[],
    metadataOnly = false
  ): DocsArticle => ({
    id,
    category,
    title: text(titleZh, titleEn),
    description: text(descriptionZh, descriptionEn),
    sections,
    ...(metadataOnly ? { metadataOnly: true } : {})
  })

  return [
    article('quick-start', 'start', '首次调用 API', 'Your first API request', '使用本站创建的 API 密钥，选择可用模型，沿用熟悉的 SDK 或直接发送 HTTP 请求。', 'Use a key from this site, select an available model and send a request with your SDK or an HTTP client.', [
      {
        id: 'connection',
        title: text('连接配置', 'Connection settings'),
        paragraphs: [text('OpenAI 兼容 SDK 通常以 /v1 结尾。直接调用时请填写完整端点，避免重复添加 /v1。', 'OpenAI-compatible SDKs usually expect a URL ending in /v1. For direct calls use the full endpoint and include /v1 only once.')],
        table: {
          columns: [text('协议', 'Protocol'), 'Base URL'],
          rows: [['OpenAI', `${base}/v1`], ['Anthropic', base], ['Gemini', `${base}/v1beta`]]
        }
      },
      {
        id: 'before-you-start',
        title: text('开始前准备', 'Before you start'),
        paragraphs: [text('在控制台创建 API 密钥，将其保存到本机环境变量 API_KEY。查询模型列表后，用返回的完整模型 ID 替换下方的 YOUR_MODEL_ID。', 'Create an API key in the console and store it in the local API_KEY environment variable. List the models, then replace YOUR_MODEL_ID below with an ID from the response.')],
        code: [{ language: 'bash', code: `curl ${base}/v1/models -H "Authorization: Bearer $API_KEY"` }]
      },
      {
        id: 'first-request',
        title: text('发送第一条消息', 'Send your first message'),
        paragraphs: [text('Chat Completions 使用 OpenAI 兼容的 JSON 请求格式。', 'Chat Completions accepts an OpenAI-compatible JSON request.')],
        code: [{ language: 'bash', code: `curl ${base}/v1/chat/completions \\\n  -H "Authorization: Bearer $API_KEY" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"YOUR_MODEL_ID","messages":[{"role":"user","content":"Hello"}]}'` }]
      },
      {
        id: 'read-response',
        title: text('检查响应', 'Check the response'),
        paragraphs: [text('文本通常位于 choices[0].message.content。可用模型以 GET /v1/models 的实际响应为准。', 'Text is usually in choices[0].message.content. Use the live GET /v1/models response as the source of available model IDs.')]
      }
    ]),
    article('authentication', 'start', '身份验证', 'Authentication', '使用 API 密钥访问受支持的网关接口。', 'Authenticate requests to supported gateway endpoints.', [
      {
        id: 'bearer',
        title: text('Bearer 密钥', 'Bearer key'),
        paragraphs: [text('OpenAI 兼容接口使用 Authorization 请求头。不要将真实密钥提交到代码仓库或公开日志。', 'OpenAI-compatible endpoints use the Authorization header. Do not commit real keys or expose them in public logs.')],
        code: [{ language: 'http', code: 'Authorization: Bearer $API_KEY' }]
      },
      {
        id: 'anthropic-auth',
        title: text('Anthropic Messages 鉴权', 'Anthropic Messages authentication'),
        paragraphs: [text('原生 Messages 接口使用 x-api-key，并需发送 anthropic-version。该入口仍受分组与模型权限约束。', 'The native Messages endpoint uses x-api-key and requires anthropic-version. Group and model permissions still apply.')],
        code: [{ language: 'http', code: 'x-api-key: $API_KEY\nanthropic-version: 2023-06-01' }]
      }
    ]),
    article('models', 'start', '模型与分组', 'Models and groups', '模型可用性由实际模型列表及分组权限共同决定。', 'Model availability depends on the returned model list and group permissions.', [
      {
        id: 'list-models',
        title: text('查询模型列表', 'List models'),
        paragraphs: [text('通过网关读取当前密钥可见的模型。查询结果比静态示例更准确。', 'Query the gateway for models visible to the current key. The response is more accurate than a static example.')],
        code: [{ language: 'bash', code: `curl ${base}/v1/models \\\n  -H "Authorization: Bearer $API_KEY"` }],
        table: {
          columns: [text('字段', 'Field'), text('说明', 'Description')],
          rows: [[text('id', 'id'), text('可用于请求的模型标识，以响应内容为准。', 'Model identifier for requests; use the value returned by the API.')], [text('object', 'object'), text('响应对象类型。', 'Response object type.')]]
        }
      }
    ]),
    article('streaming', 'guides', '流式响应', 'Streaming responses', '通过 SSE 流读取增量文本，并按终态判断请求结果。', 'Read incremental output over SSE and check the terminal event for request status.', [
      {
        id: 'enable-streaming',
        title: text('启用流式输出', 'Enable streaming'),
        paragraphs: [text('在 Chat Completions 请求中设置 stream 为 true，并持续读取 data 帧。', 'Set stream to true in a Chat Completions request and read data frames until completion.')],
        code: [{ language: 'json', code: '{\n  "model": "YOUR_MODEL_ID",\n  "messages": [{ "role": "user", "content": "Hello" }],\n  "stream": true\n}' }]
      },
      {
        id: 'terminal-events',
        title: text('处理结束状态', 'Handle terminal events'),
        paragraphs: [text('遇到错误帧时应将请求标记为失败；断流不应被误判为正常完成。', 'Treat error frames as failures. A disconnected stream should not be mistaken for successful completion.')]
      }
    ]),
    article('tools', 'guides', '工具调用', 'Tool calls', '在兼容的聊天请求中声明函数工具，并由客户端处理工具结果。', 'Declare function tools in compatible chat requests and handle tool results in your client.', [
      {
        id: 'function-tools',
        title: text('声明函数工具', 'Declare a function tool'),
        paragraphs: [text('工具调用由模型返回；应用程序负责执行函数并将结果继续提交给模型。', 'The model returns tool calls. Your application executes the function and sends the result back to the model.')],
        code: [{ language: 'json', code: '{\n  "type": "function",\n  "function": {\n    "name": "lookup_order",\n    "description": "Look up an order",\n    "parameters": { "type": "object", "properties": { "order_id": { "type": "string" } } }\n  }\n}' }]
      }
    ]),
    article('image-generation', 'media', '图片生成与编辑', 'Image generation and editing', '使用支持图片能力的分组调用图片生成或编辑接口。', 'Use an image-capable group to call image generation or editing endpoints.', [
      {
        id: 'image-overview',
        title: text('接口概览', 'Endpoints'),
        paragraphs: [text('图片接口按分组平台能力转发；可用模型、尺寸及编辑能力取决于当前配置。', 'Image requests are routed according to group platform capabilities. Available models, sizes, and edit features depend on your configuration.')],
        table: {
          columns: [text('操作', 'Operation'), text('路径', 'Path')],
          rows: [[text('生成', 'Generate'), 'POST /v1/images/generations'], [text('编辑', 'Edit'), 'POST /v1/images/edits'], [text('查询异步任务', 'Get async task'), 'GET /v1/images/tasks/:task_id']]
        }
      },
      {
        id: 'image-generation',
        title: text('生成图片', 'Generate an image'),
        code: [{ language: 'json', code: '{\n  "model": "YOUR_IMAGE_MODEL",\n  "prompt": "A simple landscape illustration",\n  "size": "1024x1024",\n  "n": 1\n}' }]
      }
    ]),
    article('video-generation', 'media', '视频生成', 'Video generation', '提交视频任务后，使用任务标识查询状态或读取内容。', 'Submit a video task, then use its request ID to check status or retrieve content.', [
      {
        id: 'video-overview',
        title: text('接口概览', 'Endpoints'),
        paragraphs: [text('视频能力受平台与分组限制。创建、状态查询和内容读取均使用网关支持的路径。', 'Video support depends on the platform and group. Creation, status checks, and content retrieval use gateway-supported routes.')],
        table: {
          columns: [text('操作', 'Operation'), text('路径', 'Path')],
          rows: [[text('创建任务', 'Create task'), 'POST /v1/videos'], [text('查询任务', 'Get task'), 'GET /v1/videos/:request_id'], [text('读取内容', 'Get content'), 'GET /v1/videos/:request_id/content']]
        }
      },
      {
        id: 'video-create',
        title: text('创建视频任务', 'Create a video task'),
        code: [{ language: 'json', code: '{\n  "model": "YOUR_VIDEO_MODEL",\n  "prompt": "A short scene of clouds passing over a mountain"\n}' }]
      }
    ]),
    article('agent-setup', 'integrations', '客户端与 Agent 配置指南', 'Client and agent setup guide', '配置编程 Agent 或手机聊天 App，查看 CC Switch 和 magpie 接入方法。', 'Connect coding agents and mobile chat apps, or explore CC Switch and magpie setup.', [], true),
    article('codex', 'integrations', 'Codex 接入', 'Connect Codex', '在 Codex 中配置兼容 API 地址和密钥。', 'Configure a compatible API base URL and key in Codex.', [
      {
        id: 'codex-settings',
        title: text('配置项', 'Configuration'),
        paragraphs: [text('将服务地址设置为本站 API 地址，并在本地安全存储密钥。具体配置入口以当前 Codex 客户端版本为准。', 'Set the service URL to this site’s API base and store the key securely on your device. The exact configuration UI depends on your Codex client version.')],
        table: {
          columns: [text('配置', 'Setting'), text('值', 'Value')],
          rows: [[text('API 地址', 'API base URL'), `${base}/v1`], [text('密钥', 'API key'), '$API_KEY'], [text('模型', 'Model'), 'YOUR_MODEL_ID']]
        }
      },
      {
        id: 'codex-tools',
        title: text('连接检查', 'Verify the connection'),
        paragraphs: [text('先使用 GET /v1/models 检查密钥和分组可见模型，再执行客户端请求。', 'Use GET /v1/models to check the key and group-visible models before making a client request.')],
        code: [{ language: 'bash', code: `curl ${base}/v1/models -H "Authorization: Bearer $API_KEY"` }]
      }
    ]),
    article('claude-code', 'integrations', 'Claude Code 接入', 'Connect Claude Code', '将 Claude Code 配置为使用 Anthropic Messages 兼容入口。', 'Configure Claude Code to use the Anthropic Messages-compatible endpoint.', [
      {
        id: 'claude-environment',
        title: text('环境变量', 'Environment variables'),
        paragraphs: [text('将 API 地址和密钥保存在本机私有环境变量中，不要把密钥写入项目文件。', 'Store the API base URL and key in private local environment variables; do not put the key in project files.')],
        code: [{ language: 'bash', code: `export ANTHROPIC_BASE_URL="${base}"\nexport ANTHROPIC_API_KEY="$API_KEY"` }]
      },
      {
        id: 'claude-cache',
        title: text('验证连接', 'Verify the connection'),
        paragraphs: [text('确认当前分组允许 Anthropic Messages 协议，并从模型列表中选择可用模型。', 'Confirm that your group allows the Anthropic Messages protocol and choose a model available in the model list.')],
        code: [{ language: 'bash', code: `curl ${base}/v1/messages \\\n  -H "x-api-key: $API_KEY" \\\n  -H "anthropic-version: 2023-06-01" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"YOUR_MODEL_ID","max_tokens":128,"messages":[{"role":"user","content":"Hello"}]}'` }]
      }
    ]),
    article('manage-keys', 'account', '管理 API 密钥', 'Manage API keys', '在控制台创建、更新或轮换调用密钥。', 'Create, update, or rotate access keys in the console.', [
      {
        id: 'console-create',
        title: text('创建密钥', 'Create a key'),
        bullets: [text('进入控制台的 API 密钥管理页。', 'Open API key management in the console.'), text('选择可用分组并设置所需限制。', 'Choose an available group and configure the required limits.'), text('创建后立即复制并妥善保存；页面不会展示真实密钥示例。', 'Copy and securely store the key when it is created; this guide does not display real key values.')]
      },
      {
        id: 'console-update',
        title: text('轮换与失效', 'Rotate and revoke'),
        paragraphs: [text('轮换时先更新客户端的安全存储，再撤销旧密钥。若密钥意外暴露，应立即撤销。', 'When rotating, update secure client storage before revoking the old key. Revoke a key immediately if it is exposed.')]
      }
    ]),
    article('key-self-service', 'account', '密钥自助信息', 'Key self-service information', '通过密钥查询自身状态、分组、额度和用量信息。', 'Use an API key to retrieve its status, groups, limits, and usage information.', [
      {
        id: 'key-info-overview',
        title: text('请求概览', 'Request overview'),
        paragraphs: [text('密钥自助接口用于读取当前密钥关联的信息。请勿将响应中的敏感信息公开分享。', 'The key self-service API returns information associated with the current key. Do not share sensitive response data publicly.')],
        code: [{ language: 'bash', code: `curl ${base}/v1/sub2api/billing \\\n  -H "Authorization: Bearer $API_KEY"` }]
      }
    ]),
    article('chat-completions', 'reference', 'Chat Completions', 'Chat Completions', '兼容聊天补全接口的请求参数与响应结构。', 'Request parameters and response structure for the compatible chat completions endpoint.', [
      {
        id: 'chat-request',
        title: text('请求参数', 'Request parameters'),
        table: {
          columns: [text('参数', 'Parameter'), text('类型', 'Type'), text('说明', 'Description')],
          rows: [['model', 'string', text('可用模型标识。', 'Available model identifier.')], ['messages', 'array', text('角色与内容组成的消息列表。', 'List of role/content messages.')], ['stream', 'boolean', text('是否以 SSE 返回增量结果。', 'Whether to return incremental results over SSE.')]]
        },
        code: [{ language: 'http', code: 'POST /v1/chat/completions' }, { language: 'json', code: '{\n  "model": "YOUR_MODEL_ID",\n  "messages": [{ "role": "user", "content": "Hello" }]\n}' }]
      },
      {
        id: 'chat-result',
        title: text('响应字段', 'Response fields'),
        table: {
          columns: [text('字段', 'Field'), text('说明', 'Description')],
          rows: [['choices', text('候选输出列表。', 'List of generated choices.')], ['choices[0].message.content', text('第一条候选消息的文本内容。', 'Text content of the first candidate message.')], ['usage', text('上游报告的用量信息（如果返回）。', 'Provider-reported usage, when returned.')]]
        }
      }
    ]),
    article('responses', 'reference', 'Responses API', 'Responses API', '使用网关支持的 Responses 接口提交请求。', 'Submit requests through the gateway-supported Responses endpoint.', [
      {
        id: 'responses-request',
        title: text('创建响应', 'Create a response'),
        code: [{ language: 'http', code: 'POST /v1/responses' }, { language: 'json', code: '{\n  "model": "YOUR_MODEL_ID",\n  "input": "Hello"\n}' }]
      },
      {
        id: 'responses-result',
        title: text('处理结果', 'Read the result'),
        paragraphs: [text('检查响应中的状态与输出内容；发生错误时应保留网关返回的错误信息用于排查。', 'Check the response status and output. Preserve gateway error details when troubleshooting failures.')]
      }
    ]),
    article('messages', 'reference', 'Anthropic Messages', 'Anthropic Messages', '通过原生 Anthropic Messages 入口发送消息。', 'Send messages through the native Anthropic Messages endpoint.', [
      {
        id: 'messages-request',
        title: text('请求格式', 'Request format'),
        code: [{ language: 'http', code: 'POST /v1/messages' }, { language: 'json', code: '{\n  "model": "YOUR_MODEL_ID",\n  "max_tokens": 256,\n  "messages": [{ "role": "user", "content": "Hello" }]\n}' }],
        table: {
          columns: [text('请求头', 'Header'), text('用途', 'Purpose')],
          rows: [['x-api-key', text('API 密钥。', 'API key.')], ['anthropic-version', text('Anthropic API 版本标识。', 'Anthropic API version identifier.')]]
        }
      },
      {
        id: 'messages-result',
        title: text('响应内容', 'Response content'),
        paragraphs: [text('响应文本位于 content 内容块中；应同时处理错误响应与正常结果。', 'Text is returned in content blocks. Handle error responses as well as successful results.')]
      }
    ])
  ]
}

export type DocsArticleData = ReturnType<typeof buildArticles>[number]
