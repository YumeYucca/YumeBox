#!/usr/bin/env python3
"""Architecture gate for YumeBox.

The module graph is the only thing that keeps the layers apart, so it is checked mechanically instead of by review:

1. every `project(...)` dependency must be inside the dependency allow-list;
2. `api(project(...))` may only export the two pure seam modules (`core-model`, `runtime:contracts`);
3. no module may import another module's package without declaring it (directly, or through an `api` chain);
4. `core-model` and `runtime:contracts` must stay pure JVM (no `android.*` / `androidx.*` imports);
5. only `app` may wire `runtime:service`; every other module consumes it through `runtime:contracts`;
6. every `*ViewModel` extends a contract base and exposes no `StateFlow` other than `uiState`;
7. only `RuntimeCoordinator` may resolve the remote-controller store directly;
8. only `RuntimeStateMachine` may declare a mutable `RuntimeState` flow.

Run with: `python scripts/android/check_architecture.py`. Exit code 1 lists every violation.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2] / "android"

# module -> allowed project dependencies. `feature:*` is expanded at load time.
ALLOWED: dict[str, set[str]] = {
    ":api": set(),
    ":core-model": set(),
    ":locale": set(),
    ":pack": set(),
    ":contracts": {":core-model"},
    ":core": {":core-model"},
    ":runtime:contracts": {":core-model"},
    ":runtime:seams": {":core"},
    ":data": {":core-model", ":runtime:contracts", ":runtime:seams", ":locale"},
    ":ui": {":runtime:contracts", ":locale"},
    ":runtime:service": {
        ":core",
        ":locale",
        ":data",
        ":runtime:contracts",
        ":runtime:seams",
        ":runtime:transport",
    },
    ":runtime:transport": {":runtime:contracts"},
    ":runtime:client": {
        ":runtime:contracts",
        ":runtime:seams",
    },
    ":app": None,  # the composition root may depend on everything
}

FEATURE_ALLOWED = {":core-model", ":core", ":locale", ":ui", ":data", ":runtime:contracts", ":runtime:client"}

# Only these targets may be exported with `api(project(...))`.
API_ALLOWED = {":core-model", ":runtime:contracts"}

PURE_JVM = {":core-model", ":runtime:contracts", ":runtime:transport"}

PACKAGE_PREFIX = "com.github.yumeyucca.yumebox"

DEP_RE = re.compile(r'(api|implementation)\(project\("(:[A-Za-z0-9_:-]+)"\)\)')


def modules() -> dict[str, Path]:
    settings = (ROOT / "settings.gradle.kts").read_text(encoding="utf-8")
    match = re.search(r"include\((.*?)\)\s*$", settings, re.S)
    block = match.group(1) if match else ""
    result: dict[str, Path] = {}
    for name in re.findall(r'"([A-Za-z0-9_:-]+)"', block):
        module = ":" + name.lstrip(":")
        path = ROOT / name.replace(":", "/")
        if (path / "build.gradle.kts").is_file():
            result[module] = path
    return result


def declared_deps(path: Path) -> tuple[set[str], set[str]]:
    """(all project deps, api-exported project deps)."""
    text = (path / "build.gradle.kts").read_text(encoding="utf-8")
    deps: set[str] = set()
    exported: set[str] = set()
    for kind, dep in DEP_RE.findall(text):
        deps.add(dep)
        if kind == "api":
            exported.add(dep)
    return deps, exported


def source_files(path: Path):
    src = path / "src"
    if not src.is_dir():
        return
    yield from src.rglob("*.kt")


DECL_RE = re.compile(
    r"^(?:@\w+(?:\([^)]*\))?\s+)*"
    r"(?:public |internal |private |protected |open |abstract |sealed |data |value |inline |suspend |annotation |enum |companion )*"
    r"(?:class|interface|object|typealias|fun|val|var)\s+([A-Za-z_][A-Za-z0-9_]*)"
)


def source_index(mods: dict[str, Path]) -> tuple[dict[str, set[str]], dict[tuple[str, str], set[str]]]:
    """Package -> modules, and (package, declared symbol) -> modules.

    The repository has split packages on purpose in one place (`runtime.api` spans the pure contract and its Android
    seam), and accidentally in others (`app` reuses `presentation.*` and `app.util`). Resolving an import by its
    declared symbol keeps the check strict where it matters without failing on a package that merely exists twice.
    """
    packages: dict[str, set[str]] = {}
    symbols: dict[tuple[str, str], set[str]] = {}
    for module, path in mods.items():
        for file in source_files(path):
            package = ""
            for line in file.read_text(encoding="utf-8", errors="replace").splitlines():
                if line.startswith("package "):
                    package = line[8:].strip()
                    packages.setdefault(package, set()).add(module)
                    break
            if not package:
                continue
            for line in file.read_text(encoding="utf-8", errors="replace").splitlines():
                match = DECL_RE.match(line)
                if match:
                    symbols.setdefault((package, match.group(1)), set()).add(module)
    return packages, symbols


def api_closure(module: str, exported: dict[str, set[str]]) -> set[str]:
    """Everything `module` re-exports, transitively."""
    seen: set[str] = set()
    stack = list(exported.get(module, set()))
    while stack:
        current = stack.pop()
        if current in seen:
            continue
        seen.add(current)
        stack.extend(exported.get(current, set()))
    return seen


def visible_modules(module: str, deps: dict[str, set[str]], exported: dict[str, set[str]]) -> set[str]:
    """What `module` compiles against: itself, its direct deps, and only the `api` closure of those deps."""
    seen = {module}
    for dep in deps.get(module, set()):
        seen.add(dep)
        seen |= api_closure(dep, exported)
    return seen


STATE_FLOW_PROPERTY = re.compile(r"^\s*(?:override\s+)?val\s+(\w+)\s*:\s*(?:.*\b)?StateFlow<")


def view_model_problems(mods: dict[str, Path]) -> list[str]:
    problems: list[str] = []
    for module, path in mods.items():
        for file in source_files(path):
            if not file.name.endswith("ViewModel.kt") or file.name == "ContractViewModel.kt":
                continue
            text = file.read_text(encoding="utf-8", errors="replace")
            rel = file.relative_to(ROOT)
            if "ContractStateViewModel" not in text:
                problems.append(f"{rel}: view model does not extend a contract base")
            for number, line in enumerate(text.splitlines(), 1):
                stripped = line.strip()
                match = STATE_FLOW_PROPERTY.match(line)
                if not match or match.group(1) == "uiState":
                    continue
                if stripped.startswith(("private ", "protected ", "internal ")):
                    continue
                problems.append(f"{rel}:{number}: public StateFlow '{match.group(1)}' outside uiState")
    return problems


def runtime_state_writer_problems(mods: dict[str, Path]) -> list[str]:
    problems: list[str] = []
    for module, path in mods.items():
        for file in source_files(path):
            if file.name == "RuntimeStateMachine.kt":
                continue
            for number, line in enumerate(file.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
                if re.search(r"MutableStateFlow\s*(?:<\s*RuntimeState\??\s*>)?\s*\(\s*RuntimeState\b", line):
                    rel = file.relative_to(ROOT)
                    problems.append(f"{rel}:{number}: mutable RuntimeState outside RuntimeStateMachine")
    return problems


def remote_resolver_problems(mods: dict[str, Path]) -> list[str]:
    problems: list[str] = []
    marker = "RemoteControllerStore.isActive()"
    for module, path in mods.items():
        for file in source_files(path):
            for number, line in enumerate(file.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
                if marker not in line:
                    continue
                if module == ":runtime:service" and file.name == "RuntimeCoordinator.kt":
                    continue
                rel = file.relative_to(ROOT)
                problems.append(f"{rel}:{number}: remote-controller store resolved outside RuntimeCoordinator")
    return problems


def main() -> int:
    mods = modules()
    deps: dict[str, set[str]] = {}
    exported: dict[str, set[str]] = {}
    problems: list[str] = []

    for module, path in mods.items():
        d, e = declared_deps(path)
        deps[module], exported[module] = d, e

    # 1 + 2: dependency allow-list and api policy
    for module, declared in deps.items():
        allowed = ALLOWED.get(module)
        if module.startswith(":feature:"):
            allowed = FEATURE_ALLOWED
        if allowed is not None:
            for dep in sorted(declared - allowed):
                problems.append(f"{module}: dependency {dep} is not in the allow-list")
        if module != ":app":
            for dep in sorted(exported[module]):
                if dep not in API_ALLOWED:
                    problems.append(f"{module}: api(project(\"{dep}\")) re-exports an implementation module")

    # 5: nobody but app sees the service implementation
    for module, declared in deps.items():
        if module == ":app":
            continue
        if ":runtime:service" in declared:
            problems.append(f"{module}: may not depend on :runtime:service")
    for module in mods:
        if module.startswith(":feature:") and ":runtime:service" in deps[module]:
            problems.append(f"{module}: feature modules may not depend on the runtime service")

    # 3: import boundaries
    packages, symbols = source_index(mods)
    for module, path in mods.items():
        visible = visible_modules(module, deps, exported)
        for file in source_files(path):
            for number, line in enumerate(file.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
                if not line.startswith("import "):
                    continue
                target = line[7:].strip()
                if not target.startswith(PACKAGE_PREFIX):
                    continue
                symbol = target[len(PACKAGE_PREFIX) + 1 :]
                parts = symbol.split(".")
                package = PACKAGE_PREFIX + "." + ".".join(parts[:-1])
                name = parts[-1]
                if name == "*":
                    owners = packages.get(package, set())
                    if owners and not (owners & visible):
                        rel = file.relative_to(ROOT)
                        problems.append(
                            f"{rel}:{number}: imports {target} from {sorted(owners)} "
                            f"without a dependency (visible: {sorted(visible - {module})})"
                        )
                    continue
                owners = set()
                for cut in range(len(parts), 0, -1):
                    candidate_pkg = PACKAGE_PREFIX + "." + ".".join(parts[:cut])
                    candidate_name = parts[cut] if cut < len(parts) else name
                    hit = symbols.get((candidate_pkg, candidate_name))
                    if hit:
                        owners = hit
                        break
                if not owners:
                    owners = packages.get(package, set())
                if not owners:
                    continue
                if not (owners & visible):
                    rel = file.relative_to(ROOT)
                    problems.append(
                        f"{rel}:{number}: imports {target} from {sorted(owners)} "
                        f"without a dependency (visible: {sorted(visible - {module})})"
                    )

    # 4: pure JVM seams
    for module in PURE_JVM:
        for file in source_files(mods[module]):
            for number, line in enumerate(file.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
                if line.startswith("import android.") or line.startswith("import androidx."):
                    rel = file.relative_to(ROOT)
                    problems.append(f"{rel}:{number}: Android import in a pure-JVM module ({module})")

    problems.extend(view_model_problems(mods))
    problems.extend(remote_resolver_problems(mods))
    problems.extend(runtime_state_writer_problems(mods))

    if problems:
        print(f"{len(problems)} architecture violation(s):")
        for problem in problems:
            print("  " + problem)
        return 1

    print(
        f"architecture ok: {len(mods)} modules, "
        f"{sum(len(v) for v in deps.values())} project dependencies, no cross-layer imports"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
