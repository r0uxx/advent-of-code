from pathlib import Path


def locate(software: str, item_number: int) -> int:
    statements: list[str] = [
        line + " else acc" if " if " in line else line for line in software.splitlines()
    ]
    registers: dict[str, int] = {"acc": item_number}
    exec("\n".join(statements), {}, registers)
    return registers["acc"]


software: str = (Path(__file__).parent / "input.txt").read_text()
print("Part 1:", locate(software, 2026))
