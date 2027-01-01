"""Find the next problem in a study list and fetch LeetCode's stubs.

Usage:
    python3 leetcode.py LIST [NUMBER]

LIST is a study list such as lists/neetcode-250.md. Run from inside the
repository. The next problem is the first row, top to bottom, that is
not marked 🔒 and whose solution.go and solution.py are not both
committed; with NUMBER, it is that problem's row instead, wherever it is
in the list. Prints one JSON object whose "status" is one of:

    finished     every row is solved or skipped.
    not_in_list  NUMBER has no row in the list; nothing fetched.
    locked       NUMBER's row is marked 🔒; nothing fetched.
    solved       NUMBER's solution.go and solution.py are both
                 committed.
    in_progress  the problem's directory already exists; nothing
                 fetched.
    premium      LeetCode reports the problem as Premium though the list
                 does not mark it 🔒; no stubs are available without a
                 login.
    new          the problem is new; "snippets" holds LeetCode's Go and
                 Python 3 stubs, keyed "golang" and "python3".
"""

import argparse
import http.client
import json
import re
import subprocess
import sys
import urllib.error
import urllib.request
from dataclasses import asdict, dataclass
from pathlib import Path

GRAPHQL_URL = "https://leetcode.com/graphql"
# LeetCode's responses sometimes arrive cut short; a retry succeeds.
ATTEMPTS = 3
QUERY = """
query question($slug: String!) {
  question(titleSlug: $slug) {
    isPaidOnly
    codeSnippets { langSlug code }
  }
}
"""
LANGUAGES = ("golang", "python3")
LINK = re.compile(
    r"\[(?P<number>\d+)\. (?P<title>[^\]]+)\]"
    r"\(https://leetcode\.com/problems/(?P<slug>[^/)]+)/?\)"
)
DIFFICULTY = re.compile(r"\|\s*(?P<difficulty>Easy|Medium|Hard)\s*\|")
PREMIUM = "🔒"

type Json = dict[str, Json] | list[Json] | str | float | bool | None


@dataclass(frozen=True)
class Question:
    """LeetCode's record of a problem; a Premium one has no stubs."""

    premium: bool
    snippets: dict[str, str]


@dataclass(frozen=True)
class Problem:
    """A row of a study list."""

    number: str
    title: str
    slug: str
    difficulty: str
    premium: bool

    @property
    def directory(self) -> str:
        """The problem's directory, relative to the repository root."""
        return f"problems/{self.number}-{self.slug}"

    @property
    def url(self) -> str:
        """The problem's page on LeetCode."""
        return f"https://leetcode.com/problems/{self.slug}/"


def git(root: Path, *args: str) -> str:
    """Run git in the repository and return its standard output."""
    return subprocess.run(
        ["git", "-C", str(root), *args],
        check=True,
        capture_output=True,
        text=True,
    ).stdout


def parse(list_path: Path) -> list[Problem]:
    """Return the problems of a study list, in its order."""
    problems: list[Problem] = []
    for line in list_path.read_text(encoding="utf-8").splitlines():
        if not line.startswith("|") or not (link := LINK.search(line)):
            continue
        difficulty = DIFFICULTY.search(line)
        problems.append(
            Problem(
                number=f"{int(link['number']):04d}",
                title=link["title"],
                slug=link["slug"],
                difficulty=difficulty["difficulty"] if difficulty else "",
                premium=PREMIUM in line,
            )
        )
    return problems


def post(body: bytes, attempts: int = ATTEMPTS) -> Json:
    """Send a GraphQL request and return its decoded JSON response."""
    request = urllib.request.Request(
        GRAPHQL_URL,
        data=body,
        headers={
            "Content-Type": "application/json",
            "Referer": "https://leetcode.com",
            "User-Agent": "Mozilla/5.0",
        },
    )
    try:
        with urllib.request.urlopen(  # noqa: S310 - GRAPHQL_URL is a constant, and https
            request, timeout=30
        ) as response:
            return json.load(response)
    except http.client.IncompleteRead, urllib.error.URLError, TimeoutError:
        if attempts == 1:
            raise
        return post(body, attempts - 1)


def fetch(slug: str) -> Question:
    """Return LeetCode's GraphQL record of a problem."""
    body = json.dumps({"query": QUERY, "variables": {"slug": slug}}).encode()
    match post(body):
        case {"data": {"question": None}}:
            raise SystemExit(f"LeetCode has no problem with the slug {slug!r}")
        case {"data": {"question": {"isPaidOnly": True}}}:
            return Question(premium=True, snippets={})
        case {"data": {"question": {"codeSnippets": [*stubs]}}}:
            snippets: dict[str, str] = {}
            for stub in stubs:
                match stub:
                    case {"langSlug": str(language), "code": str(code)}:
                        snippets[language] = code
                    case _:
                        raise SystemExit(f"cannot read LeetCode's stub {stub!r}")
            return Question(premium=False, snippets=snippets)
        case reply:
            raise SystemExit(f"cannot read LeetCode's reply {reply!r}")


def next_problem(list_path: Path, number: int | None = None) -> dict[str, object]:
    """Return the status of the list's next problem, as described above.

    With number, the status is that of the problem it numbers instead.
    """
    root = Path(git(Path.cwd(), "rev-parse", "--show-toplevel").strip())
    tracked = set(git(root, "ls-files", "--", "problems").splitlines())

    def solved(problem: Problem) -> bool:
        solutions = {f"{problem.directory}/solution.{ext}" for ext in ("go", "py")}
        return solutions <= tracked

    problems = parse(list_path)
    if number is None:
        found = [p for p in problems if not p.premium and not solved(p)]
        if not found:
            return {"status": "finished"}
    else:
        found = [p for p in problems if p.number == f"{number:04d}"]
        if not found:
            return {"status": "not_in_list", "number": f"{number:04d}"}
    problem = found[0]
    result: dict[str, object] = {
        **asdict(problem),
        "directory": problem.directory,
        "url": problem.url,
    }
    if problem.premium:
        return result | {"status": "locked"}
    if solved(problem):
        return result | {"status": "solved"}
    if (root / problem.directory).exists():
        return result | {"status": "in_progress"}
    question = fetch(problem.slug)
    if question.premium:
        return result | {"status": "premium"}
    snippets = {
        language: code
        for language, code in question.snippets.items()
        if language in LANGUAGES
    }
    return result | {"status": "new", "snippets": snippets}


def main() -> int:
    """Print the next problem of the list named on the command line."""
    parser = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    parser.add_argument("list", type=Path, help="a study list in lists/")
    parser.add_argument(
        "number", type=int, nargs="?", help="a problem of the list, e.g. 0242"
    )
    args = parser.parse_args()
    json.dump(
        next_problem(args.list, args.number), sys.stdout, ensure_ascii=False, indent=2
    )
    print()
    return 0


if __name__ == "__main__":
    sys.exit(main())
