"""Compare the shared engine and Mihomo Alpha using real loopback DNS traffic."""

import argparse
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, HTTPServer
import ipaddress
import json
from pathlib import Path
import socket
import socketserver
import struct
import subprocess
import tempfile
import threading
import time


class DNSServer(socketserver.UDPServer):
    def __init__(self, reply):
        super().__init__(("127.0.0.1", 0), DNSHandler)
        self.reply = ipaddress.IPv4Address(reply).packed


class DNSHandler(socketserver.BaseRequestHandler):
    def handle(self):
        request, listener = self.request
        cursor = 12
        while request[cursor]:
            cursor += request[cursor] + 1
        question = request[12:cursor + 5]
        header = request[:2] + struct.pack("!5H", 0x8180, 1, 1, 0, 0)
        answer = struct.pack("!HHHIH", 0xC00C, 1, 1, 60, 4) + self.server.reply
        listener.sendto(header + question + answer, self.client_address)


class HTTPFixture(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def do_GET(self):
        body = b"mode: rule\n"
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Connection", "close")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *_):
        pass


@contextmanager
def dns_fixture(reply):
    with DNSServer(reply) as server:
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            yield server.server_address[1]
        finally:
            server.shutdown()
            thread.join()


def free_udp_port():
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def query(port):
    domain = b"\x08overlaps\x07example\0"
    question = struct.pack("!6H", 0x1234, 0x0100, 1, 0, 0, 0) + domain + struct.pack("!2H", 1, 1)
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
        sock.settimeout(0.25)
        sock.connect(("127.0.0.1", port))
        sock.send(question)
        response = sock.recv(512)
    assert response[:2] == question[:2] and response[6:8] == b"\0\x01", response.hex()
    return str(ipaddress.IPv4Address(response[-4:]))


def kernel_command(core, home, path, test=False):
    return [str(core), "-d", str(home), "-f", str(path), *(["-t"] if test else [])]


def check_config(core, home, path, valid=True):
    result = subprocess.run(kernel_command(core, home, path, test=True), capture_output=True, timeout=10)
    assert (result.returncode == 0) == valid, (path.name, result.stdout, result.stderr)


def match(core, home, path, port):
    check_config(core, home, path)
    with subprocess.Popen(kernel_command(core, home, path), stdout=subprocess.PIPE, stderr=subprocess.STDOUT) as proc:
        try:
            deadline = time.monotonic() + 8
            while time.monotonic() < deadline and proc.poll() is None:
                try:
                    return query(port)
                except (TimeoutError, ConnectionError):
                    time.sleep(0.05)
            raise AssertionError("Mihomo failed to answer DNS")
        finally:
            proc.terminate()
            output, _ = proc.communicate(timeout=5)
            if proc.returncode not in (0, 1, -15):
                print(output.decode(errors="replace"))


def compiled(command, source, overrides):
    request = json.dumps({"source": source, "overrides": overrides}).encode()
    return subprocess.run(command, input=request, capture_output=True, timeout=35)


def profile(listen, first, second, reverse=False):
    policies = [("00123", first), ("a-second", second)]
    if reverse:
        policies.reverse()
    policy_yaml = "".join(f"    'rule-set:{name}': 127.0.0.1:{port}\n" for name, port in policies)
    return f"""# This comment and CRLF bytes survive an empty chain.
mode: rule
rule-providers:
  00123: &provider {{type: inline, behavior: domain, payload: ['+.example']}}
  a-second: {{<<: *provider}}
dns:
  enable: on
  listen: 127.0.0.1:{listen}
  nameserver: [127.0.0.1:{second}]
  nameserver-policy:
{policy_yaml}  proxy-server-nameserver: [127.0.0.1:{second}]
  proxy-server-nameserver-policy:
{policy_yaml}rules:
  - MATCH,DIRECT
"""


def check_policy(command, core, home, listen, source, expected):
    yaml_override = {
        "ext": "yaml",
        "content": """\
secret: !!str 0007
rules-end: ['DOMAIN,unused.example,DIRECT']
metadata:
  exact: 0.1234567890123456789012345
""",
    }
    no_op = compiled(command, "\ufeff" + source.replace("\n", "\r\n"), [])
    assert no_op.returncode == 0, no_op.stderr
    assert no_op.stdout == ("\ufeff" + source.replace("\n", "\r\n")).encode()
    source_file = home / "source.yaml"
    result_file = home / "compiled.yaml"
    source_file.write_bytes(source.encode())
    assert match(core, home, source_file, listen) == expected

    result = compiled(command, source, [yaml_override])
    assert result.returncode == 0, result.stderr
    assert b"0.1234567890123456789012345" in result.stdout
    assert result.stdout.index(b"DOMAIN,unused.example,DIRECT") < result.stdout.index(b"MATCH,DIRECT")
    result_file.write_bytes(result.stdout)
    assert match(core, home, result_file, listen) == expected

    js_override = {
        "ext": "js",
        "content": """\
async function main(profile) {
  await Promise.resolve()
  const helper = yaml.parse(yaml.stringify({marker: "async"}))
  if (helper.marker !== "async") throw new Error("YAML helper mismatch")
  console.info("async YAML helpers executed")
  profile['log-level'] = 'warning'
  return profile
}
""",
    }
    result = compiled(command, source, [yaml_override, js_override])
    assert result.returncode == 0, result.stderr
    assert b"async YAML helpers executed" in result.stderr
    assert b"log-level: warning" in result.stdout
    assert b"0.1234567890123456789012345" in result.stdout
    unchanged = result_file.read_bytes()
    result_file.write_bytes(result.stdout)
    assert match(core, home, result_file, listen) == expected

    bad = source + "mode: direct\n"
    source_file.write_bytes(bad.encode())
    check_config(core, home, source_file, valid=False)
    failure = compiled(command, bad, [yaml_override])
    assert failure.returncode != 0 and not failure.stdout, failure
    assert result_file.read_bytes() != unchanged
    check_config(core, home, result_file)


def check_short_id(command, core, home):
    profile = """\
mode: rule
proxies:
  - name: reality-test
    type: vless
    server: 127.0.0.1
    port: 443
    uuid: 00000000-0000-0000-0000-000000000001
    tls: true
    servername: example.invalid
    reality-opts:
      public-key: AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAE
      short-id: {short_id}
rules: ['MATCH,DIRECT']
"""
    original = home / "reality.yaml"
    output = home / "reality-compiled.yaml"
    for short_id, valid in [("0123", True), ("0011", False), ("!!str 0011", True)]:
        source = profile.format(short_id=short_id)
        original.write_bytes(source.encode())
        check_config(core, home, original, valid)
        result = compiled(command, source, [{"ext": "yaml", "content": "log-level: warning\n"}])
        assert result.returncode == 0, result.stderr
        output.write_bytes(result.stdout)
        check_config(core, home, output, valid)


def check_fetch(command):
    with HTTPServer(("127.0.0.1", 0), HTTPFixture) as server:
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        endpoint = f"127.0.0.1:{server.server_port}"
        script = f"""\
async function main(profile) {{
  const response = await fetch("http://{endpoint}/profile")
  if (!response.ok || Date.now() < 946684800000) throw new Error("host capabilities unavailable")
  const chance = Math.random()
  if (!(0 <= chance && chance < 1)) throw new Error("randomness unavailable")
  profile.mode = yaml.parse(await response.text()).mode
  return profile
}}
"""
        try:
            if "--guest" in command:
                denied = compiled(command, "mode: direct\n", [{"ext": "js", "content": script}])
                assert denied.returncode != 0 and not denied.stdout and b"not permitted" in denied.stderr, denied
                command = [*command, "--allow-fetch", endpoint]
            result = compiled(command, "mode: direct\n", [{"ext": "js", "content": script}])
            assert result.returncode == 0 and b"mode: rule" in result.stdout, result
        finally:
            server.shutdown()
            thread.join()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mihomo", required=True, type=Path)
    parser.add_argument("compiler", nargs=argparse.REMAINDER)
    args = parser.parse_args()
    command = args.compiler
    if command[:1] == ["--"]:
        command = command[1:]
    if not command:
        parser.error("supply the compiler command after --")
    command[0] = str(Path(command[0]).resolve())
    core = args.mihomo.resolve()
    with tempfile.TemporaryDirectory(prefix="override-parity-") as temp:
        home = Path(temp)
        with dns_fixture("192.0.2.11") as first, dns_fixture("192.0.2.22") as second:
            listen = free_udp_port()
            check_policy(command, core, home, listen, profile(listen, first, second), "192.0.2.11")
            check_policy(command, core, home, listen, profile(listen, first, second, reverse=True), "192.0.2.22")
        check_short_id(command, core, home)
    check_fetch(command)
    print("Mihomo parity passed for DNS policy selection, Reality scalar types, and YAML/async JS including HTTP.")


if __name__ == "__main__":
    main()
