# go_network の音声再生

`music.Data` 1件で「1音＋その後の休み」または「休みだけ」を表します。

## パケットから音を組み立てる

受信側でパケットの種類から音名を決めて `Data.Pitch` に入れます。オクターブ、音符と休符の長さ、付点、臨時記号、強弱は IPv4 Options から復元します。単音の演奏では、組み立てた値を `m.Push(seq, tick, data)` に渡します。

- `music.Do` は 0 です。未対応のパケットがドとして鳴らないよう、音符があるときは音名の対応が見つかったことを確認してください。
- 休符だけなら `NoteDuration` を `music.None` にして `RestDuration` を指定します。再生時に `Pitch` は使いません。

## まず試す

プロジェクトのルートで実行します。デモの前半はドレミファソラシドと1拍の休み、後半は伴奏付きのメロディーです。

```bash
mise exec -- go run ./cmd/musicdemo
mise exec -- go run ./cmd/musicdemo -bpm 90 -wav > demo.wav
mise exec -- go test ./internal/music ./cmd/musicdemo
```

macOS では Core Audio がシステム設定の出力先に再生します。内蔵スピーカーで聴く場合は「システム設定 → サウンド → 出力」で選択します。

同じ Mac で `cmd/sender` から送った音符は、`cmd/receiver` が `lo0` で受信します。単音と音階は120 BPM、`-score` の曲は楽譜の BPM で再生します。[送受信の手順](../../README.md)を参照してください。

Linux での直接再生には PipeWire の `pw-cat` が必要です。`wpctl status` で出力先が `auto_null` だけなら、WAV を別の端末で再生できます。次は Mac のターミナルで実行する例です。

```bash
d=$(mktemp -d) &&
ssh yanbaru@100.116.189.28 'cd ~/code/go_network && ~/.local/bin/mise exec -- go run ./cmd/musicdemo -wav' > "$d/demo.wav" &&
afplay "$d/demo.wav"
```

## 音を予約する

BPM 120 なら四分音符は0.5秒です。次の例はドとソを同時に鳴らします。ドの後に0.5秒休み、その間もソは鳴り続けます。

```go
func example(ctx context.Context) error {
    p, err := music.NewPlayer(120)
    if err != nil {
        return err
    }
    err = p.Enqueue(0, music.Data{
        Pitch: music.Do, Octave: 4, Dynamics: music.MezzoForte,
        NoteDuration: music.Quarter, RestDuration: music.Quarter,
    })
    if err != nil {
        return err
    }
    err = p.Enqueue(1, music.Data{
        Pitch: music.Sol, Octave: 4, Dynamics: music.Piano,
        NoteDuration: music.Half,
    })
    if err != nil {
        return err
    }
    p.Finish()
    return p.Play(ctx)
}
```

## 受信中に再生する

`context` と `go_network/internal/music` を import します。下の例は1つの受信チャンネルから読み、トラック0で順番に演奏します。受信側は送信終了時にチャンネルを閉じます。

```go
func playStream(ctx context.Context, in <-chan music.Data) error {
    p, err := music.NewPlayer(120)
    if err != nil {
        return err
    }
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()
    done := make(chan error, 1)
    go func() { done <- p.Play(ctx) }()
    for {
        select {
        case err := <-done:
            return err
        case d, ok := <-in:
            if !ok {
                p.Finish()
                return <-done
            }
            if err := p.Enqueue(0, d); err != nil {
                cancel()
                <-done
                return err
            }
        }
    }
}
```

- **順番と和音**　同じトラックはキューへの追加順に再生します。同一パートの順序が重要なら1か所で順序を確定してから渡します。別トラックは同じ時間軸で重なります。和音の開始をぴったり揃えるには各パートを `Play` 前に予約します。リアルタイム入力は次の生成ブロックから反映するため、別々に届いた音の開始は自動では揃いません。
- **入力上限**　トラックは 0〜15。各トラックの待ち行列は256件までです。満杯なら `music.ErrQueueFull` を返し、新しい入力を追加しません。複数件をまとめて渡したときもエラーならその一括分は追加されません。
- **終了**　`Finish()` は新規入力を止め、予約分を最後まで流します。途中で止めるには `ctx` をキャンセルします。空のキューは入力待ちとなり無音が続きます。`Play` は1プレイヤーにつき1回だけ呼びます。
- **ファイル向け**　`p.Render(w)` は自動で入力を締め切り、48 kHz・モノラル・符号付き16ビットのリトルエンディアンPCMをヘッダーなしで書き出します。同じプレイヤーで `Play` と併用はできません。WAVヘッダーを付ける例は `cmd/musicdemo/main.go` にあります。

## Data の値

数値は音楽側の定数です。通信上の表現が異なる場合は受信側で変換してください。

| フィールド | 対応 |
|---|---|
| `Pitch` | 0〜6 の順に `Do, Re, Mi, Fa, Sol, La, Si`。0 はド |
| `Octave` | 0〜9。ラ4 は 440 Hz。ド4 は約 261.63 Hz |
| `NoteDuration`、`RestDuration` | 0〜7 の順に `None, Whole, Half, Quarter, Eighth, Sixteenth, ThirtySecond, SixtyFourth` |
| `NoteDotted`、`RestDotted` | それぞれ true で該当する長さの1.5倍 |
| `Accidental` | 0〜2 の順に `Natural, Sharp, Flat`。1音だけに適用 |
| `Dynamics` | 0〜3 の順に `Piano, MezzoPiano, MezzoForte, Forte` |

`Data{RestDuration: music.Quarter}` で1拍休みます。音符と休符が両方 `None` ならエラーです。長い休みは休符だけのデータを続けます。BPM は1〜1000の整数で、四分音符が1拍です。音符ごとにタイマーを使わず、各トラックで端数を持ち越しながらフレーム数を計算します。
