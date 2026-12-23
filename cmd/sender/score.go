package main

import (
	"fmt"
	"os"
	"time"

	"go_network/internal/music"
	"go_network/internal/packet"
	"go_network/internal/score"
)

func sendScore(path string, emit func(music.Data, packet.Timing) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	s, err := score.Parse(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	// 連番と開始tickは単調増加。末尾が収まらなければ1音も送らない。
	last := s.Events[len(s.Events)-1]
	timing := packet.Timing{BPM: s.BPM, Seq: last.Seq, Tick: last.Tick}
	if err := timing.Validate(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	// 曲頭からの絶対時刻で待ち、各イベントの処理時間を次の拍へ持ち越さない。
	offset := func(tick uint32) time.Duration {
		return time.Duration(tick) * time.Minute / time.Duration(s.BPM*music.TicksPerBeat)
	}
	fmt.Printf("%s: %d BPM, %d events, %s\n", path, s.BPM, len(s.Events), offset(s.EndTick))
	start := time.Now()
	for _, e := range s.Events {
		// music.Melody の予約範囲内で、受信と PCM 生成のために50ms先行する。
		time.Sleep(time.Until(start.Add(offset(e.Tick) - 50*time.Millisecond)))
		timing.Seq, timing.Tick = e.Seq, e.Tick
		if err := emit(e.Data, timing); err != nil {
			return fmt.Errorf("seq=%d tick=%d: %w", e.Seq, e.Tick, err)
		}
		fmt.Printf("Sent seq=%d tick=%d %+v\n", e.Seq, e.Tick, e.Data)
	}
	// 直後に次の曲を実行しても終端の音・休符を切らない。
	time.Sleep(time.Until(start.Add(offset(s.EndTick))))
	return nil
}
