"""Run only inside TestGooseNativeConfig's empty network namespace."""
import http.server
import json
import os
from pathlib import Path
import subprocess
import threading

import yaml


class Sink(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        request = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        if request.get("tools"):
            self.server.request_body = request
            self.server.received.set()
        self.send_error(400)

    def log_message(self, *args):
        pass


def capture(config):
    Path(".config/goose/config.yaml").write_text(yaml.safe_dump(config))
    sink.received.clear()
    with subprocess.Popen(["/goose", "run", "--no-session", "-t", "probe"],
                          stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL) as proc:
        try:
            if not sink.received.wait(5):
                raise RuntimeError("no tool-bearing request")
        finally:
            proc.kill()
    body = sink.request_body
    assert body["model"] == "gpt-4o"
    assert "MANGO_HINT" in str(body["messages"])
    return sorted(tool["function"]["name"] for tool in body["tools"])


if os.getenv("MANGO_ISOLATED") != "1" or Path.cwd() != Path("/tmp"):
    raise RuntimeError("must run in the disposable Goose test sandbox")
assert [row.split(":")[0].strip() for row in Path("/proc/net/dev").read_text().splitlines()[2:]] == ["lo"]
sink = http.server.HTTPServer(("127.0.0.1", 0), Sink)
sink.received = threading.Event()
threading.Thread(target=sink.serve_forever, daemon=True).start()
os.environ.update(OPENAI_HOST="http://127.0.0.1:%d" % sink.server_port,
                  OPENAI_API_KEY="synthetic", GOOSE_DISABLE_KEYRING="1",
                  GOOSE_DISABLE_TELEMETRY="true")
Path(".config/goose").mkdir(parents=True)
Path(".goosehints").write_text("MANGO_HINT")
skill = Path(".config/goose/skills/mango-demo")
skill.mkdir(parents=True)
(skill / "SKILL.md").write_text("---\nname: mango-demo\ndescription: Synthetic skill\n---\nTest")
assert "mango-demo" in subprocess.check_output(["/goose", "skills", "list"], text=True)
config = {"GOOSE_MODEL": "gpt-4o", "GOOSE_PROVIDER": "openai"}
default = capture(config)
assert len(default) == 17 and "load_skill" in default, default
info = subprocess.check_output(["/goose", "info", "-v"], text=True)
extensions = yaml.safe_load(info.split("goose Configuration:\n")[1])["extensions"]
config["extensions"] = extensions
for name, extension in extensions.items():
    extension["enabled"] = name == "developer"
developer = capture(config)
assert developer == ["edit", "load_skill", "read_image", "shell", "tree", "write"], developer
extensions["developer"]["available_tools"] = ["shell", "edit", "write"]
restricted = capture(config)
assert restricted == ["edit", "load_skill", "shell", "write"], restricted
