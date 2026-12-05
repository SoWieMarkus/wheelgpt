"""Packs the Openplanet plugin: info.toml and every .as file under src/ into build/wheelgpt.op.

Run it with `make plugin` from the repository root. Paths inside the archive
always use "/", also on Windows, so Openplanet finds the scripts.
"""

import pathlib
import zipfile

ROOT = pathlib.Path(__file__).resolve().parent
OUT = ROOT / "build" / "wheelgpt.op"


def main() -> None:
    OUT.parent.mkdir(exist_ok=True)
    files = [ROOT / "info.toml", *sorted((ROOT / "src").rglob("*.as"))]
    with zipfile.ZipFile(OUT, "w", zipfile.ZIP_DEFLATED) as op:
        for f in files:
            op.write(f, f.relative_to(ROOT).as_posix())
    print(f"{OUT.relative_to(ROOT.parent).as_posix()}: {len(files)} files")


if __name__ == "__main__":
    main()
