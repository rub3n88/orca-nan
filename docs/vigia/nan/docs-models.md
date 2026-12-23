# Model specs and limits.

Check each model's context window, input formats, features and limits.

Community models. All are accessed via the same OpenAI-compatible API
with the same `base URL`. The chat models are paid from one pool of credits:
see [Choose your model](/docs/choose-a-model#what-the-billing-column-means).

To run your own Hugging Face model with a separate GPU balance, see [Dedicated GPU](/docs/dedicated-gpu).

### glm5.3 - 753B MoE

\~753B parameter MoE model, focused on coding and long-horizon agentic tasks. 1M token context. Text only: text in, text out, with no image, audio, video or file input; a request carrying one answers 400, earlier turns of the conversation included, so start a new session or switch to a model that takes images. Tool calling and reasoning (emits a reasoning trace). Paid from your credits, and one of the larger models: it costs more per token than the flash models, so it uses credits faster.

**text generation & chat · agentic coding**

- Type: MoE (\~753B total)
- Quantization: NVFP4
- Attention: Sparse attention
- Context: 1M tokens
- Input modalities: text
- Output modalities: text
- Billing: credits · larger model

**capabilities**

- Tool calling (function calling)
- Reasoning control (`reasoning_effort`: `minimal` to `max`; always reasons, `none` is applied as `minimal`) · [details](#controlling-reasoning)
- Coding and long-horizon agentic tasks
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### deepseek-v4-flash - 305B MoE

305B parameter MoE model. Since 2026-12-14 it serves DeepSeek V4.1 Flash 1214, the release with much stronger agentic coding and parallel tool calls; same model id. It takes images as input. 1M token context. Tool calling and reasoning. Paid from your credits. Structured output: response_format json_object is supported (on api.nan.builders, on deepseek-v4-flash, the prompt must contain the word JSON, otherwise it is rejected with a 400 (the GLM models accept json_object without it)). json_schema is accepted on /chat/completions requests without tools, streamed or not: the answer is checked against your schema and, when it does not match, usually re-served by a provider that enforces it; an answer that could not be checked, or a miss the re-serve could not replace in time, is returned as is (validate it if your code depends on it). Every other json_schema request is rejected with a 400 before the model is called, on BOTH api.nan.builders and api.helmcode.com: with tools, on /responses, with a schema over 16 KB, not a valid JSON Schema, or one the gateway will not validate (a $ref outside the schema, $dynamicRef or $anchor, a nested $id, or too large once its $refs are inlined). (`api.nan.builders` reduces `n` to 1 and answers a single response; `api.helmcode.com` rejects `n` above 1 with a 400.) Streamed requests are served too, on both hosts: the stream is buffered, the complete answer is checked against your schema and then re-emitted as SSE. We refuse instead of deriving to another provider: a request the gateway cannot honour is a client bug, and a paid fallback would hide it from you. json_object guarantees syntactically valid JSON only, not its shape: describe the schema in the prompt. For schema-constrained output in those other requests, use qwen3.6 or gemma4, where json_schema with strict constrains fields, types and required keys; or, on this model, force one function tool whose parameters is your schema (see Examples). Your output budget is used exactly as sent (above 393216, its maximum, it is lowered to 393216), with reasoning on or off (max_tokens and max_completion_tokens on /chat/completions, max_output_tokens on /responses). Reasoning tokens count inside that budget: with reasoning on, a small budget can be spent entirely on reasoning. On /chat/completions the answer then comes back with an empty content and finish_reason "length" (the reasoning is in reasoning_content, and usage.completion_tokens_details.reasoning_tokens equals completion_tokens; non-streamed calls also carry the response header x-nan-truncated-in-reasoning: true); on /responses the status is incomplete, with only a reasoning output item. Dense prompts can reason past 16k tokens. The reliable fix is reasoning off (reasoning_effort "none" on /chat/completions, reasoning.effort "none" on /responses); a lower effort is a hint on this model, not a cap. Or give a generous budget and stream the answer.

**text generation, chat & vision**

- Type: MoE (305B total)
- Quantization: FP8
- Context: 1M tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits

**capabilities**

- Tool calling
- Reasoning control (`reasoning_effort`: `none` turns it off · `minimal` to `max`) · [details](#controlling-reasoning)
- Vision (image input)
- JSON mode (`json_object`; on api.nan.builders the prompt must mention JSON) · `json_schema` on chat without tools (on api.nan.builders the other cases, e.g. with tools or on /responses: 400)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### glm5.3-flash - 320B-18B

320B parameter MoE model (18B active), natively multimodal, with tool calling and reasoning. 1M token context. Paid from your credits, at a fraction of the credits per token of glm5.3. MIT license.

**multimodal text generation & chat**

- Type: MoE (320B total · 18B active)
- Quantization: FP8
- Context: 1M tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits
- License: MIT

**capabilities**

- Tool calling (function calling)
- Reasoning control (`reasoning_effort`: `minimal` to `max`; always reasons, `none` is applied as `minimal`) · [details](#controlling-reasoning)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### qwen3.8-flash - 125B-6B

125B parameter MoE model (6B active), multimodal with vision, tool calling and reasoning on by default. 1M token context (1,048,576 tokens). Paid from your credits.

**text generation, chat & vision**

- Type: MoE (125B total · 6B active)
- Context: 1M tokens
- Max answer: 131K tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits
- License: qwen-community-1.0

**capabilities**

- Tool calling (XML format)
- Reasoning on by default (`reasoning_effort`: `none` turns it off · `minimal` to `max`) · [details](#controlling-reasoning)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### mimo-v2.6-flash - omnimodal

The newest Xiaomi MiMo, natively omnimodal with vision and audio input. 1M token context. Tool calling and reasoning. Paid from your credits.

**omnimodal — text, vision & audio**

- Context: 1M tokens
- Input modalities: text · image · audio
- Output modalities: text
- Billing: credits

**capabilities**

- Tool calling (function calling)
- Reasoning control (`reasoning_effort`: `none` turns it off · `low` to `max`; reasoning counts inside `max_tokens`) · [details](#controlling-reasoning)
- Vision (image input)
- Audio (audio input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### hy4-flash - flash

Hy4 Flash: Tencent's fast Hunyuan 4 model. Vision (image input). 1M token context. Tool calling and reasoning. Paid from your credits, at the same price per token as deepseek-v4-flash.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 64K tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits

**capabilities**

- Tool calling (function calling)
- Reasons by default, with no default level applied. `max_tokens` bounds reasoning plus answer, so a small one (a few hundred tokens) can return empty `content`. To turn reasoning off send `reasoning_effort`: `none`; the model ignores `enable_thinking` on its own · [details](#controlling-reasoning)
- Structured output (`json_object` and `json_schema`)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### kimi-k3.1-pro - larger model

Kimi K3.1 Pro: Moonshot AI's frontier reasoning model, for agents and coding. Vision (image input). 1M token context. Paid from your credits like every other chat model, and one of the larger models: it costs more per token than the flash models, so it uses credits faster.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 1M tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model

**capabilities**

- Tool calling (function calling)
- Reasoning model
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### qwen3.8-max - larger model

Qwen3.8 Max: the largest Qwen 3.8 model, for hard reasoning and agents. Vision (image input). 1M token context. Paid from your credits like every other chat model, and one of the larger models: it costs more per token than the flash models, so it uses credits faster.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 131K tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model

**capabilities**

- Tool calling (function calling)
- Reasoning model (`reasoning_effort`: `none` turns it off; `max_tokens` bounds only the answer, `max_completion_tokens` caps the total) · [details](#controlling-reasoning)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### qwen4-max - larger model

Qwen4 Max: Alibaba's Qwen 4 flagship model, for hard reasoning, agents and coding. Vision (image input). 1M token context. Paid from your credits like every other chat model, and one of the larger models: it costs more per token than the flash models, so it uses credits faster.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 131K tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model

**capabilities**

- Tool calling (function calling)
- Reasoning model (`reasoning_effort`: `none` turns it off · `minimal` to `max`; `max_tokens` bounds reasoning plus answer) · [details](#controlling-reasoning)
- Structured output: `json_schema`, and `json_object` when the prompt mentions JSON (without the word, a 400)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### deepseek-v4-pro - larger model

DeepSeek V4-Pro (0813 version): DeepSeek's large reasoning and coding model, served as its 0813 release. 1M token context. Paid from your credits like every other chat model, and one of the larger models: it costs more per token than the flash models, so it uses credits faster.

**text generation & chat · reasoning**

- Context: 1M tokens
- Max answer: 393K tokens
- Input modalities: text
- Output modalities: text
- Billing: credits · larger model

**capabilities**

- Tool calling (function calling)
- Reasoning model
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### hy4 - larger model

Hy4: Tencent's Hunyuan 4 model, for agents and long documents, and the lowest-priced of the larger models. Vision (image input). 1M token context. Paid from your credits like every other chat model, and one of the larger models: it costs more per token than the flash models, so it uses credits faster.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 64K tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model

**capabilities**

- Tool calling (function calling)
- Reasons by default; if you send no `reasoning_effort` (nor an alias) we apply `low`, and your own value always wins. A small `max_tokens` (around 2K) can still return empty `content` on code tasks: use at least 4K, or set `reasoning_effort` yourself
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### glm5.4 - external · larger model

GLM 5.4 (full): the newest open-weights GLM, the successor of glm5.3, for coding agents and long-horizon tasks. Served by an external provider, with zero data retention. Vision (image input). 1M token context (1,048,576 tokens), answers up to 131,072 tokens. It always reasons: reasoning cannot be turned off. Paid from your credits, and one of the larger models: 80.5 credits per 1M input tokens, 14.95 per 1M cached input, 253 per 1M output.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 131,072 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model
- Data retention: external provider · ZDR

**capabilities**

- Tool calling (function calling)
- Always reasons (`reasoning_effort`: `low`, `high`, `max`; `none` and `minimal` are applied as `low`, `medium` as `high`, `xhigh` as `max`) · [details](#controlling-reasoning)
- Structured output (`json_object` and `json_schema`)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### gpt-6.1-terra - external · larger model

GPT 6.1 Terra: the lightest of OpenAI's GPT 6.1 models, for agents and coding. Served by an external provider, with zero data retention. Vision (image input). 1M token context (1,050,000 tokens), answers up to 128,000 tokens. Paid from your credits, and one of the larger models: 125 credits per 1M input tokens, 6.25 per 1M cached input, 625 per 1M output. A prompt over 272,000 tokens bills the whole request at the long-prompt rate: 250 / 12.5 / 1,250.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 128,000 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model
- Data retention: external provider · ZDR

**capabilities**

- Function and custom tools. On `/v1/chat/completions` only with `reasoning_effort`: `none`; with reasoning on, call tools on `/v1/responses`. Provider-hosted tools answer 400 · [details](#closed-models-gpt-and-claude)
- Reasoning control (`reasoning_effort`: `none` turns it off · `low` to `xhigh`; `minimal` is applied as `low`, `max` as `xhigh`) · [details](#controlling-reasoning)
- Structured output: `json_schema`, and `json_object` when the prompt mentions JSON (without the word, a 400)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### gpt-6.1-sol - external · larger model

GPT 6.1 Sol: OpenAI's GPT 6.1 for hard reasoning, agents and coding. Served by an external provider, with zero data retention. Vision (image input). 1M token context (1,050,000 tokens), answers up to 128,000 tokens. Reasoning cannot be turned off. Paid from your credits, and one of the larger models: 250 credits per 1M input tokens, 12.5 per 1M cached input, 1,250 per 1M output. A prompt over 272,000 tokens bills the whole request at the long-prompt rate: 500 / 25 / 1,875.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 128,000 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model
- Data retention: external provider · ZDR

**capabilities**

- Function and custom tools, on `/v1/responses` only: on `/v1/chat/completions` a request with function tools answers 400. Provider-hosted tools answer 400 · [details](#closed-models-gpt-and-claude)
- Always reasons (`reasoning_effort`: `low` to `xhigh`; `none` and `minimal` are applied as `low`, `max` as `xhigh`) · [details](#controlling-reasoning)
- Structured output: `json_schema`, and `json_object` when the prompt mentions JSON (without the word, a 400)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### gpt-6-astra - external · larger model

GPT 6 Astra: OpenAI's largest GPT 6 model, for the hardest reasoning tasks. It draws the most credits per token of any model on NaN. Served by an external provider, with zero data retention. Vision (image input). 1M token context (1,050,000 tokens), answers up to 128,000 tokens. Reasoning cannot be turned off. Paid from your credits: 1,250 credits per 1M input tokens, 125 per 1M cached input, 6,250 per 1M output. A prompt over 272,000 tokens bills the whole request at the long-prompt rate: 2,500 / 250 / 9,375.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 128,000 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model
- Data retention: external provider · ZDR

**capabilities**

- Function and custom tools, on `/v1/responses` only: on `/v1/chat/completions` a request with function tools answers 400. Provider-hosted tools answer 400 · [details](#closed-models-gpt-and-claude)
- Always reasons (`reasoning_effort`: `low` to `xhigh`; `none` and `minimal` are applied as `low`, `max` as `xhigh`) · [details](#controlling-reasoning)
- Structured output: `json_schema`, and `json_object` when the prompt mentions JSON (without the word, a 400)
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### claude-haiku-5-5 - external

Claude Haiku 5.5: Anthropic's fast Claude model. Served by an external provider, with zero data retention. Vision (image input). 1M token context, answers up to 128,000 tokens. Paid from your credits, at the lowest rates of the Claude models: 12.5 credits per 1M input tokens, 1.25 per 1M cache reads, 62.5 per 1M output, 15.625 per 1M written to the 5-minute cache (25 for the 1-hour cache). A prompt over 100,000 tokens (cached and cache-write tokens included) bills the whole request at 5x those rates: 62.5 / 6.25 / 312.5, cache writes 78.125 (125 for 1 hour).

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 128,000 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits
- Data retention: external provider · ZDR

**capabilities**

- On `/v1/chat/completions` and on `/v1/messages` (Anthropic Messages API, for Claude Code and the Anthropic SDKs); `/v1/responses` refuses these models · [details](#anthropic-messages-api-v1messages)
- Prompt caching with `cache_control` content blocks (5-minute default, or `ttl` `1h`)
- Tool calling with your own (client-side) tools. Server tools (`web_fetch`, `code_execution`, MCP and the like) answer 400
- Reasoning control (`reasoning_effort`: `none` turns it off · `low`, `medium`, `high`, `max`; `minimal` is applied as `low`, `xhigh` as `max`) · [details](#controlling-reasoning)
- Structured output: `json_schema`. `json_object` is not enforced: the answer can come back as prose
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### claude-sonnet-5-5 - external · larger model

Claude Sonnet 5.5: Anthropic's Claude model for agents and coding. Served by an external provider, with zero data retention. Vision (image input). 1M token context, answers up to 128,000 tokens. Paid from your credits, and one of the larger models: 250 credits per 1M input tokens, 12.5 per 1M cache reads, 1,250 per 1M output, 312.5 per 1M written to the 5-minute cache (500 for the 1-hour cache). No long-prompt rate.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 128,000 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model
- Data retention: external provider · ZDR

**capabilities**

- On `/v1/chat/completions` and on `/v1/messages` (Anthropic Messages API, for Claude Code and the Anthropic SDKs); `/v1/responses` refuses these models · [details](#anthropic-messages-api-v1messages)
- Prompt caching with `cache_control` content blocks (5-minute default, or `ttl` `1h`)
- Tool calling with your own (client-side) tools. Server tools (`web_fetch`, `code_execution`, MCP and the like) answer 400
- Reasoning control (`reasoning_effort`: `none` turns it off · `low`, `medium`, `high`, `max`; `minimal` is applied as `low`, `xhigh` as `max`) · [details](#controlling-reasoning)
- Structured output: `json_schema`. `json_object` is not enforced: the answer can come back as prose
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### claude-opus-5-5 - external · larger model

Claude Opus 5.5: Anthropic's most capable Claude model. Served by an external provider, with zero data retention. Vision (image input). 1M token context, answers up to 128,000 tokens. Paid from your credits, and one of the larger models: 500 credits per 1M input tokens, 25 per 1M cache reads, 2,500 per 1M output, 625 per 1M written to the 5-minute cache (1,000 for the 1-hour cache). No long-prompt rate.

**text generation, chat & vision · reasoning**

- Context: 1M tokens
- Max answer: 128,000 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: credits · larger model
- Data retention: external provider · ZDR

**capabilities**

- On `/v1/chat/completions` and on `/v1/messages` (Anthropic Messages API, for Claude Code and the Anthropic SDKs); `/v1/responses` refuses these models · [details](#anthropic-messages-api-v1messages)
- Prompt caching with `cache_control` content blocks (5-minute default, or `ttl` `1h`)
- Tool calling with your own (client-side) tools. Server tools (`web_fetch`, `code_execution`, MCP and the like) answer 400
- Reasoning control (`reasoning_effort`: `none` turns it off · `low`, `medium`, `high`, `max`; `minimal` is applied as `low`, `xhigh` as `max`) · [details](#controlling-reasoning)
- Structured output: `json_schema`. `json_object` is not enforced: the answer can come back as prose
- Vision (image input)
- 1M token context
- Streaming generation (SSE)
- Price per 1M tokens at [cloud.nan.builders/tokens](https://cloud.nan.builders/tokens)

### qwen4-35b-a3b - 35B-A3B

Qwen4 35B A3B: the Qwen 4 small MoE, 35B parameters with 3B active per token. Vision (image input), tool calling and reasoning. 262K token context. Included in your membership like gemma4: with a subscription it does not draw from your pool, only the per-minute limits apply. On an account with credit packs only (no subscription) it draws credits at its price: 3.45 credits per 1M input tokens, 0.17 per 1M cached input, 20.7 per 1M output.

**text generation, chat & vision · reasoning**

- Type: MoE (35B total · 3B active)
- Context: 262K tokens
- Max answer: 65,536 tokens
- Input modalities: text · image
- Output modalities: text
- Billing: no counter · credits on packs only

**capabilities**

- Tool calling (function calling)
- Reasons by default (`reasoning_effort`: `none` turns it off) · [details](#controlling-reasoning)
- Structured output: `json_schema`, and `json_object` when the prompt mentions JSON (always include the word: without it, this model does not serve the request and another one answers it)
- Vision (image input)
- 262K token context
- Streaming generation (SSE)

### gemma4 - 26B-A4B

26B parameter MoE model (4B active), multimodal with vision. Tool calling and reasoning.

**text generation & chat**

- Type: MoE (26B total · 4B active)
- Quantization: FP8
- Context: 262K tokens
- Sampling: temp=0.6, top_p=0.95
- Reasoning: reasoning_config={}

**capabilities**

- Tool calling (XML format)
- Reasoning control (`reasoning_effort`: `none` or `minimal` turns it off · `low` to `max`) · [details](#controlling-reasoning)
- Multimodal (vision / images)
- Streaming generation (SSE)

### qwen3.6 - 35B-A3B

The previous generation. 35B parameter MoE, multimodal, with tool calling and reasoning. It still answers so that configurations naming it keep working, but deepseek-v4-flash is what to start from today.

**text generation & chat**

- Type: MoE (35B total)
- Active per token: 3B
- Quantization: FP8
- Context: 262K tokens
- Speculative decoding: MTP → \~2x throughput
- Sampling: temp=0.6, top_p=0.95
- Reasoning: reasoning_config={}

**capabilities**

- Tool calling (XML format)
- Reasoning control (`reasoning_effort`: `none` or `minimal` turns it off · `low` to `max`) · [details](#controlling-reasoning)
- Multimodal (vision / images)
- Streaming generation (SSE)

### qwen3-embedding - 8B

Vector embedding model. MMTEB score 70.58 — top-tier open models. Supports 100+ languages including Spanish and code.

**vector embeddings**

- Dimension: 4096
- Precision: BF16 (GPU)
- Max input: 32K tokens

**use cases**

- Cross-lingual similarity (ES↔EN: 0.915)
- Semantic search
- Text classification
- RAG / retrieval augmentation

### rerank - Qwen3-Reranker-8B

8B parameter reranking model (BF16). Reorders a list of documents by relevance to a query. Completes the RAG stack alongside qwen3-embedding: first retrieve top-K via embeddings, then rerank for precision. Supports 100+ languages including Spanish, code retrieval, and cross-lingual. Top-tier on MTEB reranking benchmarks.

**semantic reranking**

- Parameters: 8B
- Precision: BF16
- Endpoints: /v1/rerank · /v2/rerank
- Languages: 100+

**use cases**

- Reranking in RAG pipelines (embedding → rerank → LLM)
- Cross-lingual search (ES↔EN, etc.)
- Code retrieval
- Query-document relevance scoring

### kokoro - v1.0

82M parameter TTS with 67 voice packs. Sub-second latency on GPU.

**text-to-speech**

- Latency: < 1s
- Parameters: 82M

**available voices**

- af_heart — English (female)
- ef_dora — Spanish (female)
- em_alex — Spanish (male)
- 67 voice packs total ([see full list](https://huggingface.co/hexgrad/Kokoro-82M/blob/main/VOICES.md))

### whisper - large-v3

GPU STT with faster-whisper-large-v3 (Speaches, fp16 on CUDA). 99+ languages.

**speech-to-text**

- Size: \~4.3 GB (GPU VRAM, fp16)
- WER ES: \~3.2%
- Timeout: 180 s

**capabilities**

- Audio-to-text transcription
- 99+ languages
- Automatic language detection
- OpenAI-compatible API

### known limitations

**File size limit — 25 MB**

Maximum size per request. Compressed formats (OGG/Opus, MP3) make better use of this limit than uncompressed WAV.

**Request timeout — 180 s**

Transcription runs on GPU, much faster than realtime. Even so, very long audios can exceed the 180 s proxy limit — split long files into segments to avoid it.

**Recommended formats**

`OGG/Opus` and `MP3` — smaller files, same transcription quality. A 60-minute audio in OGG/Opus at 48 kbps takes \~20 MB vs \~550 MB in WAV.

### flux-2-klein

FLUX diffusion model for text-to-image and image-to-image. Compatible with OpenAI's Images API (/v1/images/generations and /v1/images/edits). Requires inference-tier membership.

**image generation**

- Type: Diffusion (FLUX)
- Modalities: text→image · image→image
- Resolution: 256–1536 px (multiples of 16)
- Images / request: 1–4 (n)
- Monthly quota: 100 requests / member

**capabilities**

- Text-to-image (`/v1/images/generations`)
- Image-to-image with up to 4 references (`/v1/images/edits`)
- Output as temporary URL (R2, \~60 min) or base64
- Reproducibility via `seed` and `guidance` control

### qwen-image-2.1

Qwen image model for text-to-image with strong prompt adherence and clean text rendering inside the image. Compatible with OpenAI's Images API (/v1/images/generations). Requires inference-tier membership.

**image generation**

- Type: Diffusion (Qwen-Image)
- Modalities: text→image
- Resolution: 512–1280 px (multiples of 16)
- Images / request: 1–4 (n)
- Monthly quota: 100 requests / member (shared with flux-2-klein)

**capabilities**

- Text-to-image (`/v1/images/generations`)
- Output as temporary URL (R2, \~60 min) or base64
- Reproducibility via `seed` (0–2147483647)

## Closed models: GPT and Claude.

`gpt-6.1-terra`, `gpt-6.1-sol`, `gpt-6-astra`, `claude-haiku-5-5`,
`claude-sonnet-5-5` and `claude-opus-5-5` are closed models. They are called
like every other model, with the same key and the same base URL, and are paid
from your credits. Four things to know about them.

**They run on an external provider, with zero data retention.** Like `glm5.4`,
these six are served by an external provider rather than on the cluster, under
an agreement with zero data retention: your prompts and responses are not
kept.

**Endpoints and tools.** Only tools you define and run yourself are accepted:
function tools and custom tools, on the GPT models and on the Claude models. Tools hosted by the provider (code interpreter,
file search, MCP, computer use, image generation and the like on GPT;
`web_fetch`, `code_execution`, MCP and the like on Claude) are
refused with a `400`.

| Model                                                        | `/v1/chat/completions`                                                                                                                                                                    | `/v1/responses`                    | `/v1/messages` |
| ------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------- | -------------- |
| `gpt-6.1-terra`                                              | Yes. Without `reasoning_effort` it reasons by default, so send `"none"` to use tools on `/v1/chat/completions`; otherwise use `/v1/responses` (tools with reasoning on answer `400` here) | Yes, tools with reasoning included | No (`400`)     |
| `gpt-6.1-sol` · `gpt-6-astra`                                | Yes, without function tools (with them, a `400`)                                                                                                                                          | Yes, use it for tools              | No (`400`)     |
| `claude-haiku-5-5` · `claude-sonnet-5-5` · `claude-opus-5-5` | Yes, tools included                                                                                                                                                                       | No, refused                        | Yes, see below |

### Anthropic Messages API (`/v1/messages`).

The three Claude models also answer on `POST https://api.nan.builders/v1/messages`,
in Anthropic's own format, so the Anthropic SDKs and
[Claude Code](/docs/claude-code) can point at NaN directly. Same key, same
credits, same rates as on `/v1/chat/completions`.

- **Auth.** Your NaN key as `x-api-key`, or as `Authorization: Bearer`. Send
  the `anthropic-version` header (`2023-06-01`), as the SDKs do.
- **What works.** Plain and streamed requests, prompt caching with
  `cache_control` (5-minute default, or `"ttl": "1h"`; 1-hour writes are billed
  at the 1-hour rate, 2x the base input), extended thinking, and client-side
  tools: your own custom tools and Anthropic's client tools (`bash`,
  `text_editor`, `memory`).
- **Claude only.** Any other model on `/v1/messages` answers `400`: call it on
  `/v1/chat/completions` or `/v1/responses`.
- **Not available.** `/v1/messages/count_tokens` and message batches. Server
  tools that run on the provider (web fetch, code execution, MCP connectors,
  tool search) answer `400`. Server-side compaction edits in
  `context_management` are dropped; only the `clear_tool_uses_20250919` and
  `clear_thinking_20251015` context edits are kept.
- **`metadata.user_id`** is forwarded to the provider: never put personal data
  in it (an email, a name). Use an opaque id, or leave it out.

```bash
curl https://api.nan.builders/v1/messages \
  -H "x-api-key: $NAN_API_KEY" \
  -H "anthropic-version: 2023-06-01" \
  -H "content-type: application/json" \
  -d '{
    "model": "claude-sonnet-5-5",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "Say hello."}]
  }'
```

With the Anthropic SDK the base URL has no `/v1`; the SDK adds it:

```python
# pip install anthropic
import os
from anthropic import Anthropic

client = Anthropic(api_key=os.environ["NAN_API_KEY"], base_url="https://api.nan.builders")
msg = client.messages.create(
    model="claude-sonnet-5-5",
    max_tokens=1024,
    messages=[{"role": "user", "content": "Say hello."}],
)
print(msg.content[0].text)
```

**Long prompts cost more on four of them.** On the GPT models, a prompt over
272,000 tokens bills the whole request, output included, at the long-prompt
rate: 2x the base rates on `gpt-6.1-terra`; 2x input and cached input and 1.5x
output on `gpt-6.1-sol` and `gpt-6-astra`. On `claude-haiku-5-5` a prompt over
100,000 tokens (cached and cache-write tokens count) bills the whole request at
5x. `claude-sonnet-5-5` and `claude-opus-5-5` have no long-prompt rate. Every
rate, in credits per 1M tokens, is on each model card above.

**Prompt caching on Claude is explicit.** Mark the reusable part of the prompt
with a `cache_control` content block on `/v1/chat/completions`. Writing to the
cache is billed at its own rate (5-minute cache by default; `"ttl": "1h"`
costs 2x the base input rate), and the next request that reuses it reads the
cache at the cache-read rate. The GPT models cache repeated prefixes on their
own.

```bash
curl https://api.nan.builders/v1/chat/completions \
  -H "Authorization: Bearer $NAN_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-haiku-5-5",
    "messages": [
      {"role": "system", "content": [
        {"type": "text", "text": "<long, reusable instructions or documents>",
         "cache_control": {"type": "ephemeral"}}
      ]},
      {"role": "user", "content": "Summarize section 3."}
    ]
  }'
```

## Controlling reasoning.

Every chat model above reasons before it answers. The models added in
November (`kimi-k3.1-pro`, `qwen3.8-max`, `deepseek-v4-pro`, `hy4`, `qwen4-max`,
`hy4-flash`) and the one added in December (`qwen4-35b-a3b`) are not in the table below yet: they take `reasoning_effort` like any other model, but how
each level behaves on them is not part of this contract. The reasoning arrives
separately from the answer: in `message.reasoning_content` on Chat Completions,
as a `reasoning` output item on Responses. One parameter controls it, the same
on every model:

| API                                       | Parameter                    |
| ----------------------------------------- | ---------------------------- |
| Chat Completions (`/v1/chat/completions`) | `reasoning_effort`           |
| Responses (`/v1/responses`)               | `reasoning: {"effort": ...}` |

The values, from no reasoning to the deepest: `none`, `minimal`, `low`,
`medium`, `high`, `xhigh`, `max`.

**`qwen3.8-max`** reasons before answering, and `max_tokens` only bounds the visible answer:
the reasoning comes on top of it. To cap the total (reasoning plus answer, and so the cost)
use `max_completion_tokens`; a small value can be spent entirely on reasoning, leaving an empty answer.
To turn reasoning off, send `reasoning_effort: "none"`.
A reasoning budget (`thinking_budget` or `thinking_token_budget`) is not honoured on this model.

**`qwen4-max`** reasons before answering too, but unlike `qwen3.8-max` its `max_tokens` bounds
the total, reasoning plus answer, up to 131,000. A small value can be spent entirely on reasoning,
leaving an empty answer. Without a budget an open-ended answer can run for many minutes, so set one.
To turn reasoning off, send `reasoning_effort: "none"`.

**`hy4-flash`** reasons by default, and `max_tokens` bounds reasoning plus answer, up to 64,000:
a small value (a few hundred tokens) can come back with an empty answer, all reasoning.
To turn reasoning off, send `reasoning_effort: "none"`; the model ignores `enable_thinking` on its own.

**`qwen4-35b-a3b`** reasons by default, and the reasoning arrives in `reasoning_content` like on the
other models. To turn reasoning off, send `reasoning_effort: "none"` (or `enable_thinking: false`).
The answer is capped at 65,536 tokens, reasoning included. Without streaming, a generation over about 35K tokens
runs past the 120-second limit, so for long outputs [stream them](#long-outputs-stream-them).

**To turn reasoning off, send `none`.** That is the whole switch. It works on
every model except the GLM models, `gpt-6.1-sol` and `gpt-6-astra`, which cannot stop reasoning (see the table).

Code written for another provider keeps working: we also accept
`thinking: {"type": "disabled"}`, `reasoning: {"enabled": false}`,
`enable_thinking: false` and `chat_template_kwargs: {"enable_thinking": false}`,
at the top level of the body or inside `extra_body`. Each one means exactly
`none`. If a request carries both a value and one of these, the value wins.
These aliases are not mapped on `kimi-k3.1-pro` and `deepseek-v4-pro`: on those
two, use `reasoning_effort`. On `hy4` they are mapped, and a request that names
no level at all gets `low`. On `hy4-flash` they are mapped too, with no default
level: it reasons unless you turn it off. On `qwen4-max` they work as well, and
`reasoning_effort: "none"` turns reasoning off.

| Model                                                        | Off switch (`none`)                                                                                      | The other values                                                                                                                                                                                                                                   |
| ------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `deepseek-v4-flash`                                          | Off. No reasoning tokens.                                                                                | Reasoning is on by default, at `high`. `low`, `high` and `max` set the effort, and every value from `minimal` to `max` is accepted. They are hints the model follows, not hard caps.                                                               |
| `qwen3.8-flash`                                              | Off. No reasoning tokens.                                                                                | Reasoning is on by default; `minimal` to `max` steer its depth (hints, not caps).                                                                                                                                                                  |
| `mimo-v2.6-flash`                                            | Off. No reasoning tokens.                                                                                | `low`, `medium`, `high`, `max`. `minimal` is applied as `low` and `xhigh` as `max`.                                                                                                                                                                |
| `qwen3.6` · `gemma4`                                         | Off. `minimal` turns it off too.                                                                         | On Chat Completions they cap the reasoning phase: `low` 2,048, `medium` 8,192, `high` 16,384, `xhigh` and `max` 32,768 tokens. On Responses only on and off apply: any value but `none` or `minimal` reasons with the default 16,384-token budget. |
| `glm5.3` · `glm5.3-flash`                                    | Not possible: GLM always reasons. `none` is applied as `minimal`, its shortest reasoning (a few tokens). | `minimal` to `max`; higher values reason longer before answering.                                                                                                                                                                                  |
| `glm5.4`                                                     | Not possible: it always reasons. `none` and `minimal` are applied as `low`, its shortest reasoning.      | `low`, `high`, `max`. `medium` is applied as `high` and `xhigh` as `max`.                                                                                                                                                                          |
| `gpt-6.1-terra`                                              | Off. No reasoning tokens.                                                                                | `low`, `medium`, `high`, `xhigh`. `minimal` is applied as `low` and `max` as `xhigh`.                                                                                                                                                              |
| `gpt-6.1-sol` · `gpt-6-astra`                                | Not possible: they always reason. `none` and `minimal` are applied as `low`.                             | `low`, `medium`, `high`, `xhigh`. `max` is applied as `xhigh`.                                                                                                                                                                                     |
| `claude-haiku-5-5` · `claude-sonnet-5-5` · `claude-opus-5-5` | Off. No reasoning tokens.                                                                                | `low`, `medium`, `high`, `max`. `minimal` is applied as `low` and `xhigh` as `max`. With no value they reason adaptively, as much as the task needs.                                                                                               |

With no parameter every model reasons (`qwen3.6` and `gemma4` with a
16,384-token budget). Reasoning costs latency. Use only the values listed here.
Any other value is passed through unchanged and is not part of this contract: depending
on the model it is rejected with a `400` or ignored.

Your output budget (`max_tokens` or `max_completion_tokens` on Chat Completions,
`max_output_tokens` on Responses) is used exactly as you send it on every model,
except above the model's maximum on these models, where it is lowered to that maximum: 131072 on `glm5.3-flash` and `glm5.4`, 393216 on `deepseek-v4-flash`, 65536 on `qwen4-35b-a3b`, 128000 on the GPT and Claude models.
Reasoning tokens are spent from that same budget. One exception: on `qwen3.8-flash`, `max_tokens` only bounds the visible answer,
and the reasoning comes on top of it. To cap the total (reasoning plus answer, and so the cost) use `max_completion_tokens`;
a small value can be spent entirely on reasoning, leaving an empty answer.
To cap the reasoning exactly, use `thinking_budget` (see [Capping reasoning with a token budget](#capping-reasoning-with-a-token-budget)).
The same holds for `max_output_tokens` on Responses.

**Empty answer with `finish_reason: "length"`?** With reasoning on, a small
budget can run out before the answer starts. On Chat Completions you get an empty `content` with
`finish_reason: "length"`, the reasoning in `message.reasoning_content`, and
`usage.completion_tokens_details.reasoning_tokens` equal to `completion_tokens`;
only the three together mean the budget ran out while reasoning, and a non-streamed call also carries the response header `x-nan-truncated-in-reasoning: true`.
On Responses the response has `status: "incomplete"` with `incomplete_details.reason: "max_output_tokens"`, only a `reasoning` output item and no message text, and `usage.output_tokens_details.reasoning_tokens` equals `output_tokens`.
On `deepseek-v4-flash` a dense prompt can reason past 16k tokens. If you only
need the answer, the reliable fix is to turn reasoning off: `reasoning_effort: "none"` on Chat Completions, `reasoning: {"effort": "none"}` on Responses (GLM cannot turn it off; `minimal` is its shortest).
With reasoning off the answer can still stop at the budget, with text, so the budget must fit the answer.
A lower effort usually reasons less, but on `deepseek-v4-flash` and `qwen3.8-flash` it is a hint, not a cap; only `qwen3.6` and `gemma4` cap it, on Chat Completions. For a hard cap on `qwen3.6`, `gemma4` and `qwen3.8-flash`, see [Capping reasoning with a token budget](#capping-reasoning-with-a-token-budget).
If you want the reasoning, give a generous budget and
[stream the answer](#long-outputs-stream-them).

```bash
curl https://api.nan.builders/v1/chat/completions \
  -H "Authorization: Bearer $NAN_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "deepseek-v4-flash",
    "reasoning_effort": "none",
    "messages": [{"role": "user", "content": "Write a one-line summary of the CAP theorem."}]
  }'
```

On Helmcode, use `https://api.helmcode.com/v1` as the base URL; everything else is identical.

With the OpenAI SDK, on Chat Completions and on Responses:

```python
# pip install openai
import os
from openai import OpenAI

client = OpenAI(
    api_key=os.environ["NAN_API_KEY"],
    base_url="https://api.nan.builders/v1",  # Helmcode: https://api.helmcode.com/v1
)

chat = client.chat.completions.create(
    model="deepseek-v4-flash",
    reasoning_effort="none",
    messages=[{"role": "user", "content": "Write a one-line summary of the CAP theorem."}],
)
print(chat.choices[0].message.content)

resp = client.responses.create(
    model="deepseek-v4-flash",
    reasoning={"effort": "none"},
    input="Write a one-line summary of the CAP theorem.",
)
print(resp.output_text)
```

If your version of the Python SDK does not know the parameter yet (it raises `TypeError: ... unexpected keyword argument`), send it through `extra_body`; it reaches the API exactly the same:

```python
chat = client.chat.completions.create(
    model="deepseek-v4-flash",
    extra_body={"reasoning_effort": "none"},
    messages=[{"role": "user", "content": "Write a one-line summary of the CAP theorem."}],
)
```

In Node, with the same names as the HTTP API:

```javascript
// npm install openai
import OpenAI from 'openai';

const client = new OpenAI({
  apiKey: process.env.NAN_API_KEY,
  baseURL: 'https://api.nan.builders/v1', // Helmcode: https://api.helmcode.com/v1
});

const chat = await client.chat.completions.create({
  model: 'deepseek-v4-flash',
  reasoning_effort: 'none',
  messages: [{ role: 'user', content: 'Write a one-line summary of the CAP theorem.' }],
});
console.log(chat.choices[0].message.content);

const resp = await client.responses.create({
  model: 'deepseek-v4-flash',
  reasoning: { effort: 'none' },
  input: 'Write a one-line summary of the CAP theorem.',
});
console.log(resp.output_text);
```

TypeScript: if your SDK version types the parameter as a union that lacks a value you send (for example `max`), add `// @ts-expect-error` on the line above it, or cast the params object. The API accepts every value in the table.

```typescript
const chat = await client.chat.completions.create({
  model: 'deepseek-v4-flash',
  reasoning_effort: 'max' as any, // older SDK types do not list 'max'
  messages: [{ role: 'user', content: 'Write a one-line summary of the CAP theorem.' }],
});
```

### Capping reasoning with a token budget.

On `qwen3.6`, `gemma4` and `qwen3.8-flash` you can also cap the reasoning
phase at a number of tokens, on Chat Completions. Send
`thinking_token_budget` or `thinking_budget`: they are two names for the same
parameter, so use whichever your code already sends. Each model
receives the name it reads. Put it at the top level of the body or inside
`extra_body`.

- An integer from `1` to `32768` caps reasoning at that many tokens. It is a
  hard cap: the model stops reasoning there and writes its answer.
- `0` turns reasoning off, like `reasoning_effort: "none"`.
- On NaN, a larger value (or one that is not an integer) is lowered to `32768`.

Send either a budget or `reasoning_effort`, not both: combined, the result
differs by model. On the other models a budget is not part of this contract
(depending on the model it is rejected with a `400` or ignored); use
`reasoning_effort` there. On Responses the budget is not guaranteed to apply;
use `reasoning: {"effort": ...}` there.

```bash
curl https://api.nan.builders/v1/chat/completions \
  -H "Authorization: Bearer $NAN_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen3.8-flash",
    "thinking_budget": 2048,
    "messages": [{"role": "user", "content": "How many primes are there below 200?"}]
  }'
```

With the OpenAI SDK it goes through `extra_body`:

```python
chat = client.chat.completions.create(
    model="qwen3.8-flash",
    extra_body={"thinking_budget": 2048},
    messages=[{"role": "user", "content": "How many primes are there below 200?"}],
)
```

## Long outputs: stream them.

A request without `stream: true` returns nothing until the whole answer is ready, and it has to be ready within **120 seconds**. Past that, the connection is closed with a `524` (or an error a few seconds earlier), whatever the model. At `deepseek-v4-flash` speeds that is roughly 10,000 to 15,000 output tokens; slower models, and reasoning models that think before they answer, fit less.

If you ask for long outputs (a large `max_tokens`, long code files, agents that write whole documents), use `stream: true`. A stream has no total time limit while it keeps producing: tokens reach you as they are generated, however long the answer runs. The one exception is a turn that produces only reasoning for a long time, see the [reasoning-only stream limit](#reasoning-only-stream-limit) below. Every chat model supports streaming on both endpoints (`/v1/chat/completions` and `/v1/responses`), except the Claude models, which are served on `/v1/chat/completions` and on `/v1/messages` (streamed too), not on `/v1/responses`.

A stream carries no token counts unless you ask for them: add `stream_options: {"include_usage": true}` to a `/v1/chat/completions` request and the last chunk before `[DONE]` carries `usage` for the whole turn (prompt, completion and reasoning tokens). Without it the frames carry the answer only, and a client that needs to budget its credits has to count tokens itself. `/v1/responses` reports usage in its terminal event, no flag needed.

## Reasoning-only stream limit.

Reasoning-heavy prompts can keep a model thinking for a long time before it writes anything. When a streaming turn has produced only reasoning — no `content`, no tool calls — for **420 seconds**, the platform closes the turn instead of letting it run into a dead end. A turn that is demonstrably thinking — it has already produced more than 45,000 reasoning characters — gets until **600 seconds**. The reasoning-character budget also scales with the size of your prompt: roughly 150,000 characters of headroom plus half the prompt's size in characters, capped at 300,000. When the platform closes the turn you receive `finish_reason: "length"` on an empty delta, followed by a usage chunk.

That usage chunk is an estimate of what the attempt consumed up to the cut
(prompt and reasoning tokens), marked `"estimated": true, "billed": false`
(turns closed this way are not charged to your credits), and carries a
`nan_truncation` marker so clients can tell this closure apart from a real
context-length cut. Request it with `stream_options: {"include_usage": true}`.

Two things worth knowing:

- The limit does not cap your output. The first visible token of content or
  any tool call disarms it for the rest of the turn: answers that write as
  they go are never cut, however long they run.
- If a turn closes this way, the model was still planning when it hit the
  ceiling. Lower `reasoning_effort` where the model supports it (table
  above), or restructure the prompt so the model starts writing early.

The limit exists to bound a known failure mode of thinking models: they occasionally plan without converging for 10–25 minutes and burn their whole output budget with zero visible output. The bounds sit above the reasoning traces of healthy converging turns in our production traffic, and only tighten when a stream is stuck.

**rate limits per API key**

- Requests / min: 60 rpm
- Concurrent requests: per model — see the per-model limits below

**concurrent requests per model**

- glm5.3: 7 (base plan) · 10 (premium plan)
- glm5.3-flash: 7 (base plan) · 10 (premium plan)
- deepseek-v4-flash: 7 (base plan) · 10 (premium plan)
- qwen3.8-flash: 7 (base plan) · 10 (premium plan)
- mimo-v2.6-flash: 5
- qwen3.6: 5
- qwen4-35b-a3b: 5
- gemma4: 5

Audio, embedding and rerank endpoints have no concurrency limit.

**glm5.3 · limits**

- Context window: 1M tokens
- Concurrent requests: 7 (base plan) · 10 (premium plan)
- Tokens per minute: 11.5M tpm

**tokens / min per model**

- glm5.3: 11.5M tpm
- glm5.3-flash: 11.5M tpm
- deepseek-v4-flash: 6.29M tpm
- qwen3.8-flash: 6.29M tpm
- kimi-k3.1-pro: 6.29M tpm
- deepseek-v4-pro: 6.29M tpm
- qwen3.8-max: 6M tpm
- hy4: 6M tpm
- qwen4-max: 6M tpm
- hy4-flash: 6M tpm
- glm5.4: 6.29M tpm
- gpt-6.1-terra: 6.3M tpm
- gpt-6.1-sol: 6.3M tpm
- gpt-6-astra: 6.3M tpm
- claude-haiku-5-5: 6M tpm
- claude-sonnet-5-5: 6M tpm
- claude-opus-5-5: 6M tpm
- mimo-v2.6-flash: 4.2M tpm
- qwen3.6: 3.14M tpm
- qwen4-35b-a3b: 3.14M tpm
- gemma4: 1.04M tpm

**requests / min per model**

- rerank: 1000 rpm