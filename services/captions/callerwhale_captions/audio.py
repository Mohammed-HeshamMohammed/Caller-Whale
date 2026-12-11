"""Phone audio as the carrier streams it: G.711 (PCMU or PCMA), 8 bits a sample, turned into samples from -1 to 1."""

import numpy as np


def _ulaw_table() -> np.ndarray:
    u = ~np.arange(256, dtype=np.uint8)
    sign = u & 0x80
    exponent = (u >> 4).astype(np.int32) & 0x07
    mantissa = u.astype(np.int32) & 0x0F
    magnitude = (((mantissa << 3) + 0x84) << exponent) - 0x84
    return np.where(sign, -magnitude, magnitude).astype(np.int16)


def _alaw_table() -> np.ndarray:
    a = np.arange(256, dtype=np.int32) ^ 0x55
    sign = a & 0x80
    exponent = (a >> 4) & 0x07
    mantissa = a & 0x0F
    magnitude = np.where(exponent == 0, (mantissa << 4) + 8, ((mantissa << 4) + 0x108) << np.maximum(exponent - 1, 0))
    return np.where(sign, magnitude, -magnitude).astype(np.int16)


ULAW = _ulaw_table()
ALAW = _alaw_table()


def samples(payload: bytes, encoding: str) -> np.ndarray:
    """The payload's samples as float32 from -1 to 1. PCMU unless the stream said PCMA; L16 is 16-bit little-endian."""
    encoding = (encoding or "PCMU").upper()
    if encoding == "L16":
        usable = len(payload) - len(payload) % 2
        return np.frombuffer(payload[:usable], dtype="<i2").astype(np.float32) / 32768.0
    table = ALAW if encoding == "PCMA" else ULAW
    return table[np.frombuffer(payload, dtype=np.uint8)].astype(np.float32) / 32768.0
