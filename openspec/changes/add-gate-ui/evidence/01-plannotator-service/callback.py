# PROTOTYPE: a host listener that saves one POSTed result.
import http.server, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        open(sys.argv[1], "wb").write(body)
        self.send_response(200); self.end_headers(); self.wfile.write(b"ok\n")
        print("callback: got", len(body), "bytes", flush=True)
http.server.HTTPServer(("127.0.0.1", 8099), H).serve_forever()
