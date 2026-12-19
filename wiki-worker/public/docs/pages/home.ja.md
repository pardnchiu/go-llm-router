<p align="center">
<strong>ONE AGENT INTERFACE FOR EVERY LLM PROVIDER</strong>
</p>

<p align="center">
<a href="https://pkg.go.dev/github.com/pardnchiu/go-llm-router"><img src="https://img.shields.io/badge/GO-REFERENCE-blue?include_prereleases&style=for-the-badge" alt="Go Reference"></a>
<a href="https://github.com/pardnchiu/go-llm-router/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/go-llm-router?include_prereleases&style=for-the-badge" alt="Release"></a>
<a href="https://github.com/pardnchiu/go-llm-router/blob/master/LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/go-llm-router?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

***

> Claude Code、OpenRouter、Gemini など 16 のプロバイダーと任意の OpenAI 互換エンドポイントを 1 つの LLM API で扱える Go 製 LLM ライブラリ

> `Agenvoy` [2741d4a](https://github.com/agenvoy/Agenvoy/commit/2741d4a3be70c5bfac1bba9e1d5d54a65db15acd) から独立したパッケージとして切り出されました
>
> **v0.28.17 以降**、Agenvoy の LLM プロバイダーはこのパッケージ `go-llm-router` に統一・置き換えられています。

## 目次

- [機能](#機能)
- [アーキテクチャ](#アーキテクチャ)
- [ライセンス](#ライセンス)
- [作者](#作者)

## 機能

> `go get github.com/pardnchiu/go-llm-router`

- **統一された Agent インターフェース** — 16 のプロバイダーが同じ `Send` / `SendStream` 契約を共有するため、呼び出し側でベンダーごとのアダプターを書く必要がありません。
- **文字列ルーティングファクトリー** — `provider@model` という名前から Agent を解決します。未知のプレフィックスは OpenAI 互換エンドポイントへフォールバックし、名前付きインスタンスになります。
- **推論レベルの正規化** — `none` から `max` までの 6 段階を Claude の thinking、Gemini の budget、OpenAI の effort に対応付け、各モデルの範囲内に収めます。
- **使用量フィールドの吸収** — `prompt_tokens` / `input_tokens` とあらゆるキャッシュ系フィールドを、単一の Input / Output / Cache 形式にまとめます。
- **リクエスト単位の上書き** — temperature のプリセットと CLI プロバイダー向けのツールスキーマ事前読み込みは `context` に載るため、1 つの Agent であらゆる形のリクエストに対応できます。
- **マルチモーダルと OAuth の拡張** — Copilot / Codex / Grok の OAuth フローを内蔵し、ローカルでログイン済みのバイナリを介して動く Claude Code と Antigravity CLI のプロバイダー、さらに画像生成・音声認識（speech-to-text）・音声合成（text-to-speech）の Agent を備えています。
- **Grok のライブ X 検索** — 関数ツールを含む Grok リクエストには xAI のサーバー側 `x_search` も付与されるため、モデルは回答前に最新の X の投稿、ユーザー、スレッドを読み取れます。
- **型付きの判定** — テキストに対して yes/no、選択式、スコアの質問を投げ、1 つの `DecisionAgent` を通じて TypeSafe または OpenRouter から確率で重み付けされた回答を得られます。

## アーキテクチャ

```mermaid
graph TB
    App[Caller] --> Router[router.New]
    Router --> Agent[llmrouter.Agent]
    Agent --> KeyBased[Key-based providers]
    Agent --> OAuthBased[OAuth providers]
    Agent --> CLIBased[Local CLI providers<br/>claude-code / agy]
    Agent --> Compat[OpenAI-compatible endpoints]
    OAuthBased --> OAuth[core/oauth/login token store]
    Agent --> Stream[Stream event normalization]
    Agent --> Usage[Usage normalization]
    Agent --> Media[Image / audio agents]
    App --> DecisionRouter[router.NewDecision]
    DecisionRouter --> Decision[llmrouter.DecisionAgent]
    Decision --> DecisionProviders[TypeSafe / OpenRouter]
```

## ライセンス

このプロジェクトは [MIT LICENSE](https://github.com/pardnchiu/go-llm-router/blob/master/LICENSE) のもとで公開されています。

## 作者

アイデアがあれば気軽に [issue を作成](https://github.com/pardnchiu/go-llm-router/issues/new)してください。

<a href="https://github.com/pardnchiu/go-llm-router/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/go-llm-router&cache_bust=2026-12-16" alt="go-llm-router contributors" />
</a>

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
