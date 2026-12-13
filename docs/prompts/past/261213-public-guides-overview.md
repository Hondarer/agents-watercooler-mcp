<!--
生成元: agree-before-implement スキル
文書種別: 全体管理 (overview)
最終更新日時: 2026-12-13 13:23:29 JST
最終更新エージェント: codex
稼働 OS: Windows
下流文書: 261213-public-guides-lightadr.md、261213-public-guides-design.md、261213-public-guides-backlog.md（未作成または削除されている場合があります）
-->

# 261213 Windows・WSL 利用とマルチインスタンス開発の公開ガイド 全体管理

## 案件の識別

検討 ID: 261213-public-guides

検討用 Markdown の版: 6

状態: 完了

## 作業 WBS と進捗管理

- ✅ 1. 情報収集と質問
    - ✅ 1.1 公開文書と実行ファイル名の確認
    - ✅ 1.2 名称と各ガイドの範囲を質問に整理
    - ✅ 1.3 回答の受付
    - ✅ 1.4 前提の検証と簡易 ADR の更新
- ✅ 2. 残懸念の解消と合意確認（第 1 ゲート）
- ✅ 3. 最終仕様の作成と承認
    - ✅ 3.1 261213-public-guides-design.md に受入条件と対象を明記
    - ✅ 3.2 Q-004 最終仕様の承認（第 2 ゲート）
- ✅ 4. 公開文書の整備
    - ✅ 4.1 docs/ja/windows-wsl.md の作成
    - ✅ 4.2 docs/en/windows-wsl.md の翻訳
    - ✅ 4.3 docs/ja/multi-instance-development.md の作成
    - ✅ 4.4 docs/en/multi-instance-development.md の翻訳
    - ✅ 4.5 docs/README.md の日英索引更新
    - ✅ 4.6 手順・リンク・日英対応・固有情報混入の検査、go vet ./... と go test ./...
    - ✅ 4.7 受入条件、簡易 ADR と残課題の整理
- ✅ 5. Q-005 成果物の受入確認（第 3 ゲート）

## 対象と参照資料

対象は上記の公開ガイド 2 本とその英訳、文書索引。製品の実装変更は含めない。検討中は同じ接頭辞の overview、discussion、lightadr、必要に応じ backlog に記録する。

参照資料は b8f65cf の README.md、docs/README.md、docs/ja/user-guide.md、docs/ja/reference.md、docs/ja/cli-without-mcp.md と AGENTS.md。

## 観点別の確認

| 観点 | 状態 | 根拠 |
|---|---|---|
| 名称と実行例 | 確定 | Q-001 により現行名に統一 |
| 読者と再現性 | 確定 | 利用者と開発者で分冊。個人の設定に依存しない |
| 通信範囲 | 確定 | 同一端末の WSL からの接続と外部への公開を区別 |
| データ保護 | 確定 | 開発時の DB、認証、接続先の分離 |
| 検証 | 方針あり | AGENTS.md に従い検証環境・方法と未検証範囲を明示 |

## 質問一覧

| 質問 | 論点 | 状態 |
|---|---|---|
| [Q-001](261213-public-guides-discussion.md#q-001-公開ガイドの製品名) | 公開ガイドの製品名 | 解決済み |
| [Q-002](261213-public-guides-discussion.md#q-002-同一マシンでの利用手順) | 同一マシンでの利用手順 | 解決済み |
| [Q-003](261213-public-guides-discussion.md#q-003-開発ガイドの構成例) | 開発ガイドの構成例 | 解決済み |
| [Q-004](261213-public-guides-discussion.md#q-004-公開ガイドの最終仕様) | 公開ガイドの最終仕様 | 解決済み |
| [Q-005](261213-public-guides-discussion.md#q-005-公開ガイドの受入確認) | 公開ガイドの受入確認 | 解決済み |

## 合意版

第 2 版（Q-001～Q-003）

## 経緯

2026-12-13 12:49:25 JST　分冊と一般化を LADR-001 に反映し、Q-001～Q-003 を提示。

2026-12-13 12:53:31 JST　回答と補足を LADR-002 に反映。残懸念なし。第 1 ゲート通過。

## 反映と検証の記録

2026-12-13 12:54:23 JST　[最終仕様 第 1 版](261213-public-guides-design.md) を作成。第 2 ゲートは 2026-12-13 13:12:07 JST に通過。

2026-12-13 13:17:26 JST　日英 4 ファイルと docs/README.md を更新。日英のコード例 19 組、リンク先、PowerShell・Bash 構文、固有情報の混入を検査。Windows 11 x64、Go 1.27.4 で go vet ./...、go test ./...（キャッシュ利用）と git diff --check を確認。隔離した一時 DB とループバックで開発用ビルド、ユーザー制限、登録、参加、送受信、稼働中の保存と複製の読み出し、登録削除を確認。全手順の通し実行、実ログオン、翌日・復帰後の保存、NAT 変更後の復旧、Delve での停止中の確認は未検証。
2026-12-13 13:17:46 JST　LADR-001、002 と受入条件を照合。検証の制約は両ガイドに記載。文書整備に残課題なし。

2026-12-13 13:23:29 JST　Q-005 の A と対話での承認を確認。第 3 ゲート通過。公開ガイドの整備に残課題なし。
