from pathlib import Path
import json

DIRECTORY = Path(__file__).resolve().parent


def main() -> None:
    files = sorted(DIRECTORY.glob("*.json"))
    if not files:
        print("未找到 JSON 文件。")
        return

    for path in files:
        data = json.loads(path.read_text(encoding="utf-8-sig"))

        text = json.dumps(data, ensure_ascii=False, indent=2, sort_keys=True) + "\n"

        if path.read_text(encoding="utf-8-sig") == text:
            print(f"skipped {path.name}")
            continue

        with path.open("w", encoding="utf-8", newline="\n") as f:
            f.write(text)
        print(f"sort {path.name}")


if __name__ == "__main__":
    main()
