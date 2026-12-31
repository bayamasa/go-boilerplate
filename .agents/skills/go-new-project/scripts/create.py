"""Export the committed boilerplate into a new Go module."""

import argparse
import io
from pathlib import Path
import subprocess
import zipfile

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("destination", type=Path)
parser.add_argument("module")
args = parser.parse_args()
dest = args.destination.resolve()
if dest.exists() and (not dest.is_dir() or any(p.name != ".git" for p in dest.iterdir())):
    parser.error("destination must be empty except for .git")

repo = Path(__file__).resolve().parents[4]
archive = subprocess.check_output(
    ["git", "archive", "--format=zip", "HEAD", "--", ".",
     ":(exclude).agents/skills/go-new-project", ":(exclude).github/workflows/release.yml"],
    cwd=repo,
)
with zipfile.ZipFile(io.BytesIO(archive)) as template:
    template.extractall(dest)

subprocess.run(["go", "mod", "edit", "-module=" + args.module], cwd=dest, check=True)
for path in dest.rglob("*.go"):
    if ".git" in path.relative_to(dest).parts:
        continue
    source = path.read_text(encoding="utf-8")
    updated = source.replace('"github.com/bayamasa/go-boilerplate/', '"' + args.module + "/")
    if updated != source:
        path.write_text(updated, encoding="utf-8")

(dest / "cmd/go_boilerplate.go").rename(dest / "cmd/main.go")
name = args.module.rsplit("/", 1)[-1]
(dest / "README.md").write_text(f"# {name}\n\nRun checks with `make check`.\n", encoding="utf-8")
subprocess.run(["go", "fmt", "./..."], cwd=dest, check=True)
