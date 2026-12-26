#!/usr/bin/env python3
"""Check a Provenance signature ledger (DES-0040) without Provenance.

Python 3.6+ standard library only; Ed25519 verification after RFC 8032.
usage: verify_ledger.py <repository> [<folder to write the timestamps to>]
"""
import base64, hashlib, json, os, sys

# Ed25519 (RFC 8032 section 5.1), verification only.
p = 2**255 - 19
L = 2**252 + 27742317777372353535851937790883648493
d = -121665 * pow(121666, p - 2, p) % p
SQRT_M1 = pow(2, (p - 1) // 4, p)

def add(P, Q):  # extended coordinates (X, Y, Z, T)
    A = (P[1] - P[0]) * (Q[1] - Q[0]) % p
    B = (P[1] + P[0]) * (Q[1] + Q[0]) % p
    C = 2 * P[3] * Q[3] * d % p
    D = 2 * P[2] * Q[2] % p
    E, F, G, H = B - A, D - C, D + C, B + A
    return (E * F % p, G * H % p, F * G % p, E * H % p)

def mul(s, P):
    Q = (0, 1, 1, 0)
    while s:
        if s & 1:
            Q = add(Q, P)
        P, s = add(P, P), s >> 1
    return Q

def equal(P, Q):
    return (P[0] * Q[2] - Q[0] * P[2]) % p == 0 and (P[1] * Q[2] - Q[1] * P[2]) % p == 0

def decode(b):
    y = int.from_bytes(b, "little")
    sign, y = y >> 255, y & ((1 << 255) - 1)
    if y >= p:
        return None
    x2 = (y * y - 1) * pow(d * y * y + 1, p - 2, p) % p
    x = pow(x2, (p + 3) // 8, p)
    if (x * x - x2) % p:
        x = x * SQRT_M1 % p
    if (x * x - x2) % p or (x == 0 and sign):
        return None
    if x & 1 != sign:
        x = p - x
    return (x, y, 1, x * y % p)

By = 4 * pow(5, p - 2, p) % p
B = decode(By.to_bytes(32, "little"))

def ed25519_verify(pub, msg, sig):
    A, R = decode(pub), decode(sig[:32])
    S = int.from_bytes(sig[32:], "little")
    if A is None or R is None or S >= L:
        return False
    k = int.from_bytes(hashlib.sha512(sig[:32] + pub + msg).digest(), "little") % L
    return equal(mul(S, B), add(R, mul(k, A)))

# Canonical JSON.
def quote(s):
    out = ""
    for c in s:
        out += "\\" + c if c in '"\\' else "\\u%04x" % ord(c) if c < " " else c
    return '"' + out + '"'

def canonical(v):
    if isinstance(v, dict):
        keys = sorted(v, key=lambda k: k.encode())
        return "{" + ",".join(quote(k) + ":" + canonical(v[k]) for k in keys) + "}"
    if isinstance(v, list):
        return "[" + ",".join(map(canonical, v)) + "]"
    if isinstance(v, str):
        return quote(v)
    if isinstance(v, bool):
        return "true" if v else "false"
    if isinstance(v, int):
        return str(v)
    raise ValueError("%r has no canonical form" % (v,))

# The hash and time in an RFC 3161 token: CMS SignedData holding a TSTInfo.
def der(b):
    """The (tag, content) pairs b holds."""
    out, i = [], 0
    while i < len(b):
        tag, n, i = b[i], b[i + 1], i + 2
        if n & 0x80:
            k = n & 0x7F
            n, i = int.from_bytes(b[i:i + k], "big"), i + k
        out.append((tag, b[i:i + n]))
        i += n
    return out

def stamp(token):
    signed_data = der(der(der(der(token)[0][1])[1][1])[0][1])
    content = der(signed_data[2][1])            # eContentType, [0] eContent
    info = der(der(der(content[1][1])[0][1])[0][1])  # TSTInfo
    return der(info[2][1])[1][1], info[4][1].decode()  # hashedMessage, genTime

def check(name, data, names, stamps):
    data = data.replace(b"\r\n", b"\n")  # as git may write it on Windows
    if name != hashlib.sha256(data).hexdigest() + ".json":
        raise ValueError("its name is not its content's SHA-256")
    f = json.loads(data.decode())
    if (canonical(f) + "\n").encode() != data:
        raise ValueError("not in canonical form")
    e = f["entry"]
    kind, key = e["key"].split(":", 1)
    if kind != "ed25519":
        raise ValueError("unknown key type " + kind)
    signed = b"provenance-signature-v1\n" + canonical(e).encode()
    sig = base64.b64decode(f["signature"])
    if len(sig) != 64 or not ed25519_verify(base64.b64decode(key), signed, sig):
        raise ValueError("BAD signature")
    token = base64.b64decode(f["timestamp"])
    want = hashlib.sha256(signed + sig).digest()
    have, time = stamp(token)
    if have != want:
        raise ValueError("BAD timestamp: it is over something else")
    for p in e["prev"]:
        if p not in names:
            raise ValueError("names an entry that is gone: " + p)
    if stamps:
        with open(os.path.join(stamps, "%s-%s.tst" % (name[:12], want.hex())), "wb") as out:
            out.write(token)
    return e, time

def configuration(repo):
    """The configuration's fingerprint (DES-0062) as the files are now."""
    paths = [".component"]
    for folder in ("schema", "rules", "templates"):
        for d, _, files in os.walk(os.path.join(repo, folder)):
            paths += [os.path.relpath(os.path.join(d, f), repo).replace(os.sep, "/") for f in files]
    h = hashlib.sha256(b"provenance-configuration-v1\n")
    for path in sorted(paths, key=lambda s: s.encode()):
        b = open(os.path.join(repo, path), "rb").read()
        if b"\0" not in b:
            b = b.replace(b"\r\n", b"\n")
        h.update(b"blob\0" + path.encode() + b"\0" + str(len(b)).encode() + b"\0" + b)
    return "sha256:" + h.hexdigest()

def main(repo, stamps=None):
    folder = os.path.join(repo, ".signatures")
    files = sorted(os.listdir(folder))
    names, entries, bad = {f[:-5] for f in files}, [], 0
    for f in files:
        try:
            e, time = check(f, open(os.path.join(folder, f), "rb").read(), names, stamps)
            entries.append((time, f, e))
        except Exception as err:
            print("%s: %s" % (f, err))
            bad += 1
    current = configuration(repo)
    for time, f, e in sorted(entries, key=lambda x: x[:2]):
        kind = "withdraws " + e["withdraws"][:12] if "withdraws" in e else e["meaning"]
        print("%s  %s  %s as %s: %s%s" % (f[:12], time, e["signer"]["name"], e["role"], kind,
                                         "" if e["prev"] else "  (founding entry, key %s)" % e["key"]))
        for i in e["items"]:
            if "configuration" in i:
                same = "as it is now" if i["configuration"] == current else "not as it is now"
                print("    configuration  %s  (%s)" % (i["configuration"], same))
            else:
                print("    %s  %s  %s" % (i["id"], i["identity"], i["fingerprint"]))
    founding = [f for _, f, e in entries if not e["prev"]]
    if len(founding) != 1:
        print("there are %d founding entries, not one" % len(founding))
        bad += 1
    print("%d entries, %d problems" % (len(files), bad))
    return 1 if bad else 0

if __name__ == "__main__":
    if len(sys.argv) not in (2, 3):
        sys.exit(__doc__)
    sys.exit(main(*sys.argv[1:]))
