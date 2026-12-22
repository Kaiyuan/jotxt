#!/usr/bin/env python3
"""Generate Windows COFF resource objects (icon, manifest) for JOTXT.

Go automatically links files named rsrc_windows_<arch>.syso from the main
package directory into Windows builds. The generated objects embed the JOTXT
application icon group and an asInvoker application manifest.

Run from the repository root after changing the app icons:

    python3 scripts/gen-winres.py
"""

from __future__ import annotations

import argparse
import struct
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

RT_ICON = 3
RT_GROUP_ICON = 14
RT_MANIFEST = 24
LANG_EN_US = 1033

ICON_FILES = [
    ROOT / "web/assets/icons/jotxt-icon-charcoal-16.png",
    ROOT / "web/assets/icons/jotxt-icon-charcoal-32.png",
    ROOT / "web/assets/icons/jotxt-icon-charcoal-64.png",
    ROOT / "web/assets/icons/jotxt-icon-charcoal-120.png",
    ROOT / "web/assets/icons/jotxt-icon-charcoal-192.png",
    ROOT / "JOTXT_Brand_Kit/app-icons/jotxt-icon-charcoal-256.png",
]

MANIFEST = b"""<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity version="1.0.0.0" processorArchitecture="*" name="JOTXT" type="win32"/>
  <description>JOTXT notes workspace</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
      <supportedOS Id="{1f676c76-80e1-4239-95bb-83d0f6d0da78}"/>
      <supportedOS Id="{4a2f28e3-53b9-4441-ba9c-d69d4a4a6e38}"/>
      <supportedOS Id="{35138b9a-5d96-4fbd-8e2d-a2440225f93a}"/>
    </application>
  </compatibility>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness>
      <longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware>
    </windowsSettings>
  </application>
</assembly>
"""


def png_dimensions(data: bytes) -> tuple[int, int]:
    if len(data) < 24 or data[:8] != b"\x89PNG\r\n\x1a\n" or data[12:16] != b"IHDR":
        raise ValueError("not a PNG image")
    return struct.unpack(">II", data[16:24])


def load_icons() -> list[tuple[int, int, bytes]]:
    icons = []
    for path in ICON_FILES:
        data = path.read_bytes()
        width, height = png_dimensions(data)
        if width != height:
            raise ValueError(f"{path}: icon must be square, got {width}x{height}")
        icons.append((width, height, data))
    icons.sort(key=lambda item: item[0])
    return icons


def group_icon_resource(icons: list[tuple[int, int, bytes]]) -> bytes:
    out = bytearray(struct.pack("<HHH", 0, 1, len(icons)))
    for index, (width, height, data) in enumerate(icons, start=1):
        out += struct.pack(
            "<BBBBHHIH",
            0 if width >= 256 else width,
            0 if height >= 256 else height,
            0,
            0,
            1,
            32,
            len(data),
            index,
        )
    return bytes(out)


def align4(buf: bytearray) -> None:
    while len(buf) % 4:
        buf.append(0)


def build_rsrc_section() -> tuple[bytes, list[int]]:
    icons = load_icons()
    tree: dict[int, dict[int, dict[int, bytes]]] = {}

    def add_resource(type_id: int, name_id: int, data: bytes) -> None:
        tree.setdefault(type_id, {}).setdefault(name_id, {})[LANG_EN_US] = data

    for index, (_, _, data) in enumerate(icons, start=1):
        add_resource(RT_ICON, index, data)
    add_resource(RT_GROUP_ICON, 1, group_icon_resource(icons))
    add_resource(RT_MANIFEST, 1, MANIFEST)

    buf = bytearray()
    data_entries: list[tuple[int, bytes]] = []

    def write_directory(node: dict[int, object]) -> int:
        directory_offset = len(buf)
        entries = sorted(node.items())
        buf.extend(b"\x00" * (16 + 8 * len(entries)))
        records = []
        for entry_id, child in entries:
            if isinstance(child, dict):
                offset = write_directory(child)
                records.append((entry_id, offset))
            else:
                align4(buf)
                data_entry_offset = len(buf)
                buf.extend(b"\x00" * 16)
                data_entries.append((data_entry_offset, child))
                records.append((entry_id, 0x80000000 | data_entry_offset))
        struct.pack_into("<IIHHHH", buf, directory_offset, 0, 0, 0, 0, 0, len(entries))
        for index, (entry_id, offset) in enumerate(records):
            struct.pack_into("<II", buf, directory_offset + 16 + 8 * index, entry_id, offset)
        return directory_offset

    write_directory(tree)
    reloc_offsets = []
    for data_entry_offset, data in data_entries:
        align4(buf)
        data_offset = len(buf)
        buf.extend(data)
        struct.pack_into("<IIII", buf, data_entry_offset, data_offset, len(data), 0, 0)
        reloc_offsets.append(data_entry_offset)
    align4(buf)
    return bytes(buf), reloc_offsets


def build_coff(machine: int, reloc_type: int) -> bytes:
    data, reloc_offsets = build_rsrc_section()
    relocations = b"".join(
        struct.pack("<IIH", offset, 0, reloc_type) for offset in reloc_offsets
    )
    section_symbol = struct.pack("<8sIhHBB", b".rsrc\x00\x00\x00", 0, 1, 0, 3, 0)
    string_table = struct.pack("<I", 4)

    headers_size = 20 + 40
    pointer_raw = headers_size
    pointer_reloc = pointer_raw + len(data)
    pointer_symbol = pointer_reloc + len(relocations)

    coff_header = struct.pack(
        "<HHIIIHH",
        machine,
        1,  # sections
        0,  # timestamp
        pointer_symbol,
        1,  # symbols
        0,  # optional header size
        0,  # characteristics
    )
    section_header = struct.pack(
        "<8sIIIIIIHHI",
        b".rsrc\x00\x00\x00",
        len(data),
        0,
        len(data),
        pointer_raw,
        pointer_reloc,
        0,
        len(reloc_offsets),
        0,
        0x40000040,  # IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ
    )
    return (
        coff_header
        + section_header
        + data
        + relocations
        + section_symbol
        + string_table
    )


def targets() -> dict[Path, bytes]:
    return {
        ROOT / "rsrc_windows_amd64.syso": build_coff(0x8664, 0x0003),
        ROOT / "rsrc_windows_arm64.syso": build_coff(0xAA64, 0x0002),
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--check",
        action="store_true",
        help="verify the committed .syso files are up to date",
    )
    args = parser.parse_args()

    stale = []
    for path, content in targets().items():
        if args.check:
            if not path.exists() or path.read_bytes() != content:
                stale.append(path)
        else:
            path.write_bytes(content)
            print(f"wrote {path.relative_to(ROOT)} ({len(content)} bytes)")
    if stale:
        print("stale Windows resource objects:", ", ".join(str(p.relative_to(ROOT)) for p in stale), file=sys.stderr)
        print("run: python3 scripts/gen-winres.py", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
