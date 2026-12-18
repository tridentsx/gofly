"""Check portable layouts without executing cross-compiled binaries."""
import hashlib
from pathlib import Path
import struct
import tarfile
import zipfile

dist = Path("dist")
checksums = dict(line.split()[::-1] for line in (dist / "checksums.txt").read_text().splitlines())


def check(target, executable, resources, extras):
    archive, = dist.glob(f"GoFly_*_{target}")
    assert hashlib.sha256(archive.read_bytes()).hexdigest() == checksums[archive.name]
    if archive.suffix == ".zip":
        with zipfile.ZipFile(archive) as package:
            files = {f.filename: f.external_attr >> 16 for f in package.infolist() if f.file_size}
            if executable.endswith(".exe"):
                # The GUI subsystem avoids an extra console taskbar button.
                with package.open("GoFly/" + executable) as binary:
                    header = binary.read(4096)
                pe = struct.unpack_from("<I", header, 0x3c)[0]
                assert header[pe:pe + 4] == b"PE\0\0"
                assert struct.unpack_from("<H", header, pe + 24 + 68)[0] == 2, "expected Windows GUI"
    else:
        with tarfile.open(archive) as package:
            files = {f.name: f.mode for f in package if f.isfile() and f.size}

    required = [executable, *extras]
    required.extend(resources + path for path in (
        "game_content/basic.material", "credits.txt", "LICENSE",
        "licenses/third-party/Kaiju-LICENSE.txt", "licenses/third-party/Kaiju-AUTHORS.md",
        "licenses/third-party/NotoEmoji-OFL.txt", "gofly-aa.spv", "gofly-clouds.spv",
        "gofly-aa-clouds.spv", "gofly-ground.spv", "gofly-lake.spv"))
    missing = {"GoFly/" + path for path in required} - files.keys()
    assert not missing, missing
    if not executable.endswith(".exe"):
        assert files["GoFly/" + executable] & 0o111, executable
        for path in extras:
            if path.endswith(("airfield", "GoFly.command")):
                assert files["GoFly/" + path] & 0o111, path
    assert not any(path.endswith((".hdr", ".rgb")) for path in files)
    print("Verified", archive.name)


check("windows_amd64.zip", "GoFly.exe", "", ["airfield.exe"])
check("darwin_arm64.zip", "GoFly.app/Contents/MacOS/GoFly", "GoFly.app/Contents/Resources/",
      ["airfield", "GoFly.command", "GoFly.app/Contents/Info.plist", "GoFly.app/Contents/Resources/GoFly.icns"])
share = Path("desktop/kaiju/icons/linux")
check("linux_amd64.tar.gz", "bin/gofly", "share/gofly/",
      ["bin/airfield"] + [str(path.relative_to(share)) for path in share.rglob("*") if path.is_file()])
