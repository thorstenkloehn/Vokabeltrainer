// Läuft im Audio-Thread des Browsers und reicht den Ton in Blöcken weiter.
registerProcessor("aufnahme", class extends AudioWorkletProcessor {
  block = new Float32Array(2048);
  n = 0;

  process([eingang]) {
    if (!eingang.length) return true;
    this.block.set(eingang[0], this.n);
    this.n += eingang[0].length;
    if (this.n === this.block.length) {
      this.port.postMessage(this.block);
      this.n = 0;
    }
    return true;
  }
});
