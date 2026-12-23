from http.server import HTTPServer, BaseHTTPRequestHandler
import json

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

if __name__ == "__main__":
    server = HTTPServer(("0.0.0.0", 8080), HeaderHandler)
    print("Server starting on port 8080...")
    server.serve_forever()
