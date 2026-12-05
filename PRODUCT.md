# Product

## Register

product

## Users

Platform, SRE and security/compliance engineers who run HashiCorp Vault or OpenBao PKI mounts. Two modes of use: a glanceable status check (second monitor, between tasks, sometimes during an incident) and a deep dive when something turns amber or red (filter by mount, inspect a certificate, export a report).

## Product Purpose

VaultCertsViewer (VCV) lists and inspects certificates across Vault/OpenBao PKI mounts, surfaces expiry risk early, and exposes metrics and alerts. Success: an engineer knows the expiry posture in seconds and finds the one certificate that needs action without hunting.

## Brand Personality

Calm and precise, dense and technical, urgent when needed. Neutral and quiet while everything is healthy; unmistakable the moment a certificate is expiring or expired. Plain, literal copy.

## Anti-references

- Neon ops-console: dark blue with glowing accents.
- Playful or consumer styling: cute, rounded, illustrative.
- Generic SaaS dashboard tells: hero metrics, gradient accents, identical icon card grids.

Reference bar: Grafana/Datadog for dense status density, Stripe Dashboard for calm table hierarchy.

## Design Principles

1. Quiet by default, loud by exception. Healthy state recedes; risk states earn attention.
2. Status is never color alone. Pair color with icon, label or position.
3. Density with hierarchy. Many rows and filters are fine if scan order is obvious.
4. Familiar over novel. Standard tables, filters, dialogs and a command palette; the tool disappears into the task.
5. Keyboard and glance first. Everything reachable without a mouse; the top of the page answers "are we OK?".

## Accessibility & Inclusion

WCAG 2.2 AA: 4.5:1 text contrast, visible solid focus indicators, 24px minimum targets (44px on coarse pointers), reduced-motion respected, status conveyed beyond color. Light and dark themes both meet contrast. UI ships in five languages (en, fr, de, it, es), so layouts must tolerate longer strings.
