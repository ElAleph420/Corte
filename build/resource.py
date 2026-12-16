"""Pack application resources as a Windows/AMD64 COFF object for the Go linker."""

from pathlib import Path
from struct import pack, pack_into

icons = {
    i: (n, Path(f"build/{n}.png").read_bytes())
    for i, n in enumerate((16, 24, 32, 48, 64, 128, 256), 1)
}
manifest = b"""<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
<assemblyIdentity type="win32" name="Corte.Local" version="1.0.0.0" processorArchitecture="amd64"/>
<description>Corte</description>
<trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo>
</assembly>"""
group = pack("<HHH", 0, 1, len(icons)) + b"".join(
    pack("<BBBBHHIH", n % 256, n % 256, 0, 0, 1, 32, len(data), i)
    for i, (n, data) in icons.items()
)
tree = {
    3: {i: {1033: data} for i, (_, data) in icons.items()},
    14: {1: {1033: group}},
    24: {1: {1033: manifest}},
}
data = bytearray()
leaves = []


def write(tree):
    at = len(data)
    data.extend(pack("<IIHHHH", 0, 0, 0, 0, 0, len(tree)) + bytes(8 * len(tree)))
    for i, (k, v) in enumerate(tree.items()):
        offset = len(data)
        if isinstance(v, dict):
            write(v)
            offset |= 0x80000000
        else:
            data.extend(bytes(16))
            leaves.append((offset, v))
        pack_into("<II", data, at + 16 + 8 * i, k, offset)


write(tree)
reloc = bytearray()
for at, v in leaves:
    pack_into("<IIII", data, at, len(data), len(v), 0, 0)
    data.extend(v)
    data.extend(bytes(-len(data) % 4))
    reloc.extend(pack("<IIH", at, 0, 3))
header = pack("<HHIIIHH", 0x8664, 1, 0, 60 + len(data) + len(reloc), 1, 0, 0)
sec = pack(
    "<8sIIIIIIHHI",
    b".rsrc",
    0,
    0,
    len(data),
    60,
    60 + len(data),
    0,
    len(leaves),
    0,
    0x40000040,
)
syms = pack("<8sIHHBBI", b".rsrc", 0, 1, 0, 3, 0, 4)
Path("icon_windows_amd64.syso").write_bytes(header + sec + data + reloc + syms)
