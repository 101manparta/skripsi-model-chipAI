# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.0.x   | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

**IMPORTANT:** This software handles medical data and must comply with healthcare regulations (HIPAA, GDPR).

### How to Report

If you discover a security vulnerability, please report it **responsibly** by:

1. **DO NOT** create a public GitHub issue
2. Email: security@nephrodetect.local (replace with actual security email)
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

### What to Expect

- **Acknowledgment:** Within 48 hours
- **Status Update:** Within 5 business days
- **Resolution Timeline:** Depends on severity
  - Critical: 24-72 hours
  - High: 1 week
  - Medium: 2 weeks
  - Low: Next release

### Security Measures in Place

| Component | Implementation |
|-----------|----------------|
| Authentication | JWT with RSA-256 (4096-bit keys) |
| Data Encryption | AES-256-CBC for sensitive fields |
| Audit Trail | Immutable hash-chained logging |
| Password Hashing | bcrypt (cost factor 10+) |
| API Security | Rate limiting, input validation |

### Security Best Practices for Users

1. **Change Default Keys:** Always replace default encryption keys in production
2. **Use HTTPS:** Never run in production without TLS
3. **Rotate Keys:** Implement key rotation every 90 days
4. **Access Control:** Follow principle of least privilege
5. **Audit Logs:** Regularly review audit trails
6. **Database Security:** Use strong passwords, enable SSL
7. **Environment Variables:** Never commit secrets to version control

## Compliance Notes

This system is designed to support compliance with:
- HIPAA (Health Insurance Portability and Accountability Act)
- GDPR (General Data Protection Regulation)
- FDA 21 CFR Part 11 (Electronic Records)

**Disclaimer:** Proper deployment, configuration, and operational procedures are required for full compliance.

## Known Limitations

1. Default encryption key in development mode - MUST be changed for production
2. Self-signed certificates for development - Use CA-signed certificates in production
3. Single-instance deployment - Use load balancer with session management for production

## Security Updates

Security updates will be announced via:
- GitHub Security Advisories
- Release notes
- Email to registered users (for critical issues)

---

**Last Updated:** March 2026
