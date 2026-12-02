# Loop Dog Go 版の導入手順

ビルド済みファイルは Git に含めていません。利用者が Go を入れずに導入するには、開発者がビルドした実行ファイルとインストーラーを別途渡してください。インストーラーはダウンロードを行いません。受け取った実行ファイルは信頼できる提供元のものを使ってください。

## ビルド済みファイルを使う人向け

1. Windows・macOS・Linux と、CPU が x64（amd64）か ARM64 かを確認し、対応するビルド済みファイルと、このリポジトリの `install` フォルダーを取得します。WSL・SSH・Dev Container では、VS Code の画面が表示される OS ではなく、フックが実行される接続先の OS と CPU に合わせます。
2. 次のコマンドのパスを実際の場所に置き換えて実行します。指定先のワークスペースは事前に作成してください。

Windows PowerShell:

```powershell
& 'C:\path\to\install\install.ps1' -Binary 'C:\path\to\loop-dog-windows-amd64.exe' -Workspace 'C:\path\to\workspace'
```

macOS / Linux:

```sh
sh /path/to/install/install.sh /path/to/loop-dog-linux-amd64 /path/to/workspace
```

3. VS Code でワークスペースを信頼し、Session Target に Copilot を選択します。Agent Customizations の Hooks で `loop-dog-go.json` が有効なことを確認し、新規セッションで README の動作確認を行います。

インストーラーは `.github/hooks/loop-dog-go.json` と `.github/hooks/loop-dog/` を作成し、既存の同名ファイル・フォルダーは上書きしません。削除する際はこの2つを手動で削除してください。更新は旧ファイルを削除またはバックアップしてから再インストールします。Git で共有する場合は実行ファイルの扱いをチームで決めてください。

このワークスペースには設定ファイルが残っているため、インストーラーを再実行せず、実行ファイルを配置して設定を有効にします。例えば Windows x64 で `loop-dog/` ディレクトリからビルドした場合、ワークスペースのルートから以下を実行します。

```powershell
Copy-Item 'loop-dog/dist/loop-dog-windows-amd64.exe' '.github/hooks/loop-dog/loop-dog.exe'
Rename-Item '.github/hooks/loop-dog-go.json.disabled' 'loop-dog-go.json'
```

配置するファイルはフックを実行する環境に合わせてください。残っている設定は Windows 用です。ほかの環境では、この設定を削除または退避し、`.github/hooks/loop-dog/` の設定をバックアップしてから、環境に合ったインストーラーを使ってください。

## 繰り返し回数の設定

インストール後、`.github/hooks/loop-dog/config.json` を編集します。例えば、同一の操作列を **4 周**したときに検知するには次のようにします。

```json
{
  "repeatCount": 4
}
```

`repeatCount` は 2〜200 の整数で、初回も含む周回数です。1回のコマンドを4回繰り返す場合も、3件のコマンド列を4周する場合も、4周で判定します。事後フックから結果を取得できる場合は、指定した周回の完了後、**次のツール呼び出し**を拒否します。結果を取得できず入力だけで判定する場合は、指定した周回の最後の呼び出しを拒否します。

設定ファイルがない場合や `{}` の場合は従来どおり、周期が1〜2件なら3周、3件以上なら2周で判定します。不正な値や読み取りエラーは stderr に警告し、従来の既定値を使います。履歴は直近200件のため、検知できる周期の最大長は `floor(200 / repeatCount)` 件です。設定変更後も既に拒否状態になった子はその状態を保ちます。新しいセッションで動作を確認してください。

別の設定ファイルを使う場合はフック実行環境に `LOOP_DOG_CONFIG` を設定します。

## 開発者向け: ビルドとテスト

Go 1.21 以降を [Go 公式サイト](https://go.dev/doc/install) の手順でインストールします。依存する外部 Go パッケージはありません。`go.mod` がある `loop-dog/` ディレクトリで次を実行します。

```powershell
go test ./...
New-Item -ItemType Directory -Force dist | Out-Null
$env:CGO_ENABLED='0'
$env:GOOS='windows'; $env:GOARCH='amd64'; go build -o dist/loop-dog-windows-amd64.exe ./cmd/loop-dog
$env:GOOS='linux'; $env:GOARCH='amd64'; go build -o dist/loop-dog-linux-amd64 ./cmd/loop-dog
$env:GOOS='darwin'; $env:GOARCH='arm64'; go build -o dist/loop-dog-darwin-arm64 ./cmd/loop-dog
```

必要に応じて `GOOS` と `GOARCH` を変更し、各配布先のバイナリを作成してください。上記の環境変数は現在の PowerShell セッションに残ります。各ターゲットで実行・インストール試験を行い、macOS の配布時には署名や実行許可の要件も確認してください。

状態は一時ディレクトリ `copilot-loop-dog-go` にハッシュのみ保存します。保存先は `LOOP_DOG_STATE_DIR` で変更できます。ループ検知、事後の結果比較、子の終了時の親向け通知の制限は README を参照してください。
