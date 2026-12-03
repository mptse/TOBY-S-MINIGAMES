const SOUND_PREFERENCE_KEY = "tobys-ui-sound";

let audioContext: AudioContext | null = null;

export function isSoundEnabled(): boolean {
  return localStorage.getItem(SOUND_PREFERENCE_KEY) !== "off";
}

export function setSoundEnabled(enabled: boolean): void {
  localStorage.setItem(SOUND_PREFERENCE_KEY, enabled ? "on" : "off");
}

export function playClickSound(): void {
  if (!isSoundEnabled() || typeof window.AudioContext === "undefined") return;

  audioContext ??= new window.AudioContext();
  const context = audioContext;

  const playTone = (): void => {
    const oscillator = context.createOscillator();
    const volume = context.createGain();
    const startedAt = context.currentTime;

    oscillator.type = "sine";
    oscillator.frequency.setValueAtTime(760, startedAt);
    oscillator.frequency.exponentialRampToValueAtTime(520, startedAt + 0.04);
    volume.gain.setValueAtTime(0.0001, startedAt);
    volume.gain.exponentialRampToValueAtTime(0.08, startedAt + 0.004);
    volume.gain.exponentialRampToValueAtTime(0.0001, startedAt + 0.045);
    oscillator.connect(volume);
    volume.connect(context.destination);
    oscillator.start(startedAt);
    oscillator.stop(startedAt + 0.05);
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
