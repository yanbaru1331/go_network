//go:build cgo

package music

/*
#cgo LDFLAGS: -framework AudioToolbox
#include <AudioToolbox/AudioQueue.h>
#include <stdint.h>

extern void musicBufferReady(uintptr_t handle, AudioQueueBufferRef buffer);

static void bufferReady(void *context, AudioQueueRef queue, AudioQueueBufferRef buffer) {
    musicBufferReady((uintptr_t)context, buffer);
}

static OSStatus newOutput(AudioQueueRef *queue, uintptr_t handle, Float64 rate) {
    AudioStreamBasicDescription format = {
        .mSampleRate = rate,
        .mFormatID = kAudioFormatLinearPCM,
        .mFormatFlags = kLinearPCMFormatFlagIsSignedInteger | kLinearPCMFormatFlagIsPacked,
        .mBytesPerPacket = 2,
        .mFramesPerPacket = 1,
        .mBytesPerFrame = 2,
        .mChannelsPerFrame = 1,
        .mBitsPerChannel = 16,
    };
    return AudioQueueNewOutput(&format, bufferReady, (void *)handle, NULL, NULL, 0, queue);
}
*/
import "C"

import (
	"context"
	"fmt"
	"io"
	"runtime/cgo"
	"time"
	"unsafe"
)

const outputBuffers = 4

//export musicBufferReady
func musicBufferReady(handle C.uintptr_t, buffer C.AudioQueueBufferRef) {
	cgo.Handle(handle).Value().(chan C.AudioQueueBufferRef) <- buffer
}

func playPCM(ctx context.Context, mix func([]float64) int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ready := make(chan C.AudioQueueBufferRef, outputBuffers)
	handle := cgo.NewHandle(ready)
	defer handle.Delete()
	var queue C.AudioQueueRef
	if status := C.newOutput(&queue, C.uintptr_t(handle), SampleRate); status != 0 {
		return audioQueueError("open output", status)
	}
	// 同期的に破棄してからコールバックのハンドルを解放する。
	defer C.AudioQueueDispose(queue, 1)
	for range outputBuffers {
		var buffer C.AudioQueueBufferRef
		if status := C.AudioQueueAllocateBuffer(queue, 2*blockSize, &buffer); status != 0 {
			return audioQueueError("allocate buffer", status)
		}
		ready <- buffer
	}

	// バッファが戻ってから次のPCMを生成し、キューを4ブロックに抑える。
	stream := pcmStream{mix: mix}
	queued := 0
	for {
		var buffer C.AudioQueueBufferRef
		select {
		case <-ctx.Done():
			return ctx.Err()
		case buffer = <-ready:
		}
		pcm := unsafe.Slice((*byte)(buffer.mAudioData), 2*blockSize)
		n, err := stream.Read(pcm)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		buffer.mAudioDataByteSize = C.UInt32(n)
		if status := C.AudioQueueEnqueueBuffer(queue, buffer, 0, nil); status != 0 {
			return audioQueueError("enqueue buffer", status)
		}
		queued++
		if queued == outputBuffers {
			if status := C.AudioQueueStart(queue, nil); status != 0 {
				return audioQueueError("start output", status)
			}
		}
	}
	if queued == 0 {
		return nil
	}
	if queued < outputBuffers {
		if status := C.AudioQueueStart(queue, nil); status != 0 {
			return audioQueueError("start output", status)
		}
	}
	if status := C.AudioQueueStop(queue, 0); status != 0 {
		return audioQueueError("drain output", status)
	}
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		var running C.UInt32
		size := C.UInt32(unsafe.Sizeof(running))
		if status := C.AudioQueueGetProperty(queue, C.kAudioQueueProperty_IsRunning, unsafe.Pointer(&running), &size); status != 0 {
			return audioQueueError("check output", status)
		}
		if running == 0 {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func audioQueueError(operation string, status C.OSStatus) error {
	return fmt.Errorf("music: Core Audio: %s: OSStatus %d", operation, status)
}
