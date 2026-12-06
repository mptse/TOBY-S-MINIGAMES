// Sintetizador Web Audio API ligero (sin archivos externos)
export function createSoundEngine() {
  let ctx = null;
  let muted = false;

  function ensureCtx() {
    if (muted) return null;
    if (!ctx && typeof window !== "undefined") {
      const AudioCtx = window.AudioContext || window.webkitAudioContext;
      if (AudioCtx) ctx = new AudioCtx();
    }
    if (ctx && ctx.state === "suspended") {
      ctx.resume().catch(() => {});
    }
    return ctx;
  }

  function tone(freq, duration, type = "sine", gainVal = 0.12, delay = 0) {
    const audio = ensureCtx();
    if (!audio) return;
    const now = audio.currentTime + delay;
    const osc = audio.createOscillator();
    const gain = audio.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, now);
    gain.gain.setValueAtTime(gainVal, now);
    gain.gain.exponentialRampToValueAtTime(0.001, now + duration);
    osc.connect(gain);
    gain.connect(audio.destination);
    osc.start(now);
    osc.stop(now + duration);
  }

  return {
    setMuted(value) {
      muted = Boolean(value);
    },
    isMuted() {
      return muted;
    },
    playFlip() {
      tone(520, 0.07, "triangle", 0.08);
    },
    playMatch(combo = 1) {
      const boost = Math.min(combo - 1, 5) * 45;
      tone(523 + boost, 0.11, "sine", 0.12, 0);
      tone(659 + boost, 0.15, "sine", 0.12, 0.08);
    },
    playError() {
      tone(240, 0.14, "sawtooth", 0.07, 0);
      tone(190, 0.16, "sawtooth", 0.06, 0.09);
    },
    playWin() {
      const notes = [523.25, 659.25, 783.99, 1046.5];
      notes.forEach((n, idx) => tone(n, 0.22, "triangle", 0.13, idx * 0.1));
    },
    close() {
      if (ctx && typeof ctx.close === "function") {
        ctx.close().catch(() => {});
      }
      ctx = null;
    },
  };
}
