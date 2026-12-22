# go_network

IPv4 の Protocol 番号で音名を、IPv4 オプションでオクターブや長さ、強弱を伝えます。

## Mac 内でドレミファソラシドを鳴らす

ターミナルを2つ開き、両方ともプロジェクトのルートで実行します。

**1. 受信を開始する**

`lo0` のキャプチャに管理者権限が必要な場合は、ビルドした受信コマンドを `sudo` で起動します。

```sh
d=$(mktemp -d) &&
mise exec -- go build -o "$d/receiver" ./cmd/receiver &&
sudo "$d/receiver"
```

パスワードを入力して受信待ちになったら、最初のターミナルを開いたままにします。音を出さずに確認するには `sudo "$d/receiver" -play=false` を使います。

**2. 別のターミナルから送る**

レ以外の音は Raw Socket を使うため、送信側もビルドしてから管理者権限で実行します。

```sh
d=$(mktemp -d) &&
mise exec -- go build -o "$d/sender" ./cmd/sender &&
sudo "$d/sender" -scale
```

`-scale` は C4 から C5 まで四分音符を0.5秒間隔で8件送ります。受信側の Protocol は順に `6 17 1 2 47 89 132 6` です。受信を終了するには最初のターミナルで Ctrl+C を押します。

1音ずつ送る場合は、同じターミナルで音名を指定します。

```sh
sudo "$d/sender" -note do
```

| 音 | `-note` | Protocol | 送信する内容 |
|---|---|---|---|
| ド | do | 6 | TCP SYN |
| レ | re | 17 | UDP（空のデータグラム） |
| ミ | mi | 1 | ICMP Echo Reply |
| ファ | fa | 2 | [IGMPv2 Membership Report](https://www.rfc-editor.org/rfc/rfc2236.html#section-2) |
| ソ | sol | 47 | GRE 内に IPv4 と ICMP Echo Reply |
| ラ | la | 89 | [OSPFv2 Hello](https://www.rfc-editor.org/rfc/rfc2328.html#appendix-A.3.2) |
| シ | si | 132 | [SCTP INIT](https://www.rfc-editor.org/rfc/rfc9260.html#section-3.3.2) |

全音とも送信先は `127.0.0.1` です。各プロトコルの形式を使うローカル実験用で、TCP 接続の確立やマルチキャストへの参加、経路交換は行いません。

**従来の UDP 送信**

引数を省くとレ（D4）を1回送ります。送信側に管理者権限は不要です。

```sh
mise exec -- go run ./cmd/sender
```

受信ログの例です。

```text
Protocol: 17, Music Data: {Pitch:1 Octave:4 NoteDuration:3 RestDuration:0 Accidental:0 NoteDotted:false RestDotted:false Dynamics:2}
```

送信側は `127.0.0.1` に開いた自分の一時ポートへ、空の UDP データグラムを1件送ります。受信側は `lo0` で IPv4 ヘッダーを読み取るため、ポート番号の指定は不要です。

- IPv4 オプションは `1e 04 46 02` です。先頭の2バイトは種類30と長さ4、残りはオクターブ4、四分音符、休符なし、強弱 mf を表します。
- 受信側は macOS では標準出力デバイスで再生し、Linux では表示のみです。Linux で再生する場合は `-play` を付けます。

受信ログが出ても音が聞こえないときは、`mise exec -- go run ./cmd/musicdemo` で[音声出力](internal/music/README.md)を単独で確認できます。
