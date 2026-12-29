from http.server import ThreadingHTTPServer, BaseHTTPRequestHandler
from urllib.parse import urlsplit, parse_qs
import base64
import hashlib
import json
import threading
import time

import examples

class HeaderHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        # Set response headers that match our regex pattern, except on /silent paths
        if not self.path.endswith("/silent"):
            self.send_header("X-App-Metrics", "request-count:123,latency:45ms")
            self.send_header("X-App-Info", "version:1.0.0,env:test")
            self.send_header("X-Metrics-RequestId", "req-abc-123-def-456")
        # This header should NOT be migrated (doesn't match regex)
        self.send_header("X-Other-Header", "should-not-appear-in-logs")
        self.end_headers()
        
        response = {"status": "ok", "path": self.path, "receivedMetrics": self.headers.get("X-App-Metrics")}
        self.wfile.write(json.dumps(response).encode())
    
    def log_message(self, format, *args):
        pass  # Suppress default logging

class MirrorHandler(BaseHTTPRequestHandler):
    # Headers of the last mirrored request, returned by /mirror-last
    last_headers = {}

    def do_GET(self):
        if self.path != "/mirror-last":
            MirrorHandler.last_headers = dict(self.headers)
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(json.dumps(MirrorHandler.last_headers).encode())

    def log_message(self, format, *args):
        pass  # Suppress default logging

class EchoHandler(BaseHTTPRequestHandler):
    """Returns what it received as JSON, and responds as the query asks for:
    h=Name:value adds a response header, hint=Name:value a header of a previous 103 response,
    trailer=Name:value a header after the body, which unannounced=1 does not announce,
    status=404 changes the status, abort=1 closes before the end of the body, and stream=1 sends an event and keeps the response open.
    """
    protocol_version = "HTTP/1.1"

    def respond(self):
        query = parse_qs(urlsplit(self.path).query)
        body = self.rfile.read(int(self.headers.get("Content-Length") or 0)).decode()

        if self.headers.get("Upgrade") == "websocket":
            return self.accept_websocket()

        if "hint" in query:
            self.send_response_only(103)
            self.send_query_headers(query["hint"])
            self.end_headers()

        received = {}
        for name, value in self.headers.items():
            received.setdefault(name.lower(), []).append(value)
        content = json.dumps({"headers": received, "body": body, "method": self.command}).encode()

        status = int(query.get("status", ["200"])[0])
        aborts = "abort" in query
        if aborts:
            content += b" " * 100000  # enough for Traefik to start sending the response
        self.send_response(status)
        self.send_query_headers(query.get("h", []))
        if "stream" in query:
            self.send_header("Content-Type", "text/event-stream")
            self.send_header("Connection", "close")
            self.end_headers()
            self.wfile.write(b"data: first\n\n")
            self.wfile.flush()
            time.sleep(5)
            self.wfile.write(b"data: last\n\n")
            self.close_connection = True
            return

        if "trailer" in query:
            if "unannounced" not in query:
                self.send_header("Trailer", ", ".join(trailer.split(":", 1)[0] for trailer in query["trailer"]))
            self.send_header("Transfer-Encoding", "chunked")
            self.end_headers()
            self.wfile.write(b"%x\r\n%s\r\n0\r\n" % (len(content), content))
            self.send_query_headers(query["trailer"])
            self.end_headers()
            return

        # A 204 or 304 response has no body, and bytes after it would break the connection
        has_body = status not in (204, 304)
        if has_body:
            if not any(header.lower().startswith("content-type:") for header in query.get("h", [])):
                self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(content) + (1 if aborts else 0)))
        self.end_headers()
        if has_body and self.command != "HEAD":
            self.wfile.write(content)
        if aborts:
            self.close_connection = True

    do_GET = do_HEAD = do_POST = respond

    def send_query_headers(self, headers):
        for header in headers:
            name, value = header.split(":", 1)
            self.send_header(name, value)

    def accept_websocket(self):
        # Accepts the upgrade, sends the received headers as raw bytes and closes
        key = self.headers["Sec-WebSocket-Key"] + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
        self.send_response_only(101)
        self.send_header("Upgrade", "websocket")
        self.send_header("Connection", "Upgrade")
        self.send_header("Sec-WebSocket-Accept", base64.b64encode(hashlib.sha1(key.encode()).digest()).decode())
        self.end_headers()
        self.wfile.write(("upgraded:" + self.headers.get("X-Early", "")).encode())
        self.close_connection = True

    def log_message(self, format, *args):
        pass  # Suppress default logging

class ExamplesHandler(BaseHTTPRequestHandler):
    """Gives Traefik the middlewares of the documentation."""

    def do_GET(self):
        content = examples.configuration("/docs").encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(content)))
        self.end_headers()
        self.wfile.write(content)

    def log_message(self, format, *args):
        pass  # Suppress default logging

class AuthHandler(BaseHTTPRequestHandler):
    """The authentication service of the examples: every request comes from user 42."""

    def do_GET(self):
        self.send_response(200)
        self.send_header("X-Auth-User", "42")
        self.end_headers()

    def log_message(self, format, *args):
        pass  # Suppress default logging

if __name__ == "__main__":
    for port, handler in ((80, AuthHandler), (8083, ExamplesHandler), (8081, MirrorHandler), (8082, EchoHandler)):
        server = ThreadingHTTPServer(("0.0.0.0", port), handler)
        threading.Thread(target=server.serve_forever, daemon=True).start()
    server = ThreadingHTTPServer(("0.0.0.0", 8080), HeaderHandler)
    print("Server starting on port 8080...")
    server.serve_forever()
