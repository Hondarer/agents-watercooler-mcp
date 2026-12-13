"""Validate machine-specific settings before accessing an installation."""

import json
import re
from pathlib import Path


def validate(data):
    required = {
        "production",
        "win_dev",
        "wsl_dev",
        "distro",
        "keep",
        "windows_sha256",
        "linux_sha256",
        "disposable",
    }
    if set(data) != required:
        raise ValueError("Unexpected or missing deployment setting")
    ports = [data[k] for k in ("production", "win_dev", "wsl_dev")]
    if (
        any(type(p) is not int or not 1024 <= p <= 65535 for p in ports)
        or len(set(ports)) != 3
    ):
        raise ValueError("Supply three distinct ports from 1024 through 65535")
    if not re.fullmatch(r"[\w][\w. -]*", data["distro"]):
        raise ValueError("Invalid distribution name")
    if (
        type(data["keep"]) is not int
        or data["keep"] < 1
        or type(data["disposable"]) is not bool
    ):
        raise ValueError("Invalid retention or trial policy")
    for key in ("windows_sha256", "linux_sha256"):
        if not re.fullmatch("[a-f0-9]{64}", data[key]):
            raise ValueError("Invalid SHA-256")
    return data


def config():
    return validate(
        json.loads(Path(__file__).with_name("site.json").read_text(encoding="utf8"))
    )
