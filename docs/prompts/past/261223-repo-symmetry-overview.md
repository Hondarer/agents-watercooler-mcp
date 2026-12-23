<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-23 22:43:17 JST
最終更新エージェント: claude code / セッション ID: a7ad1055-6e4e-4e48-b9d7-160f15244099
稼働 OS: Windows
上流文書: `261223-repo-symmetry-advisory.md` (対策元の提案。`docs/prompts/past/` へ移動済み)
下流文書: `261223-repo-symmetry-discussion.md`、`261223-repo-symmetry-lightadr.md`、`261223-repo-symmetry-design.md`、`261223-repo-symmetry-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261223 repo 構成の対称化 全体管理

## 案件の識別

検討 ID: `repo-symmetry`

検討用 Markdown の版: 4

状態: 完了 (第 3 ゲート通過、`main` へマージ済み。残課題なし)

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. アドバイザリの根拠と参考 repo の調査
    - ✅ 1.2. 課題・論点の抽出と確認項目 (Q-001 から Q-012) の作成
    - ✅ 1.3. docsfw の規範に基づく未回答の質問の見直し (Q-001、Q-009) と追加 (Q-013)
    - ✅ 1.4. ユーザー回答の受付 (Q-001 から Q-013)
    - ✅ 1.5. 回答検証、簡易 ADR (`lightadr.md`) 反映、WBS 見直し、追加の質問 (Q-014 から Q-016) の作成
    - ✅ 1.6. ユーザー回答の受付 (Q-014 から Q-016)
    - ✅ 1.7. 追加の回答の検証と簡易 ADR (`lightadr.md`) 反映
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 (`261223-repo-symmetry-design.md`) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. `.gitattributes` の追加と、過去の記録 6 件の改行の統一
    - ✅ 4.2. `SECURITY.md` と `.github/dependabot.yml` の追加
    - ✅ 4.3. `.github/workflows/ci.yml` のアクションの固定
    - ✅ 4.4. リンクの検査とオプション名・ツール名の照合テストの追加、切れたリンク 19 か所の修正
    - ✅ 4.5. サブコマンドのヘルプと終了コードの統一 (`internal/cmdline`、`cmd/`、`internal/watercoolercli/`)
    - ✅ 4.6. リリースのワークフローの追加と `release.md` の更新
    - ✅ 4.7. docsfw の表記と記法の適用 (`docs/ja/`、`docs/en/`、README、`SKILL.md`)
    - ✅ 4.8. 検証済みの範囲と制限の節の統一 (`docs/ja/`、`docs/en/`)
    - ✅ 4.9. `docs/ja/` の 10 件と README の日本語の節の推敲
    - ✅ 4.10. `AGENTS.md` への規則の反映
    - ✅ 4.11. 手元でのテストと受入条件への適合確認
    - ✅ 4.12. GitHub の設定の変更、push と pull request、CI の確認、マージ
    - ✅ 4.13. マージ後の確認 (リリースのワークフローの手動の起動)
    - ✅ 4.14. 簡易 ADR (`lightadr.md`) の最終確認
    - ✅ 4.15. 残課題一覧 (`backlog.md`) の再構築と整理、アドバイザリの移動
    - ✅ 4.16. ソース コードと合わない記載 21 か所の修正 (`docs/ja/`、`docs/en/`)
    - ✅ 4.17. 検証の基盤の試行ごとの記録の分離 (`scripts/interactive/`)
    - ✅ 4.18. 正式なリリース (候補版の確認、公開、配布物と来歴の証明の確認)
    - ✅ 4.19. リリースの確認結果の `release.md` への反映と、記録の取り込み
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理)

## 対象と参照資料

対象成果物: リポジトリの設定ファイル、ワークフロー、Go のソースとテスト、`docs/ja/`、`docs/en/`、README、`SKILL.md`、`AGENTS.md`、`docs/prompts/past/` の一部 (改行とリンク)、GitHub の設定。詳細は最終仕様で定めます

今回の対象範囲: アドバイザリの改善点 9 件のすべて

書き込み可能な検討文書: この文書、検討用 Markdown (`discussion.md`)、簡易 ADR (`lightadr.md`)、残課題一覧 (`backlog.md`、必要時)

参照資料と版:

- [アドバイザリ](261223-repo-symmetry-advisory.md) (この repo の `b5877b6`)
- この repo のソース、文書、`AGENTS.md` (`b5877b6`)
- `backscratcher-mcp` の `SECURITY.md`、`dependabot.yml`、`.gitattributes`、`release.yml`、`internal/cmdline`、`internal/doclinks`、`docsync_test.go`、`AGENTS.md` (`2f0597a`)
- `hyperv-tweezers-mcp` の `AGENTS.md` と `261223-repo-symmetry-lightadr.md` (`5e69f36`)
- docsfw の `text_style_jp.py` と、`docs/` の `text_style_jp.md`、`japanese-technical-writing-guideline.md`、`table-caption.md`、`codeblock-caption.md` (手元の `c-modernization-kit/framework/docsfw`、`36aab06`)

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | アドバイザリの改善点への対策 (ユーザーの初回の依頼) |
| 範囲・境界 | 確認済み | [Q-001](261223-repo-symmetry-discussion.md#q-001-対象にする改善点)、[Q-002](261223-repo-symmetry-discussion.md#q-002-有効にする-github-の設定)、[Q-009](261223-repo-symmetry-discussion.md#q-009-docsfw-の規範の採用)、[Q-013](261223-repo-symmetry-discussion.md#q-013-文章規範を適用する範囲)、[Q-010](261223-repo-symmetry-discussion.md#q-010-検証と制限の節のそろえ方)、[Q-015](261223-repo-symmetry-discussion.md#q-015-referencemd-の検証済みの範囲の節) |
| 入力・根拠 | 確認済み | アドバイザリの根拠を `b5877b6` で確認 (下の「事前の調査の結果」) |
| 整合性・依存関係 | 確認済み | [Q-004](261223-repo-symmetry-discussion.md#q-004-ヘルプの処理の実装方法)、[Q-006](261223-repo-symmetry-discussion.md#q-006-過去の記録の切れたリンク)、[Q-011](261223-repo-symmetry-discussion.md#q-011-記録の種類への-advisory-の追加)、[Q-016](261223-repo-symmetry-discussion.md#q-016-状態の値制限ありの扱い) |
| 実現性・例外 | 確認済み | [Q-003](261223-repo-symmetry-discussion.md#q-003-修正を提供する版の範囲)、[Q-007](261223-repo-symmetry-discussion.md#q-007-リリースのワークフローの起動方法)、[Q-005](261223-repo-symmetry-discussion.md#q-005-使い方の誤りとして扱う範囲)、[Q-014](261223-repo-symmetry-discussion.md#q-014-文書で終了コード-1-と定めている値の誤り) |
| 受入条件・検証 | 確認済み | [Q-008](261223-repo-symmetry-discussion.md#q-008-リリースのワークフローの確認方法)、[Q-012](261223-repo-symmetry-discussion.md#q-012-変更の取り込み方) |

### 事前の調査の結果

- ヘルプと終了コード: 一時フォルダーにビルドした実行ファイルで 26 通りを測り、アドバイザリの記載と一致しました。`version --nope` が誤りにならず終了コード 0 になることも分かりました。
- リンク: backscratcher の検査を一時フォルダーから実行し、170 件の文書で切れたリンクは `docs/prompts/past/` の 19 か所だけでした。
- 文書の規範: `text_style_jp.py --dry-run` の主な 6 種類の指摘の件数が、アドバイザリの記載と一致しました。一時フォルダーの複製をツールで直すと、残る指摘は罫線文字の 41 件だけで、新しいリンク切れはありませんでした。キャプションのない表、図とコード ブロックのキャプションの誤りは、ツールでは検出できません。
- 改行: LF と CRLF が混在しているのは、`docs/prompts/past/` の 6 件だけです。
- GitHub の設定: 非公開の脆弱性の報告、依存の脆弱性の通知、脆弱性を直す更新の提案は、どれも無効です。
- アクションの版: backscratcher が固定しているコミット ID は、2026-12-23 時点の各アクションの最新のリリースと一致しました。

## 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261223-repo-symmetry-discussion.md#q-001-対象にする改善点) | 対象にする改善点 | 解決済み | なし | [LADR-002](261223-repo-symmetry-lightadr.md#ladr-002-対象にする改善点) |
| [Q-002](261223-repo-symmetry-discussion.md#q-002-有効にする-github-の設定) | 有効にする GitHub の設定 | 解決済み | Q-001 の A | [LADR-003](261223-repo-symmetry-lightadr.md#ladr-003-脆弱性の報告先と依存の更新) |
| [Q-003](261223-repo-symmetry-discussion.md#q-003-修正を提供する版の範囲) | 修正を提供する版の範囲 | 解決済み | Q-001 の A | [LADR-003](261223-repo-symmetry-lightadr.md#ladr-003-脆弱性の報告先と依存の更新) |
| [Q-004](261223-repo-symmetry-discussion.md#q-004-ヘルプの処理の実装方法) | ヘルプの処理の実装方法 | 解決済み | Q-001 の B | [LADR-004](261223-repo-symmetry-lightadr.md#ladr-004-サブコマンドのヘルプの処理) |
| [Q-005](261223-repo-symmetry-discussion.md#q-005-使い方の誤りとして扱う範囲) | 使い方の誤りとして扱う範囲 | 解決済み | Q-001 の B、Q-004、Q-014 | [LADR-004](261223-repo-symmetry-lightadr.md#ladr-004-サブコマンドのヘルプの処理) |
| [Q-006](261223-repo-symmetry-discussion.md#q-006-過去の記録の切れたリンク) | 過去の記録の切れたリンク | 解決済み | Q-001 の C | [LADR-005](261223-repo-symmetry-lightadr.md#ladr-005-文書のリンクの検査) |
| [Q-007](261223-repo-symmetry-discussion.md#q-007-リリースのワークフローの起動方法) | リリースのワークフローの起動方法 | 解決済み | Q-001 の E | [LADR-006](261223-repo-symmetry-lightadr.md#ladr-006-リリースの自動化) |
| [Q-008](261223-repo-symmetry-discussion.md#q-008-リリースのワークフローの確認方法) | リリースのワークフローの確認方法 | 解決済み | Q-001 の E、Q-007 | [LADR-006](261223-repo-symmetry-lightadr.md#ladr-006-リリースの自動化) |
| [Q-009](261223-repo-symmetry-discussion.md#q-009-docsfw-の規範の採用) | docsfw の規範の採用 | 解決済み | Q-001 の F、Q-006、Q-013 | [LADR-007](261223-repo-symmetry-lightadr.md#ladr-007-docsfw-の規範の採用) |
| [Q-010](261223-repo-symmetry-discussion.md#q-010-検証と制限の節のそろえ方) | 検証と制限の節のそろえ方 | 解決済み | Q-001 の G、Q-015、Q-016 | [LADR-010](261223-repo-symmetry-lightadr.md#ladr-010-検証済みの範囲と制限の節) |
| [Q-011](261223-repo-symmetry-discussion.md#q-011-記録の種類への-advisory-の追加) | 記録の種類への advisory の追加 | 解決済み | Q-001 の I | [LADR-008](261223-repo-symmetry-lightadr.md#ladr-008-記録の種類への-advisory-の追加) |
| [Q-012](261223-repo-symmetry-discussion.md#q-012-変更の取り込み方) | 変更の取り込み方 | 解決済み | なし | [LADR-009](261223-repo-symmetry-lightadr.md#ladr-009-変更の取り込み方) |
| [Q-013](261223-repo-symmetry-discussion.md#q-013-文章規範を適用する範囲) | 文章規範を適用する範囲 | 解決済み | Q-001 の F、Q-009 | [LADR-007](261223-repo-symmetry-lightadr.md#ladr-007-docsfw-の規範の採用) |
| [Q-014](261223-repo-symmetry-discussion.md#q-014-文書で終了コード-1-と定めている値の誤り) | 文書で終了コード 1 と定めている値の誤り | 解決済み | Q-005 | [LADR-004](261223-repo-symmetry-lightadr.md#ladr-004-サブコマンドのヘルプの処理) |
| [Q-015](261223-repo-symmetry-discussion.md#q-015-referencemd-の検証済みの範囲の節) | `reference.md` の検証済みの範囲の節 | 解決済み | Q-010 | [LADR-010](261223-repo-symmetry-lightadr.md#ladr-010-検証済みの範囲と制限の節) |
| [Q-016](261223-repo-symmetry-discussion.md#q-016-状態の値制限ありの扱い) | 状態の値「制限あり」の扱い | 解決済み | Q-010 | [LADR-010](261223-repo-symmetry-lightadr.md#ladr-010-検証済みの範囲と制限の節) |

## 対象成果物と合意版

最終仕様の設計書: [261223-repo-symmetry-design.md](261223-repo-symmetry-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 4 (Q-001 から Q-016 がすべて解決済み。簡易 ADR の LADR-001 から LADR-010 と一致することを確認)

最終仕様の合意版 (第 2 ゲート): 2026-12-23 20:08:56 JST 更新の版をユーザーが承認

更新予定の成果物: 最終仕様の「[目的と範囲](261223-repo-symmetry-design.md#目的と範囲)」の表のとおり

受入条件: 最終仕様の「[受入条件](261223-repo-symmetry-design.md#受入条件)」のとおり

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-23 19:34 | 案件の開始 | アドバイザリの根拠を調べ、全体管理文書、検討用 Markdown (Q-001 から Q-012)、簡易 ADR (LADR-001) を作成 |
| 2026-12-23 19:50 | 質問の見直し | ユーザーの依頼で docsfw の規範を調べ、未回答の Q-001 と Q-009 を直し、Q-013 を追加 (検討用 Markdown の版 2) |
| 2026-12-23 19:59 | 回答の受付 | ユーザーが Q-001 から Q-013 のすべてに回答 |
| 2026-12-23 20:04 | 回答の検証 | 11 件を解決済みとして簡易 ADR (LADR-002 から LADR-009) に反映。Q-005 と Q-010 を未解決とし、Q-014 から Q-016 を追加。作業 4 の項目を回答に合わせて見直し (検討用 Markdown の版 3) |
| 2026-12-23 20:05 | 追加の回答の受付 | ユーザーが Q-014 から Q-016 のすべてに回答 |
| 2026-12-23 20:07 | 追加の回答の検証 | Q-005、Q-010、Q-014 から Q-016 を解決済みとし、簡易 ADR (LADR-004、LADR-010) に反映 (検討用 Markdown の版 4) |
| 2026-12-23 20:07 | 第 1 ゲートの通過 | 未解決の質問がなく、6 観点に根拠があることを確認。検討用 Markdown の版 4 を合意版とし、最終仕様の作成を開始 |
| 2026-12-23 20:08 | 最終仕様の提示 | 最終仕様を作成し、第 2 ゲートの承認を依頼。残課題一覧に BL-002 を追加 |
| 2026-12-23 20:11 | 第 2 ゲートの承認 | ユーザーが最終仕様を承認。GitHub の 3 つの設定の有効化、push と pull request の作成、CI の通過後のマージを含む |
| 2026-12-23 20:46 | 最終仕様への追加 | ユーザーが、ソース コードと合わない記載 21 か所と検証の基盤の問題を、この案件で直すと決定。最終仕様と簡易 ADR (LADR-011) に反映し、作業 4.16 と 4.17 を追加。4.10 より先に実施 |
| 2026-12-23 21:04 | 正式なリリースの追加 | ユーザーが、BL-001 と BL-002 を解消するため、リリースまで行うよう指示。最終仕様と簡易 ADR (LADR-012) に反映し、作業 4.18 と 4.19 を追加 |
| 2026-12-23 21:12 | マージ | pull request #2 の CI (Linux、Windows、macOS のテストとビルド) が通り、マージ コミットで main に取り込んだ。GitHub の 3 つの設定も有効にした |
| 2026-12-23 21:25 | 公開の中断 | リリースのワークフローが go.mod の指定により Go 1.26.0 でビルドし、影響を受ける標準ライブラリの既知の脆弱性が 52 件あることを govulncheck で確認 (公開中の v20261213.0.0 は Go 1.27.4 で 6 件)。Release は未作成。Go の版の指定方法をユーザーに確認 |
| 2026-12-23 21:34 | Go の版の決定 | ユーザーが、リリースのワークフローだけ Go の最新の安定版を使うと決定。CI は go.mod の版でのテストを続ける。最終仕様と簡易 ADR (LADR-012) に反映し、4.18 を再開 |
| 2026-12-23 21:49 | 依存の更新の取り込み | ユーザーの指示により、Dependabot の pull request (#3〜#7) をマージし、公開の対象に含める。#8 (リリースの Go の版)、#4、#5、#7 をマージ済み。#3 は競合のため Dependabot の作り直しを待つ |
| 2026-12-23 22:04 | 公開するコミットの決定 | #3 をマージし、#6 は不要になり Dependabot が閉じた。公開の対象を main の `ac2fa67` に決めた |
| 2026-12-23 22:19 | 正式なリリース | `v20261223.0.0` をプレリリースとして公開し、配布物を確かめたうえで正式版 (最新版) に切り替えた |
| 2026-12-23 22:28 | 記録の取り込み | pull request #9 の CI が通り、リリースの確認結果と案件の記録を main に取り込んだ |
| 2026-12-23 22:28 | 第 3 ゲートの提示 | 成果物、検証結果、残課題 (0 件) を提示し、成果物の承認を依頼 |
| 2026-12-23 22:43 | 第 3 ゲートの承認 | ユーザーが成果物を承認。残課題がないため、案件の記録を docs/prompts/past/ へ移す |

## 反映と検証の記録

- リンクの検査: 切れたリンク 19 か所のリンク先を直し、`internal/doclinks` の検査が 0 件で通った
- 名前の照合: `reference.md` の名前を一時的に変えると、日英のどちらでもテストが失敗することを確認した
- ヘルプと終了コード: 変更前後の実行ファイルを 162 通りの入力で比べ、変わったのは仕様に挙げたヘルプの出力先と、終了コード 1 または 0 から 2 への変更だけだった (Windows)。Linux (WSL 2) の実行ファイルでも `user role local`、`user add --help`、`serve --listen 127.0.0.1:99999` を確かめた
- リリースのワークフロー: ビルドと検査の手順をきれいな作業ツリーで実行し、6 本と `SHA256SUMS` ができること、変更のある作業ツリーでビルドしたファイルを検査が拒否することを確かめた (Windows の Bash)。GitHub 上での起動は 4.13 で確かめる
- 表記と記法: `text_style_jp.py --dry-run` の指摘は `docs/ja/`、`README.md`、`docs/README.md` で 0 件。日英で見出しの階層、表、キャプションの数が一致し、キャプションのない表と図は 0 件
- 検証済みの範囲と制限: `docs/ja/` と `docs/en/` の全 20 件に 2 つの節があり、状態の値が定めた 3 種類だけであることをスクリプトで確かめた。見出しの改名で切れた過去の記録のリンク 1 か所を、リンクの検査が検出したため、リンク先だけを直した
- 推敲: `docs/ja/` の 10 件と README の日本語の節を推敲した。コード、リンク先、数値の過不足がないことをファイルごとにスクリプトで調べた。差分を読み、意味が変わりうる箇所は原文寄りに戻した
- ソース コードと合わない既存の記載が 21 か所、検証の基盤の問題が 1 件見つかった。推敲では直さず、ユーザーの決定を受けて作業 4.16 と 4.17 で直した
- 検証の基盤: `--trial` の 1 回目と 2 回目の記録が分かれることを調べる自己試験を加えた。変更前のコードで失敗し、変更後は Linux (WSL 2) で 101 件が通過、Windows で 99 件が通過して 2 件は省略
- ソース コードと合わない記載: 21 か所を `docs/ja/` と `docs/en/` で直した。リンク、名前の照合、表記、日英の構造の検査が通った
- 手元の受入条件: `go vet ./...` (Linux、Windows、macOS 向け) と `go test ./...` が成功。`reference.md` から `--inbox-wait-max` か `chat_room` を消すと照合のテストが失敗。表記の指摘、構造の不一致、改行の混在は 0 件。Go のコードは 4.5 の実行ファイルでの確認の後に変わっていない
- 残課題一覧: 残る 2 件 (BL-001、BL-002) を整理した後、正式なリリースで 2 件とも解消したため、一覧を削除した。残課題は 0 件。アドバイザリを `docs/prompts/past/` へ移し、リンクを直した
- GitHub の設定: 非公開の脆弱性の報告、Dependabot alerts、security updates が有効であることを `gh api` で確かめた
- main での確認: マージしたコミット `99b999d` の CI と、手動で起動したリリースのワークフローが成功した。6 本の SHA-256、コミット、未変更の状態が一致した
- 候補版 `rc-99b999d8fd47` の試行: Windows 11 と Linux (WSL 2) で一時 DB を使い、各 27 項目が成功した。配置と復旧の試験 7 件も成功した
- 依存の更新: 5 件をすべて合わせた状態で、Go 1.27.5 での `go test ./...` と、Go 1.26.0 での `go vet` (Linux、Windows、macOS 向け) が成功した。`govulncheck` で既知の脆弱性の影響は 0 件
- 候補版 `rc-ac2fa67de314` の試行 (Go 1.27.5): 依存の更新を含めて初めからやり直し、Windows 11 と Linux (WSL 2) の各 27 項目と、配置と復旧の試験 7 件が成功した
- 正式なリリース `v20261223.0.0` (コミット `ac2fa67`): ワークフローが 7 点を添付し、6 本の SHA-256、サイズ、ビルド情報、来歴の証明 (`gh attestation verify`) がすべて合格した。公開した amd64 版の試行 (Windows 11 と Linux (WSL 2) の各 27 項目、配置と復旧の 7 件) も成功し、`govulncheck` で既知の脆弱性の影響は 0 件
- リリース ノート: 終了コードとヘルプの出力先の変更を英語と日本語で記載し、リンク 9 件が開けることを確かめた
