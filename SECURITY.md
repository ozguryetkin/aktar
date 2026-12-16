# Security

Please report security problems privately through GitHub's "Report a vulnerability" (Security tab) instead of a public issue.

Design summary: the web UI for the computer is reachable only from loopback; phones pair with a single-use, 15-minute QR token and then use an HttpOnly session cookie over TLS with a locally generated self-signed certificate. Aktar is meant for trusted home or office networks.
