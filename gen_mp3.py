import struct

def encode_syncsafe(n):
    result = bytearray(4)
    for i in range(3, -1, -1):
        result[i] = n & 0x7F
        n >>= 7
    return bytes(result)

def id3_frame(fid, text):
    encoded = b'\x00' + text.encode('latin-1')
    return fid.encode() + struct.pack('>I', len(encoded)) + b'\x00\x00' + encoded

frames = (
    id3_frame('TPE1', 'PULSE') +
    id3_frame('TIT2', 'Pulse') +
    id3_frame('TALB', 'Pulse') +
    id3_frame('TRCK', '1')
)

header = b'ID3' + b'\x03\x00' + b'\x00' + encode_syncsafe(len(frames))
mp3_frame = bytes([0xFF, 0xFB, 0x90, 0x00]) + bytes(413)
out = header + frames + mp3_frame

with open('pulse_init.mp3', 'wb') as f:
    f.write(out)

print(f'Written {len(out)} bytes to pulse_init.mp3')
