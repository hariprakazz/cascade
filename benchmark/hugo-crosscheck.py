import json
import subprocess
import sys
import time
from collections import deque

mod = "github.com/gohugoio/hugo"
cascadeBin = "/tmp/cascade-hugo"


def sh(args):
    return subprocess.run(args, capture_output=True, text=True)


def listGraph():
    fmt = '{{.ImportPath}}|{{join .Imports " "}}'
    out = sh(["go", "list", "-e", "-f", fmt, "./..."]).stdout
    prefix = mod + "/"
    rows = {}
    for line in out.splitlines():
        name, _, imps = line.partition("|")
        if not name.startswith(prefix):
            continue
        rows[name[len(prefix):]] = imps.split()
    graph = {}
    for pkg, imps in rows.items():
        inner = {i[len(prefix):] for i in imps if i.startswith(prefix)}
        graph[pkg] = sorted(d for d in inner if d in rows)
    return graph


def pkgFor(path, graph):
    best = ""
    for pkg in graph:
        if path.startswith(pkg + "/") and len(pkg) > len(best):
            best = pkg
    return best


def findAffected(changed, graph):
    rev = {}
    for pkg, deps in graph.items():
        for d in deps:
            rev.setdefault(d, []).append(pkg)
    seen = set(changed)
    queue = deque(changed)
    while queue:
        cur = queue.popleft()
        for up in rev.get(cur, []):
            if up not in seen:
                seen.add(up)
                queue.append(up)
    return sorted(seen)


for sha in sys.argv[1:]:
    base = sh(["git", "rev-parse", sha + "~1"]).stdout.strip()
    sh(["git", "checkout", "-q", sha])
    graph = listGraph()
    files = sh(["git", "diff", "--name-only", "--no-renames", base, sha]).stdout.split()
    changed = sorted({p for p in (pkgFor(f, graph) for f in files) if p})
    want = findAffected(changed, graph)
    start = time.perf_counter()
    run = sh([cascadeBin, "-base", base, "-head", sha, "-packages-dir", ".", "-format", "json"])
    ms = (time.perf_counter() - start) * 1000
    got = json.loads(run.stdout)["affected"]
    print("%s files=%d changed_pkgs=%d cascade=%d golist=%d total=%d match=%s %.0fms" % (sha[:9], len(files), len(changed), len(got), len(want), len(graph), got == want, ms))
    if got != want:
        print("  only cascade:", sorted(set(got) - set(want)))
        print("  only golist:", sorted(set(want) - set(got)))

sh(["git", "checkout", "-q", "master"])
print("RUN_DONE")
