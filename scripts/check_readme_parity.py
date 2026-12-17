"""Check shared README content while allowing translated prose and comments."""
from collections import Counter
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]


def shared_content(filename):
    text = (ROOT / filename).read_text(encoding="utf-8")
    links = Counter()
    for link in re.findall(r"\]\(([^)]+)\)", text):
        if link.startswith(("https://img.shields.io/badge/lang-", "#")) or link in ("README_CN.md", "README.md"):
            continue
        links[link] += 1
        if "://" not in link and not (ROOT / link.split("#")[0]).exists():
            raise SystemExit(f"{filename} has a broken link to {link}")

    parts = text.split("```")
    if len(parts) % 2 == 0:
        raise SystemExit(f"{filename} has an unclosed code fence")
    result = {
        "heading levels": re.findall(r"^(#+) ", text, re.M),
        "versions": re.findall(r"v\d+\.\d+\.\d+(?:-dev)?", text),
        "links": links,
        "code block count": len(parts) // 2,
    }
    for index, block in enumerate(parts[1::2], 1):
        # The build diagram contains translated descriptions of both stages.
        if "↓" in block and "kylix build" in block:
            lines = re.findall(r"kylix build|go build|\.klx|\.go", block)
        else:
            lines = [re.split(r"(?:^|\s)(?:# |// )", line)[0].strip()
                     for line in block.splitlines()]
        result[f"code block {index}"] = [line for line in lines if line]
    return result


english = shared_content("README.md")
chinese = shared_content("README_CN.md")
differences = [key for key in english if english[key] != chinese.get(key)]
if differences:
    raise SystemExit("README translations differ in " + ", ".join(differences))
print("README versions, heading levels, links and examples match")
