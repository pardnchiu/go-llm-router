# 画像生成

画像モデルの選び方と、共通の `ImageOptions` を使って `GenerateImage` を呼び出す方法を説明します。

## 画像モデルの選択

画像モデルと音声モデルは agent のモデルそのもので、チャットモデルとまったく同じように選びます。例：`openai@gpt-image-2`、`gemini@gemini-3.1-flash-image`、`xai@grok-imagine-image-2.0`、`openrouter@google/gemini-2.5-flash-image`。唯一の例外は `codex` です。ChatGPT のバックエンドはチャットモデル自体で画像を生成するため、別途選ぶ画像モデルはありません。

## 生成

```go
imageAgent, ok := agent.(llmrouter.ImageAgent)
if !ok {
	return fmt.Errorf("%s cannot generate images", agent.Name())
}
result, err := imageAgent.GenerateImage(ctx, prompt, llmrouter.ImageOptions{AspectRatio: "16:9", Size: "1k"})
```

## オプションの対応付け

`ImageOptions` は共通の形式で、各アダプターがそれぞれのリクエストパラメーターに対応付けます。サポートされないオプションはエラーにせず破棄します。`Size` の扱いはプロバイダーごとに異なります。`openai` は `Size` を**短辺**としてピクセルに変換するため、`16:9` + `1k` は `1824x1024` になります。`gemini` と `openrouter` は大文字（`1K`）で送ります。`xai` と `grok` は `1k` または `2k` を送り、`4k` は `2k` に丸めます。`gemini` は `Quality` を破棄し、`codex` は `AspectRatio`、`Size`、`Quality` を無視します。

## 関連ページ

- [画像の型](/ja/api-reference-images): プロバイダーごとのエンドポイントと結果の形式
- [モデルフィルター](/ja/core-concepts-model-filters): `ImageOnly` による画像モデルの一覧取得
