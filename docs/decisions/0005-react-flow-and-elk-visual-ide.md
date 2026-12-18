# ADR-0005: React Flow & ELK.js for the Visual Cloud IDE

- **Status**: Accepted
- **Date**: 2026-12-18

## Context
Conventional cloud dashboards rely on paginated tables and static SVG/Mermaid diagrams, which fail when engineers need to interactively inspect dependencies, drag-and-drop resources, and wire relationships.

## Decision
Use **Next.js (App Router) + React Flow (`@xyflow/react`) + ELK.js (`elkjs`) + Monaco Editor** in `apps/web`, with custom `GroupZoneNode` containers for Global/IAM and per-VPC grouping alongside an optional flat ELK.js layered layout.

## Trade-Offs
- **Pros**:
  - Interactive pan/zoom, custom AWS-themed node cards, clickable edge highlighting, and seamless switching between **Explorer** (actual AWS state) and **Builder** (desired `InfraSpec` state).
  - ELK.js computes deterministic layered graphs in-browser without a server-side layout round-trip.
- **Cons**:
  - Large accounts (500+ resources) require filtering by account/region/service or zone grouping to keep the DOM responsive (capped at 500 nodes per query in `store/postgres.go`).
