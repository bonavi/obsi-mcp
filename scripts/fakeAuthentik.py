#!/usr/bin/env python3
"""Поддельный Authentik для scripts/e2e.sh: отдаёт JWKS провайдера по ключу из модуля RSA (hex)."""
import base64
import json
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

port, modulus_hex = int(sys.argv[1]), sys.argv[2]


def b64(number: int) -> str:
    raw = number.to_bytes((number.bit_length() + 7) // 8, "big")
    return base64.urlsafe_b64encode(raw).rstrip(b"=").decode()


JWKS = json.dumps({"keys": [{"kid": "e2e", "kty": "RSA", "use": "sig", "alg": "RS256",
                             "n": b64(int(modulus_hex, 16)), "e": b64(65537)}]}).encode()


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):  # noqa: N802
        self.send_response(200 if self.path == "/jwks/" else 404)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        if self.path == "/jwks/":
            self.wfile.write(JWKS)

    def log_message(self, *_):
        pass


HTTPServer(("0.0.0.0", port), Handler).serve_forever()
