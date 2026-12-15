import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

root = Path(sys.argv[1]).resolve(strict=True)
workspace = root / "documents"
workspace.mkdir()
state = root / "state"
environment = dict(os.environ, XDG_STATE_HOME=str(state))


def run(*args):
    result = subprocess.run(
        ["mdmaid-desk", *args], env=environment, capture_output=True, text=True, check=True,
        timeout=15,
    )
    return json.loads(result.stdout) if "--json" in args else result.stdout


def request(name, kind="plan-decision", artifact_kind="plan"):
    path = workspace / f"{name}.md"
    path.write_text(f"# Replay {name}\n\nSynthetic acceptance document.\n")
    receipt = run("register", str(path), "--workspace", "t76-replay", "--kind", artifact_kind,
                  "--expect", kind, "--request-message", "Evaluate this fixture.", "--json")
    assert receipt["schemaVersion"] == 1, receipt
    review = receipt["reviewRequest"]
    assert review["status"] == "pending", review
    public_hash = review.get("documentContentHash")
    if public_hash is not None:
        assert public_hash == hashlib.sha256(path.read_bytes()).hexdigest(), review
    return path, review


def show(review):
    result = run("review", "show", review["id"], "--json")
    assert result["schemaVersion"] == 1, result
    current = result["reviewRequest"]
    for field in ("id", "documentId", "documentRevision", "documentContentHash", "kind"):
        assert current.get(field) == review.get(field), current
    return current


start = time.monotonic()
print(run("--version").strip())
run("workspace", "add", str(workspace), "--id", "t76-replay")
for outcome in ("approved", "rejected", "changes_requested", "superseded"):
    _, review = request(outcome)
    duplicate = run("review", "create", review["documentId"], "--revision",
                    str(review["documentRevision"]), "--kind", review["kind"],
                    "--message", "Evaluate this fixture.", "--json")
    assert duplicate["reviewRequest"]["id"] == review["id"], duplicate
    assert show(review)["status"] == "pending"
    message = f"Fixture response for {outcome}."
    run("review", "respond", review["id"], "--outcome", outcome, "--message", message, "--json")
    first, second = show(review), show(review)
    assert first == second and first["status"] == outcome, first
    assert first["response"]["message"] == message, first
    print(f"{outcome}: pending request deduplicates, response survives new CLI processes")

path, old = request("staleness")
path.write_text("# Changed acceptance document\n\nNew content hash.\n")
new = run("register", str(path), "--workspace", "t76-replay", "--kind", "plan",
          "--expect", "plan-decision", "--request-message", "Evaluate updated fixture.", "--json")
assert new["reviewRequest"]["documentRevision"] > old["documentRevision"], new
assert show(old)["status"] == "stale"
assert show(new["reviewRequest"])["status"] == "pending"
print("stale: prior revision closes and a fresh revision has a distinct request")

_, direction = request("direction", artifact_kind="decision")
assert show(direction)["status"] == "pending"
run("review", "respond", direction["id"], "--outcome", "rejected", "--json")
assert show(direction)["status"] == "rejected"
print("direction: decision document uses plan-decision transport")

_, implementation = request("implementation", "change-decision", "change-review")
assert show(implementation)["status"] == "pending"
run("review", "respond", implementation["id"], "--outcome", "approved", "--json")
assert show(implementation)["status"] == "approved"
print("implementation: change-decision approval persisted across fresh CLI processes")
print(f"elapsed seconds: {time.monotonic() - start:.2f}")
