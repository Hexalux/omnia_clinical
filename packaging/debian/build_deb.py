"""Pure-Python Debian .deb packager for omnia-edge (no dpkg-deb required)."""
import io
import os
import tarfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
BIN = ROOT / "dist" / "edge" / "omnia-edge-linux-amd64"
OUT_DIR = ROOT / "dist" / "installers"
PKG = "omnia-edge"
VER = "1.1.0"
ARCH = "amd64"
OUT_DEB = OUT_DIR / f"{PKG}_{VER}_{ARCH}.deb"


def _add_bytes(tf: tarfile.TarFile, name: str, data: bytes, mode: int = 0o644) -> None:
    ti = tarfile.TarInfo(name=name)
    ti.size = len(data)
    ti.mode = mode
    ti.mtime = int(time.time())
    ti.uid = 0
    ti.gid = 0
    ti.uname = "root"
    ti.gname = "root"
    tf.addfile(ti, io.BytesIO(data))


def _ar_entry(name: str, data: bytes) -> bytes:
    header = f"{name:<16}{int(time.time()):<12}{0:<6}{0:<6}{0o100644:<8o}{len(data):<10}`\n".encode("ascii")
    pad = b"\n" if len(data) % 2 == 1 else b""
    return header + data + pad


def build() -> Path:
    if not BIN.exists():
        raise FileNotFoundError(f"Missing binary: {BIN}. Cross-compile cmd/omnia-edge for linux/amd64 first.")

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    bin_bytes = BIN.read_bytes()
    installed_kb = max(1, (len(bin_bytes) + 1023) // 1024)

    control_txt = (
        f"Package: {PKG}\n"
        f"Version: {VER}\n"
        f"Section: utils\n"
        f"Priority: optional\n"
        f"Architecture: {ARCH}\n"
        f"Installed-Size: {installed_kb}\n"
        f"Maintainer: Hexalux <notificaciones@hexalux.mx>\n"
        f"Description: Omnia Clinical Edge offline sync daemon\n"
        f" Lightweight pure-Go daemon with atomic local outbox for clinics and hospitals.\n"
    ).encode("utf-8")

    postinst = (
        "#!/bin/sh\n"
        "set -e\n"
        "mkdir -p /var/lib/omnia-edge /etc/omnia-edge\n"
        "chmod 700 /var/lib/omnia-edge\n"
        "if [ -d /run/systemd/system ]; then\n"
        "  systemctl daemon-reload || true\n"
        "  systemctl enable omnia-edge.service || true\n"
        "fi\n"
        "echo 'Omnia Edge instalado. Edita /etc/omnia-edge/edge.env y ejecuta: sudo systemctl start omnia-edge'\n"
    ).encode("utf-8")

    prerm = (
        "#!/bin/sh\n"
        "set -e\n"
        "if [ -d /run/systemd/system ]; then\n"
        "  systemctl stop omnia-edge.service || true\n"
        "  systemctl disable omnia-edge.service || true\n"
        "fi\n"
    ).encode("utf-8")

    service_unit = (
        "[Unit]\n"
        "Description=Omnia Clinical Edge Sync Daemon\n"
        "After=network-online.target\n"
        "Wants=network-online.target\n\n"
        "[Service]\n"
        "Type=simple\n"
        "EnvironmentFile=-/etc/omnia-edge/edge.env\n"
        "ExecStart=/usr/local/bin/omnia-edge -listen 127.0.0.1:8787 -store /var/lib/omnia-edge/outbox.jsonl\n"
        "Restart=always\n"
        "RestartSec=5\n\n"
        "[Install]\n"
        "WantedBy=multi-user.target\n"
    ).encode("utf-8")

    env_file = (
        "OMNIA_CLOUD_URL=https://omniaclinical.hexalux.mx\n"
        "OMNIA_EDGE_TOKEN=\n"
        "OMNIA_EDGE_DEVICE_ID=debian-clinic-01\n"
    ).encode("utf-8")

    desktop_entry = (
        "[Desktop Entry]\n"
        "Type=Application\n"
        "Name=Omnia Clinical Edge\n"
        "Comment=Estado y sincronizacion offline de Omnia Clinical\n"
        "Exec=xdg-open http://127.0.0.1:8787/edge/health\n"
        "Icon=omnia-edge\n"
        "Terminal=false\n"
        "Categories=Office;Utility;\n"
    ).encode("utf-8")

    icon_path = Path(__file__).resolve().parent / "omnia-edge.png"
    icon_bytes = icon_path.read_bytes() if icon_path.exists() else b""

    # Build control.tar.gz
    ctrl_buf = io.BytesIO()
    with tarfile.open(fileobj=ctrl_buf, mode="w:gz", format=tarfile.GNU_FORMAT) as tf:
        _add_bytes(tf, "./control", control_txt, 0o644)
        _add_bytes(tf, "./postinst", postinst, 0o755)
        _add_bytes(tf, "./prerm", prerm, 0o755)
    ctrl_tgz = ctrl_buf.getvalue()

    # Build data.tar.gz
    data_buf = io.BytesIO()
    with tarfile.open(fileobj=data_buf, mode="w:gz", format=tarfile.GNU_FORMAT) as tf:
        _add_bytes(tf, "./usr/local/bin/omnia-edge", bin_bytes, 0o755)
        _add_bytes(tf, "./etc/systemd/system/omnia-edge.service", service_unit, 0o644)
        _add_bytes(tf, "./etc/omnia-edge/edge.env", env_file, 0o600)
        _add_bytes(tf, "./usr/share/applications/omnia-edge.desktop", desktop_entry, 0o644)
        if icon_bytes:
            _add_bytes(tf, "./usr/share/icons/hicolor/256x256/apps/omnia-edge.png", icon_bytes, 0o644)
    data_tgz = data_buf.getvalue()

    deb_bytes = (
        b"!<arch>\n"
        + _ar_entry("debian-binary", b"2.0\n")
        + _ar_entry("control.tar.gz", ctrl_tgz)
        + _ar_entry("data.tar.gz", data_tgz)
    )
    OUT_DEB.write_bytes(deb_bytes)
    print(f"OK {OUT_DEB} ({len(deb_bytes) / (1024*1024):.2f} MB)")
    return OUT_DEB


if __name__ == "__main__":
    build()
