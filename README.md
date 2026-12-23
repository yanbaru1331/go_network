# go_network

IPv4 の Protocol 番号で音名を、IPv4 オプションでオクターブや長さ、強弱を伝えます。

## 普段の通信を音で聴く

Mac で `en0` を使っている場合は、次のコマンドで受信を開始してブラウザなどで通信します。sender は不要です。

```sh
d=$(mktemp -d) &&
mise exec -- go build -o "$d/receiver" ./cmd/receiver &&
sudo "$d/receiver" -iface en0
```

IPv4 オプションのない通信は、下の対応表に従って TCP はド、UDP はレ、ICMP はミなどの音に変わります。オクターブ4、十六分音符（125ミリ秒）、強さ mp で、同じプロトコルは150ミリ秒に1回まで鳴ります。ログには `[traffic]` が付きます。IPv6 と対応表にないプロトコルは対象外です。

受信インターフェースの既定値は Linux では `lo`、macOS では `lo0` です。Linux では再生を有効にして、例えば `sudo "$d/receiver" -iface eth0 -play` で起動します。終了は Ctrl+C です。

`-mute-traffic` を付けると、IPv4 オプションのない通常通信は `[traffic]` ログだけを残し、音符情報付きの単音や楽譜だけを再生します。通常通信のログも不要なら `-traffic=false` を使います。

## Mac 内で JSON 楽譜を演奏する

ターミナルを2つ開き、両方ともプロジェクトのルートで実行します。楽譜用のパケットを受け取るため、以前の receiver は Ctrl+C で止めてビルドし直してください。

**1. 受信を開始する**

`lo0` のキャプチャに管理者権限が必要な場合は、ビルドした受信コマンドを `sudo` で起動します。

```sh
d=$(mktemp -d) &&
mise exec -- go build -o "$d/receiver" ./cmd/receiver &&
sudo "$d/receiver" -traffic=false
```

付属の sender は `127.0.0.1` 宛てに送るため、既定のループバックで受信します。`-traffic=false` で通常通信を除き、音符情報付きのパケットだけを再生します。受信ログだけを確認するには `-play=false` も付けます。受信待ちになったら、最初のターミナルを開いたままにします。

**2. 別のターミナルから送る**

レ以外の音は Raw Socket を使うため、送信側もビルドしてから管理者権限で実行します。

```sh
d=$(mktemp -d) &&
mise exec -- go build -o "$d/sender" ./cmd/sender &&
sudo "$d/sender" -score examples/twinkle.json
```

[きらきら星](examples/twinkle.json) は100 BPM、42音、28.8秒です。送信側が楽譜をすべて読み込んでから演奏を始めます。受信側は各パケットの BPM を使うため、曲ごとの設定変更は不要です。

短い曲や音階を続けて送る場合は、送信側の同じターミナルで実行します。

```sh
sudo "$d/sender" -score cmd/musicdemo/melody.json
sudo "$d/sender" -scale
```

[短いサンプル](cmd/musicdemo/melody.json) は120 BPM、4秒です。休符、付点、強弱、シャープの書き方は[楽譜の形式](internal/score/README.md)を参照してください。

`-score` のときだけ、音符の IPv4 オプションを4バイトから24バイトに拡張し、演奏ID、BPM、連番、開始 tick、終了 tick を付けます。新しい曲が届くと前の曲から切り替わります。演奏中に送信を止めると、受信済みの音まで鳴り、残りは無音になります。

## 音階と単音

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
