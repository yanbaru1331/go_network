# go_network

IPv4 の Protocol 番号で音名を、IPv4 オプションでオクターブや長さ、強弱を伝えます。

## Mac 内でレを1音鳴らす

ターミナルを2つ開き、両方ともプロジェクトのルートで実行します。

**1. 受信を開始する**

`lo0` のキャプチャに管理者権限が必要な場合は、ビルドした受信コマンドだけを `sudo` で起動します。

```sh
d=$(mktemp -d) &&
mise exec -- go build -o "$d/receiver" ./cmd/receiver &&
sudo "$d/receiver"
```

パスワードを入力して受信待ちになったら、最初のターミナルを開いたままにします。音を出さずに確認するには `sudo "$d/receiver" -play=false` を使います。

**2. 別のターミナルから送る**

```sh
mise exec -- go run ./cmd/sender
```

送信するたびに、受信側に次の行が出てレ（D4）が0.5秒鳴ります。受信を終了するには最初のターミナルで Ctrl+C を押します。

```text
Protocol: 17, Music Data: {Pitch:1 Octave:4 NoteDuration:3 RestDuration:0 Accidental:0 NoteDotted:false RestDotted:false Dynamics:2}
```

送信側は `127.0.0.1` に開いた自分の一時ポートへ、空の UDP データグラムを1件送ります。受信側は `lo0` で IPv4 ヘッダーを読み取るため、ポート番号の指定は不要です。

- Protocol は `17`（UDP）で音名はレです。現在の送信コマンドはこの1音専用です。
- IPv4 オプションは `1e 04 46 02` です。先頭の2バイトは種類30と長さ4、残りはオクターブ4、四分音符、休符なし、強弱 mf を表します。
- 受信側は macOS では標準出力デバイスで再生し、Linux では表示のみです。Linux で再生する場合は `-play` を付けます。

受信ログが出ても音が聞こえないときは、`mise exec -- go run ./cmd/musicdemo` で[音声出力](internal/music/README.md)を単独で確認できます。
