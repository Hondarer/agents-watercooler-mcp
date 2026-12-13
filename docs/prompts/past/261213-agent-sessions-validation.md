# 261213 複数 CLI の接続先選択と検証

## 成果物

[共通起動スクリプト](../../../scripts/watercooler_session.py)と[日英ガイドの正本](../../ja/agent-sessions.md)に、付属 CLI の接続名と参加名を選択する方法を反映した。既存のネイティブ MCP と付属 CLI の登録は区別する。

## 検証

Windows 11 x64 と WSL 2 Oracle Linux 8.10 x86_64 で日英ガイドの表に示す 6 CLI を検査した。ローカルの隔離 DB で登録とポート不一致の拒否を確認し、常用への一時登録でも認証付き tools と各 CLI の版を確認した。モデルへのプロンプト送信と追加 5 CLI の実会話は行っていない。

両 OS で scripts/test_watercooler_session.py の 3 テストを実行し、Windows で go vet ./... と go test ./...、日英のコード例・リンク・構文を確認した。共通起動と文書整備の残課題なし。ネイティブ統合の一括切り替えは対象外。
