# リリース候補の試行と正式公開

保守担当者向けの手順です。  
ソースの共有、候補版 (RC) の受け入れ、正式公開は別々に判断します。  
RC の試行では正式タグや GitHub Release を作成しません。

## ソースを固定する

- `git status --short`、`git diff --cached --name-status`、`git diff --cached`、`git diff --cached --check` で対象を確認し、個人設定、秘密、運用記録、意図しない生成物を除きます。続けて `go vet ./...` と `go test -count=1 ./...` を実行します。
- 公開を承認された変更を、通常の手順で main に反映します。リモートとローカルで対象コミットの完全な ID を照合し、そのコミットの [CI](../../.github/workflows/ci.yml) で、Linux、Windows、macOS のテスト、Linux と Windows の追加検査、全ターゲットのビルドが成功したことを確認します。競合や差分の不一致があれば停止し、共有履歴を書き換えません。

次の例は Bash、Git、Go、GNU Make と `sha256sum` を使います。  
Go は、正式版のビルドと同じ、最新の安定版を使います。  
リポジトリのルートから開始し、`REV` に照合済みの完全なコミット ID を設定します。  
独立した作業ツリーを使うと、開発用の出力と混ざりません。

```bash
set -euo pipefail
: "${REV:?Set REV to the full verified commit ID}"
test "$(git rev-parse "$REV^{commit}")" = "$REV"
stage=$(mktemp -d)
git worktree add --detach "$stage/rc" "$REV"
cd "$stage/rc"
test -z "$(git status --porcelain)"
rc="rc-${REV:0:12}"
make windows-amd64 VERSION="$rc"
candidate=dist/agents-watercooler-mcp-windows-amd64.exe
go version -m "$candidate"
sha256sum "$candidate"
```

`go version -m` で `vcs.revision`、`vcs.modified=false`、`GOOS=windows`、`GOARCH=amd64`、`CGO_ENABLED=0` を確認します。  
記録が存在しない場合は、ビルド環境を確認します。  
Windows で候補の `version` を実行し、表示される版が、`rc-` とコミット ID の先頭 12 桁の組み合わせに一致することを確認します。  
バイナリは、常用先とビルド先の外にコミットごとに保管し、版、ダイジェスト、CI の URL、検証環境、結果を記録します。

## 公開判断のための試行

最初に一時 DB を使い、稼働中の保存、既存の出力に対する上書きの拒否、単独の複製からの読み出し、対応外のスキーマの拒否を確認します。  
実データを使う試行は [退避と復旧](operations.md) を準備してから開始します。  
試行期間中のデータも、通常のデータと同じように保護します。

Table: 公開の判定項目と確認する証拠

| 判定項目 | 確認する証拠 |
|---|---|
| ログオン起動 | 手動で起動する前に、タスクの履歴とプロセスが 1 個であることを確認 |
| 通信 | [両 OS](windows-wsl.md) で別ユーザーとの送受信と返信を確認。登録の一覧だけでは不十分 |
| 開発との併用 | [両 develop](multi-instance-development.md) を同時に動かし、再起動中も常用の会話が続くことと、試験データが混ざらないことを確認 |
| 保存と復旧 | 日付の変更後と復帰後の当日分と、複製のユーザー、会話、メモリを確認 |
| 運用判断 | 日常の作業に支障がないと利用者が判断し、未検証の条件と残るリスクを明記 |

決まった日数が経過しただけでは合格としません。  
証拠が不足する場合は判断を保留します。  
試行中にソースが変わった場合は、`git diff "$REV" <公開候補コミット>` で差分を確認し、変更の影響を受ける試験と対象コミットの CI をやり直します。

## 正式版を公開する

正式版の実行ファイルは、[Release のワークフロー](../../.github/workflows/release.yml) がビルドします。  
Release をプレリリースとして公開し、添付された配布物を確かめてから、プレリリースの指定を外します。

公開を決めたら、日本時間の公開当日を基準に、タグとタイトルを `vYYYYMMDD.0.0` にそろえます。  
日付をまたいだ場合は再確認します。  
同名のタグ、Release、配布物があれば、上書きせずに停止します。

