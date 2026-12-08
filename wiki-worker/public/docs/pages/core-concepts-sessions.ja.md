# セッションキャッシュキー

context に付けたセッション ID が、プロバイダーごとのプロンプトキャッシュキーやセッションアフィニティヘッダーになる仕組みを説明します。

## セッションの付与

```go
ctx = llmrouter.WithSessionID(ctx, conversationID)
out, code, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`WithSessionID` は ID の前後の空白を取り除き、空の場合は context をそのまま返すため、未設定の ID を渡しても安全です。`SessionID(ctx)` はその値を読み出し、context が nil の場合は `""` を返します。

## 導出されるキー

アダプターが元の ID をそのまま送ることはありません。`SessionUUID(ctx)` は ID を SHA-256 でハッシュし、先頭 128 ビットを UUID 形式の文字列（バージョンニブル `8`、バリアントニブル `a`）に整形します。そのため同じ会話はどのリクエストでも同じキーに対応し、呼び出し側の識別子がプロセスの外に出ることはありません。

## プロバイダーごとの対応

| プロバイダー | キーの送り先 | 適用範囲 |
|---|---|---|
| `openai` | ボディの `prompt_cache_key` | Chat Completions と Responses、`Send` と `SendStream` |
| `codex` | ヘッダー `session_id` とボディの `prompt_cache_key` | `Send` と `SendStream` |
| `xai`, `grok` | ボディの `prompt_cache_key`（`core/grok` が生成） | `Send` と `SendStream` |
| `cloudflare` | ヘッダー `x-session-affinity` | `Send`（ストリーミングは非対応） |
| `claude-code` | 送信しない。会話ごとの常駐 CLI プロセスの選択に使う | `Send`（[Claude Code CLI](/ja/core-concepts-claude-code) を参照） |
| `agy` | 送信しない。会話ごとの常駐 CLI プロセスの選択に使う | `Send`（[Antigravity CLI](/ja/core-concepts-agy) を参照） |
| その他のプロバイダー | 無視 | — |

## キャッシュ TTL

```go
ctx = llmrouter.WithCacheTTL(ctx, "1h")
```

`WithCacheTTL` も同じ方法でプロンプトキャッシュの TTL を付与します。値の前後の空白を取り除き、空の場合は context をそのまま返します。`CacheTTL(ctx)` で読み出せます。これを読むのは `claude-code` だけです。`1h` を指定すると CLI の 1 時間プロンプトキャッシュが有効になり、`StateDir` があればセッションを永続化します。それ以外の値では 5 分のデフォルトが使われます。`agy` はこの値を無視し、`StateDir` が設定されていれば常に永続化します。

## 関連ページ

- [使用量の正規化](/ja/core-concepts-usage): キャッシュヒットは `CacheRead` に表れます
- [ヘルパー関数](/ja/api-reference-helpers#セッション): 関数のシグネチャ
