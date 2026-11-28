# PROTOTYPE stand-in page, runs inside the container.
import http.server, json, os, sys, threading, urllib.request

CB = os.environ["CB_URL"]; TOKEN = os.environ["TOKEN"]
BUNDLE = open("/in/bundle.json").read()

class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/done":
            body = json.dumps({"decision": "approved", "bundle_bytes": len(BUNDLE)}).encode()
            req = urllib.request.Request(CB, data=body, method="POST",
                headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"})
            try:
                out = urllib.request.urlopen(req, timeout=10).read().decode()
                msg = "callback ok: " + out
            except Exception as e:
                msg = "callback FAILED: %r" % (e,)
            print(msg, flush=True)
            self.send_response(200); self.end_headers(); self.wfile.write(msg.encode())
            threading.Timer(0.5, lambda: os._exit(0)).start()
            return
        self.send_response(200); self.send_header("Content-Type", "text/html"); self.end_headers()
        self.wfile.write(("<h1>page</h1><pre>bundle: %s</pre>" % BUNDLE).encode())
    def log_message(self, *a): pass

http.server.ThreadingHTTPServer(("0.0.0.0", 8000), H).serve_forever()
