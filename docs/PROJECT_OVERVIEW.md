# QuicSuite プロジェクト概要

## 🎯 ミッション

QuicSuiteは、QuicPairとQUIVer-providerを統合し、プライバシーファーストで安全な分散型AI推論基盤を提供します。

## 🏗️ アーキテクチャ

### コンポーネント構成

1. **QuicPair** (ローカルAIアクセス)
   - macOS/iOSネイティブアプリ
   - WebRTC + Noise IKpsk2によるE2E暗号化
   - QRコードベースのペアリング

2. **QUIVer-provider** (P2Pネットワーク)
   - libp2p (QUIC/WebRTC)ベースのP2Pノード
   - 分散型AI推論ネットワーク
   - Polygonブロックチェーン統合（将来）

3. **統合レイヤー**
   - UDS + mTLSによるプロセス間通信
   - 統一されたgRPC API
   - 共通の鍵管理・暗号化基盤

## 🔐 セキュリティモデル

### 多層防御アプローチ

1. **身元管理**
   - macOS Keychainベースのルート鍵
   - HKDF派生によるアプリ別鍵

2. **通信セキュリティ**
   - E2E: Noise IKpsk2 (iPhone ↔ Mac)
   - IPC: UDS + mTLS (プロセス間)
   - P2P: libp2p暗号化トランスポート

3. **実行環境**
   - サンドボックス化された推論
   - リソース制限とモニタリング
   - プロンプト注入対策

## 📦 インストール

### Homebrew (推奨)
```bash
brew tap quicsuite/tap
brew install quicsuite
```

### DMGインストーラー
1. [リリースページ](https://github.com/quicsuite/quicsuite/releases)からダウンロード
2. DMGを開いてQuicPair.appをApplicationsにドラッグ
3. QuicSuite Installerを実行

### ソースからビルド
```bash
git clone https://github.com/quicsuite/quicsuite
cd quicsuite
make build
sudo make install
```

## 🚀 クイックスタート

### 1. 初期設定
```bash
# インストール後、初回起動
open -a QuicPair

# CLIでステータス確認
qvctl status
```

### 2. iPhoneとペアリング
1. QuicPairアプリで「ペアリング開始」をクリック
2. 表示されたQRコードをiPhoneで読み取り
3. 自動的に安全な接続が確立

### 3. モード選択
```bash
# Private-only (デフォルト)
qvctl mode set private

# Friends mode
qvctl mode set friends

# Public market (収益化)
qvctl mode set public
```

## 🛠️ 開発

### 必要な環境
- macOS 13.0+
- Xcode 15.0+
- Go 1.22+
- Node.js 18+ (Cloudflare Pages用)

### ビルド手順
```bash
# 全コンポーネントをビルド
make build

# テスト実行
make test

# リリースパッケージ作成
make release
```

### プロジェクト構造
```
quicsuite/
├── quicpair-app/        # Swift/SwiftUI macOSアプリ
├── quicpair-backend/    # Go APIサーバー
├── quiver-provider/     # Go P2Pプロバイダー
├── shared/              # 共通コンポーネント
│   ├── crypto/          # 暗号化・鍵管理
│   ├── api/             # Protocol Buffers定義
│   └── config/          # 設定ファイル
├── packaging/           # インストーラー関連
├── landing-page/        # Cloudflare Pages
└── scripts/             # ビルド・デプロイスクリプト
```

## 🔧 設定

### 基本設定 (`/usr/local/etc/quicsuite/quicsuite.yaml`)

```yaml
mode:
  run_mode: "private"      # private | friends | public
  accept_remote_jobs: false

inference:
  runtime: "llama.cpp"
  max_concurrency: 2
  token_streaming: true

guardrails:
  prompt_injection_scan: "balanced"
  pii_leak_scan: "balanced"
```

### 環境変数
- `QUICSUITE_CONFIG`: 設定ファイルパス
- `QUICSUITE_LOG_LEVEL`: ログレベル (debug|info|warn|error)
- `QUICSUITE_DATA_DIR`: データディレクトリ

## 📊 パフォーマンス目標

- **ローカル推論**: TTFT < 150ms
- **P2P推論**: TTFT < 300ms
- **ペアリング**: < 5秒で完了
- **起動時間**: < 2秒

## 🗺️ ロードマップ

### Phase 1 (MVP) - 現在
- ✅ 基本的な統合
- ✅ UDS + mTLS通信
- ✅ Noise IKpsk2ペアリング
- ✅ DMGインストーラー

### Phase 2 (Q2 2024)
- [ ] Homebrew Cask配布
- [ ] Linux/Windows対応
- [ ] WebUIダッシュボード
- [ ] 高度なモデル管理

### Phase 3 (Q3 2024)
- [ ] Polygon決済統合
- [ ] ZK証明による推論検証
- [ ] エンタープライズ機能
- [ ] マルチテナント対応

## 🤝 コントリビューション

プルリクエストを歓迎します！[CONTRIBUTING.md](CONTRIBUTING.md)をご確認ください。

## 📄 ライセンス

MIT License - 詳細は[LICENSE](LICENSE)をご確認ください。

## 🔗 リンク

- [公式サイト](https://quicsuite.com)
- [ドキュメント](https://docs.quicsuite.com)
- [GitHub](https://github.com/quicsuite/quicsuite)
- [Discord](https://discord.gg/quicsuite)