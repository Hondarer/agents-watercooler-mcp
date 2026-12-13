# 261213 運用スクリプトの一般化と Git からの復元検証

## 対象

運用スクリプトの正本を scripts/operations/ と scripts/watercooler_session.py に置いた。Windows の常駐、WSL NAT、両 OS の起動、保存、更新、復旧と試行用の後片付けを対象にした。CLI 名の省略と旧接続先名を廃止した。導入手順は [Git からの配置](../../ja/deployment.md) に集約した。

## 検証結果

- Windows 11 x64、Go 1.27.4、Python 3.14。Git のインデックスを一時領域に展開し、個人用ファイルのない状態から Windows と Linux の amd64 実行ファイルをビルドした。配置、欠損修復、変更時の拒否と運用テスト 7 件、起動テスト 3 件を確認した。Codex CLI 0.177.3 の検査は一時 DB 上の app-server 間の往復で、モデルへの送信は含まない。
- 既存の Windows サーバーを維持して配置と同期を実施した。WSL 2 NAT の Oracle Linux 8.10 x86_64、Python 3.12 と Windows で、6 CLI の production 接続前検査を確認した。WSL のモデル設定を含むプロファイルはハッシュが一致した。ネットワークの差分、再配置の差分はない。
- go vet ./...、go test ./...、日英 6 文書のコード例 35 組、リンク先、PowerShell、Bash、Python 構文を確認した。
- この検査で新規 PC のセットアップ、実ログオン、NAT 変更、正式版への更新、常用データの巻き戻しや削除、ホストされた CI の実行は行っていない。端末固有の情報、DB と秘密は Git から復旧する対象に含めない。

本件のスクリプト移行に未処理項目はない。
