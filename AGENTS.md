# PjDoc - AI 開発ガイドライン (`AGENTS.md`)

本ドキュメントは、AI エージェントが本リポジトリ (`PjDoc`) 内で開発・保守・コードレビュー・ドキュメント作成を行う際に遵守すべき原則およびコンテキストを定義する最高優先度のルールファイルです。

---

## 📌 プロジェクト概要
- **名称**: `PjDoc` (Repository Document Viewer)
- **目的**: ローカルリポジトリ内の Markdown ドキュメント構造を視覚化し、検索・閲覧・リアルタイムプレビューを提供する軽量 Web ツール。
- **技術スタック**:
  - **バックエンド**: Go 1.22+ (`net/http`, `embed`)
  - **フロントエンド**: HTML5, Vanilla CSS, JavaScript (ES6+), Marked.js, Highlight.js, KaTeX, Mermaid.js, PlantUML.js (Kroki API)
  - **ツールチェーン**: [mise](https://mise.jdx.dev/) (`.mise.toml`) にて開発環境のバージョンを管理
  - **アーキテクチャ**: Vertical Slice Architecture (VSA / Feature-First)

---

## 🏗️ 開発原則・アーキテクチャ規約 (VSA)

1. **Vertical Slice Architecture (機能単位の垂直分割)**
   - 全ての新機能は `internal/features/<feature_name>/` 配下に独立したスライスとして作成してください。
   - スライス間での直接的な `import` や依存は原則として禁止します。必要な共有機能は `internal/shared/` に最小限で配置してください。
   - ハンドラー、ビジネスロジック、リクエスト/レスポンス型、および単体テスト (`*_test.go`) は同じスライスディレクトリ内に同居 (Colocation) させてください。

2. **Web アセットの管理**
   - フロントエンドコードは `web/` および埋め込み用ディレクトリ `internal/shared/web/assets/` で管理されています。
   - フロントエンドの変更時は、両ディレクトリのアセット整合性を維持してください。

3. **テストと検証**
   - コード変更後は必ず `./scripts/test_coverage.sh` または `go test -v ./...` を実行し、既存テストが全件パスすることを確認してください。
   - 例外の黙殺や単体テストの安易な削除・無効化は固く禁止します。

---

## 📚 共通開発ガイドライン

コーディング原則・ハルシネーション対策・コードレビュー基準・サブエージェント運用およびペルソナ適用などの共通ルールは、グローバルエージェント設定（`~/.gemini/config/`）に準拠します。本ファイルでは `PjDoc` 固有のプロジェクト概要および開発規約のみを管理します。
