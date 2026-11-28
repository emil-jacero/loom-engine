# PROTOTYPE host listener: usage listener.py <bind-ip> <port> <out-file> <token>
import http.server, sys
ip, port, out, token = sys.argv[1], int(sys.argv[2]), sys.argv[3], sys.argv[4]
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        ok = self.headers.get("Authorization") == "Bearer " + token
        open(out, "ab").write(b"auth=%s %s\n" % (b"ok" if ok else b"BAD", body))
        self.send_response(200 if ok else 401); self.end_headers(); self.wfile.write(b"ok\n")
    def log_message(self, *a): pass
http.server.ThreadingHTTPServer((ip, port), H).serve_forever()
