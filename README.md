# TDD Bootcamp

Go言語でTDD（テスト駆動開発）を学ぶためのプロジェクトです。

## セットアップ

```bash
# リポジトリをクローン
git clone https://github.com/euryopa/tdd-bootcamp.git
cd tdd-bootcamp

# 依存関係の確認
go mod tidy
```

## コマンド

```bash
make test           # テスト実行
make test-v         # 詳細出力付きテスト
make test-coverage  # カバレッジレポート生成
make fmt            # コードフォーマット
make clean          # 生成ファイル削除
```

## TDDサイクル

1. **Red** - 失敗するテストを書く
2. **Green** - テストが通る最小限のコードを書く
3. **Refactor** - コードを整理する

## テストの書き方

```go
// example_test.go
package example

import "testing"

func TestAdd(t *testing.T) {
    got := Add(1, 2)
    want := 3
    if got != want {
        t.Errorf("Add(1, 2) = %d, want %d", got, want)
    }
}
```

## ディレクトリ構成例

```
tdd-bootcamp/
├── go.mod
├── Makefile
├── README.md
└── pkg/
    └── calculator/
        ├── calculator.go
        └── calculator_test.go
```