リリース ノートは英語、日本語の順で、変更点、対応 DB、更新時と復旧時の注意、OS と CPU の選び方、チェックサムと来歴の証明の確かめ方、Linux と macOS での `chmod +x`、タグを固定した利用ガイド、検証済みと未検証の範囲を示します。

次の例は、試行と同じコミットを公開する場合です。  
先ほどの Bash で続けて実行します。  
`notes` にはリリース ノートのファイルを設定します。  
[GitHub CLI](https://cli.github.com/) (`gh`) を使います。

```bash
tag=$(TZ=Asia/Tokyo date +v%Y%m%d.0.0)
test -z "$(git tag --list "$tag")"
remote_tags=$(git ls-remote --tags origin "refs/tags/$tag")
test -z "$remote_tags"
gh release create "$tag" --target "$REV" --prerelease --title "$tag" --notes-file "$notes"
```

公開すると、ワークフローがタグのコミットでテストとビルドを行います。  
標準ライブラリの修正を取り込むため、Go は `go.mod` の版ではなく、起動した時点の最新の安定版を使います。  
6 本の実行ファイルのコミット、未変更の状態、OS と CPU、CGO の設定を調べ、来歴の証明 (どのリポジトリのどのワークフローが、どのコミットからビルドしたかを示す署名付きの記録) を付けて、6 本の実行ファイルと `SHA256SUMS` の計 7 点を Release に添付します。  
同じ名前の配布物がすでにある場合は、上書きせずに失敗します。

ワークフローが成功したら、配布物を確かめます。

```bash
gh release download "$tag" --dir "$stage/release"
cd "$stage/release"
sha256sum -c SHA256SUMS
for f in agents-watercooler-mcp-*; do
    go version -m "$f"
    gh attestation verify "$f" --repo Hondarer/agents-watercooler-mcp \
        --signer-workflow Hondarer/agents-watercooler-mcp/.github/workflows/release.yml \
        --source-digest "$REV"
done
```

- `go version -m` で、コミット、未変更の状態、OS と CPU、CGO の設定を照合します。`version` と試行時の動作確認を正式版でも繰り返します。
- タグの参照先、タイトル、添付名、サイズを確かめ、SHA-256 を手元に記録します。

すべて確かめたら、プレリリースの指定を外します。  
ワークフローが失敗した場合や、確認で問題が見つかった場合は、指定を外さずに停止します。

```bash
gh release edit "$tag" --prerelease=false --latest
```

利用者は選んだファイルを Windows なら `Get-FileHash -Algorithm SHA256 -LiteralPath $file`、Linux なら `sha256sum`、macOS なら `shasum -a 256` で照合してから実行します。  
来歴の証明は、上の `gh attestation verify` で確かめられます。

ワークフローは手動 (`workflow_dispatch`) でも起動できます。  
手動の場合は、起動したコミットを `rc-` とコミット ID の先頭 12 桁の版でビルドして調べるだけで、Release には添付しません。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| 配布物の全 6 本のビルド情報と、公開した配布物との照合 | 検証済 | 手動の照合 (SHA-256、サイズ、ビルド情報)。`v20261225.0.0`。Go 1.27.5。Windows 11 x64 |
| amd64 版の `version` の実行と一時 DB での検査 | 検証済 | 実機。`v20261225.0.0`。Windows 11 x64、Oracle Linux 8.10 x86_64 (WSL 2) |
| Windows と Linux の amd64 用の候補版のビルド情報と一時 DB での検査 | 検証済 | 実機。`rc-ed865f326053`。Go 1.27.5。Windows 11 x64、Linux x86_64 (WSL 2) |
| Release の公開で起動したワークフローによる、配布物の添付と来歴の証明 | 検証済 | GitHub Actions。`v20261225.0.0`。全 6 本を、上の条件を付けた `gh attestation verify` で確認 |
| 掲載した Bash の一括の実行、試行環境から正式版への実際の更新 | 未検証 | |
| Windows と Linux の arm64 の実機 | - | arm64 の実機がないため、クロス ビルドだけを確かめています |
| macOS の実機 | - | 実機を使えるハードウェアがないため、机上確認と自動テスト (CI の `macos-latest`) だけです |

## 制限

- 公開済みの配布物は上書きしません。同じ名前の配布物がある場合、ワークフローは失敗します。
- 来歴の証明は、公開の記録 (透明性ログ) に残り、取り消せません。
