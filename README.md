# go_network

IPv4 パケットの種類に応じて、TCP ならド、UDP ならレ、ICMP ならミが鳴ります。オクターブや音の長さ、強弱は IPv4 オプションで指定できます。

## ビルド

```sh
go build -o bin/ ./cmd/receiver ./cmd/sender
```

## 通信を聴く

macOS で `en0` を使う場合の例です。起動後にブラウザでページを開くと、通信に合わせて音が鳴ります。

```sh
sudo ./bin/receiver -iface en0
```

Linux では使用するインターフェース名に変え、`-play` を付けます。再生には PipeWire の `pw-cat` が必要です。

## JSON 楽譜を演奏する

同じマシンでターミナルを2つ開きます。片方で `receiver` を起動し、通常の通信は `-traffic=false` で除外します。

```sh
sudo ./bin/receiver -traffic=false
```

もう片方から[サンプル楽譜](cmd/musicdemo/melody.json)を送ります。

```sh
sudo ./bin/sender -score cmd/musicdemo/melody.json
```

`-score` の代わりに `-scale` で音階、`-note do` でドを1音だけ送れます。

[楽譜の書き方](internal/score/README.md) · [音声再生](internal/music/README.md)
