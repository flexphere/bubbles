# bubbles — Claude 作業ルール

bubbletea 用の vim ライクなコンポーネント集（module `github.com/flexphere/bubbles`）。
`textarea`（multi-line）/ `textinput`（single-line）/ `keycaps`（打鍵オーバーレイ）/ `modeline`（モード表示）を提供。
バッファ非依存の編集コアは `internal/vim`（stdlib のみ）に集約。
vim 文法（モーション/オペレータ/カウント/モード/text object）は [keyvind](https://github.com/flexphere/keyvind)
＋ `teakit` アダプタが解決する。役割分担は「keyvind がパーサ、各コンポーネントがエディタ＋描画」。

## Quality Rules（コミット前に必須）

1. **`make all` が green であること**（fmt-check + vet + lint + test）。落ちたまま commit しない。
   - `lint` はローカルに golangci-lint **v2** が無ければスキップされる。CI（golangci-lint-action v2.12.2）が必ず enforce する。
2. **変更には必ずテストを伴う**。新しいキーバインド・分岐・バグ修正には対応するテストを追加する
   （統合テストは `feed(m, "...")` でキー列を流して `Value()`/カーソルを検証）。
3. **公開 API・キーバインドの変更時は README.md / examples/demo / godoc を更新**する。
4. pre-commit フックを有効化しておく: `git config core.hooksPath .githooks`

## アーキテクチャ不変条件（壊さない）

- **vim 文法の解決は keyvind に委ねる**。キー→意味の対応は `keymap.go` で `vim.Bind*` ヘルパ
  （`internal/vim/keymapper.go`）を使って登録し、本体は解決済み `keyvind.Command` を `apply` で
  適用するだけ。文法ロジックを本体に再実装しない。
- **operand-mode-switch モデル**: keyvind の matcher モードは NORMAL / operand（オペレータ保留）/ VISUAL の3つ。
  バインディングの文法的役割は Kind タグでなく**どのモードに登録するか**で表現する。motion は NORMAL＋operand、
  text object は operand＋VISUAL、オペレータは NORMAL から operand へ遷移、visual action は VISUAL のみ。
  これにより「NORMAL 単独 `i` は即 INSERT（NORMAL に text object を置かない）」「`ci"`/`diw` は operator 保留
  （operand モード）でのみ解決」が両立する。
- **「次の任意1キー」を取るコマンド（`f`/`t`/`F`/`T`/`r`/`"`/`m`）は keyvind の `AwaitsArg` で処理**。
  keyvind が続くキーを `Command.Arg` に捕捉するので `BindFindMotion`/`BindArgAction`/`BindVisualArg` で
  登録するだけ。コンポーネント側の pending 横取りは持たない。例外は `/`・`?`（Enter 確定の自由テキスト行）で、
  これだけは `searchPending` で Update 先頭に横取りする。
- **charwise オペレータの適用は `internal/vim.ApplyCharOperator`（共有エンジン）に集約**。`operator.go` の
  `opCharRange` はそこへ委譲し、linewise は `opLineRange`。新しいオペレータ（case 等）も delete/yank を
  重複実装せずここに乗り、text object/motion/find/dot に自動で適用される。
- **undo は変更の起点で 1 回だけ `pushUndo`**（`mutatingAction`）。INSERT セッションは i…esc で 1 単位。
  `.` リピートは `recordDotForCommand`＋挿入キーのキャプチャで「意味レベル」記録する。

## よく使うコマンド

- `make all` — ローカル品質ゲート
- `make test` / `make test-race` — テスト
- `make run` — デモ起動
- `make cover` — カバレッジ合計
