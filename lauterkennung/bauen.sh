#!/bin/sh
# Baut die Lauterkennung. Die ONNX Runtime muss in onnxruntime/ liegen.
set -eu
cd "$(dirname "$0")"
g++ -std=c++20 -O2 -march=x86-64 -Wall -Wextra \
  -isystem onnxruntime/include lauterkennung.cpp -o lauterkennung \
  -Lonnxruntime/lib -lonnxruntime -Wl,-rpath,'$ORIGIN/onnxruntime/lib' \
  -static-libstdc++ -static-libgcc
