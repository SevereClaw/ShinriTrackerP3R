import struct

import brotli


def align(value, step):
    return -(-value // step) * step


class TauriApp:
    """The web files that Tauri embeds in a 64-bit Windows program."""

    def __init__(self, data):
        self.data = bytearray(data)
        if self.data[:2] != b"MZ":
            raise ValueError("this is not a Windows program")
        self.pe = self.read("I", 60)[0]
        self.optional = self.pe + 24
        if self.read("H", self.optional)[0] != 0x20B:
            raise ValueError("this is not a 64-bit program, choose shinri-tracker.exe and not the installer")
        self.table = self.optional + self.read("H", self.pe + 20)[0]
        self.base = self.read("Q", self.optional + 24)[0]
        count = self.read("H", self.pe + 6)[0]
        self.sections = [self.read("8sIIII", self.table + 40 * i) for i in range(count)]
        self.patched = any(section[0].startswith(b".p3r") for section in self.sections)
        self.entries = dict(self.find_assets())

    def read(self, layout, offset):
        return struct.unpack_from("<" + layout, self.data, offset)

    def find_assets(self):
        """Yields each path with the offset of its entry: path pointer, length, data pointer, length."""
        _, _, address, size, start = next(s for s in self.sections if s[0].startswith(b".rdata"))
        end = start + size
        delta = self.base + address - start
        for offset in range(start, end - 32, 8):
            name, name_size, body, body_size = self.read("4Q", offset)
            name -= delta
            body -= delta
            if not (start <= name < end and start <= body < end and 1 < name_size < 200 and 0 < body_size <= end - body):
                continue
            path = bytes(self.data[name : name + name_size])
            if path.startswith(b"/") and b"." in path and path.isascii():
                try:
                    brotli.decompress(bytes(self.data[body : body + body_size]))
                except brotli.error:
                    continue
                yield path.decode(), (offset, body, body_size)

    def text(self, path):
        _, body, size = self.entries[path]
        return brotli.decompress(bytes(self.data[body : body + size])).decode()

    def replace(self, files):
        """Returns the program with the files in a new section. The loader already relocates their pointers."""
        data = bytearray(self.data)
        count = len(self.sections)
        section_step, file_step = self.read("II", self.optional + 32)
        header = self.table + 40 * count
        if header + 40 > self.read("I", self.optional + 60)[0]:
            raise ValueError("there is no room for another section")
        address = align(max(s[2] + max(s[1], s[3]) for s in self.sections), section_step)
        start = align(len(data), file_step)

        blob = bytearray()
        for path, text in files.items():
            packed = brotli.compress(text.encode(), quality=11, lgwin=22)
            struct.pack_into("<QQ", data, self.entries[path][0] + 16, self.base + address + len(blob), len(packed))
            blob += packed + bytes(-len(packed) % 16)

        size = align(len(blob), file_step)
        readable_data = 0x40000040
        struct.pack_into("<8sIIIIIIHHI", data, header, b".p3r", len(blob), address, size, start, 0, 0, 0, 0, readable_data)
        struct.pack_into("<H", data, self.pe + 6, count + 1)
        struct.pack_into("<I", data, self.optional + 8, self.read("I", self.optional + 8)[0] + size)
        struct.pack_into("<I", data, self.optional + 56, align(address + len(blob), section_step))
        struct.pack_into("<I", data, self.optional + 64, 0)
        return bytes(data + bytes(start - len(data)) + blob + bytes(size - len(blob)))
