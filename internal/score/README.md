# 単音の楽譜を順次再生する

1件で「1音＋その後の休み」または「休みだけ」を表す。単音なのでトラック番号や和音用の配列は不要。ネットワークの送受信とバイト列への変換は含まない。

## Ryzen PC で試す

```bash
cd ~/code/go_network
mise exec -- go run ./cmd/musicdemo -score cmd/musicdemo/melody.json -events
mise exec -- go run ./cmd/musicdemo -score cmd/musicdemo/melody.json
mise exec -- go run ./cmd/musicdemo -score cmd/musicdemo/melody.json -wav > melody.wav
```

上から、送信前のイベント確認、PipeWire への順次再生、WAV 保存。オプションなしの旧デモは引き続き複数パートで鳴る。再生デバイスがないときは WAV を使う。

## 入力例

```json
{
  "version": 1,
  "bpm": 120,
  "events": [
    {"note":"C4","duration":"4","rest":"8"},
    {"note":"D4","duration":"8"},
    {"rest":"4"},
    {"note":"F#4","duration":"4","dynamics":"p"}
  ]
}
```

- 音名は C〜B、任意の # または b、オクターブ0〜9。長さは文字列で 1、2、4、8、16、32、64。末尾のピリオドで付点。強弱は p、mp、mf、f で省略時は mf。
- 四分音符は32 tick、八分音符は16 tick。例の開始位置は0、48、64、96、終了位置は128。BPM 120で2秒。送信側で `score.Parse(r)` が計算する。旧形式の tracks は1本だけなら入力できる。
- 1曲1〜256イベント。テンポは曲中一定で1〜1000 BPM。サンプルの melody.json は8イベント、256 tick、4秒。

## 送信と再生の境界

送信側では `s, err := score.Parse(r)` の成功後、`s.Events` を順番に渡す。1イベントあたりの受け渡し案は次のとおり。各イベントに BPM と EndTick があれば途中からでも開始できる。

| 値 | 役割 |
| --- | --- |
| 演奏ID | 送信側で決める。演奏ごとに別のIDを使い、終了済みのIDは受信側で除外する |
| s.BPM / s.EndTick | 四分音符基準のテンポと曲末の絶対位置 |
| e.Seq / e.Tick | 0始まりの連番と曲頭からの開始位置。両方 uint32 |
| e.Data | 既存の music.Data |

受信側では演奏IDごとに1つだけ `music.NewMelody(bpm, endTick)` を作る。最初のイベントを受け付けたら、別の goroutine で `Play` を1回開始し、後続イベントを同じインスタンスへ渡す。

```go
m, err := music.NewMelody(bpm, endTick)
if err != nil { return err }
if err := m.Push(first.Seq, first.Tick, first.Data); err != nil { return err }
done := make(chan error, 1)
go func() { done <- m.Play(ctx) }()
```

以降は `m.Push(e.Seq, e.Tick, e.Data)` を呼ぶ。受信ループでは `done` も監視する。曲末に自動終了し、中断する場合は ctx をキャンセルする。受信ごとにプレイヤーを作り直したり、音価分だけ受信を止めたりしない。

| 状態 | 動作 |
| --- | --- |
| 最初の有効なイベント | その Tick を起点にする。先頭が欠落・逆転すると途中から始まる。先頭の明示的な休符は再現する |
| 順序逆転・重複 | 未生成の区間なら並べ替える。予約済みの同じイベントは1回だけ鳴る |
| 欠落 | その時間は無音。後続は本来の位置で開始。最終音が欠けても EndTick で終了 |
| ErrLate / ErrEarly | 生成済みか150 msより先。今回は破棄し、後続を受け付ける |
| ErrConflict | 同じ連番の内容違い、時間の重なり、連番と時刻の矛盾。入力を拒否して既存の予約を維持 |
| ErrFinished | 演奏終了。新しい演奏IDのときだけ作り直す |

デモの送信タイミングは曲頭から `max(0, Tick × 60000 / (32 × BPM) − 50)` ミリ秒後。150 ms は予約できる範囲で、開始前の待ち時間は設けない。発音期限は PCM 生成位置で判定する。約20 msの生成先読みやデバイス遅延があり、通信環境に合わせた調整は未実施。
