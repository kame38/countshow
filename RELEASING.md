# 公開手順

現時点ではローカル版です。以下の OWNER、REPO、配布 URL、鍵は公開時に設定します。
配布前に MIT ライセンス、著作権表記、scripts/release.py の Maintainer 連絡先を確認してください。

## GitHub Releases

1. GitHub に公開リポジトリを作成し、ソースを main ブランチに push します。ソース ZIP から始める場合は展開先で `git init -b main`、`git add .`、`git commit -m "Initial release"` を実行してください。
2. GitHub Actions の3 OS のテスト結果を確認します。Windows Terminal と macOS のターミナルでも `countdown-fx --demo` と `countdown-fx --christmas -s --in 3s` を確認してください。
3. v で始まる3つの数値からなるバージョン番号（例 v0.1.0）をタグとして push します。Actions がテストを再実行し、成功すると公開リリースを作ります。

```sh
git remote add origin https://github.com/OWNER/REPO.git
git push -u origin main
# テスト確認後
git tag v0.1.0
git push origin v0.1.0
```

リリースには6種のアーカイブ、2種の deb、SHA256SUMS、Homebrew 用の countdown-fx.rb が含まれます。
配布されるファイルは OS のコード署名や Apple 公証を受けていません。署名する場合はチェックサムと Formula を生成する前に行ってください。

### ローカルで再現する場合

Linux、Go 1.23 以上、Python 3.9 以上、dpkg-deb が必要です。dist/v0.1.0 が存在する場合は新しい作業ディレクトリで実行します。

```sh
go test ./...
go vet ./...
go build .
python3 scripts/smoke.py ./countdown-fx
GITHUB_REPOSITORY=OWNER/REPO python3 scripts/release.py v0.1.0
(cd dist/v0.1.0 && sha256sum -c SHA256SUMS)
```

GITHUB_REPOSITORY を省くと Formula の生成をスキップします。Formula と SHA256SUMS は同じビルドで生成したアーカイブと一緒に使用してください。

## Homebrew tap

GitHub に OWNER/homebrew-tap を用意します。リリース添付の countdown-fx.rb を毎回そのリポジトリの Formula/countdown-fx.rb に保存して push します。既存 tap があればそちらにも置けます。利用者向けコマンドは以下です。

```sh
brew install OWNER/tap/countdown-fx
brew test OWNER/tap/countdown-fx
```

Homebrew/core の登録は別の審査が必要です。

## APT

単体の deb は README の方法でインストールできます。継続的に apt upgrade で更新できるようにする場合は、専用の署名鍵を安全に管理し、以下を実行してください。秘密鍵は配布先や Git に置かないでください。

1. 同じリリースの deb 2個と SHA256SUMS を dist/v0.1.0 に置き、リリース元とハッシュを照合します。
2. Debian 系 Linux で dpkg-dev、gnupg、gzip を用意し、署名用の鍵のフィンガープリントを指定します。出力ディレクトリは新規作成されます。
3. 出力ディレクトリの中身を HTTPS で静的配信します。例では https://example.org/apt/ を使用しています。新バージョンでは同じ鍵で再署名し、中身を一括更新します。公開鍵のフィンガープリントを別の信頼できる経路でも提供してください。

```sh
(cd dist/v0.1.0 && grep '[.]deb$' SHA256SUMS | sha256sum -c -)
scripts/apt.sh dist/v0.1.0 dist/apt-v0.1.0 SIGNING_KEY_FINGERPRINT
```

利用者向け設定例です。URL を公開先に変更し、ダウンロードした公開鍵のフィンガープリントを照合してから登録してください。

```sh
curl -fsSLO https://example.org/apt/countdown-fx.gpg
gpg --show-keys --fingerprint countdown-fx.gpg
# 照合後に実行
sudo install -Dm644 countdown-fx.gpg /etc/apt/keyrings/countdown-fx.gpg
echo 'deb [signed-by=/etc/apt/keyrings/countdown-fx.gpg] https://example.org/apt/ ./' | sudo tee /etc/apt/sources.list.d/countdown-fx.list
sudo apt update
sudo apt install countdown-fx
```
