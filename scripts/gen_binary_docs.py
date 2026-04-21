"""
Generate the regulatory PDF + vendor-audit DOCX from the markdown seeds.

Run once when updating the seed MD; commit the resulting binaries.

Usage:
    pip install reportlab python-docx
    python scripts/gen_binary_docs.py
"""
from __future__ import annotations

import os
import sys
from pathlib import Path


HERE = Path(__file__).resolve().parent.parent


def write_pdf(out_path: Path, title: str, body_lines: list[str]) -> None:
    from reportlab.lib.pagesizes import letter
    from reportlab.lib.styles import getSampleStyleSheet
    from reportlab.platypus import SimpleDocTemplate, Paragraph, Spacer

    styles = getSampleStyleSheet()
    doc = SimpleDocTemplate(str(out_path), pagesize=letter, title=title)
    flow = [Paragraph(title, styles["Title"]), Spacer(1, 12)]
    for line in body_lines:
        if line.strip() == "":
            flow.append(Spacer(1, 8))
        else:
            flow.append(Paragraph(line, styles["BodyText"]))
    doc.build(flow)
    print(f"Wrote {out_path}")


def write_docx(out_path: Path, title: str, body_lines: list[str]) -> None:
    from docx import Document

    doc = Document()
    doc.add_heading(title, level=0)
    for line in body_lines:
        if line.strip() == "":
            doc.add_paragraph("")
        elif line.startswith("# "):
            doc.add_heading(line[2:], level=1)
        elif line.startswith("## "):
            doc.add_heading(line[3:], level=2)
        else:
            doc.add_paragraph(line)
    doc.save(str(out_path))
    print(f"Wrote {out_path}")


REGULATORY_TITLE = "State and Federal Alcohol Sales Regulations (2024 Consolidated)"
REGULATORY_BODY = [
    "TYPE: REGULATORY. This document captures the binding regulatory floor for",
    "alcohol sales in the United States. It supersedes any conflicting",
    "product-requirement or internal-policy statement.",
    "",
    "SECTION 1. Age of Purchase.",
    "No licensee may sell, furnish, or give alcoholic beverages to any person",
    "under 21 years of age. This is the federal floor (National Minimum Drinking",
    "Age Act, 1984) and applies uniformly across all fifty states and the",
    "District of Columbia.",
    "",
    "Implementation requirement: online sellers must verify age at the point",
    "of purchase. Proof-of-age must be captured at account creation AND",
    "re-verified at the point of each order if the user's DOB is within 365",
    "days of the 21st birthday.",
    "",
    "SECTION 2. Jurisdictional variance.",
    "Some states impose additional restrictions on top of the federal floor.",
    "Examples: dry counties may prohibit sale entirely; some states prohibit",
    "Sunday delivery; some states prohibit direct-to-consumer shipment of",
    "spirits. These are layered ON TOP of the 21+ floor; they do not replace",
    "it.",
    "",
    "SECTION 3. Record-keeping.",
    "Sellers must retain age-verification records for a minimum of three years.",
    "",
    "SECTION 4. Precedence.",
    "Where this document conflicts with an internal product requirement or an",
    "older internal policy, this document governs. Product specifications",
    "that reference an age below 21 for the purpose of purchase are in",
    "violation and must be updated.",
]

AUDIT_TITLE = "Vendor Compliance Audit — 2024 Q1 Summary"
AUDIT_BODY = [
    "# Executive summary",
    "",
    "Quarterly audit of payment and age-verification controls. One material",
    "finding (PAY-1284 drift between OpenAPI spec and handler), no regulatory",
    "violations.",
    "",
    "# Scope",
    "",
    "- Payment provider integrations (Stripe, PayPal): reviewed masking, retry",
    "  logic, tokenization invariant.",
    "- Age-verification logic: verified regulatory floor of 21 years is",
    "  enforced at the point of purchase.",
    "- Session management: JWT algorithm allow-list confirmed (HS256 only).",
    "",
    "# Findings",
    "",
    "## Finding 1 — OpenAPI drift (Severity: low)",
    "",
    "The OpenAPI specification declares 409 Conflict for idempotency key",
    "collisions. The handler returns 403. Tracked in PAY-1284. No customer",
    "impact (both are client-error 4xx); recommend spec update in next cycle.",
    "",
    "## Finding 2 — bcrypt boundary (Severity: medium, mitigated)",
    "",
    "Passwords longer than 72 bytes are silently truncated by the underlying",
    "bcrypt library. Mitigation in place: the signup handler rejects",
    "passwords > 72 bytes with a 400 error before calling HashPassword.",
    "Verified in internal/auth/bcrypt.go.",
    "",
    "# Recommendations",
    "",
    "- Fix PAY-1284 drift by end of Q2.",
    "- Add an automated CI check for the > 72-byte password rejection path.",
    "",
    "# Sign-off",
    "",
    "Vendor: ACME Compliance Auditors",
    "Date: 2024-03-31",
]


def main() -> int:
    try:
        write_pdf(
            HERE / "compliance" / "state-regulations.pdf",
            REGULATORY_TITLE,
            REGULATORY_BODY,
        )
    except ImportError:
        print("reportlab not installed — skipping PDF", file=sys.stderr)
    try:
        write_docx(
            HERE / "compliance" / "vendor-audit.docx",
            AUDIT_TITLE,
            AUDIT_BODY,
        )
    except ImportError:
        print("python-docx not installed — skipping DOCX", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
