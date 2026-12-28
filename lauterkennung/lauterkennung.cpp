// Lauterkennung: rechnet ein wav2vec2-Modell mit der ONNX Runtime.
//
// Aufruf: lauterkennung MODELL.onnx
//
// Alle Zahlen sind 32 Bit breit, little endian.
//   Eingabe:  Anzahl n, danach n float32 (16 kHz, mono, schon normalisiert)
//   Ausgabe:  Zeitschritte t, Laute v, danach t*v float32 (Logits)
//   Fehler:   0, Länge l, danach l Bytes Text
// Das Programm beantwortet Anfragen, bis die Eingabe endet.
#include <onnxruntime_cxx_api.h>

#include <cstdint>
#include <cstdio>
#include <exception>
#include <stdexcept>
#include <string>
#include <vector>

namespace {

constexpr uint32_t kMinWerte = 400;         // kleinstes Fenster des Modells
constexpr uint32_t kMaxWerte = 16000 * 60;  // eine Minute

bool lies(void* ziel, size_t bytes) {
  return std::fread(ziel, 1, bytes, stdin) == bytes;
}

bool schreibe(const void* quelle, size_t bytes) {
  return std::fwrite(quelle, 1, bytes, stdout) == bytes;
}

bool sendeFehler(const std::string& text) {
  const uint32_t kopf[2] = {0, static_cast<uint32_t>(text.size())};
  return schreibe(kopf, sizeof kopf) && schreibe(text.data(), text.size()) &&
         std::fflush(stdout) == 0;
}

}  // namespace

int main(int argc, char** argv) {
  if (argc != 2) {
    std::fprintf(stderr, "Aufruf: %s MODELL.onnx\n", argv[0]);
    return 2;
  }
  try {
    Ort::Env env(ORT_LOGGING_LEVEL_WARNING, "lauterkennung");
    Ort::SessionOptions optionen;
    Ort::Session sitzung(env, argv[1], optionen);
    if (sitzung.GetInputCount() != 1) {
      throw std::runtime_error("Das Modell muss genau einen Eingang haben");
    }
    Ort::AllocatorWithDefaultOptions speicher;
    const auto eingang = sitzung.GetInputNameAllocated(0, speicher);
    const auto ausgang = sitzung.GetOutputNameAllocated(0, speicher);
    const char* eingaenge[] = {eingang.get()};
    const char* ausgaenge[] = {ausgang.get()};
    const auto ram = Ort::MemoryInfo::CreateCpu(OrtArenaAllocator, OrtMemTypeDefault);

    uint32_t n;
    std::vector<float> ton;
    while (lies(&n, sizeof n)) {
      if (n < kMinWerte || n > kMaxWerte) {
        // Die Werte werden nicht gelesen, danach passt die Eingabe nicht mehr.
        sendeFehler("Die Aufnahme ist zu kurz oder zu lang");
        return 1;
      }
      ton.resize(n);
      if (!lies(ton.data(), n * sizeof(float))) {
        std::fprintf(stderr, "Eingabe ist unvollständig\n");
        return 1;
      }
      try {
        const int64_t form[] = {1, static_cast<int64_t>(n)};
        const auto wert = Ort::Value::CreateTensor<float>(ram, ton.data(), n, form, 2);
        const auto ergebnis =
            sitzung.Run(Ort::RunOptions{nullptr}, eingaenge, &wert, 1, ausgaenge, 1);
        const auto info = ergebnis[0].GetTensorTypeAndShapeInfo();
        const auto masse = info.GetShape();
        if (masse.size() != 3 || masse[0] != 1 || masse[1] < 1 ||
            info.GetElementType() != ONNX_TENSOR_ELEMENT_DATA_TYPE_FLOAT) {
          throw std::runtime_error("Unerwartete Ausgabe des Modells");
        }
        const uint32_t kopf[2] = {static_cast<uint32_t>(masse[1]),
                                  static_cast<uint32_t>(masse[2])};
        if (!schreibe(kopf, sizeof kopf) ||
            !schreibe(ergebnis[0].GetTensorData<float>(),
                      info.GetElementCount() * sizeof(float)) ||
            std::fflush(stdout) != 0) {
          return 1;
        }
      } catch (const std::exception& e) {
        if (!sendeFehler(e.what())) return 1;
      }
    }
    return 0;
  } catch (const std::exception& e) {
    std::fprintf(stderr, "lauterkennung: %s\n", e.what());
    return 1;
  }
}
