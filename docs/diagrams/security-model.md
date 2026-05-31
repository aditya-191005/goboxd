# Sandbox Security Stack

```text
┌─────────────────────────────┐
│        User Code            │
└──────────────┬──────────────┘
               │
               ▼
┌─────────────────────────────┐
│      Language Runtime       │
│     Python / Node.js        │
└──────────────┬──────────────┘
               │
               ▼
┌─────────────────────────────┐
│          nsjail             │
│  - timeout enforcement      │
│  - process supervision      │
│  - restricted execution     │
└──────────────┬──────────────┘
               │
               ▼
┌─────────────────────────────┐
│      Docker Isolation       │
│  - no network               │
│  - readonly filesystem      │
│  - memory limits            │
│  - CPU limits               │
│  - PID limits               │
│  - tmpfs isolation          │
│  - no-new-privileges        │
└──────────────┬──────────────┘
               │
               ▼
┌─────────────────────────────┐
│        Host System          │
└─────────────────────────────┘
```