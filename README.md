# countshow

Celebrate in the terminal with a countdown, fireworks, snow, balloons, bats or hearts.
Windows / macOS / Linux · x86-64 / ARM64

![年越し直前の3秒と花火のプレビュー](demo.gif)

[5種類の演出をまとめて見る](events.gif)

## 今すぐ試す

Go 1.23 以降があれば、ソースのルートで次を実行します。

```sh
go run . --demo
go install .
```

インストール先は `GOBIN`、未設定なら通常は `$(go env GOPATH)/bin` です。PATH に追加してください。

```sh
countshow --newyear             # 次の元日 0:00 に花火
countshow --newyear -s          # その時刻まで何も表示しない
countshow --christmas --demo    # 5秒後にツリーと雪
countshow --birthday 07-15      # 7月15日にケーキと風船
countshow --halloween           # 10月31日にカボチャとコウモリ
countshow --valentine           # 2月14日にハート
countshow --in 30s              # 30秒後に花火
countshow --in 0 --length 20s   # 今すぐ20秒間の花火
countshow --at 2030-01-01T00:00:00+09:00
```

年中行事は端末のローカル時刻で、次に来る指定日の午前0時が対象です。2月29日は次のうるう年まで待ちます。
`--demo`、`--in`、`--at` はいずれか一つを指定するとイベント日時を上書きします。
年越しデモでは翌年を表示し、日時指定では対象のローカル年を表示します。
誕生日のプレビューにも日付が必要です（例 `--birthday 07-15 --demo`）。

- 通常は最後の10秒で数字が大きくなります。演出は標準で12秒間です。
- `-s` は前景で無表示のまま待機します。端末を開いたままにしてください。PCがスリープしていれば復帰後に開始します。中断は Ctrl+C です。
- Windows Terminal などの ANSI 対応端末を推奨します。80桁×24行以上で見やすくなります。
- `NO_COLOR=1` で色をオフにできます。`--plain`、非対話出力、非対応端末では予定時刻とお祝いの文だけを出力します。`-s` ならお祝いの文だけです。

## 使い方を調べる

```sh
countshow                 # 引数なしでも一覧を表示
countshow help            # -h、--help でも同じ
countshow help birthday   # 誕生日の指定方法と実行例
countshow help -s         # 無表示で待つ方法
countshow --license       # MIT ライセンス本文
```

`countshow --newyaer` と入力すると、候補として `--newyear` を表示します。
`--birthday` の日付が抜けている場合は `countshow --birthday 07-15 --demo` のような実行例を表示します。
候補を自動実行することはありません。入力エラーは標準エラー出力に表示し、終了コード 2 を返します。

ヘルプやエラーメッセージは端末の言語設定にかかわらず英語で表示します。

~~~console
$ countshow --newyaer
Unknown option "--newyaer".
Did you mean --newyear?
See all options with countshow --help
~~~

## 配布版からインストール

GitHub Releases に公開されたら、OS と CPU に合うファイルを選んでください。Intel / AMD は amd64、Apple Silicon は arm64 です。Go の導入は不要です。

- **Windows** では `countshow_windows_amd64.zip` または arm64 版を展開し、PowerShell から `.\countshow.exe --demo` を実行します。常用する場合は展開先を PATH に追加します。
- **macOS / Linux** では darwin / linux の tar.gz を展開し、`./countshow --demo` を実行します。バイナリは未署名です。macOS のダウンロード制限を受ける場合はソースからビルドできます。
- **Debian / Ubuntu** ではダウンロードした deb を指定します。例は v0.2.1 向けです。

```sh
sudo apt install ./countshow_0.2.1_$(dpkg --print-architecture).deb
```

Homebrew tap と署名付き APT リポジトリは別途公開が必要です。[配布手順](RELEASING.md) を参照してください。

### countdown と入力したい場合

Homebrew の [countdown](https://formulae.brew.sh/formula/countdown) はすでに別のタイマーです。既存コマンドを隠しても問題のない環境だけで、以下の別名を使えます。

```sh
# bash / zsh
alias countdown=countshow
countdown --newyear -s
```

```powershell
Set-Alias countdown countshow
countdown --newyear -s
```

継続して使うにはシェルの設定ファイルまたは PowerShell の $PROFILE に別名の定義を保存してください。

## Related projects

[antonmedv/countdown](https://github.com/antonmedv/countdown) は時間や時刻を指定できるタイマーです。
[hoangleitvn/newyear-fireworks](https://github.com/hoangleitvn/newyear-fireworks) は新年や旧正月を祝う花火を表示します。
countshow は年中行事の次回日時を計算し、無表示での待機とイベントごとの演出を組み合わせています。

## License

[MIT License](LICENSE) を採用しています。再配布の際は著作権表示とライセンス本文を同梱してください。Go、golang.org/x/sys、golang.org/x/term のライセンスは THIRD_PARTY_LICENSE に記載しています。
