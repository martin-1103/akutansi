# GassBooks — Sistem Akuntansi SaaS Topup

## What This Is

Sistem akuntansi internal untuk perusahaan SaaS topup (gass.co.id). Platform ini menerima deposit dari pelanggan yang kemudian dipakai untuk layanan digital marketing tools (WA rotator, tracking, dll). Sistem akuntansi ini mengelola pencatatan keuangan, rekonsiliasi bank dengan bantuan AI, dan menghasilkan laporan keuangan standar Indonesia.

## Core Value

Rekonsiliasi bank otomatis dengan AI — upload mutasi bank, AI suggest mapping ke CoA, belajar dari koreksi, dan menghasilkan jurnal akuntansi yang akurat tanpa input manual berulang.

## Requirements

### Validated

(None yet — ship to validate)

### Active

- [ ] Chart of Accounts (CoA) management — CRUD akun dengan kode yang sudah ada (7xx pendapatan, 8xx biaya, 9xx lain-lain)
- [ ] Multi-bank account management — setup rekening dengan purpose (penerimaan client / pengeluaran / campuran)
- [ ] Bank statement upload & parsing — import CSV/PDF mutasi bank, parse setiap transaksi
- [ ] AI-assisted transaction categorization — LLM suggest CoA yang cocok berdasarkan deskripsi transaksi
- [ ] Rule-based auto-mapping — rekening dedicated otomatis di-map ke kategori CoA yang sesuai
- [ ] AI learning from corrections — simpan dan gunakan riwayat koreksi untuk improve accuracy suggestion
- [ ] Approve/reject workflow — user review AI suggestion, approve atau koreksi mapping
- [ ] Double-entry journal generation — otomatis buat jurnal dari transaksi yang sudah di-approve
- [ ] Bank reconciliation — cocokkan mutasi bank dengan catatan internal, highlight selisih
- [ ] Expense tracking — pencatatan pengeluaran per kategori (gaji, server, iklan, tools, dll)
- [ ] Laporan Laba Rugi — income statement per periode
- [ ] Neraca (Balance Sheet) — posisi keuangan per tanggal
- [ ] Laporan Arus Kas (Cash Flow Statement)
- [ ] Multi-user dengan role — Owner (full access), Finance (jurnal, laporan, rekon), Ops (input transaksi)
- [ ] Dashboard ringkasan — saldo per bank, total pendapatan/pengeluaran bulan ini, status rekon

### Out of Scope

- Multi-currency — hanya IDR, tidak perlu exchange rate
- Inventory/stock management — ini bukan bisnis barang fisik
- Invoicing/billing ke customer — sudah ditangani sistem SaaS utama
- Payroll calculation — hanya catat pengeluaran gaji, tidak hitung slip gaji
- Tax filing/e-faktur — hanya catat biaya pajak, tidak generate laporan pajak
- Mobile app — web-first, responsive cukup
- Integration dengan payment gateway — data masuk via bank statement, bukan realtime webhook
- Customer balance tracking — sudah ditangani sistem SaaS utama

## Context

**Bisnis:** gass.co.id adalah SaaS platform untuk digital marketing tools (WA rotator, tracking, panel tools). Pelanggan topup saldo, saldo terpotong per pemakaian.

**Revenue streams:**
- Pendapatan TOP UP IFORTE (701) — via payment processor IFORTE
- Pendapatan TOP UP MCP (7011) — via PT MCP Indo Utama
- Pendapatan MANUAL (7021) — transfer langsung
- Pendapatan TOP UP LAIN (7019) — channel lainnya
- Pendapatan Jasa (702) — jasa manage iklan dll
- Refund (703)

**Payment processors yang settle ke rekening:**
- IFORTE Payment (via Mandiri, BNI)
- PT MCP Indo Utama (via BRI)
- CIMB Niaga

**Expense categories:**
- Administrasi: Gaji Direksi (801), Karyawan (802), Freelance (803), Komisi (804)
- Operasional: Server (811), Google Workspace (812), Cloudflare (813), Moqups (814), Domain (815), Perjalanan Dinas (816), Pelatihan (817), Langganan Tools (818), Credit AI (819)
- Pemasaran: Jasa Manage Iklan (821), Iklan Facebook (822), Google (823), TikTok (824), Lain-lain (825)
- Pendapatan/Biaya Lain: Pendapatan Lain (901), Biaya Lain (902), Admin Bank (903), Bunga Bank (904), Pajak Bunga (905)

**Bank accounts:** >3 rekening, sebagian dedicated untuk penerimaan client, sebagian untuk pengeluaran. Rekening dedicated sudah pasti CoA-nya.

**Data sources:**
- Bank mutation: E-statement PDF/CSV (download manual dari internet banking)
- Transaction data: API/database dari sistem SaaS utama
- Volume: 50-500 transaksi/hari

**Current state:** Pencatatan masih di Excel/Spreadsheet. Perlu dimigrasi ke sistem proper.

**Users:** 2-5 orang — Owner, Finance staff, Operations staff.

## Constraints

- **Tech stack**: Go (Gin/Fiber) backend + React + Tailwind CSS frontend + PostgreSQL — sudah dipilih
- **Deployment**: Linux VPS
- **Currency**: IDR only — no multi-currency support needed
- **AI**: LLM API (Claude/OpenAI) untuk transaction categorization
- **Bank data**: Input via CSV/PDF upload, bukan realtime API — bank statement di-download manual
- **Users**: Max 2-5 concurrent users — tidak perlu scaling horizontal

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Full custom build (no fork) | User wants lightweight, full control | — Pending |
| Go + React + PostgreSQL stack | User preference, performant, strong typing | — Pending |
| LLM API for categorization | More accurate than rule-based for ambiguous transactions | — Pending |
| Bank account-based auto-mapping | Dedicated accounts have predictable CoA, reduces AI load | — Pending |
| AI learning from corrections | Store correction history to improve suggestions over time | — Pending |

---
*Last updated: 2026-02-18 after initialization*
