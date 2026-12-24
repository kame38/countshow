# countdown-fx

Celebrate in the terminal with a countdown, fireworks, snow, balloons, bats or hearts.
Windows / macOS / Linux · x86-64 / ARM64

![年越し直前の3秒と花火のプレビュー](demo.gif)

## 今すぐ試す

Go 1.23 以降があれば、ソースのルートで次を実行します。

```sh
go run . --demo
go install .
```

インストール先は `GOBIN`、未設定なら通常は `$(go env GOPATH)/bin` です。PATH に追加してください。

```sh
countdown-fx --newyear             # 次の元日 0:00 に花火
countdown-fx --newyear -s          # その時刻まで何も表示しない
countdown-fx --christmas --demo    # 5秒後にツリーと雪
countdown-fx --birthday 07-15      # 7月15日にケーキと風船
countdown-fx --halloween           # 10月31日にカボチャとコウモリ
countdown-fx --valentine           # 2月14日にハート
countdown-fx --in 30s              # 30秒後に花火
countdown-fx --in 0 --length 20s   # 今すぐ20秒間の花火
countdown-fx --at 2030-01-01T00:00:00+09:00
```

年中行事は端末のローカル時刻で、次に来る指定日の午前0時が対象です。2月29日は次のうるう年まで待ちます。
`--demo`、`--in`、`--at` はいずれか一つを指定するとイベント日時を上書きします。
年越しデモでは翌年を表示し、日時指定では対象のローカル年を表示します。
誕生日のプレビューにも日付が必要です（例 `--birthday 07-15 --demo`）。

- 通常は最後の10秒で数字が大きくなります。演出は標準で12秒間です。
- `-s` は前景で無表示のまま待機します。端末を開いたままにしてください。PCがスリープしていれば復帰後に開始します。中断は Ctrl+C です。
- Windows Terminal などの ANSI 対応端末を推奨します。80桁×24行以上で見やすくなります。
- `NO_COLOR=1` で色をオフにできます。`--plain`、非対話出力、非対応端末では予定時刻とお祝いの文だけを出力します。`-s` ならお祝いの文だけです。

## 配布版からインストール

GitHub Releases に公開されたら、OS と CPU に合うファイルを選んでください。Intel / AMD は amd64、Apple Silicon は arm64 です。Go の導入は不要です。

- **Windows** では `countdown-fx_windows_amd64.zip` または arm64 版を展開し、PowerShell から `.\countdown-fx.exe --demo` を実行します。常用する場合は展開先を PATH に追加します。
- **macOS / Linux** では darwin / linux の tar.gz を展開し、`./countdown-fx --demo` を実行します。バイナリは未署名です。macOS のダウンロード制限を受ける場合はソースからビルドできます。
- **Debian / Ubuntu** ではダウンロードした deb を指定します。例は v0.1.0 向けです。

```sh
sudo apt install ./countdown-fx_0.1.0_$(dpkg --print-architecture).deb
```

Homebrew tap と署名付き APT リポジトリは別途公開が必要です。[配布手順](RELEASING.md) を参照してください。

### countdown と入力したい場合

Homebrew の [countdown](https://formulae.brew.sh/formula/countdown) はすでに別のタイマーです。既存コマンドを隠しても問題のない環境だけで、以下の別名を使えます。

```sh
# bash / zsh
alias countdown=countdown-fx
countdown --newyear -s
```

```powershell
Set-Alias countdown countdown-fx
countdown --newyear -s
```

継続して使うにはシェルの設定ファイルまたは PowerShell の $PROFILE に別名の定義を保存してください。

## Related projects

[antonmedv/countdown](https://github.com/antonmedv/countdown) は時間や時刻を指定できるタイマーです。
[hoangleitvn/newyear-fireworks](https://github.com/hoangleitvn/newyear-fireworks) は新年や旧正月を祝う花火を表示します。
countdown-fx は年中行事の次回日時を計算し、無表示での待機とイベントごとの演出を組み合わせています。

## License

MIT. Go、golang.org/x/sys、golang.org/x/term のライセンスは THIRD_PARTY_LICENSE に記載しています。
