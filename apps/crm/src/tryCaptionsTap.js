/* global AudioWorkletProcessor, registerProcessor, sampleRate */
// The audio tap for trying captions (TryCaptions.jsx), run on the browser's audio thread: it hands the page each channel in blocks
// of about 85 ms (4096 frames at 48 kHz), and plays the audio through when asked (the sample call is heard, the microphone is not).
const BLOCK = 4096;

class TryCaptionsTap extends AudioWorkletProcessor {
  constructor(options) {
    super();
    this.play = Boolean(options.processorOptions?.play);
    this.channels = options.processorOptions?.channels || 1;
    this.blocks = Array.from({ length: this.channels }, () => new Float32Array(BLOCK));
    this.filled = 0;
  }

  process(inputs, outputs) {
    const input = inputs[0] || [];
    const output = outputs[0] || [];
    if (this.play) for (let c = 0; c < output.length; c++) if (input[c]) output[c].set(input[c]);
    const frames = input[0]?.length || 0;
    for (let at = 0; at < frames; ) {
      const take = Math.min(frames - at, BLOCK - this.filled);
      for (let c = 0; c < this.channels; c++) this.blocks[c].set((input[c] || input[0]).subarray(at, at + take), this.filled);
      this.filled += take;
      at += take;
      if (this.filled === BLOCK) {
        this.port.postMessage({ channels: this.blocks.map(block => block.slice()), rate: sampleRate });
        this.filled = 0;
      }
    }
    return true;
  }
}

registerProcessor("try-captions-tap", TryCaptionsTap);
