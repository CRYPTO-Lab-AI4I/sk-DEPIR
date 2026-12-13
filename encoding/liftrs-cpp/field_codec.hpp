#pragma once

// Portable five-byte little-endian conversion, independent of field arithmetic.
// All validation precedes destination writes; loops allocate nothing and cannot
// fail after validation. C++ optimization removes per-word Go slice bounds checks.
namespace liftrs_field_codec {
void admit(const uint8_t *raw, const uint64_t *words, size_t count, unsigned bits) {
  if (bits < 33 || bits > 40 || count > SIZE_MAX / 8 ||
      (count && (!raw || !words)))
    throw std::runtime_error("invalid field codec extent/bits");
  if (!count) return;
  const auto a = reinterpret_cast<uintptr_t>(raw), b = reinterpret_cast<uintptr_t>(words);
  if (b % alignof(uint64_t) || (a <= b ? b - a < 5 * count : a - b < 8 * count))
    throw std::runtime_error("field codec alignment/overlap");
}
}

extern "C" int liftrs_field40_decode(const uint8_t *raw, uint64_t *words,
    size_t count, unsigned bits, char *error, size_t capacity) {
  try {
    liftrs_field_codec::admit(raw, words, count, bits);
    if (bits < 40) {
      uint8_t bad = 0;
      for (size_t j = 0; j < count; ++j) bad |= raw[5*j+4] >> (bits-32);
      if (bad) throw std::runtime_error("field nonzero padding bits");
    }
    for (size_t j = 0; j < count; ++j) {
      const auto p = raw + 5*j;
      words[j] = uint64_t(p[0]) | (uint64_t(p[1]) << 8) | (uint64_t(p[2]) << 16) |
                 (uint64_t(p[3]) << 24) | (uint64_t(p[4]) << 32);
    }
    return 0;
  } catch (const std::exception &e) { fail(error, capacity, e.what()); return 1; }
}

extern "C" int liftrs_field40_encode(const uint64_t *words, uint8_t *raw,
    size_t count, unsigned bits, char *error, size_t capacity) {
  try {
    liftrs_field_codec::admit(raw, words, count, bits);
    uint64_t bad = 0;
    for (size_t j = 0; j < count; ++j) bad |= words[j] >> bits;
    if (bad) throw std::runtime_error("field value exceeds storage bits");
    for (size_t j = 0; j < count; ++j) {
      const auto value = words[j];
      auto p = raw + 5*j;
      p[0] = uint8_t(value); p[1] = uint8_t(value >> 8); p[2] = uint8_t(value >> 16);
      p[3] = uint8_t(value >> 24); p[4] = uint8_t(value >> 32);
    }
    return 0;
  } catch (const std::exception &e) { fail(error, capacity, e.what()); return 1; }
}
