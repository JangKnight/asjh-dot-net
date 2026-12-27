
Kubernetes & SRE Depth Roadmap (v1) into Orchestration and Data with the phases decoupled into explicit exit tasks/labs and outcomes so I can flex daily effort without losing the bar for moving forward.

Exit-Gate Summary (Decoupled from Calendar)

⚬ Phase 1 (Target: Weeks 1–2) — Exit: App + Postgres on a fresh Linux VM; intentional DNS, routing, and permission breaks fixed via CLI/docs. Outcome: Host/container isolation and runtime recovery without AI crutches.
⚬ Phase 2 (Target: Weeks 3–6) — Exit: Local cluster (kind/k3d) with imperative-to-declarative workflows; CrashLoopBackOff and Pending triage drills. Outcome: Predictable reconciliation and scheduling/startup debugging.
⚬ Phase 3 (Target: Weeks 7–9) — Exit: Two services + DB under default-deny NetworkPolicies; blocked path diagnosed via DNS and flow/packet checks. Outcome: Least-privilege cluster traffic and CCNA/Sec+ applied to K8s.
⚬ Phase 4 (Target: Weeks 10–12) — Exit: Stateful Postgres/queue/cache under simulated node drain and disk pressure; zero-downtime rollout + restore drill. Outcome: Data durability, PDB/HPA discipline, and safe rollbacks.
⚬ Phase 5 (Target: Weeks 13–16) — Exit: Timed multi-domain failure drills; GitOps repo (IaC/setup, policies, alerts) + 2–3 postmortems. Outcome: Interview-ready speed, trade-offs, and verifiable proof.

---

### Phase 1 Labs (Target Window: Weeks 1–2)

Keep these decoupled from calendar days—check off each lab to clear the Phase 1 exit gate:

1. Lab 1 — Clean Stack & Runtime Hygiene: Stand up a small app + Postgres container on a fresh Linux VM using a multi-stage build, non-root user, and proper signal/PID 1 handling.
2. Lab 2 — Permission & Mount Break/Fix: Break bind-mount ownership/uid mapping or read-only rootfs; isolate and fix via CLI/docs.
3. Lab 3 — DNS & Name Resolution Break/Fix: Break container/host DNS resolution (resolv.conf/bridge/search domains); verify and restore using CLI checks.
4. Lab 4 — Routing, Sockets & Firewall Break/Fix: Drop or misroute traffic across bridge/host boundaries; diagnose with ss, ip route, and iptables/nftables.
5. Lab 5 — Resource Pressure & Logs Drill: Trigger CPU/memory throttling or OOM behavior and trace host/container state via journald and cgroup/runtime inspection.

---

### Lab 1 Setup: Clean Stack & Runtime Hygiene
Before injecting faults, get a reproducible baseline you can break cleanly:
⚬ Target topology: One lightweight app container (any health endpoint + DB ping) + one Postgres container on a custom network with a named volume (or host-backed data dir).
⚬ Hardening constraints:
  ⚬ Multi-stage image build (no build tools or unnecessary packages in final image).
  ⚬ Run the app as a non-root UID.
  ⚬ Ensure SIGTERM stops the app cleanly without hanging until SIGKILL (PID 1 / tini / exec form).
⚬ Exit check for Lab 1: App reaches Postgres over the network, docker inspect / runtime checks confirm non-root execution, and stopping the container exits cleanly on SIGTERM with zero error logs.

Heartbeat / Boot Ledger
• What it does: On startup, inserts a row (boot_id, started_at, hostname) into a boot_events table. Exposes GET /healthz (runs SELECT 1, returns 200/503) and GET /boots (returns recent rows).
• Why it fits: Naturally proves both network reachability and persistent Postgres state across restarts, without needing auth, forms, or migrations frameworks. 
• Best stack: Go (net/http + pgx or lib/pq) for a tiny static binary in a scratch/distroless final stage.
