#!/usr/bin/env python3
from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import sys
import time
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
VENV_DIR = ROOT / ".venv"
ENV_FILE = ROOT / ".env"
ENV_EXAMPLE = ROOT / ".env.example"


def run(cmd: list[str], cwd: Path | None = None, check: bool = True) -> int:
    shown = " ".join(cmd)
    location = str(cwd or ROOT)
    print(f"\n$ ({location}) {shown}")
    result = subprocess.run(cmd, cwd=str(cwd or ROOT), check=False)
    if check and result.returncode != 0:
        raise SystemExit(result.returncode)
    return result.returncode


def command_exists(name: str) -> bool:
    return shutil.which(name) is not None


def ensure_required_commands() -> None:
    missing: list[str] = []
    for cmd in ["docker", "npm"]:
        if not command_exists(cmd):
            missing.append(cmd)

    if not command_exists("python3"):
        missing.append("python3")

    compose_ok = subprocess.run(["docker", "compose", "version"], check=False, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0
    if not compose_ok:
        missing.append("docker compose")

    if missing:
        print("Missing required commands:", ", ".join(missing))
        print("Install them first, then re-run this script.")
        raise SystemExit(1)


def ensure_env_file() -> None:
    if ENV_FILE.exists():
        print(".env already exists")
        return
    if not ENV_EXAMPLE.exists():
        print(".env.example not found")
        raise SystemExit(1)
    shutil.copy2(ENV_EXAMPLE, ENV_FILE)
    print("Created .env from .env.example")


def ensure_python_deps() -> None:
    if not VENV_DIR.exists():
        run(["python3", "-m", "venv", str(VENV_DIR)])

    venv_python = VENV_DIR / "bin" / "python"
    run([str(venv_python), "-m", "pip", "install", "--upgrade", "pip"])
    run([str(venv_python), "-m", "pip", "install", "-r", "requirements.txt"])


def ensure_frontend_deps() -> None:
    frontend = ROOT / "frontend"
    lock = frontend / "package-lock.json"
    if lock.exists():
        run(["npm", "ci"], cwd=frontend)
    else:
        run(["npm", "install"], cwd=frontend)


def ensure_optional_lang_deps() -> None:
    if command_exists("go"):
        run(["go", "mod", "download"], cwd=ROOT / "backend" / "api", check=False)
    else:
        print("go not found, skipping go mod download")

    if command_exists("cargo"):
        run(["cargo", "fetch"], cwd=ROOT / "backend" / "core", check=False)
    else:
        print("cargo not found, skipping cargo fetch")


def wait_http(name: str, url: str, timeout: int = 180) -> bool:
    start = time.time()
    while time.time() - start < timeout:
        try:
            with urllib.request.urlopen(url, timeout=5) as resp:
                if 200 <= resp.status < 500:
                    print(f"{name} ready: {url} ({resp.status})")
                    return True
        except Exception:
            time.sleep(2)
    print(f"{name} not ready in {timeout}s: {url}")
    return False


def start_stack() -> None:
    run(["docker", "compose", "up", "-d", "--build"])
    run(["docker", "compose", "run", "--rm", "db-init"])


def stop_stack() -> None:
    run(["docker", "compose", "down"])


def show_status() -> None:
    run(["docker", "compose", "ps"], check=False)


def verify_services() -> None:
    checks = [
        ("Frontend", "http://localhost:3000"),
        ("API", "http://localhost:8080/healthz"),
        ("AI", "http://localhost:8001/healthz"),
    ]
    results = [wait_http(name, url) for name, url in checks]
    if all(results):
        print("\nORA ERP stack is up.")
    else:
        print("\nSome services are not healthy yet. Check: docker compose logs -f")


def start_all(skip_installs: bool = False) -> None:
    ensure_required_commands()
    ensure_env_file()

    if not skip_installs:
        ensure_python_deps()
        ensure_frontend_deps()
        ensure_optional_lang_deps()

    start_stack()
    show_status()
    verify_services()


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Install dependencies and run ORA ERP")
    sub = parser.add_subparsers(dest="command")

    up = sub.add_parser("up", help="Install deps and start full stack")
    up.add_argument("--skip-installs", action="store_true", help="Skip pip/npm/go/cargo installs")

    sub.add_parser("stop", help="Stop all containers")
    sub.add_parser("status", help="Show docker compose status")

    parser.set_defaults(command="up", skip_installs=False)
    return parser.parse_args()


def main() -> None:
    os.chdir(ROOT)
    args = parse_args()

    if args.command == "up":
        start_all(skip_installs=args.skip_installs)
    elif args.command == "stop":
        stop_stack()
    elif args.command == "status":
        show_status()


if __name__ == "__main__":
    main()
