const SOUND_PREFERENCE_KEY = "tobys-ui-sound";
const MUSIC_PREFERENCE_KEY = "tobys-background-music";
const MUSIC_NOTES = [523.25, 659.25, 783.99, 659.25, 587.33, 659.25, 783.99, 880, 783.99, 659.25, 587.33, 523.25, 392, 523.25, 659.25, 523.25];
const MUSIC_BASS_NOTES = [130.81, 196, 174.61, 196];
const MUSIC_STEP_MS = 340;

let audioContext: AudioContext | null = null;
let musicGain: GainNode | null = null;
let musicTimer: number | undefined;
let musicStarting = false;
let musicStep = 0;

export function isSoundEnabled(): boolean {
  return localStorage.getItem(SOUND_PREFERENCE_KEY) !== "off";
}

export function setSoundEnabled(enabled: boolean): void {
  localStorage.setItem(SOUND_PREFERENCE_KEY, enabled ? "on" : "off");
}

export function isMusicEnabled(): boolean {
  return localStorage.getItem(MUSIC_PREFERENCE_KEY) === "on";
}

export function setMusicEnabled(enabled: boolean): void {
  localStorage.setItem(MUSIC_PREFERENCE_KEY, enabled ? "on" : "off");
}

function playMusicNote(
  context: AudioContext,
  output: GainNode,
  frequency: number,
  startedAt: number,
  duration: number,
  volume: number,
  type: OscillatorType
): void {
  const oscillator = context.createOscillator();
  const envelope = context.createGain();
  oscillator.type = type;
  oscillator.frequency.setValueAtTime(frequency, startedAt);
  envelope.gain.setValueAtTime(0.0001, startedAt);
  envelope.gain.exponentialRampToValueAtTime(volume, startedAt + 0.025);
  envelope.gain.exponentialRampToValueAtTime(0.0001, startedAt + duration);
  oscillator.connect(envelope);
  envelope.connect(output);
  oscillator.start(startedAt);
  oscillator.stop(startedAt + duration + 0.01);
}

export function startBackgroundMusic(): void {
  if (!isMusicEnabled() || typeof window.AudioContext === "undefined" || musicTimer !== undefined || musicStarting) {
    return;
  }

  audioContext ??= new window.AudioContext();
  const context = audioContext;
  musicStarting = true;

  const beginMusic = (): void => {
    musicStarting = false;
    if (!isMusicEnabled() || musicTimer !== undefined) return;

    const startedAt = context.currentTime;
    const output = context.createGain();
    output.gain.setValueAtTime(0.0001, startedAt);
    output.gain.exponentialRampToValueAtTime(0.11, startedAt + 0.45);
    output.connect(context.destination);
    musicGain = output;
    musicStep = 0;

    const playStep = (): void => {
      const step = musicStep;
      const noteTime = context.currentTime + 0.02;
      playMusicNote(context, output, MUSIC_NOTES[step], noteTime, 0.27, 0.34, "triangle");
      if (step % 4 === 0) {
        playMusicNote(context, output, MUSIC_BASS_NOTES[step / 4], noteTime, 0.58, 0.24, "sine");
      }
      musicStep = (step + 1) % MUSIC_NOTES.length;
    };

    playStep();
    musicTimer = window.setInterval(playStep, MUSIC_STEP_MS);
  };

  if (context.state === "suspended") {
    void context.resume().then(
      beginMusic,
      (error: unknown) => {
        musicStarting = false;
        console.warn("No se pudo activar la música ambiental.", error);
      }
    );
    return;
  }

  beginMusic();
}

export function stopBackgroundMusic(): void {
  if (musicTimer !== undefined) {
    window.clearInterval(musicTimer);
    musicTimer = undefined;
  }
  musicStep = 0;

  if (!musicGain || !audioContext) return;
  const output = musicGain;
  musicGain = null;
  const stoppedAt = audioContext.currentTime;
  output.gain.cancelScheduledValues(stoppedAt);
  output.gain.setValueAtTime(Math.max(output.gain.value, 0.0001), stoppedAt);
  output.gain.exponentialRampToValueAtTime(0.0001, stoppedAt + 0.16);
  window.setTimeout(() => output.disconnect(), 200);
}

export function playClickSound(): void {
  if (!isSoundEnabled() || typeof window.AudioContext === "undefined") return;

  audioContext ??= new window.AudioContext();
  const context = audioContext;

  const playTone = (): void => {
    const startedAt = context.currentTime;
    const master = context.createGain();
    const body = context.createOscillator();
    const bodyVolume = context.createGain();
    const sparkle = context.createOscillator();
    const sparkleVolume = context.createGain();

    master.gain.setValueAtTime(0.0001, startedAt);
    master.gain.exponentialRampToValueAtTime(0.055, startedAt + 0.006);
    master.gain.exponentialRampToValueAtTime(0.0001, startedAt + 0.12);
    master.connect(context.destination);

    body.type = "triangle";
    body.frequency.setValueAtTime(480, startedAt);
    body.frequency.exponentialRampToValueAtTime(880, startedAt + 0.065);
    body.frequency.exponentialRampToValueAtTime(660, startedAt + 0.12);
    bodyVolume.gain.setValueAtTime(0.8, startedAt);
    body.connect(bodyVolume);
    bodyVolume.connect(master);
    body.start(startedAt);
    body.stop(startedAt + 0.125);

    sparkle.type = "sine";
    sparkle.frequency.setValueAtTime(1120, startedAt + 0.015);
    sparkle.frequency.exponentialRampToValueAtTime(1680, startedAt + 0.07);
    sparkleVolume.gain.setValueAtTime(0.0001, startedAt);
    sparkleVolume.gain.exponentialRampToValueAtTime(0.24, startedAt + 0.028);
    sparkleVolume.gain.exponentialRampToValueAtTime(0.0001, startedAt + 0.095);
    sparkle.connect(sparkleVolume);
    sparkleVolume.connect(master);
    sparkle.start(startedAt + 0.015);
    sparkle.stop(startedAt + 0.1);
  };

  if (context.state === "suspended") {
    void context.resume().then(
      playTone,
      (error: unknown) => console.warn("No se pudo activar el sonido de la interfaz.", error)
    );
    return;
  }

  playTone();
}
